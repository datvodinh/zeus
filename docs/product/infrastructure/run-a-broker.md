# Run a broker

One broker serves the apps and the machines of its workspaces, each with one owner and apart from the others
([overview.md](../overview.md#tenancy)). A deployment is the `broker` binary, Postgres, the web app on a web server
of its own, daemon downloads, OpenBao for connector values and the keys, and optionally an S3 bucket for sealed blobs and a media process for
the remote desktop ([The stack](#the-stack)). Agents' live screens are frames over the app socket and need nothing more. [The stack](#the-stack) runs all of it with Docker (`mise run configure`); the sections before it say
what each part is, and are all you need to run the binaries yourself. There is no coordinator to deploy: each project's coordinator
runs in the daemon of one of your paired machines ([hosts.md](hosts.md#the-coordinator-machine)).

```mermaid
flowchart LR
  phone([Apps]) -- HTTPS --> tls["the broker's own HTTPS (-tls),<br/>or a TLS proxy or tunnel"]
  tls -- HTTP --> http["broker HTTP listener<br/>BROKER_HTTP_ADDR"]
  m([Machines]) -- "TLS 1.3 + client cert (direct, no TLS termination)" --> dl["broker daemon listener<br/>BROKER_DAEMON_ADDR"]
  m -. "or the same TLS inside a WebSocket (/v1/via)" .-> tls
  http -. "hands /v1/via connections over" .-> dl
  http --- pg[(Postgres)]
  dl --- pg
  http -- "connector values, keys" --> bao[OpenBao]
  http -. "sealed blobs" .-> s3[(S3 bucket)]
  http -. "everything outside /v1" .-> web[web server<br/>the built web app]
```

## Build

```sh
mise install
(cd broker && go build -o ../bin/ ./cmd/...)                 # broker
(cd worker/daemon && go build -o ../../bin/ ./cmd/...)       # daemon, release
pnpm --filter @app/client wasm && pnpm --filter client build   # web app in apps/pwa/app/dist
```

The broker serves no files: put the web build on a web server that answers every unknown path with `index.html`
(`deploy/web/nginx.conf` is the one the stack uses) and give the broker its address with `-web-url`.

Build daemons for each OS and architecture you pair into one downloads folder, named `daemon-<os>-<arch>[.exe]`
(`GOOS=darwin GOARCH=arm64 go build -o downloads/daemon-darwin-arm64 ./worker/daemon/cmd/daemon`, and so on), with the
version and release key, and sign the folder ([updates.md](updates.md#self-update)).

### Daemon downloads

The broker checks the downloads folder before it serves anything from it: `release.json` against the release key
(`-release-key`, built into a released broker), then each binary it names against its SHA-256. It checks again
whenever a file there changes. It serves and offers to daemons only a release that checks; any mismatch serves
nothing, and the broker's log says which file. The install scripts carry the checked SHA-256 for each system and
compare the download before they make it executable or run it (`sha256sum` or `shasum -a 256`, `Get-FileHash`);
a download that differs is removed with "The download does not match the signed release; nothing was installed".

A folder with no signed release (a broker started with no release key counts as one) is refused: the pairing
screen and both scripts say "This server has no signed release for machines". With `-unsigned-downloads` the broker
serves the binaries anyway, the scripts check them against the SHA-256 the broker computed and print "Not signed:
checked against this broker only", and no update is ever offered. That protects a download from a cache or proxy
on the way, not from the folder: anyone who can write it can change what is installed.

A released broker also fetches the signed daemons of its own version, and serves the newer of those and the folder's
([updates.md](updates.md#workers-follow-the-broker)).

## Broker

| Flag | Env | Default | Meaning |
| --- | --- | --- | --- |
| `-data` | `BROKER_DATA_DIR` | `./data` | Keys, tokens, the blob store, the pinned libraries artifacts' pages load (`lib/`) and the daemons it fetched (`daemon-release/`, about 200 MB, fetched again when lost) |
| `-db` | `DATABASE_URL` | the dev Postgres | Postgres URL |
| `-migrate` | `BROKER_MIGRATE` | `1` | Run migrations on start |
| `-http` | `BROKER_HTTP_ADDR` | `127.0.0.1:8080` | App, auth and coordinator listener (plain HTTP) |
| `-daemon` | `BROKER_DAEMON_ADDR` | `127.0.0.1:8443` | Pairing and daemon listener (TLS from the broker CA) |
| `-metrics` | `BROKER_METRICS_ADDR` | off | Prometheus metrics at `/metrics` on a listener of their own, never the app's or the daemon's (the broker refuses the same port) ([Logs, health and metrics](#logs-health-and-metrics)) |
| `-public-url` | `BROKER_PUBLIC_URL` | `http://localhost:8080` | The app's origin; also the passkey relying party and OAuth redirect base |
| `-daemon-url` | `BROKER_DAEMON_URL` | `https://localhost:8443` | How machines reach the daemon listener; its host goes in the server cert. `via+https://<public host>` has them come in through the public address ([Machines through the public address](#machines-through-the-public-address)) |
| `-editor-url` | `BROKER_EDITOR_URL` | none | The origin editors (VS Code on your computers) are shown on: another host name than `-public-url`'s that reaches the same listener, e.g. `https://editor.example.com` beside `https://agents.example.com`. The broker refuses to start when the two host names are the same, and opens no editor without it ([security.md](security.md#the-editor)) |
| `-content-url` | `BROKER_CONTENT_URL` | the app's own, under `/c/` | The origin artifacts' html pages run on ([artifacts.md](../artifacts.md#the-content-host)): another host name than `-public-url`'s and `-editor-url`'s that reaches the same listener, e.g. `https://pages.example.com`. That name answers pages only, and the app's name then answers none; the broker refuses to start when it is the app's or the editor's name |
| `-lib-source` | `BROKER_LIB_SOURCE` | `https://cdn.jsdelivr.net/npm` | Where the pinned libraries artifacts' pages may load are fetched from, each file once, into `lib/` in the data folder, and kept only when its bytes are the pinned ones ([artifacts.md](../artifacts.md#pinned-libraries)). A broker that cannot reach it answers 503 for that file |
| `-web-url` | `BROKER_WEB_URL` | none | The web server that serves the web app, `http://host:port` and nothing after it. The broker passes it every `GET` outside `/v1` and stays the one address the apps open; the web server gets no cookie and sets none, and while it is away a page load gets a page that loads again by itself ([apps.md](../apps.md#web-app)). Unset, nothing is served at `/` |
| `-downloads` | `BROKER_DOWNLOAD_DIR` | none | Daemon binaries and the signed release for the install scripts ([Daemon downloads](#daemon-downloads)) |
| `-release-key` | `BROKER_RELEASE_KEY` | the key built in | The base64 Ed25519 public key daemon releases are signed with; only a release it checks is served and offered |
| `-release-url` | `BROKER_RELEASE_URL` (`RELEASE_URL` in the stack's `.env`) | the version's GitHub release, built into a released broker, unless `-release-key` is a key of your own | Where the signed daemons of the broker's own version are fetched from, with `{version}` in it; `off` fetches none ([updates.md](updates.md#workers-follow-the-broker)) |
| `-trusted-proxy` | `BROKER_TRUSTED_PROXY` | none | Addresses or CIDRs, comma-separated, of proxies in front of the broker: only from them is `X-Forwarded-For` believed for the address a sign-in is audited with. The stack has none: the broker ends its own TLS, and Docker's published ports show its gateway as every client, so trusting that would let anyone write the address |
| `-unsigned-downloads` | `BROKER_UNSIGNED_DOWNLOADS` | off (`1` sets it) | Serve downloads with no signed release; installs check them against this broker only and they are never offered as an update |
| `-heartbeat` | `BROKER_HEARTBEAT` | `15s` | Daemon heartbeat; two missed = offline |
| `-stuck-after` | `BROKER_STUCK_AFTER` | `1m` | Start over once nothing every request needs has come for this long; `0` never does ([A stuck broker](#a-stuck-broker)) |
| `-move-after` | `BROKER_MOVE_AFTER` | `1m` | Move runs off a machine offline this long |
| `-approval-ttl` | `BROKER_APPROVAL_TTL` | `30m` | How long an approval waits before it expires as a deny. This and the other flags of a project's records (`-question-wait`, `-retention`, `-schedule-jitter`, `-schedule-retry`, `-checkpoint-max`, `-checkpoint-keep`, `-pull-poll`, `-pull-idle`) go to every computer that holds projects with the mirror, and its project side follows them ([workers.md](workers.md#records)) |
| `-question-wait` | `BROKER_QUESTION_WAIT` | `2m` | How long `ask_user` waits for a quick answer before the agent goes on ([approvals.md](../agents/approvals.md#questions)) |
| `-hand-back` | `BROKER_HAND_BACK` | `2m` | Hand a desktop back this long after the driving app goes to the background or quiet ([desktops.md](desktops.md)) |
| `-media-api` | `BROKER_MEDIA_API` | empty | The remote desktop's media process, its internal API (the stack: `http://media:8090`); empty, the remote desktop shows stills only ([desktops.md](desktops.md#the-remote-desktop)) |
| `-media-token` | `BROKER_MEDIA_TOKEN` | empty | Its API token (`MEDIA_API_TOKEN`) |
| `-media-host` | `BROKER_MEDIA_HOST` | empty | The name or address computers and apps reach it on (the stack: `MEDIA_PUBLIC_IP`, else `MEDIA_PUBLIC_HOST`, else `BROKER_HOST`) |
| `-media-computers-port`, `-media-turn-port` | `BROKER_MEDIA_COMPUTERS_PORT`, `BROKER_MEDIA_TURN_PORT` | `4443`, `3478` | Its UDP ports for computers' QUIC and for TURN, as published |
| `-relay-timeout` | `BROKER_RELAY_TIMEOUT` | `15s` | How long a project's computer has to answer a call the broker relays to it |
| `-backup-every` | `BROKER_BACKUP_EVERY` | `10m` | Back up a project that changed at most this often, once a backup key is set ([hosts.md](hosts.md#the-sealed-backup)) |
| `-backup-max` | `BROKER_BACKUP_MAX_BYTES` | 4 GiB | The largest sealed project backup kept; a bigger one is refused and the one before stays ([Data folder and backups](#data-folder-and-backups)) |
| `-standby-after` | `BROKER_STANDBY_AFTER` | `2m` | A project's standby computer takes it over once its own computer was away this long, counting the time before a broker restart; a computer last heard before a start has the first minute after it to reconnect ([hosts.md](hosts.md#the-standby-takes-over)) |
| `-standby-every` | `BROKER_STANDBY_EVERY` | `30s` | Copy a project that changed to its standby computer at most this often ([hosts.md](hosts.md#the-standbys-copy)) |
| `-retention` | `BROKER_RETENTION` | `720h` | Keep superseded deltas and terminal chunks this long; after it a stream is shrunk to what it folds to ([protocol.md](protocol.md#streams)), the broker's own streams every hour too |
| `-schedule-jitter` | `BROKER_SCHEDULE_JITTER` | `1m` | Random delay for schedules due on the hour |
| `-schedule-retry` | `BROKER_SCHEDULE_RETRY` | `30s` | Delay before retrying a failed scheduled run |
| `-checkpoint-max` | `BROKER_CHECKPOINT_MAX_BYTES` | 200 MiB | Largest checkpoint a move carries |
| `-pull-poll` | `BROKER_PULL_POLL` | `1m` | Ask GitHub about an open pull request this often while an app shows a chat or thread that names it |
| `-pull-idle` | `BROKER_PULL_IDLE` | `10m` | The same otherwise |
| `-checkpoint-keep` | `BROKER_CHECKPOINT_KEEP` | `168h` | Keep a resolved thread's checkpoints this long |
| `-bao` | `BROKER_BAO_ADDR` | none | OpenBao's address. Required: connector values are in its key-value store, and the machine CA's key and the keys that seal the broker's key files in its Transit engine ([OpenBao](#openbao)) |
| `-bao-token-file` | `BROKER_BAO_TOKEN_FILE` | none | File with the broker's OpenBao token, read on every call |
| `-bao-transit` | `BROKER_BAO_TRANSIT` | `transit` | Where the Transit engine is mounted |
| `-bao-kv` | `BROKER_BAO_KV` | `secret` | Where the key-value store (KV v2) is mounted: each workspace's connectors are under `workspaces/<id>/` |
| `-s3` | `BROKER_S3_ENDPOINT` | none | S3 server URL: sealed blobs go to a bucket instead of `<data>/blobs` ([S3](#s3)) |
| `-s3-bucket` | `BROKER_S3_BUCKET` | none | The bucket. Goes with `-s3` |
| `-s3-region` | `BROKER_S3_REGION` | `us-east-1` | The bucket's region |
| `-s3-public` | `BROKER_S3_PUBLIC_ENDPOINT` | `-s3` | The S3 server's URL as workers reach it, to mount the projects' assets. The broker's own `-public-url` has the broker relay workers' requests to `-s3` ([S3](#s3)) |
| `-s3-iam` | `BROKER_S3_IAM_ENDPOINT` | `-s3` | The S3 server's IAM API, where the broker makes each worker's keys |
| `-workspaces` | `BROKER_WORKSPACES` | on | Serve the workspaces made with `broker workspace add` beside the first one |
| `-workspace-idle` | `BROKER_WORKSPACE_IDLE` | 10m | Close a workspace beside the first this long after its last app or computer left; the next one opens it again |
| `-tls`, `-https`, `-acme-*` | `BROKER_TLS` and the rest | off | The broker's own HTTPS for a domain ([TLS and reaching it from phones](#tls-and-reaching-it-from-phones), below) |
| `-version` | | | Print the version and exit |

Optional features read the environment only:

- Email codes: `BROKER_SMTP_URL`, `BROKER_MAIL_FROM`. Without SMTP there is no email sign-in, and people sign in with
  passkeys (and GitHub or Apple when set). `-mail-outbox` (`BROKER_MAIL_OUTBOX=1`) turns email on with no mail
  server: codes are written to `<data>/mail-outbox.jsonl` for whoever reads the data folder.
- GitHub sign-in: `BROKER_GITHUB_CLIENT_ID` and `BROKER_GITHUB_CLIENT_SECRET`, of a GitHub App or an OAuth App whose
  callback address is `<public-url>/v1/auth/github/callback`. `mise run configure --github-sign-in` makes one from the
  server ([The stack](#the-stack)); `broker -cmd github-sign-in` is the command that runs.
- The GitHub App for repositories: `BROKER_GITHUB_APP_ID`,
  `BROKER_GITHUB_APP_KEY_FILE` or `BROKER_GITHUB_APP_KEY_B64` (the key as base64 of its PEM, which is how the App the
  owner makes in the app is kept) and `BROKER_GITHUB_WEB_URL`, `BROKER_GITHUB_API_URL` for GitHub Enterprise or tests.
  The App needs Contents and Pull requests (read and write), Administration (write) to make a repository in an
  organization, and Checks and Commit statuses (read) to show a pull request's checks; without the last two
  everything else works and the apps leave the checks out. The broker's owner makes the App in the app, from Getting
  started or New Project, and `mise run configure --github-app` does the same from the server
  ([The stack](#the-stack)); `broker -cmd github-app` is the command that runs.
- Sign in with Apple: `BROKER_APPLE_CLIENT_ID`, `BROKER_APPLE_TEAM_ID`, `BROKER_APPLE_KEY_ID`, `BROKER_APPLE_KEY_FILE`.
- Native apps: `BROKER_APPLE_APP_IDS` (team-prefixed bundle ids, comma separated) for passkeys and the app handoff,
  and `BROKER_APNS_KEY_FILE`, `BROKER_APNS_KEY_ID`, `BROKER_APNS_TEAM_ID` for push. `BROKER_APPLE_URL` and
  `BROKER_APNS_URL` point sign-in and push at another Apple endpoint (the tests' fakes); leave them unset.

- An S3 bucket's keys: `BROKER_S3_ACCESS_KEY`, `BROKER_S3_SECRET_KEY`; one key for every worker on a server with
  no IAM API: `BROKER_S3_WORKER_ACCESS_KEY`, `BROKER_S3_WORKER_SECRET_KEY`.

Keep these in an env file outside the repo and point the `*_FILE` variables at keys stored outside it too.
`BROKER_ENV_FILE` names a file of `KEY=VALUE` lines the broker reads when it starts, for variables the environment
leaves unset or empty: this is how secrets kept in OpenBao reach it ([OpenBao](#openbao)).

Run exactly **one broker process per database**: connected sockets, approval waiters and screen state live in memory
([broker.md](broker.md#inside-the-broker)).

## OpenBao

[OpenBao](https://openbao.org) is an open source secrets manager (the fork of HashiCorp Vault under the Linux
Foundation). A broker needs it, and does not start without it. It uses it for four things. Only the broker talks to it: machines never do, and who gets
which secret is still decided by the broker's leases and grants ([secrets.md](secrets.md#secrets-the-vault-and-leases)).

- **Connector values.** Every value you store (a connection's, the GitHub token) is in the key-value store mounted
  at `-bao-kv`, under `workspaces/<workspace id>/` ([secrets.md](secrets.md#secrets-the-vault-and-leases)).
  Postgres keeps names, variables and hints, never a value. OpenBao's audit log has every write and read (the stacks
  turn it on, in `deploy/openbao/server.hcl`: OpenBao takes audit devices from its config file only, not over its
  API).
- **The keys that seal the broker's key files.** The blob key and the setup token are sealed by a key in OpenBao's
  Transit engine, one a workspace (`broker-<workspace id>`, made on first use), which never leaves OpenBao.
- **The machine CA's key.** With `-bao`, the key of each workspace's CA is an Ed25519 key in the same Transit engine
  (`ca-<workspace id>`) and never leaves OpenBao either. The broker still builds every certificate (its daemon
  listener's, each computer's 24-hour one) and every relay token, and OpenBao signs it: one line in the audit log
  for each. `ca.key` is not made; `ca.pem`, the public certificate, stays in the data folder.
- **The broker's own secrets.** The settings above that are secrets (GitHub, SMTP, Apple, S3 keys) can
  live in OpenBao's KV store. An OpenBao Agent beside the broker writes them to a file and the broker reads it
  (`BROKER_ENV_FILE`). The stack sets this up; `bao kv patch secret/broker KEY=value` adds one, and a
  restart of the broker takes it.

What to know before turning it on:

- **A broker that kept values in Postgres moves them by itself.** Releases before kept each value sealed in
  Postgres, under `vault.key` or the Transit key. The first start of this one opens each, writes it into the
  key-value store, deletes `vault.key` (it logs `deleted vault.key`), and then drops the sealed columns
  (`control/00003_values_in_openbao.sql`, which refuses while a sealed value is left). A move that fails part way
  keeps what it has not moved, and the next start goes on. Values under a `vault.key` that is gone stop the broker:
  put the file back.
- **A broker that used `ca.key` moves by itself too.** On the first start with `-bao` it sends the key to OpenBao,
  sealed for OpenBao's own wrapping key, checks that OpenBao signs with it, and deletes `ca.key` (it logs
  `deleted ca.key`). The CA is the same, so every paired computer stays paired. Starting with `-bao`, a `ca.pem`
  and neither the key in OpenBao nor `ca.key` stops the broker.
- **The blob key and the setup token are sealed by OpenBao.** With `-bao` the store key is kept as
  `blobs/blob.key.sealed`, sealed with the workspace's Transit key, and is in the broker's memory only. A
  `blob.key` from before is sealed, opened again to check, and deleted. A broker with `blob.key.sealed` does not
  start without `-bao`, and it never makes a new key over a sealed one, since a new key opens none of the old
  blobs. The first workspace's setup token is `owner-setup-token.sealed` the same way (`broker -cmd setup-link`
  with the same `-bao` settings prints the link). With or without OpenBao the token is deleted once the workspace
  has an owner.
- **OpenBao's data is then the only copy of every key.** Back it up: `doctor` warns when `volumes/openbao/backups`
  has no snapshot from the last 7 days ([the stack](#the-stack)).
- **There is no way back built in.** Connector values and a CA key made in OpenBao are only there.
- **OpenBao must be up for a secret to be leased and for anything to be signed.** The broker checks it at start
  and stops if OpenBao refuses or does not answer. While OpenBao is down a run that needs a stored key does not
  get it, no computer can pair or connect again (its certificate is signed at every hello), and a call to a
  project's computer is refused; computers that are connected stay connected.
- **The broker's token** needs only this policy (`deploy/openbao/bootstrap.sh` writes it): `create` and `update` on
  `transit/encrypt/broker-*`, `update` on `transit/decrypt/broker-*`, `read` and `patch` on `secret/data/broker` (the GitHub App the owner makes in the app is kept by patching two keys
  of it), `create`,
  `read` and `update` on `secret/data/workspaces/*` and `delete` on `secret/metadata/workspaces/*` (connector values:
  it cannot list them); for the
  machine CA, `create`, `read` and `update` on `transit/keys/ca-*` (make the key or take one in, read its public
  half), `update` on `transit/sign/ca-*` and `read` on `transit/wrapping_key`. It cannot read, export, back up or
  delete a key. A broker under an older policy does not start until the policy has these paths (it writes and
  reads a probe at `workspaces/<id>/check`): the stacks write it at every start, and your own OpenBao needs them
  added first. The `patch` is the one path the broker never needed to start: a broker without it runs as before, and
  making the GitHub App in the app is refused (503) until the stack's policy is written again, with the root token.
- **Unsealing is the part that matters.** OpenBao's data is useless without its seal key. The stacks use a static
  seal: a 32-byte key file that unseals OpenBao at every start with nobody present. It protects you only if it is
  kept away from OpenBao's data: on other storage and in another backup. Where a cloud KMS is at hand, use its
  seal instead (replace the `seal` stanza in `deploy/openbao/server.hcl`).
- **Not in OpenBao:** the keys of sealed backups, which open with the owner's backup phrase
  ([gaps.md](../../engineering/gaps.md)).

## S3

Every project with a repository has one folder in the bucket for its assets, `<workspace>/assets/<project>/`:
binaries, files of 5 MB or more and text holding a secret, stored as they are, with a reference file in git
([storage.md](storage.md#storage)). Every worker mounts `<workspace>/assets/` read only with rclone
([README.md](README.md#workers-share-files-through-git-and-s3)), and only the broker writes there: a run's new or
changed asset goes through its computer's staging folder, `<workspace>/staging/<machine>/`, and the broker copies it
in once its proposal is accepted. So workers need to reach the bucket from their own networks: an outside bucket
(R2, AWS S3) is preferred. A SeaweedFS that only the broker's network reaches, as in the stack, is reached through the
broker: with `-s3-public` set to the broker's own `-public-url`, the broker passes each request signed for the bucket
(`/<bucket>` path-style, SigV4) on to `-s3` as it came, Host included, so the server checks the worker's signature;
nothing else goes there, so its IAM API and bucket list stay on its network. The stack does this by itself
(`configure` sets `S3_PUBLIC_ENDPOINT` to `BROKER_PUBLIC_URL` when it runs SeaweedFS), and the assets reach workers
over the broker's HTTPS. A bucket named `v1`, `c`, `e`, `lib` or `.well-known` cannot be relayed. A broker with no bucket still runs, and then a project's binaries stay sealed blobs on the computer
that holds the project ([gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06)).

- **A worker's keys.** The broker makes each worker a user of its own through the S3 server's IAM API (`-s3-iam`,
  the S3 address when empty, as SeaweedFS serves it; the stacks start SeaweedFS with `-s3.iam.readOnly=false`),
  whose policy reads `<workspace>/assets/` and writes only its own staging folder, `<workspace>/staging/<machine>/`.
  The broker sets every worker's policy again when it starts, so keys made before take the same scope. The worker
  asks for its keys over its socket (`bucket.access_get`), keeps them 0600 in its state folder and asks again when
  its mount keeps failing; each ask ends the keys before. Removing the worker deletes its user; when the S3 server does
  not do it, the broker asks it again each hour and when it starts. A server with no IAM
  API (R2) takes one key for every worker instead: `BROKER_S3_WORKER_ACCESS_KEY` and `BROKER_S3_WORKER_SECRET_KEY`,
  which removing a worker does not end and which write whatever you let them, so with it only the read-only mount
  keeps a worker from writing the assets ([gaps.md](../../engineering/gaps.md#workers-propose-one-writer-commits-2026-12-16)).
- **The mount.** The daemon downloads rclone at a pinned version (checked against its SHA-256) and mounts the
  assets read only at `assets/` in its state folder: FUSE on Linux, `nfsmount` on macOS, WinFsp on Windows. When rclone
  is killed its mount stays there, dead: the daemon takes it away (`fusermount -uz`, `umount -f` on macOS) and mounts again.
  `-rclone` (or `DAEMON_RCLONE`) names an rclone of your own, or `off` for none.

With `-s3` and `-s3-bucket` the broker keeps its sealed blobs (checkpoints, covers, the files of projects it holds
itself, the sealed project backups) in a bucket on any server that speaks the S3 API: SeaweedFS in the stacks, or Cloudflare R2, AWS S3 and the
like. The broker seals every blob before it leaves ([storage.md](storage.md#storage)), so the bucket
holds ciphertext only and `blobs/blob.key` (`blob.key.sealed` with OpenBao), which stays in the data folder, is
what opens it.

- Each workspace's blobs are under its own prefix (`<workspace id>/`), so one bucket serves a broker.
- The broker makes the bucket when it is missing and its keys may.
- A broker that kept blobs on disk moves them by itself: on the first start with a bucket, every blob in
  `<data>/blobs/objects` is uploaded and then removed from disk.
- There is no way back built in: without `-s3` the broker looks on disk again and finds none of them.
- A project that lives on one of your computers keeps its blobs on that computer
  ([hosts.md](hosts.md#a-project-on-its-computer)); the bucket is only for what the broker holds.
- Sealed project backups are blobs too (`backup-<project>`), so they go to the bucket with the rest
  ([Data folder and backups](#data-folder-and-backups)).

## Coordinator

The broker runs no coordinator. Each project's coordinator runs in the daemon of one of your paired machines, so
there is nothing to start here: pair a machine ([workers.md](workers.md)) that has the host harness CLIs
(`claude` at least) on its `PATH`. See [hosts.md](hosts.md#the-coordinator-machine).

## First owner

With no owner yet, the broker logs a setup link (`<public-url>/#setup=…`), and `broker -cmd setup-link` (`mise run
setup-link` in the stack) prints it again from the data folder. Opening it claims the workspace. Anyone who
can read the log or the data folder can claim it, so keep both private and never share the link. The link's Welcome
leads with Create a Passkey, which claims the broker with no email; claim another way and the app asks for a
passkey next: until you have one, turning on a real screen needs no step-up.

Lost the passkey? `broker -cmd owner-link` (`mise run owner-link`) prints `<public-url>/#recover=…` once the broker
has an owner: open it within 10 minutes to add a new passkey for the owner and sign in. It works once, each run
replaces the last, and only its hash is kept (`<data>/owner-recovery`). Like the setup link it needs the server, so
only whoever runs the broker can make one.

## TLS and reaching it from phones

- The **HTTP listener** speaks plain HTTP. Passkeys, the native apps, phones and other computers need HTTPS, so
  set `-public-url` to an HTTPS origin and either let the broker serve it (below) or put a TLS proxy in front.
- **The broker's own HTTPS** (`-tls`, `BROKER_TLS=1`) serves the same handler on `-https` (`:443`) with a
  certificate it gets from Let's Encrypt for the host names of `-public-url`, `-editor-url` and `-content-url`, and keeps it in
  `<data>/certs/` (a restart asks for none, and it renews by itself). Port `-acme-http` (`:80`) answers Let's
  Encrypt's HTTP-01 challenge and sends everything else to HTTPS, so the name must point at the computer and both
  ports must reach it from the internet. `-acme-email` gets expiry notices; `-acme-directory` and `-acme-ca` name
  another ACME server (a private one such as step-ca, or the e2e tests' Pebble). The plain listener stays, for
  the health check and a proxy on the same computer.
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
in again and registering a new passkey ([identity.md](identity.md#owner-sign-in)); a host Apple can reach also lets
the iPhone app run passkeys natively. Live screens are frames over the app socket, so a tunnel carries them; the
remote desktop needs UDP straight to the server, so a tunnel install has none.

### Tailscale

On a Tailscale network, `tailscale serve --bg --https=<port> http://127.0.0.1:<http port>` gives the HTTP listener a
certificate, and only devices on the tailnet reach it. Associated domains for the native apps also need the host reachable by Apple on port 443; the apps fall
back to the broker's passkey page when the system says the domain is not associated (sign-in and adding a passkey only: confirming uses the app's device key and needs no association). A client whose DNS is owned by
another VPN (for example Cloudflare WARP) may not resolve the tailnet name: add a hosts entry on that client.

The Apple apps run passkeys natively only for the hosts they were built with: set `TUIST_BROKER_HOSTS` (comma
separated) when generating the project, in the Xcode Cloud workflow's environment too (`brokerHosts` in
`apps/apple/Project.swift`, none by default). Any other broker gets the passkey page in a browser sheet.

## Data folder and backups

`<data>` holds `ca.pem`, `blobs/blob.key.sealed` and the sealed checkpoints, `owner-setup-token.sealed` until the
workspace has an owner, and the mail outbox ([storage.md](storage.md#storage)). Every key and every connector value
is in [OpenBao](#openbao): back up the database, the data folder, OpenBao's data and its seal key, each apart from the
others. With [S3](#s3) the sealed blobs are in the bucket and the sealed blob key is still here. Losing OpenBao's data
means re-pairing every machine, re-entering every connector and losing checkpoints.

A workspace beside the first keeps the same files under `<data>/workspaces/<id>/` and its rows in a schema of its
own (`ws_…`) in the same database, so one backup of the database and the data folder covers every workspace. Make
one with `broker -data … -db … -public-url … workspace add "Name"` (it prints the one-time setup link); `-workspaces=false`
(`BROKER_WORKSPACES=0`) keeps a broker to its first workspace. Such a workspace uses the broker's GitHub App only
for repositories its owner's own GitHub connection can push to. Only the first workspace is open from the start:
another opens when one of its people or computers reaches it, stays open while any is connected, and closes
`-workspace-idle` (10 minutes) after the last left (`workspace open` and `workspace closed: nobody used it` in the log).

`broker … workspace list` prints each workspace's id, name, state and when it was made. `broker … workspace remove
<id> -yes` removes one beside the first, for good, while the broker runs (`docker compose exec broker broker
workspace remove <id> -yes` in [the stack](#the-stack)). Back up the database and the data folder first: nothing
brings a removed workspace back but that backup. In order, and logged to the command's output, it:

1. deletes the workspace's people and its setup link, so nobody signs in to it again (their sessions end at once);
2. waits, up to `-wait` (a minute), until the running broker closed the workspace: the broker looks every two seconds,
   closes its app and computer sockets ("the workspace was removed") and lets go of a lock removal takes. Its
   computers are cut off from then on: they name a CA the broker no longer has. The records of projects on them stay
   on them;
3. with [OpenBao](#openbao), deletes the values of each connection and of the GitHub token its schema names
   (`secret/workspaces/<id>/…`, every version);
4. drops its schema (`ws_…`), deletes its blobs and backups in the bucket with [S3](#s3), then its data folder
   (blobs, backups, CA, keys), and its row last.

It refuses the first workspace, an unknown id, and a call without `-yes`. A removal that stops part way prints
what it did, and the same command finishes it; until then the broker logs `a workspace removal did not finish` at
start and does not open it, and `workspace list` shows it as `removal not finished`. With [OpenBao](#openbao) its
keys `broker-<id>` and `ca-<id>` stay, because the broker's token may not delete a key: the command prints them as
left. They seal nothing any more; delete them with a token that may (`bao write transit/keys/<key>/config
deletion_allowed=true`, then `bao delete transit/keys/<key>`). A value under `secret/workspaces/<id>/` that no
credential of the workspace names any more is not found, since the token may not list them.

The sealed backup of each project, when an owner turned backups on, is a blob in the blob store (`backup-<project>`):
in `<data>/blobs/objects/` on disk, or in the bucket with [S3](#s3). It is sealed twice: by the owner's recovery
phrase, which only that owner has, and by the blob key like every blob. Keep it with the blobs, because it is what a
project is restored from when its computers are gone. `-backup-max` (`BROKER_BACKUP_MAX_BYTES`, 4 GiB) is the largest
kept; a bigger one is refused and the backup before stays. Brokers before this kept backups as files in
`<data>/backups/`: the first start moves each one into the blob store, reads it back, and removes the file only when
the store gives the same bytes. A file whose move fails stays, the log says why (`backups not moved into the blob
store`), and the next start tries again; the folder goes once it is empty.

## Upgrades

Migrations (goose, embedded in the binary) run on start. Stop the broker, replace the binary, start it. Daemons keep
retrying while it is down and reconnect by themselves. Agents keep working: a command or an approval asked meanwhile
waits for the broker, and an approval that was already in the Inbox still counts when you answer it afterwards
([workers.md](workers.md#connection)). In the stack an upgrade is a new `BROKER_VERSION` and `mise run up`
([Released images](#released-images)). The workers follow by themselves once that version's daemons are signed
([updates.md](updates.md#workers-follow-the-broker)).

### Updating

The broker runs three sets of migrations, each with its own version table: the frozen set every database had
(`goose_db_version`, at 52), `control/` (`goose_control_version`: your computers, sign-ins, the cards of computers
that want to join) and its own `broker/` (`goose_broker_version`), which dropped the project tables and the events of
every project's streams ([hosts.md](hosts.md#the-brokers-own-records)). A computer's records run the frozen set,
`control/` and `records/` (`shared/db/up.go`).

A broker from before the projects left it may still hold some. The broker that drops the tables checks first, after
the frozen set: when any project table holds a row it exits, naming each project ("the broker still holds 2 projects:
p1 (Shop), ..."), and leaves the database as the release before left it. Start the release before it again with a
computer that can run each project's coordinator, wait until `SELECT count(*) FROM projects` is 0 in every
workspace's schema, then start this one again (`shared/db/held.go`).

## Logs, health and metrics

All three binaries log to stderr (text slog). `GET /v1/health` answers `ok`, or 503 while the broker is
[stuck](#a-stuck-broker), and `broker health` asks it from the same computer and exits 0 or 1 (the image has no
shell, so this is the container's health check).

With `-metrics host:port` (`BROKER_METRICS_ADDR`) the broker serves Prometheus text at `/metrics` on that listener
alone; it is off unless set, and the app and daemon listeners have no `/metrics`. Any collector that reads Prometheus
text scrapes it (Prometheus, Grafana Alloy, Datadog, an OpenTelemetry collector). No label holds a workspace,
project, computer or person: every label has a short fixed set of values (`broker/internal/metrics`).

| Series | What |
| --- | --- |
| `go_*`, `process_*` | The Go runtime and the process |
| `broker_computers_online` | Computers connected, every workspace's |
| `broker_app_sockets_open` | App sockets open |
| `broker_http_requests_total{listener, group, code}` | Requests answered by `app` or `daemon`, by the first path segment under `/v1` (`other` for one with no route, `web` outside `/v1`) and status class |
| `broker_daemon_hellos_refused_total{reason}` | Daemon connections refused: `certificate`, `signature`, `error` |
| `broker_calls_total{target, result}`, `broker_call_duration_seconds{target}` | Calls to `openbao` and the `bucket`, by result (`ok`, `client_error`, `server_error`, `error`), and their time |
| `broker_schedule_lag_seconds` | How late a schedule fired after its time. The broker runs no schedule since it holds no project, so it stays empty; a computer's project side reports to nobody (gaps.md) |
| `broker_backup_newest_age_seconds` | Age of the newest sealed project backup among the open workspaces; absent when there is none |
| `broker_backups_failed_total` | Sealed project backups that could not be made |

### A stuck broker

A broker can stop answering without ending: a lock that is never given back, a database pool with no connection left,
no file left to open. Nothing that runs it (Docker, systemd) starts it again then, because it still runs. Three
watches see to it, each for what the one before cannot see:

| Who watches | What it sees | What happens |
| --- | --- | --- |
| The broker itself, six times in `-stuck-after` | Something every request needs does not come: its own address over a new connection, the list of workspaces, a database connection for sign-in, and for each open workspace the locks of its computers, projects and event log, a database connection, and a round of its housekeeping | After six looks in a row that failed it writes to its log what did not come and what every goroutine was waiting for, and starts over in the same process, as after the GitHub App is made. Apps and computers connect again by themselves |
| The container's health check (`broker health -end`) | The broker takes connections and answers none: nothing in it runs, so it cannot watch itself | After a minute it ends the broker, which writes its goroutines to the log, and Docker starts it again. It ends nothing outside the broker's own container |
| systemd, for a broker with no container | The same | `WatchdogSec=` ends it and `Restart=` starts it again |

```ini
[Service]
Type=notify
WatchdogSec=60
Restart=always
ExecStart=/usr/local/bin/broker
```

Two things look like a stuck broker and are not, so they start nothing over: Postgres that is away (a look counts only
while Postgres takes a new connection and the pool has none to give; the broker works again when Postgres does), and a
workspace that opens for the first time after an update, whose migrations may take up to 15 minutes.

While Postgres starts again, or has no connection to give, whoever reads waits for it, up to 10 seconds, so nothing is
taken for missing because nobody could look it up. What writes fails at once and can be sent again.

## The stack

`compose.yaml` at the repo root runs a broker with everything it needs, on a laptop or a server: the broker, the
web app's web server, Postgres, OpenBao with its Agent, and SeaweedFS; on a domain the
broker serves HTTPS itself ([above](#tls-and-reaching-it-from-phones)). `.env` decides which, and everything the stack keeps is under `volumes/`
([deploy/AGENTS.md](../../../deploy/AGENTS.md) lists the parts). It runs the released images of the broker and the web
app, each checked against its signature before it starts ([Released images](#released-images)), or builds them from
this checkout when there is no release.

```mermaid
flowchart LR
  le([Let's Encrypt]) -- "HTTP-01 on port 80" --> broker
  apps([Apps]) -- "HTTPS 443" --> broker[broker<br/>its own certificate]
  broker -- "everything outside /v1" --> web[web<br/>nginx, the built web app]
  machines([Machines]) -- "wss /v1/via, their own TLS inside" --> broker
  broker --- pg[(Postgres)]
  broker -- "values, seal, open" --> bao[OpenBao]
  agent[OpenBao Agent] -- "signs in as the broker" --> bao
  agent -- "token, env file (memory only)" --> broker
  broker -- "sealed blobs" --> s3[(SeaweedFS<br/>or your S3)]
```

You need Docker with Compose 2.24 or newer, and mise ([development.md](../../engineering/development.md)). For a domain
you also need its name pointing at this computer and ports 80 and 443 reachable from the internet (the broker gets
its certificate from Let's Encrypt over them).

```sh
mise run configure            # asks how people reach it, writes .env and volumes/, builds the daemon downloads,
                              # starts the stack, runs doctor
```

`configure` builds the daemon for each system a computer may run (`mise run downloads` at the stack's version, or
`0.0.0-dev` for a `dev` stack) when the downloads folder has none, so the first install command works. Those builds
carry the release key only when `.env` sets `RELEASE_KEY`, and are not signed, so configure sets
`BROKER_UNSIGNED_DOWNLOADS=1` and says so: installs check them against this broker only, and since a daemon pins the
key it was installed with, a computer paired from them never updates itself; doctor marks them unsigned, and marks
downloads pairing refuses. Before the first pairing on a server, make a release key offline, build with it, sign
the folder ([updates.md](updates.md#self-update)) and clear `BROKER_UNSIGNED_DOWNLOADS`; a small server builds one target at a time
(`goreleaser release --parallelism 1`), since building them all at once runs out of memory. It ends on
doctor's first-run list: the broker's own settings a first run needs (the daemon downloads, mail, the GitHub App),
then what is done and what is next (claim the broker with its setup link, a passkey, a computer, the GitHub App, a
project), with the one command or link for the next step. `mise run setup-link` prints the claim link again while
the broker has no owner and refuses once it has one; it never makes a new one ([First owner](#first-owner)). It first
asks how people will reach the broker:

- **This computer only:** `http://localhost:8080`. Nothing else can reach it: no
  phone, no other computer, no native app, and passkeys only on this computer.
- **A domain with HTTPS:** it asks the name and an optional email for Let's Encrypt, and the broker serves
  `https://<name>` with its own certificate (`deploy/compose/https.yaml` opens ports 80 and 443). `mise run
  doctor` then also checks the name from this computer. It also turns the remote desktop on (below), which opens
  three UDP ports.

`--mode local` or `--mode domain --host <name> [--email <address>]` with `--yes` asks nothing. Run it again at any time: it only fills what
is missing, so it never changes a secret it already wrote. After that:

| Task | What |
| --- | --- |
| `mise run up` | Check the images' signatures, start the stack and wait until it is healthy (also the upgrade: a new `BROKER_VERSION`, or with `build.yaml` a pulled checkout, then this). Only a service whose image changed starts again, so a change to the web app alone leaves the broker running |
| `mise run down` | Stop it; `volumes/` stays |
| `mise run logs [service]` | Follow the logs |
| `mise run doctor` | Check it without changing anything: tools, `.env`, the seal key, each image's signature, every service's health, the broker's, then the first-run list (`broker -cmd firstrun`) |
| `mise run setup-link` | The link that claims the broker, while it has no owner |
| `mise run backup` | One stack backup now (profile `backup`) |
| `mise run configure --github-app` | The broker's GitHub App, made on GitHub's page from a one-use link (below); the owner can do the same in the app |
| `mise run configure --github-sign-in` | Continue with GitHub, for the owner: a second GitHub App that may do nothing but sign people in, from a one-use link (below) |
| `mise run clear-data` | Start over: stop it and move `volumes/` to `volumes/_backups/<time>/` (nothing is deleted) |

`.env` is ignored by git and only `configure` writes it from `.env.example`. It holds the host name and what follows
from it (`COMPOSE_PROFILES`, `BROKER_PUBLIC_URL`, `BROKER_DAEMON_URL`; clear those three and run `configure` again
after changing the name), the stack's user, the Postgres password and the S3 keys. A `.env` written while the stack had
LiveKit keeps `LIVEKIT_*` lines and a `livekit` profile; `configure` removes them. What each service does:

| Service | What | Keeps (under `volumes/`) |
| --- | --- | --- |
| `broker` | The broker: the Go binary alone in its image. Runs as you, not root. Its plain HTTP port is on loopback (`BROKER_HTTP_PORT`, 8080); on a domain it also serves 80 and 443 | `broker/data` (the data folder, and the certificates in `certs/`), `broker/downloads`, `broker/secrets` (key files, read-only) |
| `web` | The web app: nginx with the built files (`deploy/web/nginx.conf`), as nginx's own user. On the stack's network only: the broker passes it every request outside `/v1` | nothing |
| `postgres` | The database | `postgres` |
| `openbao` | Seals credentials; holds the broker's secrets | `openbao/data`, `openbao/audit` (the audit log), `openbao/seal/unseal.key` (its seal key) |
| `openbao-init` | Runs `deploy/openbao/bootstrap.sh` at every start and exits: sets OpenBao up the first time, then changes nothing | `openbao/init/init.json` (recovery key and root token), `openbao/approle` |
| `openbao-agent` | Signs in as the broker; writes its token and `broker.env` to a memory-only volume | nothing |
| `seaweedfs` | S3 for sealed blobs (profile `seaweedfs`). Left out when `.env` names your own | `seaweedfs` |
| `backup` | The backup job (profile `backup`, [The stack's backups](#the-stacks-backups)): each day an encrypted Postgres dump and OpenBao snapshot to the bucket | `backup` (the last run's result) |
| `media` | The remote desktop's media process (profile `media`, on a domain): `broker media` from the broker's image, as you. Computers' QUIC, apps' WebRTC and TURN on three UDP ports, published as they are; the broker's internal API (`proto/openapi/media.yaml`) on the stack's network only | nothing: it reads each workspace's `ca.pem`, `media.pem` and `media.key` from `broker/data`, read-only |
| `prometheus` | Prometheus (profile `metrics`, add it to `COMPOSE_PROFILES`): scrapes the broker's metrics every 15 s inside the stack's network and keeps 15 days (`deploy/prometheus/prometheus.yml`). Its page is on loopback (`PROMETHEUS_PORT`, 9090) | `prometheus` |

On a server, after the first start, do these three things:

1. **Keep a copy of the seal key off the computer.** Whoever has `volumes/openbao/seal/unseal.key` and
   `volumes/openbao/data` has every secret, and without the key OpenBao's data is lost. Back the key up apart
   from `volumes/`.
2. **Take `volumes/openbao/init/init.json` off the computer** and keep it safe. It holds the root token.
   `openbao-init` leaves the setup alone while it is gone; put it back when you need to change the setup.
3. **Register a passkey** right after you claim the workspace ([First owner](#first-owner)).

Settings in `.env`:

- **Your own S3.** Set `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` (and `S3_REGION` if it has
  one) before the first `configure`, which then leaves SeaweedFS out of `COMPOSE_PROFILES`. Later, stop the stack
  and copy the bucket over yourself: the broker moves blobs from disk to a bucket, not from one bucket to another.
- **Mail.** `mise run configure --smtp [--mail-from <address>]` asks for the SMTP URL without showing it (or reads
  `SMTP_URL`), puts `BROKER_SMTP_URL` and `BROKER_MAIL_FROM` into OpenBao and restarts the broker. Until mail is set
  there is no email sign-in, and doctor says so; a lost passkey comes back with `mise run owner-link`.
  `BROKER_MAIL_OUTBOX=1` in `.env` turns email on without mail, writing the codes to
  `volumes/broker/data/mail-outbox.jsonl`.
- **The GitHub App.** Made with GitHub's manifest flow, from a link that works once, for 10 minutes, in two ways.
  *In the app:* the broker's owner (the owner of the first workspace) presses Create GitHub App in Getting started or
  New Project, confirms with a passkey, and the browser goes to GitHub, where they press Create. GitHub sends it back
  to the broker (`/v1/github/app/callback`), which exchanges GitHub's one-use code for the App's id and private key,
  patches `BROKER_GITHUB_APP_ID` and `BROKER_GITHUB_APP_KEY_B64` into `secret/broker` in OpenBao, sends the browser on
  to GitHub's page that installs the App and starts over with them (a re-exec, a few seconds); the Agent writes the
  env file within a minute, so a restart after that has them too. The app then shows Install on GitHub until the App
  reaches a repository; choose **Only select repositories**. The broker asks OpenBao first whether its policy may
  patch `secret/broker` (`bootstrap.sh` gives it `patch` and nothing else there), so an App is never made whose key
  has nowhere to go; a broker whose root token was taken away and whose policy is the older one answers that it
  cannot, and the command below still works. If GitHub made the App and OpenBao then refused the key, the page says
  where to delete the App on GitHub. *From the server:* `mise run configure --github-app [--org <organization>]
  [--app-name <name>]` prints the link, the command exchanges the code, `configure` moves the key to
  `volumes/broker/secrets/github-app.pem` (0600, the stack's user), puts `BROKER_GITHUB_APP_ID` and
  `BROKER_GITHUB_APP_KEY_FILE` into OpenBao and restarts the broker; install the App from the link it prints. The App
  is private, has no webhook, and asks for the permissions [above](#broker); its setup address is the broker's, so
  GitHub brings the browser back to the app after the install. The key never reaches a browser, a log or the
  terminal; the App's client secret and webhook secret are dropped, since the broker signs no one in with the App
  and takes no webhook. The link's state is kept hashed in the data folder and refused when wrong, used or expired,
  and both routes refuse once the broker has an App. Only the owner with a fresh passkey step-up, or someone on the
  server, can start it. The browser has to reach the broker at its public address (`BROKER_PUBLIC_URL`).
- **GitHub sign-in.** Once the broker has an owner, `mise run configure --github-sign-in [--github-login <account>]`
  prints a one-use link (10 minutes). Opened on any device that is signed in to GitHub, it asks you to press Create
  for a second, private GitHub App, which has no permission and no webhook and only signs people in. The account that
  presses Create becomes the owner's GitHub account when the owner has none, so give the link to nobody else;
  `--github-login` refuses every other account. `configure` puts `BROKER_GITHUB_CLIENT_ID` and
  `BROKER_GITHUB_CLIENT_SECRET` into OpenBao, deletes the file the broker wrote the secret to
  (`<data>/github-sign-in.secret`, 0600), and restarts the broker. The secret is never printed.
- **The broker's secrets** (GitHub, SMTP, Apple) go in OpenBao, not `.env`. `deploy/scripts/secret.sh
  KEY=value …` fills keys of `secret/broker` that have no value yet and restarts the broker, with the root token
  from `volumes/openbao/init/init.json` or `BAO_TOKEN`; to change a value,
  `docker compose exec -e BAO_TOKEN=<root token> openbao bao kv patch secret/broker BROKER_SMTP_URL=…`, then
  `docker compose restart openbao-agent broker` (the Agent writes the file again, the broker reads it). Key files
  go in `volumes/broker/secrets/` and are named as `/secrets/<file>` (`BROKER_GITHUB_APP_KEY_FILE=/secrets/github-app.pem`).
- **Machines** come in through the public address (`via+https://<BROKER_HOST>`,
  [above](#machines-through-the-public-address)), so no second port is open. To open the daemon port instead, set
  `DAEMON_BIND=0.0.0.0` and `BROKER_DAEMON_URL=https://<host>:8443`. No TLS proxy may sit in front of that port.
- **VS Code on your computers** ([The editor](workers.md#the-editor)) needs a second name for this computer:
  set `EDITOR_HOST=editor.example.com` beside `BROKER_HOST=agents.example.com`, point it here, and the broker serves
  it as `-editor-url` with a certificate for both names. It must differ from `BROKER_HOST`, so an editor's pages never
  share the app's origin; without it no editor opens.
- **Artifacts' pages** ([artifacts.md](../artifacts.md#the-content-host)) can have a name of their own:
  `CONTENT_HOST=pages.example.com`, pointed here, which the broker serves as `-content-url` with a certificate for
  it too. Without it pages run under the app's `/c/`, in the same sandbox.
- **The remote desktop.** On a domain `configure` sets `REMOTE_DESKTOP=on`, makes `MEDIA_API_TOKEN` and adds the
  `media` profile, which publishes UDP 4443 (computers), 4444 (apps' WebRTC) and 3478 (TURN) straight to this
  computer (`MEDIA_COMPUTERS_PORT`, `MEDIA_WEBRTC_PORT`, `MEDIA_TURN_PORT` move them). Open them in the firewall. A
  proxy or tunnel carries none of them, so with no domain it is off, and `REMOTE_DESKTOP=off` keeps it off on a
  domain. The media process looks `BROKER_HOST` up at start and each minute after, and moves to a new address on
  its own, so a broker whose address changes needs no new setting and no restart. A name behind a proxy that hides
  this computer's address (Cloudflare's orange cloud) points elsewhere: set `MEDIA_PUBLIC_HOST` to a name that
  points here, or fix the address with `MEDIA_PUBLIC_IP`. An older `configure` wrote `MEDIA_PUBLIC_IP` itself; it
  now empties it while the name still gives that address, and `doctor` says when a fixed one is not where the name
  points. The broker writes
  `media.pem` and `media.key` beside each workspace's `ca.pem` and renews them; the media process reads them.
  The broker drives it at `http://media:8090` with `MEDIA_API_TOKEN`, and gives computers and apps the address it
  offers (`MEDIA_PUBLIC_IP`, else the name) with the two ports; with `REMOTE_DESKTOP=off` nothing answers there, so
  a computer's remote desktop shows its still and opening it as video is refused, reason `media`.
  `mise run doctor` probes each port at the public address from this computer, as the HTTPS check does.
- Read OpenBao's release notes before changing its image version.

### Released images

A release (`release.yml`, the `server` job) builds the stack's images for `linux/amd64` and `linux/arm64` and
pushes them to the GitHub Container Registry of the repository: `ghcr.io/<owner>/<repo>/broker:<version>`, built with
ko on `gcr.io/distroless/static-debian12:nonroot` (`deploy/docker/broker.ko.yaml`), and `.../web:<version>` from
`deploy/docker/web.Dockerfile`. Both carry the version every part is released at
([CHANGELOG.md](../../../CHANGELOG.md)). Each image's digest is signed with cosign keyless, as `release.yml` on `main` of that repository, and carries
its SPDX SBOM (syft) as a signed attestation. `mise run images` builds the same images into this computer's Docker
(`tools/release/images.sh`).

In the stack, `.env` names them: `IMAGE_REPO` (`ghcr.io/<owner>/<repo>`) and `BROKER_VERSION`. `configure` fills
both from the checkout's GitHub origin and its newest `v*` tag, and `deploy/scripts/verify-images.sh` checks
each image with cosign before anything starts: `configure` and `mise run up` refuse to start an image whose signature
is not that repository's `release.yml` from `main`, and `doctor` reports each one. To check one by hand:

```sh
cosign verify ghcr.io/<owner>/<repo>/broker:<version> \
  --certificate-identity-regexp '^https://github\.com/<owner>/<repo>/\.github/workflows/release\.yml@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
cosign verify-attestation --type spdxjson ghcr.io/<owner>/<repo>/broker:<version> # the same two flags
```

- **No release yet, or no GitHub origin:** `configure` sets `BROKER_VERSION=dev` and adds
  `deploy/compose/build.yaml` to `COMPOSE_FILE`, which builds both images from this checkout under local names
  (`app-broker`, `app-web`); there is no signature to check. Add the file yourself to run your own changes. A `.env`
  from before released images has `BROKER_VERSION=dev`, so `configure` adds the file once and changes nothing else.
- **A private repository** keeps its packages private: `docker login ghcr.io` on the server with a token that can
  read packages, or make the two packages public on GitHub.
- **Images you sign yourself** (another registry, a fork): set `IMAGE_SIGNER` to the signing identity (a regular
  expression; the issuer stays GitHub Actions') or `IMAGE_KEY` to a cosign public key file.
- **Upgrade:** set `BROKER_VERSION` to the new release in `.env`, then `mise run up`. **Roll back:** the version
  before, then `mise run up`, or `build.yaml` back in `COMPOSE_FILE`.

### The stack's backups

Add `backup` to `COMPOSE_PROFILES` for the backup job (`deploy/compose/backup.yaml`, `deploy/backup/backup.sh`, its
image released with the others). Each day at `BACKUP_HOUR` (3, server time: it reads the server's `/etc/localtime`) it
writes a Postgres dump (`pg_dump -Fc`) and an OpenBao raft snapshot, encrypts each with
[age](https://age-encryption.org) to `BACKUP_AGE_RECIPIENT`, and puts them in the stack's bucket (SeaweedFS or your
own S3) as `stack-backups/postgres-<time>.age` and `stack-backups/openbao-<time>.age`.

- **The key.** Make the pair offline with `age-keygen -o backup.key`, keep `backup.key` off the server like the
  release key, and put only its public `age1…` line in `.env`. Without it the job does not start.
- **What it keeps.** The newest `BACKUP_KEEP` (14) of each kind. It reads each new file back from the bucket and
  compares the bytes before it removes anything, and removes only older files of a kind whose new one checked: a
  failed night removes nothing.
- **What it leaves out.** The keys that open what it holds: OpenBao's seal key (`volumes/openbao/seal/unseal.key`)
  and the data folder (`volumes/broker/data`: `blob.key` or `blob.key.sealed`, `ca.pem`). A backup holding the key
  beside what it opens protects nothing, so keep one copy of those apart from the bucket; `doctor` reminds you.
- **OpenBao.** The job signs in with an AppRole of its own (`volumes/openbao/approle-backup`) whose only right is
  reading the raft snapshot; `openbao-init` makes it, which needs the root token. On a stack whose
  `init.json` you already took away, put it back, `docker compose up -d openbao-init`, then move it away again.
- **Watching it.** `mise run backup` runs one now; `mise run logs backup` shows each run; the last result is in
  `volumes/backup/last`, and `doctor` warns when no run succeeded in two days.

To restore on a new computer: `mise run configure --no-up` there, then copy the old server's seal key over the new
one in `volumes/openbao/seal/unseal.key` and its data folder into `volumes/broker/data`, and:

```sh
age -d -i backup.key postgres-<time>.age > app.dump      # on the computer that holds backup.key
age -d -i backup.key openbao-<time>.age > openbao.snap
docker compose up -d --wait postgres openbao
docker compose run --rm openbao-init                    # initializes the new, empty OpenBao
docker compose exec -T postgres pg_restore -U app -d app --no-owner < app.dump
docker compose cp openbao.snap openbao:/tmp/openbao.snap
docker compose exec -e BAO_TOKEN=<root token in the new init.json> openbao \
  bao operator raft snapshot restore -force /tmp/openbao.snap
```

OpenBao then holds the old server's data, with its root token and AppRoles. Put the old server's `init.json` in
`volumes/openbao/init/`, empty `volumes/openbao/approle/` and `volumes/openbao/approle-backup/` (they name the new
server's roles), run `docker compose run --rm openbao-init` to write them again, move `init.json` away, then
`mise run up`.

The audit log (`volumes/openbao/audit/audit.log`) grows with every call and OpenBao answers nothing it cannot
write there: watch the disk, and rotate the file by moving it away and sending OpenBao a SIGHUP
(`docker compose kill -s HUP openbao`).

Without the `backup` profile, back up by hand, each apart from the others: Postgres (`pg_dump` through `docker compose exec postgres`),
`volumes/broker/data`, `volumes/openbao/data` (stop OpenBao or use `bao operator raft snapshot save`), the seal
key, and the bucket. OpenBao's data holds the only copy of the broker's keys, so `doctor` warns when
`volumes/openbao/backups` (mounted at `/openbao/backups`) has no file from the last 7 days: `docker compose exec -e
BAO_TOKEN=<root token> openbao bao operator raft snapshot save /openbao/backups/<date>.snap`, then copy it off the
computer.

The e2e tests never use this stack: they start Postgres, SeaweedFS and OpenBao from `e2e/compose.yaml`, on loopback
ports with placeholder secrets.

The broker's metrics listener is on inside the stack (`BROKER_METRICS_ADDR=0.0.0.0:9100`) and published on loopback
(`METRICS_PORT`, 9100), so a collector of your own on the same computer can scrape it without the `metrics`
profile. Dashboards and alerts are yours to add.

Not in the stack: more than one computer ([gaps.md](../../engineering/gaps.md)).
