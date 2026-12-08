# deploy

Two compose stacks for the broker and what it needs. `docs/product/run-a-broker.md` explains both.

| Path | What |
| --- | --- |
| `compose.yaml` | Dev stack: Postgres, SeaweedFS (S3), OpenBao, LiveKit on localhost ports with placeholder secrets; the broker itself under the `app` profile |
| `prod/` | Production stack: `compose.yaml` includes one file a subsystem from `prod/compose/`; `setup.sh` writes `.env` and the seal key; `compose.sh` is `docker compose` with SeaweedFS left out when `.env` names your own S3 |
| `openbao/` | OpenBao's server and Agent config and `bootstrap.sh`, shared by both stacks |
| `docker/broker.Dockerfile` | The broker's image: target `broker` (binary) or `broker-web` (with the web app). Build context is the repo root |

```sh
mise run //deploy:up            # dev services (the e2e tests start what they need themselves)
mise run //deploy:app           # plus the broker in a container
mise run //deploy:down
mise run //deploy:prod:setup    # production, once; then set BROKER_HOST in prod/.env
mise run //deploy:prod:downloads
mise run //deploy:prod:up
```

- No real secret in this folder. `compose.yaml` holds placeholders only; `prod/.env` and `prod/volumes/` are ignored by
  git and never committed.
- The dev broker container uses its own database (`broker`). Two brokers never share one.
- Pin every image to an exact version. Read OpenBao's release notes before moving its pin: seals change between
  minor versions.
- A change to a stack ships with its page in `docs/product/run-a-broker.md`, and is started once for real before it
  is pushed (`docker compose config` proves little).
