# The proxy suite

`run-step.ela proxy` measures what odin-web's reverse proxy, `web_reverse`, costs a request: the same
server is measured direct and through the proxy, over HTTP, HTTPS and WebSockets, at a pod's
500m. Every answer is checked against its request, so the suite is also a test under load: it
fails when any run had a wrong, cut or dropped answer, once every run's figures are written.

```sh
run-step.ela proxy                     # every load, HTTP and HTTPS, at 500m
run-step.ela proxy SCHEMES=http        # one scheme
run-step.ela proxy LOADS="hello ws"    # some loads
run-step.ela proxy INFLIGHT=64         # some numbers in flight
run-step.ela proxy QUOTAS="50 100"     # some pod sizes, in percent of a CPU
run-step.ela proxy PORT=18490          # another port for proxy-echo; proxy-front takes the next
```

![How the proxy suite is wired](../diags/proxy.svg)

## The programs

| program | source | does |
|---|---|---|
| proxy-echo | `proxy/echo` | the server measured, odin-web at its defaults: `GET /` answers `up`; `GET /w/...` answers `hello <path> from <address>`; `POST /echo` answers its body, up to 1 MiB; `/ws` is a WebSocket whose every message comes back as it came, on the server's loop (`handle_websocket_events`), no limit on the rate |
| proxy-front | `proxy/front` | the proxy: every request forwarded to proxy-echo with `web_reverse.proxy`, as a front for another program's pages forwards it: `send = .All`, `forwarded = .Write`, `upgrade = .Relay`. The body, the relay's message rate and its life are lifted where a load would meet them. The WebSockets one address may hold are 256, not the server's 64, as the load client is one address. One `web_client` holds 512 connections to the upstream |

Both call `web_http.memory_return_large()` first in `main`. Over HTTPS proxy-front ends TLS and
asks proxy-echo over plain HTTP, as a front does; direct, proxy-echo serves HTTPS itself.

## Method

| | |
|---|---|
| CPU limit | each program in a transient systemd user service of its own, `CPUQuota` 50% (`500m`, `QUOTAS` names others); proxied, proxy-echo and proxy-front each have 500m |
| CPUs | as in the servers suite ([SERVERS.md](SERVERS.md), Method): proxy-echo on the first of `SERVER_CPUS` its quota needs, proxy-front on the next, at 500m cpus 0 and 2 |
| Client | `client/` on `CLIENT_CPUS` (8-15), closed-loop, with `-check`: an answer whose body is not its request's counts bad beside one not 200, cut short or not given; `-why` writes each to `build/logs/<file>-<way>-<scheme>-<quota>-<load>-<k>-<run>.why`, kept only for a run with bad answers |
| CPU | each service's `cpu.stat` `usage_usec` before and after each run: the server's, and proxied the proxy's apart from it |
| Machine | the file's first line and each run's `other_pct` and `mhz`, and the check before the suite, as in the servers suite ([SERVERS.md](SERVERS.md), A quiet machine) |
| Order | for each pod size and scheme: direct, proxy-echo alone; then proxied, proxy-echo and proxy-front, started afresh. Each load and number in flight runs a warm-up of a tenth of a run, then three measured runs |

The loads, each at 16 and 64 in flight:

| load | request | each run |
|---|---|---|
| `hello` | `GET /w/<k>`, `k` random; the body must begin `hello /w/<k> from ` | 100,000 |
| `echo` | `POST /echo`, 16 KiB from a random place in a random buffer; the same bytes back | 20,000 |
| `ws` | a WebSocket a sender, kept open: a 1 KiB binary message from a random place, its echo compared; a socket that fails is counted bad and opened again | 100,000 messages |

An answer meant for another request, a body cut or swapped, a socket closed under load: each
shows as a bad answer, since no two requests expect the same bytes back.

## Reading the table

Each run is a line of `results/proxy/<UTC minute>.tsv` (`RESULTS` names another folder, README,
Running it); the table puts the median run of each way, by rate, side by side:

| figure | what it is |
|---|---|
| direct, proxied | requests (or WebSocket messages) answered a second |
| kept | the proxied rate as a share of the direct |
| spread | each way's three rates, the fastest less the slowest over the median; `busy` when any met other work on the servers' cores |
| p50, p99 | from sending to the end of the answer, at the client, direct and proxied |
| server CPU | proxy-echo's CPU time a request, in the proxied run |
| proxy CPU | proxy-front's CPU time a request: what the proxy costs, beside the server's |
| bad | wrong, cut or dropped answers in the two runs; the suite fails on any |
