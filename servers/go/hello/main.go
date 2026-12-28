// hello: ADDR. The hello handler every server of the servers suite answers with, on net/http at its
// defaults; over HTTPS when TLS_CERT and TLS_KEY name the certificate and key files.
package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: hello ADDR")
		os.Exit(2)
	}
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "hello %s from %s\n", r.URL.Path, r.RemoteAddr)
	})
	if cert := os.Getenv("TLS_CERT"); cert != "" {
		panic(http.ListenAndServeTLS(os.Args[1], cert, os.Getenv("TLS_KEY"), nil))
	}
	panic(http.ListenAndServe(os.Args[1], nil))
}
