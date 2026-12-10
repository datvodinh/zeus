# Architecture

## Components

| Component | Code | Runs where | Job |
| --- | --- | --- | --- |
| Broker | `broker/cmd/broker`, `broker/internal/...`, `broker/pkg/...` | Your server | Auth, the app socket, pairing and the daemon socket, event log, placement, Inbox and policy, vault and leases, schedules, session protocol, checkpoints, pushes, live-screen tokens |
| Daemon | `worker/daemon/cmd/daemon`, `worker/daemon/...` | Every paired machine | Keeps one mTLS socket to the broker, starts harness sessions, answers their hooks and agent tools, runs the egress proxy, checkpoints work, drives sandboxes |
| Coordinator turns | `worker/daemon/coordinator` | In the daemon of each project's coordinator machine | Runs each coordinator turn ("wake") on a host harness with the coordinator MCP tools |
| Harness adapters | `worker/daemon/harness/adapters/{claudecode,codex,acp,computeruse,script}` | Inside the daemon | Start one harness and map its native stream to protocol events |
| Sandbox sidecar | `worker/sandbox` (Python, uv) | On computer machines, started by the daemon per run | Boots a Cua desktop and drives it over stdio JSON-RPC; publishes the screen to LiveKit. Holds no keys |
| Client core | `apps/shared/client-core` (Rust), `apps/shared/ffi` (UniFFI), `apps/shared/wasm` | Inside every app | Folds stream events into state and builds view models |
| Web app | `apps/pwa/app` (Vite + React), `apps/pwa/packages/*` | Browser; served by a web server of its own, reached through the broker's `/` | The UI on the web, and the desktop frontend |
| Desktop shell | `apps/pwa/desktop/src-tauri` (Tauri 2) | Windows and Linux | Wraps the web build |
| Apple apps | `apps/apple` (SwiftUI, Tuist) | iPhone, iPad, Mac | Native UI over the same core |
| Postgres | `compose.yaml` | Next to the broker | All durable state |
| OpenBao (optional) | `compose.yaml` | Next to the broker | Holds the keys that seal stored credentials, the machine CA's key, and the broker's own secrets |
| S3 bucket (optional) | SeaweedFS in `compose.yaml`, or your own | Next to the broker or elsewhere | The broker's sealed blobs |
| LiveKit (optional) | `compose.yaml` on a laptop, your own on a server | Next to the broker | WebRTC video for live screens |

The Go code is four modules, and the module graph is the main boundary: `shared` imports nothing in the repo,
`project` imports `shared`, and `broker` and `worker/daemon` each import both and never each other. So the daemon
links no broker code, and the project side (chat, threads, the Inbox, schedules, memory, files) links neither: what
it needs from the control side is an interface in `shared/seam`. Inside a module depguard (`tools/lint/golangci.yml`) holds the
rest: only `broker/pkg/lease` imports `vault`; the harness adapters never import the rest of the daemon; the
broker's control side never imports the project side; `placement`, `policy` and `cronexpr` are pure (no network,
files, database or store). See [structure.md](../engineering/structure.md#go).

## Why it is built this way

The choices below shape every other page. Each says what holds today and why; when one changes, this section is
rewritten in the same pull request, and the history is in git.

### The broker is a control plane

The broker keeps sign-in and workspaces, the machine registry (pairing, the CA, certificates, daemon updates), the
secrets service and a relay between the apps and your computers. It runs no harness. A project's records (chat,
threads, the event log, the Inbox, policy, placement, schedules, memory and files) live on one of your own
computers, its coordinator's, whose daemon runs the project side on its own database; the apps are a remote view of
it. What the broker keeps about such a project is its name, avatar, which computer holds it and badge counts, plus a
sealed backup it cannot open. It holds a project's records itself only while no computer of yours can take it, or
when run with `-records-on-host=false` ([A project on its computer](#a-project-on-its-computer)).

- **Model sign-ins and keys never reach the broker.** Each worker runs its agents on its own sign-in or key
  ([agents.md](agents.md#sign-ins-and-limits)).
- **Other secrets stay in the broker's secrets service.** The computer that holds a project hands them out as
  stand-ins against a grant, and the broker puts the values in only on the way to the computer the grant names
  ([security.md](security.md#secrets-the-vault-and-leases)).
- **A standby computer is optional.** It keeps a sealed copy and takes the project over while its computer is away
  ([The standby's copy](#the-standbys-copy)).
- **Coordinators of one owner's projects message each other** through the relay, labeled as information and never
  as an approval ([coordinator.md](coordinator.md#coordinators-messaging-each-other)).
- **One broker serves several workspaces**, each apart by construction: its own schema, data folder, vault key and
  CA ([Workspaces](#workspaces)).

Why: when the broker host ran the coordinator's harness, the owner's model login sat next to the vault key, and one
process owned every secret and every conversation, so a second person needed a whole second broker. Keeping the work
and its history on the owner's computers lets the broker be small, shared and hosted anywhere, and a breach of it
exposes no conversation and no subscription. The cost: a project is as available as its computer, unless it has a
standby, and a lost disk with no standby and no backup loses the history.

### The foundations are built for compliance

Four layers are held to an enterprise's compliance standard from the first version, even while the product is an
open source project looking for its use cases ([model.md](model.md#where-it-is-going)):

| Layer | What it must hold |
| --- | --- |
| **Git host** | Least-privilege permissions, short-lived tokens scoped to a task's repositories, every pull request opened, merged or refused audited, self-hosted hosts (GitHub Enterprise, GitLab) supported |
| **Git** | The repository is the record: every change to a project's lasting state is a commit with an author, and only a person merges into the default branch |
| **Storage** | Records stay on the owner's computers or in a backup only the owner can open; what the broker keeps is minimal, and every store can be exported, backed up and deleted |
| **Secrets** | Values live only in the vault, reach a process as short-lived leases it names, never enter logs or chat, and every lease is audited |

Why: the second phase sells the strongest use case to enterprises, as a hosted service or a deployment in their own
environment, and there compliance decides the sale. These four layers hold a customer's code, data and credentials,
and are the hardest to change once teams depend on them: a shortcut taken in the first phase becomes a migration of
every customer's data in the second. Features above them can stay generic and change freely.

### Git is the record; the git host is an adapter

A project's lasting state, its agents' memory included, is a git repository. Which service hosts it is a choice the
product does not make for the team: GitHub today, GitLab or another host later. Two rules follow:

- **On a worker, git.** Cloning, branches, commits and pushes go over git itself, with a short-lived token from
  the credential helper, so they work against any host.
- **On the control side, one adapter.** What needs the host's API (tokens, pull requests or merge requests,
  checks, making a repository, reading or committing a file without a clone, links) sits behind one host-neutral
  interface, with one implementation per host. Nothing outside the adapter names a host or reads a host's errors.

Why: enterprises pick their git host, and many run their own; a product tied to one host cannot be sold to the
others, and git is the one part every host shares. Today the seam is GitHub-shaped (`seam.GitHub`) and GitHub is the
only host ([gaps.md](../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06)).

### Workers share files through git and S3

A project's agents run on several workers, which may sit on networks that cannot reach one another. A worker's
daemon keeps one connection, to the broker ([machines.md](machines.md#connection)), and the broker carries control
messages, not files ([The relay](#the-relay)). So agents share files through two stores every worker reaches on its
own:

- **Git for text.** Code, documents and every other text file travel as branches and pull requests, and git's own
  tools (merge, conflict resolution, review) are how agents work on the same files.
- **S3 for every binary.** Images, video and any other binary go to the project's folder in an S3 bucket, and git
  keeps a small reference file in their place that names the object and pins its hash.

Why: passing files through the broker would turn a control plane into a data plane, and every big file would cross
it twice. Git already gives agents a shared history and conflict resolution with tools they know, but it handles
binaries badly, so they go to a store built for them while their references stay reviewable in git. The S3 half is
designed, not built: today the bucket is the broker's own store for sealed blobs and workers never use it
([Storage](#storage), [the design](../projects/git-source-of-truth/design.md#5-binaries-go-to-s3)).

### Agents connect to outside systems themselves

A secret is a connection: a group of key-values for one outside system (a database, a server, an API) with a
description of what it is and what for. An S3 bucket, for one, is a key id, a secret key, a bucket and an endpoint.
The platform writes no adapter to any system; the agent reads the description and writes the code that connects.
Git hosting is the one exception, because git is how agents collaborate.

The secret layer keeps three promises around that code: each agent gets only the connections its task needs, a
value is available only while the grant lasts, and a value never enters an agent's context, only its name. What is
built is in [security.md](security.md#secrets-the-vault-and-leases). Designed, not built
([the connectors project](../projects/connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10)): a
person approves each connection once per thread, and the daemon writes the values to a read-only file the agent
sources for its commands, deleted when the grant ends, with every value redacted from what the agent reads back.

Why: an adapter for every system would never keep up with what teams use, and agents already write connection code
well. What the platform must own is who gets which key, for how long, and that the key stays out of the model's
context and the provider's logs.

### The web app has a web server of its own

The built web app is served by its own container (nginx), and the broker passes it every request outside `/v1`
([run-a-broker.md](run-a-broker.md#the-stack)). The apps still open one address: the broker's.

Why: there is one broker a database, and what is connected and who waits for an approval is in its memory, so it
should restart only when the broker itself changes. With the build inside the broker's image, every change to the web
app restarted it, and its image needed Rust and Node to build. The broker stays in front, instead of a second
public address, so the session cookie, passkeys and the socket keep one origin and need no cross-origin rules. The
cost: one more container, and a hop on the stack's network for each file, which the browser then caches.

### One client core for every app

`apps/shared/client-core` (Rust) folds stream events into state (by seq, merged by id), keeps each stream's cursor
for replay after a reconnect, snapshots and restores that state for the offline cache, and builds the view models.
It does no I/O: each app owns its socket and reconnect (`ClientKit/Client.swift` on Apple, `@app/client` on the web
and desktop), passes every event to the core, resubscribes with its cursors, and writes the snapshot to disk (the
Apple apps; the web app keeps no snapshot yet). Swift reaches the core through UniFFI (`apps/shared/ffi`), the
browser through wasm (`apps/shared/wasm`), and the Windows and Linux desktop shell runs the same wasm build.
Navigation, sheets and toolbars stay native to each platform ([apps.md](apps.md)).

Why: the iPhone, Mac, web and desktop apps show the same state from the same code, and the golden streams in
`proto/testdata` test the fold once. The socket stays outside so each platform uses its own networking
(`URLSession`, the browser's WebSocket) and the core builds for wasm and iOS without a network or async runtime.

### Two hand-written wire schemas

The sockets are protobuf (`proto/protocol/v1`, package `protocol.v1`, carried as protojson), generated by Buf into
Go, Rust, TypeScript and Swift with every plugin pinned and run locally, so codegen works offline. The plain HTTP
routes outside the sockets are OpenAPI 3.0 (`proto/openapi/`), and every e2e broker checks itself and its clients
against them ([openapi.md](../engineering/openapi.md)). Nothing else on the wire is written by hand; the
compatibility rules are under [Wire protocol](#wire-protocol).

Why: the sockets carry almost all the traffic and need one schema every language generates from. The forty or so
plain routes (sign-in, files, backups, pairing, installs) were written down nowhere but in the handlers and each
client's guess of them; a spec that every e2e test enforces keeps both ends honest.

## Inside the broker

```mermaid
flowchart TB
  subgraph http["HTTP listener (BROKER_HTTP_ADDR, put TLS in front)"]
    auth["auth: passkeys, email, GitHub, Apple, step-up, native handoff"]
    appws["/v1/ws app socket (cookie)"]
    web["/ web app (passed to its web server), /v1/install.sh, /v1/download"]
    via["/v1/via: a machine's TLS inside a WebSocket (only with a via+ daemon URL)"]
    files["/v1/files/{project}/upload · raw · thumb (cookie)"]
  end
  subgraph tls["Daemon listener (BROKER_DAEMON_ADDR, TLS 1.3, broker CA)"]
    pair["/v1/pair (setup code + key proof)"]
    dws["/v1/daemon (client cert + signed nonce)"]
    ckpt["/v1/checkpoints/{run}"]
  end
  core["threads · approvals · sessions · scheduler · screens · capability · coord"]
  pure["placement · policy · cronexpr (pure)"]
  log["eventlog (per-stream seq, fan-out)"]
  lease["lease"] --> vault["vault (vault.key, or a key in OpenBao)"]
  blob["blob store (per-project sealed chunks, on disk or in S3)"]
  gh["github App (installation tokens)"]
  push["push (APNs)"]
  pg[(Postgres)]
  appws --> core
  via -- "hands the connection over" --> tls
  dws --> core
  core --> pure
  core --> log --> pg
  core --> lease
  core --> blob
  core --> gh
  core --> push
  core --> pg
```

`Server.housekeeping` ticks every second: marks machines offline after two missed heartbeats, moves runs off machines
that stay away (`-move-after`, default 1 minute), expires approvals (`-approval-ttl`, default 30 minutes, an expired
request is a deny), fires due schedules, sweeps old checkpoints, offers new daemon releases
every 30 s and compacts the event log hourly.

State the broker keeps only in memory: which daemons and coordinators are connected, who watches which screen, who
is driving, pending approval waiters and capability calls, and which login each run is on. Because of that, **run
exactly one broker process per database**. The scheduler's `FOR UPDATE SKIP LOCKED` claim would tolerate replicas,
the socket routing does not.

## Workspaces

One broker serves several workspaces. They are kept apart by construction: the front
(`broker/internal/gateway/workspaces`, `Host`) owns the two listeners and sign-in, and opens a `server.Server` for each workspace
with its own schema in the database, its own data folder and so its own CA, vault key, blob key, event log and
everything it holds in memory. A request never reaches the server of another workspace, so no query needs a
workspace filter and a forgotten one cannot leak.

```mermaid
flowchart TB
  app["App (signed in)"] --> front
  box["Computer (TLS server name = its workspace's CA)"] --> front
  subgraph broker["Broker"]
    front["Front: listeners, sign-in, list of workspaces"]
    front -->|"the person's workspace"| s1["Server: workspace 1"]
    front -->|"the CA the computer names"| s2["Server: workspace 2"]
  end
  s1 --> d1[("schema public, data folder")]
  s2 --> d2[("schema ws_…, data/workspaces/<id>")]
  front --> g[("workspaces, users, passkeys, sessions")]
```

- **What is shared.** The table `workspaces` (id, schema, folder, the hash of its setup link) and the sign-in
  tables in the broker's own schema: `users` carries `workspace_id`, and a session's identity names the workspace
  (`who.Identity.Workspace`). Mail, APNs, LiveKit and the GitHub App are the broker's.
- **A signed-in request** goes to the server of the person's workspace; a workspace opens on first use and every
  one with an owner opens when the broker starts.
- **A computer** says which workspace it is in before anything else: its TLS server name is the fingerprint of its
  workspace's CA (`common.ServerName`), which it has from the setup code's `#fingerprint` and later from `ca.pem`.
  The broker answers with that workspace's certificate and hands the connection to that workspace's server, which
  checks the client certificate against its own CA. A name that is no workspace's gets the first workspace, which
  is what a computer paired before this sends. Because the name is not a host name, a computer checks instead that
  the certificate is a server's and comes from its pinned CA.
- **The first workspace** keeps the schema (`public`) and the data folder the broker had, so an upgrade moves
  nothing. The operator makes another with `broker workspace add [name]`: a row and a one-time setup link; its
  schema, folder and keys are made when its owner first signs in (`-workspaces=false` keeps a broker to its first).
- **The GitHub App** is the broker's and may be installed on anyone's repositories, so a workspace beside the first
  gets an installation token only for a repository its own GitHub connection (Connect GitHub) can push to
  (`broker/pkg/github`, `Gate`; the proof is kept ten minutes). The first workspace is the operator's, who set the App
  up, and uses it as it is.

## How a message becomes work

```mermaid
sequenceDiagram
  autonumber
  participant You as App
  participant B as Broker
  participant C as Daemon (coordinator machine)
  participant H as Host harness
  participant D as Daemon (machine)
  participant W as Worker harness
  You->>B: chat.send {project, text}
  B->>B: append chat.message to the project chat stream, enqueue a wake
  B->>C: Event Wake {envelope, context pack, host, resume session}
  C->>H: start host session with coordinator MCP tools
  C->>B: CoordEvents (thinking, tool calls, reply text streamed into the chat)
  H->>C: start_thread {title, goal, needs}
  C->>B: CoordToolCall start_thread
  B->>B: placement.Place(needs, machines)
  B->>D: Event RunAssigned {run, thread, prompt}
  D->>B: LeaseGet {run}
  B-->>D: Lease {env, expires_ms}
  D->>W: start harness (hooks, agent MCP, egress proxy)
  W->>D: PreToolUse hook / protocol approval
  D->>B: ApprovalAsk
  B->>B: policy.Decide, else Inbox and wait
  B-->>D: ApprovalDecision
  W->>D: stream events
  D->>B: RunEvents {first_dseq, events}
  B->>B: dedupe by dseq, append to the thread stream
  B-->>You: Event StreamEvent (live)
  D->>B: RunEvents (turn_end), checkpoint PUT
  B->>B: thread idle, wake coordinator (thread.idle)
```

1. Your message is stored on `chat:<project>` and queues a **wake** (`wakes` table). The broker hands one wake at a
   time per project to the daemon on the project's coordinator machine, and keeps the wakes queued while that
   machine is away.
2. That daemon runs a host harness (Claude Code by default) with the coordinator tools. It never touches files or
   secrets, and runs on what that computer is signed in with. Its thinking, tool calls and reply stream into the project chat as it works.
3. `start_thread` creates the thread and asks **placement** for a machine and harness. Nothing fits: the thread is
   `paused` with a reason and a fix.
4. The daemon on that machine gets `RunAssigned`, prepares a folder (a git worktree on branch `thread/<id>` or a plain
   folder), settles what the agent runs on (that computer's own sign-in, or a key in the daemon's environment,
   [agents.md](agents.md#sign-ins-and-limits)), leases the secrets the thread named, starts the egress proxy and the
   harness.
5. Every tool call the harness wants passes through the daemon to the broker's **policy**; anything policy does not
   allow waits in the **Inbox** for you.
6. The harness stream is mapped to protocol events, spooled with a per-run `dseq`, and sent in batches. The broker
   dedupes by `dseq`, assigns a per-stream `seq`, stores and fans out.
7. At each turn end the daemon checkpoints the folder, the thread goes idle, and the coordinator gets a wake to
   report or resolve.

## The relay

The broker passes an app's call to the computer that hosts a project and returns the answer; it stores neither
(`broker/internal/gateway/relay`). The app sends `relay.call {project, call}`; the broker signs a token
for that computer and those bytes ([security.md](security.md#relay-tokens)), pushes `relay_request` on the
computer's daemon socket and waits for its `relay.reply`. The first call is `host_info`: the computer says, in its
own words, which machine it is, its daemon version, the harnesses it found, how many coordinator turns run and
whether it holds a coordinator home, and how the database for its records is (`HostInfo.records`,
[machines.md](machines.md#records)). That computer runs the project side on its records database already, with nothing
in it: chat, threads and the rest are still answered by the broker. Two wire types are ready for the step that
routes them: `RelayCall.request` (an app's own request, passed on for the computer to answer) and `HostFrame` (what
the project side on that computer exchanges with your other computers, the control side and the apps; the broker
reads where it goes and passes the body on unread). The first frames are `hello` and `mirror`
([machines.md](machines.md#records)); nothing sends `RelayCall.request` yet.

## A project on its computer

Partly built ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md)): the records database keeps only the live streams (chat, the event log). Memory, schedules,
policy, the project's instructions and thread summaries become Markdown or YAML in the `.zeus/` folder of the
project's one repository, pushed to your git host; the instructions and thread summaries are there now
([Storage](#storage)). What follows is what is built.

A new project keeps its records on its coordinator's computer: the one you chose, or, when you named
none, the one its coordinator would take at its first turn (the first connected computer that has the host's
harness, one paired for coordinators before the others). The project is created there, so the broker holds nothing
of it even before its first message. Only when no computer can take it yet does the broker hold the new project. It
takes the first computer that can host as soon as one connects, with no message from you, and is carried there
([below](#a-project-the-broker-held)): the broker holds a project only for want of a computer.
The computer runs the project side on its own database ([machines.md](machines.md#records)); the broker
writes down only which computer holds the project (`project_homes`) and is the road for everything about it.
`-records-on-host=false` turns this off: new projects are then created in the broker's database.

```mermaid
sequenceDiagram
    participant A as App
    participant B as Broker
    participant H as Computer with the records
    A->>B: project.create {coordinator_machine}
    B->>H: relay_request {request} (the app's own request, with a token)
    H->>H: create the project in its records
    H->>B: relay.reply {response}
    B->>B: project_homes: project is on H
    B->>A: project
    A->>B: chat.send {project}
    B->>H: relay_request {request}
    H->>H: store the message, queue the coordinator's turn
    H->>B: host_frame emit {chat event}
    B->>A: the event, with the seq H's log gave it
    H->>B: host_frame machine.event {wake} for the coordinator's computer
    B->>H: wake (on its daemon socket, like any computer)
    H->>B: coord.events, coord.tool, wake.done (as any computer sends them)
    B->>H: host_frame machine.request (the broker sees whose turn it is and passes it on)
```

| What | How it travels | Code |
| --- | --- | --- |
| An app's request about the project (it names the project, a thread, or a stream of either) | `relay_request` carrying the request itself, with a token naming who asked; the answer is that computer's response | `gateway/route.go` (`Routed`), `relay.Ask`, `worker/daemon/relay.go` |
| The lists that span projects (projects, approvals, questions, usage, every project's schedules) | The broker's own list plus each such computer's. Usage is one row a subscription: running threads and spend added up, the later window, and within one window the fuller reading | `Routed.everywhere`, `gateway/usage.go` |
| The Inbox and the list of projects (`inbox`, `projects`: one stream each for all your projects) | The project's computer stores the event in its own log and sends it (`emit`). The broker gives it the next seq of its stream of that name and keeps it in memory only, the latest event of each item; a replay is what the broker stored itself (a sign-in, a computer asking to join, a project it still holds) and what it keeps in memory, in seq order. After a broker restart the memory is empty: when a computer's project side is ready the broker reads that computer's own `inbox` and `projects` streams from where it stopped (from the start after a restart) and gives the events new seqs, so an app gets every card again as it stands. A live event that is not the next of its computer's stream is not taken; the gap is read the same way | `homes/shared.go` (`share`, `readShared`, `Kept`), `eventlog.Pass`, `gateway.RoutedStreams.Replay` |
| A project whose computer is off | The broker keeps the project's row as that computer last sent it, without the words of its last message (`project_homes.project`; the full row only in memory), lists it marked `away`, and says so on `projects` when the computer leaves. A request for the project is `unavailable` (reason `away`). When the computer is back it sends every row again, and an app that began to follow one of the project's streams meanwhile reads it then | `homes.AwayProjects`, `homes.MachineGone`, `homes.catchUp`, `worker/daemon/host/mirror.go` |
| HTTP about the project: an app's file upload, download, thumbnail, a thread's cover or step picture; a computer's checkpoint and its run's project files | The broker takes the request as always (the app's session, the computer's certificate), finds whose records it is about from the project, thread or run in the path, and passes it on: `http.open`, the body in `http.write` pieces of 512 KB, `http.head` for the status and headers, `http.read` for the answer's pieces. Each step is a call, so nothing is held whole on the way and the broker stores none of it | `broker/internal/server/passed.go`, `homes.Pass`, `worker/daemon/host/http.go`, `side.AppRoutes`, `side.MachineRoutes` |
| The screen of a run of the project | Shown by the broker, as every screen: frames go from the computer that runs the thread to the apps that watch, and are stored nowhere. The broker asks the project's computer which computer and thread the run is on (`run.info`), and has it write who drives into the thread (`stream.append`). The still for the thread's cover goes to the project's computer | `homes/screens.go`, `side.Elsewhere`, `Routed.FromMachine` |
| Git for the project: pull requests and a thread's changes | The project's computer asks the broker for what only the broker has, the GitHub App: tokens and each read or change of a repository cross as `control.call` (`github.*`). A thread's changes are asked of the computer that ran it (`diff_get`), and its answer goes back to the computer that asked | `seam/remote/github.go`, `homes.toMachine` |
| An answer to an approval or a question | The broker finds whose records hold it and passes the request on | `homes.Owner` |
| An "always allow" answered on such a card | The computer asks the broker to add the rule to the workspace's saved rules (`control.call` `control.save_rule`); the broker saves it and sends every such computer the new mirror | `seam/remote`, `controlHost.SaveRule` |
| A stream of the project (`chat:`, `thread:`, `files:`, `schedules:`) | Reading it: `host_frame` `stream.head` and `stream.replay`, answered from that computer's log. Following it: the computer sends each event it stores (`emit`), and the broker hands it to the apps that follow the stream without storing it. An app that sees a gap reads it again | `gateway.RoutedStreams`, `homes/streams.go`, `worker/daemon/host/uplink.go` |
| Which streams an app follows now | `host_frame` `stream.watched`, the whole list, when it changes and when the computer's project side starts. The computer keeps an open pull request current at the faster pace while a stream that names it is on someone's screen; the two paces themselves come with the mirror | `homes.TellWatched`, `eventlog.SetWatched`, `forge.SetPace` |
| Events on the streams every project shares (`inbox`, `projects`) | The computer sends them the same way, and the broker adds them to its own stream of that name | `homes.emitted` |
| What the project side sends one of your computers (a wake, a run) | `host_frame` `machine.event`; the broker pushes it on that computer's own socket and remembers whose run or turn it is. Frames keep the order they were sent in (the broker handles a computer's tunnel frames one after another), so a message for a run never passes the assignment that starts it | `homes.toMachine` |
| What that computer answers (a turn's or a run's events, tool calls, approval asks, the end) | The broker finds whose records hold the run or the turn (what it remembered, else its own database, else it asks: `owns`) and passes the request on as `machine.request` | `Routed.FromMachine`, `homes.Owner` |
| What the control side asks the project side (a run or a thread it must read, a thread that now waits for a sign-in, a run to stop because a secret it holds was revoked, paused threads to place again, how busy a computer is) | `host_frame` `side.call`, answered from that computer's records. Sign-ins, secrets and your computers read no thread or run table of their own for such a project: a run's sign-in report stays with the control side whoever holds the run, Machines adds up the runs every such computer counts, and a project's computer is found in `project_homes` when the broker has no row for the project | `broker/internal/server/across.go`, `homes.Side`, `worker/daemon/host/sidecall.go` |
| What the project side asks the control side (a lease of a thread's secrets, a model list, a push to your phone) | `host_frame` `control.call`, answered by the control side's own services | `shared/seam/remote` |

### A project the broker held

The broker also lets go of the projects it holds itself. Every second it looks for one whose
coordinator's computer is connected with its project side running (a computer that never held a project is asked
how it is, which opens its records) and that has no work in flight: no run queued or going, no coordinator turn
running, no schedule's run. It carries that project there, one project at a time (`broker/internal/server/moves.go`,
`project/carry`, `worker/daemon/host/move.go`).

```mermaid
sequenceDiagram
    participant B as Broker
    participant H as Coordinator's computer
    B->>B: one transaction: hold the project's rows still, check nothing is in flight
    B->>H: host_frame move.begin {project, schema}
    H->>H: open a transaction, drop what an earlier try left
    B->>H: move.rows (table by table, about 256 KB of rows a frame)
    B->>H: move.blob pieces of 512 KB, move.blob.end (each blob opened here, sealed again there)
    B->>H: move.commit
    H->>H: keep the rows
    B->>B: project_homes: project is on H, delete its rows, end the transaction, delete its blobs
    B->>H: move.done
    H->>B: emit project.changed (the row, now from H), and each Inbox card of the project as it stands
    B->>B: delete the project's events from its stored inbox and projects streams
```

- **What goes.** The project's row and every row that hangs off it: threads, runs, checkpoints, wakes, the
  coordinator's state, schedules and their runs, conversations between threads, memory, files and their versions,
  pull requests, approvals, questions, and the events and heads of its streams (`chat:`, `files:`, `schedules:`,
  `thread:`). Rows cross as JSON of the row and are read back into the same columns, so both ends must be on the
  same schema version; the broker does not start otherwise. An event keeps its seq, so an app's place in a stream
  still holds. Blobs (file versions, checkpoints, covers, step pictures) are opened with the broker's key and sealed
  with the computer's. The project's Inbox cards are not carried as events: its computer says each again from its approvals and
  questions (`inbox.Again`), and the broker removes the ones it stored (`homes.Arrived`; a project that arrived before
  this was built is handed over the same way when its computer next connects). Leases, your computers, settings and usage stay: they are the control side's.
- **Nothing changes on the way.** The broker reads, sends and deletes inside one transaction that locks the
  project's rows, so a write waits and then finds the project gone. A request about the project meanwhile waits for
  it to arrive and is answered by its computer (a small project takes well under a second); after 20 seconds it is
  `unavailable` with reason `moving` (HTTP 503). The list of projects shows a moving project once, as its computer
  has it. A project is carried only while the broker's own project side is doing nothing (no request about a project it holds, no run moving off a computer, no pass over paused threads or schedules), so it never does half of something to rows that then leave. When the rows have left, the computer places again any thread that was waiting to be placed; the same after a project followed its coordinator from one computer to another.
- **A move that fails changes nothing.** The computer keeps nothing before `move.commit`; when any step fails the
  broker ends its transaction without deleting and sends `move.abort`, which also drops rows the computer kept when
  only the answer was lost. The project stays with the broker and is tried again after 20 seconds. If the broker
  stops between the computer's commit and its own, it still holds the project and the next `move.begin` drops the
  computer's copy first.

The records also follow the coordinator. When you choose another computer for a project's coordinator
([machines.md](machines.md)) while its records are on the first, the same pass carries them across once both
computers are connected and nothing is in flight (`broker/internal/server/moves_between.go`, `worker/daemon/host/moveout.go`). Your
computers do not talk to each other, so the broker is the road: it has the first computer hold the rows still
(`move.out.begin`), asks it for one piece after another (`move.out.next`, each a `move.rows`, `move.blob` or
`move.blob.end` frame) and hands each to the second, has the second keep them (`move.commit`), and only then has the
first let go (`move.out.end`), and writes the new computer in `project_homes`. The broker stores none of it. When the
answer to `move.out.end` is lost, the second computer keeps what it has and the next pass finds out which of the two
holds the project: the first is asked first, and the second's copy is dropped only when the first still has it.

A computer's heartbeat lists its running runs. The broker gives each place only its own part of that list
(`Routed.heartbeat`), because a place cancels a run it does not know and takes one it does not hear of for lost. When
a computer stays away too long the broker tells every such computer (`machine.lost`), and each moves its own runs.

Not carried yet, so a project kept on a computer does not have them ([gaps.md](../engineering/gaps.md)): what a computer sends the
broker over HTTP (the checkpoint a move carries, files, covers), usage in the list that spans projects, and screens.
That is why the switch is off.

### The standby's copy

A project can have a standby computer ([coordinator.md](coordinator.md)). The broker keeps a copy of the project on
it (`broker/internal/worker/standby`): every `-standby-every` (30 s) it asks the project's computer for the project's mark
(`copy.mark`: a hash of its row and the heads of its streams, which every message, step, file and schedule moves)
and, when the standby's copy has another mark, carries a new copy across. The road is the one a move takes, with two
differences. The first computer opens a read-only snapshot (`copy.out.begin`) instead of holding the rows still, so
the project keeps working and nothing leaves. The standby writes the pieces into one file under `project/copies/`
in its state folder, sealed with a key of that folder (`copy.begin`, `copy.piece`, `copy.commit`), and not into its
records: its project side never sees a copy, so no schedule runs twice and no thread is listed twice. The copy
before stays in place until the new one is whole.

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant S as Standby
    B->>H: copy.mark
    B->>S: copy.list
    Note over B: marks differ
    B->>H: copy.out.begin (snapshot, returns its mark)
    B->>S: copy.begin {project, schema, mark, from}
    loop each piece
        B->>H: move.out.next
        B->>S: copy.piece
    end
    B->>S: copy.commit
    B->>H: move.out.abort (the snapshot is let go)
```

A copy is the whole project each time, so a project is not copied again sooner than ten times as long as its last
copy took. A computer that is no longer a project's standby drops its copy on the next pass (`copy.drop`). The broker
stores none of it.

### The standby takes over

The same pass watches for a project whose computer is away (`broker/internal/worker/standby/takeover.go`). Once it has been away for
`-standby-after` (2 min) and the standby is connected with a copy in the schema its records are on:

1. The broker writes down that the first computer must set the project aside (`project_asides`). If that computer
   is back by then, nothing happens.
2. The standby opens its copy into its records (`copy.take`): the rows and blobs as a move writes them, the row's
   `coordinator_machine` set to the standby and `standby_for` to the first computer, running wakes queued again,
   the runs on the lost computer moved. The heads of its streams jump ahead (by 2^20), so an event written on the
   standby never has the number of one the first computer wrote after the copy. The copy is used up.
3. The broker points `project_homes` at the standby and has it say the project's row and Inbox, as after a move.
   Every app that follows one of the project's streams reads what it lacks from the standby (`homes.Moved`).

When the first computer connects again, the broker asks it to set the project aside (`copy.aside`) before it sends
the first mirror, so before anything is routed to its project side: the rows go out of its records into one sealed
file, `copies/<project>.aside`, because they are older than what the standby has and two computers must not run one
project. Then the broker asks the standby to give the project back (`copy.return`): the row names the first
computer as the coordinator's again and the standby as the standby, and the ordinary move between computers carries
the records once nothing is in flight.

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant S as Standby
    Note over H: away longer than -standby-after
    B->>B: project_asides (H must set the project aside)
    B->>S: copy.take {project, machine, for}
    S->>S: copy into records, row: on S for H
    B->>B: project_homes: S
    Note over H: back
    H->>B: hello
    B->>H: copy.aside (rows into copies/<project>.aside)
    B->>H: mirror
    B->>S: copy.return
    S->>H: the project, as in a move between computers (through the broker)
```

What the first computer did between the last copy and going away is not on the standby; it is in the file set
aside, which nothing reads yet ([gaps.md](../engineering/gaps.md)). After a broker restart the wait starts again, because the
broker does not store since when a computer is away.

### The sealed backup

A standby is a second computer. The backup is for the day there is none, or both are gone: the broker keeps the
newest snapshot of each project, sealed so that only your recovery phrase opens it
([security.md](security.md#the-tunnel-to-a-computer-with-records)). The app makes the phrase and from it a key pair, and sends the
broker only the public half (`backup.key_set`). From then on a pass (`broker/internal/worker/backup`, with the housekeeping tick)
asks each connected computer for the mark of each project it holds, and when the backup the broker has is of
another mark or sealed for another key, has a new one made:

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant D as Broker's data folder
    B->>H: copy.mark
    H-->>B: the mark, other than the backup's
    B->>H: backup.out.begin (project, public key)
    Note over H: a snapshot as for a copy,<br/>sealed for the key as it is read
    loop until the snapshot ends
        B->>H: move.out.next
        H-->>B: backup.piece (sealed bytes)
        B->>D: append
    end
    B->>D: backups/<project>, in place of the one before
```

The computer reads the project in one read-only snapshot, as for a standby's copy, and writes the records of a
copy (the head, the rows, the blobs) into one sealed stream (`shared/common/sealstream`): a fresh data key sealed for the
public key, then chunks bound to their place, so a backup that was cut short or joined to another does not open.
The broker writes the pieces to `<data>/backups/<project>` and notes the mark, size and time in `project_backups`.
A project that keeps changing is backed up at most every `-backup-every` (10 min). Replacing the key makes every
backup again; turning backups off (an empty key) deletes them all. `backup.list` says what the broker has and
`GET /v1/backups/{project}` gives the sealed bytes to a signed-in app.

A backup is restored when the project's computer is away or gone, onto another of your computers
(`backup.restore`, `broker/internal/worker/backup/restore.go`). The data key never reaches the broker in the open: the app opens
it with the key the phrase makes and seals it again for the box key of the computer that restores.

```mermaid
sequenceDiagram
    participant A as App (has the phrase)
    participant B as Broker
    participant T as Computer that restores
    A->>B: backup.list
    B-->>A: the data key, sealed for the backup key
    A->>B: backup.box (computer)
    B-->>A: that computer's box key
    Note over A: opens the data key with the phrase,<br/>seals it for the box key
    A->>B: backup.restore (project, computer, sealed key)
    B->>T: backup.in.begin (sealed key)
    loop the sealed backup
        B->>T: backup.piece
    end
    B->>T: copy.commit
    Note over T: opened as it arrives,<br/>kept as a standby's copy
    B->>T: copy.take
    Note over T: the project runs here
    B-->>A: done
```

The computer opens the stream as it arrives and keeps it as a standby keeps a copy; a backup that does not open
whole, or whose head names another project, is not kept. From there the road is the one a takeover goes
(`standby.TakeOver`): the first computer is written down to put its rows aside if it returns, the copy is opened
into the records, the streams jump ahead, and the broker points the project at its new computer. The one
difference is that the project is not taken for the first computer: `standby_for` stays empty and the project
stays where it was restored. A restore is refused while the project's computer is connected, and it is in the
audit log (`backup.restore`).

While a restore runs the broker marks the project's row `restoring` with the computer it is restored on
(`homes.SetRestoring`, in memory, laid over the row as `away` is): the project's own computer cannot say so. The
mark ends with the call; a restore that failed leaves the row away. The take carries the time the broker took the
backup (`CopyTake.made_ms`), and the computer that restored writes "Restored from the backup of 03:40" into the
project's chat in your time zone (`worker/daemon/host/restoredline.go`). That time is the broker's word.

## Wire protocol

Hand-written schema: `proto/protocol/v1` (package `protocol.v1`). Generated into Go (`shared/gen`), Rust
(`apps/shared/protocol`), TypeScript (`apps/pwa/packages/protocol`) and Swift (`apps/apple/Shared/Sources/Wire/gen`). The socket
carries **protojson** text frames. The plain HTTP routes outside the sockets (sign-in, files, checkpoints, pairing,
install) are specified in OpenAPI, `proto/openapi/app.yaml` and `daemon.yaml`, and every e2e test checks the broker
and its clients against them ([openapi.md](../engineering/openapi.md)).

| File | Contents |
| --- | --- |
| `frames.proto` | `Frame { req | res | event }`, `Request` (id, method, idem, params oneof), `Response` (id, ok, error, result oneof), `Event` (pushed), `ErrorInfo` |
| One file per feature | Request, result and push bodies: `projects`, `chat`, `threads`, `inbox`, `logins` (sign-ins, models, credentials, leases), `machines`, `desktops`, `runs`, `schedules`, `settings` (with agents), `coordinator`, `files`, `git` (each with the records only it uses, such as `Schedule` or `Login`). Subscribing and the plain results are in `frames.proto` |
| `common.proto` | Records several features share: `Needs`, `Project`, `Thread`, `Run`, `Machine`, `Approval`, `Agent`, `Usage`, capability commands |
| `events.proto` | `StreamEvent` and its body oneof: the one shape every surface folds |

Two socket roles, each with its own endpoint and authentication:

| Role | Endpoint | Auth | Sends | Receives |
| --- | --- | --- | --- | --- |
| App | `GET /v1/ws` on the HTTP listener | `app_session` cookie (full session, passkey done) | `subscribe`, `chat.send`, `thread.*`, `approval.resolve`, `credential.*`, `machine.*`, `schedule.*`, settings, screens, devices | `StreamEvent`, `ScreenFrame` |
| Daemon | `GET /v1/daemon` on the daemon listener | mutual TLS with a broker-signed client cert, then a signed nonce | `daemon.hello`, heartbeat, `run.accept`, `run.events`, `run.finish`, `lease.get`, `approval.ask`, `agent.tool`, `git.credential.get`, login and usage reports, capability results, screen frames, `desktop.report`; for a coordinator turn it runs: `wake.done`, `coord.tool`, `coord.events` (live output for the chat), `lease.get` with no run (the host's login), the host's sign-in reports | `Wake`, `Challenge`, `RunAssigned`, `RunInput`, `RunCancel`, `RunSetModel`, `ScreenWatch`, `ScreenInput`, `DesktopOpen`, `DesktopClose`, `RunPushBranch`, `CapabilityRun`, `DaemonUpdate` |

Every role's handler refuses the others' methods (`forbidden`). A daemon can only act on runs assigned to it
(`ownRun`) and on the coordinator turns the broker handed it (`FromMachine` in `project/chat/hostmachine.go`), and
only an app session can resolve an approval.

Error codes: `bad_request`, `unauthorized`, `forbidden`, `not_found`, `conflict`, `unavailable`, `internal`.

Compatibility rules: `buf lint` and `buf breaking` against `main` on every pull request, checked per package
(`PACKAGE` in `proto/buf.yaml`), so a message may move between files of `protocol.v1`; a breaking change
is a new `protocol.v2` beside v1; event bodies are a `oneof`, and clients render unknown kinds as `other`. Event
`Other { harness, raw_json }` keeps any native event an adapter does not map, so nothing is dropped.

## Streams

The event log is one table (`events`), keyed by stream and `seq`. `seq` is assigned per stream by the broker under a
per-stream lock (`stream_heads`). An append of any number of events is one statement (`eventlog.AppendMany`): it
moves the head on by their count and inserts every row at its seq, all or none.

| Stream | Carries |
| --- | --- |
| `chat:<project>` | Chat messages, thread cards (`thread.started`, `thread.state`), decisions, quiet lines, host changes, briefs, the pull requests it names (`pr.changed`) |
| `thread:<id>` | Everything one thread does: user and agent messages, thoughts, tool calls, plan, turn ends, placement and moves, computer-use steps, screen info, peer messages, outputs, the pull requests it names |
| `inbox` | `approval.requested` / `approval.resolved`, sign-in rows |
| `fleet` | `computer.joined`, `computer.offline`, `computer.updated` |
| `schedules:<project>` | `schedule.*` events |
| `files:<project>` | `file.changed` for every create, edit, move, delete and restore in the project's files |

An event's `id` is its **merge key**: a later event with the same id replaces the earlier one (streamed text appends
with `append: true`, a tool call updates its status). UI state is each stream's events folded in `seq` order, merged
by `id` (`apps/shared/client-core/src/fold.rs`). The broker sets `visibility`: `chat` (shown in the conversation) or
`details` (placement, moves, sessions).

A client subscribes with `{stream, since_seq}` per stream. The broker replays what came after `since_seq`, then
streams live; the `subscribe` response comes after the replay so the client knows it caught up. After a
reconnect the client resubscribes with the cursors the core keeps, so only missed events are sent.

The replay is **folded** (`eventlog.Replay`, read 5,000 stored events at a time): it folds to exactly the state the
stored events would, on top of whatever the client already holds, in far fewer events. Per id, within a window:

- the first event is always sent as it is (it gives the item its place and its first time);
- events that a later whole replace of the same id made dead are left out (a message sent again whole after its
  deltas, a thread card's earlier states). A tool call update and a text append build on what came before, so they
  never count as a whole replace; an id whose events carry different `turn` values is sent in full;
- a run of text appends is sent as one append, and a run of tool call updates as one update, with the last one's seq.

So a client can rely on this and no more: seqs in a stream only rise, they need not be consecutive in a replay, and
the stream's head is always sent, so the cursor ends at the head. Live events are every event, one by one. The log
itself has every seq from 1 to the head (`stream_heads`) until retention shrinks it.

Retention (`-retention`, default 30 days): hourly, events older than the window are shrunk to what their stream
folds to (`eventlog.Compact`). Of each id the first old event stays (the item keeps its place and time), the last
old event is rewritten as the whole item (everything the id's old events fold to, by the apps' own merge rules), and
the old events between the two are deleted (streamed deltas, terminal chunks, earlier states). A thread folds to
the same messages, tool summaries and outputs before and after, for as long as it exists, and so does an app that
comes back holding the stream up to any seq. The one item left as it is: a tool call that was another kind of item on the way.

## Delivery guarantees

- Daemon to broker: each run's events carry a `dseq` from 1. The daemon keeps them in an in-memory spool until
  `RunEventsAck { upto_dseq }`, resends from the first unacknowledged event after a gap or reconnect, and the broker
  skips anything at or below the run's `last_dseq`. The daemon resends a batch on its next socket while the broker
  may still be handling the first copy, so `Hub.RunEvents` reads `last_dseq`, stores the events and advances
  `last_dseq` as one step: one batch of a run at a time, and one transaction (`eventlog.AppendManyWith`), whose
  `last_dseq < upto` update fails the whole batch if another writer got there first. A broker that dies mid-batch has
  stored all of it with its `last_dseq`, or none of it. A daemon restart loses the spool, but it also ends the harness
  process, so there is nothing after it to lose. An agent's own tool call (an output, a checklist) is a direct request,
  so the daemon first waits up to two seconds for the spool to be acknowledged: what the tool posts lands after the
  steps before it, not between them.
- Broker to apps: every stored event, in seq order, with no gap. Live events go through a buffer of 1024 per
  subscription; when it is full the event is dropped from the buffer, the subscription is marked behind
  (`eventlog.Sub.Behind`) and the pump reads what is missing from the log, so the end of a burst never waits for a
  later event to show the gap. Across reconnects delivery is at-least-once through replay by cursor; folding by `id`
  makes duplicates harmless.
- Both are model-checked in [`formal/Delivery.tla` and `formal/Subscribe.tla`](../engineering/formal/README.md).
- `Request.idem` exists on the wire for idempotent side effects but the broker does not yet read it
  ([gaps.md](../engineering/gaps.md)). Retried app requests can repeat a side effect.

## Storage

Designed, not built ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md)): each kind of state gets one store. Git holds a project's work, files and durable
agentic state, S3 its assets, Postgres system state and the live streams, and OpenBao the secret values. This section
is what is built; [gaps.md](../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06) lists the differences.

The project's instructions and thread summaries are files in `.zeus/` on the project's integration branch, written by
the state writer (`project/state`). A write is checked for secrets (refused with `secret_in_state`),
kept as a row of `state_changes` (one a path, the latest winning) and committed by the project side through the
broker's GitHub App with the Git Data API (a tree on the branch's head, a commit by the App, the branch moved forward
only), so it works the same wherever the project side runs and never touches the default branch. While GitHub cannot
be reached the rows wait and the writer tries again every `-pull-poll`; `Project.state_unpushed` counts them. Reads
take the waiting row, else the branch's head; the brief reads `.zeus/instructions.md` there, and `projects.instructions`
follows the file as its copy for the apps.

Postgres, migrated with goose on start (`shared/db/migrations`, queries in `db/queries` beside them, Go code
generated by sqlc into `shared/db/gen/store`). Tables: `users`, `passkeys`, `recovery_codes`, `web_sessions`,
`email_codes`, `devices`, `projects`, `machines`, `setup_codes`, `threads`, `runs`, `stream_heads`, `events`,
`approvals`, `credentials`, `credential_values`, `leases`, `usage_meters`, `wakes`, `coordinator_state`, `settings`, `audit`, `schedules`,
`schedule_runs`, `conversations`, `peer_messages`, `checkpoints`, `capability_calls`, `state_changes`.

The broker's data folder (`-data`) holds the keys and files that are not in Postgres. The first workspace's are at
its root and every other workspace has the same files under `workspaces/<id>/` ([Workspaces](#workspaces)); the
setup token of the first workspace and the mail outbox are the broker's:

| File | What | Sensitivity |
| --- | --- | --- |
| `ca.pem`, `ca.key` | Machine CA (Ed25519, 10 years). Signs the daemon listener cert, every machine cert and relay tokens. `ca.key` is not there when the keys are in OpenBao (`-bao`) | `ca.key` is critical: it mints machine identities |
| `vault.key` | 32-byte AES-256-GCM key that seals every credential in Postgres. Not there when the keys are in OpenBao (`-bao`) | Critical: with a database dump it opens every secret |
| `blobs/blob.key`, `blobs/` | Key for per-project sealing, and the sealed blobs (checkpoints, covers, project files). With a bucket (`-s3`) the sealed blobs are there and only the key is here | Critical for checkpoint and project file contents |
| `owner-setup-token` | Claims the workspace while no owner exists | Critical until the owner exists |
| `mail-outbox.jsonl` | Sign-in codes when no SMTP is configured | High while codes are fresh |

Three of these can live outside the data folder ([run-a-broker.md](run-a-broker.md#openbao)):

- **The vault's key in OpenBao** (`broker/pkg/vault`, `Transit`). The key that seals a workspace's credentials is a
  Transit key (`broker-<workspace id>`) that never leaves OpenBao. The broker posts a value with the row's
  `kind/name` (a connection's value: `kind/name/key`) as associated data and stores what comes back
  (`vault:v1:…`) in `credentials.value_sealed` or `credential_values.value_sealed`; opening is the same call the
  other way. A value sealed under `vault.key` is told apart by its first bytes, and the first
  start with OpenBao seals every such value again under the OpenBao key.
- **The machine CA's key in OpenBao** (`broker/pkg/pairing`, `Transit`). The CA key of a workspace is an Ed25519
  Transit key (`ca-<workspace id>`) that never leaves OpenBao. The broker builds a certificate or a relay token
  and the CA signs through a signer that posts the bytes to `transit/sign` and gets the signature back, with the
  version of the key `ca.pem` names. A new CA's key is made in OpenBao. A CA whose key was `ca.key` has it taken in
  at the first start with OpenBao (`transit/keys/…/import`: the key sealed with AES key wrap under a one-time key,
  that key sealed for OpenBao's RSA wrapping key), so the CA and every computer's pin of it stay the same.
- **Sealed blobs in an S3 bucket** (`project/blob`, `OpenS3`). The store seals a blob to a temporary file as before,
  then uploads it under `<workspace id>/<name>` and removes the file; a read streams the object back through the
  same opening. The bucket sees ciphertext only. The first start with a bucket uploads what is in `blobs/objects`.
  A daemon's own blob store (a project on its computer) is always on that computer's disk.

## The interaction contract

`docs/product/interaction-contract.md` is the agreement between the UI and the architecture: objects, states, events per
surface, screens, placement, logins, coordinator hosts, schedules, and section 12, "as built". Change it only when
both sides agree, in the same pull request as the proto and UI changes.
