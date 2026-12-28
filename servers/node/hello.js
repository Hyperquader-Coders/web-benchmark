// hello.js ADDR: the hello handler every server of the servers suite answers with, on node:http; over
// node:https when TLS_CERT and TLS_KEY name the certificate and key files.
const http = require('http');
const https = require('https');
// serve(handler): node:https with TLS_CERT and TLS_KEY when set, else node:http.
const serve = (h) => process.env.TLS_CERT
	? https.createServer({ cert: require('fs').readFileSync(process.env.TLS_CERT), key: require('fs').readFileSync(process.env.TLS_KEY) }, h)
	: http.createServer(h);
const addr = process.argv[2];
const i = addr.lastIndexOf(':');
serve((q, s) => {
	s.setHeader('Content-Type', 'text/plain; charset=utf-8');
	s.end(`hello ${q.url} from ${q.socket.remoteAddress}\n`);
}).listen(+addr.slice(i + 1), addr.slice(0, i));
