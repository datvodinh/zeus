# Machines and the daemon

## Roles

| Role | Takes | Needs |
| --- | --- | --- |
| `code` | Terminal agent work (`needs.kind: code`) | At least one harness CLI on `PATH`, or the script runner |
| `computer` | Code work and computer-use work (`needs.kind: computer`) | Docker (for the Cua desktop) and a sandbox sidecar command (`-sidecar`) |
| `capability` | Only typed commands from its commands file; never agent sessions | A commands file (`-commands`) and the node's own credentials in its environment |
| `coordinator` | Only coordinator turns; placement gives it no agent runs | The coordinator's host harness CLI on `PATH` |

A `code` or `computer` machine can run coordinators too: any approved machine but a capability node can be a
project's coordinator machine ([coordinator.md](coordinator.md#the-coordinator-machine)). In the apps the
`coordinator` role is the "Runs Threads" switch turned off, in Add a Machine and on the machine's page.

The role and name come from the setup code you created. You can change which agents may run there and the role
later (Machines > the machine, `machine.decide update`).
`machine.decide` takes `role` (`computer`, `code` or `coordinator`) on approve and update; a capability node's role
never changes. A machine that stops running threads keeps the coordinators it hosts and its runs move to your other
machines; turned on again it takes threads at the next placement. Its tile on Machines shows the projects it hosts
instead of a screen.

## Which computers to pair

Servers and desktops that stay on. A worker's job is to give agents a place that runs 24/7: background work,
schedules, coding tasks, anything that goes on while nobody watches, and a project's coordinator. A laptop that
sleeps, travels or shuts down is not encouraged: while it is off its threads wait or move to another computer, a
coordinator it hosts is away until a standby takes over, and messages wait for it to come back.

Nothing stops a laptop from pairing, and a computer does not yet say whether it is a server, a desktop or a laptop,
so the app cannot prefer the one that stays on (interaction contract, section 20).

## Pairing and installing

1. In the app: Machines > Add (or onboarding). The broker returns a one-use code valid 10 minutes and the command for each
   OS:

   ```sh
   curl -fsSL <public-url>/v1/install.sh | sh -s -- CODE-CODE#fingerprint          # macOS, Linux
   $env:SETUP_CODE='CODE-CODE#fingerprint'; irm <public-url>/v1/install.ps1 | iex  # Windows
   ```

2. The script downloads `daemon-<os>-<arch>[.exe]` from the broker's downloads folder into `~/.local/bin` (Windows:
   `%LOCALAPPDATA%\daemon`), runs `daemon pair <daemon-url> <code>`, then starts `daemon run` in the background
   (`nohup`, log in `~/.local/state/daemon.log`; Windows: a hidden process). No admin rights are needed.
3. The daemon pins the broker CA from the code's fingerprint, sends its public key and facts, proves the key, and
   waits (up to 15 minutes) while an "approve this computer" card sits in your Inbox. Approve it there, in the
   Add a Machine sheet or from Machines, with its agents. Details of the handshake: [security.md](security.md#machine-identity).
4. A pairing that was cut off (the command stopped, the network dropped, the wait ran out) is finished by running
   `daemon pair` again with a new code: the broker knows the computer by its key, keeps the name and role it
   first joined with, asks for the key proof again, and does not ask you twice if you already
   approved it. A computer you removed stays out until its key file is deleted.

The install script does not register a service: the daemon does not restart after a reboot or logout until you start
it again. LaunchAgent, `systemd --user` and logon-task installs from the contract are not built ([gaps.md](../engineering/gaps.md)).

To pair by hand, or to give a machine checkouts and apps:

```sh
daemon pair https://broker.example.com:8443 'CODE-CODE#fingerprint'
daemon run -repo org/web=/home/me/src/web -repo org/api=/home/me/src/api -app safari \
           -sidecar 'uv run --project /path/to/worker/sandbox python -m sandbox cua'
```

## The daemon

`worker/daemon/cmd/daemon`. Subcommands:

| Command | What |
| --- | --- |
| `daemon pair <daemon-url> <code#fingerprint>` | Pair this machine |
| `daemon reach <daemon-url>` | Change the URL a paired machine reaches the broker at (restart it after). Key, certificate and identity stay |
| `daemon run` | Connect and take work |
| `daemon version` | Print the version |
| `daemon hook`, `daemon mcp`, `daemon git-credential`, `daemon egress-bridge` | Helpers each harness session starts; they call back on the run's unix socket. Not for people |

`run` flags:

| Flag | Meaning |
| --- | --- |
| `-state` (`DAEMON_STATE_DIR`) | State folder; default `<user config dir>/app-daemon` (`~/.config` on Linux, `~/Library/Application Support` on macOS, `%AppData%` on Windows) |
| `-work` | Per-thread folders; default `<state>/work` |
| `-repo name=path` | A checkout threads may work in (repeatable); reported to the broker and used for placement and worktrees |
| `-app name` | An app this computer can drive (repeatable); matched against `needs.apps` |
| `-harness-bin name=path` | Override a harness executable (repeatable) |
| `-sidecar` (`DAEMON_SIDECAR`) | Command that starts the sandbox sidecar; without it the machine runs no desktops (no computer-use, no standing desktop, no `computer_*` tools for agents) |
| `-editor` (`DAEMON_EDITOR`) | Command of an editor server you may open from the web app (`code serve-web --accept-server-license-terms`, `openvscode-server`, `code-server`); without it this computer opens no editor, whatever the broker asks. It is a terminal on this computer. See [The editor](#the-editor) |
| `-host-screen` (`DAEMON_HOST_SCREEN`) | Command that starts the sidecar on this computer's real screen (Linux X11: `... python -m sandbox host --display :0`); without it the real screen is out of reach whatever the app's switches say. See [agents.md](agents.md#the-real-screen-linux) |
| `-idle` | Close a session's process this long after its last turn (default 10m) |
| `-commands` | A capability node's commands file |
| `-release-key` | Release public key to pin at install (built in with `-ldflags`) |
| `-update-health` | How long a new version has to connect before rollback (default 1m) |
| `-signin-look` | How often to look at which agents are signed in on this computer (default 1m; [What it reports](#what-it-reports)) |
| `-records-url` (`DAEMON_RECORDS_URL`) | A Postgres database to keep the records of the projects this computer hosts in; without it the daemon runs its own ([Records](#records)) |
| `-records-bin` (`DAEMON_RECORDS_BIN`) | A folder with `initdb`, `pg_ctl` and `postgres` to run in place of the pinned download |

`DAEMON_NO_SANDBOX=1` turns off the bubblewrap sandbox probe.

The daemon's environment is also where a computer's owner gives its agents a model key: `ANTHROPIC_API_KEY`,
`CLAUDE_CODE_OAUTH_TOKEN` and `CLAUDE_CONFIG_DIR` (Claude Code), `OPENAI_API_KEY`, `GEMINI_API_KEY`, `XAI_API_KEY`,
and for OpenCode's other providers `OPENROUTER_API_KEY`, `GOOGLE_GENERATIVE_AI_API_KEY`, `GROQ_API_KEY`,
`DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `OPENCODE_API_KEY`. The broker never has these
([agents.md](agents.md#how-an-agent-signs-in-on-a-worker)). Scripts do not inherit them.

State folder contents (all files 0600 in a 0700 folder): `machine.key` (Ed25519), `box.key` (X25519, the key sealed
messages for this computer open with), the machine cert and the broker CA, the machine id and daemon URL, the pinned
release key, `homes/<harness>` (each harness's own config and the sign-ins made on this computer; `homes/codex-key`
for Codex on `OPENAI_API_KEY`; Claude Code has none and uses the computer's own config folder),
`work/<thread id>` (thread folders and worktrees), `records/` and `project/` on a computer that hosts a project
([Records](#records)), and markers such as `codex-login-offered`.

### Connection

A daemon URL is `https://host:port` (the broker's daemon port) or `via+https://host` (the broker's public address:
the same TLS connection inside a WebSocket at `/v1/via`, for a broker behind a tunnel,
[run-a-broker.md](run-a-broker.md#machines-through-the-public-address)).
The daemon keeps one WebSocket to `<daemon-url>/v1/daemon` over mutual TLS, answers the broker's challenge, and then
sends a heartbeat every 15 seconds listing the runs it holds. The broker marks it offline after two missed
heartbeats, and moves its runs elsewhere if it stays away for a minute. On reconnect the broker re-sends runs that were still queued or starting, and each
heartbeat reconciles both ways: a run the daemon holds that the broker has ended or moved elsewhere is cancelled, and a run the
broker shows as running that the daemon no longer holds (it restarted) is ended and its thread placed again
([threads.md](threads.md#moves-and-checkpoints)). Reconnects back off from 1 s to
30 s. Requests made while the socket is down wait for the next connection and retry.

### What it reports

At pairing and every hello: hostname, OS (`macos`, `linux`, `windows`), architecture, version, the harnesses it
found, its repos and apps, whether it can sandbox scripts (`bwrap` with a working network namespace), and for a node
its commands. Facts are reported by the machine; placement trusts them.

It says which of its agents are signed in on it (`Machine.sign_ins`, one row a harness it has: `yes`, `no` or
`unknown`, by `subscription` or `api_key`, and the account and plan where the CLI's own file names them). The daemon
looks when it starts and every minute after (`-signin-look`), apart from the connection, and a heartbeat carries the
list (`Heartbeat.sign_ins`; one goes at once when the list changed). It reads the CLI's own sign-in (Codex's
`auth.json` or its answer to `account/read`, OpenCode's and Grok Build's `auth.json`, Claude Code's
`.credentials.json` or `CLAUDE_CODE_OAUTH_TOKEN`) and whether the daemon's own environment holds a key the agent
runs on (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY`, `XAI_API_KEY`, and for OpenCode any provider's).
Claude Code may keep its sign-in in the system's keychain, where only it looks: without a token, a file or a key it
is `unknown`, and a run finds out. The broker stores that list and nothing of a sign-in: no token and no key. It
writes the list into the computer's facts as a merge of that one key (`MergeMachineFacts`), as it writes your
description and labels, so an edit of one at the same moment never undoes the other.

It also says what the computer has (`Machine.hardware`, read once when the daemon starts): the processor's name and
core count, memory and the size of the disk its home folder is on, and the graphics card where it can tell quickly
(the chip on an Apple silicon Mac, `nvidia-smi` elsewhere; not on an Intel Mac, where only the system profiler names
it and takes a second or more of a daemon's start). Each heartbeat carries how busy it is (`Heartbeat.load`, read
every 10 seconds apart from the heartbeats, so a slow reading never makes one late): the
1-minute load average as a share of the cores, the share of memory in use and the free bytes on that disk. A reading
it cannot take is 0, empty, or below 0 for a share (the processor load on Windows). The daemon runs a few system
commands for this (`worker/daemon/utils/hardware`) and adds no dependency. Placement reads none of it.

The broker adds what it sees: online or not, `activity` (`work` while a run is active on it, `idle`, `off`),
`last_seen_ms` (its last heartbeat) and `last_active_ms` (when its latest agent run or scheduled script started or
ended), which the iPhone shows as "Idle · 2h". The latest load is kept in memory with the connection, not in the database:
`machine.list` returns it while the computer is online, and no event is sent when it changes, so a page that shows it
asks again (the web asks every 15 seconds).

Two things about a computer are yours, not the daemon's: a **description** of what it is for (at most 500 characters;
`SetupCodeCreate.description` sets it when the computer joins) and **labels**, free `key=value` text (at most 20, of
64 characters each). `machine.decide` with `update` sets either and leaves the one it does not carry; a daemon's next
hello keeps both. They are shown on the computer's page and given to the coordinator by its `fleet` tool, with the
hardware. Placement does not read them.

### The editor

A daemon started with `-editor <command>` (or `DAEMON_EDITOR`) offers an editor: `Machine.editor`. The command is
the editor server you chose and installed, for example `code serve-web --accept-server-license-terms` (VS Code's
own; the flag is you accepting Microsoft's server license), `openvscode-server` or `code-server`. The daemon
installs nothing and accepts nothing for you. When the broker asks (`editor_start`), it starts the command with a
unix socket in a private folder and the path it is served under, in the folder asked for: the thread's
(`<work>/<thread>`), else the project's files (`<work>/projects/<project>`), else the work folder. For each
connection the broker wants (`editor_dial`) the daemon opens one more connection to the broker with its
certificate (`GET /v1/editor/conn`) and joins it to the socket. It stops the editor when told, when it connects to
the broker anew and when it exits. Without `-editor` it refuses. Not on Windows yet. The broker needs
`-editor-url` for any of this ([security.md](security.md#the-editor)).

### The project's clone

The computer that runs a project's coordinator keeps a clone of the project's one repository in
`<state>/project/repos/<project>`. Beside each coordinator turn, not before it, the daemon asks the
broker for the project's credential (`GitCredentialGet` with `project`), then clones or fetches; one at a time a
project, and a failure is logged and tried again at the next turn. The broker routes the ask to the project's home,
which answers only that computer, and fills the token on its way there ([security.md](security.md#secrets-the-vault-and-leases)). Nothing reads the
clone yet: the project's state in `.zeus/` is written through the GitHub App, not the clone
([architecture.md](architecture.md#storage)).

### Records

Partly built ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md)): this database is to keep only the live streams (chat, the event log), a project's durable
agentic state moving to `.zeus/` in its git repository. The instructions and thread summaries are there now, with the
records keeping changes not yet pushed (`state_changes`); memory, schedules and policy are still rows here.

The computer that hosts a project keeps a database for that project's records
(`worker/daemon/records`). A computer that hosts nothing has none.

```mermaid
flowchart LR
    first["First coordinator turn or relayed call<br/>(or a records folder from before)"] --> given{"-records-url given?"}
    given -- yes --> use["Use that database"]
    given -- no --> bin{"Postgres unpacked<br/>in the user cache?"}
    bin -- no --> dl["Download the pinned build,<br/>check its SHA-256, unpack"]
    bin -- yes --> init
    dl --> init["initdb on first use,<br/>then pg_ctl start on a free loopback port"]
    init --> schema["Bring the schema up to date,<br/>start the project side on it"]
    use --> schema
    schema --> ready["records: ready"]
```

- **When it opens.** With the first coordinator turn or relayed call the computer gets, and at start on a computer
  that has a `records/` folder from before (the folder is made also when the database is one it was given, as the
  mark that this computer keeps records). It opens in the background: a turn never waits for it.
- **Its own Postgres.** Without `-records-url` the daemon runs PostgreSQL 17 itself. The build comes from the
  embedded-postgres-binaries releases on Maven Central (Linux and macOS on x86-64 and arm64, Windows on x86-64), is
  checked against a SHA-256 pinned in the daemon and unpacked once into `<user cache dir>/app-daemon`. `-records-bin`
  runs binaries you installed instead.
- **Where it lives.** `<state>/records/data` is the data folder, `password` the one password (0600), `postgres.log`
  its log. It listens on `127.0.0.1` on a free port chosen at each start, has no unix socket and asks for the
  password (`scram-sha-256`).
- **Life.** It stops with the daemon. A daemon that died leaves it running; the next one stops that server and
  starts its own. Postgres does not run as root, so a daemon that runs as root needs `-records-url`.
- **What it says.** `HostInfo.records` through the relay: `state` (`starting`, `ready`, `failed`), `engine`
  ("PostgreSQL 17.12"), `managed`, `error`, `since_ms` (when this computer first made the database) and `schema`
  (the newest migration applied). A failure is tried again after a minute.
- **The project side runs on it.** Once the database answers, the daemon applies the same migrations the broker
  applies to its own (`db.Up`) and starts the project side on it (`worker/daemon/host`): the same
  assembly the broker runs (`project/side`), with its own event log, its housekeeping every second and
  its files in `<state>/project/blobs`. The records count as ready only after that.

- **The mirror.** The project side reads your computers' rows and the workspace's settings (the settings, the
  agents, the saved approval rules, the model lists) from its own database, and the control side owns them. So the
  computer says hello to the broker when its project side starts and each time it connects, and the broker sends
  it a copy: at hello, when a computer connects or leaves, at once when you change a computer, the settings or an agent
  (added, changed or removed) in an app, so a thread started right after runs where the agent may, and within a second of any other change
  (`broker/internal/gateway/homes`). The copy also says which computers are connected.
  A change to them goes to the broker, never into the copy: the settings, agents and rules you save in an app are
  the broker's own requests, and an "always allow" you answer on a card of such a project is sent to the broker by
  that computer (`control.save_rule`), which sends the new copy at once.

```mermaid
sequenceDiagram
    participant H as Computer with records
    participant B as Broker
    H->>B: host_frame hello {schema}
    B->>H: host_frame mirror {machines, settings, online, paces}
    H->>H: write the rows into its records
    Note over B: a computer is paired, changed, connects or leaves, or a setting changes
    B->>H: host_frame mirror (only when it differs from the last one taken)
```

When the broker runs with `-records-on-host=false`, the database holds only that mirror: the broker holds every
project's chat, threads and the rest and answers for them. Otherwise (the default), a new project whose coordinator computer you
chose is created in this database, a project the broker held is carried into it
([architecture.md](architecture.md#a-project-the-broker-held)), and the broker is the road for both
([architecture.md](architecture.md#a-project-on-its-computer)). What the project side asks the control side (leases,
sign-ins, model lists) goes through the same tunnel (`shared/seam/remote`).

## Capability nodes

A node is a daemon with role `capability` and a commands file. It answers typed commands with its own credentials,
so the secrets it uses never leave that machine.

```json
{
  "commands": [
    {
      "name": "failed_orders",
      "description": "Orders that failed in the last N hours",
      "args": [{ "name": "hours", "type": "int", "min": 1, "max": 48 }],
      "returns": "rows, max 100",
      "write": false,
      "run": ["psql", "-At", "-c", "select id, error from orders where failed_at > now() - interval '{{hours}} hours'"],
      "secrets": ["PGPASSWORD"],
      "timeout_s": 30,
      "max_rows": 100
    }
  ]
}
```

- Unknown fields are refused. Arguments are `int` (with `min`/`max`) or `string` (with `enum` or a whole-string
  `pattern`), optionally `optional`.
- `run` is an argv template with `{{arg}}` placeholders; it runs without a shell, with only the variables in
  `secrets` from the node's own environment. Output is capped (rows and bytes) and those secret values are redacted.
- Threads call it with `capability_call(node, command, args)`; it shows in `sessions_list` as `n_<machine>`. Approval
  rules and limits: [security.md](security.md#capability-nodes). The node's page in Machines lists its recent calls.

## Self-update

Build each daemon with the version and release key, sign the folder, and the broker offers it:

```sh
go run ./cmd/release keygen -out release.key        # once; keep it offline. Prints the public key
VERSION=1.2.0 RELEASE_KEY=<public key> mise run //worker/daemon:dist   # GoReleaser: every OS, into dist/downloads
go run ./cmd/release sign -key release.key -version 1.2.0 dist/downloads/   # writes release.json and release.json.sig
```

Merging the daemon's release PR does the build on GitHub (`release.yml`): the six `daemon-<os>-<arch>` binaries and
`checksums.txt` go to the Cloudflare R2 bucket under `daemon/v1.2.0/` and `daemon/latest/`
(`mise run //worker/daemon:publish`, with the `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID` and
`R2_SECRET_ACCESS_KEY` repository secrets), on the `daemon-v1.2.0` GitHub release and in a workflow artifact, built
with the public key in the repository variable `DAEMON_RELEASE_KEY`. GitHub never holds the private key, so to offer that release, download
its files into the broker's downloads folder and run `release sign` there.

The broker notices a new `release.json` within 30 s and offers it to every connected daemon on another version. Each
daemon checks the signature against the key it pinned at install, takes only newer versions, verifies the binary's
SHA-256, waits until no work runs, swaps (keeping `daemon.old`), and rolls back if the new binary does not connect
within a minute. Windows uses the same scheme; a real Windows worker is not yet verified.
