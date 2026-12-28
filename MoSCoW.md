# MoSCoW: web-benchmark

Prioritisation by **Must / Should / Could / Won't have** (the lower-case Os make it
pronounceable). This is the **scope** document, and it holds only what is **still open**: an
item leaves this file the moment it ships. Nothing here records work done: `git log` is for
that.

An empty band means that band is finished, not that it was never populated.

## Must have

- Nothing.

## Should have

- **A baseline of the new suites.** The proxy, templates and language suites have no measured
  run in `results/`.

## Could have

- **More servers.** Tomcat, FastAPI on `uvicorn`, Flask on `gunicorn`: each a folder under
  `servers/` answering the same routes.
- **One request at a time, every load.** The SQLite and file loads at 1 in flight too, as the
  `one` part runs the hello handler.
- **More templates.** odin-web's `web_template` beside odin-text's `text_template`, and ela's
  `template.render`, on the same data.
- **More language cases.** Text, maps and calls, as ela's own `bench/` holds them.
- **Other proxies beside web_reverse.** nginx, Caddy and Go's `httputil.ReverseProxy` in front
  of the same proxy-echo, under the same checks.

## Won't have (this time)

- **A real cluster.** The quota is the cgroup's, on one machine over loopback; a pod on a node
  adds the container network and its neighbours, which this does not measure.
