# benchmarks

benchmarks measures programs alike, each suite under one load client and its own rules: odin-web's
server beside Go's net/http and Node's http, held to the CPU a Kubernetes pod's limit sets;
odin-web's reverse proxy against the same server direct; a template engine; and the same small
jobs in bash, Python and ela.

## Running it

```sh
run-step.ela build          # every program measured, the client and the seed data
run-step.ela servers        # odin-web's server beside Go's and Node's
run-step.ela proxy          # odin-web's reverse proxy against the same server direct
run-step.ela templates      # a template engine rendering one template many times
run-step.ela language       # the same small jobs in bash, Python and ela
run-step.ela all            # every suite in turn
run-step.ela proxy SMOKE=1  # a hundredth of each load, one run, to see a suite work
ela scripts/run-passes.ela e8   # the servers suite twice on a held desk: a table's figures
ela scripts/passes-table.ela results/servers/pass-1 results/servers/pass-2   # the passes' tables
```

| suite | measures | settings | reference |
|---|---|---|---|
| `servers` | odin-web, Go and Node: hello, SQLite, files, HTTPS, probes and uploads, at 500m to 3000m | `PARTS`, `SERVERS`, `QUOTAS`, `INFLIGHT`, `PORT`, `SERVER_CPUS`, `CLIENT_CPUS`, `AWAKE_CPU`, `BUSY_OK`, `PERF_STAT`, `PERF_EVENTS` | [docs/SERVERS.md](docs/SERVERS.md) |
| `proxy` | `web_reverse` against the same server direct, over HTTP, HTTPS and WebSockets, at 500m: rate, p50, p99 and CPU, every answer checked | `SCHEMES`, `LOADS`, `QUOTAS`, `INFLIGHT`, `PORT`, `SERVER_CPUS`, `CLIENT_CPUS`, `AWAKE_CPU`, `BUSY_OK` | [docs/PROXY.md](docs/PROXY.md) |
| `templates` | odin-text's `text_template` rendering one template | | [docs/TEMPLATES.md](docs/TEMPLATES.md) |
| `language` | start-up, file modes and additions in bash, Python and ela | `MEASURED_ELA` | [docs/LANGUAGE.md](docs/LANGUAGE.md) |

Each suite builds first, then runs through project-templates' `scripts/run-heavy-job.ela`, which takes one of its
slots and leaves the others to other jobs. The servers and proxy suites refuse to start while
other work holds the servers' cores, and record the machine with each run (docs/SERVERS.md, A
quiet machine). `scripts/run.ela` holds a lock for the
whole run (`$XDG_RUNTIME_DIR/benchmarks.lock`, `BENCHMARKS_LOCK` names another), so a second run,
from any checkout, waits its turn and says so: two runs at once share the port and the cpus, and
neither's numbers would hold. A table's figures come from `scripts/run-passes.ela`, which holds
the desk for each pass and leaves a gap between two for whoever shares it (docs/SERVERS.md,
Passes on a held desk); the servers suite's figures are in [docs/RESULTS.md](docs/RESULTS.md),
and what was settled and why is in [docs/DECISIONS.md](docs/DECISIONS.md).

odin-web is built from `ODIN_WEB_DIR`, `$UNAUTHED_IO_ROOT/odin-web` unless set, so a worktree
under test is `run-step.ela servers ODIN_WEB_DIR=$UNAUTHED_IO_ROOT/wk-odin-web-topic`. Its collections
are the source checkouts `UNAUTHED_IO_ROOT` names. Go and Node come from `PATH`; Go fetches
mattn/go-sqlite3.

Every suite takes these settings as well:

| setting | names | unless set |
|---|---|---|
| `BIN` | the folder `build` writes every program and the seed's data to, and the suites run them from | `build/` |
| `RESULTS` | the folder of the results files, a folder a suite below it, a smoke run's too | `results/`, and `build/smoke/` for a smoke run |
| `ODIN` | the Odin compiler `build` builds with | `fitz` on `PATH` |
| `ELA` | the ela `scripts/run.ela` runs itself under, with the lock held | `ela` on `PATH` |
| `SMOKE` | `1`: a hundredth of each load, one run, no warm-up | a full run |

A path that is not absolute is below the checkout's top. So two compilers' builds sit side by
side, and one checkout runs each in turn:

```sh
run-step.ela build ODIN=/opt/odin-a/odin BIN=build/a
run-step.ela build ODIN=/opt/odin-b/odin BIN=build/b
run-step.ela servers BIN=build/a RESULTS=build/a-results
```

## Results

| path | holds |
|---|---|
| `results/servers/<UTC minute>-<part>.tsv` | one run of a servers part, a line a measured run |
| `results/servers/pass-<n>/` | the passes docs/RESULTS.md's tables come from, a folder a pass, each file as its run wrote it |
| `results/servers/<UTC minute>-<part>-<server>-<quota>.perf` | with `PERF_STAT=1`, `perf stat`'s counts for one server at one pod size |
| `results/<suite>/<UTC minute>.tsv` | one run of the proxy, templates or language suite |
| `build/smoke/<suite>/` | the same for a run with `SMOKE=1`, never tracked |
| `build/logs/` | each server's standard error, and the client's account of each bad answer |

A run that starts in the minute of the last one's file names its own to the second, and one in
the same second as well adds `-2`, `-3` after the stamp; a run never overwrites a results file,
and stops when one is there already. A servers run under `PERF_STAT=1` writes each server's counts
beside its results file (docs/SERVERS.md, Counting with `perf`). A file's
first line, after `#`, names the machine's governor, energy preference, turbo, cpus, the cpu
kept awake and the load average; a servers file's `# made` lines after it name each server's
version and program; the next line names its columns; each suite's reference says what
they hold and how its table reads them.

## Layout

| folder | holds |
|---|---|
| `client/` | the load client, on Go's standard library alone: HTTP loads, a WebSocket load, `-check`, `-probe`, `-mem`, `-wait` |
| `seed/` | the servers suite's data and the HTTPS certificate |
| `servers/` | the servers suite's programs, and its slow upstream |
| `proxy/` | the proxy suite's server, `echo`, and proxy, `front` |
| `templates/` | the templates suite's programs |
| `language/` | the language suite's programs |
| `scripts/` | `run.ela` and a file a suite, `bench.ela` with what they share, `run-passes.ela` and `passes-table.ela` for a table's passes, and the tests `check` runs: `test-lock.ela`, the lock's, `test-settings.ela`, the settings', and `test-tables.ela`, the tables' |
| `diags/` | the diagrams ([diags/README.md](diags/README.md)) |

## Licence

BSD-3-Clause. See [LICENSE](LICENSE).
