// app.js ADDR DB DIR: the servers suite's app routes on node:http, as servers/odin-web/app has them:
// SQLite through node:sqlite (one connection, synchronous), a download streamed from the file and
// an upload piped into a new file; over node:https when TLS_CERT and TLS_KEY name the certificate
// and key files.
const http = require('http');
const https = require('https');
// serve(handler): node:https with TLS_CERT and TLS_KEY when set, else node:http.
const serve = (h) => process.env.TLS_CERT
	? https.createServer({ cert: require('fs').readFileSync(process.env.TLS_CERT), key: require('fs').readFileSync(process.env.TLS_KEY) }, h)
	: http.createServer(h);
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');
const { DatabaseSync } = require('node:sqlite');

const [addr, dbPath, dir] = process.argv.slice(2);
const i = addr.lastIndexOf(':');
const db = new DatabaseSync(dbPath);
db.exec('PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; PRAGMA busy_timeout=2000');
const get = db.prepare('SELECT title, body, due_at FROM notes WHERE id = ?');
const ses = db.prepare('SELECT subject FROM sessions WHERE id_hash = ? AND expires_at > unixepoch()');
const upd = db.prepare('UPDATE notes SET hits = hits + 1 WHERE id = ?');
const download = path.join(dir, 'download.bin');
let uploads = 0;
const upstream = new http.Agent({ keepAlive: true, maxSockets: 128 });

// spin(seed): the CPU load's work, the same loop in every server: SPIN rounds of xorshift32,
// seeded by the path's length so no compiler folds it.
const SPIN = 2000000;
const spin = (seed) => {
	let x = (2463534242 + seed) >>> 0;
	for (let i = 0; i < SPIN; i++) {
		x = (x ^ (x << 13)) >>> 0;
		x = (x ^ (x >>> 17)) >>> 0;
		x = (x ^ (x << 5)) >>> 0;
	}
	return x;
};

serve((q, s) => {
	if (q.url === '/') return s.end('up\n');
	if (q.url === '/health') return s.end('ok\n');
	if (q.url === '/cpu') return s.end(`${spin(q.url.length)}\n`);
	if (q.url === '/slow') {
		http.get(process.env.UPSTREAM + '/wait', { agent: upstream }, (u) => {
			if (u.statusCode !== 200) { u.resume(); s.statusCode = 502; return s.end(); }
			u.pipe(s);
		}).on('error', () => { s.statusCode = 502; s.end(); });
		return;
	}
	if (q.url === '/file' && q.method === 'GET') {
		fs.stat(download, (err, st) => {
			if (err) { s.statusCode = 404; return s.end(); }
			s.setHeader('Content-Type', 'application/octet-stream');
			s.setHeader('Content-Length', st.size);
			fs.createReadStream(download).pipe(s);
		});
		return;
	}
	if (q.url === '/file' && q.method === 'PUT') {
		const to = path.join(dir, `up-${process.pid}-${uploads++}.bin`);
		const out = fs.createWriteStream(to);
		let n = 0;
		q.on('data', (c) => { n += c.length; });
		q.pipe(out);
		out.on('finish', () => { fs.unlink(to, () => {}); s.end(`${n}\n`); });
		out.on('error', () => { s.statusCode = 500; s.end(); });
		return;
	}
	if (q.url.startsWith('/app/')) {
		const c = /(?:^|; )s=([^;]*)/.exec(q.headers.cookie || '');
		if (!c || !ses.get(crypto.createHash('sha256').update(c[1]).digest('hex'))) { s.statusCode = 401; return s.end(); }
		q.url = q.url.slice(4);
	}
	let m = /^\/notes\/(\d+)$/.exec(q.url);
	if (m && q.method === 'GET') {
		const n = get.get(+m[1]);
		if (!n) { s.statusCode = 404; return s.end(); }
		s.setHeader('Content-Type', 'text/plain; charset=utf-8');
		return s.end(`${n.title}: ${n.body} (${n.due_at ?? 'no due date'})\n`);
	}
	m = /^\/notes\/(\d+)\/hit$/.exec(q.url);
	if (m && q.method === 'POST') { upd.run(+m[1]); return s.end('ok\n'); }
	s.statusCode = 404; s.end();
}).listen(+addr.slice(i + 1), addr.slice(0, i));
