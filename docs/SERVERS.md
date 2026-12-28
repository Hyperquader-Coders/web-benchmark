# The servers suite

`run-step.ela servers` measures odin-web's server beside Go's net/http and Node's http, with the same
handlers in each, one load client, and each server held to the CPU quota a Kubernetes pod's CPU
limit sets. Another server joins by answering the same routes.

```sh
run-step.ela servers                     # every part
run-step.ela servers PARTS="hello app"   # some parts
run-step.ela servers SERVERS=odin-web    # one server, or several, by name
run-step.ela servers QUOTAS="50 100"     # some pod sizes, in percent of a CPU
run-step.ela servers INFLIGHT=64         # some numbers in flight
run-step.ela servers PARTS=app LOADS=download   # some loads of a part, by the table's names
run-step.ela servers PORT=18490          # another port than 18480
run-step.ela servers SERVER_CPUS=0,2,4,6 CLIENT_CPUS=8-15   # the cpus, these by default
run-step.ela servers SERVER_HOLD=pool    # each server on all of SERVER_CPUS, not its quota's
run-step.ela servers BUSY_OK=1           # measure although other work is running
run-step.ela servers AWAKE_CPU=none      # no cpu kept awake (23 by default)
run-step.ela servers PERF_STAT=1         # each server under `perf stat` (Counting with `perf`)
```

| part | measures |
|---|---|
| `hello` | the hello handler |
| `one` | the hello handler one request at a time, and on new connections |
| `app` | SQLite, downloads and uploads |
| `tls` | over HTTPS: kept-alive, new connections, downloads, uploads |
| `probe` | a kubelet's probe beside a CPU-bound load and a slow upstream |
| `uploads` | many 1 MiB uploads at once, with the server's peak memory |

Each part's runs go to `results/servers/<UTC minute>-<part>.tsv` (`RESULTS` names another
folder, README, Running it), one line a run, and the table
of the median of each three is printed: a run's rate and p99, and the server's own CPU time for
it, per request, or per GB moved for a file load. Each server's standard error goes to
`build/logs/<file>-<server>-<quota>.err`, so a server that exits mid-run leaves its last words
there.

## Method

| | |
|---|---|
| CPU limit | the server in a transient systemd user service with `CPUQuota` 50%, 100%, 200% and 300% (`500m` to `3000m`), the cgroup `cpu.max` a pod's CPU limit sets, with its period of 100 ms. It is not a cluster: loopback, no container network |
| CPUs | `taskset` holds the server to as many cpus as its quota rounds up to, from `SERVER_CPUS` (0,2,4,6: one hardware thread of each of four cores): 500m and 1000m on cpu 0, 3000m on 0, 2 and 4. Each server sizes its workers by the quota, so the cpus change none of them. Nothing of the run uses the cores' other threads (1, 3, 5, 7). `SERVER_HOLD=pool` holds a server to all of `SERVER_CPUS` in place of its quota's, as a pod with a CPU limit and no cpus of its own runs on a node; the file's first line says which |
| Client | `client/`, a closed-loop Go client on `CLIENT_CPUS` (8-15, four other cores), in a transient user service of its own so it runs at normal priority under `run-heavy-job.ela`'s nice 19: its senders each send the next request once the last is answered, on kept-alive connections, never more than its number in flight, or a new one a request (`-new`). HTTP/1.1 only, over TLS too. Any answer not 200, cut short, or not given is counted bad, and `-why` prints each on standard error |
| TLS | the `tls` part: each server serves HTTPS with `seed/`'s self-signed ECDSA P-256 certificate (`TLS_CERT`, `TLS_KEY`), at its TLS library's defaults; the client trusts it (`-ca`), and a new connection is a full handshake, no session resumed. The client offers its key exchange groups in the order Go had up to 1.27.4, X25519 first (`tlsdemote256ecc=0` in `client/main.go`): Go 1.27.5 and later put P-384 first, which GnuTLS then takes, at about twice the CPU a handshake |
| Server CPU | the service's `cpu.stat` `usage_usec` before and after each run |
| Awake | a loop at nice 19 keeps `AWAKE_CPU` (23, a single-thread core) busy for the whole suite, so the processor never idles whole between a server's bursts |
| Made by | every runtime measured is the suite's own package, by its full path, and a run stops where one is not: Go's programs are built by `unauthed-golang-1`'s `go`, Node's run on `/usr/lib/unauthed-nodejs-1/bin/node`, and the odin-web servers link and load `unauthed-gnutls-1`'s GnuTLS. A file's `# made` lines, one a server, name its version and its program: odin-web's commit, its compiler and the GnuTLS it loads, Go's version and Node's. Every table starts with them as one block, the same words each time, and a figure quoted anywhere carries that block's versions with it. The build writes odin-web's commit, its compiler and Go's version into `built.tsv` beside the programs; a build folder without it is refused, and a results file that names no version prints no table |
| Machine | the file's first line, after `#`: the governor, energy preference, turbo, cpus, how the servers are held to them, the cpu kept awake and the load average; each run's `other_pct`, other work on the server's cores less the server's own, and `mhz`, the server's cpus' mean `scaling_cur_freq` while it ran |
| Server memory | the most the service's `memory.stat` gave as `anon` and `sock` together while a run ran, read every 20 ms by the client (`-mem`): what the server allocated and what its sockets' buffers hold, page cache not counted |
| Data | `seed/`: SQLite in WAL, 10,000 notes and 1,000 sessions, a fresh copy for each server; a 64 MiB file to download, a fixed pattern; the upload's 64 MiB, random bytes from a fixed seed, which no layer on the path can compress |

The loads:

| Load | Request | In flight | Warm-up | Each run | Measured, three runs |
|---|---|---|---|---|---|
| hello-16, -64, -256 | `GET /w`, answered `hello <path> from <address>` | 16, 64, 256 | 30,000 | 300,000 | 900,000 |
| session-16, -64, -256 | `GET /app/notes/{id}` with cookie `s=s<k>`: the cookie's SHA-256 looked up in `sessions`, then the note, as a login check does | 16, 64, 256 | 30,000 | 300,000 | 900,000 |
| read-16, -64, -256 | `GET /notes/{id}`: one indexed `SELECT` | 16, 64, 256 | 30,000 | 300,000 | 900,000 |
| write-16, -64, -256 | `POST /notes/{id}/hit`: one `UPDATE` | 16, 64, 256 | 30,000 | 300,000 | 900,000 |
| download | `GET /file`: the 64 MiB file | 4 | 4 | 40, 2.7 GB | 120, 8 GB |
| upload | `PUT /file`: 64 MiB into a new file, removed after | 4 | 4 | 40, 2.7 GB | 120, 8 GB |
| upload1m-64, -256 (`uploads`) | `PUT /file`: 1 MiB into a new file, removed after | 64, 256 | 1,000 | 10,000, 10.5 GB | 30,000, 31 GB |
| hello-1 (`one`) | `GET /w`, one at a time: each server's latency alone | 1 | 2,000 | 20,000 | 60,000 |
| hello-new (`one`) | `GET /w`, a new connection a request | 16 | 1,000 | 10,000 | 30,000 |
| up (`tls`) | `GET /`, answered `up`, over HTTPS on kept-alive connections | 16 | 3,000 | 30,000 | 90,000 |
| up-new (`tls`) | the same, a new connection and a full TLS handshake a request | 16 | 1,000 | 10,000 | 30,000 |
| cpu (`probe`) | `GET /cpu`: 2,000,000 rounds of xorshift32, the same loop in each server, a few ms of CPU | 16 | 50 | 2,000 | 6,000 |
| slow (`probe`) | `GET /slow`: the server calls `upstream`'s `GET /wait`, answered after 300 ms, with its HTTP client | 64 | 128 | 2,560 | 7,680 |

The `tls` part also runs download and upload over HTTPS, as above.

The `probe` part asks whether a pod stays alive under load: beside each run of cpu and slow, the
client probes `GET /health` as a kubelet does, every 100 ms on a new connection, and a probe not
answered 200 within 1 s fails, as a kubelet's `timeoutSeconds` default fails it. The cpu load
holds the pod at its quota; the slow load holds 64 requests waiting on an upstream, as a slow
database or service behind a pod does. `upstream` runs beside the client, on its cpus, so its
CPU is not the server's. The part runs at `500m` and `1000m`, the sizes where a probe has the
least to spare.

A note and a session are picked at random for each request.

### A run

For each pod size in turn, each server in turn: the server starts in its service and stays up
for every load at that size, never restarted between runs, and is stopped before the next server
starts, so two servers never share the machine. Each load then runs a warm-up of a tenth of a
run, not recorded, so connections, caches and the database are warm, and three measured runs one
after another. Every run is a line of the results file; the table shows, of the three, the run
of median rate, with that same run's p99 and CPU, not a median of each column apart, and how far
the three rates spread. The runs are ordered by the figure the row prints: MB/s for a load that
moves bytes, which answers a few whole requests a second so that its runs' rates tie, and
requests a second otherwise. Of runs that still tie, the earliest is shown.

### A quiet machine

A run measures the machine as much as the server, so the suite guards it. Before it starts it
fails, exit 2, when a cpu of `CLIENT_CPUS` shares a core with `SERVER_CPUS`, or `AWAKE_CPU` is
one of either's; and exit 75 when other work holds more than a tenth of the servers' cores over
two seconds (`BUSY_OK=1` runs anyway). A run that meets more than 5 % warns `busy:` and is
marked busy in the table. `run-heavy-job.ela` lets other jobs run beside the suite, up to its slots, and their builds land on
any cpu.

What moves a run on this machine (an i7-13700K, eight cores of two threads and eight single
ones), and what the suite does about each:

| Cause | The suite |
|---|---|
| work on the server's core's other thread costs the server CPU on every request | uses one thread of each of its cores and leaves the other to nothing of the run |
| with every other core idle the processor idles whole between a server's bursts, and the next burst runs slower at the same core clock | keeps one cpu spinning elsewhere (`AWAKE_CPU`) |
| a server spread over every cpu, as systemd's `AllowedCPUs` leaves it for a user's services, which have no `cpuset` controller, runs beside whatever else the machine builds | holds it with `taskset` to cpus of `SERVER_CPUS` |
| a server on more cpus than its quota fills keeps none busy enough for its clock to stay up | holds it to as many as its quota rounds up to, unless `SERVER_HOLD=pool` asks for all |

With the governor at `powersave` and the energy preference at `balance_performance`, a core
half busy runs well below its top clock, so a run is a few percent slower or faster with it. The
`performance` governor for the time of a run holds it steady; it needs root, so the suite reads it
and leaves it.

### Passes on a held desk

A figure for a table comes from two or more passes of the whole suite with other work between
them: three runs in a row share one server and agree within a percent; what moves is a pass, a
freshly started server ([DECISIONS](DECISIONS.md#a-figure-comes-from-two-passes-with-a-gap-between-them-owner-28-december-2026)).
`scripts/run-passes.ela LABEL [PASSES]` runs them, outside the runner:

- **The hold.** Before a pass it asks the desk for a job of the size `whole`
  (`run-in-slot.ela --size whole`), which waits its turn behind the jobs in the line and then
  holds every place: no other build runs beside the pass, and nobody has to be told to wait. The
  suite runs outside the slot, under its own lock, as any run does.
- **The start.** With the places held it waits, ten minutes at most, for the one-minute load to
  fall under 1, and writes the load and the user's busiest processes into the pass's notes. A
  desktop in use is named there.
- **The end.** The hold is let go the moment the suite ends, on a failure too, and the notes
  take the suite's own `busy:` lines: a run the check names is said as named, never dropped.
- **The gap.** The gap between two passes is the window of whoever shares the desk, not a pause
  of the benchmark's. When a pass ends the script says so, and whoever shares the desk is told
  the desk is theirs: their waiting checks run, and their finished work reaches main and is
  built. The next pass's hold is asked no sooner than 10 minutes after the pass ended, then as
  soon as no job waits, and at 20 minutes at the latest. Asked, it takes its turn behind what
  still waits, so the 20 minutes cost nobody a place: they close the door only to what comes
  after. A hold asked straight after a pass lets through only what already waited, and whatever
  comes a moment later waits a whole pass.

Pass n writes `build/LABEL-n.notes`, `build/LABEL-n-suite.log`, `build/LABEL-n-processes.log`
(the user's five busiest processes each minute, so other work the check names can be named) and
its results under `build/LABEL-n-results`. `scripts/passes-table.ela PASS PASS` prints the
passes' tables from those folders: every figure once a pass, pass 1 first, so two passes that
disagree on a row are both said and neither is averaged away; `OMIT` names loads to leave out,
and the output says which. The passes a published table comes from are kept in
`results/servers/pass-<n>/`, and [RESULTS.md](RESULTS.md) is their table.

`TLS_ALSO` names servers measured on the tls part after the suite, `odin-web-gnutls`
unless given. `POOL_ALSO` names servers measured once more on the hello part at 2000m with 16 and
64 in flight, each held to all of `SERVER_CPUS` (`SERVER_HOLD=pool`), `odin-web` and `go` unless
given: what a server does with its quota when no cpus are its own.

### Reading the table

| Figure | What it is |
|---|---|
| rate | the run's requests answered over its wall time; the client keeps its senders busy, each sending the next request the moment the last is answered |
| spread | the three runs' fastest less their slowest, over the median, of the figure the row prints, MB/s for a load that moves bytes; `busy` when any met other work on the server's cores |
| p99 | 99 % of the run's requests were answered within it, measured at the client from sending to the end of the answer |
| µs/req | the server's own CPU time over the run (its service's `cpu.stat`), a request: what one costs the server |
| MB/s | bytes moved over the run's wall time, MB being 1,000,000 bytes |
| ms/GB | the server's CPU time a GB moved |
| bad | answers that were not 200 or were cut short, or requests that failed; a run with any is not read, and `build/client -why` says what each was |
| probe p99, probe max | the `probe` part: the probes' 99th percentile and longest, from sending to the end of the answer, a new connection included |
| probes failed | the `probe` part: the probes not answered 200 within 1 s, of those sent |
| peak | the `uploads` part: the server's peak memory over the run, anonymous and socket buffers (MiB) |

A rate here is how fast a server answers some clients that each wait for their answer,
the same for every server: a fair comparison, not the most a server can do. The hello and SQLite
loads run at three numbers in flight, each its own row named by it: 16 (`hello-16`), what a pod
serving its quota at a millisecond a request holds; 64 (`hello-64`), a burst with a queue
forming; and 256 (`hello-256`), odin-web's limit of connections from one address
(`DEFAULT_CLIENT_CONNECTIONS`), reached and not passed, so every server runs at its defaults. A
file load runs 4 at a time.

### Counting with `perf`

`PERF_STAT=1` runs each server under `perf stat -x, -o <file> -e <events>`, inside its service,
on its cpus, so the counts are the server's own: `<results file>-<server>-<quota>.perf` beside
the part's results file, `perf`'s comma-separated lines, one an event. They cover the server's
whole life at one pod size, from its start to its stop, every load's warm-up and runs together,
and the measured runs' figures carry `perf`'s small cost beside them.

```sh
run-step.ela servers PARTS=hello SERVERS=odin-web QUOTAS=50 PERF_STAT=1
run-step.ela servers PERF_STAT=1 PERF_EVENTS=instructions:u,L1-dcache-load-misses:u
```

`PERF_EVENTS` names the events, as `perf`'s `-e` takes them; unless set, `cycles:u`,
`instructions:u`, `branch-misses:u` and `cache-misses:u`, each counted in user space alone. A
user counts those while `kernel.perf_event_paranoid` is 2 or below, and the suite stops, exit 2,
when it is higher or `perf` is not installed: `sudo sysctl kernel.perf_event_paranoid=2` allows
it until the next boot. The service stops with `SIGINT` in place of systemd's `SIGTERM`, on
which `perf` would end without writing its counts.

## The servers

| Server | hello | app |
|---|---|---|
| odin-web | `servers/odin-web/hello`: `web_server.listen_and_serve` at its defaults | `servers/odin-web/app`: odin-sqlite; `send_file` (`sendfile` on a plain connection), `body_to_file` (`splice`); no route marked `slow`; `web_server.health`, which the server answers on its loop; `/slow` through `web_client` |
| Go | `servers/go/hello`: net/http | `servers/go/app`: mattn/go-sqlite3, a reader pool and one writer; `http.ServeContent` (`sendfile`), `io.Copy` into the file; `/slow` through one `http.Client` |
| Node | `servers/node/hello.js`: node:http, one thread | `servers/node/app.js`: node:sqlite, synchronous; a read stream piped to the answer, the request piped to a write stream; `/slow` through one kept-alive `http.Agent` |
| odin-web-slow | | odin-web's app server with its upload route marked `slow`, measured on the upload alone |
| odin-web-gnutls | | named only (`run-step.ela servers PARTS=tls SERVERS=odin-web-gnutls`): odin-web's app server with kernel TLS held off |
| odin-web-ktls | | named only (`run-step.ela servers PARTS=tls SERVERS=odin-web-ktls`): the same with kernel TLS held on |

Both odin-web servers call `web_http.memory_return_large()` first in `main`, as every odin-web
server does: glibc's `mmap` threshold then stays at 128 KiB, and a server that moves large bodies
gives their memory back.

`odin-web` measures the engine as the others are measured, every route unmarked. `odin-web-slow`
marks the upload route `slow`, as odin-web advises for a transfer: the slow routes together then
hold `slow_share` (half) of the workers, so at a pod's 2 workers one upload runs at a time while
the fast routes keep the other worker. The two side by side show what that safety costs a
transfer's own rate, which no other server here pays because none holds a place back.

Every odin-web server loads unauthed-gnutls-1, GnuTLS's upstream release built with kernel TLS,
as a program on odin-web does (`run-step.ela init-packages` installs it). `odin-web` reads the
config that package installs, which turns kernel TLS on: it is what ships. `odin-web-ktls` is held
to that config by name and `odin-web-gnutls` to the machine's, which leaves kernel TLS off, so
those two differ in kernel TLS alone whatever is installed. The kernel needs its `tls` module
(`sudo modprobe tls`). `/proc/net/tls_stat`'s `TlsTxSw` counts the connections the kernel
encrypted: 0 after a run means kernel TLS never came on.

The desk's owner keeps the `tls` module off and switches it by hand. Before a test or benchmark
over kernel TLS, ask them to run `sudo modprobe tls`, and `sudo modprobe -r tls` when it is done.
Measure with it on and with it off to compare the two.

Every server takes the address as its first argument; an app server takes the database and the
folder of `download.bin` after it, answers `GET /` once it is up, and calls the upstream
`UPSTREAM` names (`http://127.0.0.1:18481`) for `GET /slow`. Every server serves HTTPS when
`TLS_CERT` and `TLS_KEY` name a certificate and its key.

## Adding a server

1. A folder under `servers/`, with a hello server and an app server answering every route of
   the tables above, the same bytes and status codes.
2. Its build in build.ela's `build`, and its start command in `scripts/servers.ela`
   (`start_cmd`).
3. `run-step.ela servers PARTS="hello app" SERVERS=<name>`, and check its bad answers are 0 before
   reading its rates.
