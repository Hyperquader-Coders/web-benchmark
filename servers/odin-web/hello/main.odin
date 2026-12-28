package main

// hello: ADDR. The hello handler every server of the servers suite answers with: "hello <path>
// from <address>", text/plain, at the server's defaults, as odin-web's examples/serve answers it.
// TLS_CERT and TLS_KEY, when set, name the certificate and key files it serves HTTPS with.

import "core:fmt"
import "core:os"

import "odin-web:web_http"
import "odin-web:web_server"

hello :: proc(w: ^web_server.Response_Writer, r: ^web_server.Request) {
	web_server.set_header(w, "Content-Type", "text/plain; charset=utf-8")
	web_server.write_string(w, fmt.tprintf("hello %s from %s\n", r.path, r.remote_addr))
}

main :: proc() {
	web_http.memory_return_large()
	if len(os.args) != 2 {
		fmt.eprintln("usage: hello ADDR")
		os.exit(2)
	}
	opts := web_server.Options {
		cert_file = os.get_env("TLS_CERT", context.temp_allocator),
		key_file  = os.get_env("TLS_KEY", context.temp_allocator),
	}
	if f, failed := web_server.listen_and_serve(os.args[1], hello, opts).?; failed {
		fmt.eprintln(f.error_text)
		os.exit(1)
	}
}
