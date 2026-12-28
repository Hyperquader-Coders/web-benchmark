# The servers suite's figures

odin-web's server beside Go's net/http and Node's http, measured as [SERVERS.md](SERVERS.md)
says, on 28 December 2026: two passes of the whole suite on an Intel i7-13700K under Linux
7.0.0-44, each on a desk the benchmark held for it. The raw runs are in
[results/servers/pass-1](../results/servers/pass-1) and
[results/servers/pass-2](../results/servers/pass-2), and the tables below are what this prints
from them:

```sh
OMIT=write-16 ela scripts/passes-table.ela results/servers/pass-1 results/servers/pass-2
```

## Reading them

- **Two values a cell.** Every figure is said once a pass, pass 1 then pass 2:
  `63768/s / 63257/s`. A pass starts each server afresh, so the two differ by what a fresh start
  moves; neither is averaged with the other, and where they disagree both are there to read.
- **A value is one run.** Of a load's three runs in a pass, the table shows the median run by
  the figure its row prints, MB/s for a load that moves bytes and requests a second otherwise,
  with that run's own p99 and CPU, and the spread of the three
  ([SERVERS.md, A run](SERVERS.md#a-run)). The columns are in
  [Reading the table](SERVERS.md#reading-the-table).
- **A rate is not a server's most.** It is how fast a server answers some clients that each wait
  for their answer, the same clients for every server, with each server held to its pod's CPU
  limit.
- **`busy` marks other work.** A spread followed by `busy` has one or more runs that met other
  work on the servers' cores, past 5 % of them. Nine runs are marked: in pass 1, six of
  `odin-web-gnutls` (`up` at 1000m, all three; the HTTPS `download` at 500m, two; the HTTPS
  `upload` at 500m, one), and in pass 2 the three of `odin-web`'s HTTPS `download` at 500m. Each
  is shown as measured, beside the other pass's unmarked value.
- **`write-16` is left out.** It is the first load to write to a server's fresh copy of the
  database, and its first run reads well below its other two in both passes: the warm-up of a
  tenth of a run does not get past what those first writes cost. `write-64` and `write-256`,
  which follow it, are in the tables.
- **Three odin-web servers.** `odin-web` is the server as it ships: over HTTPS it reads the
  config unauthed-gnutls-1 installs, which turns kernel TLS on. `odin-web-gnutls` is the same
  program with kernel TLS held off, so over HTTPS those two rows differ in kernel TLS alone; both
  load the same GnuTLS, and no other TLS library was measured. `odin-web-slow` is the same
  program with its upload route marked `slow`, measured on the upload alone
  ([SERVERS.md, The servers](SERVERS.md#the-servers)). A run does not record the kernel's count
  of the connections it encrypted; `odin-web`'s HTTPS download at 1.6 to 2.1 times
  `odin-web-gnutls`'s rate, for about half the CPU a GB, is kernel TLS at work on a file sent
  with `sendfile`.

## The tables

| measured | version | program |
| --- | --- | --- |
| odin-web | odin-web 0f4c079, built by fitz 0.1.0-14, GnuTLS 3.8.13-5 (/usr/lib/unauthed-gnutls-1/libgnutls.so.30) | build/e9-main/odin-web-hello |
| go | Go 1.27.5 | build/e9-main/go-hello |
| node | Node 26.15.0 | /usr/lib/unauthed-nodejs-1/bin/node |
| odin-web | odin-web 0f4c079, built by fitz 0.1.0-14, GnuTLS 3.8.13-5 (/usr/lib/unauthed-gnutls-1/libgnutls.so.30) | build/e9-main/odin-web-app |
| odin-web-slow | odin-web 0f4c079, built by fitz 0.1.0-14, GnuTLS 3.8.13-5 (/usr/lib/unauthed-gnutls-1/libgnutls.so.30) | build/e9-main/odin-web-app |
| go | Go 1.27.5 | build/e9-main/go-app |
| odin-web-gnutls | odin-web 0f4c079, built by fitz 0.1.0-14, GnuTLS 3.8.13-5 (/usr/lib/unauthed-gnutls-1/libgnutls.so.30), kernel TLS held off | build/e9-main/odin-web-app |

| pass | results files | first started | last started |
| --- | --- | --- | --- |
| 1 | 8 | 2026-12-28T1000Z | 2026-12-28T1056Z |
| 2 | 8 | 2026-12-28T1125Z | 2026-12-28T1221Z |

| machine |
| --- |
| `governor powersave, energy preference balance_performance, turbo on, servers on cpus 0,2,4,6, each held to its quota's, client on 8-15, awake 23` |
| `governor powersave, energy preference balance_performance, turbo on, servers on cpus 0,2,4,6, each held to all of them, client on 8-15, awake 23` |

Left out of the tables: write-16.

### `hello`

| load | CPUs | server | rate | spread | p99 | CPU | bad |
| --- | --- | --- | --- | --- | --- | --- | --- |
| hello-16 | 500m | odin-web | 63768/s / 63257/s | 0.8 % / 2.0 % | 0.15 ms / 0.16 ms | 8.0 µs/req / 8.0 µs/req |  |
| hello-16 | 500m | go | 58220/s / 57919/s | 2.0 % / 1.2 % | 0.34 ms / 0.35 ms | 8.7 µs/req / 8.7 µs/req |  |
| hello-16 | 500m | node | 64672/s / 64985/s | 1.7 % / 1.4 % | 0.25 ms / 0.24 ms | 7.8 µs/req / 7.8 µs/req |  |
| hello-16 | 1000m | odin-web | 127129/s / 127193/s | 0.8 % / 0.1 % | 0.14 ms / 0.14 ms | 7.9 µs/req / 7.8 µs/req |  |
| hello-16 | 1000m | go | 116467/s / 116820/s | 0.1 % / 0.1 % | 0.30 ms / 0.29 ms | 8.6 µs/req / 8.5 µs/req |  |
| hello-16 | 1000m | node | 130592/s / 131891/s | 1.4 % / 2.3 % | 0.22 ms / 0.22 ms | 7.6 µs/req / 7.6 µs/req |  |
| hello-16 | 2000m | odin-web | 214289/s / 216775/s | 1.5 % / 0.7 % | 0.10 ms / 0.10 ms | 9.2 µs/req / 9.1 µs/req |  |
| hello-16 | 2000m | go | 129682/s / 131276/s | 1.8 % / 2.0 % | 0.50 ms / 0.47 ms | 9.0 µs/req / 9.0 µs/req |  |
| hello-16 | 2000m | node | 132155/s / 129667/s | 2.0 % / 2.1 % | 0.22 ms / 0.26 ms | 7.6 µs/req / 7.7 µs/req |  |
| hello-16 | 3000m | odin-web | 246840/s / 246671/s | 0.4 % / 1.5 % | 0.09 ms / 0.09 ms | 10.1 µs/req / 10.1 µs/req |  |
| hello-16 | 3000m | go | 260106/s / 259625/s | 1.2 % / 0.4 % | 0.17 ms / 0.18 ms | 9.7 µs/req / 9.7 µs/req |  |
| hello-16 | 3000m | node | 130921/s / 127184/s | 1.7 % / 1.4 % | 0.26 ms / 0.27 ms | 7.7 µs/req / 7.9 µs/req |  |
| hello-64 | 500m | odin-web | 62878/s / 62561/s | 1.1 % / 1.0 % | 48.92 ms / 49.26 ms | 8.1 µs/req / 8.2 µs/req |  |
| hello-64 | 500m | go | 56956/s / 56570/s | 0.3 % / 1.2 % | 49.92 ms / 50.40 ms | 8.9 µs/req / 8.9 µs/req |  |
| hello-64 | 500m | node | 65366/s / 65175/s | 1.9 % / 1.0 % | 1.50 ms / 1.44 ms | 7.8 µs/req / 7.8 µs/req |  |
| hello-64 | 1000m | odin-web | 125966/s / 126324/s | 0.5 % / 0.2 % | 0.54 ms / 0.53 ms | 7.9 µs/req / 7.9 µs/req |  |
| hello-64 | 1000m | go | 114948/s / 114814/s | 0.3 % / 0.6 % | 1.16 ms / 1.17 ms | 8.7 µs/req / 8.7 µs/req |  |
| hello-64 | 1000m | node | 131496/s / 132646/s | 0.3 % / 1.3 % | 0.93 ms / 0.92 ms | 7.6 µs/req / 7.5 µs/req |  |
| hello-64 | 2000m | odin-web | 211806/s / 214992/s | 1.2 % / 0.8 % | 0.36 ms / 0.33 ms | 9.3 µs/req / 9.2 µs/req |  |
| hello-64 | 2000m | go | 201271/s / 201095/s | 0.7 % / 2.9 % | 0.96 ms / 0.98 ms | 9.4 µs/req / 9.4 µs/req |  |
| hello-64 | 2000m | node | 133351/s / 132472/s | 0.4 % / 0.3 % | 0.92 ms / 0.93 ms | 7.5 µs/req / 7.6 µs/req |  |
| hello-64 | 3000m | odin-web | 294049/s / 293719/s | 0.4 % / 0.6 % | 0.25 ms / 0.28 ms | 9.9 µs/req / 9.9 µs/req |  |
| hello-64 | 3000m | go | 298580/s / 294898/s | 1.3 % / 0.6 % | 0.70 ms / 0.76 ms | 9.6 µs/req / 9.7 µs/req |  |
| hello-64 | 3000m | node | 133847/s / 129163/s | 0.4 % / 1.2 % | 0.92 ms / 0.94 ms | 7.6 µs/req / 7.8 µs/req |  |
| hello-256 | 500m | odin-web | 60378/s / 60354/s | 0.5 % / 0.2 % | 52.95 ms / 52.92 ms | 8.4 µs/req / 8.4 µs/req |  |
| hello-256 | 500m | go | 52069/s / 52303/s | 1.5 % / 2.1 % | 53.94 ms / 53.59 ms | 9.7 µs/req / 9.6 µs/req |  |
| hello-256 | 500m | node | 63074/s / 62958/s | 0.9 % / 1.6 % | 52.72 ms / 52.63 ms | 8.0 µs/req / 8.1 µs/req |  |
| hello-256 | 1000m | odin-web | 122753/s / 122492/s | 0.5 % / 0.2 % | 2.12 ms / 2.12 ms | 8.2 µs/req / 8.2 µs/req |  |
| hello-256 | 1000m | go | 107506/s / 107307/s | 0.1 % / 0.1 % | 4.91 ms / 4.92 ms | 9.3 µs/req / 9.3 µs/req |  |
| hello-256 | 1000m | node | 127999/s / 128585/s | 0.4 % / 0.5 % | 2.16 ms / 2.16 ms | 7.8 µs/req / 7.8 µs/req |  |
| hello-256 | 2000m | odin-web | 212470/s / 213648/s | 0.1 % / 0.9 % | 1.25 ms / 1.52 ms | 9.3 µs/req / 9.2 µs/req |  |
| hello-256 | 2000m | go | 183771/s / 185954/s | 0.8 % / 1.2 % | 4.24 ms / 4.16 ms | 10.0 µs/req / 10.0 µs/req |  |
| hello-256 | 2000m | node | 129427/s / 128440/s | 0.7 % / 1.0 % | 2.15 ms / 2.17 ms | 7.8 µs/req / 7.8 µs/req |  |
| hello-256 | 3000m | odin-web | 292849/s / 291419/s | 0.5 % / 0.7 % | 1.21 ms / 1.29 ms | 10.0 µs/req / 10.0 µs/req |  |
| hello-256 | 3000m | go | 280433/s / 281700/s | 0.7 % / 0.7 % | 3.10 ms / 2.99 ms | 10.3 µs/req / 10.2 µs/req |  |
| hello-256 | 3000m | node | 129162/s / 127444/s | 1.1 % / 0.8 % | 2.13 ms / 2.14 ms | 7.8 µs/req / 7.9 µs/req |  |

### `app`

| load | CPUs | server | rate | spread | p99 | CPU | bad |
| --- | --- | --- | --- | --- | --- | --- | --- |
| session-16 | 500m | odin-web | 38967/s / 39091/s | 0.7 % / 0.4 % | 0.24 ms / 0.23 ms | 13.0 µs/req / 12.9 µs/req |  |
| session-16 | 500m | go | 30207/s / 30121/s | 0.5 % / 0.7 % | 0.62 ms / 0.63 ms | 16.7 µs/req / 16.7 µs/req |  |
| session-16 | 500m | node | 35919/s / 35497/s | 2.0 % / 1.7 % | 0.42 ms / 0.42 ms | 14.0 µs/req / 14.2 µs/req |  |
| session-16 | 1000m | odin-web | 76907/s / 77732/s | 0.2 % / 0.3 % | 0.22 ms / 0.22 ms | 13.0 µs/req / 12.9 µs/req |  |
| session-16 | 1000m | go | 60487/s / 60165/s | 0.4 % / 0.1 % | 0.56 ms / 0.56 ms | 16.5 µs/req / 16.6 µs/req |  |
| session-16 | 1000m | node | 71259/s / 68570/s | 1.3 % / 0.6 % | 0.42 ms / 0.43 ms | 14.0 µs/req / 14.6 µs/req |  |
| session-16 | 2000m | odin-web | 130130/s / 129922/s | 0.5 % / 0.4 % | 0.14 ms / 0.14 ms | 15.1 µs/req / 15.2 µs/req |  |
| session-16 | 2000m | go | 88758/s / 87719/s | 3.1 % / 2.0 % | 0.52 ms / 0.54 ms | 19.1 µs/req / 19.2 µs/req |  |
| session-16 | 2000m | node | 71174/s / 70907/s | 1.7 % / 0.3 % | 0.42 ms / 0.42 ms | 14.1 µs/req / 14.1 µs/req |  |
| session-16 | 3000m | odin-web | 181075/s / 180393/s | 0.9 % / 0.7 % | 0.11 ms / 0.11 ms | 16.1 µs/req / 16.1 µs/req |  |
| session-16 | 3000m | go | 100098/s / 99874/s | 0.4 % / 0.2 % | 0.52 ms / 0.52 ms | 27.6 µs/req / 27.9 µs/req |  |
| session-16 | 3000m | node | 69635/s / 71236/s | 1.6 % / 1.0 % | 0.42 ms / 0.44 ms | 14.5 µs/req / 14.1 µs/req |  |
| session-64 | 500m | odin-web | 38228/s / 38579/s | 0.1 % / 0.1 % | 51.10 ms / 51.11 ms | 13.2 µs/req / 13.1 µs/req |  |
| session-64 | 500m | go | 29316/s / 29176/s | 0.5 % / 0.4 % | 51.50 ms / 51.51 ms | 17.1 µs/req / 17.2 µs/req |  |
| session-64 | 500m | node | 35474/s / 35084/s | 1.4 % / 1.3 % | 50.95 ms / 50.82 ms | 14.2 µs/req / 14.3 µs/req |  |
| session-64 | 1000m | odin-web | 75994/s / 76696/s | 0.3 % / 0.1 % | 0.88 ms / 0.85 ms | 13.2 µs/req / 13.0 µs/req |  |
| session-64 | 1000m | go | 58971/s / 58719/s | 0.1 % / 0.4 % | 2.23 ms / 2.25 ms | 17.0 µs/req / 17.0 µs/req |  |
| session-64 | 1000m | node | 70186/s / 67786/s | 0.5 % / 0.6 % | 1.75 ms / 1.81 ms | 14.2 µs/req / 14.8 µs/req |  |
| session-64 | 2000m | odin-web | 129630/s / 129753/s | 0.1 % / 0.2 % | 0.52 ms / 0.52 ms | 15.2 µs/req / 15.2 µs/req |  |
| session-64 | 2000m | go | 87466/s / 86127/s | 0.9 % / 0.9 % | 2.57 ms / 2.79 ms | 20.6 µs/req / 20.7 µs/req |  |
| session-64 | 2000m | node | 71073/s / 69996/s | 0.5 % / 0.5 % | 1.73 ms / 1.76 ms | 14.1 µs/req / 14.3 µs/req |  |
| session-64 | 3000m | odin-web | 182039/s / 181327/s | 0.2 % / 0.7 % | 0.38 ms / 0.38 ms | 16.1 µs/req / 16.1 µs/req |  |
| session-64 | 3000m | go | 108093/s / 107555/s | 0.2 % / 0.7 % | 1.75 ms / 1.78 ms | 26.5 µs/req / 26.7 µs/req |  |
| session-64 | 3000m | node | 69549/s / 71159/s | 0.6 % / 0.8 % | 1.77 ms / 1.72 ms | 14.5 µs/req / 14.1 µs/req |  |
| session-256 | 500m | odin-web | 37151/s / 37141/s | 0.2 % / 0.4 % | 54.39 ms / 54.46 ms | 13.6 µs/req / 13.6 µs/req |  |
| session-256 | 500m | go | 27483/s / 27279/s | 0.7 % / 1.9 % | 57.62 ms / 57.43 ms | 18.3 µs/req / 18.4 µs/req |  |
| session-256 | 500m | node | 35022/s / 34360/s | 0.4 % / 0.7 % | 54.21 ms / 54.53 ms | 14.4 µs/req / 14.6 µs/req |  |
| session-256 | 1000m | odin-web | 74558/s / 75102/s | 0.2 % / 0.5 % | 3.57 ms / 3.50 ms | 13.4 µs/req / 13.3 µs/req |  |
| session-256 | 1000m | go | 56206/s / 55798/s | 0.3 % / 0.3 % | 9.21 ms / 9.24 ms | 17.8 µs/req / 17.9 µs/req |  |
| session-256 | 1000m | node | 70000/s / 67754/s | 0.6 % / 0.5 % | 4.23 ms / 4.37 ms | 14.3 µs/req / 14.8 µs/req |  |
| session-256 | 2000m | odin-web | 128913/s / 128373/s | 0.2 % / 0.5 % | 2.04 ms / 2.06 ms | 15.3 µs/req / 15.4 µs/req |  |
| session-256 | 2000m | go | 76417/s / 76073/s | 0.7 % / 1.1 % | 8.96 ms / 8.88 ms | 21.3 µs/req / 21.4 µs/req |  |
| session-256 | 2000m | node | 70556/s / 69649/s | 0.5 % / 0.4 % | 4.16 ms / 4.03 ms | 14.2 µs/req / 14.4 µs/req |  |
| session-256 | 3000m | odin-web | 180816/s / 180191/s | 0.2 % / 0.7 % | 1.63 ms / 1.48 ms | 16.2 µs/req / 16.3 µs/req |  |
| session-256 | 3000m | go | 109264/s / 108801/s | 0.6 % / 0.5 % | 5.69 ms / 5.79 ms | 25.3 µs/req / 25.4 µs/req |  |
| session-256 | 3000m | node | 69526/s / 71334/s | 0.3 % / 0.2 % | 4.22 ms / 4.11 ms | 14.5 µs/req / 14.1 µs/req |  |
| read-16 | 500m | odin-web | 47845/s / 48209/s | 0.2 % / 0.5 % | 0.20 ms / 0.19 ms | 10.5 µs/req / 10.5 µs/req |  |
| read-16 | 500m | go | 39183/s / 39158/s | 0.8 % / 1.1 % | 0.55 ms / 0.54 ms | 12.9 µs/req / 12.8 µs/req |  |
| read-16 | 500m | node | 49067/s / 48996/s | 0.8 % / 0.8 % | 0.31 ms / 0.31 ms | 10.3 µs/req / 10.3 µs/req |  |
| read-16 | 1000m | odin-web | 94694/s / 95853/s | 0.4 % / 0.3 % | 0.18 ms / 0.18 ms | 10.5 µs/req / 10.4 µs/req |  |
| read-16 | 1000m | go | 78918/s / 78723/s | 0.0 % / 0.1 % | 0.48 ms / 0.47 ms | 12.7 µs/req / 12.7 µs/req |  |
| read-16 | 1000m | node | 97631/s / 93120/s | 0.0 % / 0.3 % | 0.30 ms / 0.32 ms | 10.2 µs/req / 10.7 µs/req |  |
| read-16 | 2000m | odin-web | 162285/s / 162264/s | 0.6 % / 0.8 % | 0.11 ms / 0.12 ms | 12.2 µs/req / 12.2 µs/req |  |
| read-16 | 2000m | go | 112353/s / 116373/s | 1.0 % / 4.2 % | 0.46 ms / 0.43 ms | 14.3 µs/req / 14.4 µs/req |  |
| read-16 | 2000m | node | 98047/s / 97306/s | 0.3 % / 0.3 % | 0.30 ms / 0.30 ms | 10.2 µs/req / 10.3 µs/req |  |
| read-16 | 3000m | odin-web | 218903/s / 220171/s | 1.9 % / 1.3 % | 0.10 ms / 0.10 ms | 13.0 µs/req / 12.9 µs/req |  |
| read-16 | 3000m | go | 149759/s / 150516/s | 0.9 % / 0.6 % | 0.37 ms / 0.37 ms | 18.9 µs/req / 18.8 µs/req |  |
| read-16 | 3000m | node | 96837/s / 97438/s | 0.2 % / 0.4 % | 0.30 ms / 0.30 ms | 10.3 µs/req / 10.3 µs/req |  |
| read-64 | 500m | odin-web | 47036/s / 47566/s | 0.6 % / 0.9 % | 50.72 ms / 50.52 ms | 10.7 µs/req / 10.6 µs/req |  |
| read-64 | 500m | go | 38197/s / 38271/s | 1.0 % / 0.4 % | 50.93 ms / 50.98 ms | 13.2 µs/req / 13.1 µs/req |  |
| read-64 | 500m | node | 48563/s / 48151/s | 0.7 % / 0.7 % | 50.69 ms / 50.56 ms | 10.4 µs/req / 10.5 µs/req |  |
| read-64 | 1000m | odin-web | 93922/s / 94696/s | 0.8 % / 0.7 % | 0.70 ms / 0.71 ms | 10.6 µs/req / 10.6 µs/req |  |
| read-64 | 1000m | go | 76965/s / 76734/s | 0.1 % / 0.2 % | 1.78 ms / 1.79 ms | 13.0 µs/req / 13.0 µs/req |  |
| read-64 | 1000m | node | 96184/s / 91984/s | 0.4 % / 0.3 % | 1.29 ms / 1.35 ms | 10.4 µs/req / 10.9 µs/req |  |
| read-64 | 2000m | odin-web | 161536/s / 161358/s | 0.5 % / 0.9 % | 0.42 ms / 0.42 ms | 12.3 µs/req / 12.3 µs/req |  |
| read-64 | 2000m | go | 123490/s / 124065/s | 1.6 % / 1.5 % | 1.63 ms / 1.65 ms | 15.2 µs/req / 15.2 µs/req |  |
| read-64 | 2000m | node | 96875/s / 96062/s | 0.9 % / 0.4 % | 1.29 ms / 1.29 ms | 10.3 µs/req / 10.4 µs/req |  |
| read-64 | 3000m | odin-web | 227815/s / 226856/s | 0.3 % / 0.7 % | 0.31 ms / 0.31 ms | 13.0 µs/req / 13.0 µs/req |  |
| read-64 | 3000m | go | 149152/s / 148913/s | 0.7 % / 0.6 % | 1.57 ms / 1.53 ms | 19.2 µs/req / 19.3 µs/req |  |
| read-64 | 3000m | node | 95682/s / 96852/s | 0.4 % / 0.2 % | 1.30 ms / 1.28 ms | 10.5 µs/req / 10.3 µs/req |  |
| read-256 | 500m | odin-web | 45772/s / 46143/s | 0.8 % / 0.9 % | 53.64 ms / 53.60 ms | 11.0 µs/req / 11.0 µs/req |  |
| read-256 | 500m | go | 35871/s / 35826/s | 0.3 % / 0.3 % | 55.59 ms / 55.47 ms | 14.0 µs/req / 14.1 µs/req |  |
| read-256 | 500m | node | 47118/s / 47101/s | 0.5 % / 0.1 % | 52.85 ms / 52.97 ms | 10.7 µs/req / 10.7 µs/req |  |
| read-256 | 1000m | odin-web | 91672/s / 92593/s | 0.3 % / 0.1 % | 2.86 ms / 2.82 ms | 10.9 µs/req / 10.8 µs/req |  |
| read-256 | 1000m | go | 73092/s / 72936/s | 0.3 % / 0.2 % | 7.11 ms / 7.18 ms | 13.7 µs/req / 13.7 µs/req |  |
| read-256 | 1000m | node | 94615/s / 89796/s | 0.1 % / 0.6 % | 2.91 ms / 3.11 ms | 10.6 µs/req / 11.1 µs/req |  |
| read-256 | 2000m | odin-web | 159904/s / 159580/s | 0.6 % / 1.1 % | 1.76 ms / 1.77 ms | 12.4 µs/req / 12.4 µs/req |  |
| read-256 | 2000m | go | 104239/s / 106095/s | 2.2 % / 1.1 % | 7.39 ms / 7.12 ms | 15.9 µs/req / 15.9 µs/req |  |
| read-256 | 2000m | node | 95607/s / 94604/s | 1.4 % / 0.5 % | 2.85 ms / 2.98 ms | 10.5 µs/req / 10.6 µs/req |  |
| read-256 | 3000m | odin-web | 226132/s / 225434/s | 0.2 % / 0.2 % | 1.27 ms / 1.32 ms | 13.1 µs/req / 13.1 µs/req |  |
| read-256 | 3000m | go | 143665/s / 142922/s | 0.6 % / 0.8 % | 5.18 ms / 5.22 ms | 18.6 µs/req / 18.7 µs/req |  |
| read-256 | 3000m | node | 93929/s / 95855/s | 0.3 % / 0.3 % | 2.90 ms / 2.83 ms | 10.7 µs/req / 10.5 µs/req |  |
| write-64 | 500m | odin-web | 35800/s / 36245/s | 0.5 % / 0.1 % | 43.08 ms / 42.34 ms | 14.1 µs/req / 13.9 µs/req |  |
| write-64 | 500m | go | 34553/s / 34333/s | 1.3 % / 0.2 % | 39.81 ms / 40.20 ms | 14.6 µs/req / 14.6 µs/req |  |
| write-64 | 500m | node | 37811/s / 37782/s | 0.3 % / 2.2 % | 37.85 ms / 37.67 ms | 13.3 µs/req / 13.3 µs/req |  |
| write-64 | 1000m | odin-web | 62362/s / 62648/s | 0.7 % / 0.8 % | 3.74 ms / 3.75 ms | 13.9 µs/req / 13.8 µs/req |  |
| write-64 | 1000m | go | 56591/s / 56369/s | 0.8 % / 1.0 % | 5.44 ms / 5.46 ms | 14.5 µs/req / 14.5 µs/req |  |
| write-64 | 1000m | node | 61206/s / 59646/s | 1.3 % / 1.7 % | 4.74 ms / 4.86 ms | 13.1 µs/req / 13.5 µs/req |  |
| write-64 | 2000m | odin-web | 75623/s / 73988/s | 1.2 % / 0.6 % | 3.43 ms / 3.64 ms | 18.2 µs/req / 18.6 µs/req |  |
| write-64 | 2000m | go | 57347/s / 57264/s | 0.2 % / 1.0 % | 6.66 ms / 6.56 ms | 15.7 µs/req / 15.7 µs/req |  |
| write-64 | 2000m | node | 61167/s / 60697/s | 0.9 % / 1.6 % | 4.79 ms / 4.75 ms | 13.2 µs/req / 13.3 µs/req |  |
| write-64 | 3000m | odin-web | 85529/s / 85025/s | 0.6 % / 0.2 % | 3.46 ms / 3.50 ms | 20.4 µs/req / 20.5 µs/req |  |
| write-64 | 3000m | go | 64161/s / 64141/s | 0.9 % / 1.1 % | 6.16 ms / 6.13 ms | 21.9 µs/req / 22.0 µs/req |  |
| write-64 | 3000m | node | 60688/s / 60813/s | 0.7 % / 0.3 % | 4.78 ms / 4.90 ms | 13.3 µs/req / 13.2 µs/req |  |
| write-256 | 500m | odin-web | 34719/s / 35087/s | 0.6 % / 0.3 % | 49.63 ms / 49.86 ms | 14.5 µs/req / 14.3 µs/req |  |
| write-256 | 500m | go | 32663/s / 32429/s | 0.4 % / 0.4 % | 47.58 ms / 47.61 ms | 15.4 µs/req / 15.5 µs/req |  |
| write-256 | 500m | node | 37061/s / 36881/s | 0.9 % / 0.6 % | 47.11 ms / 46.37 ms | 13.6 µs/req / 13.6 µs/req |  |
| write-256 | 1000m | odin-web | 61586/s / 61484/s | 0.6 % / 0.9 % | 6.56 ms / 6.68 ms | 14.1 µs/req / 14.1 µs/req |  |
| write-256 | 1000m | go | 54682/s / 54375/s | 1.2 % / 1.4 % | 10.25 ms / 10.32 ms | 15.1 µs/req / 15.2 µs/req |  |
| write-256 | 1000m | node | 60093/s / 59035/s | 0.8 % / 1.5 % | 7.46 ms / 7.64 ms | 13.4 µs/req / 13.7 µs/req |  |
| write-256 | 2000m | odin-web | 74715/s / 72104/s | 1.4 % / 0.8 % | 5.71 ms / 6.01 ms | 18.7 µs/req / 19.2 µs/req |  |
| write-256 | 2000m | go | 54891/s / 54970/s | 0.7 % / 0.4 % | 13.46 ms / 13.60 ms | 17.1 µs/req / 17.1 µs/req |  |
| write-256 | 2000m | node | 60440/s / 59981/s | 0.9 % / 0.9 % | 7.46 ms / 7.53 ms | 13.4 µs/req / 13.5 µs/req |  |
| write-256 | 3000m | odin-web | 83911/s / 84102/s | 1.4 % / 1.4 % | 5.41 ms / 5.40 ms | 20.8 µs/req / 20.8 µs/req |  |
| write-256 | 3000m | go | 62733/s / 62685/s | 0.7 % / 1.6 % | 18.17 ms / 18.02 ms | 22.6 µs/req / 22.7 µs/req |  |
| write-256 | 3000m | node | 59737/s / 59550/s | 0.5 % / 1.5 % | 7.61 ms / 7.60 ms | 13.5 µs/req / 13.5 µs/req |  |
| download | 500m | odin-web | 16383.1 MB/s / 15201.4 MB/s | 4.3 % / 3.4 % | 18.96 ms / 20.22 ms | 27 ms/GB / 27 ms/GB |  |
| download | 500m | go | 15450.1 MB/s / 15370.7 MB/s | 5.5 % / 7.2 % | 20.23 ms / 20.37 ms | 28 ms/GB / 28 ms/GB |  |
| download | 500m | node | 1280.7 MB/s / 1388.0 MB/s | 14.1 % / 8.8 % | 286.02 ms / 259.23 ms | 404 ms/GB / 372 ms/GB |  |
| download | 1000m | odin-web | 16603.0 MB/s / 15913.8 MB/s | 15.8 % / 8.5 % | 20.96 ms / 19.71 ms | 28 ms/GB / 27 ms/GB |  |
| download | 1000m | go | 15777.0 MB/s / 15600.4 MB/s | 2.7 % / 3.4 % | 19.04 ms / 20.50 ms | 28 ms/GB / 28 ms/GB |  |
| download | 1000m | node | 2759.7 MB/s / 2648.1 MB/s | 12.3 % / 8.0 % | 104.33 ms / 119.06 ms | 362 ms/GB / 378 ms/GB |  |
| download | 2000m | odin-web | 16128.2 MB/s / 15878.6 MB/s | 3.8 % / 3.5 % | 19.74 ms / 20.88 ms | 28 ms/GB / 29 ms/GB |  |
| download | 2000m | go | 15592.2 MB/s / 16201.2 MB/s | 5.4 % / 7.1 % | 21.06 ms / 19.73 ms | 30 ms/GB / 30 ms/GB |  |
| download | 2000m | node | 2946.1 MB/s / 2899.0 MB/s | 3.4 % / 1.9 % | 108.61 ms / 101.27 ms | 474 ms/GB / 483 ms/GB |  |
| download | 3000m | odin-web | 15760.8 MB/s / 15593.6 MB/s | 5.1 % / 14.0 % | 19.98 ms / 23.47 ms | 28 ms/GB / 29 ms/GB |  |
| download | 3000m | go | 16206.8 MB/s / 16086.8 MB/s | 6.3 % / 1.2 % | 19.80 ms / 21.20 ms | 29 ms/GB / 29 ms/GB |  |
| download | 3000m | node | 3109.1 MB/s / 3176.9 MB/s | 3.0 % / 3.0 % | 90.31 ms / 89.81 ms | 512 ms/GB / 490 ms/GB |  |
| upload | 500m | odin-web | 1444.2 MB/s / 1445.0 MB/s | 0.6 % / 5.5 % | 206.17 ms / 207.87 ms | 356 ms/GB / 358 ms/GB |  |
| upload | 500m | odin-web-slow | 1497.0 MB/s / 1486.6 MB/s | 1.5 % / 1.7 % | 192.69 ms / 192.88 ms | 338 ms/GB / 340 ms/GB |  |
| upload | 500m | go | 1165.6 MB/s / 1166.8 MB/s | 0.9 % / 1.2 % | 529.73 ms / 393.65 ms | 437 ms/GB / 432 ms/GB |  |
| upload | 500m | node | 763.9 MB/s / 761.4 MB/s | 7.0 % / 5.7 % | 462.62 ms / 413.53 ms | 670 ms/GB / 665 ms/GB |  |
| upload | 1000m | odin-web | 2802.6 MB/s / 2806.3 MB/s | 0.7 % / 1.0 % | 110.95 ms / 111.49 ms | 356 ms/GB / 356 ms/GB |  |
| upload | 1000m | odin-web-slow | 2909.8 MB/s / 2919.8 MB/s | 0.9 % / 0.4 % | 92.98 ms / 94.22 ms | 343 ms/GB / 342 ms/GB |  |
| upload | 1000m | go | 2287.8 MB/s / 2278.3 MB/s | 1.2 % / 0.8 % | 343.43 ms / 210.31 ms | 437 ms/GB / 439 ms/GB |  |
| upload | 1000m | node | 1538.5 MB/s / 1447.1 MB/s | 10.2 % / 4.7 % | 203.91 ms / 205.41 ms | 651 ms/GB / 692 ms/GB |  |
| upload | 2000m | odin-web | 4927.5 MB/s / 4978.3 MB/s | 4.1 % / 1.3 % | 86.16 ms / 78.58 ms | 377 ms/GB / 379 ms/GB |  |
| upload | 2000m | odin-web-slow | 2924.1 MB/s / 2896.6 MB/s | 0.9 % / 1.0 % | 93.64 ms / 95.66 ms | 343 ms/GB / 345 ms/GB |  |
| upload | 2000m | go | 4152.4 MB/s / 4114.7 MB/s | 2.9 % / 3.6 % | 100.62 ms / 106.42 ms | 461 ms/GB / 455 ms/GB |  |
| upload | 2000m | node | 2366.1 MB/s / 2252.3 MB/s | 6.1 % / 4.3 % | 133.24 ms / 132.47 ms | 716 ms/GB / 743 ms/GB |  |
| upload | 3000m | odin-web | 6873.9 MB/s / 6747.5 MB/s | 9.0 % / 7.6 % | 74.86 ms / 57.89 ms | 393 ms/GB / 390 ms/GB |  |
| upload | 3000m | odin-web-slow | 4819.6 MB/s / 4953.5 MB/s | 3.9 % / 3.6 % | 65.33 ms / 57.99 ms | 371 ms/GB / 363 ms/GB |  |
| upload | 3000m | go | 5358.7 MB/s / 5411.0 MB/s | 2.4 % / 4.1 % | 68.66 ms / 71.13 ms | 476 ms/GB / 474 ms/GB |  |
| upload | 3000m | node | 2717.0 MB/s / 2674.1 MB/s | 5.0 % / 8.0 % | 111.16 ms / 111.15 ms | 754 ms/GB / 754 ms/GB |  |

### `one`

| load | CPUs | server | rate | spread | p99 | CPU | bad |
| --- | --- | --- | --- | --- | --- | --- | --- |
| hello-1 | 500m | odin-web | 40050/s / 39766/s | 1.0 % / 4.4 % | 0.03 ms / 0.03 ms | 12.7 µs/req / 12.8 µs/req |  |
| hello-1 | 500m | go | 41143/s / 40820/s | 0.9 % / 2.2 % | 0.03 ms / 0.03 ms | 12.2 µs/req / 12.4 µs/req |  |
| hello-1 | 500m | node | 42661/s / 42361/s | 32.0 % / 32.2 % | 0.03 ms / 0.04 ms | 11.0 µs/req / 11.0 µs/req |  |
| hello-1 | 1000m | odin-web | 41926/s / 41796/s | 0.9 % / 1.7 % | 0.03 ms / 0.03 ms | 12.4 µs/req / 12.4 µs/req |  |
| hello-1 | 1000m | go | 41268/s / 41213/s | 3.3 % / 0.6 % | 0.03 ms / 0.03 ms | 12.2 µs/req / 12.2 µs/req |  |
| hello-1 | 1000m | node | 42168/s / 42027/s | 20.5 % / 20.5 % | 0.03 ms / 0.04 ms | 11.2 µs/req / 11.3 µs/req |  |
| hello-1 | 2000m | odin-web | 41447/s / 41510/s | 0.9 % / 0.5 % | 0.03 ms / 0.03 ms | 11.5 µs/req / 11.6 µs/req |  |
| hello-1 | 2000m | go | 39250/s / 39162/s | 0.6 % / 1.6 % | 0.03 ms / 0.04 ms | 21.6 µs/req / 21.6 µs/req |  |
| hello-1 | 2000m | node | 43293/s / 43378/s | 7.4 % / 5.3 % | 0.03 ms / 0.03 ms | 11.4 µs/req / 10.9 µs/req |  |
| hello-1 | 3000m | odin-web | 41571/s / 41534/s | 3.8 % / 0.3 % | 0.03 ms / 0.03 ms | 11.7 µs/req / 11.8 µs/req |  |
| hello-1 | 3000m | go | 37999/s / 37736/s | 1.3 % / 1.3 % | 0.04 ms / 0.04 ms | 23.7 µs/req / 23.9 µs/req |  |
| hello-1 | 3000m | node | 42929/s / 42404/s | 4.0 % / 4.7 % | 0.03 ms / 0.03 ms | 11.2 µs/req / 11.9 µs/req |  |
| hello-new | 500m | odin-web | 32772/s / 32601/s | 1.5 % / 1.3 % | 0.43 ms / 0.43 ms | 18.8 µs/req / 18.7 µs/req |  |
| hello-new | 500m | go | 25195/s / 25055/s | 9.0 % / 3.0 % | 0.57 ms / 0.61 ms | 22.0 µs/req / 22.1 µs/req |  |
| hello-new | 500m | node | 16850/s / 16624/s | 22.6 % / 32.4 % | 11.21 ms / 9.23 ms | 30.3 µs/req / 32.9 µs/req |  |
| hello-new | 1000m | odin-web | 50736/s / 53124/s | 5.9 % / 2.3 % | 0.47 ms / 0.40 ms | 19.4 µs/req / 18.6 µs/req |  |
| hello-new | 1000m | go | 45120/s / 45256/s | 2.4 % / 0.5 % | 0.54 ms / 0.54 ms | 22.0 µs/req / 22.0 µs/req |  |
| hello-new | 1000m | node | 32732/s / 31044/s | 19.9 % / 26.5 % | 2.13 ms / 2.08 ms | 30.4 µs/req / 32.0 µs/req |  |
| hello-new | 2000m | odin-web | 87524/s / 87700/s | 1.5 % / 0.6 % | 0.29 ms / 0.30 ms | 21.2 µs/req / 21.2 µs/req |  |
| hello-new | 2000m | go | 68903/s / 69965/s | 9.3 % / 8.6 % | 0.54 ms / 0.56 ms | 24.4 µs/req / 24.5 µs/req |  |
| hello-new | 2000m | node | 34947/s / 34967/s | 14.6 % / 13.6 % | 1.65 ms / 1.50 ms | 32.3 µs/req / 32.6 µs/req |  |
| hello-new | 3000m | odin-web | 88249/s / 88520/s | 2.9 % / 0.6 % | 0.31 ms / 0.30 ms | 23.0 µs/req / 23.4 µs/req |  |
| hello-new | 3000m | go | 83897/s / 83694/s | 1.0 % / 4.9 % | 0.40 ms / 0.45 ms | 26.0 µs/req / 26.4 µs/req |  |
| hello-new | 3000m | node | 35624/s / 35518/s | 11.9 % / 13.8 % | 0.61 ms / 1.51 ms | 36.3 µs/req / 33.0 µs/req |  |

### `tls`

| load | CPUs | server | rate | spread | p99 | CPU | bad |
| --- | --- | --- | --- | --- | --- | --- | --- |
| up | 500m | odin-web | 60313/s / 57814/s | 2.4 % / 7.1 % | 0.17 ms / 0.17 ms | 9.5 µs/req / 9.5 µs/req |  |
| up | 500m | go | 63059/s / 60172/s | 8.6 % / 3.0 % | 0.35 ms / 0.34 ms | 9.0 µs/req / 8.7 µs/req |  |
| up | 500m | node | 50188/s / 51261/s | 30.3 % / 26.7 % | 0.31 ms / 0.31 ms | 10.1 µs/req / 10.1 µs/req |  |
| up | 500m | odin-web-gnutls | 59796/s / 59635/s | 3.6 % / 5.1 % | 0.17 ms / 0.17 ms | 9.0 µs/req / 9.0 µs/req |  |
| up | 1000m | odin-web | 106511/s / 106671/s | 1.2 % / 0.1 % | 0.16 ms / 0.16 ms | 9.4 µs/req / 9.4 µs/req |  |
| up | 1000m | go | 114708/s / 114251/s | 1.2 % / 1.2 % | 0.28 ms / 0.28 ms | 8.7 µs/req / 8.7 µs/req |  |
| up | 1000m | node | 96530/s / 95641/s | 29.5 % / 30.2 % | 0.31 ms / 0.31 ms | 10.3 µs/req / 10.5 µs/req |  |
| up | 1000m | odin-web-gnutls | 110689/s / 112093/s | 1.4 %, busy / 1.3 % | 0.17 ms / 0.15 ms | 9.0 µs/req / 8.9 µs/req |  |
| up | 2000m | odin-web | 185168/s / 185550/s | 3.0 % / 4.3 % | 0.11 ms / 0.11 ms | 10.7 µs/req / 10.6 µs/req |  |
| up | 2000m | go | 122401/s / 125415/s | 1.6 % / 6.1 % | 1.22 ms / 1.14 ms | 9.1 µs/req / 9.2 µs/req |  |
| up | 2000m | node | 98844/s / 97885/s | 13.6 % / 13.5 % | 0.30 ms / 0.30 ms | 10.4 µs/req / 10.5 µs/req |  |
| up | 2000m | odin-web-gnutls | 174059/s / 169106/s | 1.4 % / 4.1 % | 0.11 ms / 0.12 ms | 11.2 µs/req / 11.4 µs/req |  |
| up | 3000m | odin-web | 208761/s / 203390/s | 0.9 % / 0.3 % | 0.10 ms / 0.11 ms | 11.2 µs/req / 11.6 µs/req |  |
| up | 3000m | go | 237842/s / 241994/s | 4.7 % / 1.9 % | 0.18 ms / 0.16 ms | 9.9 µs/req / 9.9 µs/req |  |
| up | 3000m | node | 99376/s / 98391/s | 11.7 % / 9.3 % | 0.30 ms / 0.30 ms | 10.2 µs/req / 10.4 µs/req |  |
| up | 3000m | odin-web-gnutls | 189684/s / 184897/s | 0.8 % / 3.6 % | 0.12 ms / 0.12 ms | 12.2 µs/req / 12.4 µs/req |  |
| up-new | 500m | odin-web | 2631/s / 2634/s | 0.5 % / 0.9 % | 53.69 ms / 53.69 ms | 191.2 µs/req / 191.5 µs/req |  |
| up-new | 500m | go | 2325/s / 2329/s | 0.3 % / 0.3 % | 54.76 ms / 54.87 ms | 216.3 µs/req / 216.5 µs/req |  |
| up-new | 500m | node | 1315/s / 1284/s | 4.3 % / 4.8 % | 57.96 ms / 57.57 ms | 383.8 µs/req / 393.7 µs/req |  |
| up-new | 500m | odin-web-gnutls | 2707/s / 2711/s | 0.4 % / 0.6 % | 53.49 ms / 53.51 ms | 185.4 µs/req / 186.6 µs/req |  |
| up-new | 1000m | odin-web | 5268/s / 5272/s | 0.2 % / 0.2 % | 3.17 ms / 3.22 ms | 189.7 µs/req / 189.5 µs/req |  |
| up-new | 1000m | go | 4657/s / 4662/s | 0.1 % / 0.2 % | 5.64 ms / 5.62 ms | 214.7 µs/req / 214.4 µs/req |  |
| up-new | 1000m | node | 2546/s / 2593/s | 3.8 % / 4.4 % | 12.00 ms / 11.63 ms | 392.5 µs/req / 385.4 µs/req |  |
| up-new | 1000m | odin-web-gnutls | 5366/s / 5386/s | 0.7 % / 0.2 % | 3.28 ms / 3.17 ms | 185.9 µs/req / 185.5 µs/req |  |
| up-new | 2000m | odin-web | 10292/s / 10316/s | 0.2 % / 0.5 % | 1.97 ms / 1.95 ms | 192.9 µs/req / 192.3 µs/req |  |
| up-new | 2000m | go | 8192/s / 8155/s | 2.7 % / 4.4 % | 5.09 ms / 5.16 ms | 226.1 µs/req / 225.3 µs/req |  |
| up-new | 2000m | node | 2605/s / 2644/s | 3.0 % / 7.7 % | 9.19 ms / 9.17 ms | 394.3 µs/req / 387.2 µs/req |  |
| up-new | 2000m | odin-web-gnutls | 10610/s / 10609/s | 0.7 % / 0.3 % | 2.00 ms / 2.15 ms | 187.1 µs/req / 186.9 µs/req |  |
| up-new | 3000m | odin-web | 14184/s / 14250/s | 1.4 % / 1.3 % | 1.70 ms / 1.74 ms | 192.0 µs/req / 191.9 µs/req |  |
| up-new | 3000m | go | 11373/s / 11290/s | 1.6 % / 0.7 % | 3.29 ms / 3.12 ms | 237.2 µs/req / 238.3 µs/req |  |
| up-new | 3000m | node | 2674/s / 2732/s | 6.3 % / 6.2 % | 8.53 ms / 8.65 ms | 384.1 µs/req / 376.8 µs/req |  |
| up-new | 3000m | odin-web-gnutls | 14342/s / 14012/s | 2.4 % / 0.4 % | 1.83 ms / 1.90 ms | 188.4 µs/req / 189.2 µs/req |  |
| download | 500m | odin-web | 1824.5 MB/s / 1793.2 MB/s | 12.5 % / 9.0 %, busy | 253.67 ms / 237.87 ms | 288 ms/GB / 294 ms/GB |  |
| download | 500m | go | 891.7 MB/s / 889.6 MB/s | 0.7 % / 0.8 % | 605.94 ms / 464.40 ms | 566 ms/GB / 572 ms/GB |  |
| download | 500m | node | 821.4 MB/s / 823.5 MB/s | 6.7 % / 14.4 % | 371.99 ms / 365.76 ms | 615 ms/GB / 616 ms/GB |  |
| download | 500m | odin-web-gnutls | 853.6 MB/s / 901.1 MB/s | 6.7 %, busy / 2.1 % | 399.90 ms / 396.07 ms | 594 ms/GB / 566 ms/GB |  |
| download | 1000m | odin-web | 3546.0 MB/s / 3496.2 MB/s | 5.1 % / 5.9 % | 90.42 ms / 93.76 ms | 281 ms/GB / 285 ms/GB |  |
| download | 1000m | go | 1734.2 MB/s / 1744.3 MB/s | 1.9 % / 2.1 % | 277.58 ms / 274.63 ms | 576 ms/GB / 573 ms/GB |  |
| download | 1000m | node | 1592.9 MB/s / 1644.3 MB/s | 4.9 % / 8.2 % | 185.06 ms / 170.70 ms | 628 ms/GB / 608 ms/GB |  |
| download | 1000m | odin-web-gnutls | 1690.3 MB/s / 1727.8 MB/s | 1.7 % / 2.1 % | 224.35 ms / 188.56 ms | 591 ms/GB / 579 ms/GB |  |
| download | 2000m | odin-web | 6033.3 MB/s / 6259.8 MB/s | 8.4 % / 2.5 % | 58.09 ms / 62.68 ms | 287 ms/GB / 289 ms/GB |  |
| download | 2000m | go | 3634.4 MB/s / 3678.6 MB/s | 4.2 % / 9.5 % | 129.48 ms / 109.64 ms | 518 ms/GB / 520 ms/GB |  |
| download | 2000m | node | 1797.0 MB/s / 1806.6 MB/s | 20.3 % / 4.5 % | 156.01 ms / 160.87 ms | 684 ms/GB / 686 ms/GB |  |
| download | 2000m | odin-web-gnutls | 3609.2 MB/s / 3560.1 MB/s | 12.4 % / 3.0 % | 84.69 ms / 99.00 ms | 537 ms/GB / 540 ms/GB |  |
| download | 3000m | odin-web | 8390.9 MB/s / 8030.6 MB/s | 6.9 % / 4.7 % | 43.98 ms / 43.67 ms | 282 ms/GB / 289 ms/GB |  |
| download | 3000m | go | 4922.6 MB/s / 4968.4 MB/s | 4.4 % / 3.9 % | 75.69 ms / 67.85 ms | 525 ms/GB / 531 ms/GB |  |
| download | 3000m | node | 1904.4 MB/s / 1889.8 MB/s | 7.2 % / 1.8 % | 150.25 ms / 153.31 ms | 686 ms/GB / 692 ms/GB |  |
| download | 3000m | odin-web-gnutls | 5291.9 MB/s / 4857.6 MB/s | 1.8 % / 13.9 % | 78.86 ms / 91.79 ms | 513 ms/GB / 512 ms/GB |  |
| upload | 500m | odin-web | 1117.2 MB/s / 1118.3 MB/s | 2.7 % / 0.8 % | 275.29 ms / 295.20 ms | 450 ms/GB / 456 ms/GB |  |
| upload | 500m | go | 743.4 MB/s / 743.9 MB/s | 0.6 % / 0.4 % | 1013.83 ms / 587.72 ms | 676 ms/GB / 677 ms/GB |  |
| upload | 500m | node | 460.6 MB/s / 454.9 MB/s | 4.9 % / 2.0 % | 602.33 ms / 659.04 ms | 1,095 ms/GB / 1,104 ms/GB |  |
| upload | 500m | odin-web-gnutls | 889.6 MB/s / 908.1 MB/s | 1.4 %, busy / 1.3 % | 359.46 ms / 363.72 ms | 566 ms/GB / 563 ms/GB |  |
| upload | 1000m | odin-web | 2212.4 MB/s / 2219.0 MB/s | 0.7 % / 0.4 % | 136.05 ms / 136.12 ms | 450 ms/GB / 449 ms/GB |  |
| upload | 1000m | go | 1479.9 MB/s / 1476.6 MB/s | 0.9 % / 0.3 % | 256.43 ms / 268.09 ms | 675 ms/GB / 677 ms/GB |  |
| upload | 1000m | node | 924.4 MB/s / 904.3 MB/s | 2.9 % / 3.0 % | 300.50 ms / 308.05 ms | 1,085 ms/GB / 1,108 ms/GB |  |
| upload | 1000m | odin-web-gnutls | 1784.4 MB/s / 1791.2 MB/s | 0.7 % / 0.6 % | 171.33 ms / 165.33 ms | 560 ms/GB / 558 ms/GB |  |
| upload | 2000m | odin-web | 3911.2 MB/s / 3832.5 MB/s | 11.0 % / 5.8 % | 86.08 ms / 96.12 ms | 465 ms/GB / 481 ms/GB |  |
| upload | 2000m | go | 2621.8 MB/s / 2635.2 MB/s | 2.4 % / 8.4 % | 137.42 ms / 220.13 ms | 701 ms/GB / 702 ms/GB |  |
| upload | 2000m | node | 1270.6 MB/s / 1260.5 MB/s | 3.8 % / 4.1 % | 216.47 ms / 218.76 ms | 1,174 ms/GB / 1,181 ms/GB |  |
| upload | 2000m | odin-web-gnutls | 3331.9 MB/s / 3339.2 MB/s | 2.0 % / 6.1 % | 114.04 ms / 106.33 ms | 575 ms/GB / 577 ms/GB |  |
| upload | 3000m | odin-web | 4785.3 MB/s / 4809.3 MB/s | 3.0 % / 1.3 % | 65.99 ms / 65.72 ms | 552 ms/GB / 564 ms/GB |  |
| upload | 3000m | go | 3547.9 MB/s / 3574.7 MB/s | 7.5 % / 4.7 % | 106.16 ms / 91.66 ms | 717 ms/GB / 717 ms/GB |  |
| upload | 3000m | node | 1349.5 MB/s / 1347.0 MB/s | 2.4 % / 2.4 % | 205.49 ms / 206.36 ms | 1,210 ms/GB / 1,212 ms/GB |  |
| upload | 3000m | odin-web-gnutls | 4392.3 MB/s / 4359.1 MB/s | 9.3 % / 4.7 % | 90.35 ms / 87.69 ms | 620 ms/GB / 634 ms/GB |  |

### `probe`

| load | CPUs | server | rate | spread | p99 | CPU | probe p99 | probe max | probes failed | bad |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| cpu | 500m | odin-web | 165/s / 165/s | 0.0 % / 0.0 % | 102.75 ms / 103.20 ms | 3,044.5 µs/req / 3,045.8 µs/req | 16.11 ms / 10.09 ms | 16.14 ms / 10.15 ms | 0 of 121 / 0 of 121 |  |
| cpu | 500m | go | 164/s / 164/s | 0.0 % / 0.0 % | 157.67 ms / 112.11 ms | 3,061.9 µs/req / 3,060.2 µs/req | 49.46 ms / 126.29 ms | 115.69 ms / 186.21 ms | 0 of 122 / 0 of 121 |  |
| cpu | 500m | node | 120/s / 120/s | 92.5 % / 93.3 % | 359.12 ms / 359.38 ms | 4,192.2 µs/req / 4,190.1 µs/req | 905.05 ms / 974.03 ms | 973.69 ms / 981.62 ms | 0 of 44 / 0 of 43 |  |
| cpu | 1000m | odin-web | 329/s / 329/s | 0.0 % / 0.3 % | 52.17 ms / 54.54 ms | 3,034.9 µs/req / 3,042.3 µs/req | 1.16 ms / 1.25 ms | 1.23 ms / 1.27 ms | 0 of 60 / 0 of 60 |  |
| cpu | 1000m | go | 327/s / 327/s | 0.3 % / 0.0 % | 61.06 ms / 61.05 ms | 3,054.4 µs/req / 3,053.3 µs/req | 59.21 ms / 58.80 ms | 63.04 ms / 59.93 ms | 0 of 61 / 0 of 61 |  |
| cpu | 1000m | node | 240/s / 239/s | 92.5 % / 92.9 % | 261.04 ms / 159.18 ms | 4,174.2 µs/req / 4,178.0 µs/req | 451.23 ms / 461.24 ms | 468.05 ms / 461.27 ms | 0 of 43 / 0 of 43 |  |
| slow | 500m | odin-web | 212/s / 213/s | 0.5 % / 0.0 % | 302.51 ms / 302.46 ms | 34.4 µs/req / 35.9 µs/req | 0.39 ms / 0.38 ms | 0.42 ms / 0.40 ms | 0 of 120 / 0 of 120 |  |
| slow | 500m | go | 213/s / 213/s | 0.0 % / 0.0 % | 302.35 ms / 302.39 ms | 33.8 µs/req / 33.9 µs/req | 0.39 ms / 0.39 ms | 0.41 ms / 0.41 ms | 0 of 120 / 0 of 120 |  |
| slow | 500m | node | 212/s / 212/s | 0.0 % / 0.5 % | 305.84 ms / 307.13 ms | 89.5 µs/req / 90.6 µs/req | 0.57 ms / 0.52 ms | 0.60 ms / 0.76 ms | 0 of 120 / 0 of 120 |  |
| slow | 1000m | odin-web | 213/s / 213/s | 0.0 % / 0.0 % | 302.65 ms / 302.48 ms | 34.9 µs/req / 35.3 µs/req | 0.37 ms / 0.38 ms | 0.38 ms / 0.41 ms | 0 of 120 / 0 of 120 |  |
| slow | 1000m | go | 213/s / 213/s | 0.0 % / 0.0 % | 302.82 ms / 302.40 ms | 33.6 µs/req / 34.3 µs/req | 0.39 ms / 0.38 ms | 0.41 ms / 0.41 ms | 0 of 120 / 0 of 120 |  |
| slow | 1000m | node | 212/s / 212/s | 0.5 % / 0.0 % | 305.41 ms / 305.54 ms | 88.1 µs/req / 88.9 µs/req | 0.49 ms / 0.57 ms | 0.54 ms / 0.66 ms | 0 of 120 / 0 of 120 |  |

### `uploads`

| load | CPUs | server | rate | spread | p99 | CPU | peak | bad |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| upload1m-64 | 500m | odin-web | 1304/s, 1367.3 MB/s / 1307/s, 1370.7 MB/s | 0.1 % / 1.1 % | 105.69 ms / 104.69 ms | 367 ms/GB / 365 ms/GB | 57 MiB / 57 MiB |  |
| upload1m-64 | 500m | go | 1180/s, 1237.8 MB/s / 1184/s, 1241.8 MB/s | 0.2 % / 0.7 % | 92.92 ms / 93.02 ms | 405 ms/GB / 403 ms/GB | 35 MiB / 37 MiB |  |
| upload1m-64 | 500m | node | 649/s, 681.0 MB/s / 641/s, 672.5 MB/s | 3.2 % / 5.7 % | 154.51 ms / 157.03 ms | 737 ms/GB / 746 ms/GB | 135 MiB / 134 MiB |  |
| upload1m-64 | 1000m | odin-web | 2584/s, 2709.6 MB/s / 2560/s, 2684.6 MB/s | 0.5 % / 0.7 % | 53.82 ms / 56.61 ms | 369 ms/GB / 372 ms/GB | 50 MiB / 51 MiB |  |
| upload1m-64 | 1000m | go | 2360/s, 2474.2 MB/s / 2347/s, 2461.2 MB/s | 0.3 % / 0.3 % | 43.64 ms / 43.49 ms | 404 ms/GB / 406 ms/GB | 37 MiB / 38 MiB |  |
| upload1m-64 | 1000m | node | 1258/s, 1318.8 MB/s / 1278/s, 1339.8 MB/s | 2.7 % / 2.6 % | 62.01 ms / 59.92 ms | 758 ms/GB / 746 ms/GB | 134 MiB / 140 MiB |  |
| upload1m-64 | 2000m | odin-web | 4737/s, 4967.3 MB/s / 4698/s, 4926.4 MB/s | 1.5 % / 0.9 % | 27.01 ms / 29.27 ms | 395 ms/GB / 395 ms/GB | 46 MiB / 46 MiB |  |
| upload1m-64 | 2000m | go | 3660/s, 3837.7 MB/s / 3657/s, 3835.2 MB/s | 1.5 % / 7.4 % | 64.55 ms / 65.96 ms | 429 ms/GB / 428 ms/GB | 40 MiB / 40 MiB |  |
| upload1m-64 | 2000m | node | 2652/s, 2781.1 MB/s / 2633/s, 2761.1 MB/s | 5.1 % / 2.2 % | 40.22 ms / 36.34 ms | 683 ms/GB / 685 ms/GB | 173 MiB / 165 MiB |  |
| upload1m-64 | 3000m | odin-web | 6737/s, 7064.2 MB/s / 6617/s, 6938.3 MB/s | 1.8 % / 2.6 % | 19.57 ms / 19.55 ms | 412 ms/GB / 418 ms/GB | 45 MiB / 46 MiB |  |
| upload1m-64 | 3000m | go | 5484/s, 5750.8 MB/s / 5339/s, 5598.9 MB/s | 1.4 % / 1.6 % | 56.50 ms / 54.04 ms | 440 ms/GB / 439 ms/GB | 44 MiB / 44 MiB |  |
| upload1m-64 | 3000m | node | 2874/s, 3013.1 MB/s / 2872/s, 3011.8 MB/s | 2.8 % / 3.4 % | 30.10 ms / 28.92 ms | 709 ms/GB / 704 ms/GB | 149 MiB / 147 MiB |  |
| upload1m-256 | 500m | odin-web | 1291/s, 1353.6 MB/s / 1302/s, 1364.9 MB/s | 1.9 % / 0.8 % | 283.60 ms / 277.87 ms | 370 ms/GB / 369 ms/GB | 189 MiB / 177 MiB |  |
| upload1m-256 | 500m | go | 1181/s, 1238.6 MB/s / 1181/s, 1237.9 MB/s | 0.3 % / 0.6 % | 297.21 ms / 298.24 ms | 406 ms/GB / 406 ms/GB | 155 MiB / 156 MiB |  |
| upload1m-256 | 500m | node | 578/s, 605.9 MB/s / 569/s, 596.4 MB/s | 0.6 % / 0.6 % | 869.60 ms / 689.01 ms | 828 ms/GB / 840 ms/GB | 250 MiB / 242 MiB |  |
| upload1m-256 | 1000m | odin-web | 2570/s, 2694.7 MB/s / 2552/s, 2676.0 MB/s | 0.6 % / 0.7 % | 139.42 ms / 132.46 ms | 371 ms/GB / 374 ms/GB | 177 MiB / 183 MiB |  |
| upload1m-256 | 1000m | go | 2284/s, 2394.6 MB/s / 2275/s, 2385.8 MB/s | 0.3 % / 0.2 % | 149.20 ms / 149.99 ms | 418 ms/GB / 419 ms/GB | 118 MiB / 119 MiB |  |
| upload1m-256 | 1000m | node | 1117/s, 1171.0 MB/s / 1137/s, 1191.9 MB/s | 1.7 % / 0.9 % | 281.72 ms / 372.34 ms | 854 ms/GB / 839 ms/GB | 240 MiB / 252 MiB |  |
| upload1m-256 | 2000m | odin-web | 4831/s, 5065.3 MB/s / 4747/s, 4978.0 MB/s | 1.4 % / 3.2 % | 71.95 ms / 73.45 ms | 392 ms/GB / 395 ms/GB | 168 MiB / 182 MiB |  |
| upload1m-256 | 2000m | go | 3668/s, 3845.8 MB/s / 3628/s, 3803.8 MB/s | 5.5 % / 3.4 % | 232.31 ms / 258.61 ms | 447 ms/GB / 444 ms/GB | 126 MiB / 139 MiB |  |
| upload1m-256 | 2000m | node | 2136/s, 2239.8 MB/s / 2118/s, 2220.6 MB/s | 1.9 % / 3.4 % | 265.98 ms / 178.57 ms | 801 ms/GB / 806 ms/GB | 278 MiB / 280 MiB |  |
| upload1m-256 | 3000m | odin-web | 6459/s, 6772.7 MB/s / 6729/s, 7055.7 MB/s | 1.9 % / 0.9 % | 55.16 ms / 53.74 ms | 424 ms/GB / 415 ms/GB | 166 MiB / 162 MiB |  |
| upload1m-256 | 3000m | go | 5082/s, 5328.5 MB/s / 5120/s, 5368.5 MB/s | 5.0 % / 1.3 % | 283.89 ms / 256.78 ms | 461 ms/GB / 460 ms/GB | 136 MiB / 136 MiB |  |
| upload1m-256 | 3000m | node | 2451/s, 2569.6 MB/s / 2440/s, 2559.0 MB/s | 0.6 % / 1.4 % | 261.88 ms / 314.13 ms | 826 ms/GB / 820 ms/GB | 259 MiB / 248 MiB |  |

### `hello`, each server on all the servers' cpus

| load | CPUs | server | rate | spread | p99 | CPU | bad |
| --- | --- | --- | --- | --- | --- | --- | --- |
| hello-16 | 2000m | odin-web | 218951/s / 215619/s | 2.8 % / 0.3 % | 0.09 ms / 0.09 ms | 9.1 µs/req / 9.2 µs/req |  |
| hello-16 | 2000m | go | 206847/s / 209004/s | 0.9 % / 1.6 % | 0.21 ms / 0.21 ms | 9.6 µs/req / 9.5 µs/req |  |
| hello-64 | 2000m | odin-web | 217563/s / 215495/s | 1.1 % / 1.0 % | 0.34 ms / 0.35 ms | 9.1 µs/req / 9.2 µs/req |  |
| hello-64 | 2000m | go | 204759/s / 208510/s | 1.7 % / 1.4 % | 0.89 ms / 0.84 ms | 9.6 µs/req / 9.5 µs/req |  |
