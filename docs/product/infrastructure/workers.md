# Workers and the daemon

A worker is one of your own computers, paired with the broker, that gives agents a place to run around the clock.
The daemon on it keeps one connection to the broker and runs everything the worker does.

## Roles

| Role | Takes | Needs |
| --- | --- | --- |
| `code` | Terminal agent work (`needs.kind: code`) | At least one harness CLI on `PATH`, or the script runner |
| `computer` | Code work and computer-use work (`needs.kind: computer`) | Docker (for the Cua desktop) and the sandbox sidecar (`sandbox-sidecar`, or a command with `-sidecar`) |
| `capability` | Only typed commands from its commands file; never agent sessions | A commands file (`-commands`) and the node's own credentials in its environment |
| `coordinator` | Only coordinator turns; placement gives it no agent runs | The coordinator's host harness CLI on `PATH` |

A `code` or `computer` machine can run coordinators too: any approved machine but a capability node can be a project's
coordinator machine ([hosts.md](hosts.md#the-coordinator-machine)). The apps give every
machine you add its whole role, so it runs threads; one that had "Runs threads" off keeps the `coordinator` role until
you remove it and add it again.

The role and name come from the setup code you created (no name there: the computer's hostname). You can change its
name, which agents may run there and the role later (Machines > the machine, `machine.decide update`). A name is one
line of at most 64 characters, trimmed, never empty, and two computers may share one. An agent's list of machines and a
connection's computers name computers by name, so a rename rewrites them in the same transaction; while another
computer still has the old name they keep it and add the new one. A daemon that is connected takes the new name at
once (on the broker and on the computers that hold projects), so the runs it starts from then on carry it; its next
hello keeps the name, as it keeps the description. `machine.decide` takes `role` (`computer`, `code` or
`coordinator`) on approve and update; a capability node's role never changes. A machine that stops running threads
keeps the coordinators it hosts and its runs move to your other machines; turned on again it takes threads at the next
placement. Its tile on Machines says how many projects it runs.

## Which computers to pair

Servers and desktops that stay on. A worker's job is to give agents a place that runs 24/7: background work,
schedules, coding tasks, anything that goes on while nobody watches, and a project's coordinator. A laptop that
sleeps, travels or shuts down is not encouraged: while it is off its threads wait or move to another computer, a
coordinator it hosts is away until a standby takes over, and messages wait for it to come back.

Nothing stops a laptop from pairing, and a computer does not yet say whether it is a server, a desktop or a laptop,
so the app cannot prefer the one that stays on (interaction contract, section 20). The install script runs the
daemon as a user service (a LaunchAgent, a `systemd --user` unit with linger, a logon task), so it comes back after
a crash and a reboot: on Linux with no login, on macOS and Windows once someone logs in
([onboarding.md](onboarding.md#the-daemon-as-a-user-service)).

## The daemon

`worker/daemon/cmd/daemon`. Subcommands:

| Command | What |
| --- | --- |
| `daemon pair <daemon-url> <code#fingerprint>` | Pair this machine |
| `daemon paired` | Exit 0 when this computer is paired, 1 when it is not or the broker removed it; the install script asks it before `--service` |
| `daemon setup [-install-url <url>]` | Print what is left to finish on this computer ([Finish setup](onboarding.md#finish-setup)); the install script ends with it |
| `daemon reach <daemon-url>` | Change the URL a paired machine reaches the broker at (restart it after). Key, certificate and identity stay |
| `daemon run` | Connect and take work |
| `daemon version` | Print the version |
| `daemon hook`, `daemon mcp`, `daemon git-credential`, `daemon egress-bridge` | Helpers each harness session starts; they call back on the run's unix socket. Not for people |
| `daemon keep` | Holds the program of one agent, so that it [outlives the daemon](#agents-that-outlive-the-daemon). The daemon starts it. Not for people |

`run` flags:

| Flag | Meaning |
| --- | --- |
| `-state` (`DAEMON_STATE_DIR`) | State folder; default `<user config dir>/app-daemon` (`~/.config` on Linux, `~/Library/Application Support` on macOS, `%AppData%` on Windows) |
| `-work` | Per-thread folders; default `<state>/work` |
| `-repo name=path` | A checkout threads may work in (repeatable); with one, the checkouts given on the computer's page are not used; reported to the broker and used for placement and worktrees. Not needed: a thread in a repository the computer has no checkout of works in the daemon's own clone of it |
| `-app name` | An app this computer can drive (repeatable); matched against `needs.apps` |
| `-harness-bin name=path` | Override a harness executable (repeatable) |
| `-sidecar` (`DAEMON_SIDECAR`) | Command that starts the sandbox sidecar; it wins over the choice on the computer's page. Without it the daemon uses `sandbox-sidecar` where it finds that and Docker or Podman; given empty, or with neither, the machine runs no desktops (no computer-use, no `computer_*` tools for agents) |
| `-editor` (`DAEMON_EDITOR`) | Command of an editor server you may open from the web app (`code serve-web --accept-server-license-terms`, `openvscode-server`, `code-server`). It wins over the choice on the computer's page; given empty, this computer opens no editor. It is a terminal on this computer. See [Settings](#settings) and [The editor](#the-editor) |
| `-remote-helper`, `-remote-sunshine` (`DAEMON_REMOTE_HELPER`, `DAEMON_REMOTE_SUNSHINE`) | The capture helper and the encoder it starts: with them the computer offers a remote desktop, off until you turn it on with your passkey. The web app shows it ([The remote desktop](desktops.md#the-remote-desktop)) |
| `-host-screen` (`DAEMON_HOST_SCREEN`) | Command that starts the sidecar on this computer's real screen (Linux X11: `... python -m sandbox host --display :0`); without it the real screen is out of reach whatever the app's switches say. See [desktops.md](desktops.md#the-real-screen-linux) |
| `-idle` | Close a session's process this long after its last turn; it wins over the time chosen on the computer's page (neither: 10m) |
| `-lock-settings` (`DAEMON_LOCK_SETTINGS=1`) | Take no setting from the computer's page: only the flags count ([Settings](#settings)) |
| `-commands` | A capability node's commands file |
| `-sock`, `-computer` | Internal: the session socket and whether to offer computer tools, passed when the daemon starts itself as a session's hook or MCP server |
| `-editor-downloads` (`DAEMON_EDITOR_DOWNLOADS`) | Where VS Code is downloaded from when you choose it and it is not there (default Microsoft's update service); `off` installs nothing |
| `-release-key` | Release public key to pin at install (built in with `-ldflags`) |
| `-update-health` | How long a new version has to connect before rollback (default 45s) |
| `-signin-look` | How often to look at which agents are signed in on this computer (default 1m; [What it reports](#what-it-reports)) |
| `-records-url` (`DAEMON_RECORDS_URL`) | A Postgres database to keep the records of the projects this computer hosts in; without it the daemon runs its own ([Records](#records)) |
| `-records-bin` (`DAEMON_RECORDS_BIN`) | A folder with `initdb`, `pg_ctl` and `postgres` to run in place of the pinned download |

`DAEMON_NO_SANDBOX=1` turns off the bubblewrap sandbox probe.

The daemon's environment is also where a computer's owner gives its agents a model key: `ANTHROPIC_API_KEY`,
`CLAUDE_CODE_OAUTH_TOKEN` and `CLAUDE_CONFIG_DIR` (Claude Code), `OPENAI_API_KEY`, `GEMINI_API_KEY`, `XAI_API_KEY`,
and for OpenCode's other providers `OPENROUTER_API_KEY`, `GOOGLE_GENERATIVE_AI_API_KEY`, `GROQ_API_KEY`,
`DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `OPENCODE_API_KEY`. The broker never has these
([harnesses.md](harnesses.md#how-an-agent-signs-in-on-a-worker)). Scripts do not inherit them.

State folder contents (all files 0600 in a 0700 folder): `machine.key` (Ed25519), `box.key` (X25519, the key sealed
messages for this computer open with; on Windows both are `.dpapi` files only that user can open
([identity.md](identity.md#machine-identity))), the machine cert and the broker CA, the machine id and daemon URL, the pinned
release key, `homes/<harness>` (each harness's own config and the sign-ins made on this computer; `homes/codex-key`
for Codex on `OPENAI_API_KEY`; Claude Code has none and uses the computer's own config folder),
`work/<thread id>` (thread folders and worktrees, kept between runs; beside each, `.base` holds the commit its branch started at, `.from` the checkpoint put into it, and `.making` stands there while it is being made; `work/repos/<owner>/<name>` is the daemon's own clone of a repository no `-repo` names, cloned with the run's read token and fetched for each new thread; `work/projects/<project>/<thread id>` is a run's copy of the project's files; a deleted project's go with `ProjectForget`, [hosts.md](hosts.md#deleting-a-project)), `records/` and `project/` on a computer that hosts a project
([Records](#records)), `settings.json` (what you chose on the computer's page), `agents.db`, `boxes/`, `desks/`, `talks/` and `push.sock` for [the agents that are here](#agents-that-outlive-the-daemon), and markers such as `codex-login-offered`.

### Connection

A daemon URL is `https://host:port` (the broker's daemon port) or `via+https://host` (the broker's public address:
the same TLS connection inside a WebSocket at `/v1/via`, for a broker behind a tunnel,
[run-a-broker.md](run-a-broker.md#machines-through-the-public-address)).
The daemon keeps one WebSocket to `<daemon-url>/v1/daemon` over mutual TLS, answers the broker's challenge, and then
sends a heartbeat every 15 seconds listing the runs it holds, a coordinator's among them. With each it pings the broker,
and when no answer comes within 15 seconds it drops the connection and makes a new one: a line lost without a word (a
Wi-Fi left, a router restarted) looks open for many minutes. The broker marks it offline after two missed
heartbeats, and moves its runs elsewhere if it stays away for a minute. On reconnect the broker re-sends runs that were still queued or starting, and each
heartbeat reconciles both ways: a run the daemon holds that the broker has ended or moved elsewhere is cancelled
(never one whose project's computer is only away or not yet back after a broker restart,
[hosts.md](hosts.md#following-the-coordinator)), a run the
broker shows as running that the daemon no longer holds is ended and its thread placed again
([placement.md](placement.md#moves-and-checkpoints)), and one that got lost on its way to the daemon is sent once more. A heartbeat that comes while the project's database does not
answer decides nothing: the next one does. Reconnects back off from 1 s to
30 s. Requests made while the socket is down wait for the next connection, and one whose connection ended before its
answer goes out again on it. A running agent outlives the connection it was started on the same way: its next command,
its agent tools and an approval it waits for wait too, and go on when the broker is back. A tool call that was already
sent goes out again and is still carried out once, because it has an id ([protocol.md](protocol.md#journals)).

An app's question that reaches the computer just before its connection ends is answered on the next one, as long as the
app still waits (15 seconds).

### Agents that outlive the daemon

The program of an agent is not a child of the daemon. A process of its own holds it, `daemon keep`, one a run: its keeper.
Another, `daemon desk`, holds the desktop that an agent works on. And all that is said to the agent and all that it does is
in its journal, on this computer's disk before anything follows from it, with a copy where the project's records are
([protocol.md](protocol.md#journals)). So whatever ends, the thread goes on, and so do the project's coordinator, a
scheduled script and the built-in computer-use agent:

| What ends | What becomes of the agent |
| --- | --- |
| The connection, the broker, the project's computer | It works on. What it did meanwhile is sent when they are back |
| The daemon, by a crash, a restart or an update | It works on, on its desktop too. The next daemon goes on with the program that is there |
| The program | The turn goes on in a new one, in the same session, which is told what became of the step that was cut off. One that does nothing for 30 minutes (3 hours in the middle of a step) is ended, and counts as one that ended by itself. After three in a row that came to nothing the thread fails, with Retry. A script is not told anything: its command runs again |
| The computer, by a restart or a power cut | The same, from the journal. The agent is told that the last minute of its files may be missing. Its next step on a screen boots a new desktop |
| The computer, for more than a minute | A new agent goes on elsewhere, from the lines and the work that had left it ([placement.md](placement.md#moves-and-checkpoints)) |

| On the computer | What |
| --- | --- |
| `agents.db` | The journal of every agent that is or was here, one SQLite file. A line is on the disk before anything follows from it. A journal of an agent that is gone is deleted after 7 days. A file that cannot be read is put aside (`agents.db.broken`), and the journals come from the project again |
| `boxes/<box>/` | One keeper: what its harness has said, for a daemon that comes later. Values of connections are hidden in it. Deleted when the run is over |
| `desks/<box>/` | One desktop of a run: whose it is and the command that boots it. Deleted when the run is over |
| `talks/<thread id>.md` | The talk so far, where it is too long for the note that a new program begins with |
| `push.sock` | Where the keepers ask whether a push may go out |

What a harness needs from the daemon waits for the next one: a step to allow, one of its tools, a question, git's
credentials. Only what shows the computer's real screen is the daemon's child: an agent's next step there starts it again.
A keeper that no daemon comes back to ends its harness and itself after an hour, and within a second when its folder is
deleted, and a desktop does the same. So after the service was stopped for good, an agent may work on for that hour: delete
`boxes/` and `desks/` in the state folder to end them all at once. On Linux with systemd each of them is a unit of its own
beside the daemon's (`systemctl --user list-units 'apart-*'`), so a stop of the service does not end it.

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
description, so an edit of one at the same moment never undoes the other.

It also says what the computer has (`Machine.hardware`, read once when the daemon starts): the processor's name and
core count, memory and the size of the disk its home folder is on, and the graphics card where it can tell quickly
(the chip on an Apple silicon Mac, `nvidia-smi` elsewhere; not on an Intel Mac, where only the system profiler names
it and takes a second or more of a daemon's start). Each heartbeat carries how busy it is (`Heartbeat.load`, read
every 10 seconds apart from the heartbeats, so a slow reading never makes one late): the
1-minute load average as a share of the cores, the share of memory in use and the free bytes on that disk. A reading
it cannot take is 0, empty, or below 0 for a share (the processor load on Windows). The daemon runs a few system
commands for this (`worker/daemon/utils/hardware`) and adds no dependency. Placement reads none of it, and no
app shows it: the coordinator's `fleet` tool does.

The broker adds what it sees: online or not, `activity` (`work` while a run is active on it, `idle`, `off`),
`last_seen_ms` (its last heartbeat) and `last_active_ms` (when its latest agent run or scheduled script started or
ended). The latest load is kept in memory with the connection, not in the database:
`machine.list` returns it while the computer is online, and no event is sent when it changes, so who wants
it asks again.

Its name is yours (above), and so is its **description**, "What it does for you" (at most 500 characters;
`SetupCodeCreate.description` sets it when the computer joins, `machine.decide` with `update` changes it, and a daemon's
next hello keeps it). It is shown on the computer's page and given to the coordinator by its `fleet` tool, with the
hardware. Placement does not read it. The labels computers had before contract v1.107 are at the end of it.

### Settings

You set some of what a computer does from the apps, with no flag and no restart (`machine.decide {settings}`):

| Setting | Values | Flag that wins over it |
| --- | --- | --- |
| Editor | `off`, or one the daemon found: `code-server`, `openvscode-server`, `vscode`; or `vscode` where it can install it. On needs your passkey | `-editor` |
| Agent desktops (no row in the apps) | On or off; on where the daemon finds what they need, until you say otherwise | `-sidecar` |
| Close idle sessions (no row in the apps) | After 5, 10, 30 or 60 minutes | `-idle` |
| Checkouts | Folders on that computer. Adding one needs your passkey | `-repo` |

The Mac, and the web on a desk, have the editor as "VS Code" and the checkouts as "Code folders" on the machine's page
([apps.md](../apps.md#machines)). The other two have no row: what was chosen before holds.

- **A name, never a command.** The daemon looks for the editors it knows on its `PATH` at start and every hour and
  reports their names; the command behind each name is written in the daemon (`worker/daemon/settings`). A name it did
  not find starts nothing, but for `vscode`, which it installs ([below](#installing-vs-code)). `vscode` runs `code serve-web --accept-server-license-terms`: choosing it accepts
  Microsoft's server license.
- **The broker keeps what you chose, the daemon says what holds** (`Machine.settings`: `chosen`, `applied`). The daemon
  gets all of it after each hello and at each change, keeps it in `settings.json` so a start without the broker holds
  the same, and answers with `settings_report`. A change made while the computer is away holds when it is back.
- **The computer has the last word.** A flag wins, and the row names it in `local`; `-lock-settings` takes nothing from
  the page. The broker refuses a change to either (`conflict`, reason `local` or `locked`), and one to a daemon too old
  to take settings (`unavailable`, reason `version`).
- **Desktops are on where they can run.** The daemon looks for the sidecar's program, `sandbox-sidecar`
  (`uv tool install worker/sandbox` from a checkout of this repository), and asks Docker or Podman whether it answers:
  the sidecar itself starts without one and fails at the first desktop. `desktops_found` says that both are there.
- **A checkout is a folder, not a name.** The app sends the path; the daemon says which repository it is (`owner/name`
  of its origin, or the folder's name without one). It must be the top folder of a git repository that the daemon's
  user owns, given by its real path: not a home folder or one above it, a worktree, a link, or a folder the daemon
  keeps its own files in, because a sandboxed script can read every checkout. Why one is refused is in `errors` under
  `checkouts:<path>`. The first of two folders of one repository holds. With one `-repo` flag only the flags' count.
- **Running agents go on.** One that has a desktop or works in a checkout keeps it to the end; the next takes the new
  choice. A new idle time holds from the next time a session goes idle. Turning the editor off ends
  the open ones at once.

### Installing VS Code

A computer without VS Code says that it can install it (`Machine.settings.installs`), and the page offers Install VS
Code. Choosing it is the same change as turning an editor on, with the same passkey: the broker sends the name, never
an address or a command. The daemon (`worker/daemon/editor/vscode`) then downloads Microsoft's own `code` program, about
5 MB, from its update service, checks it against the SHA-256 the service gives, keeps it in `<state>/bin` and turns it
on. It needs no administrator, no `PATH` and no new sign-in, on Windows, macOS and Linux. The `code` on the computer's
own `PATH` is used in its place where there is one.

A download that fails leaves nothing, and its reason is in `errors` under `editor`. It is tried again within the hour, when the
daemon looks for its tools, or at once when you choose Off and then VS Code. Nothing is installed with
`-editor-downloads off`, with `-editor` or with `-lock-settings`. code-server and openvscode-server are still yours to
install.

### The editor

A computer offers an editor (`Machine.editor`) when you turned one on in its [settings](#settings) or its daemon was
started with `-editor <command>` (or `DAEMON_EDITOR`). A flag's command is
the editor server you chose and installed, for example `code serve-web --accept-server-license-terms` (VS Code's
own; the flag is you accepting Microsoft's server license), `openvscode-server` or `code-server`. On Windows it is
VS Code's own: the other two have no build there. The daemon
installs only VS Code and only once you choose it, and accepts nothing you did not choose. When the broker asks (`editor_start`), it starts the command with a
unix socket in a private folder (on Windows a named pipe with a random name, which Windows opens only to that user
and administrators) and the path it is served under, in the folder asked for: the thread's
(`<work>/<thread>`), else the project's files (`<work>/projects/<project>`), else the work folder. Asked for
trees (`EditorStart.trees`), it writes `trees.code-workspace` in the session's folder: one folder per tree this
computer holds, named by the thread's title, with each tree whose agent is in a turn read-only; it rewrites the file
when a turn starts or ends, and reports `workspace` so the broker opens the editor on it. Each session keeps its own
data folders under `<state>/editor` with settings that keep VS Code quiet (no AI features, no welcome page, no trust
prompts). The editor's git gets the session's environment: a credential helper and a hooks folder that both call
the daemon (`editor-hook`), and a proxy of the session's own that takes its pushes to the broker's gate, so a commit
waits for the agent's turn to end and a push goes only to the thread's branch ([security.md](security.md#the-editor),
[secrets.md](secrets.md#the-push-gate)). For each
connection the broker wants (`editor_dial`) the daemon opens one more connection to the broker with its
certificate (`GET /v1/editor/conn`) and joins it to the socket. It stops the editor when told, when it connects to
the broker anew and when it exits. With none turned on it refuses. The broker needs
`-editor-url` for any of this ([security.md](security.md#the-editor)); the stack sets it from `EDITOR_HOST`
([run-a-broker.md](run-a-broker.md)). `code serve-web` fetches VS Code's server on its first start, so the first
open shows a waiting page that reloads itself until the workbench is there.

### The project's clone

The computer that runs a project's coordinator keeps a clone of the project's one repository in
`<state>/project/repos/<project>`. Beside each coordinator turn, not before it, the daemon asks the
broker for the project's credential (`GitCredentialGet` with `project`), then clones or fetches; one at a time a
project, and a failure is logged and tried again at the next turn. The broker routes the ask to the project's home,
which answers only that computer, and fills the token, one that only reads, on its way there ([secrets.md](secrets.md#secrets-the-vault-and-leases)). Nothing reads the
clone yet: the project's state in `.zeus/` is written through the GitHub App, not the clone
([storage.md](storage.md#storage)).

### Records

Partly built ([the git-as-source-of-truth design](../../projects/git-source-of-truth/design.md)): this database is to keep only the live streams (chat, the event log), a project's durable
agentic state moving to `.zeus/` in its git repository. The instructions, thread summaries and memory entries are
there now, written by the project's one writer from the rows here, which keep what it applied, the changes not yet
pushed (`state_changes`), what it last wrote at each path (`state_files`), the changes on the branch held for you
or, in memory, for the coordinator (`state_holds`) and the threads' file proposals (`file_proposals`) ([storage.md](storage.md#one-writer)); so are
schedules (their rows what the files follow) and the project's policy (the trusted file in `policy_files`). The
project's artifacts are rows here too (`artifacts`, `artifact_versions`), their files sealed blobs and their source
in `.zeus/artifacts/` ([artifacts.md](../artifacts.md#versions-and-where-they-live)); they go with the project like
every other record.

The computer that hosts a project keeps a database for that project's records
(`worker/daemon/records`). A computer that hosts nothing has none.

```mermaid
flowchart LR
    first["First relayed call<br/>(or a records folder from before)"] --> given{"-records-url given?"}
    given -- yes --> use["Use that database"]
    given -- no --> bin{"Postgres unpacked<br/>in the user cache?"}
    bin -- no --> dl["Download the pinned build,<br/>check its SHA-256, unpack"]
    bin -- yes --> init
    dl --> init["initdb on first use,<br/>then pg_ctl start on a free loopback port"]
    init --> schema["Bring the schema up to date,<br/>start the project side on it"]
    use --> schema
    schema --> ready["records: ready"]
```

- **When it opens.** With the first relayed call the computer gets, which a new project begins with, and once the daemon
  has connected on a computer that has a `records/` folder from before (the folder is made also when the database is one it
  was given, as the mark that this computer keeps records). It opens in the background, and `HostInfo.records` says how far
  it is.
- **Its own Postgres.** Without `-records-url` the daemon runs PostgreSQL 17 itself. The build comes from the
  embedded-postgres-binaries releases on Maven Central (Linux and macOS on x86-64 and arm64, Windows on x86-64), is
  checked against a SHA-256 pinned in the daemon and unpacked once into `<user cache dir>/app-daemon`. `-records-bin`
  runs binaries you installed instead.
- **Where it lives.** `<state>/records/data` is the data folder, `password` the one password (0600), `postgres.log`
  its log. It listens on `127.0.0.1` on a free port chosen at each start, has no unix socket and asks for the
  password (`scram-sha-256`).
- **Life.** It stops with the daemon, and before a new version of that is tried
  ([updates.md](updates.md#self-update)). A daemon that died leaves it running; the next one stops that server and starts its
  own. One that ends while the daemon runs, killed or for want of memory, is started again within seconds; until then the
  project side is closed, as while a daemon restarts, so agents work on and what they say waits. A database you gave is
  yours to keep up. Postgres does not run as root, so a daemon that runs as root needs `-records-url`.
- **When the computer is removed.** Its records stay on it, and the broker hands on each project they held: to a
  standby with a copy, to a restore from the backup, or listed as lost with it until you archive it
  ([hosts.md](hosts.md#a-removed-computers-projects)).
- **What it says.** `HostInfo.records` through the relay: `state` (`starting`, `ready`, `failed`), `engine`
  ("PostgreSQL 17.12"), `managed`, `error`, `since_ms` (when this computer first made the database) and `schema`
  (the newest migration applied). A failure is tried again, after a second and then after longer and longer, a minute at
  most.
- **The project side runs on it.** Once the database answers, the daemon applies the same migrations the broker
  applies to its own (`db.Up`) and starts the project side on it (`worker/daemon/host`): the same
  assembly the broker runs (`project/side`), with its own event log, its housekeeping every second and
  its files in `<state>/project/blobs`. The records count as ready only after that.

- **The mirror.** The project side reads your computers' rows and the workspace's settings (the settings, the
  agents, the saved approval rules, the model lists) from its own database, and the control side owns them. So the
  computer says hello to the broker when its project side starts and each time it connects, and the broker sends
  it a copy: at hello, when a computer connects or leaves, at once when you change a computer, the settings or an agent
  (added, changed or removed) in an app, so a thread started right after runs where the agent may, and within a second of any other change
  (`broker/internal/gateway/homes`). The copy also says which computers are connected, and which have been away for
  longer than `-move-after`: what runs on one of those moves ([placement.md](placement.md#moves-and-checkpoints)).
  The broker's fleet decides which computers the records have (`host.mirrorFleet`): a row that holds one of its keys
  under another id, left by an earlier pairing or another broker, gives the key up, and a row the
  fleet does not have goes, or stays as a removed computer while a run still names it.
  A change to them goes to the broker, never into the copy: the settings, agents and rules you save in an app are
  the broker's own requests, and an "always allow" you answer on a card of such a project is sent to the broker by
  that computer (`control.save_rule`), which sends the new copy at once.

```mermaid
sequenceDiagram
    participant H as Computer with records
    participant B as Broker
    H->>B: host_frame hello {schema}
    B->>H: host_frame mirror {machines, settings, online, away, paces}
    H->>H: write the rows into its records
    Note over B: a computer is paired, changed, connects or leaves, or a setting changes
    B->>H: host_frame mirror (only when it differs from the last one taken)
```

A new project whose coordinator computer you chose is created in this database, and the broker is the road for it
([hosts.md](hosts.md#a-project-on-its-computer)). The mirror's paces are the broker's flags for a project's records
(`-approval-ttl`, `-question-wait`, `-retention`, `-schedule-jitter`, `-schedule-retry`, `-checkpoint-max`,
`-checkpoint-keep`, `-pull-poll`, `-pull-idle`): the project side follows them from the next mirror
(`side.Follow`). What the project side asks the control side (leases,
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
