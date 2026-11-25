# Zeus interaction contract v1.15

Single source of truth for the architecture page and the UI (iPhone + Mac).
Merged from the architecture draft and the UI draft (ui-draft.md), 2026-11-23.
Change it only by agreeing in both threads.

Model: Zeus works like Claude Projects. You talk to one coordinator per project.
The coordinator starts threads and decides which computer and agent run them. You never pick a machine.

## 0. Don't overfit to Claude Projects (Dat, 2026-11-23)
The coordinator-led model is the core, but Zeus takes the best of several products and fixes their gaps:
- Claude Projects: coordinator, threads, relays. Fix: no manual Remote Control per machine. Pair once, and every machine is always available.
- Claude Duet: messages you first (morning brief, then only what needs you), runs while your devices are off, shows the exact action before send/pay/sign/delete, some actions blocked even when approved. Fix: you can watch every computer live and take over; many threads in parallel.
- Grok Bot: bot-to-bot messages, group chats, @mentions. Fix: a fresh sandbox per task, not one shared computer.

## 1. Objects

| Object | Scope | What it is | Where the user sees it |
|---|---|---|---|
| Workspace | top | Your account: projects, pools, one Inbox | App shell |
| Project | workspace | Goal, instructions, memory, files, repos, allowed environments and computers | Sidebar (Mac), Projects tab (iPhone) |
| Coordinator chat | one per project | You and the coordinator. The only place work starts | Project's main view |
| Thread | project | One unit of work: title, state, checklist, messages, outputs. Started by the coordinator | Thread cards in chat, Threads list, thread view |
| Sub-thread | thread | Helper work a thread or the coordinator fans out, often on another computer. Reports back to its parent | Inside the parent thread, and as a child card |
| Run | thread | One agent execution on one computer. A thread has one active run at a time | Thread Details only ("Running on mac-mini") |
| Computer | workspace pool | A paired machine (computer worker or code worker) | Settings > Machines (with add/pair flow), thread Details |
| Capability node | workspace pool | A machine that only answers typed commands (e.g. prod DB) | Settings > Machines, with a "node" badge |
| Agent | workspace pool | A harness + model config: Claude Code, Codex, OpenCode, computer-use. Config only | Settings > Agents. Harness names never appear in chat or threads (Details only) |
| Credentials | workspace pool, scoped per environment | Secrets and logins per env (names only shown) | Settings > Credentials (environments) |
| Output | thread | File, artifact, PR, screenshot, link | Output chips on messages, thread header |
| Approval | workspace Inbox | A permission request from any run | Approved only in the Inbox (one across all projects, each item labeled with its project). Chat and thread show a read-only card linking to it |
| Question / decision | thread | Something a thread needs you to answer or choose | Relayed as a coordinator chat message; also visible in the thread |
| Live screen | run | Video of a computer run, with Take over | Thread card, thread view, full screen |

Hidden from users unless they open Details: session ids, seq, sandbox ids, tokens, raw events.

## 2. States (one enum everywhere)

Thread: `working` · `needs_you` · `review_ready` · `done` · `failed` · `paused` (reason `user`: you paused it, Resume carries the last summary; or `no_computer`: card says why and how to fix)
Run (Details only): `queued` · `starting` · `running` · `handing_off` · `finished` · `failed`

## 3. Coordinator behaviors

1. Acknowledges every message right away. Answers small questions itself.
2. For real work: plans, starts one or more threads, picks computer and agent, posts a thread card per thread.
3. Fans out sub-threads across computers when the work needs it (e.g. code on Linux, Safari test on a Mac, prod query via a node).
4. Relays questions as chat messages; your answer in chat goes to the thread. You may also answer in the thread directly.
5. Approvals: posts only a one-line pointer in chat ("Reconcile invoices needs approval: run a prod query"). Approving happens only in the Approvals inbox.
6. On finish/failure: one short summary with output chips and a link to the thread.
7. On computer offline or move: one note in plain words ("moved to another computer"); the computer name is in thread Details.
8. Never approves anything, holds no secrets, runs no long work itself.
9. Proactive: the broker posts a daily brief (event `brief.posted`); the coordinator and otherwise messages you only when something needs you. Frequency and topics are set in project settings.
10. Approval items show the exact action (command, recipient, amount). Policy can mark actions as always blocked, even when approved.

## 4. Placement

The coordinator states needs; the broker's placement engine picks the computer and agent.

```
needs = { kind: computer|code|capability, os?: macos|linux|windows, apps?: [safari],
          env: dev|staging|prod, repo?: org/web, secrets?: [...], prefer?: [computer] }
```

- Filter: online, allowed for the project and env, OS/apps match, holds the env's credentials.
- Rank: your preference > repo already present > idle > lowest cost.
- Your preference comes from project settings (allowed/preferred computers) or an optional @mention of a computer in a chat message. It is a constraint, never a required picker.
- Nothing fits: thread goes `paused` with the reason and the fix ("Pair a Mac to run Safari tests").
- Moving: a thread can move to another computer between runs (computer offline, or a better one frees up). The run checkpoints (branch pushed, checklist and summary carried over) and a new run continues. No live migration of a running sandbox. Shown as "Moved from linux-02 to mac-mini".
- Thread history and state live in the broker, never on a computer, so moves lose nothing.

## 5. Events → surfaces

| Event | Where it shows |
|---|---|
| `thread.started` | Card in chat and in Threads: title, state, latest line, needs-you badge, live screen. No machine or harness name |
| `thread.state` | Card state, Threads list, sidebar badge |
| `run.placed` / `run.moved` | Thread Details updates; coordinator note in chat for moves |
| `plan` | Checklist pinned in the thread; current step on the card |
| `agent_message`, `thought`, `tool_call` | Thread view (tool calls collapsed, expand for diff/terminal) |
| `screen.*`, `cu_step` | Live thumbnail on card, live screen in thread, full screen with Take over |
| `approval.requested` | Inbox badge and row (with project label); read-only card linking to the Inbox in chat and in the thread |
| `approval.resolved` | Inbox row clears; thread continues |
| `question` | Coordinator chat message (and in the thread) |
| `thread.idle` | Turn ended: card stops its spinner (`Thread.active` false), state stays working or review_ready; coordinator reports it and resolves once the goal is met |
| `thread.failed` | Coordinator summary with output chips (`thread.done` is for script runs only) |
| `output.added` | Chips on the message and thread header |
| `subthread.started` | Child card inside the parent thread |
| `peer_message` | Thread view, labeled "from <thread> (peer)" |
| `brief.posted` | Chat message from the broker plus push; summary of threads, needs-you items, outputs |
| `computer.joined` / `computer.offline` | Settings > Machines; coordinator can use a new computer right away |

Seq is per stream. Stream names: `chat:<project>`, `thread:<id>`, `schedules:<project>`. Clients subscribe with a cursor per stream. UI state = each stream's events folded in `seq` order, merged by `id` (architecture page, "Live session view").

## 6. Screens

iPhone: tabs Projects, Inbox, Library, Search. Settings is a plain list (Machines, Agents, Credentials, environments) behind the avatar; no Notifications tab. A project opens to its coordinator chat; Threads from the toolbar. Thread detail: conversation, checklist, collapsed tools/diffs, live computer, take over, sub-threads, composer, Details.

Mac: sidebar of projects (Chat, Threads, Library under each), then one Inbox entry for the whole workspace, then Machines (with add/pair flow), Agents, Credentials. A project opens to its chat; opening a thread swaps the main view; the inspector shows running thread cards with live screens.

Removed: New Thread with computer/agent pickers; placement labels on cards. Added: New Project, project chat, Inbox, thread Details.
Onboarding: sign in, connect AI, pair a computer, then the first project's chat.
"Connect AI" is subscription first (section 9); adding an API key is an optional "fallback" step that can be skipped.

## 9. Model logins (Dat, 2026-11-23: subscription default, API key fallback)
- Claude: onboarding runs `claude setup-token` once (on the first paired machine, or the user pastes the token). Shown in Settings > Agents as "Claude subscription · expires <date>". Reminder 14 days before expiry.
- Computer workers run Claude Code driving the sandbox, so they use the Claude subscription too.
- Codex: no long-lived token. When a machine joins, the daemon starts a device login; the Inbox shows "Sign in to ChatGPT on <machine>: code ABCD-EFGH" with an Open button. One per machine, done once.
- OpenCode and unverified harnesses: API key only.
- Usage: one meter per subscription in Settings > Agents and in the daily brief. On a limit, runs switch to the API key (if set, under the daily cap, default $20) or wait for the reset. The thread shows one quiet line ("Using API key until 16:40" or "Waiting for limit reset at 16:40"). Not an approval.
- Events: `usage.updated`, `usage.limit`, `login.required` (Inbox item), `login.expiring`.
- Harnesses (v1.4): Claude Code, Codex, OpenCode, Gemini CLI, Grok Build are first-class. Settings > Agents lists each with its login kind: token (Claude), device code per machine (Codex, Grok, OpenCode's ChatGPT or SuperGrok login), API key (Gemini CLI default, any fallback).
- `login.required` covers all device-code logins with the harness name in the item ("Sign in to Grok on linux-02: code …").
- Gemini: no Google sign-in (Google AI Pro/Ultra no longer work in Gemini CLI since June 2026); Gemini CLI is API key or Code Assist Standard/Enterprise.

## 10. Coordinator host (Dat, 2026-11-23: harness-agnostic)
- The coordinator is a Zeus service (wake loop, state, memory, `coordinator` MCP tools). Any supported harness hosts its reasoning: Claude Code, Codex, OpenCode, Gemini CLI, Grok Build.
- Settings > Agents > Coordinator: an ordered host list (harness + model + which login), "switch on limit/error", "switch back after reset". Default: first connected subscription.
- On a switch the chat shows one quiet line ("Coordinator on Codex until 4:40 PM"). Event `coordinator.host_changed`.
- The coordinator still starts threads on any harness; `start_thread` may name one, otherwise placement picks.
- Switching rule (Dat, 2026-11-23): the coordinator may switch provider/harness (failover above). A thread's harness and provider are fixed at start; only its model can change, within the same provider, by the user or the coordinator (`set_thread_model`). Applies from the next turn; shown as one quiet line ("Model: Sonnet from now on"). Event `thread.model_changed`.
- Thread view: a model control in the thread header (or Details) listing only that provider's models. No provider picker on a running thread.
- Limits on a thread: fall back only to the same provider's API key, otherwise wait for the reset. Placement moves keep the harness.

## 11. Schedules (Dat, 2026-11-23: scheduler is core)
- Naming: "Scheduler" = timed runs. Picking a machine is "placement" (was called scheduler before).
- Schedule = trigger (cron + time zone, every N, or once at a time) + action (agent: goal, optional harness; or script: file in repo/project files, sandbox or host runtime, timeout) + where (needs or a pinned machine) + grant (secrets, egress, commands) + policy (overlap, catch-up, retries, notify).
- Created by you (in the app or by asking in chat) or by the coordinator. A coordinator-created schedule, any prod schedule, and any widened grant are Inbox items showing the exact trigger, action and grant; inactive until approved. Only you can delete.
- Navigation: iPhone project view has a Threads | Schedules segment; Mac sidebar under each project: Chat, Threads, Schedules, Library.
- Screens: Schedules per project (list: name, next run in your time zone, last result, on/off). Schedule detail: trigger in words ("Every day at 2:00 AM"), action, where, grant, policy, run history. Run detail: log (terminal) or link to its thread. Run now, pause.
- Results: agent runs open a thread with a "Scheduled · daily 8 AM" label. Script runs live in the schedule's history. Notify: on failure (default), always, never, or digest (in the daily brief). Failures: one coordinator line with the log.
- Unattended runs never auto-approve: anything outside the grant becomes an Inbox item; the run waits until its timeout, then fails.
- Events: `schedule.created`, `schedule.approval_required`, `schedule.updated`, `schedule.paused`, `schedule.deleted`, `schedule.fired`, `schedule.run_started`, `schedule.run_finished`, `schedule.run_failed`, `schedule.run_timed_out`, `schedule.missed`.
- Coordinator tools: `schedule_create`, `schedule_list`, `schedule_runs`, `schedule_run_now`, `schedule_pause`, `schedule_update`; `schedule_delete` is the user's only.

## 12. P1 as built (implementation thread, 2026-11-23)
- Sign-in: GitHub, Apple or email first; passkey second factor. Passkey step-up for production approvals, valid 2 minutes per session. An owner's first passkey issues 8 recovery codes.
- Pairing a production computer is a production approval (needs step-up). Install: `curl -fsSL …/install.sh | sh -s -- <code>` or `irm …/install.ps1 | iex`, served with the daemon downloads.
- Environment default modes in Settings: `ask_risky`, `ask_installs`, `ask_every`; prod is always `ask_every`.
- Credentials set to "ask each time" raise `secret` approvals; never always-allowable.
- P3 decisions (2026-11-23): a session card is a thread (id = thread id; capability nodes keep n_ ids); status from thread state (needs_you→blocked, paused→idle with reason). Every send mode wakes an idle session; notify = no reply, next turn boundary; ask = reply expected (wait_s ≤300, else `pending` and a later reply_to message); steer = into the active turn (Claude Code: interrupt + resume), only coordinator, parent or you. Inbound hold: env default (prod hold), per-thread override in Details, only you loosen; Inbox card Allow / Allow this conversation / Deny. Visibility tree | env (default) | project. sessions_wait returns at once; the broker wakes the thread with the first result or a timeout notice.
- Session protocol (built, ad19589): `ThreadSetInbound{thread, inbound: accept|ask|refuse|""}`; `Thread.inbound`, `Settings.env_inbound`; Approval `from_thread`, `from_title`, action `peer_message`; `ApprovalResolve.scope` adds `conversation` (sets conversations.allowed); `Project.session_visibility` tree|env|project; PeerMessage `id, mode, reply_to, to_thread, to_title`; `RunInput.steer`. Inbound value is `ask` (was "hold"). Peer cards skip the prod passkey. Coordinator can only tighten inbound (no tool yet).
- Finished vs idle (built): a turn ending makes the thread idle; wire state stays working or review_ready, and `Thread.active` (19, DB `threads.in_turn`) is true only during a turn (spinner only then). `done` = resolved only (coordinator `resolve_thread` or `ThreadAct resolve`), which closes the process; `ThreadAct reopen` / `reopen_thread` return a resolved or failed thread to idle, and a message from you or the coordinator reopens it implicitly. Finished = resolved or failed: peer messages are stored and shown (send result `stored`). An idle thread with a closed process is woken by a new run resuming with "Earlier in this thread: <summary>". sessions_wait and parent notices fire at turn end; resolving notifies waiters only. Subscription slots count only threads in a turn. Steer: coordinator (`message_thread steer:true`), you (`ThreadSend.steer`, API for now), peers only for their own children.
- Stop and Retry (built): `ThreadAct stop` interrupts the running turn and keeps the session (TurnEnd reason `interrupted`, shown as "Stopped · 10:42"); it is refused between turns. `ThreadAct retry` places a failed thread again with "Continue where you stopped" and the last run's summary; it is refused unless the thread failed.
- Moves (building): at each turn end the daemon uploads a git bundle (branch + uncommitted tracked and non-ignored files, never ignored files or scanner hits), encrypted with the project key, max ~200 MB (over that: Inbox card to push a work branch); latest 3 kept, deleted 7 days after resolve. The new machine restores it, with checklist and summary in the resume prompt; a failed restore starts from origin's base branch with a note. No push to origin.
- Live screen (built): app sends `ScreenWatch{on}`; if LiveKit is configured the broker answers `ScreenLive{url, token, room}` with a subscribe-only token for room `screen-<run>`, and the computer publishes a VP8 screen-share track. If room or video is not up within 10 s, the app re-sends `ScreenWatch{on, frames:true}` and gets JPEG `ScreenFrame`s over the socket; the daemon also falls back to frames when it cannot reach LiveKit. Take over and input stay on the broker socket. Web does this now; Apple clients use the LiveKit Swift SDK the same way.
- Coordinator model login is leased from the vault per wake, like workers.
- Threads: Pause / Resume (resume carries the last summary).
- Schedule run states add `timed_out` (exit 124 at the time limit).
- Dropped: Settings Notifications tab.
- P2 decisions (2026-11-23): PRs via an `open_pull_request` agent tool run by the broker (no GH_TOKEN to agents). Egress to an unlisted host holds up to 2 min for an Inbox network card ("allow once" / "allow this host for <env>"), refused at once for unattended runs. A Claude Code thread at its subscription limit keeps Claude Code and switches only its login to the API key. Schedule events stream on `schedules:<project>`.
- Script sandbox (built): scheduled scripts run in bubblewrap (no network namespace, read-only file system, home and daemon state hidden, run folder writable); the only way out is the egress proxy over a bound unix socket. `Schedule.runtime` is `sandbox`, `host` or empty; empty prefers sandbox and falls back to host only on a computer with `host_scripts` on (a per-computer setting; the daemon reports `Machine.sandbox`). If nothing fits, the run waits: "No computer can run this script in a sandbox" / "No computer allows scripts outside a sandbox". Switching a schedule to `host` counts as a widened grant and needs Inbox approval.

## 7. Resolved questions

1. Thread hopping: a thread moves between runs at a checkpoint; parallel work on other computers is a sub-thread.
2. Coordinator scope: one per project.
3. Talking to a thread directly: allowed, optional. Work still only starts in project chat.
4. Approvals: Inbox only (workspace-wide, project label per item), never approved in chat or thread. Decisions and questions can be answered inline in chat or thread.
5. Machine and harness names: never on cards, chat or thread body; only in thread Details and Settings.

## 8. Change log
- v1.0: merge of the architecture and UI drafts.
- v1.1: UI review applied (Inbox-only approvals with project label, Settings for Machines/Agents/Credentials, iPhone and Mac navigation, cards without machine names). Agreed by both threads.
- v1.2: section 0 (don't overfit; lessons from Claude Duet and Grok Bot), coordinator behaviors 9 and 10, `brief.posted` event.
- v1.3: section 9, subscription-first model logins with API key fallback; onboarding "Connect AI" updated; login and usage events.
- v1.4: OpenCode, Gemini CLI, Grok Build first-class; login kinds per harness.
- v1.5: harness list limited to the five Dat asked for.
- v1.6: section 10, harness-agnostic coordinator with host failover.
- v1.7: section 11 schedules (agent and script runs, approvals, events); placement renamed from scheduler.
- v1.8: coordinator switches provider; threads switch model only (same provider); `set_thread_model`, `thread.model_changed`.
- v1.9: aligned with P1 as built (section 12): per-stream seq and cursors, screen.frame in P1, vault-leased coordinator login, passkey step-up, env modes, secret approvals, pause/resume, timed_out, broker-posted brief, Search tab, no Notifications tab.
- v1.10: stream names as built (`chat:<project>`, `thread:<id>`, `schedules:<project>`); `schedule.deleted` event.
- v1.11: script sandbox as built (runtime sandbox/host/empty, per-computer host_scripts, waiting reasons, host switch needs approval).
- v1.12: live screen via LiveKit as built (ScreenWatch/ScreenLive, 10 s fallback to JPEG frames, input on the socket).
- v1.13: P3 session-protocol decisions (cards = threads, send modes, inbound hold override, sessions_wait).
- v1.14: session protocol wire as built; hold renamed ask; done only when resolved, idle between turns.
- v1.15: state machine as built (thread.idle, Thread.active, reopen, steer rights); moves via encrypted git bundle.
