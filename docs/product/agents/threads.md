# Threads

A thread is a piece of work with a goal; a run is one stretch of it on one worker.

## Threads and runs

A thread is a request with a deliverable: "benchmark this branch", "fix the failing test". It is temporary: it ends
when its goal is met. It shows ready for review when a turn leaves outputs, and you or the coordinator mark it done or
reopen it.

Each thread has an agent of its own ([agents.md](agents.md#agents)): its own run, its own harness session, its own
working copy. It can move to another worker, also in the middle of a turn, and lose nothing but the process
([placement.md](../infrastructure/placement.md#moves-and-checkpoints)).

A thread's working copy and its copy of the project's files stay on the worker between runs, so its next run goes
on where the last one stopped. They go when the project is deleted: each worker removes the folders of the
project's threads ([hosts.md](../infrastructure/hosts.md#deleting-a-project)).

Every run starts knowing where it stands: the thread and who asked, project memory, and the other threads.

## States

```mermaid
stateDiagram-v2
  [*] --> working: start_thread (placed)
  [*] --> paused: nothing fits (reason + fix)
  [*] --> needs_you: fits only a machine the project may not use (it asks)
  working --> working: turn ends (idle)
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
  a turn, which is when the apps show the project's Mochi at work. A turn ending raises the `thread.idle` wake.
- `review_ready`: idle with outputs to look at.
- `done` means **resolved** (by you, `ThreadAct resolve`, or the coordinator, `resolve_thread`), which closes the
  process. Script threads are the exception: their single run is the whole thread, so they end `done` by themselves.
- `paused` has a reason: `user` (you paused it; Resume goes on with what was open) or `no_computer` (nothing fits; the
  thread says why and how to fix it, e.g. "Pair a Mac to run Safari tests"). A thread that waits for a usage limit to
  reset, or for an agent sign-in with room, is paused as `no_computer` too, with that reason
  ([harnesses.md](../infrastructure/harnesses.md#usage-meters)).
- `failed` can be retried (`ThreadAct retry`: it goes on where it stopped, with all that was said and done).
- `ThreadAct stop` interrupts the running turn and keeps the session (turn end reason `interrupted`); refused between
  turns.

Run states (no app shows them): `queued`, `starting`, `running`, `handing_off`, `finished`, `failed`. A thread has at most
one live run. `handing_off` is how `run.moved` shows the run that a thread leaves; its record has ended by then.

The "2/5" in a thread's title is `Thread.plan_now` and `Thread.plan_total`, kept from the latest checklist (an agent's
`post_progress`, or the harness's own plan): `plan_now` is the step in progress, else the number done. When they
change the broker sends `thread.state` on the chat stream (`card:<thread>`), so the thread's row moves without opening
it. `Thread.plan_step` is the text of the step in progress (else the last one done): the line under the thread's name
in every list and beside its Mochi on the Lock Screen (contract 19). A thread's plan comes from its latest `plan`
event; client-core stamps each step with the time of the first plan event that showed it done (`StepVm.done_ms`,
cleared if it goes back), for when each step was done.

Without such a step the line is `Thread.latest`. While the agent works it is the name of its last tool call. Once its
turn is over, or the thread is paused, resolved or failed, it is the first line of what the agent said last, at most 140
characters. An agent's words arrive in pieces, so they are not the line before that. The coordinator's state board has
the same line ([coordinator.md](coordinator.md)).

A thread is on two streams, its own and the chat's, and an app keeps the record with the latest `updated_ms`. So each
change of a thread has a later time than the change before it, also when the two came in one moment.

## Messages: reactions, replies, forwards, edits, deletes

Every message in the project chat or a thread (`chat.message`, `user.message`, `agent_message`) can be changed after
it is sent (contract 19). Code: `project/chat/`.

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
  agent arrives quoted as "Forwarded from …") or starts a thread with it as the goal, named after its first sentence.
  The original gets `forwarded_to {thread, thread_title, message}` for its latest forward, the copy `forwarded_from`
  and `forwarded_from_title` ("project chat" or the source thread's title). A thread holds one copy of a message,
  under the id `fwd:<message>`: forwarding it there again delivers it again and adds no second copy. The
  coordinator forwards with `forward_message {message, thread}`.
- **Edit.** `message.edit {stream, message, text}`, your own messages only. It sets `edited_ms` and sends every
  agent that had the message a correction ("Correction: the person edited their message …"): the thread it was
  written in, each thread it was forwarded to, each thread started for it (by the coordinator, or by you forwarding
  it as a new thread), and the coordinator as a `message.edited` wake. A copy in a thread is rewritten in place; a
  thread started for the message keeps its first row as it was sent and gets the new words as a copy on its page,
  marked edited and "Forwarded from project chat". [Who is told](#who-is-told-of-an-edit-or-a-delete) has the
  rest.
- **Delete.** `message.delete {stream, message}`, any message. The text and reactions are cleared and `deleted` set,
  on every copy too, the message is taken out of the first row of each thread started for it, and the agents that
  had it are told to disregard it (`message.deleted` wake for the coordinator). The apps keep Undo in its place for
  five seconds before sending the delete.
- **Short posts.** `message_coordinator` refuses a post over 280 characters and tells the agent to put the details in
  a document in a pull request and post one line; a thread posts milestones only (started, needs you, blocked, done).
- **How it started.** A thread's stream opens with one `thread.origin` event (id `origin`, contract v1.83): who
  started it (`coordinator`, `you`, `schedule`, or nothing when another thread did) and, when the coordinator did,
  the person's own chat messages it was started for, each with its text and files as they were sent. The apps draw
  it as the page's first row, and the agent's first prompt is the brief followed by those words as they read when
  the run starts (`project/threads/started.go`): an edited message with its new text and the line "They edited
  these words after sending them: where the brief says otherwise, their words win", a deleted one left out. A
  thread you started by forwarding a message has that message as its goal, and its first prompt adds the new text
  when you edited it since. The coordinator names the messages in `start_thread`'s `messages`; with none named it
  is the message the coordinator is answering.
- **Relays.** A message between the coordinator and a thread shows on both sides (contract 19, v1.48). A thread has
  the coordinator's message as a `user.message` with `author: coordinator` (a gray bubble with the project's name under
  it) and its own `message_coordinator` text as a `relay` event ("Sent to the project"); the chat has the thread's post
  under the thread's name and the coordinator's `message_thread` text as a `relay` event with the thread's id and
  title ("Told Fix currency"), on a curve under the coordinator's words. In every app a relay is one line that unfolds to
  what was sent, in the chat with Open Thread ([Chat and thread parts](../design/design_system/04_components_and_assets.md#chat-and-thread-parts)).

### Who is told of an edit or a delete

`project/chat/edits.go` finds every thread that got the message, each once: the threads whose stream holds its copy
(`fwd:<message>`), the thread its `forwarded_to` names, and the threads whose `thread.origin` names it
(`Hub.StartedFor`). The thread the message was written in is told as before.

| The thread is | What happens |
| --- | --- |
| At work or between turns (`working`, `needs_you`, `review_ready`) | It gets the correction as your message, which starts a turn if it is idle |
| Waiting for a run that is placed and not yet started | The correction waits like any message, and the agent begins with it |
| Paused, resolved or failed | Nothing is delivered: an edit never starts work again. Its copy is still rewritten, or cleared on a delete |

The coordinator's wake then names both groups, so it neither repeats the change nor loses it: "The server already
told the threads that had it: [Paint the page](thread:th_…)", "Not told, because they are finished or paused:
[Plan the launch](thread:th_…) (done)", or "No thread had this message from the server". Its brief tells it never
to forward or retell the change to the threads named as told, and to act only on what is left: a thread it briefed
from the old words in its own retelling, a thread left alone that should still know, or a plan the change alters.

A message to a thread that has never run starts it with its goal and the person's words first, then the message
(`Hub.Deliver`), so a note sent while a thread waits for a computer never takes the place of what the thread is for.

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

The daemon makes the steps (`worker/daemon/workplace/steps.go`) and sends a computer step with its screenshot
inside; the broker numbers it, stores the screenshot in the project's blobs (`step-<thread>-<index>`) and clears it
from the event. Steps are never compacted (each has its own id), so they and their screenshots last as long as the
thread. `thread.steps {thread, after, limit}` pages them oldest first (default 200, at most 500);
`GET /v1/threads/{id}/steps/{index}` serves a step's screenshot to a signed-in app. Each computer step also updates
the run's `ScreenInfo` (`step_label`, `step_index`) for the live screen's caption.

Every app draws the list from the shared core's steps view (`Core::steps`, `apps/shared/client-core/src/steps.rs`): it
pages `thread.steps` 200 at a time from the last index it holds and folds the live `step` events of the thread's
stream in by index, so a replay and a page never double a row. A row is the index, kind, label, why, status, time,
whether it has a picture, and the tool call it came with. A computer step unfolds to its picture; a picture that is
gone (404) leaves the step's words ([apps](../apps.md#a-thread)).

## Threads that start threads

Every thread is an ordinary, top-level thread: its own name in the chat and its own row in Threads. The apps never show which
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
