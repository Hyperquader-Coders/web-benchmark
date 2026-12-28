// app: ADDR DB DIR. The servers suite's app routes on net/http, as servers/odin-web/app has them:
// SQLite through mattn/go-sqlite3 (a reader pool and one writer), a download with
// http.ServeContent (sendfile on a plain connection) and an upload copied into a new file; over
// HTTPS when TLS_CERT and TLS_KEY name the certificate and key files. GET /slow calls UPSTREAM's
// GET /wait through one http.Client.
package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

func open(path, mode string, n int) *sql.DB {
	db, err := sql.Open("sqlite3", "file:"+path+"?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=2000&mode="+mode)
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(n)
	return db
}

// spin: the CPU load's work, the same loop in every server: SPIN rounds of xorshift32, seeded by
// the path's length so no compiler folds it.
const SPIN = 2_000_000

func spin(seed uint32) uint32 {
	x := 2463534242 + seed
	for range SPIN {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
	}
	return x
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: app ADDR DB DIR")
		os.Exit(2)
	}
	dir := os.Args[3]
	fmt.Fprintln(os.Stderr, "GOMAXPROCS", runtime.GOMAXPROCS(0))
	rd := open(os.Args[2], "ro", max(runtime.GOMAXPROCS(0), 2))
	wr := open(os.Args[2], "rw", 1)
	get, _ := rd.Prepare("SELECT title, body, due_at FROM notes WHERE id = ?")
	ses, _ := rd.Prepare("SELECT subject FROM sessions WHERE id_hash = ? AND expires_at > unixepoch()")
	upd, _ := wr.Prepare("UPDATE notes SET hits = hits + 1 WHERE id = ?")
	show := func(w http.ResponseWriter, r *http.Request) {
		var t, b string
		var due sql.NullString
		if err := get.QueryRow(r.PathValue("id")).Scan(&t, &b, &due); err != nil {
			w.WriteHeader(404)
			return
		}
		if !due.Valid {
			due.String = "no due date"
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "%s: %s (%s)\n", t, b, due.String)
	}
	upstream := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 128}}
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok\n") })
	http.HandleFunc("GET /cpu", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strconv.FormatUint(uint64(spin(uint32(len(r.URL.Path)))), 10)+"\n")
	})
	http.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		resp, err := upstream.Get(os.Getenv("UPSTREAM") + "/wait")
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			w.WriteHeader(502)
			return
		}
		io.Copy(w, resp.Body)
	})
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "up\n") })
	http.HandleFunc("GET /notes/{id}", show)
	http.HandleFunc("GET /app/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("s")
		if err != nil {
			w.WriteHeader(401)
			return
		}
		h := sha256.Sum256([]byte(c.Value))
		var sub string
		if ses.QueryRow(hex.EncodeToString(h[:])).Scan(&sub) != nil {
			w.WriteHeader(401)
			return
		}
		show(w, r)
	})
	http.HandleFunc("POST /notes/{id}/hit", func(w http.ResponseWriter, r *http.Request) {
		if _, err := upd.Exec(r.PathValue("id")); err != nil {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, "ok\n")
	})
	http.HandleFunc("GET /file", func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(filepath.Join(dir, "download.bin"))
		if err != nil {
			w.WriteHeader(404)
			return
		}
		defer f.Close()
		st, _ := f.Stat()
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, r, "", st.ModTime(), f)
	})
	http.HandleFunc("PUT /file", func(w http.ResponseWriter, r *http.Request) {
		f, err := os.CreateTemp(dir, "up-*.bin")
		if err != nil {
			w.WriteHeader(500)
			return
		}
		n, err := io.Copy(f, r.Body)
		f.Close()
		os.Remove(f.Name())
		if err != nil {
			w.WriteHeader(500)
			return
		}
		fmt.Fprintf(w, "%d\n", n)
	})
	if cert := os.Getenv("TLS_CERT"); cert != "" {
		panic(http.ListenAndServeTLS(os.Args[1], cert, os.Getenv("TLS_KEY"), nil))
	}
	panic(http.ListenAndServe(os.Args[1], nil))
}
