# deploy

The parts of the broker's stack. The stack itself is `compose.yaml` at the repo root, set by `.env` and keeping
everything under `volumes/`; `docs/product/infrastructure/run-a-broker.md` explains it.

| Path | What |
| --- | --- |
| `compose/` | One file a service, included by the root `compose.yaml`: the web app's web server, Postgres, OpenBao (server, init, Agent), SeaweedFS (profile `seaweedfs`), LiveKit in dev mode (profile `livekit`), Prometheus (profile `metrics`); `https.yaml` (added by `COMPOSE_FILE` for a domain) has the broker serve HTTPS itself on ports 80 and 443, its certificate from Let's Encrypt |
| `openbao/` | OpenBao's server and Agent config and `bootstrap.sh`; `e2e/compose.yaml` uses them too |
| `scripts/` | `configure.sh` (writes `.env`, `volumes/` and the seal key, builds the daemon downloads, then starts the stack; `--smtp`, `--github-app`), `doctor.sh` (ends on the broker's first-run list), `secret.sh` (fills the broker's secrets in OpenBao), `clear-data.sh` |
| `docker/` | `broker.Dockerfile` (the broker's image: the Go binary alone) and `web.Dockerfile` (the web app's: the build behind nginx). Build context is the repo root; each has its own `.dockerignore` |
| `prometheus/prometheus.yml` | What the `metrics` profile's Prometheus scrapes: the broker's metrics listener |
| `web/nginx.conf` | How the web app's files are served: compressed once, hashed files cached for good, every app path falls back to the page |

```sh
mise run configure     # once on a new computer, and again whenever: it only fills what is missing
mise run up            # build and start; down, logs [service], doctor
mise run downloads     # the daemons machines download (configure builds them when the folder is empty)
mise run setup-link    # the link that claims the broker, while it has no owner
mise run configure --github-app   # the broker's GitHub App from GitHub's manifest flow (one-use link)
mise run clear-data    # start over: volumes/ moves to volumes/_backups/
```

- No real secret in the repo. `.env` and `volumes/` are ignored by git; `.env.example` holds no values.
- One broker a database, ever. The e2e tests never use this stack: they start `e2e/compose.yaml`.
- Pin every image to an exact version. Read OpenBao's release notes before moving its pin: seals change between
  minor versions.
- A change to the stack ships with its page in `docs/product/infrastructure/run-a-broker.md`, and is started once for real with
  `mise run configure` before it is pushed (`docker compose config` proves little).
