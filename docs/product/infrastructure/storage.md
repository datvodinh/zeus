# Where state is kept

Where each kind of state is kept.

## Storage

Designed, not built ([the git-as-source-of-truth design](../../projects/git-source-of-truth/design.md)): each kind of state gets one store. Git holds a project's work, files and durable
agentic state, S3 its assets, Postgres system state and the live streams, and OpenBao the secret values. This section
is what is built; [gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06) lists the differences.

The project's instructions and thread summaries are files in `.zeus/` on the project's integration branch, written by
the state writer (`project/state`). A write is checked for secrets (refused with `secret_in_state`),
kept as a row of `state_changes` (one a path, the latest winning) and committed by the project side through the
broker's GitHub App with the Git Data API (a tree on the branch's head, a commit by the App, the branch moved forward
only), so it works the same wherever the project side runs and never touches the default branch. While GitHub cannot
be reached the rows wait and the writer tries again every `-pull-poll`; `Project.state_unpushed` counts them. They are
records of the project and go with it (a move, the standby's copy, a backup), so whichever computer holds it next
commits them. The brief reads `projects.instructions`, and `.zeus/instructions.md` follows it.

Memory entries are files too, `.zeus/memory/<kind>/<slug>.md` on the same branch, following their entries in the
records ([coordinator.md](../agents/coordinator.md#project-memory)). Schedules are files too, `.zeus/schedules/<name>.yaml`, following their rows
([schedules.md](../agents/schedules.md)), and so is the project's policy, `.zeus/policy.yaml`, written from Settings
and read only in a version the project side trusts ([approvals.md](../agents/approvals.md#approvals-and-policy)).

### One writer

Only the state writer commits `.zeus/`, and it never commits over a version it has not seen
([single-writer](../../projects/finished/single-writer/README.md)). It keeps the blob it last wrote at each path
(`state_files`), and every change it commits names that blob as its base: the broker refuses the commit as `stale`
when the branch has anything else there (`Commit` in `broker/pkg/github`). The broker also refuses a commit from a
project's computer that has a file outside `.zeus/` (`stateOnly` in `shared/seam/remote`), so the writer, and the
coordinator whose writes it carries, never change code. Nothing is read back from git: briefs, search, schedules, the
policy and Files read the records, which hold what the writer applied.

The first time it works on a repository the writer takes `.zeus/` at the branch's head as its own (`state_heads`),
with no card. From then on, every `-pull-poll` it compares `.zeus/` at the head with what it wrote, and a difference
it did not make (an edit on GitHub, a push) is held (`state_holds`). A change to `.zeus/memory/` is the coordinator's
to review, never a card in your Inbox: memory wakes it with `memory.changed`, and `memory_review` shows the change,
keeps it or puts it back ([coordinator.md](../agents/coordinator.md#project-memory)). Every other change is one Inbox
card a pass, `repository_change` ("Keep this change to the project?"): Keep It keeps it, and the feature that owns the
path takes it into its records (schedules, files, the instructions, the policy); Put It Back puts back the writer's
version. A card nobody answers in 7 days is put back, and so is a change the coordinator leaves undecided for 7 days.
A write to a held file waits for the answer; every other file keeps committing. On a computer the writer commits and
watches nothing from the computer's hello to the broker until the mirror that answers it: the broker has every project
the computer's standby took over meanwhile set aside first, so a computer back from away never writes to a branch it
no longer holds ([hosts.md](hosts.md#the-standby-takes-over)).

```mermaid
flowchart LR
  w[A thread] -->|proposes, with its base| p[(Proposals in the records)]
  c[Coordinator] -->|writes, accepts or rejects| p
  y[You, in the apps] -->|write| r
  p -->|accepted| r[The state writer]
  r -->|"commits, naming each file's base"| g[(.zeus/ on zeus/integration)]
  g -.->|a change the writer did not make| h[Held as an Inbox card]
  g -.->|"the same, in .zeus/memory/"| m[Held for the coordinator]
  h -->|Keep It| r
  h -->|Put It Back| r
  m -->|"memory_review: kept or put back"| r
```

Threads never write `.zeus/`: they propose. A memory proposal is an entry with the status `proposed`, and a file
proposal a row of `file_proposals` that names the version it was made from; the coordinator accepts or rejects both
when the thread's turn ends, and an accepted file whose version moved on comes back `stale` and is not written. The
coordinator's merge refuses a pull request that touches `.zeus/`
([coordinator.md](../agents/coordinator.md#what-it-does-and-cannot-do)). No computer can push there either: git on
a computer reads with a token that cannot push, and a push passes the broker's gate only to the thread's own branch
([secrets.md](secrets.md#the-push-gate)). The broker commits `.zeus/` only for the computer that holds the project.

The project's files ([apps.md](../apps.md#project-files)) of a project with a repository are split by one rule
(`project/files/git.go`, `ForGit`): UTF-8 text with no NUL, under 5 MB and with no secret is kept at
`.zeus/files/<path>` on the integration branch, written by the state writer; a binary, a file of 5 MB or more or text
holding a secret is an asset (`project/files/assets.go`): an object at `<workspace>/assets/<project>/<path>` in the
broker's bucket, stored as it is, not sealed, with a reference file at `.zeus/files/<path>.ref.yaml` (`object`,
`sha256`, `size`, `type`). Every write takes the rule: an upload from an app, the coordinator's `files_write`, an
accepted proposal. A file's row in `project_files` is its index, and its `blob` column says where the bytes are:
`git:<blob sha>` or `asset:<sha256>`. A run's change is a proposal: what it changes in its synced folder when its turn
ends, or offers with `file_propose` from its worktree (`.zeus/files/<path>` there, made from the content its branch
started from, and refused when the project's file has moved on since), waits as a row of `file_proposals` for the
coordinator's `files_review`, and only its own thread sees it before then. A thread's later offer at a path replaces
its open proposal under an id of its own, made from the same version: `files_review` on the old id answers
`replaced`, so a decision only ever takes the content its id was given. A run in a worktree reads the assets in
its computer's mount, which is read only, and leaves a new or changed asset at the same path in its staging folder
(`$PROJECT_STAGING`, `<work>/staging/<project>/<thread>/` on that computer). When its turn ends the daemon puts each
file there that changed in the computer's staging folder in the bucket,
`<workspace>/staging/<machine>/<project>/<thread>/<sha256>/<path>`, and proposes it (`POST /v1/files/{run}/staged`, a
proposal whose blob is `staged:<key>`). The SHA-256 in the name keeps each version apart, so a new version staged
while the broker takes in the one before is not removed with it. Accepted, the broker copies it into the project's folder for the computer that
holds the project, through a copy in `<workspace>/promoting/` that no computer can write, so what lands is what
hashed to the proposal's SHA-256: a staged file that changed or went is `stale`, and the staged file of a proposal
rejected, withdrawn or replaced is removed. Only the broker writes `<workspace>/assets/`. A computer's own keys read
it and write only its own staging folder, and the project side on the project's computer has the broker put an
asset, delete one, or take in a staged file (`bucket.promote`, `bucket.remove` and `bucket.unstage` over its tunnel;
`project/assets/staging.go`, `broker/pkg/bucket/writes.go`). A run removes an asset with `file_propose` and
`delete`, which names the content of its reference file on the branch's base. A text or reference file changed on the
branch outside the app is held as above, and kept, it is what the apps and the next runs see. Every 2 minutes (or
`-pull-poll`, if shorter) the project side lists the project's bucket folder, so an object the bucket's owner puts
there by hand gets a row and a reference file, one rewritten a new row version, and one removed leaves. Each pass also
moves up to 50 sealed files into git or the bucket folder with the same path and version.
Git is a project's history: it keeps no versions of its own, no Recently Deleted (a delete removes the file from the
branch and its object from the bucket) and no conflict copies (the last write wins); versions, Recently Deleted and
conflict copies from before stay until upkeep drops them and are not moved. The project side on a worker reads the
bucket with that worker's own keys and has the broker write it ([run-a-broker.md](run-a-broker.md#s3)); with no
bucket a project's binaries stay sealed blobs. A project with no repository keeps every file a sealed blob, with versions and Recently Deleted.

Artifacts ([artifacts.md](../artifacts.md#versions-and-where-they-live)) are kept by the project side too
(`project/artifacts`): the records keep the index (`artifacts`) and each version's files (`artifact_versions`), and
each file's bytes are one sealed blob of the project, `art-<sha256>`, never rewritten, so a version never changes and
an unchanged file is stored once. In a project with a repository the state writer also keeps each live version's
source at `.zeus/artifacts/<name>/`, by the same rule as the files: `artifact.yaml`, every text file under 5 MB with
no secret as it is, and a `<file>.ref.yaml` naming the SHA-256 and size of any other. A change to that folder on the
branch is held like any outside commit, and kept, it is the next version.

```mermaid
flowchart LR
  subgraph server [The broker's server]
    b[Broker]
    pg[("Postgres: users, projects, threads, runs, events, sealed credentials, schedules, audit")]
    data[("Data folder: ca.pem, the sealed blob key and setup token, the mail outbox")]
    bao[("OpenBao: connection values, the vault's key and the CA's key")]
    s3[("S3 bucket: sealed blobs, the projects' assets")]
  end
  host[("The project's computer: its records database and its own blobs")]
  git[("Git host: .zeus/ on zeus/integration")]
  b --> pg
  b --> data
  b --> bao
  b -.-> s3
  b -->|state writer, through the GitHub App| git
  b <-->|relay| host
```

Postgres, migrated with goose on start, in four sets with a version table each: `shared/db/migrations`, the set
the broker and every computer shared, frozen at 52 (`goose_db_version`); `shared/db/control`, the control side's
tables, run by the broker and by every computer's records for the mirror (`goose_control_version`); and
`shared/db/records`, a project's tables, run by a computer's records only and numbered on from 53
(`goose_records_version`); and `shared/db/broker`, run by the broker only (`goose_broker_version`), which dropped
every project table from the broker. A computer's records report the records' version (the frozen set's while
`records/` is empty), which a copy and a move compare. A new migration goes into `control/` or `records/`; `shared/sqlc.yaml` reads the frozen set and `control/`
(since one kind's `control/00002`), and names `records/` too with its first migration. Queries are in `db/queries` beside them, Go code generated by sqlc into `shared/db/gen/store`.

A computer's records have every table: `users`, `passkeys`, `recovery_codes`, `web_sessions`, `email_codes`,
`devices`, `projects`, `machines`, `setup_codes`, `threads`, `runs`, `stream_heads`, `events`, `approvals`,
`credentials`, `credential_values`, `leases`, `usage_meters`, `wakes`, `coordinator_state`, `settings`, `audit`,
`schedules`, `schedule_runs`, `conversations`, `peer_messages`, `checkpoints`, `capability_calls`, `state_changes`,
`questions`, `memory_entries`, `memory_versions`, `policy_files`, `project_files`, `project_file_versions`, `file_uploads`,
`pull_requests`, `pull_request_streams`, `artifacts`, `artifact_versions`, and the control side's `workspaces`, `project_homes`, `project_asides`,
`project_backups`, `machine_approvals` and `machine_runs`. The copies of the [agents' journals](protocol.md#journals), what
waits for the agents and what their calls came to are in
`agent_journals`, `agent_lines`, `agent_mail`, `agent_calls` and `coordinator_agents`. The broker has the same less the project tables (the list
in `project/carry`): no `projects`, `threads`, `runs`, `wakes`, `approvals`, `questions` or the
rest, and none of a project's events ([hosts.md](hosts.md#the-brokers-own-records)). The cards of computers that want
to join are its `machine_approvals`, and when each computer last ran a run its `machine_runs`.

The broker's data folder (`-data`) holds the keys and files that are not in Postgres. The first workspace's are at
its root and every other workspace has the same files under `workspaces/<id>/` ([Workspaces](broker.md#workspaces)); the
setup token of the first workspace and the mail outbox are the broker's. `broker workspace remove` deletes a
workspace's folder with its schema and its blobs in the bucket ([run-a-broker.md](run-a-broker.md#data-folder-and-backups)):

| File | What | Sensitivity |
| --- | --- | --- |
| `ca.pem`, `ca.key` | Machine CA (Ed25519, 10 years). Signs the daemon listener cert (valid 1 year), every machine cert and relay tokens. `ca.key` is not there when the keys are in OpenBao (`-bao`): one from before is deleted once OpenBao has it | `ca.key` is critical: it mints machine identities |
| `vault.key` | Only a broker before connectors P4 had it: the key that sealed credentials in Postgres. The first start moves every value into OpenBao and deletes it | Critical while it is there |
| `blobs/blob.key`, `blobs/` | Key for per-project sealing, and the sealed blobs (checkpoints, covers, project files, artifacts' files as `art-…`, the sealed project backups as `backup-<project>`). With a bucket (`-s3`) the sealed blobs are there and only the key is here. With `-bao` the key is `blob.key.sealed`, sealed by OpenBao | Critical for checkpoint and project file contents |
| `owner-setup-token` | Claims the workspace while no owner exists, and is deleted once one does. With `-bao` it is `owner-setup-token.sealed` | Critical until the owner exists |
| `mail-outbox.jsonl` | Sign-in codes, only with `BROKER_MAIL_OUTBOX=1` and no SMTP | High while codes are fresh |
| `owner-recovery` | The SHA-256 and expiry of the last `owner-link` token | Low: a hash, 10 minutes |

Connector values are not here at all, and the rest can be kept by OpenBao or a bucket instead ([run-a-broker.md](run-a-broker.md#openbao)):

- **Connector values in OpenBao** (`broker/pkg/vault`, `KV`). Every value is in OpenBao's key-value store (KV v2),
  one secret a credential under `workspaces/<workspace id>/`, written whole and read whole; Postgres keeps the
  connection's row and each value's variable and hint ([secrets.md](secrets.md#secrets-the-vault-and-leases)). The
  values a broker before sealed in `value_sealed` columns move at the first start, before
  `control/00003_values_in_openbao.sql` drops them.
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
- **The blob key and the setup token sealed by OpenBao** (`project/blob`, `OpenSealed`;
  `broker/internal/gateway/workspaces`). Each is sealed with the workspace's Transit key, the file's name as
  associated data, and kept as `<name>.sealed`; the plain file from before is sealed, opened again to check, then
  deleted. A sealed blob key is never replaced by a new one, and it opens only with `-bao`.
