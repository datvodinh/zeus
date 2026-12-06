# Git as the source of truth: what the code does, 2026-12-06

[ADR 0009](../engineering/adr/0009-git-is-the-source-of-truth.md) was accepted today and says of itself that it is
not built. This audit checks the code against each of its rules, to see whether the list in
[gaps.md](../engineering/gaps.md#git-as-the-source-of-truth-adr-0009-2026-12-06) is right and complete.

**Result.** None of the ADR's four decisions is built. Every row in the gaps list was confirmed in code. Six
differences are not in the list ([below](#not-in-the-gaps-list)). Nothing merged since the ADR moves further from
it: the one migration of the day adds a column to a sign-in table.

## How it was gathered

- Commit `8d6cbcc1` on `main`, with 32 uncommitted files in the working tree (web navigation work and the editor
  frame fix; none of them touch where state is stored).
- A MacBook (macOS 26.4, arm64, Go 1.27.3) running a broker and one daemon built from that tree, reset the same day:
  one workspace, one worker, one project (`thinkmay`), no threads yet.
- The project's records database on the worker (the daemon's own PostgreSQL 17.12, schema 30), read with `psql`:
  `pg_tables`, `information_schema.columns`, row counts.
- `grep` over `services/`, `crates/`, `packages/`, `apps/`, `proto/`, `contract/` and `tools/` for `.zeus`, for the
  git commands the services run, for the agent tool names, and for an integration branch.
- Tables were sorted into the ADR's stores by name and columns. No table's every reader was traced.

## Rule by rule

| ADR rule | Built | Evidence |
| --- | --- | --- |
| 1. One repository a project, required | No | `projects.repos` is an array and may be empty. The live project has `repos = {}`. With no repository a run gets a plain folder (`runner/start.go`, `if !hasRepo`) |
| 1. One S3 folder a project | No | Project files are rows in `project_files` that point at sealed blobs. The broker's `-s3` moves only the blobs the broker holds, under a workspace prefix, not a project's |
| 2. Durable agentic state in `.zeus/` | No | The string `.zeus` is in no service, crate, package, proto or contract file (only in two app bundle ids). Nothing writes project state into a repository |
| 2. Memory is files, a project's only | No | `memory_entries`, `memory_versions`. `memory/` in the project folder is rendered from them and refuses writes (`files/store.go`, `generatedPath`). Workspace memory exists (`memory.go`, scope `workspace`) |
| 2. Schedules, policy, instructions, thread summaries in git | No | `schedules.body` (jsonb), `settings` (key, jsonb value), `projects.instructions`, `threads.goal` and `threads.latest` |
| 2. Project files are the repository | No | A synced folder with its own versions (`project_file_versions`), `.trash/` and conflict copies (`project_files.conflict_of`) |
| 2. Pushed to your git host, scanner on every commit | No | The services push only through the approved `push_branch` tool. The secret scanner runs on checkpoints only |
| 2. Postgres holds no durable agentic state | No | The records database has 42 tables in one schema: sign-in, machines, streams and all agentic state together |
| 3. Secrets are connectors, values in OpenBao | No | `credentials` has one `value_sealed` a row, a `kind` and a `hint`, no group and no description. This broker runs without `-bao` |
| 4. Results travel as pull requests | No | `report_output` is an agent tool and copies a file into `outputs/`. `open_pull_request` exists beside it |
| 4. The coordinator integrates | No | No file in the code names an integration branch. `pr.merge` is served only as an app request (`project/side/git.go`) |

## Where each kind of state is today

The 42 tables of the records database, sorted by the store the ADR gives them.

| The ADR's store | Tables today |
| --- | --- |
| Git (`.zeus/`) | `memory_entries`, `memory_versions`, `schedules`, the policy and network keys of `settings`, `projects.instructions`, `projects.memory`, the title, goal and summary columns of `threads`, `project_files`, `project_file_versions`, `file_uploads` |
| S3 | The blobs `project_files` and `checkpoints` point at (sealed, on the worker's disk for this project) |
| Postgres, live streams | `events`, `stream_heads`, `conversations`, `peer_messages`, `approvals`, `questions`, `wakes`, `coordinator_state`, `project_asides`, `schedule_runs`, `runs`, `checkpoints`, `capability_calls`, `pull_requests`, `pull_request_streams`, `audit`, `usage_meters`, the rest of `threads` |
| Postgres, system state | `users`, `passkeys`, `web_sessions`, `email_codes`, `recovery_codes`, `devices`, `setup_codes`, `workspaces`, `machines`, `leases`, `shared_logins`, `project_homes`, `project_backups`, `records_meta`, `projects` (name, look, placement) |
| The vault | `credentials.value_sealed` |

## Not in the gaps list

1. **Work in flight is not in git on your host.** A thread's branch (`thread/<id>`) is a worktree of a checkout on
   the worker. When the thread moves, its work travels as a sealed checkpoint: a git bundle, or a tar of files when
   the thread has no repository (`daemon/checkpoint`). The git host sees a thread's work only after an approved
   push. The ADR calls git the source of truth for a project's work.
2. **A repository is a folder on a worker, not a repository on a git host.** The daemon's `-repo name=path` names a
   local checkout, and a project lists such names. Nothing requires an origin.
3. **Agents reach state through one tool a table.** Nine memory tools (`memory_write`, `memory_search`,
   `memory_supersede` and others) and six schedule tools. The ADR's aim is that an agent needs no special tool.
4. **The state is JSON.** `schedules.body`, `projects.memory`, `threads.needs`, `threads.changes` and
   `settings.value` are jsonb. The ADR asks for Markdown or YAML, so a move to `.zeus/` needs a format for each,
   not a dump.
5. **The standby's copy and the sealed backup carry everything.** Both copy the whole records database. Under the
   ADR they cover the live streams only.
6. **`tools/rename` does not know the folder.** The ADR names `.zeus/` after `product.json`; no code reads that
   name yet, so there is nothing for the rename to find.

## What is already close

- A thread's posts are already notices: 280 characters, milestones only.
- A git thread already works on its own branch in a worktree, and `open_pull_request` and `push_branch` exist.
- The secret scanner exists and already keeps secrets out of checkpoint commits.
- The broker's own Postgres is nearly system state only: with `-records-on-host` a project's records are on its
  computer.
- OpenBao (Transit) and an S3 bucket are wired into the broker as options.

## The live project

`thinkmay` has no repository, so it cannot hold a `.zeus/` folder. The ADR's consequence applies to it: it has to
be given a repository before it can move.
