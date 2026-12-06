# Threads, runs and placement

## States

```mermaid
stateDiagram-v2
  [*] --> working: start_thread (placed)
  [*] --> paused: nothing fits (reason + fix)
  working --> working: turn ends (idle, no live dot)
  working --> review_ready: turn ends with outputs
  working --> needs_you: turn ends with a question open, sign-in, confirmation wait
  needs_you --> working: answered
  working --> paused: you pause / a limit
  paused --> working: resume / fits again / limit reset
  working --> failed: turn error, run failed
  review_ready --> done: resolve
  working --> done: resolve
  failed --> working: retry / reopen / a new message
  done --> working: reopen / a new message
```

- `working` covers both "in a turn" and "idle between turns". `Thread.active` (`threads.in_turn`) is true only during
  a turn, which is what the live dot and the three dots show. A turn ending raises the `thread.idle` wake.
- `review_ready`: idle with outputs to look at.
- `done` means **resolved** (by you, `ThreadAct resolve`, or the coordinator, `resolve_thread`), which closes the
  process. Script threads are the exception: their single run is the whole thread, so they end `done` by themselves.
- `paused` has a reason: `user` (you paused it; Resume carries the last summary) or `no_computer` (nothing fits; the
  card says why and how to fix it, e.g. "Pair a Mac to run Safari tests").
- `failed` can be retried (`ThreadAct retry`: placed again with "Continue where you stopped" and the last summary).
- `ThreadAct stop` interrupts the running turn and keeps the session (turn end reason `interrupted`); refused between
  turns.

Run states (Details only): `queued`, `starting`, `running`, `handing_off`, `finished`, `failed`. A thread has at most
one live run.

The card's "2 of 5" is `Thread.plan_now` and `Thread.plan_total`, kept from the latest checklist (an agent's
`post_progress`, or the harness's own plan): `plan_now` is the step in progress, else the number done. When they change
the broker sends `thread.state` on the chat stream (`card:<thread>`), so the card moves without opening the thread.
`Thread.plan_step` is the text of the step in progress (else the last one done): the thread's status line and the
second line of its row in Threads (contract 19).

## Questions

What reaches you from a thread is a question (contract 16), never a request to approve a routine step. Code:
`services/internal/project/inbox/questions.go`.

| Source | How | Shape |
| --- | --- | --- |
| Agent | `ask_user {questions[1-4], allow_text}`: each `{question, header, options[2-4]{label, detail}, recommended, multi}` | `from: agent` |
| Coordinator | `request_decision {question, options, recommended}` (or `questions` in the same shape) | `from: coordinator` |
| Policy | A step on the short list ([security.md](security.md#approvals-and-policy)) waits on its approval and shows as a question with `action`, `detail` and the options Allow and Don't allow; the approval carries `question` so the apps draw only the question | `from: policy` |

- **One item, three places.** `question.asked` with id `q:<id>` on `chat:<project>`, `thread:<id>` and `inbox`;
  `question.answer {id, answers[{chosen[], text}], from: chat | inbox | thread}` from any of them; the first answer
  wins and `question.answered` folds every copy (with `answered_from` and `answered_by`). `question.list` returns the
  open ones. Allowing a production confirmation needs the passkey.
- **Asking doesn't stop the work.** `ask_user` waits up to 2 minutes (`-question-wait`) and returns the answers, or
  `{pending: true}`; the agent goes on with what does not depend on it, and the later answer reaches the thread as your
  message (trust `human`). A thread is `needs_you` only when its turn ended with a question open. Resolving a thread
  closes its open questions (`state: closed`).
- **Pushed** to the native apps as "Question · \<thread\>", category `question`, never with the question's text.
- `message_coordinator {question: true}` still works for one release: a one-line question answered in your own words.

## Messages: reactions, replies, forwards, edits, deletes

Every message in the project chat or a thread (`chat.message`, `user.message`, `agent_message`) can be changed after
it is sent (contract 19). Code: `services/internal/project/chat/`.

- **One id, the whole body.** A change re-sends the message on its stream with the same event id, the same kind and its
  whole body, so every client's fold replaces it in place; the broker's own readers fold the same way
  (`eventlog.Fold`) and leave deleted messages out (`eventlog.Deleted`). What changed is in `marks`: `reactions`,
  `edited_ms`, `deleted`, `reply`, `forwarded_to`, `forwarded_from`.
- **Reactions.** Five emoji: 👍 ❤️ ⚠️ 🎉 👀. `message.react {stream, message, emoji, on}` adds or takes back yours.
  Agents react with the `react {message?, emoji}` tool (default: the latest message from you or the coordinator in
  their thread); the coordinator with `react` on the chat (default: your latest message). Reactions on a message read
  to agents as ` (reactions: 👍 by you)` after it; your reaction never starts a turn.
- **Reply.** `chat.send` and `thread.send` take `reply_to`; the broker fills `marks.reply {message, author,
  author_name, excerpt}` (the first line, at most 120 characters) and the agent reads `(Replying to …: "…")` before
  your text. A reply in the chat to a thread's post also goes to that thread, word for word, marked as forwarded.
- **Forward.** `message.forward {stream, message, thread | new}` copies the text unchanged into a thread (a post by an
  agent arrives quoted as "Forwarded from …") or starts a thread with it as the goal. The original gets
  `forwarded_to {thread, thread_title, message}`, the copy `forwarded_from` and `forwarded_from_title` ("project chat"
  or the source thread's title). The coordinator forwards with `forward_message {message, thread}`.
- **Edit.** `message.edit {stream, message, text}`, your own messages only. It sets `edited_ms`, updates a forwarded
  copy, and sends the agents that had it a correction ("Correction: the person edited their message …"): the thread's
  agent as your message, the coordinator as a `message.edited` wake.
- **Delete.** `message.delete {stream, message}`, any message. The text and reactions are cleared and `deleted` set,
  the forwarded copy too, and agents that had it are told to disregard it (`message.deleted` wake for the
  coordinator). The apps keep Undo in its place for five seconds before sending the delete.
- **Short posts.** `message_coordinator` refuses a post over 280 characters and tells the agent to put the details in
  a file with `report_output` and post one line; a thread posts milestones only (started, needs you, blocked, done).
- **Relays.** A message between the coordinator and a thread shows on both sides (contract 19, v1.48). A thread
  has the coordinator's message as a `user.message` with `author: coordinator` ("From the coordinator") and its own
  `message_coordinator` text as a `relay` event ("Sent to the coordinator"); the chat has the thread's post under
  its connector and the coordinator's `message_thread` text as a `relay` event with the thread's id and title
  ("Sent to Fix currency"). The apps draw each as one quiet line that opens in place (design system 62).

## Pull requests and changes

A thread working in the project's repository starts from its integration branch, `zeus/integration`
([ADR 0009](../engineering/adr/0009-git-is-the-source-of-truth.md)): the run's daemon fetches it into the fresh worktree (`RunAssigned.base_branch`), and
`open_pull_request` without a `base` targets it. The coordinator merges those pull requests there itself
([coordinator.md](coordinator.md#what-it-does-and-cannot-do)); merging into the default branch stays yours, as below. Pull requests
replacing `report_output` files is not built yet.

A pull request is a chip in the sentence that names it, a thread's unpushed work is a chip under its last message, and
both open one page (contract 21). Code: `services/internal/project/forge/`, requests in `project/side/git.go`.

- **Naming.** Agents write `[#142](pr:<owner>/<repo>#142)` (their briefs say so); an address on the code host counts
  too. Before an agent's message is stored, a link to a pull request that is not the project's own becomes a plain link
  (`forge.Links`). The project's own are those on its repositories and those its threads opened.
- **Following.** The first time a stream names a pull request, the broker reads it, keeps it (`pull_requests`, and
  `pull_request_streams` for the streams that name it) and sends `pr.changed` (id `pr:<repo>#<number>`) there. It is
  sent again, to every one of those streams, whenever what GitHub says differs. Open and draft ones are asked about
  every `-pull-poll` while an app has such a stream open and every `-pull-idle` otherwise; merged and closed ones stop.
- **Checks.** Check runs and commit statuses on the head become `passed`, `failed`, `running` or `none`. They are read
  with a token of their own, so when the GitHub App may not read checks everything else still works: the summary is
  `unknown`, `pr.checks` answers `denied`, and the broker asks again after ten minutes.
- **The page.** `pr.get` asks GitHub now. `pr.files` reads a page of files with their patches (each cut at 400 KB, at a
  line end) and `pr.checks` the checks; neither is stored.
- **Integration.** `integration.get` says how many commits the integration branch is ahead of the default branch and
  which pull request between them is open; `integration.propose` opens it ("Integration into main"), or answers the
  open one. The web app shows both on the coordinator's page and opens the pull request's page to merge it.
- **Merge.** `pr.merge {head_sha}` is an app request only, and the only way into the default branch. The broker asks GitHub first and refuses with a reason when
  the pull request is not open (`not_open`), a check failed or runs (`checks_failed`, `checks_running`), the head is not
  the one you looked at (`head_moved`), or GitHub says no (`blocked`). With checks `unknown` GitHub's own branch rules
  decide. A production project needs a fresh step-up. Merges and refusals are audited.
- **A thread's changes.** When a turn is saved, the daemon counts the work against the commit the thread started from
  (`Thread.changes`) and puts the files, with secrets redacted, in the checkpoint as `changes.json`. `thread.diff` asks
  the thread's computer (`DiffGet`, answered with `DiffReport` within 20 s) and falls back to that file, so the page
  works with the computer off: `source` is `live`, `saved` or `none`.
- **Quotes.** `thread.send` takes the lines you held, `quote {path, start_line, end_line, side, text}`. The message
  keeps them and the agent reads them above your words.

## Steps

A thread has one ordered list of what its agents did (contract section 15): a `step` event (id `step:<index>`) for
every computer action and every finished tool call, numbered by the broker from 1 across all the thread's runs.

| Field | Computer step | Tool step |
| --- | --- | --- |
| `label` | "Look at the screen", "Click (300, 230)", "Right-click …", "Type “…”", "Press ctrl+s", "Scroll down" | The tool's title ("Edit revenue.sql", "Run npm test") |
| `why` | The agent's reason (the computer tools' `why`) | Empty |
| `detail` | Typed text or keys, or the error | The harness's tool name |
| `x`, `y` | Where it acted | 0 |
| `screenshot_blob` | The screen after the action | Empty |
| `status` | `done` or `failed` | `done` or `failed` |

The daemon makes the steps (`daemon/runner/tools.go`: `addStep`, `toolStep`) and sends a computer step with its screenshot
inside; the broker numbers it, stores the screenshot in the project's blobs (`step-<thread>-<index>`) and clears it
from the event. Steps are never compacted (each has its own id), so they and their screenshots last as long as the
thread. `thread.steps {thread, after, limit}` pages them oldest first (default 200, at most 500);
`GET /v1/threads/{id}/steps/{index}` serves a step's screenshot to a signed-in app. Each computer step also updates
the run's `ScreenInfo` (`step_label`, `step_index`) for the live screen's caption.

## Placement

The coordinator states **needs**; `services/internal/project/placement` (pure) picks the machine and harness.

```
needs = { kind: computer|code|capability, os?: macos|linux|windows, apps?: [...], env: dev|staging|prod,
          repo?: owner/name, secrets?: [...], prefer?: [machine names], runtime?: sandbox|host }
```

**Filter:** approved and online; role fits the kind (`code` work runs on `code` or `computer` machines, `computer`
work only on `computer`, `capability` only on nodes); allowed for the project (`Project.machines`, empty = all) and
environment; OS and apps match; holds every named secret (a credential counts as held on every machine its scope
allows); has a harness that is allowed there, matches the thread's fixed harness if any, and has room (parallel cap,
the meter of what that computer runs it on not at its limit, spend cap on a key); Gemini CLI and the computer-use
agent only where the computer's sign-in row says it has their key ([agents.md](agents.md#what-the-broker-sees)); for
scripts, can sandbox or allows host scripts; fewer than `capacity` runs mid-turn (default 4). The computer-use agent
is offered only for `computer` work, and the script runner only for schedule scripts.

**Rank:** preference (`needs.prefer`: the machine the thread last ran on comes first, so a resume keeps its native
session; then what the coordinator passed, e.g. from an `@mention` in your message; a schedule's pinned machine) >
already has the repo > idle > least busy > a `code` machine over a `computer` one for code work > name. A project's
`machines` list is a hard filter, not a preference.

**Nothing fits:** the thread is `paused` with the most common reason and its fix. Paused threads are tried again
whenever a place may have opened: a machine joins or changes scope, a turn ends, a run ends or is lost, a thread is
paused or resolved, a computer's sign-in rows change, or a limit resets. Reasons and fixes include "No worker has a
Gemini key" ("Set GEMINI_API_KEY in a worker's daemon environment"), "No agent login has room right now" ("It starts
when a limit resets") and, for a missing secret, "Add \<names\> in Connections".

Every placement is a `run.placed` event in thread Details ("Running on mac-mini · idle"). Machine and harness names
stay out of the chat and the thread body.

## Moves and checkpoints

A thread moves to another machine **between runs**; a running sandbox is never migrated live.

When moves happen today:

- the machine misses two heartbeats (30 s) and stays away for `-move-after` (default 1 minute) without a break: coming
  back and leaving again starts the wait over;
- you remove (revoke) the machine;
- a credential the run holds is revoked (a connection included).

A run mid-turn is marked `failed` and the thread is placed again (avoiding that machine) with "You are continuing on
another computer", the last summary and the checklist. A run between turns just closes; the next message starts on
another computer.

**One active run per thread.** A thread never has two runs that are queued, starting, running or handing off:
`Hub.Place` does nothing while one exists, and the `runs_one_active` unique index refuses a second one. A run that is
`finished` or `failed` never changes state again (`SetRunState` matches no row for it).

**A message while the run's computer is away** (its socket dropped, and `-move-after` has not passed) is held for that
run (`threads/held.go`), not placed as a second run. It goes in when the computer is back and a heartbeat lists the
run, moves with the run when the computer stays away (the new run's prompt ends with it), or starts the next run when
this one ends. Pause and resolve drop it; it stays in the thread. Held messages are in the broker's memory, so a
broker restart forgets them ([gaps.md](../engineering/gaps.md)).

**A run lost in a daemon restart.** A daemon that dies takes its harness processes with it. When it is back before
`-move-after`, its runs do not move, and it no longer has them. Each heartbeat therefore also checks the other way
(`threads/lost.go`): a run the broker shows as `running` that two heartbeats in a row did not list is lost. Mid-turn,
or with a message held, it is marked `failed` and the thread is placed again from its summary and checklist, on the
same computer when it fits (which resumes the harness session), with the line "`<computer>` restarted, so this run
started again from where it stopped". Between turns it just closes.

These rules are model-checked in [`formal/Runs.tla`](../engineering/formal/README.md). Details shows "Moved from linux-02 to mac-mini" (`run.moved`) and the chat gets one plain note.

**Checkpoints** carry the work (`services/internal/daemon/checkpoint`, `services/internal/project/threads/checkpoints.go`):

1. At every turn end the daemon archives the thread's folder: a git worktree becomes a work-in-progress commit of
   tracked and untracked, non-ignored files, carried as a git bundle against the base commit; a plain folder is a tar.
   Secret files are left out ([security.md](security.md#checkpoints)); if the branch's own history holds a secret,
   the work is flattened onto the base.
2. It uploads the archive (`PUT /v1/checkpoints/{run}` on the daemon listener). The broker seals it per project and
   keeps the latest 3 per thread. Over 200 MB (`-checkpoint-max`) it refuses (413) and puts a `push_branch` card in
   the Inbox; allowing it pushes `thread/<id>` to origin and the checkpoint points there.
3. A run that starts on a different machine gets the checkpoint in `RunAssigned` and restores it first (fetch the
   bundle, step back one commit so the changes are uncommitted again). If restoring fails, it starts from
   `origin/HEAD` with the checklist and summary in the prompt and a quiet line in the thread.
4. Checkpoints are deleted 7 days after the thread is resolved (`-checkpoint-keep`).

Nothing is pushed to origin except through an approved `push_branch` or the agent's own (approved) `git push`.

Thread history and state live in the broker, never on a machine, so a move loses nothing but the process and, for
computer threads, the desktop.

## Sessions talking to each other

Every thread is a **session** other threads in the project can find, message, spawn and wait on
(`services/internal/project/sessions/`, agent tools `sessions_*`). A session card is the thread (id = thread id);
capability nodes appear as `n_<machine>` cards.

| Tool | Does |
| --- | --- |
| `sessions_list` | Visible sessions with title, state, environment, kind. Visibility: `tree` (own thread tree), `env` (same environment, default) or `project` (`Project.session_visibility`) |
| `sessions_describe`, `sessions_history` | One session's details; its recent messages (cut at 4000 characters) |
| `sessions_send` | `notify` (no reply, delivered at the next turn boundary), `ask` (reply expected; waits up to 300 s, else `pending` and a later `reply_to` message), `steer` (into the running turn; only the coordinator, the thread that started it or you) |
| `sessions_spawn` | Start another thread ([limits below](#threads-that-start-threads)); the coordinator gets `thread.spawned` |
| `sessions_wait` | Returns at once; the broker wakes the waiting thread with the first result or a timeout notice |

Every send wakes an idle session. A message to a resolved or failed thread is stored and shown (result `stored`).
Inbound rules, trust labels and loop limits are in [security.md](security.md#sessions-talking-to-each-other).

## Threads that start threads

Every thread is an ordinary, top-level thread: its own card in chat and row in Threads. The apps never show which
thread started another (`Thread` has no parent on the wire).

| Started by | How | What carries over |
| --- | --- | --- |
| You, from a thread's menu (New Thread) | `thread.spawn {from_thread, goal, title?, needs?}`, answered with `ThreadDetail`. The title defaults to the goal's first sentence, needs to the project's | The source thread's title, goal and latest summary go into the new brief as context; nothing reports back. The coordinator gets `thread.spawned` |
| You, from a project's Overview (New thread) | `thread.spawn {project, goal}` with no `from_thread`: the first message you type is the goal, answered with `ThreadDetail` | Placed and named like any thread; the coordinator gets `thread.spawned` ("the person started this thread from the Overview") |
| An agent | `sessions_spawn` (`context: fork` adds the same context) | The broker keeps the starter internally: the result reaches it once when the new thread finishes, `sessions_wait` waits on it, and only it may steer |
| The coordinator | `start_thread` | Nothing; it reads threads like any other |

- **Limits for agents.** A chain of threads starting threads is at most 3 long, and one thread may have at most 8 open
  threads it started (open = not done or failed). Past either, `sessions_spawn` is refused `forbidden` with
  `ErrorInfo.reason` `depth` or `per_thread` and `counts` (`depth` or `open`, and `limit`), and the agent is told to do
  that part itself.
- Threads are independent: pausing, stopping or resolving one never touches the threads it started.

## Schedules

`services/internal/project/schedules` (the service; it reaches the rest of the broker through its `Host` interface),
`services/internal/project/cronexpr`. A schedule is a trigger, an action, where
it runs, a grant and a policy:

| Part | Fields |
| --- | --- |
| Trigger | `cron` (5 fields, in `tz`), `every` (`15m`, `6h`) or `at` (one RFC 3339 time) |
| Action | `kind: agent` with a `goal` (opens a thread labeled "Scheduled · Every day 08:00"), or `kind: script` with a command run in the repo, a `timeout_s` (default 600) and a `runtime` |
| Where | `env`, optionally a pinned `machine` |
| Grant | `secrets`, `egress` hosts, `commands` |
| Policy | `overlap` (skip, queue, replace, allow), `catchup` (none, latest:1h, all:6h), `retries` on infrastructure failure (default 2), `notify` (always, on_failure, never, digest) |

- A schedule is active as soon as it is made, in every environment, whoever made it; one the coordinator makes also
  shows in the project chat (`schedule.created` on `chat:<project>`), where you can pause it. An update keeps a paused
  schedule paused. Only you can delete one.
- The broker ticks every second and claims due rows with `FOR UPDATE SKIP LOCKED`; runs due on the hour get up to a
  minute of random delay (`-schedule-jitter`).
- Unattended runs never wait on you: a step that would confirm with you (the short list in
  [security.md](security.md#approvals-and-policy)) is refused at once, with a line in the run's log and no card.
- Run states: `queued`, `running`, `succeeded`, `failed`, `timed_out` (exit 124), `missed`, `skipped`. Script output
  is the run's log in the schedule's history; agent runs link to their thread. Events go on `schedules:<project>`.
- `schedule.list` with no project lists every project's schedules (the Schedules tab): the broker's own and those of
  each computer that holds projects (`Routed.everywhere`). Each listed schedule
  carries its last 14 runs newest first, without logs (`recent`, for the run history bars and the agenda), and its
  fire times over the next two days, at most four (`upcoming_ms`); a paused schedule has none, and carries when it
  was paused (`paused_ms`, kept across edits, cleared on resume).
- A thread's plan comes from its latest `plan` event; client-core stamps each step with the time of the first plan
  event that showed it done (`StepVm.done_ms`, cleared if it goes back), for when each step was done.
