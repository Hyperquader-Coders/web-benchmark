# The templates suite

`run-step.ela templates` measures a template engine rendering one template many times. It holds one
template and one engine.

| template | source | measures |
|---|---|---|
| text | `templates/text` | odin-text's `text_template`: an order's mail, a greeting, a line for each of 20 items with an `% if` on each, and a total, 680 bytes; compiled once, rendered 100,000 times into one buffer emptied before each render |

The program runs on one CPU (`taskset -c 2`), with no CPU quota, which would only add the
throttling's own pauses: a warm-up of a tenth, then three runs. Each render's output is checked
against the first, so a render that differs fails the run.

Each run is a line of `results/templates/<UTC minute>.tsv` (`RESULTS` names another folder,
README, Running it): renders a second, nanoseconds a
render and the bytes a render writes. The table shows the median run, by rate.

A template joins as a folder under `templates/` whose program takes the number of renders and
prints `<renders>/s ns <ns> bytes <bytes>`, its build in build.ela's `ODIN_PROGRAMS`, and its
run in `scripts/templates.ela`.
