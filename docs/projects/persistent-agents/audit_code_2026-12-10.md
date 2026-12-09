# Persistent agents: what the code does, 2026-12-10

The [persistent agents spec](README.md) was approved today with all 17 questions answered. Its findings H1 to H11
were taken mostly from the product pages. This audit checks the concept against the code, rule by rule, confirms or
corrects each finding, and lists what would have to change: files, tables and wire messages.

**Result.** Nothing of the agent itself is built: no lasting agent, no `.zeus/agents/`, no agent on a thread, no
requester, no permissions as data, no per-agent mailbox, no outside events. But most of the machinery it needs is
there and fits: the `.zeus/` state writer with a file-and-index pattern (memory and schedules use it), the
coordinator's wake queue (one turn at a time a project, a natural mailbox), the sessions protocol with trust labels
and loop limits, pure placement, and a run brief with a board of threads. The coordinator is the hardest part: it is
a separate runtime (its own wire messages, daemon package, tool list, brief, settings and state table), so "the
coordinator is an agent" means making the wake loop take an agent, not making the coordinator a thread. Two findings
are wrong in code: H4 (a schedule's machine is a preference, not a hard pin) and H9 in part (`review_ready` is set by
the broker when a turn leaves outputs, not said by the agent). The rename of the Settings "Agent" to "Harness"
touches 5 wire messages and 4 frame fields, 9 Go files, 8 web files, 6 Swift files and no hand-written Rust.

## How it was gathered

- Commit `5c52fe08` on `main`. The working tree had uncommitted docs only (`docs/README.md`, `docs/product/`, the
  spec README and its `prototype/`); no code was changed. The spec was read as it is in the working tree.
- A MacBook (macOS 26.4, arm64, Go 1.27.4).
- `grep` over `proto/`, `project/`, `broker/`, `shared/`, `worker/daemon/`, `apps/shared/`, `apps/pwa/`,
  `apps/apple/` and `e2e/` for the `Agent` wire types and their request names, `.zeus`, `review_ready`, `Resolve`,
  `parent_id`, `Wake`, `Envelope`, trust labels, `webhook`, `prefer`; then reading the files named below.
- `go test ./placement/ ./sessions/ ./agents/ ./chat/ ./memory/ ./threads/ ./schedules/` in `project/`: all pass.
- Not done: no end-to-end test, nothing that needs Postgres or the network, no running broker or daemon, no database
  read. The apps were read at a glance (their Settings screens and what they send), not run. Line counts for the
  rename are from `grep` and are upper bounds where noted. Anything marked "guess" was not checked in code.

## Rule by rule

| Concept rule | Built | Evidence | What changes |
| --- | --- | --- | --- |
| Two layers; the broker makes no judgments | Partly | Placement is pure (`project/placement/placement.go:66`); the coordinator is told it never picks a computer (`worker/daemon/coordinator/tools.go:49`). The broker picks the coordinator's computer by a fixed rule (`project/chat/hostmachine.go:69-118`) and decides `review_ready` itself (`project/threads/state.go:75-85`) | `review_ready` said by the agent (below). The host rule is infra and can stay |
| The repository is the core and lasting memory (`.zeus/`) | Partly | The state writer commits `.zeus/` to the integration branch (`project/state/state.go:1-3`, `:68`). Instructions, thread summaries (`project/state/threads.go:18`), memory (`project/memory/files.go:24`) and schedules (`project/schedules/files.go:18`, started at `project/side/side.go:204`) are files with rows as their index. Only for a project with a repository (`project/state/state.go:29-31`). No policy file: `projects.policy_from` (migration `00041`) is read by no Go code | Agent files reuse the same writer and pattern |
| An agent is a lasting object: name, role, needs, pin, permissions, notes, one mailbox | No | `Agent` is a harness setting (`proto/protocol/v1/common.proto:413-427`, `project/agents/agents.go:1`), kept as one JSON array in `settings` key `agents` (`agents.go:46`, `:69`) | New object, after the rename frees the name |
| Agent files under `.zeus/agents/<name>/` | No | Nothing reads or writes `agents/` under `.zeus/`. The tools exist: `state.Write`, `Read`, `List`, `Propose` (`project/state/state.go:68`, `:115`; `files.go:53`, `:88`) | A package like `project/schedules/files.go` (mirror and read-back) and an index table |
| Idle agents cost nothing; a message wakes a short mailbox turn | No (pattern built for the coordinator) | `wakes` is keyed by project (`shared/db/migrations/00001_init.sql:159-170`); `ClaimWakeOf` runs one wake a project (`shared/db/queries/coordinator.sql:12-23`); `Loop` hands them out (`project/chat/hostmachine.go:16-35`) | `wakes.agent`, one running per project and agent ([below](#the-mailbox-and-the-wake-loop)) |
| Outside events (CI, webhooks) wake an agent as untrusted input | No | No inbound webhook route in any Go module (`grep -i webhook`: only tests of outbound GitHub calls). `project/forge/poll.go:14` polls pull requests and their checks but wakes no one. No trust label for outside input | A route with its OpenAPI spec, a sender check, a new trust label, a wake to an agent |
| No cap on agents; the roster in each brief is cut to a budget | No roster; budget pattern built | The board of threads is cut at `briefNowBudget` 2000 bytes (`project/memory/brief.go:112-133`, `memory.go:33`) | Roster lines beside the board, same cut |
| The coordinator is an agent with every permission; its mailbox is the project chat | No | A separate runtime: `Coordinator` (`project/chat/coordinator.go:33`), `Wake` (`proto/protocol/v1/coordinator.proto:20`), `worker/daemon/coordinator`, its own tool list (`tools.go:40-180`), brief (`service.go:81`) and hosts (`settings.proto:120`). Its mailbox is the project chat: a chat message is a `chat.message` wake | [Below](#the-coordinator) |
| Other agents may ask you directly (Inbox) | Built for threads | `ask_user` (`worker/daemon/mcp/tools.go:19`, `project/inbox/questions.go:387`); `message_coordinator` can raise a question (`project/chat/agenttools.go:42`) | Nothing; an agent's mailbox turn needs the same tool |
| A thread is addressed to an agent, from a requester | No | `Thread` has neither (`common.proto:103-145`). Internally `threads.parent_id` (`00001_init.sql:68`) is set only by `sessions_spawn` (`project/threads/hub.go:165`); a schedule is found through `schedule_runs.thread_id`; whether you or the coordinator started a thread is only in the audit log (`project/sessions/spawn.go:92`, `project/chat/tools.go:72`) | `Thread.agent`, `Thread.requester`; columns on `threads`; a backfill from `parent_id` and `schedule_runs` |
| A thread with no agent is today's thread | Built | It is the only kind | Keep it the default |
| The agent says `review_ready`; the requester accepts (`done`) or reopens | Partly | `review_ready` is derived: a turn ended and the thread has an `output.added` event (`project/threads/state.go:75-85`). `done` only by `Resolve` from you (`ThreadAct`, `state.go:325`) or the coordinator (`project/chat/tools.go:138`); reopen the same (`state.go:108-117`). A thread that started another cannot resolve or reopen it. A script thread is done when its run ends (`project/threads/runs.go:286-289`) | A tool for the agent to say ready; resolve and reopen allowed to the requester |
| Each thread its own run, session and working copy | Built | One active run a thread (`runs_one_active`, `project/threads/place.go:26`, `:92`); a session resumes only on the same computer and harness (`place.go:117-120`); a move carries summary and checklist (`project/threads/moves.go:105-108`) | Nothing |
| Brief: the thread and its requester | Partly | Title and goal (`worker/daemon/runner/run.go:74`, `start.go:100`); no requester | Add the requester line |
| Brief: the agent's role, permissions and notes | No | Not in `RunAssigned` (`proto/protocol/v1/runs.proto:13-34`) nor in `memory_brief` | A brief section from the agent's files |
| Brief: the worker's live facts (OS, hardware, apps, labels) | No | Not in the run's brief. `Machine.description` and `labels` exist (`common.proto:200-203`), placement ignores labels, and only the coordinator reads them through `fleet` (`project/chat/tools.go:180`) | The daemon writes its own facts into the brief, or `RunAssigned` carries them |
| Brief: the roster of agents with roles | Partly | The board lists the threads a thread may see with state and latest line (`project/memory/brief.go:112-155`); no roles | Roster section |
| Placement: needs, optional pin, a pure function picks | Partly | `Needs.prefer` only ranks (`common.proto:25`, `placement.go:132-136`). A schedule's machine becomes `prefer` (`project/schedules/tick.go:165-167`): not a pin. The only hard filters by name are `Project.machines` (`project/threads/place.go:66-69`) and a harness setting's machine list (`project/agents/agents.go:143-161`) | `Needs.pin` as a filter in `placement.Place`; a schedule's machine moves to it |
| A thread's needs are its agent's needs with its own on top | No | No agent | A merge before `Place` |
| Permissions: spawn, chat, memory, merge, schedules | No (implied by two fixed tool lists) | Coordinator tools: `start_thread`, `merge_pull_request`, `resolve_thread`, `memory_write`, `memory_review`, `schedule_*` (`worker/daemon/coordinator/tools.go:49-178`). Thread tools: `sessions_*`, `memory_propose`, `ask_user`, `open_pull_request` (`worker/daemon/mcp/tools.go:11-137`). A coordinator tool is answered only from the computer running the wake (`project/chat/wakes.go:14-16`) | Tool lists chosen by the agent's permissions, checked by the broker |
| Limits: 3 deep, 8 open per starter | Built | `maxSpawnDepth`, `maxStarted` (`project/sessions/sessions.go:78-79`), checked in `spawn.go:23-34`. Only `sessions_spawn` counts: `start_thread` and your New thread have no such limit | Count per requesting agent too |
| Agents message each other in one protocol, across workers and harnesses | Partly | `sessions_*` address threads (`project/sessions/sessions.go:1-3`); `peer_messages` has `from_thread`, `to_thread` (`00003_sessions.sql:16-26`). `sessions_send` with `to: "coordinator"` already reaches a mailbox that is not a thread: it queues a wake (`project/sessions/send.go:35-41`) | Address by agent name ([below](#the-mailbox-and-the-wake-loop)) |
| A message never carries authority | Built | The broker stamps the label (`project/sessions/send.go:104`); the worker brief says peer messages are information (`worker/daemon/runner/run.go:78`); only you loosen `inbound` (`sessions.go:114-135`) | Keep; add the outside label |
| Settings "Agent" renamed "Harness" | No | [Below](#renaming-the-setting-to-harness) | Contract change |
| Notes only the agent writes; a debrief at `review_ready` | No | Closest: `memory_propose` before a turn ends (`project/memory/brief.go:98`) and the resolved thread's summary file (`project/state/threads.go:18`) | Notes under `agents/<name>/notes/` through the state writer |
| A schedule is a requester | Partly | A schedule opens a thread (`project/schedules/tick.go:163-180`), labeled; it names no agent | `Schedule.agent` |
| The coordinator states needs and never picks a computer | Built | `start_thread` takes `needs`, which may hold `prefer` (`project/chat/tools.go:66-72`) | Add `pin` with a reason |

## Renaming the setting to Harness

The wire names that mean the harness setting: `Agent` (`common.proto:415`), `AgentList`, `AgentSet`, `AgentDelete`,
`Agents` (`settings.proto:11-27`), and the frame fields `agent_list`, `agent_set`, `agent_delete` (`frames.proto:73-75`)
and the result `agents` (`frames.proto:180`). Field numbers can stay, so the binary form is unchanged, but the JSON
names change (`agentSet` becomes `harnessSet`), and the web app and the end-to-end tests send JSON names: every client
ships in the same pull request. `AgentMessage`, `AgentToolCall` and `AgentToolResult` mean the acting agent and keep
their names.

| Platform | Hand-written uses of the wire type or its request names |
| --- | --- |
| Go | 9 files, 32 lines: `project/agents/agents.go` (10), `project/side/requests.go` (8), `project/threads/place.go` (5), `project/side/side.go` (3), `broker/internal/server/convert.go` (2), `broker/internal/gateway/route.go`, `project/side/inbox.go`, `project/threads/hub.go`, `project/threads/leases.go` (1 each). Tests: 5 files, 26 lines |
| Go, beside the type | The package name `project/agents`; the `settings` key `agents` (needs a read of the old key or a migration); audit actions `agent.set`, `agent.delete`; policy rule notes "agent: tests and linters" (`agents.go:128-135`) |
| Rust | None hand-written: `apps/shared` uses only the generated types. `Item::Agent` in `client-core` is the chat's agent message, not this |
| Web | 8 files, 33 lines with tests: `features/settings/agents/` (`Agents.tsx`, `AddAgentSheet.tsx`, `AgentDetail.tsx`, `CoordinatorDetail.tsx`), `features/settings/SettingsList.tsx`, `components/credentials/ScopeFields.tsx`; 6 test files. The word "Agent" or "Agents" is on 61 lines in 28 files (upper bound: some mean harnesses on a machine, some the acting agent) |
| Swift | 6 files, 8 lines: `Features/Agents/AgentsScreen.swift` (`typealias Agent = Protocol_V1_Agent`), `AddAgentSheet.swift`, `Features/SignIn/Harnesses.swift`, `Features/Credentials/CredentialWords.swift`, `App/Nav.swift`, `App/Mac/MacMachines.swift`. The word is on 64 lines in 28 files (upper bound, as on the web) |
| End-to-end | `e2e/apple`: 3 files (`Tests/Stack.swift`, `Tests/AgentSignInTests.swift`, `mac_pictures.py`) send `agentSet` or `agentList` |
| Docs | "Settings > Agents" on 8 lines in 4 pages; `overview.md:37` and `interaction-contract.md:29` define "Agent" as the setting |

Other wire comments use "agent" for a harness and would read wrong after the rename (guess at the full list):
`Machine.host_blocker` `no_agent`, `logins.proto` `agents` (fields 8), `Settings.agent_mode`, `RuleInfo.harness`
("empty = any agent").

## The coordinator

```mermaid
flowchart LR
  subgraph proj [Project side]
    chat[project/chat: wakes, coordTool]
    hub[project/threads: Hub, place, runs]
    sess[project/sessions]
  end
  subgraph daemon [Daemon]
    coord[worker/daemon/coordinator: host harness, own tools, no files]
    runner[worker/daemon/runner: run, mcp tools, working copy]
  end
  chat -->|Wake, one a project| coord
  coord -->|CoordToolCall| chat
  hub -->|RunAssigned| runner
  runner -->|AgentToolCall| sess
  sess -->|to: coordinator queues a wake| chat
```

Today it is its own kind of thing, end to end:

- **Wire.** `Wake`, `WakeDone`, `CoordToolCall`, `CoordEvents` (`coordinator.proto`) against `RunAssigned` and
  `AgentToolCall` for threads.
- **Queue and state.** `wakes` and `coordinator_state` (host index, host session, switched until), both keyed by
  project. A new host session gets a context pack: instructions, memory, threads, Inbox, the last 50 chat messages
  (`project/chat/coordinator.go:204-247`).
- **Where it runs.** `projects.coordinator_machine`, taken by a fixed rule (`hostmachine.go:69-118`), and the same
  computer holds the project's records. It does not go through placement.
- **Harness.** `Settings.coordinator_hosts`, an ordered list with fail-over on a limit (`coordinator.go:174-202`),
  not the harness setting threads use.
- **Tools and limits.** About 35 tools of its own; the host's own tools off (`service.go:186`); 5 reads and 3 minutes
  for a chat wake, 5 minutes for others (`coordinator.go:108-116`).
- **Brief.** A fixed text in the daemon (`worker/daemon/coordinator/service.go:81`).

How hard "the coordinator is an agent" is: the model change is small, the code change is mostly a rename of keys.
The coordinator does not need to become a thread; the concept already says work never happens in a mailbox turn.
What makes it an agent is that the wake loop learns an agent name, the brief comes from
`.zeus/agents/coordinator/agent.md`, and the tool list comes from its permissions. Its runtime, host list, fail-over
and turn limits can stay as they are and serve every agent's mailbox turns. The risky part is the records host: today
"the coordinator's computer" and "the computer that holds the project" are one setting, and many places read
`coordinator_machine` and `coordinator_state` (`Project.coordinator_*` fields 21 to 25). Those keep their meaning: the
project's host. Only the session column must move to a per-agent table.

## The mailbox and the wake loop

The wake loop generalizes with little change:

1. `wakes` gains `agent text NOT NULL DEFAULT 'coordinator'`. `WaitingProjects` and `ClaimWakeOf` group by
   `(project_id, agent)` instead of `project_id`, so each agent has one running turn and agents of one project run
   side by side.
2. `coordinator_state` becomes per agent: `(project_id, agent)` as the key, holding the host session.
3. `Wake` (`coordinator.proto:20`) gains `agent`, and the daemon's coordinator service picks the brief and tool list by
   it. The broker's tool check (`coordTool`) gains a permission check by the wake's agent.
4. `sessions_send` and `sessions_spawn` take `agent: <name>` beside a thread id. `send.go:35-41` already sends
   `to: "coordinator"` to the wake queue: the same branch, for any agent name, is the `notify` and `ask` path for an
   idle agent. `ask` needs a reply path from a mailbox turn back to the asker (today `ask` waits on a reply
   `peer_message` between threads; guess: a `reply` tool in the mailbox turn writing the same row works).
   `peer_messages.to_thread` needs a `to_agent` beside it.
5. Your chat with an agent other than the coordinator needs a stream of its own: today there is one
   `chat:<project>` (`eventlog.ChatStream`). A `chat:<project>:<agent>` stream reuses the chat code, guess.

## The brief

A thread run's system prompt is built on the worker (`worker/daemon/runner/start.go:100-125`): the worker brief with
title and goal (`run.go:74`), the project instructions, then `memory_brief` fetched from the broker
(`project/chat/agenttools.go:67`), which is project memory plus a board of the threads the run may see, with state and
latest line (`project/memory/brief.go:15`, `:112-155`), then connections, project files and the desktop. The
coordinator's context pack is built in `project/chat/coordinator.go:204-247`.

Of the four parts the concept wants, the thread (without its requester) is there, and the board is there without
roles. The agent part and the worker's facts are not. The worker's facts are cheapest on the daemon, which knows its
OS, hardware and apps already; its description and labels are on the broker (`broker/pkg/fleet/describe.go`) and
would travel in `RunAssigned`. The brief is written once at run start, so a resumed session sees an old board
(guess, from the code path: nothing refreshes the system prompt between turns).

The worker brief assumes a checklist: "post_progress with a short checklist when you start" (`run.go:75`), and the
card shows "2 of 5" from it (`Thread.plan_now`, `plan_total`). It does not conflict with an agent, but a mailbox turn
should not get that line.

## Findings H1 to H11 against the code

| # | In code |
| --- | --- |
| H1 | Confirmed. `Agent` is the harness setting; `Thread` has no role |
| H2 | Confirmed, and one more: `sessions_send` already accepts `to: "coordinator"` (`send.go:35`) |
| H3 | Confirmed, with a limit: the limits count only threads started by `sessions_spawn`; the coordinator's `start_thread` and your New thread are not counted |
| H4 | Partly wrong. There is no hard pin, for schedules either: a schedule's machine is `needs.prefer` (`project/schedules/tick.go:165-167`), a rank. The hard filters by name are `Project.machines` and a harness setting's machine list |
| H5 | Confirmed in code, with limits: only for a project with a repository; the rows stay the index the brief reads after a sync; workspace memory is copied into each project (`project/memory/files.go:142-152`) |
| H6 | Confirmed: the board is in `memory_brief`, filtered by session visibility |
| H7 | Confirmed (`place.go:117-120`, `moves.go:105-108`) |
| H8 | Confirmed (`ClaimWakeOf`, `service.go:186`) |
| H9 | Partly wrong. The states are right, but `review_ready` is set by the broker when a turn ends with outputs, and only you or the coordinator resolve |
| H10, H11 | Not code: from research |

## Docs that disagree with the code

- `docs/engineering/gaps.md:70`, `docs/product/architecture.md:256` and `docs/product/machines.md:181` say memory,
  schedules and policy are still rows. In code memory and schedules are files in `.zeus/` with rows as their index
  (`project/memory/files.go:24`, `project/schedules/files.go:18`); `gaps.md:71` says memory is built. The policy file
  is not built.
- `docs/product/threads.md:286` says a schedule runs on "a pinned `machine`"; in code it is a preference
  (`threads.md:175` says so correctly).
- `docs/product/security.md:496` lists the trust labels `human`, `coordinator`, `peer`, `system`; the wake envelopes
  also use `principal` and `relay` (`project/side/settings.go:27`, callers in `project/sessions/spawn.go` and
  `project/threads/runs.go`).
- The coordinator's `memory_write` still offers `env` (`worker/daemon/coordinator/tools.go:123`), removed from the
  wire in v1.56. Not a product page, but the coordinator reads it.
- The comment on `Thread` (`common.proto:102`) says it is "started by the coordinator"; you, threads and schedules
  start threads too (`docs/product/threads.md` is right).

## What this means for the plan

1. **Docs to match the code** (the five items above). Lanes: docs.
2. **Rename the harness setting** to `Harness`, `HarnessList`, `HarnessSet`, `HarnessDelete`, `Harnesses`, keeping
   field numbers; `project/agents` to `project/harnesses`; read the old `settings` key once. Frees the name `Agent`.
   Lanes: proto, shared, project, broker, pwa, apple, e2e (apple), docs.
3. **A hard pin.** `Needs.pin` (a machine name) as a filter in `placement.Place`, a schedule's machine moved from
   `prefer` to it, `start_thread` taking `pin` and a reason; a property test that a pinned thread never runs elsewhere.
   Lanes: proto, project (placement, schedules, chat), worker/daemon (coordinator tool schema), docs.
4. **A thread's requester.** `Thread.requester` (you, the coordinator, a thread, a schedule, later an agent or an
   outside event); columns on `threads`, backfilled from `parent_id` and `schedule_runs`; requester in the brief.
   Lanes: proto, shared/db, project, worker/daemon (runner), apps (Details).
5. **Ready and accept.** A thread tool to say ready (with outputs or not); `IdleState` stops inferring it; the
   requester may resolve or reopen (a `sessions_*` call for a thread requester). Lanes: project (threads, sessions),
   worker/daemon (mcp), proto (if a new event), docs.
6. **The worker's facts in the brief.** Lanes: worker/daemon (runner), proto (`RunAssigned`, for description and
   labels), project.
7. **The agent object.** `.zeus/agents/<name>/agent.md` read and written through `project/state`, mirrored to an
   index table like schedules; a new `Agent` wire record; `Thread.agent`; the agent's needs merged under the
   thread's; role and notes in the brief; the roster beside the board. Lanes: proto, shared/db, project (new
   package, placement call site, memory brief), worker/daemon, docs.
8. **Permissions.** Tool lists by permission for mailbox turns and runs; the broker checks the permission, not the
   caller's kind; spawn limits counted per requesting agent too. Lanes: project (chat, sessions), worker/daemon
   (coordinator, mcp), docs.
9. **Mailboxes.** `wakes.agent`, per-agent host session, `Wake.agent`, `sessions_send` and `sessions_spawn` by agent
   name, `peer_messages.to_agent`; the coordinator becomes the agent named `coordinator` with every permission.
   Lanes: proto, shared/db, project (chat, sessions), worker/daemon (coordinator), e2e (go).
10. **Notes and the debrief.** Written by the agent's last turn at ready, under `agents/<name>/notes/`. Lanes:
    project (state, threads), worker/daemon.
11. **Outside events.** First the one with no public endpoint: a failed check found by `project/forge/poll.go` sent
    to an agent's mailbox with a new trust label; then an inbound webhook route with its OpenAPI spec and a sender
    check. Lanes: project (forge, chat), broker (gateway), proto (openapi), docs (security).
12. **Agents in the apps**, after the prototype: members of a project, each with its chat and threads. Lanes:
    apps/shared (client-core), pwa, apple, e2e (web, apple).
