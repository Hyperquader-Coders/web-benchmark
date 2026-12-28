package main

// front: ADDR UPSTREAM. The reverse proxy the proxy suite measures: every request on ADDR
// forwarded to UPSTREAM (http://127.0.0.1:<port>) through web_reverse, as a front for another
// program's pages forwards it: every header the client sent goes on, this hop's X-Forwarded-*
// written, and a WebSocket relayed. Its limits are lifted where a load would meet them (the
// body, the relay's message rate and life, WebSockets from one address), so what it measures
// is the forwarding.
//
// TLS_CERT and TLS_KEY, when set, name the certificate and key files it serves HTTPS with; the
// upstream is asked over plain HTTP, as a front that ends TLS asks it.

import "core:fmt"
import "core:os"
import "core:time"

import "odin-web:web_client"
import "odin-web:web_http"
import "odin-web:web_reverse"
import "odin-web:web_server"

MAX_BODY :: 1 << 20

Front :: struct {
	upstream: string,
	client:   ^web_client.Client,
}

forward :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request, f: ^Front) {
	res := web_reverse.proxy(
		w,
		r,
		web_reverse.target_url(f.upstream, r),
		{
			client = f.client,
			send = .All,
			forwarded = .Write,
			max_request = MAX_BODY,
			upgrade = .Relay,
			relay = {
				max_message = MAX_BODY,
				max_pending = 4 * MAX_BODY,
				max_rate = web_http.UNLIMITED_SIZE,
				max_life = web_http.UNLIMITED,
				no_origin = .Take,
			},
		},
	)
	if res.client_left || res.status != .None {
		return
	}
	web_server.set_header(w, "Content-Type", "text/plain; charset=utf-8")
	web_server.write_header(w, .Bad_Gateway)
	web_server.write_string(w, web_http.error_text(res.err))
}

main :: proc() {
	web_http.memory_return_large()
	if len(os.args) != 3 {
		fmt.eprintln("usage: front ADDR UPSTREAM")
		os.exit(2)
	}
	// A connection to the upstream for each request in flight, up to the server's limit of
	// connections from one address.
	client, cerr := web_client.make({max_conns_per_host = 512, max_conns = 512, idle = 30 * time.Second})
	if fail, failed := cerr.?; failed {
		fmt.eprintln(fail.error_text)
		os.exit(1)
	}
	defer web_client.destroy(client)
	f := Front {
		upstream = os.args[2],
		client   = client,
	}
	mux := web_server.mux_make()
	defer web_server.mux_destroy(mux)
	web_server.handle(mux, "/{rest...}", forward, &f, {no_origin = .Take, max_body = MAX_BODY})
	opts := web_server.Options {
		cert_file             = os.get_env("TLS_CERT", context.temp_allocator),
		key_file              = os.get_env("TLS_KEY", context.temp_allocator),
		// The load comes from one address; the benchmark measures forwarding, not admission.
		max_client_websockets = 256,
	}
	if fail, failed := web_server.listen_and_serve(os.args[1], mux, opts).?; failed {
		fmt.eprintln(fail.error_text)
		os.exit(1)
	}
}
