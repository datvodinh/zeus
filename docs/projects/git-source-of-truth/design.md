# Git as the source of truth: the design

The design this project builds, approved 2026-12-06, paused after phase 4 and resumed on 2026-12-15. None of it describes the running
system: what ships is written into `docs/product/` and `docs/engineering/`, and
[gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06) lists what is not built yet.

## Context
A project's state is spread over places that grew one feature at a time: a database on the coordinator's computer
holds chat, threads, memory, schedules and policy, the broker's Postgres holds sealed credentials, and
project files of every size go to the blob store with a versioning of their own. Little of it can be read, reviewed
or repaired without the system running, and an agent reaches it only through tools written for each table. This design
states the rules new work follows, so each kind of state has one store and agents work with the tools they already
know: files and git.

## Decision

### 1. The project is the center

A project maps to exactly two places:

- **One git repository.** Git is the database agents read and write. It is a code repository on your git host, and
  it is required: making a project names one or makes one. A project has no second repository; work that spans
  repositories is several projects, whose coordinators message each other.
- **One folder in an S3 bucket.** It holds the project's assets.

What is not a project's belongs to the workspace: sign-in, machines and connectors. There is no workspace memory:
memory is a project's.

### 2. Four stores, one job each

| Store | Holds | Never holds |
| --- | --- | --- |
| Git | The source of truth for a project: its work, its files and its durable agentic state | Large or binary data, secrets |
| S3 | Assets: images, video, every other binary; text of 5 MB or more, or holding a secret no one could redact | State, any other text |
| Postgres | System state: worker (machine and run) state, sign-in and permissions, plain CRUD; the live streams | Durable agentic state |
| The vault (OpenBao) | Secrets | Anything else |

- **Postgres stays as thin as possible.** A new table needs a reason git cannot serve.
- **Durable agentic state is in the `.zeus/` folder of the project's repository**: memory, schedules, policy, the
  project's instructions and each thread's summary. The folder is named after the product's code name
  (`product.json`), and `tools/rename` renames it with the rest.
- **Live streams stay in the records database** on the coordinator's computer: chat messages and the
  event log, with what only they need (cursors, the Inbox's open items, placement). Git serves a stream with cursors
  poorly, and a conversation stays on your machine.
- **Files there are for people and agents alike:** Markdown or YAML, not JSON. A person can read, edit and review
  them in a pull request; an agent needs no special tool.
- **Git holds text only.** Every binary, whatever its size, goes to the project's S3 folder, and git keeps a small
  reference file in its place ([5. Binaries go to S3](#5-binaries-go-to-s3)).
- **Every other text file is in git** (decided 2026-12-15): a Markdown report, plan or note is committed like code.
  Two exceptions go to the bucket: a text file of 5 MB or more, and text holding a secret. An agent redacts a secret
  first (it names the connection that holds the value); only text it cannot redact goes to the bucket, as the last
  resort.
- **The project's files are the repository.** The synced project folder (uploads, outputs, topic folders) becomes
  files under `.zeus/` and S3 objects. Git history replaces its kept versions, `.trash/` and conflict copies.
- **The repository is pushed to your git host**, `.zeus/` included. So durable agentic state leaves your machines
  for a host you chose; the conversation does not. The secret scanner that guards checkpoints guards every commit
  to `.zeus/`.

### 3. Secrets are connectors

- **A connector, not a key and a value.** To the person, a connector is a group of key-value pairs with a
  description that names the external system it connects to and what it is for.
- **Connectors are the workspace's**, scoped by environment as credentials are today, and shared by its projects.
- **OpenBao is the store underneath,** and there it is still a key-value store. The values are in OpenBao, not in
  Postgres, so a broker needs OpenBao.
- **Nothing connects to the external system in code.** The system stores the secret and the description or goal;
  the agent works out how to connect. **Git hosting is the one exception:** git is how agents collaborate, so the
  broker's GitHub App stays part of the platform.
- **A secret never enters an agent's context.** This is best effort: every path is built to keep values out, and
  no path can promise it.
- **Secrets are stored only in the broker's vault.** A worker holds a value for as long as it needs it and no
  longer (least privilege). **Harness subscription sign-ins are the one exception:** they stay on a coordinator
  computer and never in the broker.
- **A person approves, once per thread** (2026-12-10). A thread's first need of a connector asks in the Inbox; a
  schedule names its connectors when it is made. Any project may ask for any connector of the workspace.
- **The agent sources a file, never sees a value** (2026-12-10). The daemon writes the approved values to a
  read-only file of the run, tells the agent its path, deletes it when the grant ends, and redacts every value from
  what the agent reads back. How this is built: [the connectors project](../connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10).

### 4. Agents collaborate through git

- **Agents may talk to each other directly, for notices only.** A message says that something happened, not what
  was produced, so no agent pays in context for another's output. Examples: "I am working on `<feature>` on branch
  `feat/<name>`", "I have finished …", "I am stuck on …", "there is a new event from …". A short question to
  another session (`sessions_send` `ask`) is still a notice; a result is not.
- **Results travel as pull requests.** Detailed reports, results and changes are a branch and a pull request, not a
  message and not a `report_output` file.
- **The coordinator integrates.** Threads open pull requests against the project's integration branch, and the
  coordinator decides whether each is merged there, by itself. Revised 2026-12-10: the coordinator is an agent with
  a git workspace of its own ([persistent agents](../persistent-agents/README.md#the-coordinators-workspace-2026-12-10)).
  It resolves a small conflict itself and sends one that needs the change's author back to the thread, and it
  merges the default branch into the integration branch each time the default branch moves, so the pull request
  into the default branch never conflicts.
- **The default branch is yours.** Only you merge into it, from an app, as today. "Answers only from you"
  ([infrastructure/security.md](../../product/infrastructure/security.md#principles)) and the short list that always asks are unchanged.

### 5. Binaries go to S3

Decided 2026-12-10. Workers may be on networks that cannot reach one another; each reaches the broker, and the
broker carries control, not files. Git is how agents share work, but it handles binaries badly, so the bucket is the
second place every worker reaches on its own.

- **Every binary goes to S3, text to git.** Images, video and any other binary, whatever the size; there is no size
  limit to set.
- **Every worker mounts the bucket.** Each worker keeps one persistent, read-write rclone mount at a fixed path,
  with keys of its own: the mount and its keys are the worker's, not a project's. A project's folder is a folder
  in it, so an agent writes a binary to a plain path as to any disk.
- **Git keeps a reference file.** Our own small file, not Git LFS, so it works on any git host: it names the
  object's path and pins its hash, size and type. The bucket keeps the last write to a path; the reference in git
  says which bytes the work meant, so an overwrite is seen, and agents merge references, never objects.
- **Assets are stored as they are.** They are not sealed: the bucket is the owner's, and its access control and
  encryption at rest protect them. The broker's sealed blobs, in the same bucket or not, stay sealed.
- **An outside bucket is preferred.** R2, AWS S3 or any S3 server every worker can reach. When the stack's SeaweedFS
  is the only one, the stack serves its S3 API on the broker's public address.

Set when this was built (2026-12-15):

- **The layout.** A workspace's assets are under `<workspace>/assets/` in the broker's bucket, a project's under
  `<workspace>/assets/<project>/`, a file at its path in the project's files.
- **The keys.** The broker mints a worker's own key through the S3 server's IAM API (the stack's SeaweedFS, AWS):
  a user `worker-<machine>` whose policy opens `<workspace>/assets/*` only. It mints a new one when the worker asks
  and deletes the user when the worker is removed. An outside bucket with no IAM API uses one key you enter
  (`BROKER_S3_WORKER_ACCESS_KEY`).
- **The mount.** The daemon downloads rclone at a pinned version and checks its SHA-256, then mounts the
  workspace's assets at `assets/` in its state folder: FUSE on Linux, `nfsmount` on macOS, WinFsp on Windows. The
  keys reach rclone in its environment, never on its command line.
- **The reference file.** `.zeus/files/<path>.ref.yaml`, YAML: `object` (the key in the bucket), `sha256`, `size`
  and `type`.

## What this changes

| Where | Says today | Becomes |
| --- | --- | --- |
| [infrastructure/README.md](../../product/infrastructure/README.md#the-broker-is-a-control-plane) | Nothing of a project leaves your machines but a sealed backup | True for the conversation (chat, the event log). Durable agentic state is on your git host |
| [infrastructure/README.md](../../product/infrastructure/README.md#the-broker-is-a-control-plane) | A project's records are a database on the coordinator's computer | The database keeps the live streams only; the standby's copy and the sealed backup cover those |
| Contract 13 | Memory is "entries, not free files", with workspace entries; one synced project folder with kept versions | Memory is files in `.zeus/`, a project's only; the folder is the repository and S3 |
| Contract 20 | New Project takes repositories "if you want" | One repository, required |
| Contract 21 | "Merging is yours. Only an app may merge" | Still true of the default branch; the coordinator merges into the integration branch |
| Contract 3, rule 8 and [agents/coordinator.md](../../product/agents/coordinator.md#what-it-does-and-cannot-do) | The coordinator does no task work and cannot touch files or run commands | It is an agent with a git workspace and a shell of its own; not doing task work becomes a norm in its role. It merges, resolves conflicts and keeps the integration branch in step with the default branch |
| Contract 1 | Credentials: one named secret each | Connectors; "connector" stops meaning the line that joins a thread's posts in the chat |
| [infrastructure/secrets.md](../../product/infrastructure/secrets.md#secrets-the-vault-and-leases) | Values sealed in Postgres, the key in a file or in OpenBao | Values in OpenBao, which is no longer optional |

## Consequences
- Where work runs, that the broker is a control plane and where sign-ins are kept stay as they are
  ([infrastructure/README.md](../../product/infrastructure/README.md#the-broker-is-a-control-plane)).
- A project with no repository or with several has to be changed before it can move: given a repository, or split.
- Existing memory entries are written out as files once; workspace entries are copied into each project that saw
  them.
- A broker without OpenBao can no longer store a secret, and the move of sealed values out of Postgres has no way
  back.
- What agents commit to `.zeus/` is read by anyone who can read the repository on your git host: a project whose
  memory must stay private needs a private repository.
- Assets are plaintext in the bucket, and a worker's keys open every project's folder: an agent on a worker can read
  the assets of every project in the workspace, and so can anyone who holds the bucket. A project whose assets must
  stay apart needs a bucket of its own.
