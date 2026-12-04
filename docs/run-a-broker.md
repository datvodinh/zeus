# Run a broker

One broker serves the apps and the machines of its workspaces, each with one owner and apart from the others
([overview.md](overview.md#tenancy)). A deployment is the `broker` binary, Postgres, the built web app, daemon
downloads, and optionally LiveKit for live screens. There is no coordinator to deploy: each project's coordinator
runs in the daemon of one of your paired machines ([coordinator.md](coordinator.md#the-coordinator-machine)).

```mermaid
flowchart LR
  phone([Apps]) -- HTTPS --> tls[TLS proxy or tunnel<br/>Cloudflare Tunnel, Caddy, nginx, tailscale serve]
  tls -- HTTP --> http["broker HTTP listener<br/>BROKER_HTTP_ADDR"]
  m([Machines]) -- "TLS 1.3 + client cert (direct, no TLS termination)" --> dl["broker daemon listener<br/>BROKER_DAEMON_ADDR"]
  m -. "or the same TLS inside a WebSocket (/v1/via)" .-> tls
  http -. "hands /v1/via connections over" .-> dl
  http --- pg[(Postgres)]
  dl --- pg
  http -.-> lk[LiveKit]
  m -.-> lk
```

## Build

```sh
mise install
mise run //deploy:up                       # Postgres (127.0.0.1:54329), MinIO, LiveKit (127.0.0.1:7880)
go build -o bin/ ./services/cmd/...        # broker, daemon, release
pnpm --filter @app/client wasm && pnpm --filter client build   # web app in apps/client/dist
```

Build daemons for each OS and architecture you pair into one downloads folder, named `daemon-<os>-<arch>[.exe]`
(`GOOS=darwin GOARCH=arm64 go build -o downloads/daemon-darwin-arm64 ./services/cmd/daemon`, and so on). For
self-update, build them with the version and release key and sign the folder ([machines.md](machines.md#self-update)).

## Broker

| Flag | Env | Default | Meaning |
| --- | --- | --- | --- |
| `-data` | `BROKER_DATA_DIR` | `./data` | Keys, tokens and the blob store |
| `-db` | `DATABASE_URL` | the dev Postgres | Postgres URL |
| `-migrate` | `BROKER_MIGRATE` | `1` | Run migrations on start |
| `-http` | `BROKER_HTTP_ADDR` | `127.0.0.1:8080` | App, auth and coordinator listener (plain HTTP) |
| `-daemon` | `BROKER_DAEMON_ADDR` | `127.0.0.1:8443` | Pairing and daemon listener (TLS from the broker CA) |
| `-public-url` | `BROKER_PUBLIC_URL` | `http://localhost:8080` | The app's origin; also the passkey relying party and OAuth redirect base |
| `-daemon-url` | `BROKER_DAEMON_URL` | `https://localhost:8443` | How machines reach the daemon listener; its host goes in the server cert. `via+https://<public host>` has them come in through the public address ([Machines through the public address](#machines-through-the-public-address)) |
| `-web` | `BROKER_WEB_DIR` | none | Built web app served at `/`, gzipped, with the hashed files under `/assets/` cached for good ([apps.md](apps.md#web-app)) |
| `-downloads` | `BROKER_DOWNLOAD_DIR` | none | Daemon binaries and the signed release for the install scripts |
| `-heartbeat` | `BROKER_HEARTBEAT` | `15s` | Daemon heartbeat; two missed = offline |
| `-move-after` | `BROKER_MOVE_AFTER` | `1m` | Move runs off a machine offline this long |
| `-approval-ttl` | `BROKER_APPROVAL_TTL` | `30m` | How long an approval waits before it expires as a deny |
| `-relay-timeout` | `BROKER_RELAY_TIMEOUT` | `15s` | How long a project's computer has to answer a call the broker relays to it |
| `-records-on-host` | `BROKER_RECORDS_ON_HOST` | on | Keep a project's records on the computer chosen for its coordinator instead of in the broker's database, and carry the projects the broker holds to theirs ([architecture.md](architecture.md#a-project-on-its-computer)). `-records-on-host=false` or `BROKER_RECORDS_ON_HOST=0` keeps the projects the broker still holds where they are and creates new ones in the broker. There is no way back: a project that went to a computer stays there. A new project you named no computer for starts on the computer its coordinator would take; with no computer that can take it, or one that cannot open a database, the project stays with the broker until one connects, then goes there |
| `-backup-every` | `BROKER_BACKUP_EVERY` | `10m` | Back up a project that changed at most this often, once a backup key is set ([architecture.md](architecture.md#the-sealed-backup)) |
| `-standby-after` | `BROKER_STANDBY_AFTER` | `2m` | A project's standby computer takes it over once its own computer was away this long ([architecture.md](architecture.md#the-standby-takes-over)) |
| `-standby-every` | `BROKER_STANDBY_EVERY` | `30s` | Copy a project that changed to its standby computer at most this often ([architecture.md](architecture.md#the-standbys-copy)) |
| `-retention` | `BROKER_RETENTION` | `720h` | Keep superseded deltas and terminal chunks this long; after it a stream is shrunk to what it folds to ([architecture.md](architecture.md#streams)) |
| `-schedule-jitter` | `BROKER_SCHEDULE_JITTER` | `1m` | Random delay for schedules due on the hour |
| `-schedule-retry` | `BROKER_SCHEDULE_RETRY` | `30s` | Delay before retrying a failed scheduled run |
| `-checkpoint-max` | `BROKER_CHECKPOINT_MAX_BYTES` | 200 MiB | Largest checkpoint a move carries |
| `-pull-poll` | `BROKER_PULL_POLL` | `1m` | Ask GitHub about an open pull request this often while an app shows a chat or thread that names it |
| `-pull-idle` | `BROKER_PULL_IDLE` | `10m` | The same otherwise |
| `-checkpoint-keep` | `BROKER_CHECKPOINT_KEEP` | `168h` | Keep a resolved thread's checkpoints this long |

Optional features read the environment only:

- Email codes: `BROKER_SMTP_URL`, `BROKER_MAIL_FROM`. Without SMTP, codes go to `<data>/mail-outbox.jsonl`.
- GitHub sign-in and the GitHub App: `BROKER_GITHUB_CLIENT_ID`, `BROKER_GITHUB_CLIENT_SECRET`, `BROKER_GITHUB_APP_ID`,
  `BROKER_GITHUB_APP_KEY_FILE` (and `BROKER_GITHUB_WEB_URL`, `BROKER_GITHUB_API_URL` for GitHub Enterprise or tests).
  The App needs Contents and Pull requests (read and write), and Checks and Commit statuses (read) to show a pull
  request's checks; without the last two everything else works and the apps leave the checks out.
- Live screens: `BROKER_LIVEKIT_URL`, `BROKER_LIVEKIT_API_KEY`, `BROKER_LIVEKIT_API_SECRET`.
- Sign in with Apple: `BROKER_APPLE_CLIENT_ID`, `BROKER_APPLE_TEAM_ID`, `BROKER_APPLE_KEY_ID`, `BROKER_APPLE_KEY_FILE`.
- Native apps: `BROKER_APPLE_APP_IDS` (team-prefixed bundle ids, comma separated) for passkeys and the app handoff,
  and `BROKER_APNS_KEY_FILE`, `BROKER_APNS_KEY_ID`, `BROKER_APNS_TEAM_ID` for push.

Keep these in an env file outside the repo and point the `*_FILE` variables at keys stored outside it too.

Run exactly **one broker process per database**: connected sockets, approval waiters and screen state live in memory
([architecture.md](architecture.md#inside-the-broker)).

## Coordinator

The broker runs no coordinator. Each project's coordinator runs in the daemon of one of your paired machines, so
there is nothing to start here: pair a machine ([machines.md](machines.md)) that has the host harness CLIs
(`claude` at least) on its `PATH`. See [coordinator.md](coordinator.md#the-coordinator-machine).

## First owner

With no owner yet, the broker logs a setup link (`<public-url>/#setup=…`). Opening it claims the workspace. Anyone who
can read the log or the data folder can claim it, so keep both private and never share the link. Register a passkey
right after: until you have one, production approvals need no step-up.

## TLS and reaching it from phones

- The **HTTP listener** speaks plain HTTP. Put a TLS proxy in front of it and set `-public-url` to the HTTPS origin.
  Passkeys and the native apps need HTTPS.
- The **daemon listener** must be reached **directly**, or through a TCP pass-through, never a TLS-terminating
  proxy: machines present client certificates that only the broker can check. Set `-daemon-url` to the host and port
  machines use; that host is written into the listener's certificate. Where no second port can be opened, machines
  come in through the public address instead, with the same TLS inside a WebSocket (below).

### Machines through the public address

When only the public address is open (a tunnel, or a proxy you cannot give a second port), set
`-daemon-url via+https://<public host>`. The broker then also takes machines at `GET /v1/via` on the HTTP listener:
a machine opens a WebSocket there and runs inside it the same TLS 1.3 connection it would run on the daemon port.
The daemon listener's server handles it, so the certificates and every check are the ones of the daemon port.

```mermaid
sequenceDiagram
  participant D as Daemon
  participant P as Tunnel or proxy (ends the outer TLS)
  participant H as Broker HTTP listener
  participant L as Broker daemon listener's server
  D->>P: wss://public host/v1/via (web certificate)
  P->>H: WebSocket, plain HTTP
  H->>L: hands the connection over
  D->>L: TLS 1.3 inside the WebSocket: broker CA, machine certificate
  D->>L: /v1/pair, /v1/daemon, transfers, as on the daemon port
```

- **What the tunnel can see or do:** the address, sizes and timing. The inner connection is between the machine and
  the broker, with the workspace's CA on both ends, so the tunnel reads nothing a machine sends and cannot stand in
  for a machine or for the broker.
- **No sign-in on `/v1/via`:** it is the daemon port by another road, and that port asks for none either. A
  connection that is not that TLS gets nothing. The broker carries at most 4096 of them at once.
- **The daemon port stays:** machines whose URL is the port keep working (the broker's own machine on `localhost`,
  for example). `daemon reach <daemon-url>` on a paired machine changes the URL it uses, then restart it; its key,
  certificate and identity stay. New machines get the URL from the pairing command.
- **Keep-alive:** the daemon's heartbeat keeps its socket busy, and its transfers close a connection idle for a
  minute, under the 100 seconds after which Cloudflare drops a quiet one.

### Cloudflare Tunnel

A tunnel gives the broker a public HTTPS address with no open port on the server and no VPN on the phone. It needs
a domain on your Cloudflare account.

```mermaid
flowchart LR
  apps([Apps]) -- HTTPS --> cf[Cloudflare edge<br/>your hostname]
  machines([Machines]) -- "wss /v1/via, their own TLS inside" --> cf
  cf -- "tunnel (outbound from the server)" --> cfd[cloudflared<br/>on the broker's server]
  cfd -- HTTP --> http["broker HTTP listener<br/>127.0.0.1"]
```

1. In the Cloudflare dashboard: Zero Trust, Networks, Tunnels, create a tunnel (Cloudflared). Add a public hostname
   (for example `agents.example.com`) with service `http://127.0.0.1:<http port>`.
2. On the server run `cloudflared tunnel run --token <token>` as a service (a systemd user unit needs no root). Keep
   the token in a file only that user reads, never in the repo.
3. Start the broker with `-public-url https://agents.example.com -daemon-url via+https://agents.example.com`, and
   leave both listeners on `127.0.0.1`.
4. On each machine paired before: `daemon reach via+https://agents.example.com`, then restart the daemon.

Do not put Cloudflare Access in front of the hostname: the native apps and the machines cannot answer its sign-in
page, and the broker does its own. The public address is the passkey relying party, so changing it means signing
in again and registering a new passkey ([security.md](security.md#owner-sign-in)); a host Apple can reach also lets
the iPhone app run passkeys natively. Live screens need LiveKit reachable by the apps and machines on its own
(a tunnel does not carry its media).

### Tailscale

On a Tailscale network, `tailscale serve --bg --https=<port> http://127.0.0.1:<http port>` gives the HTTP listener a
certificate, and only devices on the tailnet reach it. Associated domains for the native apps also need the host reachable by Apple on port 443; the apps fall
back to the broker's passkey page when the system says the domain is not associated (sign-in and adding a passkey only: confirming uses the app's device key and needs no association). A client whose DNS is owned by
another VPN (for example Cloudflare WARP) may not resolve the tailnet name: add a hosts entry on that client.

### The trial broker

The trial broker for the apps runs on the build server: the HTTP listener on `127.0.0.1:8890`, published on the
tailnet with `tailscale serve --https=8443`, the web app from `apps/client/dist`, and a daemon beside it that hosts the coordinators. The
Apple apps list its host as the default passkey and associated-domains host (`brokerHosts` in
`apps/apple/Project.swift`; set `TUIST_BROKER_HOSTS` to build for another broker).

## Data folder and backups

`<data>` holds `ca.key`/`ca.pem`, `vault.key`, `blobs/blob.key` and the sealed checkpoints, `owner-setup-token`
and the mail outbox ([architecture.md](architecture.md#storage)). Back up the database and the
data folder **separately** and keep the keys out of the database backup: the database alone is useless without
`vault.key`, and together they open every secret. Losing `ca.key` means re-pairing every machine; losing `vault.key`
means re-entering every credential; losing `blob.key` loses checkpoints.

A workspace beside the first keeps the same files under `<data>/workspaces/<id>/` and its rows in a schema of its
own (`ws_…`) in the same database, so one backup of the database and the data folder covers every workspace. Make
one with `broker -data … -db … -public-url … workspace add "Name"` (it prints the one-time setup link); `-workspaces=false`
(`BROKER_WORKSPACES=0`) keeps a broker to its first workspace. Such a workspace uses the broker's GitHub App only
for repositories its owner's own GitHub connection can push to.

`<data>/backups/` holds the sealed backup of each project, one file a project, when an owner turned backups on.
They open only with that owner's recovery phrase, so copying them with the data folder gives nobody a
conversation; keep them in your backup of the data folder, because they are what a project is restored from when
its computers are gone.

## Upgrades

Migrations (goose, embedded in the binary) run on start. Stop the broker, replace the binary, start it. Daemons keep
retrying while it is down and reconnect by themselves; in-flight approvals that were waiting are lost and the asking
tool call is denied, so the agent asks again.

## Logs and health

All three binaries log to stderr (text slog). `GET /v1/health` answers `ok`. There are no metrics yet.

## The compose stack

`deploy/compose.yaml` is a **dev** stack: Postgres 18, MinIO, LiveKit in `--dev` mode, all on localhost ports with
placeholder secrets. Its `broker` and `migrate` services (profile `app`) are a stub: the broker inside the container
listens on its default loopback addresses and is not reachable from the published port, and nothing uses MinIO yet.
Run the binaries as above instead. Release images (`ko`, distroless) are still a TODO in `release.yml`.
