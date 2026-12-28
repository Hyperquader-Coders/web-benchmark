# The language suite

`run-step.ela language` runs the same small jobs in bash, Python and ela, and compares their wall
time. `MEASURED_ELA=<path>` measures another ela; unless set, the suite measures `ELA`, the ela
that runs the suite, or else the one on `PATH`.

| case | bash | Python | ela |
|---|---|---|---|
| start-up | `bash -c ''` | `python3 -c ''` | `ela -c ''` |
| file modes: the mode of one file, 1,000 times | `language/modes.sh`, `stat -c %a` | `language/modes.py`, `os.stat` | `language/modes.ela`, `file.mode` |
| additions: the whole numbers below 1,000,000 added up | `language/sum.sh` | `language/sum.py` | `language/sum.ela` |

Each case's three programs run turn about, 15 rounds, on one CPU (`taskset -c 2`), in a fresh
folder holding the empty file `f`. Each round is a line of `results/language/<UTC minute>.tsv`
(`RESULTS` names another folder, README, Running it), in milliseconds; the table shows each
program's median.

The bash programs stay bash: bash is what they measure.
