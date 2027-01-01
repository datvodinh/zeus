# Overview

## What it is

You pair your computers once: servers and desktops that stay on (Linux, macOS, Windows), not laptops
([infrastructure/workers.md](infrastructure/workers.md#which-computers-to-pair)). Each runs a small **daemon** that keeps one outbound
connection to your **broker**. You talk to one **coordinator** per project in a chat. The coordinator turns what you
ask into **threads**, and the broker's placement engine picks which computer and which agent (Claude Code, Codex,
OpenCode, Gemini CLI, Grok Build, or the built-in computer-use agent) runs each one. You never pick a machine.

Agents work on their own: policy allows by default, and only a short list of steps (capability writes, publishing,
pushing to a default branch) still confirms with you. What needs you, a question or one of those confirmations, lands
in one **Inbox** for the whole workspace and inline in the chat it came from ([agents/approvals.md](agents/approvals.md#approvals-and-policy)).
You can watch a computer-use run live, and drive a computer's real screen; a full remote desktop of a worker is
being built, in the web app first ([remote desktop](../projects/remote-desktop/README.md)). Threads can message each other, start
more threads on other computers, and move to another computer between turns without losing work.

```mermaid
flowchart LR
  you([You]) -->|chat, Inbox, live screen| apps[Apps<br/>iPhone · iPad · Mac · web]
  apps <-->|WebSocket /v1/ws| broker[(Broker<br/>+ Postgres)]
  broker <-->|mutual TLS WebSocket /v1/daemon| d1[Daemon<br/>Linux server<br/>runs the coordinator]
  broker <-->|mTLS| d2[Daemon<br/>Mac]
  broker <-->|mTLS| d3[Daemon<br/>capability node]
  d1 --> h1[Claude Code / Codex / ACP agents]
  d2 --> h2[Computer-use desktop<br/>Cua sandbox]
```

## The objects

| Object | What it is | Where it lives |
| --- | --- | --- |
| Workspace | Everything one owner has: projects, machines, credentials, one Inbox | Its own schema, data folder, CA and OpenBao path inside a broker |
| Project | A goal with instructions, memory, one GitHub repository, and allowed machines. `project.create` makes one and needs the repository: one the broker's GitHub App reaches and may push to, or a new private one the App makes (`make_repository`); no two projects have the same one, in any workspace of the broker. `project.update` rewrites its settings (name, instructions, machines, environment, thread visibility, icon, color) with the same checks, and gives a project made before this rule its repository once | `projects` table; chat stream `chat:<project>` |
| Coordinator chat | You and the coordinator. Where work starts by default | `chat:<project>` |
| Thread | One unit of work with a title, goal, state, checklist, messages and outputs. Started by the coordinator, by you (a thread's menu, a project's Overview), by another thread or by a schedule ([agents/threads.md](agents/threads.md#threads-that-start-threads)) | `threads` table; stream `thread:<id>` |
| Run | One agent process for a thread on one machine. A thread has at most one live run | `runs` table; the machine of the last one stands in the thread's bar |
| Machine | A paired computer with a role: `computer` (can drive a desktop), `code` (terminal agents only), `capability` (answers typed commands) or `coordinator` (coordinator turns only) | `machines` table; stream `fleet` |
| Agent | A harness and model config (which machines, how many in parallel). It runs on what each worker is signed in with | `settings`; Agents |
| Credential | A secret for an outside system: a connection (a description and several values, each reaching a run as its own variable; the apps call these Keys and list the threads using each), or the GitHub token (Settings > You, Repository access). Optionally scoped to some computers. Never a model key or sign-in: those stay on the worker | `credentials` and `credential_values` tables, sealed by the vault |
| Approval | A normalized permission request from any run, decided by policy or by you in the Inbox | `approvals` table; stream `inbox` |
| Schedule | A trigger (cron, every, once) plus an agent goal or a script, with a grant | `schedules`, `schedule_runs`; stream `schedules:<project>` |
| Output | A file, pull request, screenshot or link a thread produced | Events; the project's Files |
| Artifact | A doc or a page a worker thread published for people to read, in versions that never change ([artifacts.md](artifacts.md)) | `artifacts` and `artifact_versions` in the project's records, the files as sealed blobs and in `.zeus/artifacts/`; `artifact.changed` on `chat:<project>` |

Thread states are one enum everywhere: `working`, `needs_you`, `review_ready`, `done`, `failed`, `paused`. Run states
(never shown): `queued`, `starting`, `running`, `handing_off`, `finished`, `failed`. See [agents/threads.md](agents/threads.md).

Machine and harness names never appear on cards, in chat or in the thread body; the machine
stands in a thread's bar and the agent in the model picker you open from the message box (contract section 7).

## Where state lives

The project is the center, and each kind of state is meant to have one store ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md), designed, built in part):

| Store | Holds | Today |
| --- | --- | --- |
| The project's git repository | The source of truth: its work, its files and, in `.zeus/`, its durable agentic state (memory, schedules, policy) as Markdown or YAML | Each new project has exactly one repository, and the coordinator's computer keeps a clone of it; a project made before that may have none or several. Its agents may also read, and never push to, the repositories you add in its settings. The instructions, thread summaries, memory entries, the project's text files (`.zeus/files/`) and its artifacts (`.zeus/artifacts/`) are files in `.zeus/`; policy is a row in the records database on the coordinator's computer |
| The project's S3 folder | Assets: images, video and every other binary, mounted on every worker; text only when it is 5 MB or more or holds a secret no one could redact | Built for a project with a repository on a broker with a bucket: every worker mounts it read only and only the broker writes it, a run's new file from its computer's staging folder once accepted; otherwise sealed blobs |
| Postgres | System state, kept thin: workers, sign-in and permissions, plain CRUD, the live streams | Also the sealed credential values, and in the records database the agentic state that is not in git yet |
| The vault (OpenBao) | Secrets, shown as connectors: a group of key-value pairs and the external system they are for | Connections are built: a description and several values, in OpenBao's key-value store under the workspace's own path; a broker needs OpenBao |

Agents send each other notices and hand over results as pull requests; the coordinator merges them into the
project's integration branch, and only you merge into the default branch. [gaps.md](../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06) lists what is not built.

## Tenancy

A broker serves **several workspaces**, each apart from the others by construction
([infrastructure/broker.md](infrastructure/broker.md#workspaces), [why](infrastructure/README.md#the-broker-is-a-control-plane)): its own
schema in the database, its own data folder, its own CA, its own path in OpenBao, and its own server inside the broker. A
workspace has one owner today.

- The first workspace is the one the broker starts with: the first person to open the setup link the broker prints
  (`<public-url>/#setup=<token>`) becomes its owner.
- The operator makes another with `broker workspace add [name]`, which prints a one-time setup link; whoever opens
  it becomes that workspace's owner. `-workspaces=false` (`BROKER_WORKSPACES=0`) keeps a broker to its first
  workspace. There is no open sign-up. `broker workspace remove <id> -yes` removes one beside the first, with
  everything in it.
- After a workspace is claimed, sign-in only accepts its existing user (an email code is sent only to a known
  address). One person belongs to one workspace.

Multi-member workspaces are designed in [team-workspaces](../projects/team-workspaces/README.md), and
[gaps.md](../engineering/gaps.md#team-workspaces-2026-12-10) lists what they need.

## What is built

Built on `main`, with the gaps listed in [gaps.md](../engineering/gaps.md):

- Broker and daemon (Go; the daemon also runs the coordinator's turns), with pairing, placement, the event log, the Inbox and policy, the
  vault and leases, schedules, the session protocol, moves with checkpoints, capability nodes, live screens as
  JPEG frames, APNs pushes and signed daemon self-update.
- Adapters for Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, plus the daemon's own computer-use agent and
  the script runner.
- A project on git: one repository a project, its durable state in `.zeus/` with one writer, and the coordinator
  merging threads' pull requests into `zeus/integration` ([agents/projects.md](agents/projects.md)); connections in
  OpenBao, approved once a thread ([infrastructure/secrets.md](infrastructure/secrets.md)); artifacts
  ([artifacts.md](artifacts.md)); a project asking before it uses a machine
  ([agents/approvals.md](agents/approvals.md)).
- The remote desktop on the broker, its media process, the daemon and the web app; no daemon release has its capture
  helper yet
  ([infrastructure/desktops.md](infrastructure/desktops.md#the-remote-desktop)).
- The shared Rust client core, the web app (React, also the desktop frontend) and the native iPhone, iPad and Mac
  apps (SwiftUI) with Widgets and a Live Activity.
- Unit and integration tests beside the code ([testing.md](../engineering/testing.md)), and end-to-end tests
  (`e2e/go`, `apps/pwa/e2e`, `e2e/apple`) against fake harnesses that replay recorded protocols. Beside them: a property test for every fixed bug ([property-tests.md](../engineering/property-tests.md)), speed
  tests ([performance.md](../engineering/performance.md)) and TLA+ models of the run lifecycle and event delivery
  ([formal/](../engineering/formal/README.md)).

The iPhone app is the current priority: it is where people follow the work and answer what needs them while it
runs, and the Mac and web apps are where they plan and read with care ([users.md](users.md#two-modes-plan-at-the-desk-run-from-the-phone)). The Tauri desktop shell for Windows and Linux is a thin wrapper around the
web build.

## Where to go next

- How the parts talk: [infrastructure/README.md](infrastructure/README.md)
- What protects what: [infrastructure/security.md](infrastructure/security.md)
- Running your own broker: [infrastructure/run-a-broker.md](infrastructure/run-a-broker.md)
