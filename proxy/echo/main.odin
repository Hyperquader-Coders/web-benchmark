package main

// echo: ADDR. The server the proxy suite measures, direct and behind proxy/front, on odin-web at
// its defaults: each answer says which request it answers, so the client can tell one answer
// from another.
//
//	GET  /        "up"
//	GET  /w/...   "hello <path> from <address>", as the servers suite's hello answers
//	POST /echo    the body back, up to 1 MiB
//	     /ws      a WebSocket: each message back as it came, on the server's loop
//	              (handle_websocket_events), no limit on the rate
//
// TLS_CERT and TLS_KEY, when set, name the certificate and key files it serves HTTPS with.

import "core:fmt"
import "core:os"

import "odin-web:web_http"
import "odin-web:web_server"
import "odin-web:web_websocket"

MAX_ECHO :: 1 << 20

hello :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
	web_server.set_header(w, "Content-Type", "text/plain; charset=utf-8")
	web_server.write_string(w, fmt.tprintf("hello %s from %s\n", r.path, r.remote_addr))
}

echo :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
	web_server.set_header(w, "Content-Type", "application/octet-stream")
	web_server.write(w, r.body)
}

echo_message :: proc(ws: ^web_websocket.Websocket, msg: web_websocket.Message, data: rawptr) {
	switch msg.kind {
	case .Text:
		web_websocket.send_text(ws, string(msg.data))
	case .Binary:
		web_websocket.send_binary(ws, msg.data)
	}
}

main :: proc() {
	web_http.memory_return_large()
	if len(os.args) != 2 {
		fmt.eprintln("usage: echo ADDR")
		os.exit(2)
	}
	mux := web_server.mux_make()
	defer web_server.mux_destroy(mux)
	web_server.handle(mux, "GET /", proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
		web_server.write_string(w, "up\n")
	})
	web_server.handle(mux, "GET /w/{rest...}", hello)
	web_server.handle(mux, "POST /echo", echo, nil, {no_origin = .Take, max_body = MAX_ECHO})
	web_server.handle_websocket_events(
		mux,
		"/ws",
		{on_message = echo_message},
		nil,
		{origins = {"*"}, no_origin = .Take, max_message = MAX_ECHO, max_rate = web_http.UNLIMITED_SIZE},
	)
	opts := web_server.Options {
		cert_file = os.get_env("TLS_CERT", context.temp_allocator),
		key_file  = os.get_env("TLS_KEY", context.temp_allocator),
	}
	if f, failed := web_server.listen_and_serve(os.args[1], mux, opts).?; failed {
		fmt.eprintln(f.error_text)
		os.exit(1)
	}
}
