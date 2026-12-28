// seed: DIR. The data every app server is measured on, made fresh in DIR: seed.db (SQLite in WAL,
// 10,000 notes and 1,000 sessions, a session's id_hash the SHA-256 in hex of its cookie value
// s<k>, valid for 30 days), download.bin (64 MiB of a fixed pattern), and cert.pem and key.pem: a
// self-signed ECDSA P-256 certificate for localhost and 127.0.0.1, the HTTPS loads' (the client
// trusts it with -ca).
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: seed DIR")
		os.Exit(2)
	}
	dir := os.Args[1]
	must(os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, "seed.db")
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		os.Remove(f)
	}
	db, err := sql.Open("sqlite3", "file:"+path+"?_journal_mode=WAL")
	must(err)
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE notes (id INTEGER PRIMARY KEY, title TEXT NOT NULL, body TEXT NOT NULL, due_at TEXT, hits INTEGER NOT NULL DEFAULT 0);
		CREATE TABLE sessions (id_hash TEXT PRIMARY KEY, subject TEXT NOT NULL, expires_at INTEGER NOT NULL);`)
	must(err)
	tx, err := db.Begin()
	must(err)
	for i := 1; i <= 10000; i++ {
		var due any
		if i%3 != 0 {
			due = fmt.Sprintf("2026-12-0%d", i%9+1)
		}
		_, err = tx.Exec("INSERT INTO notes (id, title, body, due_at) VALUES (?, ?, ?, ?)",
			i, fmt.Sprintf("note %d", i), fmt.Sprintf("the body of note %d", i), due)
		must(err)
	}
	for k := 1; k <= 1000; k++ {
		h := sha256.Sum256([]byte(fmt.Sprintf("s%d", k)))
		_, err = tx.Exec("INSERT INTO sessions VALUES (?, ?, unixepoch() + 30 * 86400)",
			hex.EncodeToString(h[:]), fmt.Sprintf("user%d", k))
		must(err)
	}
	must(tx.Commit())

	data := make([]byte, 64<<20)
	for i := range data {
		data[i] = byte(i * 7)
	}
	must(os.WriteFile(filepath.Join(dir, "download.bin"), data, 0o644))

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(30 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	must(err)
	kder, err := x509.MarshalPKCS8PrivateKey(key)
	must(err)
	must(os.WriteFile(filepath.Join(dir, "cert.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644))
	must(os.WriteFile(filepath.Join(dir, "key.pem"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kder}), 0o600))
}
