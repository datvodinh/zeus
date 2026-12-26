# The broker

The control plane: what runs inside it, workspaces, how a message becomes work, and the relay.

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
    gate["/v1/push/{owner}/{name} (the push gate: a permit)"]
  end
  core["threads · approvals · sessions · scheduler · screens · capability · coord"]
  pure["placement · policy · cronexpr (pure)"]
  log["eventlog (per-stream seq, fan-out)"]
  lease["lease"] --> vault["vault (OpenBao key-value store)"]
  blob["blob store (per-project sealed chunks, on disk or in S3)"]
  gh["github App (installation tokens)"]
  push["push (APNs)"]
  pg[(Postgres)]
  appws --> core
  via -- "hands the connection over" --> tls
  dws --> core
  gate -- "a permitted push, with the App's write token" --> gh
  core --> pure
  core --> log --> pg
  core --> lease
  core --> blob
  core --> gh
  core --> push
  core --> pg
```

`Server.housekeeping` ticks every second: marks machines offline after two missed heartbeats, says which ones stay away
(`-move-after`, default 1 minute), lets setup codes and the cards of machines that want to join run out, keeps each
project's standby copy and backup, offers new daemon releases every 30 s and compacts the event log hourly. What comes
with time inside a project (approvals that run out, schedules, old checkpoints) is up to the computer that holds it
(`Side.Tick`).

State the broker keeps only in memory: which daemons and coordinators are connected, who watches which screen, who
is driving, pending approval waiters and capability calls, and which login each run is on. Because of that, **run
exactly one broker process per database**.

## Workspaces

One broker serves several workspaces. They are kept apart by construction: the front
(`broker/internal/gateway/workspaces`, `Host`) owns the two listeners and sign-in, and opens a `server.Server` for each workspace
with its own schema in the database, its own data folder and so its own CA, OpenBao path, blob key, event log and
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
  (`who.Identity.Workspace`). Mail, APNs and the GitHub App are the broker's.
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
  Only the first is open from the start: another opens when an app or a computer of it reaches the broker (a
  computer by its CA's fingerprint, which the broker reads from each claimed workspace's `ca.pem` at start), and
  closes `-workspace-idle` (10 minutes) after the last left (`open.go`).
  `broker workspace remove <id> -yes` removes one beside the first: its people first, then the running broker
  closes it (a Postgres advisory lock tells the command when), then its schema, blobs, data folder and row
  ([run-a-broker.md](run-a-broker.md#data-folder-and-backups)).
- **The GitHub App** is the broker's and may be installed on anyone's repositories, so a workspace beside the first
  gets an installation token only for a repository its own GitHub connection (Connect GitHub) can push to
  (`broker/pkg/github`, `Gate`; the proof is kept ten minutes). The first workspace is the operator's, who set the App
  up, and uses it as it is. A token that writes stays in the broker: computers get ones that read, and push through
  the gate on the daemon listener ([secrets.md](secrets.md#the-push-gate)). A repository belongs to one project
  across every workspace: New Project is refused (`repository_taken`) for a repository a project of another
  workspace has, without saying which.

## How a message becomes work

"Broker" below is the place that holds the project's records: the project side in its coordinator's computer's
daemon, to which the broker passes each frame on ([hosts.md](hosts.md#a-project-on-its-computer)). The broker itself
holds no project.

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
4. The daemon on that machine gets `RunAssigned`, prepares a folder (a git worktree on branch `thread/<id>`, from its
   `-repo` checkout or its own clone of the repository, or a plain folder), settles what the agent runs on (that computer's own sign-in, or a key in the daemon's environment,
   [harnesses.md](harnesses.md#sign-ins-and-limits)), leases the secrets the thread named, starts the egress proxy and the
   harness.
5. Every tool call the harness wants passes through the daemon to **policy**, which allows by default; a step on
   the short list waits for you as a question in the chat, the thread and the **Inbox**
   ([approvals.md](../agents/approvals.md#approvals-and-policy)).
6. The harness stream is mapped to protocol events, which are lines of the agent's journal on that computer and go out in
   batches ([protocol.md](protocol.md#journals)). The project side stores each line once, gives its event the next `seq`
   of the stream, and the broker fans it out.
7. At each turn end the daemon checkpoints the folder, the thread goes idle, and the coordinator gets a wake to
   report or resolve.

## The relay

The broker passes an app's call to the computer that hosts a project and returns the answer; it stores neither
(`broker/internal/gateway/relay`). The app sends `relay.call {project, call}`; the broker signs a token
for that computer and those bytes ([identity.md](identity.md#relay-tokens)), pushes `relay_request` on the
computer's daemon socket and waits for its `relay.reply`. The first call is `host_info`: the computer says, in its
own words, which machine it is, its daemon version, the harnesses it found, how many coordinators are at work there and
whether it holds a coordinator home, and how the database for its records is (`HostInfo.records`,
[workers.md](workers.md#records)). The same road carries everything about a
project, which is always on its computer ([hosts.md](hosts.md#a-project-on-its-computer)): `RelayCall.request` is an app's own
request, passed on for the computer to answer, and `HostFrame` is what the project side on that computer exchanges
with your other computers, the control side and the apps; the broker reads where it goes and passes the body on
unread. The first frames are `hello` and `mirror` ([workers.md](workers.md#records)).
