# The infrastructure layer

Where work runs and how it is kept safe. It decides nothing by judgment: it places work by fixed rules, carries
messages and keeps sign-in and secrets ([model.md](../model.md#two-layers)). What is done and by whom is
[the agent layer](../agents/README.md)'s concern.

| Page | What it covers |
| --- | --- |
| [broker.md](broker.md) | The control plane: inside the broker, workspaces, how a message becomes work, the relay |
| [protocol.md](protocol.md) | The wire protocol, streams and delivery guarantees |
| [workers.md](workers.md) | Worker roles, which computers to pair, the daemon, capability nodes |
| [onboarding.md](onboarding.md) | Pairing a computer and installing the daemon |
| [updates.md](updates.md) | The daemon's self-update and what keeps it safe |
| [hosts.md](hosts.md) | Where a project's records and its coordinator run, standbys, failover and backups |
| [identity.md](identity.md) | The owner's sign-in, each machine's mTLS identity, the coordinator's identity, relay tokens |
| [harnesses.md](harnesses.md) | The adapters to agent CLIs, sign-ins on each worker and limits, model lists |
| [placement.md](placement.md) | Workers and placement, moves and checkpoints |
| [git.md](git.md) | Pull requests, the integration branch and merges |
| [storage.md](storage.md) | Where each kind of state is kept |
| [secrets.md](secrets.md) | The vault, connections, leases and grants |
| [sandbox.md](sandbox.md) | Sandboxes and network egress |
| [desktops.md](desktops.md) | Agent desktops for computer use, and the computer's real screen |
| [security.md](security.md) | Principles, trust boundaries, the editor, checkpoints, threat model, audit |
| [run-a-broker.md](run-a-broker.md) | Deployment and operations: build, flags, the stack, TLS, backups, upgrades |

## Components

| Component | Code | Runs where | Job |
| --- | --- | --- | --- |
| Broker | `broker/cmd/broker`, `broker/internal/...`, `broker/pkg/...` | Your server | Auth, the app socket, pairing and the daemon socket, event log, placement, Inbox and policy, vault and leases, schedules, session protocol, checkpoints, pushes, live-screen frames |
| Daemon | `worker/daemon/cmd/daemon`, `worker/daemon/...` | Every paired machine | Keeps one mTLS socket to the broker, keeps the journal of each agent and coordinator that is there, answers their hooks and tools, checkpoints work, drives sandboxes, and runs the capture helper that sends the remote desktop to the media process |
| Keepers | `daemon keep` (`worker/daemon/keeper`, `worker/daemon/doors`), and for a desktop `daemon desk` (`worker/daemon/desktops/holder`) | Beside the daemon, one process a run and one a desktop | Holds one harness session with its adapter, its tool socket and its egress proxy, or the desktop it works on, so that it outlives the daemon ([workers.md](workers.md#agents-that-outlive-the-daemon)) |
| Harness adapters | `worker/daemon/harness/adapters/{claudecode,codex,acp,computeruse,script}` | Inside a keeper | Start one harness and map its native stream to protocol events |
| Sandbox sidecar | `worker/sandbox` (Python, uv) | On computer machines, one a run, inside `daemon desk` | Boots a Cua desktop and drives it over stdio JSON-RPC; its frames reach the apps through the daemon and the broker. Holds no keys |
| Client core | `apps/shared/client-core` (Rust), `apps/shared/ffi` (UniFFI), `apps/shared/wasm` | Inside every app | Folds stream events into state and builds view models |
| Web app | `apps/pwa/app` (Vite + React), `apps/pwa/packages/*` | Browser; served by a web server of its own, reached through the broker's `/` | The UI on the web, and the desktop frontend |
| Desktop shell | `apps/pwa/desktop/src-tauri` (Tauri 2) | Windows and Linux | Wraps the web build |
| Apple apps | `apps/apple` (SwiftUI, Tuist) | iPhone, iPad, Mac | Native UI over the same core |
| Media process (optional) | `broker/cmd/media`, `broker/pkg/media`; `broker media` in the broker's image | Next to the broker, on a domain (the `media` profile) | Carries a computer's remote desktop as video: QUIC from the computer, WebRTC and TURN to the apps ([desktops.md](desktops.md)) |
| Postgres | `compose.yaml` | Next to the broker | All durable state |
| OpenBao | `compose.yaml` | Next to the broker | Holds connection values, the keys that seal stored credentials, the machine CA's key, and the broker's own secrets |
| S3 bucket (optional) | SeaweedFS in `compose.yaml`, or your own | Next to the broker or elsewhere | The broker's sealed blobs and the projects' assets |

```mermaid
flowchart LR
  subgraph clients [Apps]
    web[Web app and desktop shell]
    apple[iPhone, iPad, Mac]
  end
  subgraph server [Your server]
    broker[Broker]
    pg[(Postgres)]
    bao[(OpenBao)]
    s3[("S3 bucket, optional")]
  end
  subgraph worker [Every paired machine]
    daemon["Daemon: the agents' journals"]
    keeper["Keepers: one a run, for threads and coordinators"]
    harness[Harness session]
    sidecar["Sandbox sidecar: Cua desktop"]
    proxy[Egress proxy]
  end
  gh[(Git host)]
  web -->|"app socket /v1/ws"| broker
  apple -->|"app socket /v1/ws"| broker
  broker --> pg
  broker -->|"connection values, keys"| bao
  broker -.->|sealed blobs| s3
  daemon -->|"mTLS socket /v1/daemon"| broker
  daemon <--> keeper
  keeper --> harness
  daemon --> sidecar
  harness --> proxy
  broker -->|GitHub App| gh
```

The Go code is four modules, and the module graph is the main boundary: `shared` imports nothing in the repo,
`project` imports `shared`, and `broker` and `worker/daemon` each import both and never each other. So the daemon
links no broker code, and the project side (chat, threads, the Inbox, schedules, memory, files) links neither: what
it needs from the control side is an interface in `shared/seam`. Inside a module depguard (`tools/lint/golangci.yml`) holds the
rest: only `broker/pkg/lease` imports `vault`; the harness adapters never import the rest of the daemon; the
broker's control side never imports the project side; `placement`, `policy` and `cronexpr` are pure (no network,
files, database or store). See [structure.md](../../engineering/structure.md#go).

## Why it is built this way

The choices below shape every other page. Each says what holds today and why; when one changes, this section is
rewritten in the same pull request, and the history is in git.

### The broker is a control plane

The broker keeps sign-in and workspaces, the machine registry (pairing, the CA, certificates, daemon updates), the
secrets service and a relay between the apps and your computers. It runs no harness. A project's durable agentic
state (instructions, memory, schedules, policy, thread summaries and text files) is in its repository's `.zeus/` on
your git host, and its binaries in its folder of the broker's bucket ([storage.md](storage.md#storage)). Its records
(chat, threads, the event log, the Inbox, placement, and what its one writer applied to `.zeus/`) live on one of your
own computers, its coordinator's, whose daemon runs the project side on its own database; the apps are a remote view
of it. What the broker keeps about such a project is its name, avatar, which computer holds it and badge counts,
plus a sealed backup it cannot open. It holds no project's records itself: a project needs a computer from its first
moment ([A project on its computer](hosts.md#a-project-on-its-computer)).

- **Model sign-ins and keys never reach the broker.** Each worker runs its agents on its own sign-in or key
  ([harnesses.md](harnesses.md#sign-ins-and-limits)).
- **Other secrets stay in the broker's secrets service.** The computer that holds a project hands them out as
  stand-ins against a grant, and the broker puts the values in only on the way to the computer the grant names
  ([secrets.md](secrets.md#secrets-the-vault-and-leases)).
- **A standby computer is optional.** It keeps a sealed copy and the project's clone, and takes the project over
  while its computer is away ([The standby's copy](hosts.md#the-standbys-copy)).
- **Coordinators of one owner's projects message each other** through the relay, labeled as information and never
  as an approval ([coordinator.md](../agents/coordinator.md#coordinators-messaging-each-other)).
- **One broker serves several workspaces**, each apart by construction: its own schema, data folder, OpenBao path and
  CA ([Workspaces](broker.md#workspaces)).

Why: when the broker host ran the coordinator's harness, the owner's model login sat next to the vault key, and one
process owned every secret and every conversation, so a second person needed a whole second broker. Keeping the work
and its history on the owner's computers lets the broker be small, shared and hosted anywhere, and a breach of it
exposes no conversation and no subscription. The cost: a project is as available as its computer, unless it has a
standby, and a lost disk with no standby and no backup loses the history.

### The foundations are built for compliance

Four layers are held to an enterprise's compliance standard from the first version, even while the product is an
open source project looking for its use cases ([model.md](../model.md#where-it-is-going)):

| Layer | What it must hold |
| --- | --- |
| **Git host** | Least-privilege permissions, short-lived tokens scoped to a task's repositories that only read on a computer, every pull request opened, merged or refused audited, self-hosted hosts (GitHub Enterprise, GitLab) supported |
| **Git** | The repository is the record: every change to a project's lasting state is a commit with an author, and only a person merges into the default branch |
| **Storage** | Records stay on the owner's computers or in a backup only the owner can open; what the broker keeps is minimal, and every store can be exported, backed up and deleted |
| **Secrets** | Values live only in the vault, reach a process as short-lived leases it names, never enter logs or chat, and every lease is audited |

Why: the second phase sells the strongest use case to enterprises, as a hosted service or a deployment in their own
environment, and there compliance decides the sale. These four layers hold a customer's code, data and credentials,
and are the hardest to change once teams depend on them: a shortcut taken in the first phase becomes a migration of
every customer's data in the second. Features above them can stay generic and change freely.

### Git is the record; the git host is an adapter

A project's lasting state, its memory included, is a git repository. Which service hosts it is a choice the
product does not make for the team: GitHub today, GitLab or another host later. Two rules follow:

- **On a worker, git.** Cloning, branches, commits and pushes go over git itself, with a short-lived token from
  the credential helper, so they work against any host. That token only reads: a push goes over git to the broker's
  gate, which passes it on with the App's write key when it updates only the thread's own branch.
- **On the control side, one adapter.** What needs the host's API (tokens, pull requests or merge requests,
  checks, making a repository, reading or committing a file without a clone, links) sits behind one host-neutral
  interface, with one implementation per host. Nothing outside the adapter names a host or reads a host's errors.

Why: enterprises pick their git host, and many run their own; a product tied to one host cannot be sold to the
others, and git is the one part every host shares. Today the seam is GitHub-shaped (`seam.GitHub`) and GitHub is the
only host ([gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06)).

### Pushes pass a gate in the broker

Git on a computer reads with a token that cannot push. A push goes to a gate in the broker, which passes it on with
the GitHub App's write key only when every ref it updates is a branch the project's computer granted that computer:
a thread's own `thread/<id>` ([secrets.md](secrets.md#the-push-gate)). The broker likewise commits, branches and
merges a project's repository only for the computer that holds the project, and a repository belongs to one project
across every workspace.

Why: a token that writes can push any branch, the integration branch included, so a worker holding one could
change what every brief reads. GitHub's own rules (rulesets, a second App) were the other way: rulesets on private
repositories need a paid plan and path rules a Team plan, and no rule can say "this thread's branch only". The
broker already holds the App key and knows which thread runs where, and the gate speaks git's own protocol, so it
works on every plan and would on any host that serves git over HTTP; the cost is that pushes cross the broker
([single-writer D1](../../projects/finished/single-writer/README.md#questions)).

### Workers share files through git and S3

A project's agents run on several workers, which may sit on networks that cannot reach one another. A worker's
daemon keeps one connection, to the broker ([workers.md](workers.md#connection)), and the broker carries control
messages, not files ([The relay](broker.md#the-relay)). So agents share files through two stores every worker reaches on its
own:

- **Git for text.** Code, documents and every other text file travel as branches and pull requests, and git's own
  tools (merge, conflict resolution, review) are how agents work on the same files. A Markdown report, a plan or a
  note is a file in the repository like code, so it has history and review.
- **S3 for every binary.** Images, video and any other binary go to the project's folder in an S3 bucket, and git
  keeps a small reference file in their place that names the object and pins its hash.
- **Two exceptions send text to the bucket.** A text file of 5 MB or more goes to the bucket, since git carries every
  version of it forever. A secret is never committed: an agent redacts it (it names the connection that holds the
  value instead), and only text holding a secret it cannot redact goes to the bucket, as the last resort.

Why: passing files through the broker would turn a control plane into a data plane, and every big file would cross
it twice. Git already gives agents a shared history and conflict resolution with tools they know, but it handles
binaries badly, so they go to a store built for them while their references stay reviewable in git. A document left
in a bucket has neither history nor review, which is why text leaves git only when it is too big or cannot be made
safe. Both halves are built for the project's files ([Storage](storage.md#storage)): text at `.zeus/files/`, and
assets in the project's folder in the bucket, which every worker mounts read only and only the broker writes, a run's
new file from its computer's staging folder once its proposal is accepted.

### Agents connect to outside systems themselves

A secret is a connection: a group of key-values for one outside system (a database, a server, an API) with a
description of what it is and what for. An S3 bucket, for one, is a key id, a secret key, a bucket and an endpoint.
The platform writes no adapter to any system; the agent reads the description and writes the code that connects.
Git hosting is the one exception, because git is how agents collaborate.

The secret layer keeps three promises around that code: each agent gets only the connections its task needs, a
value is available only while the grant lasts, and a value never enters an agent's context, only its name. What is
built is in [secrets.md](secrets.md#secrets-the-vault-and-leases). Designed, not built
([the connectors project](../../projects/connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10)): a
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
Navigation, sheets and toolbars stay native to each platform ([apps.md](../apps.md)).

Why: the iPhone, Mac, web and desktop apps show the same state from the same code, and the golden streams in
`proto/testdata` test the fold once. The socket stays outside so each platform uses its own networking
(`URLSession`, the browser's WebSocket) and the core builds for wasm and iOS without a network or async runtime.

### Two hand-written wire schemas

The sockets are protobuf (`proto/protocol/v1`, package `protocol.v1`, carried as protojson), generated by Buf into
Go, Rust, TypeScript and Swift with every plugin pinned and run locally, so codegen works offline. The plain HTTP
routes outside the sockets are OpenAPI 3.0 (`proto/openapi/`), and every e2e broker checks itself and its clients
against them ([openapi.md](../../engineering/openapi.md)). Nothing else on the wire is written by hand; the
compatibility rules are under [Wire protocol](protocol.md#wire-protocol).

Why: the sockets carry almost all the traffic and need one schema every language generates from. The forty or so
plain routes (sign-in, files, backups, pairing, installs) were written down nowhere but in the handlers and each
client's guess of them; a spec that every e2e test enforces keeps both ends honest.
