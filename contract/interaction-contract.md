# Zeus interaction contract v1.36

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
| Project | workspace | Goal, instructions, memory, files, repos, allowed environments and computers. In the Projects list it is a chat row with its own Mochi avatar, last message and counts (v1.33, section 18) | Sidebar (Mac), Projects tab (iPhone) |
| Coordinator chat | one per project | You and the coordinator. Where work starts; a thread, or you from a thread, can also start another thread (v1.28) | Project's main view |
| Thread | project | One unit of work: title, state, checklist, messages, outputs. Started by the coordinator, by another thread, or by you from a thread. All threads are equal: there are no sub-threads and no links between threads in the apps (Dat, 2026-11-27). A thread an agent started reports its result back to that agent once | Thread cards in chat, Threads list, thread view |
| Run | thread | One agent execution on one computer. A thread has one active run at a time | Thread Details only ("Running on mac-mini") |
| Computer | workspace pool | A paired machine (computer worker or code worker) | Settings > Machines (with add/pair flow), thread Details |
| Capability node | workspace pool | A machine that only answers typed commands (e.g. prod DB) | Settings > Machines, with a "node" badge |
| Agent | workspace pool | A harness + model config: Claude Code, Codex, OpenCode, computer-use. Config only | Settings > Agents. Harness names never appear in chat or threads (Details only) |
| Credentials | workspace pool, scoped per environment | Secrets and logins per env (names only shown). A harness sign-in is one login held by the broker for every computer (v1.32, section 17) | Settings > Credentials (environments); harness sign-ins in Settings > Agents |
| Output | thread | File, artifact, PR, screenshot, link | Output chips on messages, thread header |
| Question | workspace Inbox | Something an agent or the coordinator needs you to answer: one to four questions, each with 2 to 4 options, a recommended one and room for your own words. The few confirmations policy still requires arrive in the same shape (v1.31) | The Inbox (one across all projects, labeled with its project), and a card in the project chat and in its thread; answer on any of them |
| Live screen | run | Video of a computer run, with Take over | Thread card, thread view, full screen |
| Desktop | computer | A screen on a computer: a sandbox desktop (per run, or the computer's own standing one) or the computer's real screen (host, off until you turn it on). One driver at a time: an agent or you (v1.26) | Machines > computer > Screen, live thumbnails in Machines, the thread's live screen |

Hidden from users unless they open Details: session ids, seq, sandbox ids, tokens, raw events.

## 2. States (one enum everywhere)

Thread: `working` · `needs_you` · `review_ready` · `done` · `failed` · `paused` (reason `user`: you paused it, Resume carries the last summary; or `no_computer`: card says why and how to fix)
Run (Details only): `queued` · `starting` · `running` · `handing_off` · `finished` · `failed`

## 3. Coordinator behaviors

1. Acknowledges every message right away. Answers short questions itself, in a few sentences, from what it already knows; everything else it delegates (v1.26, section 14).
2. For real work: plans, starts one or more threads, picks computer and agent, posts a thread card per thread.
3. Splits work into several threads across computers when it needs it (e.g. code on Linux, Safari test on a Mac, prod query via a node).
4. Relays questions as chat messages; your answer in chat goes to the thread. You may also answer in the thread directly.
5. Questions: an agent's question shows as a card in the chat and in the Inbox without the coordinator relaying it; the coordinator adds at most one line of context. It cannot answer for you or approve anything.
6. On finish/failure: one short summary with output chips and a link to the thread.
7. On computer offline or move: one note in plain words ("moved to another computer"); the computer name is in thread Details.
8. Never approves anything, holds no secrets, does no task work itself: research, files, code, documents and anything past a few lookups go to a thread.
9. Proactive: the broker posts a daily brief (event `brief.posted`); the coordinator and otherwise messages you only when something needs you. Frequency and topics are set in project settings.
10. Agents work on their own: commands, installs and connections never ask (section 16). A confirmation policy still requires shows the exact action (command, recipient, amount) as a question. Policy can mark actions as always blocked.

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
| Coordinator live output | Project chat while a wake runs: `session_state` id `coordinator:<wake>` (running, idle) drives Thinking; `thought` and `tool_call` (ids `co:<wake>:…`, post_message calls left out); the host's text is the coordinator's `chat.message`, streamed by `append` |
| `screen.*`, `cu_step` | Live thumbnail on card, live screen in thread, full screen with Take over |
| `question.asked` | Inbox badge and row (with project label); a question card in chat and in the thread. A confirmation is a question too |
| `question.answered` | Inbox row clears and every card folds to the answer, with where you answered ("Answered in chat"); the thread gets the answer and continues |
| `question` | Coordinator chat message (and in the thread) |
| `thread.idle` | Turn ended: card stops its spinner (`Thread.active` false), state stays working or review_ready; coordinator reports it and resolves once the goal is met |
| `thread.failed` | Coordinator summary with output chips (`thread.done` is for script runs only) |
| `output.added` | Chips on the message and thread header |
| `subthread.started` (wire name kept) | Nothing of its own: the starting agent's tool call already reads "Start a thread: \<title\>". The new thread is an ordinary thread everywhere |
| `desktop.changed` | Machines > computer > Screen and the live thumbnails: a desktop booted, closed, or changed driver (v1.26) |
| `peer_message` | Thread view, labeled "from \<thread\> (peer)" |
| `brief.posted` | Chat message from the broker plus push; summary of threads, needs-you items, outputs. Not posted when it would repeat the last one; a chat shows only the newest |
| `computer.joined` / `computer.offline` | Settings > Machines; coordinator can use a new computer right away |

Seq is per stream. Stream names: `chat:<project>`, `thread:<id>`, `schedules:<project>`. Clients subscribe with a cursor per stream. UI state = each stream's events folded in `seq` order, merged by `id` (architecture page, "Live session view").

## 6. Screens

iPhone: tabs Projects, Inbox, Library, Search. Settings is a plain list (Machines, Agents, Credentials, environments) behind the avatar; no Notifications tab. A project opens to its coordinator chat; Threads from the toolbar. Thread detail: conversation, checklist, collapsed tools/diffs, live computer, take over, composer, Details.

Mac: lean sidebar of projects, each with its own icon and color (v1.22); a project's Chat, Threads, Schedules and Library are toolbar tabs, not sidebar sub-items. Then one Inbox entry for the whole workspace, then Machines (with add/pair flow), Agents, Credentials. A project opens to its chat; opening a thread swaps the main view; the inspector shows running thread cards with live screens.

Removed: New Thread with computer/agent pickers; placement labels on cards. Added: New Project, project chat, Inbox, thread Details.
Onboarding: sign in, connect AI, pair a computer, then the first project's chat.
"Connect AI" is subscription first (section 9); adding an API key is an optional "fallback" step that can be skipped.

## 9. Model logins (Dat, 2026-11-23: subscription default, API key fallback)
- Changing (v1.32, section 17, designed, not built): every harness is signed in once from the app, the way its CLI signs in, and the broker holds that sign-in for every computer; nothing below stays per machine. Model lists come from the harness, not from the code. Until that is built, this section describes what runs.
- Claude: onboarding runs `claude setup-token` once (on the first paired machine, or the user pastes the token). Shown in Settings > Agents as "Claude subscription · expires \<date\>". Reminder 14 days before expiry.
- Computer workers run Claude Code driving the sandbox, so they use the Claude subscription too.
- Codex: no long-lived token. When a machine joins, the daemon starts a device login; the Inbox shows "Sign in to ChatGPT on \<machine\>: code ABCD-EFGH" with an Open button. One per machine, done once.
- OpenCode: subscription login per machine first (built-in ChatGPT Plus/Pro headless login or SuperGrok), as a `login.required` Sign In row; provider API key fallback (never in process env). Never the Claude subscription. If the ChatGPT flow is refused or breaks, mark it unavailable on that machine and use the key.
- OpenCode (built, bf144ca): `opencode acp`; OpenAI models use the headless ChatGPT login per machine (Sign In row "Sign in to ChatGPT in OpenCode on \<machine\>"); other providers get the key via a 0600 file referenced as `{file:}` in config, never env; no code → login unavailable on that machine, API key fallback. Known gap: SuperGrok login not built (Grok models use the xAI key, or placement picks another model/harness). Coordinator on OpenCode: key or login leased per wake into a `{file:}` in the host home, deleted at turn end; a host with no usable login is skipped with a quiet line and shown as "No login for \<model\>" in Settings > Agents.
- Gemini CLI and Grok Build (building): `gemini --acp` (API key only; not offered without a Google key) and `grok agent --no-leader stdio` ("Sign in to Grok" device row, XAI_API_KEY at a plan limit). Keys set for that process only, other provider keys stripped, harness runs as the task user. Approvals via ACP `session/request_permission` (not hooks); Grok stays sandbox-only. Limits from Retry-After/reset when reported, else 1 h. Coordinator host device sign-in (Inbox row for the coordinator) is a follow-up.
- Codex (built, 7730877): Sign In row offered once at pairing, clears on success; a Codex thread on an unsigned machine goes needs_you ("Waiting for you to sign in to ChatGPT on \<machine\>"), reuses the same code, continues by itself. An expired code is refreshed in the same row (the run does not fail). API key fallback signs in over the protocol in a separate home, key never in env, sign-in file removed at exit. Coordinator on Codex: commands declined, web search off.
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
- Navigation: iPhone has no tabs inside screens: the Schedules tab is the Agenda, with All Schedules pushed from it; Mac toolbar tabs per project: Chat, Threads, Schedules, Library.
- Screens: Schedules per project (list: name, next run in your time zone, last result, on/off). Schedule detail: trigger in words ("Every day at 2:00 AM"), action, where, grant, policy, run history. Run detail: log (terminal) or link to its thread. Run now, pause.
- Results: agent runs open a thread with a "Scheduled · daily 8 AM" label. Script runs live in the schedule's history. Notify: on failure (default), always, never, or digest (in the daily brief). Failures: one coordinator line with the log.
- Unattended runs never auto-approve: anything outside the grant becomes an Inbox item; the run waits until its timeout, then fails.
- Events: `schedule.created`, `schedule.approval_required`, `schedule.updated`, `schedule.paused`, `schedule.deleted`, `schedule.fired`, `schedule.run_started`, `schedule.run_finished`, `schedule.run_failed`, `schedule.run_timed_out`, `schedule.missed`.
- Coordinator tools: `schedule_create`, `schedule_list`, `schedule_runs`, `schedule_run_now`, `schedule_pause`, `schedule_update`; `schedule_delete` is the user's only.

## 12. P1 as built (implementation thread, 2026-11-23)
- Sign-in: GitHub, Apple or email first; passkey second factor. An owner with no email, GitHub or Apple signs in with the passkey alone, or a recovery code ("Sign In with Passkey"). Passkey step-up for production approvals, valid 2 minutes per session. An owner's first passkey issues 8 recovery codes.
- Pairing a production computer is a production approval (needs step-up). Install: `curl -fsSL …/install.sh | sh -s -- <code>` or `irm …/install.ps1 | iex`, served with the daemon downloads.
- Environment default modes in Settings: `auto` (default everywhere since v1.31; `ask_risky` reads as `auto`), `ask_installs`, `ask_every`, for prod too (section 16).
- Credentials of the thread's own environment lease without a card since v1.31 (section 16); "ask each time" no longer raises `secret` approvals.
- P3 decisions (2026-11-23): a session card is a thread (id = thread id; capability nodes keep n_ ids); status from thread state (needs_you→blocked, paused→idle with reason). Every send mode wakes an idle session; notify = no reply, next turn boundary; ask = reply expected (wait_s ≤300, else `pending` and a later reply_to message); steer = into the active turn (Claude Code: interrupt + resume), only coordinator, the starting thread or you. Inbound hold: env default (prod hold), per-thread override in Details, only you loosen; Inbox card Allow / Allow this conversation / Deny. Visibility tree | env (default) | project. sessions_wait returns at once; the broker wakes the thread with the first result or a timeout notice.
- Session protocol (built, ad19589): `ThreadSetInbound{thread, inbound: accept|ask|refuse|""}`; `Thread.inbound`, `Settings.env_inbound`; Approval `from_thread`, `from_title`, action `peer_message`; `ApprovalResolve.scope` adds `conversation` (sets conversations.allowed); `Project.session_visibility` tree|env|project; PeerMessage `id, mode, reply_to, to_thread, to_title`; `RunInput.steer`. Inbound value is `ask` (was "hold"). Peer cards skip the prod passkey. Coordinator can only tighten inbound (no tool yet).
- Finished vs idle (built): a turn ending makes the thread idle; wire state stays working or review_ready, and `Thread.active` (19, DB `threads.in_turn`) is true only during a turn (spinner only then). `done` = resolved only (coordinator `resolve_thread` or `ThreadAct resolve`), which closes the process; `ThreadAct reopen` / `reopen_thread` return a resolved or failed thread to idle, and a message from you or the coordinator reopens it implicitly. Finished = resolved or failed: peer messages are stored and shown (send result `stored`). An idle thread with a closed process is woken by a new run resuming with "Earlier in this thread: <summary>". sessions_wait and parent notices fire at turn end; resolving notifies waiters only. Subscription slots count only threads in a turn. Steer: coordinator (`message_thread steer:true`), you (`ThreadSend.steer`, API for now), peers only for threads they started.
- Stop and Retry (built): `ThreadAct stop` interrupts the running turn and keeps the session (TurnEnd reason `interrupted`, shown as "Stopped · 10:42"); it is refused between turns. `ThreadAct retry` places a failed thread again with "Continue where you stopped" and the last run's summary; it is refused unless the thread failed.
- Moves (built, cc73dce): at each turn end the daemon makes a git bundle (tracked + untracked non-ignored files, minus secret-scanner hits; if history holds a secret, WIP is flattened onto the base; a plain folder becomes a tar). The broker seals it with the project key (1 MiB AES-GCM chunks), keeps the latest 3 per thread, deletes them 7 days after resolve. Over 200 MB → 413 and a `push_branch` Inbox card (`thread/<id>`); allowing it pushes the branch and the checkpoint points there. A run on another computer restores first; on failure it starts from origin/HEAD with checklist and summary in the prompt and a quiet thread line. Details shows "Moved from A to B". No push to origin otherwise.
- Project appearance (2026-11-25): optional `Project.icon` and `Project.color`, set by the user. `icon` is a neutral key from one shared Zeus icon set (e.g. `bolt`, `globe`), mapped per platform to an SF Symbol and a Lucide icon, never a platform name on the wire. `color` is a palette key: amber, blue, green, violet, rose, teal, gray. Broker rejects unknown keys; clients derive both from a hash of the project id when empty. Carried on `Project` (projectList, projectCreate), no new events. `Project.active_threads` counts threads with a turn running, for the sidebar spinner (no needs-you mark on the row; that stays on the Inbox badge).
- Apple apps (2026-11-24): URLSessionWebSocketTask + protojson into client-core (UniFFI), Codable views; reconnect with cursors on foreground. Passkeys via build-time host list + broker AASA route, else the broker's passkey page in ASWebAuthenticationSession. Step-up (2026-11-30): the app confirms with a per-session device key in the Secure Enclave (Face ID, `/v1/auth/device/*`) before trying a passkey, so confirming never opens a browser sheet on a broker Apple cannot reach. APNs in scope: payload = approval id, project, redacted title only; notification Allow/Deny only for non-prod approvals without step-up, prod and secret approvals open the app; token per session, revoked at sign-out. LiveKit Swift SDK with JPEG fallback, stopped in background. Widgets read an App Group snapshot (counts and titles only, never the cookie).
- Install without admin (2026-11-24): user-level everywhere. macOS: `~/Library/Application Support/<app>/`, LaunchAgent, key in login Keychain, Lume VMs (no admin), Cua Driver needs Accessibility + Screen Recording once (Inbox row tracks it). Linux: `~/.local/share/<app>/`, `systemd --user` + linger; sandbox = docker (if in group) → rootless Podman → QEMU/KVM; system `bwrap` where AppArmor restricts userns. Windows: `%LOCALAPPDATA%\<app>\`, logon scheduled task (not a service), DPAPI key, Windows Sandbox if enabled. Agents are root only inside sandboxes; host sudo steps become Inbox cards you run. Admin once only for: running while logged out (macOS), kvm/docker group or Podman/bwrap install (Linux), enabling Windows Sandbox (Pro+ and reboot). Machines shows a "Finish setup" list; a computer without a sandbox runtime pairs as a code worker.
- P4 decisions (2026-11-23): capability node = daemon with role `capability` and a commands file (name, typed args, returns, write, argv template, timeout, max_rows 100, output cap ~256 KB), card `n_<machine>`, `capability_call(node, command, args)` schema-checked by the broker; cross-env rule dev→prod read-only only. Prod read-only: approval on first call per thread with passkey; writes ask every time, never always-allow, prod writes need passkey. Argv without shell, node env, secrets redacted, every call audited, rate-limited per thread. Approval card shows the resolved argv. Daemon self-update: release signed with an offline Ed25519 (minisign) key pinned at install, sha256 checked, no downgrades, swap when idle, healthy hello within 60 s or roll back to .old (all OSes). Windows: install.ps1 + daemon download; real Windows worker unverified.
- Live screen (built): app sends `ScreenWatch{on}`; if LiveKit is configured the broker answers `ScreenLive{url, token, room}` with a subscribe-only token for room `screen-<run>`, and the computer publishes a VP8 screen-share track. If room or video is not up within 10 s, the app re-sends `ScreenWatch{on, frames:true}` and gets JPEG `ScreenFrame`s over the socket; the daemon also falls back to frames when it cannot reach LiveKit. Take over and input stay on the broker socket. Web does this now; Apple clients use the LiveKit Swift SDK the same way.
- Coordinator model login is leased per wake, like workers: a key from the broker, a subscription sign-in from the computer that keeps it (section 17).
- Threads: Pause / Resume (resume carries the last summary).
- Schedule run states add `timed_out` (exit 124 at the time limit).
- Dropped: Settings Notifications tab.
- P2 decisions (2026-11-23): PRs via an `open_pull_request` agent tool run by the broker (no GH_TOKEN to agents). Egress to an unlisted host holds up to 2 min for an Inbox network card ("allow once" / "allow this host for \<env\>"), refused at once for unattended runs. A Claude Code thread at its subscription limit keeps Claude Code and switches only its login to the API key. Schedule events stream on `schedules:<project>`.
- Script sandbox (built): scheduled scripts run in bubblewrap (no network namespace, read-only file system, home and daemon state hidden, run folder writable); the only way out is the egress proxy over a bound unix socket. `Schedule.runtime` is `sandbox`, `host` or empty; empty prefers sandbox and falls back to host only on a computer with `host_scripts` on (a per-computer setting; the daemon reports `Machine.sandbox`). If nothing fits, the run waits: "No computer can run this script in a sandbox" / "No computer allows scripts outside a sandbox". Switching a schedule to `host` counts as a widened grant and needs Inbox approval.

## 13. Project memory and files (Dat, 2026-11-25; built in part, 2026-11-26)
- One memory per project, kept by the broker and the same for every harness. Entries, not free files: kind (fact, decision, rule, preference, commitment, pointer, lesson), subject, short text (600 characters; detail goes in a project file the entry points to), author, version, status proposed | active | rejected | superseded. Nothing is overwritten: a newer entry supersedes the old one, which stays as history. Scope project or workspace. Never secrets: text shaped like a credential is refused.
- Who writes: threads propose (at most 3 per turn, never commitments); the coordinator curates (accept, merge, reject, supersede) on the `thread.idle` wake, which lists the turn's proposals. Rules and workspace entries come only from your words: the coordinator records them with the id of your chat message as the cite, and they show as yours.
- Every run starts with the same brief within a fixed budget: Now (derived from threads, Inbox and schedules, never written), your rules, open commitments, knowledge (pinned first, then newest). Workers search for the rest (`memory_search`, `memory_get`, `state_get`). Harnesses' own memories are off.
- Search is plain text and grep over files, no embeddings.
- One project folder (`README.md` map, read-only `memory/` render, `uploads/`, `outputs/`, topic folders, `.trash/`) synced into every run (built) and shown in the project's Files panel (iPhone: the project's top-right panel; no new tab). A file changed in two places keeps both: the later one is a conflict copy you resolve (keep the copy or the original).
- Files in the apps (Dat, 2026-11-26; broker built, screens next): list a folder or the Recent list, search names and lines, versions (10 per file, 30 days), move, delete to Trash (30 days) and restore, image thumbnails. Every change is `file.changed` on `files:<project>`. Chat uploads land in `uploads/<date>/`; a chat message carries `files`, from you or the coordinator, and an output can be a project file. The Files screens follow the approved design, with the mascot for empty and error states (static now, animated later).

## 14. Threads that start threads, desktops and a delegating coordinator (Dat, 2026-11-27; built on the broker, daemon and iPhone; see docs/gaps.md for what is left)
- **The coordinator answers or delegates.** It answers a short question in a few sentences from the brief, memory, thread states, the fleet and usage. Anything that needs files, code, the web, a document, research or more than a few lookups becomes a thread (or a message to the thread that owns it), with a one-line reply that links it. Enforced by the broker for every host: a wake from your message gets 5 read calls (the 6th answers "reply with what you have, or start a thread"), and 3 minutes; other wakes get 5 minutes. `files_write` is for short notes only (4 KB); documents are thread work.
- **Just threads (Dat: "Just thread, no sub-thread").** A thread can start another thread (`sessions_spawn`, as built), the coordinator can start one, and you can start one from a thread (its menu or the composer: a goal, optionally a title). Every thread is an ordinary, top-level thread: its own card in chat, its own row in Threads, no tree, no nesting, no link to the thread it came from. "New Thread" in a thread's menu starts one with that thread as context for its goal. When an agent started it, that agent gets the result once when it finishes (as built); this stays internal. The coordinator gets `thread.spawned` with who started it.
- **Limits.** A chain of threads starting threads is at most 3 long (built), and one thread may have at most 8 open threads it started; past that the start is refused with a reason. Threads are independent: stopping, pausing or resolving one never stops the threads it started.
- **Desktops belong to computers.** A computer that can run desktops has one standing sandbox desktop (a Cua Linux container whose home survives restarts, so sign-ins stay) that you can open any time, plus the per-run desktops agents get (as built). Optionally its real screen (host): off until you turn it on in Machines with your passkey, never on prod without it; a second switch lets agents use it (off by default, and turning it on also asks for the passkey). Headless servers offer sandbox desktops only.
- **You control a computer.** Machines > computer > Screen lists its desktops with live thumbnails and who drives each (you, an agent and its thread, or nobody). Opening one watches it; Control makes you the driver: an agent's actions wait until you hand back (as built for take over), and a desktop nobody else uses is simply yours. iPhone input: tap to click, drag, two-finger scroll, a trackpad mode, and a key bar (esc, tab, ctrl, option, cmd, arrows, paste). The broker hands back 120 s after the controlling app reports going to the background or goes quiet, with `desktop.changed` reason `timeout`. Host control needs your passkey once per control session.
- **Watching agents is the default.** Every computer with Docker or Podman gets the sandbox sidecar at install (no flag); Finish setup says what is missing otherwise. Any agent on such a computer gets the `computer_*` tools; its desktop boots at the first call, so code threads can open a browser too. The thread card, the thread and Machines show the live screen while an agent drives.
- **Desktops as built (PR 48, 2026-11-27):** ids are `sandbox:<machine>` for the standing desktop and `run:<run>` for a run's desktop. App requests `desktop.list`, `desktop.open`, `desktop.close`; `desktop.changed` on `fleet` with reason `opened | booting | closed | driver | timeout`. `ScreenInput` drags with `to_x`/`to_y` and takes `button` and `mods`. `ScreenControl {background}` starts the broker's hand-back timer (`-hand-back`, default 2 minutes). The daemon reports its desktops (`desktop.report`) and is told to open or close them. Real screens are built for Linux X11 (`host:<machine>`, the two switches and control behind the passkey); macOS, Windows and Wayland are not.
- **Wire (v1.27 with the UX draft; the desktop part is built as above):**
  - `Desktop {id, machine, kind: sandbox | host, standing, state: off | booting | ready, driver: none | agent | you, thread, thread_title, title, driver_harness, run, width, height}`. `title` is the thread's title, "Sandbox" or "Real screen". `driver_harness` shows only in Machines, never in chat or threads (section 1). `desktop.list`, `desktop.open {machine, kind}`, `desktop.close`; `desktop.changed {desktop, reason}` on `fleet` (reason `opened`, `closed`, `driver`, `timeout`).
  - `ScreenWatch`, `ScreenControl` and `ScreenInput` take `desktop` beside `run`. `ScreenWatch {thumb: true}` sends JPEG `ScreenFrame`s at 1 per second, 320 px wide, for lists and grids; LiveKit only for the open desktop. `ScreenControl {background: true}` starts the 120 s hand-back.
  - `ScreenInput` adds `move`, `drag`, `double`, `paste`, `button` (left | right), `mods` (held modifiers: ctrl, option, cmd, shift) and key names (esc, tab, enter, backspace, up, down, left, right, home, end, pageup, pagedown).
  - `ThreadSpawn {from_thread, goal, title, needs, project}` starts an ordinary thread; `from_thread` only gives the new thread's brief that thread's goal and latest summary as context. Without `from_thread` it starts one in `project` from your first message (the iPhone Overview's New thread, design system v2.1.1). `Thread.parent` stays internal (set only by `sessions_spawn`, for the result and the limits) and the apps never show it. A refusal has `reason` (depth | per_thread) and the counts. `Thread.desktop` while the thread is on a screen. No `parent_title`, `subthreads` counts, `thread.list {parent}` or cascading stop.
  - `Machine.screen {sandbox, host, host_on, agents_on_host}`.
- The UX and UI design threads design "New Thread" in a thread's menu, the Screen list and the control view before the apps build them.

## 15. Decisions where you are, threads you can see start, watching an agent work (Dat, 2026-11-27; designed, not built)
Dat: "all the decision that need me should both go in inbox and go inside the coordinator message", "I don't see anything that indicates that the coordinator has spawned a sub-agent", and for computer use "I can see the screen doing work in real time without interfere the agent work, and still see its progress". Boards: the UX thread's audit page (the screens wait for Dat's approval; the rules below are his words).
- **One item, every surface.** Anything that needs your answer is one item with one id. It shows in the Inbox, in the project chat and in its thread, and answering it on one resolves it on all. Since v1.31 that item is a question (section 16), not an approval of a command.
- **Coordinator decisions are questions too.** `request_decision` makes the same item as an agent's question, so it reaches the Inbox as well as the chat.
- **A thread starting is visible.** When the coordinator (or an agent) starts a thread, the chat gets its card at once, and the card is live: state, the current checklist step ("2 of 5"), the latest line, a live dot while a turn runs, a live thumbnail while it is on a screen. The coordinator's turn shows "Started \<title\>" as its tool line (built), and its reply links the thread.
- **Watching never interferes.** The live screen is watch-only: it sends no input, and the agent keeps working. Take over is a separate, explicit action (the thread's menu), as before.
- **Steps beside the screen.** A thread has one ordered list of steps, merged from computer actions and tool calls: a short label ("Click Refunds", "Edit revenue.sql"), the agent's reason, and for computer steps the screenshot after the action, so tapping a step shows the screen as it was. The current step's label rides with the live screen (caption, picture-in-picture).
- **Wire (planned):**
  - `Thread.plan_now`, `Thread.plan_total` (from the latest `plan`), sent with `thread.state` on the chat stream. `Thread.desktop` is already there.
  - Questions and their answers: section 16 (replaces `Approval.resolved_from` and the `Decision` changes of v1.30).
  - `Step {index, at_ms, kind: computer | tool, label, why, detail, x, y, screenshot_blob, status}` as `step` events in the thread stream, id `step:<index>`; `thread.steps {thread, after, limit}` pages them. The daemon makes one for every `cu_step` and `tool_call` (label from the tool title or the action and its target; `why` from the computer tools' `why` argument, which is recorded nowhere today). Every computer step stores its screenshot as a blob (today `CuStep.screenshot_blob` is never set). Blobs follow event retention.
  - `ScreenInfo.step_label`, `ScreenInfo.step_index`, updated with each step.
- **Approved by Dat with the hub boards (2026-11-27, v1.33):** a thread opens as a sheet over the project chat; thread Details is Model, Runs on, Messages, then Runs, with no State row.

## 16. Agents work on their own; the Inbox is for questions (Dat, 2026-11-27; broker built)
Dat: "the goal is for the agent to work autonomously, not to stop and ask meaningless questions. I don't want it to show every time how datadog ask to connect. So the inbox is meant like when the Claude Code use the clarify tool ... not to approve every command". And: "More elegant for me, like how claude project, it can also tag inline".
- Built in the broker (2026-11-27): allow by default, open network, the short list, secrets, peer messages and schedules without cards, `Question` items with `ask_user` and `question.answer`, inline thread links and thread posts. The apps move over with the redesign (7d).
- **Allowed unless a rule says otherwise.** Policy's default flips from ask to allow, in every environment. Commands, file edits, installs, third-party tools, computer actions and network connections run without a card. Every decision is still in the audit log, and Details shows what ran. The broker stays the gate (hooks, protocol approvals and the egress proxy still report every step); it just answers at once.
- **What guards instead of you.** The thread's own folder and sandbox; desktops in sandboxes (the real screen only behind your switch); secrets leased per environment and never shown in events; the secret scanner on everything that leaves a computer; no GitHub token in agents (the broker opens pull requests); the always-blocked list (`rm -rf /`, force push, `mkfs`, `dd` to a device), which is refused with a reason and no card.
- **Network is open by default.** Any host is reachable, except cloud metadata and link-local addresses. The first time a thread reaches a new host is a quiet line in Details ("Reached api.datadoghq.com"), never a card. Settings > Network keeps a block list and, per environment, an "only listed hosts" switch for those who want it (off by default).
- **Secrets by environment.** A thread may lease any secret of its own environment by name without asking. A secret of another environment is refused, not asked.
- **Messages between threads** are delivered with their trust label; the hold-and-ask setting stays as an option, off by default.
- **Schedules** the coordinator creates are active at once and show as a card in chat with Pause; only you delete. A scheduled run that hits a block is refused with a line in its run log, never an Inbox card.
- **Questions are what reaches you.** One agent tool for every harness, `ask_user` (agent MCP server): 1 to 4 questions, each a prompt with 2 to 4 options (label and one line of detail), a recommended option, single or multiple choice, and optionally your own words. The brief says when: a choice that changes the goal, something only you know, or a step that cannot be undone. Never to ask permission for routine steps. A harness's own ask tool (Claude Code's AskUserQuestion, and the others' question tools where their protocol exposes one) maps to the same item; where it cannot, it is turned off and the brief names `ask_user`.
- **Asking does not stop the work.** `ask_user` waits up to 2 minutes for a quick answer, then returns "no answer yet": the agent continues with what does not depend on it, and the answer arrives later as your message. A thread is `needs_you` only when its turn ended with a question open. An unanswered question never expires on its own; resolving the thread closes it.
- **The short list that still asks** (Dat chose this list on 2026-11-27; it is a setting; these arrive as a question with Allow and Don't allow, same card): changing production (deploys and capability writes on a computer marked prod), publishing (a package registry, or pushing to a repository's default branch; pull requests are free), and, by instruction to the agent because nothing can detect them reliably in a GUI, paying money or sending a message to other people as you. Prod confirmations need the passkey. Settings can shrink this to production only, or to nothing.
- **Things only you can do** stay Inbox rows, as tasks rather than questions: pair a computer, sign in to a provider on a machine, finish setup.
- **Chat reads as text, threads tagged inline.** The coordinator names a thread in its prose as a link, `[Fix checkout](thread:<id>)`; the apps draw it as a live tag with the thread's current state. A link, not offsets: the text streams in pieces, and offsets differ between Swift, JavaScript and Rust. The broker checks the ids and lists them in `thread_refs`. A post that came from a thread carries `thread` and `thread_title`.
- **Wire (planned):**
  - `Question {id, project, project_name, thread, thread_title, from: agent | coordinator | policy, items[{prompt, options[{label, detail}], recommended, multi}], allow_text, action, detail, state: open | answered | closed, answers[{chosen[], text}], answered_from}`. `action` and `detail` are set only for a confirmation (the exact command or target). Events `question.asked` and `question.answered`, id `q:<id>`, on `chat:<project>`, `thread:<id>` and `inbox`.
  - `question.answer {id, answers[{chosen[], text}], from: chat | inbox | thread}`; a prod confirmation needs step-up. The answer reaches the thread as a message with trust `principal`.
  - Agent tool `ask_user {questions[...], allow_text}` returns `{answers}` or `{pending: true}`. The coordinator's `request_decision` creates a `Question` with `from: coordinator`.
  - Policy: default allow; modes per environment `auto` (default everywhere) | `ask_installs` | `ask_every`; ask rules reduced to the short list; `network` allow all but the block list, `Settings.network {blocked[], listed_only{env}}`.
  - `ChatMessage.thread`, `ChatMessage.thread_title`; `thread:` links in `text`; `thread_refs` filled by the broker.
  - Retired once the apps move over: `approval.requested`, `approval.resolved`, `approval.resolve`, `Decision`, `DecisionAnswer`, the standalone `Question {text, thread}` event, saved "always allow" rules.

## 17. One sign-in per harness for every computer; real model lists (Dat, 2026-11-27; designed, not built)
Dat: "I want the credential and model flow login to be like exactly like how I will log in CLI for each agent harness. So when create or log in a new flow, the secret will be saved in the brokers, and also and to distribute it to other machine, and also the list model of each harness should be real and fetch from the list model official, not a mock like current, because all the current model mock are all outdated."
- Until this is built, section 9 describes what runs: Codex, OpenCode and Grok Build sign in on each machine, and the model lists are typed into the apps.
- **Sign in the way the CLI does, once, from the app.** Settings > Agents > a harness > Sign In offers the methods that CLI offers and runs the CLI's own sign-in on one connected computer (the coordinator host first, else the most recently connected computer that has the CLI). The app shows what the terminal would show: a page to open and a code to confirm there, or a code to paste back. No computer is chosen by you.

  | Harness | Subscription sign-in (the CLI's own) | Other |
  |---|---|---|
  | Claude Code | `claude setup-token`: open the page, paste the code back; a one-year token | Paste a token; Anthropic API key |
  | Codex | `codex login --device-auth`: a ChatGPT page and a code | OpenAI API key |
  | OpenCode | `opencode auth login` with the provider's own method: ChatGPT (headless), and SuperGrok where the installed OpenCode offers a headless method | Each provider's API key |
  | Grok Build | `grok login --device-auth`: a page and a code | xAI API key |
  | Gemini CLI | None. Google took personal plans out of Gemini CLI in June 2026, so there is no subscription to sign in to | Google API key |
  | Computer use | None (it never uses a subscription) | Anthropic API key |

- **The sign-in lives on one of your computers, never in the broker** (v1.36, ADR 0007). When the CLI finishes, the computer it ran on keeps what the CLI produced (the token it printed, or its login file) in its own state folder: it is the keeper. The broker records which computer keeps it and what that computer read from it (the account, the plan, when it ends), and nothing of the sign-in itself. The keeper is the computer that keeps it now, else one that hosts a project, else one paired for coordinators, else the one that connected last, among those that have the CLI. One sign-in per harness, and a computer paired later needs nothing.
- **Your other computers get it sealed.** Each computer has a box key (X25519) that its machine key signed. When a run elsewhere needs the sign-in, the broker asks the keeper with a token signed by the broker CA for that exact request; the keeper checks the token and that the key belongs to a computer the CA certified, and seals what the run needs for that key. The broker carries the sealed bytes and cannot open them. While the keeper is off, a run on a computer with no sign-in of its own waits ("Waiting for \<computer\> to come back") and goes on when it is back; the harness row says "\<computer\> is off".
- **A token you paste** (Claude's setup-token) passes through the broker once to the keeper and is not stored. Pasted before any computer is paired, it waits in the broker's memory, never on disk, until the first computer takes it.
- **One refresher.** The sign-ins of Codex, Grok Build and OpenCode renew themselves, and each renewal replaces the refresh token: the old one stops working. Two copies that renew separately sign each other out (OpenAI's guidance for Codex is one copy per machine or serialized job stream for this reason). So only the keeper's copy renews, with the CLI's own code, in a private folder that is wiped afterwards. The broker only says when: less than half the access token's life is left, and at least daily. The broker never speaks a vendor's sign-in protocol itself.
- **Computers get only the short-lived part**, at run start, in memory where the CLI has a way in:

  | Harness | How a run gets the sign-in |
  |---|---|
  | Claude Code | `CLAUDE_CODE_OAUTH_TOKEN` in its own config folder, as today |
  | Codex | Over its app-server: `account/login/start {type: "chatgptAuthTokens", accessToken, chatgptAccountId, chatgptPlanType}`. Nothing is written to disk. When Codex sends `account/chatgptAuthTokens/refresh`, the daemon answers with the keeper's current token, sealed again |
  | Grok Build | `GROK_AUTH_PROVIDER_COMMAND` names the daemon's helper, which prints the current access token and its remaining life; Grok runs it again near expiry |
  | OpenCode | No token-only way in is documented. The daemon writes the sign-in into the run's own OpenCode data folder without the refresh part where the installed OpenCode accepts that, else the whole file (file mode, next line) |
  | Gemini CLI, computer use, any fallback | The API key, as today (key helper or a private file, never another provider's process) |

- **File mode**, for a CLI with no token-only way in: the whole login file goes into the run's private home, which is wiped at run end. The broker renews early enough that the CLI never needs to. If the CLI renews anyway, the daemon sends the changed file back at once, sealed for the keeper (it is now the only valid copy). While the keeper is off, the sealed file waits at the broker and is passed on when the keeper is back.
- **If a vendor refuses a shared sign-in on a computer** (a token tied to one device), that computer falls back to signing in by itself, as section 9 does today, and the harness row says "Signed in on \<computer\> only". This is the fallback, not the plan.
- **A sign-in you made by hand in a terminal** on a computer is used on that computer only, and only while no shared sign-in exists. It is never copied: the copy and the original would sign each other out.
- **One item when it needs you.** A sign-in that expired, was revoked or failed to renew is one `login.required` item for the harness, not one per computer: a row under Sign In in the Inbox, and a card in the project chat and in each thread waiting on it (section 15). Those threads wait in `needs_you` and continue by themselves. A sign-in with a fixed end (Claude's token) reminds you 14 days before.
- **Sign out** deletes the keeper's copy and the broker's record and ends every lease of it; runs using it pause. A computer the sign-in was kept on that is removed takes the sign-in with it: sign in again.
- **Coordinator hosts** use the same sign-ins, so the coordinator needs no sign-in of its own. "At most 3 runs per subscription" now counts across every computer, because there is one sign-in.
- **Model lists come from the harness, never from the code.** The broker keeps a catalog per harness and sign-in, filled by a probe: a daemon starts the harness with no task in an empty folder, reads the list the CLI itself reports, and exits. No turn runs and no usage is spent.

  | Harness | Where the list comes from |
  |---|---|
  | Claude Code | The CLI's `initialize` control response: `models[] {value, resolvedModel, displayName, description, supportedEffortLevels}` |
  | Codex | App-server `model/list`: `id, displayName, description, hidden, supportedReasoningEfforts, defaultReasoningEffort, isDefault`, signed in with the shared sign-in so the list is the account's |
  | OpenCode | The models its ACP session reports, per signed-in provider (`provider/model` ids) |
  | Grok Build | The models its ACP session reports (the same list as `grok models`) |
  | Gemini CLI | The models its ACP session reports |
  | Computer use | Anthropic's models API (`GET /v1/models`) with the stored key, since there is no CLI to ask |

  A provider's models API (`GET /v1/models` at Anthropic, OpenAI, Google or xAI) is used with a stored API key only where the harness cannot list, and to add names it leaves out.
- **Kept fresh.** A catalog is fetched again after a sign-in or key changes, when a computer reports a newer version of the CLI, once a day, when a model picker opens on a list older than an hour, and when a run fails because its model is unknown. The picker shows the list it has at once and updates in place.
- **Pickers show what the catalog holds**: the name and one-line description the CLI gives, a Default tag, the effort levels where the model has them, grouped by provider for OpenCode. No name or id is typed into the apps or the broker.
- **Defaults are the harness's own.** A new agent's model is empty, shown as "Default" with the catalog's default model named beside it; the CLI picks. `Settings.default_worker_model` and a coordinator host's model start empty the same way.
- **A model that went away.** When a saved model is no longer in the catalog, the agent runs on the harness default and says so in one quiet line in Settings > Agents and the thread's Details ("gpt-5.5 was retired. Using GPT-6.2 Sol."). No card. Switching model inside a thread checks the catalog of the thread's harness and sign-in instead of matching names.
- **Wire (planned):**
  - `Login {id, harness, kind: subscription | api_key, account, plan, state: ok | signing_in | expired | refused, delivery: token | file | per_machine, expires_ms, renewed_ms, hint}`; `login.list`; `login.start {harness, method}`; `login.answer {id, code, choice}`; `login.cancel {id}`; `login.end {id}` (sign out). Events `login.step {id, harness, kind: open_url | confirm_code | paste_code | pick, url, code, options[], expires_ms}` and `login.changed {login}`; `login.required` keeps its name with id `login:<harness>` (no machine).
  - Daemon: broker to daemon `LoginRun {id, harness, method}` and `LoginRenew {id, file}`; `LoginReport` gains `file`, `account`, `plan`, `expires_ms`; `LeaseGet` answers a model sign-in as `token {access_token, account_id, plan, expires_ms}` or `file`; daemon to broker `LoginFileChanged {id, file}` in file mode; broker to daemon `LoginUpdated {id}` so live runs fetch the new one.
  - `models.list {harness, refresh}` returns `Models {harness, login, models[{id, name, description, provider, is_default, hidden, efforts[], default_effort}], fetched_ms, cli_version, refreshing}`; event `models.updated {harness}`; broker to daemon `ModelsProbe {harness, login}` answered with the list.
  - Retired once built: Inbox ids `login:<harness>:<machine>`, the `claude_token` credential kind (it becomes a `Login`), the first-machine `ClaudeSetup` trigger (the app starts it), and every typed model list (`modelsByProvider`, `modelsFor`, `modelName`, the broker's `opus` and `sonnet` defaults).
- **Checked on real CLIs before building on it** (from the vendors' documents, not yet run here): that Codex accepts the access token of a device sign-in through `chatgptAuthTokens`; that Grok Build accepts its own plan token from the auth provider command; where the installed OpenCode keeps its sign-in (`auth.json` or its database) and whether it runs without the refresh part; which call makes each CLI renew at the keeper. A harness that fails its check starts in file mode.

## 18. Projects as a chat list (Dat, 2026-11-27; broker built)
Dat: "you should redesign the project page to look more like a chat app like Messenger or Telegram. You can use the mascot for each project." The Projects page is a list of chats, one row per project. The row's fields are on `Project`, and they change live.
- Built in the broker (2026-11-27): the wire below, avatars from `design/avatars.json`, and the `projects` stream. One read mark per project for now (one person per workspace); the apps move over with the redesign (7d).
- **Avatar.** `Project.avatar` is `<look>-<tone>`: one of the 12 Mochi looks (`classic`, `headphones`, `glasses`, `shades`, `beanie`, `hard-hat`, `party-hat`, `chef`, `cap`, `flower`, `goggles`, `scarf`) and a tone 1 to 3 for the circle behind it. The broker assigns it when the project is created: FNV-1a of the project id gives the starting index into the 36 looks, and the first one no other project uses is taken (when all are taken, the hashed one). You can change it; `project.update` refuses an unknown key. It never changes with state. On the iPhone it replaces `icon` and `color`, which stay for the web and Mac apps until they move over.
- **Last message.** `Project.last_message {text, from: coordinator | thread | user, thread, thread_title, at_ms}` is the latest post shown in the project chat. `text` is plain and at most 140 characters: Markdown is removed, a thread link becomes its title, and a post with only files says what they are ("2 files"). The apps write the prefix ("You: ", "Fix currency: ").
- **Counts.** `unread` counts the chat's posts that are not yours and came after you last read it. `open_questions` counts the project's open questions (section 16; until that is built, its open approvals and decisions). `active_threads` (already there) is the number of threads working now, for the dot on the avatar. The row shows `open_questions` when it is above 0, else `unread`.
- **Read state** is yours, not the device's: `project.read {project, seq}` moves it forward (never back) and every device follows. An app sends it when the chat is open and scrolled to the newest post.
- **Pinned, muted, archived.** Three booleans on `Project`, set with `project.flags {id, pinned, muted, archived}` (each optional), apart from `project.update`, which rewrites settings. Pinned rows come first; inside each group the order is `last_message.at_ms`, newest first, and `project.list` answers in that order. Muted stops the project's notifications except a question. Archived takes the row out of the list and stops its notifications except a question; `project.list {archived: true}` lists them, and nothing else about the project stops.
- **Live.** A new stream `projects` carries `project.changed {project}` with the whole row whenever any field above changes, at most once a second per project (the latest wins), and `project.removed {id}`. An app subscribes once and replaces the row; it does not fetch the list again.
- **Wire (planned):** `Project` gains `avatar`, `last_message`, `unread`, `open_questions`, `pinned`, `muted`, `archived`; `ProjectCreate` and `ProjectUpdate` gain `avatar`; `ProjectList` gains `archived`; requests `project.read` and `project.flags`; events `project.changed` and `project.removed` on `projects`. The avatar keys live in `design/` beside `icons.json`, with the art from the mascot thread.

## 19. Short answers, threads one tap away, message actions (Dat, 2026-11-27: "Do it" on the Chat and Thread Audit)
The coordinator answers in a few lines, the threads sit behind the chat's top-right button, a thread's plan stays in its header, and every message can be reacted to, replied to, forwarded, edited and deleted. Boards: the Chat and Thread Audit (UX), design system v2.0 (components 40 to 49).
- **Short answers.** The coordinator's outcome comes first, in three sentences at most; a longer answer is a file with one line saying what is in it. A summary is one line per thread, led by its tag, with the threads that ask last. It never repeats what a thread already posted. A thread posts milestones only (started, needs you, blocked, done). `message_coordinator` refuses a post over 280 characters and asks for a file plus one line; the apps cut a post at six lines with "More" as the backstop.
- **Plan in the header.** The plan event (`PlanUpdate.steps`, states `done | now | todo`) and `Thread.plan_now`/`plan_total` drive the header capsule ("2/5") and its panel. `Thread.plan_step` is the current step's text, shown as the thread's status line and in the Threads rows.
- **Reactions.** Five emoji, fixed: 👍 ❤️ ⚠️ 🎉 👀. `message.react {stream, message, emoji, on}` adds or takes back yours. Agents react with the `react {message, emoji}` tool, the coordinator and every thread on all five harnesses: 👀 seen and starting, 👍 done with nothing to add. A reaction never answers a question; your reaction reaches the agent as information and never starts a turn.
- **Reply.** `chat.send` and `thread.send` take `reply_to` (a message id); the broker fills `marks.reply {message, author, author_name, excerpt}` on the new message (excerpt: the first line, at most 120 characters). A reply to a thread's post is delivered to that thread word for word and marked as forwarded in both places.
- **Forward.** `message.forward {stream, message, thread | new}` sends your message's text unchanged to a thread (or starts one with it as the goal). The original gets `forwarded_to {thread, thread_title}`, the copy in the thread `forwarded_from {message}`. The coordinator forwards with `forward_message {message, thread}`; the broker copies the text, so it is always word for word.
- **Edit.** `message.edit {stream, message, text}`, your own messages only. The message gets `edited_ms`; every agent that received it gets the new text as a correction, which starts a turn if it is idle.
- **Delete.** `message.delete {stream, message}`, any message in a chat or thread. The broker hides it (`deleted`), leaves it out of what agents read from then on, and tells agents that already had it to disregard it. A question panel is not a message and has no hold menu; it closes by its answer. The app keeps Undo in the message's place for five seconds and sends the delete after it.
- **Events.** A change to a message re-sends it on its stream with the same event id, the same kind (`chat.message`, `user.message`, `agent_message`) and its whole body, so every fold replaces it in place and no new kind is needed. `ChatMessage`, `UserMessage` and `AgentMessage` carry `marks {reactions [{emoji, by: human | coordinator | thread, thread, thread_title}], edited_ms, deleted, reply, forwarded_to {thread, thread_title, message}, forwarded_from, forwarded_from_title}`. `UserMessage.author` is `coordinator` for the coordinator's notes to a thread. Built in the broker and the iPhone app (2026-11-27); requests `message.react`, `message.edit`, `message.delete`, `message.forward`.
- **Coordinator notes in a thread** are messages with author `coordinator`; the apps fold a run of them into one line. No wire change.

## 20. The coordinator's computer (Dat, 2026-11-30: "the UI is like I am remote control Claude from my iPhone"; built)
Each project's coordinator runs on one of your own computers (ADR 0007), and you choose which. Boards: the New Project flow (UX), design system component 54.
- **The computer.** `Project.coordinator_machine` is the Machine id the coordinator runs on, empty until one is chosen or taken. `project.create` and `project.update` take `coordinator_machine`; empty on create lets the broker take the first computer that can host at the first turn, empty on update keeps the current one. The broker refuses a computer that is not approved, a capability node, and one with none of the coordinator's agents installed.
- **Which computers can host.** `Machine.can_host` says a computer can run a coordinator; when it can't, `host_blocker` is `capability` or `no_agent`. `Machine.hosted_projects` lists the projects whose coordinator runs there. The row goes out again on `fleet` when either changes.
- **State.** `Project.coordinator_state` is `ready` (its computer is connected), `away` (its computer is off) or `no_host` (no computer yet). The row goes out on `projects` when it changes. `moving` comes with the move of a project's records.
- **New Project** has a Coordinator row: the first computer that can host is filled in, a menu chooses another, an offline one can't be chosen, one computer shows no menu, and with none the row reads "Add a Machine" and Create is off.
- **Moving.** The Coordinator page (from Project settings) shows the computer and its state (Online, Offline), then Move To with the other computers that can host. Moving sends `project.update` with the new computer; the coordinator starts a new host session there. A project does not move while its computer is off.
- **Away.** While the coordinator's computer is off the chat's status line reads "linux-01 is offline" and your last message shows "Sends when linux-01 is back". Messages are stored and answered when the computer is back.
- **A computer for coordinators only.** `machine.decide` takes `role` (`computer`, `code` or `coordinator`) on approve and update; a capability node's role does not change. Add a Machine and the computer's page have a "Runs Threads" switch: off is the `coordinator` role, which takes no agent runs, sign-ins or model probes; its runs move to your other computers. Its tile shows the projects it hosts.
- **Asking the computer.** `relay.call {project, host_info}` reaches the project's computer through the broker and returns its `HostInfo` (machine, daemon version, harnesses, running turns), or `unavailable` with reason `no_host`, `away` or `timeout`. No screen uses it yet.
- **Not built yet:** the standby computer, moving a project's records, and the rest of component 54 (the Mochi row, the repositories list, the first messages).

## 7. Resolved questions

1. Thread hopping: a thread moves between runs at a checkpoint; parallel work on other computers is another thread.
2. Coordinator scope: one per project.
3. Talking to a thread directly: allowed, optional. Work still only starts in project chat.
4. Approvals (changed by Dat, 2026-11-27): agents do not ask permission for their steps; the Inbox and the chat cards are for questions (v1.31, section 16). What needs you is in the Inbox, in the project chat and in its thread, answered on whichever you are looking at. Before v1.30: every risky step was an approval, in the Inbox only.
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
- v1.16: moves as built (flatten on secret history, tar for plain folders, push_branch card over 200 MB, origin/HEAD fallback).
- v1.17: Codex login as built (expired code refreshes); OpenCode subscription-first logins (stale "API key only" line removed).
- v1.18: OpenCode as built; SuperGrok gap; per-wake key lease for an OpenCode coordinator host.
- v1.19: Gemini/Grok adapters via ACP permissions; P4 capability node rules; signed daemon self-update with rollback.
- v1.20: install without admin, per OS.
- v1.21: Apple app transport, sign-in, push and widget rules.
- v1.22: Project icon and color; Mac project sections move to toolbar tabs.
- v1.23: Coordinator thinking, tool calls and streamed replies in the project chat (`CoordEvents`); its text is the reply, post_message only for thread pointers.
- v1.24: Project memory: entries with kinds, versions and supersede; threads propose, the coordinator curates, rules only with your cite; one budgeted brief for every harness; project files folder planned.
- v1.25: Files in the apps: `files.*` requests, `file.changed` on `files:<project>`, uploads and chat attachments, versions, Trash, conflict copies you resolve.
- v1.26: Sub-threads you start and see as a tree; desktops belong to computers (standing sandbox, optional real screen) and you can control them from Machines; the coordinator answers short questions and delegates the rest.
- v1.27: Wire details from the UX draft: thread rows via `thread.list {parent}`, `parent_title`, desktop thumbnails at 1 fps, desktop titles and driver, broker hand-back after 120 s, held modifiers and key names, spawn refusal reasons.
- v1.28: No sub-threads (Dat): every thread is top-level with no links between threads in the apps; "New Thread" from a thread passes it as context only; an agent-started thread still reports back to that agent; no tree, counts or cascading stop.
- v1.29: Desktops as built: `sandbox:<machine>` and `run:<run>` ids, `desktop.changed` reasons including `booting`, drag with `to_x`/`to_y`, broker hand-back timer.
- v1.30: Approvals and decisions are answered in chat, the thread or the Inbox (Dat, replaces Inbox only); thread cards are live from the moment a thread starts; the live screen is watch-only with a steps list beside it (section 15). Section 14 updated to what is built.
- v1.31: Agents work on their own (Dat): policy allows by default, network is open, no approval cards for commands or connections; the Inbox and chat cards are questions (`ask_user`, one `Question` item on chat, thread and Inbox); a short settable list still confirms; threads are tagged inline in chat text.
- v1.32: One sign-in per harness, made from the app the way the CLI signs in, held by the broker and used on every computer (Dat): one refresher, computers get the short-lived token, per-machine sign-in only as a fallback; model lists come from each harness and are kept fresh (section 17).
- v1.33: Projects are a chat list (Dat): a Mochi avatar per project, last message, unread and open-question counts, pinned, muted and archived, live on a `projects` stream (section 18). Approved with the hub boards: a thread opens as a sheet; Details has no State row.
- v1.34: Short answers, threads one tap away, message actions (Dat, the Chat and Thread Audit): the coordinator answers in three sentences at most and summarizes one line per thread, thread posts are milestones of at most 280 characters, the plan's current step on the thread (`plan_step`), reactions (five emoji, agents too), reply, forward, edit and delete, each re-sending the message under its id with `marks` (section 19).
- v1.35: The coordinator's computer (Dat, ADR 0007): a project's coordinator runs on one of your own computers, chosen in New Project and moved from the Coordinator page; the chat says when that computer is off; a computer can be for coordinators only ("Runs Threads" off) (section 20).
- v1.36: Sign-ins stay on your computers (Dat, ADR 0007): a harness subscription sign-in is kept on the computer it was made on and reaches your other computers sealed for each one's key; the broker stores none; runs wait by name for a keeper that is off (section 17).
