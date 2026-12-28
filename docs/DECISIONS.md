# Decisions

What web-benchmark settled, and why. [SERVERS.md](SERVERS.md) has the method as it is run.

## A figure comes from two passes with a gap between them (owner, 28 December 2026)

1. **A table's figure is taken from two or more passes of the whole servers suite, each on a
   desk the benchmark holds itself, with a gap between them for whoever shares the desk**
   (`scripts/run-passes.ela`; SERVERS.md, Passes on a held desk).
2. **What a pass adds that three runs do not.** Three runs in a row share one server, its
   memory's layout and its moment. Of 260 measurements of three runs on 27 December 2026, the
   first, second and third run were 99.3, 99.4 and 99.4 % of the best of the three, the best
   being the first 79 times, the second 84 and the third 101, with the servers' cores at the
   same clock: after the suite's warm-up there is no slow first run. A pass, a freshly started
   server, moved more with nothing in the build changed: one read 2 to 3 % low on every request
   load, one load read 13 % low once, and three write loads read 1 % low in one job and level in
   four others.
3. **The gap is the others' window: 10 to 20 minutes.** The next pass's hold is asked no sooner
   than 10 minutes after a pass ended, then once no job waits on the desk, and at 20 minutes at
   the latest. On 28 December 2026 the second hold was asked two minutes after the first pass:
   the jobs already in the line got through, and sixteen that came seconds later waited the whole
   second pass. Ten minutes is enough for whoever was told to queue what they held back; an
   empty line two minutes after a pass says only that nobody has queued yet. The upper end costs
   nobody a place: a hold that is asked takes its turn behind what still waits.
4. **Measured:** a pass of every part, odin-web, Go and Node at 500m to 3000m, took 57 minutes
   on an Intel i7-13700K on 27 December 2026, and the tls part for two more servers 2 minutes.

## The client offers X25519 first (owner, 27 December 2026)

Over HTTPS the load client offers its key exchange groups in the order Go had up to 1.27.4,
X25519 before P-256, P-384 and P-521 (`//go:debug tlsdemote256ecc=0` in `client/main.go`). Go
1.27.5 and later put P-384 first, and a server that takes the client's first group it knows, as
GnuTLS 3.8.3 and 3.8.13 do, then makes a P-384 exchange, at about twice the CPU of an X25519 one
with nothing in the server changed. A new connection's figure would otherwise follow Go's
release, not the server measured.

Turned down: Go's default of the day, which halves the published figure for a reason outside
every server measured; and two rows, one for each order, which a table of three servers at four
sizes does not carry.

## Every runtime measured is the suite's own package, and a results file names what made it (owner, 28 December 2026)

Go's programs are built by `unauthed-golang-1`'s `go` (the go kind's `go_call`), the node server
runs on `/usr/lib/unauthed-nodejs-1/bin/node`, and the odin-web servers link and load
`unauthed-gnutls-1`'s GnuTLS, each by its full path and from nowhere else. A servers run stops,
naming the package, where one is missing or where an odin-web server loads another GnuTLS.

1. **Nothing from the PATH.** A desk's own `node` or `go`, as mise installs them, is another
   release than the suite's, and a server measured on it is not one a reader can install: the
   PATH's Node was 24.22.1 where unauthed-nodejs-1's is 26.15.0. `scripts/test-settings.ela` puts
   a `node` first on the PATH and checks that it is not what a server starts with.
2. **A figure carries what made it.** The build writes odin-web's commit, its compiler and Go's
   version into `built.tsv` beside the programs; a run refuses a build folder without it, writes
   a `# made` line a server into its results file, with the version and the program, and starts
   every table with them as one block. A figure quoted anywhere carries that block's versions;
   a results file that names none prints no table.
3. **`odin-web` over HTTPS is what ships.** It reads the config unauthed-gnutls-1 installs,
   kernel TLS on. Turned down: `odin-web` on Ubuntu's GnuTLS as the table's row, with the suite's
   own as two named servers beside it: no program on odin-web ships on Ubuntu's.
