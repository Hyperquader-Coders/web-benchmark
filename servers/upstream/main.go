// upstream: ADDR [DELAY]. The slow upstream the app servers' GET /slow calls: GET /wait answers
// "waited\n" after DELAY (300ms unless given), as a service behind a pod does when it is slow.
// It runs outside the pod, beside the load client, so its own CPU is not the server's.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: upstream ADDR [DELAY]")
		os.Exit(2)
	}
	delay := 300 * time.Millisecond
	if len(os.Args) == 3 {
		d, err := time.ParseDuration(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "upstream:", err)
			os.Exit(2)
		}
		delay = d
	}
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "up\n") })
	http.HandleFunc("GET /wait", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		fmt.Fprint(w, "waited\n")
	})
	panic(http.ListenAndServe(os.Args[1], nil))
}
