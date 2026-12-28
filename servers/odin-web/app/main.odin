package main

// app: ADDR DB DIR [slow]. The servers suite's app routes on odin-web: a note read from SQLite, the same
// behind a session check, a write, a download of DIR/download.bin and an upload into DIR.
//
//	GET  /                 "up"
//	GET  /health           web_server.health, answered on the server's loop
//	GET  /cpu              SPIN rounds of xorshift32, the CPU load's work
//	GET  /slow             UPSTREAM's GET /wait through web_client, its worker's place lent
//	GET  /notes/{id}       the note, as text
//	GET  /app/notes/{id}   the session cookie's SHA-256 looked up first (401 without one)
//	POST /notes/{id}/hit   one UPDATE
//	GET  /file             DIR/download.bin (send_file: sendfile on a plain connection)
//	PUT  /file             the body into a new file in DIR, then removed (body_to_file: splice);
//	                       with `slow` the route is marked slow (Route_Limits.slow), as odin-web
//	                       advises for a transfer: the slow routes then hold half the workers
//
// TLS_CERT and TLS_KEY, when set, name the certificate and key files it serves HTTPS with; the
// download then goes out through kernel TLS when GnuTLS's config turns it on (`ktls = true`).

import "core:crypto/hash"
import "core:encoding/hex"
import "core:fmt"
import "core:os"
import "core:path/filepath"
import "core:sync"
import "core:time"

import "odin-web:web_client"
import "odin-web:web_http"
import "odin-web:web_server"
import "odin-sqlite:sqlite"

Note :: struct {
	title:  string,
	body:   string,
	due_at: Maybe(string),
}

Subject :: struct {
	subject: string,
}

App :: struct {
	db:       ^sqlite.DB,
	health:   web_server.Health,
	upstream: ^web_client.Client,
	wait_url: string, // UPSTREAM's GET /wait
	dir:      string,
	uploads:  int, // atomic: names each upload's file
}

// The CPU load's work, the same loop in every server: SPIN rounds of xorshift32, seeded by the
// path's length so no compiler folds it.
SPIN :: 2_000_000

spin :: proc(seed: u32) -> u32 {
	x := 2463534242 + seed
	for _ in 0 ..< SPIN {
		x ~= x << 13
		x ~= x >> 17
		x ~= x << 5
	}
	return x
}

cpu :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
	web_server.write_string(w, fmt.tprintf("%d\n", spin(u32(len(r.path)))))
}

slow :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	resp, err := web_client.get(app.wait_url, {client = app.upstream}, context.temp_allocator)
	if err != nil || resp.status != .OK {
		web_server.write_header(w, .Bad_Gateway)
		return
	}
	web_server.write(w, resp.body)
}

show :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	id, _ := web_server.path_get(r, "id")
	n, err := sqlite.get(app.db, Note, "SELECT title, body, due_at FROM notes WHERE id = ?", id)
	if err != nil {
		web_server.write_header(w, web_http.Status(sqlite.status(err)))
		return
	}
	web_server.set_header(w, "Content-Type", "text/plain; charset=utf-8")
	web_server.write_string(w, fmt.tprintf("%s: %s (%s)\n", n.title, n.body, n.due_at.? or_else "no due date"))
}

hit :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	id, _ := web_server.path_get(r, "id")
	if _, err := sqlite.exec(app.db, "UPDATE notes SET hits = hits + 1 WHERE id = ?", id); err != nil {
		web_server.write_header(w, web_http.Status(sqlite.status(err)))
		return
	}
	web_server.write_string(w, "ok\n")
}

app_show :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	v, n := web_server.cookie_get(r, "s")
	if n != 1 {
		web_server.write_header(w, .Unauthorized)
		return
	}
	digest: [32]byte
	hash.hash_string_to_buffer(.SHA256, v, digest[:])
	key := string(hex.encode(digest[:], context.temp_allocator))
	if _, err := sqlite.get(app.db, Subject, "SELECT subject FROM sessions WHERE id_hash = ? AND expires_at > unixepoch()", key); err != nil {
		web_server.write_header(w, .Unauthorized)
		return
	}
	show(w, r, app)
}

download :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	path, _ := filepath.join({app.dir, "download.bin"}, context.temp_allocator)
	f, err := os.open(path)
	if err != nil {
		web_server.write_header(w, .Not_Found)
		return
	}
	defer os.close(f)
	size, _ := os.file_size(f)
	web_server.set_header(w, "Content-Type", "application/octet-stream")
	web_server.send_file(w, r, f, size)
}

upload :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, app: ^App) {
	k := sync.atomic_add(&app.uploads, 1)
	path, _ := filepath.join({app.dir, fmt.tprintf("up-%d.bin", k)}, context.temp_allocator)
	f, err := os.open(path, {.Write, .Create, .Trunc}, os.Permissions_Default_File)
	if err != nil {
		web_server.write_header(w, .Internal_Server_Error)
		return
	}
	written, end, _ := web_server.body_to_file(w, r, f)
	os.close(f)
	os.remove(path)
	if end != .Whole {
		web_server.write_header(w, .Internal_Server_Error)
		return
	}
	web_server.write_string(w, fmt.tprintf("%d\n", written))
}

main :: proc() {
	web_http.memory_return_large()
	if len(os.args) != 4 && !(len(os.args) == 5 && os.args[4] == "slow") {
		fmt.eprintln("usage: app ADDR DB DIR [slow]")
		os.exit(2)
	}
	db, err := sqlite.open(os.args[2], {wait = 2 * time.Second, statement = time.Second, max_rows = 1000})
	if e, failed := err.?; failed {
		fmt.eprintln(e.error_text)
		os.exit(1)
	}
	defer sqlite.close(db)
	upstream, uerr := web_client.make({max_conns_per_host = 128})
	if f, failed := uerr.?; failed {
		fmt.eprintln(f.error_text)
		os.exit(1)
	}
	defer web_client.destroy(upstream)
	app := App {
		db       = db,
		dir      = os.args[3],
		upstream = upstream,
		wait_url = fmt.aprintf("%s/wait", os.get_env("UPSTREAM", context.temp_allocator)),
	}
	mux := web_server.mux_make()
	defer web_server.mux_destroy(mux)
	web_server.handle(mux, "GET /", proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
		web_server.write_string(w, "up\n")
	})
	web_server.handle(mux, "GET /health", web_server.health, &app.health)
	web_server.handle(mux, "GET /cpu", cpu)
	web_server.handle(mux, "GET /slow", slow, &app)
	web_server.handle(mux, "GET /notes/{id}", show, &app)
	web_server.handle(mux, "POST /notes/{id}/hit", hit, &app, {no_origin = .Take})
	web_server.handle(mux, "GET /app/notes/{id}", app_show, &app)
	web_server.handle(mux, "GET /file", download, &app)
	big := web_server.Route_Limits {
		no_origin   = .Take,
		stream_body = true,
		max_body    = 1 << 30,
		slow        = len(os.args) == 5,
	}
	web_server.handle(mux, "PUT /file", upload, &app, big)
	opts := web_server.Options {
		cert_file = os.get_env("TLS_CERT", context.temp_allocator),
		key_file  = os.get_env("TLS_KEY", context.temp_allocator),
	}
	if f, failed := web_server.listen_and_serve(os.args[1], mux, opts).?; failed {
		fmt.eprintln(f.error_text)
		os.exit(1)
	}
}
