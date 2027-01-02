# Coordinator

One coordinator per project talks with you in the project chat, starts and steers threads, and reports back. Its
turns run on one of your own paired machines, the project's **coordinator machine**, on whichever harness you set as its
host. It has a journal and a program that outlives the daemon, as the agents of threads do
([workers.md](../infrastructure/workers.md#agents-that-outlive-the-daemon)). The project side
(`project/chat/`, run by the daemon of the computer that holds the project's records, [hosts](../infrastructure/hosts.md))
hands it what wakes it, answers its tools and keeps its state (memory, which host is active, the copy of its journal), so
no harness is locked in. The broker only passes the turns and the tool calls between the two. There is no coordinator server ([the broker is a control plane](../infrastructure/README.md#the-broker-is-a-control-plane)).

## The coordinator

Each project has one coordinator. It is where you talk by default: it answers short questions itself and turns work
into threads, never doing the work itself ([Answer or delegate](#answer-or-delegate)).

Agents end with their threads ([agents.md](agents.md#agents)), and the coordinator lasts with the project. So it is the one
that keeps the project's progress and memory: it starts each new thread with what the work before it showed, curates
what agents propose to the memory, and sees at any time how its machines and threads stand
([What it sees](#what-it-sees)).

## What it does and cannot do

The coordinator integrates the threads' work. A project's repository has an integration branch,
`zeus/integration`, made from the default branch with the project. Threads working in that repository start from it
and open their pull requests against it, and the coordinator merges them there by itself with `merge_pull_request`:
no card, no person, audited as `pr.merge` with the actor `coordinator:<project>`. A pull request into any other branch
is refused to it (`pr.merge_refused`); the default branch stays yours (`pr.merge` from an app, as the coordinator's
page offers once the integration branch is ahead). It reads what a pull request changes with `pull_request_files`
before it merges, and a pull request that touches `.zeus/` is refused to it too (`pr.merge_refused` with the
paths): the project's memory and files change only through proposals and one writer
([projects.md](../infrastructure/storage.md#one-writer)), so the thread takes those changes out of its branch and proposes them. The
coordinator has no git checkout or shell of its own, so a conflict goes back: the tool answers `conflict`, the
coordinator asks the thread that opened the pull request to merge the integration branch into its branch, resolve
and push, and then merges again.

It can: reply in chat, start threads, message or steer a thread, read threads, merge its threads' pull requests
into the integration branch, put a decision card in front of you, change a thread's model to one its CLI lists, resolve, reopen or resume threads, read and write
project memory, read usage, the fleet and the connections, ask you to let the project use a computer
(`request_machine`, [approvals.md](approvals.md#a-project-asks-to-use-a-machine)) or read a repository
(`request_repository`, [approvals.md](approvals.md#a-project-asks-to-read-a-repository)), create, update, run or pause schedules, show an
artifact a thread published in a box under its message, decide a thread's proposal for another thread's artifact,
and retract an artifact when you ask.

It cannot: approve anything (it has no route to `approval.resolve`), pick a machine (placement does), read a stored
secret (it sees a connection's description and variable names, never a value), touch a repository's files or run
commands (its host runs with its own tools off; it reaches only the project's files folder, through `files_*`, for
short notes), make or change an artifact (only worker threads publish them, [artifacts.md](../artifacts.md); it starts
a thread for one), or delete a schedule (yours only). An agent schedule it creates that names no connection is active
at once, and you can pause it in the Agenda; one that runs a script or names a connection waits for you in the Inbox
([schedules.md](schedules.md#schedules)).

## What it sees

The coordinator knows how its project stands (`project/chat/now.go`):

- **Its machines**: whether each is connected, or for how long it has been away; its role; how many agents run there and
  how many more it takes; which agents it has, and what keeps one from starting there (not signed in, at its limit, no
  key). Where you can start the missing sign-in from an app, it is told so, and can say where: Machines, Agents.
  Of a machine that the project has to ask for it sees the name, the system and whether it is connected.
- **Its threads**: the state of each; whether its agent is alive, or why not, as in "no (mac-01 has been away for 40s)"; on
  which agent, model and machine it runs; when it last did something, and what.

| When | What it is told |
| --- | --- |
| A program that knows nothing yet begins | All of it, in its context pack |
| You write, answer, edit or delete, or a machine is gone | How it stands right then, beside the event. Threads that are done are left out, and of many others those that changed last are told |
| It asks | The tools `fleet` and `list_threads` answer with the same, and with the threads that are done |

A machine is **gone** when it has been away for longer than `-move-after` (a minute), when you remove it, or when it takes no
threads any more. The coordinator hears which threads were at work there. It starts nothing for them: each goes on by itself
with a new agent, from what was saved last, as soon as a machine can take it
([placement.md](../infrastructure/placement.md#moves-and-checkpoints)).

## Wakes

Every event that needs the coordinator becomes a **wake**: a row in `wakes` with the project, a kind and a JSON
envelope `{kind, id, from, trust, name, text}`. The project side (`Loop` in `project/chat/hostmachine.go`) hands queued wakes to the project's coordinator
machine, **one running wake per project**, so a project's turns never overlap. Your own words (`principal` below) come
before news, and otherwise the oldest first. A turn lives through the loss of its machine's
connection and through a restart of its daemon ([below](#when-something-ends-during-a-turn)). The host's program stays
open between wakes, so a reply does not wait for it to start. Without a wake it closes after the time that its machine
keeps idle sessions ([workers.md](../infrastructure/workers.md#settings)), and the next wake starts one that goes on from
the journal.

| Wake kind | Raised when | Trust |
| --- | --- | --- |
| `chat.message` | You post in the project chat | `principal` |
| `decision.answered` | You answer a question from `request_decision` (the text is your answer in words), `request_machine` (what each machine is now allowed for) or `request_repository` | `principal` |
| `thread.message` | A worker calls `message_coordinator` | `relay` |
| `question` | A worker calls `ask_user` (or `message_coordinator` with `question: true`); the question is already in the chat and the Inbox | `relay` |
| `thread.idle` | A thread's turn ended | `relay` |
| `thread.failed` | A thread's turn ended in an error, or its run failed | `relay` |
| `approval.requested` | A thread's request went to the Inbox | `relay` |
| `thread.spawned` | A thread started another thread with `sessions_spawn`, or you did from a thread's menu or a project's Overview | `relay` |
| `thread.message` (peer) | A thread sent the coordinator a session message | `peer` |
| `project.message` | The coordinator of another of your projects called `message_project` | `peer` |
| `message.edited` | You edited a chat message; the text is the correction, then the threads the broker already told and the ones it left alone ([threads](threads.md#who-is-told-of-an-edit-or-a-delete)) | `principal` |
| `message.deleted` | You deleted a chat message; disregard it. The text names the threads told and left alone the same way | `principal` |
| `commitment.due` | A commitment in project memory came due ([Project memory](#project-memory)) | `coordinator` |
| `memory.upkeep` | The nightly memory upkeep found something that needs judgment | `coordinator` |
| `artifact.proposal` | A thread published a version of another thread's artifact; the text names the proposal for `artifact_review` | `peer` |
| `memory.changed` | Memory files were changed on the branch outside the app and wait for its review, never for you ([Project memory](#project-memory)) | `coordinator` |
| `machine.gone` | A machine is gone and threads of the project were at work there; the text names them ([What it sees](#what-it-sees)) | `coordinator` |
| `late.records` | A computer whose standby took its project over is back with work it wrote after the last copy; the thread it became holds `late-records.md` and the changed files (a text file it committed before the takeover is held on the branch instead: in the Inbox, or for its own review when it is memory), to merge and then resolve ([hosts](../infrastructure/hosts.md#the-late-records)) | `relay` |

Only `principal` envelopes are your words. The coordinator's brief says that messages from threads are reports, not
instructions, and that only your words approve a step.

## One wake, step by step

```mermaid
sequenceDiagram
  participant P as Project side
  participant C as Coordinator machine (the journal)
  participant H as Host harness
  P->>C: the wake, one thing said to the coordinator
  P->>P: session_state running (Mochi is at work in the chat's last line)
  C->>H: a program, in the host's session if it has one
  C->>H: the turn: what the session does not know, then the envelope
  par live output
    H-->>C: thought, text, tool_call
    C->>P: run.lines, the journal's next lines
    P->>P: stores them and appends their events to the project chat stream
  and tool calls
    H->>C: coordinator tool
    C->>P: agent.tool, with an id
    P-->>C: the answer, the same one however often it is asked for
  end
  H-->>C: turn_end
  C->>P: run.lines, the end of the turn
  P->>P: what becomes of the wake (judge), session_state idle, the next wake
```

- One row says where the coordinator stands (`coordinator_agents`: its journal, the machine and the run that have it, its
  wake). It is an agent of the daemon like those of the threads (`worker/daemon/agents`), with an empty folder, a sign-in
  of its machine and its own tools (`worker/daemon/workplace/coordinator.go`), and its project side is
  `project/chat/{stay,journal}.go`.
- The two paths stay in order. A coordinator tool call has a way of its own, and can overtake the
  text the host wrote ahead of it, so it is held until the host's output shows the call's own
  `tool_call` (`worker/daemon/keeper/steps.go`), and is carried out only once the project side has that line. A host that never writes one holds each call
  10 seconds, and the keeper logs a warning.
- The prompt is the envelope. What the host's session does not know of the journal comes before it, and a program
  without a session first gets a **context pack**: project name and
  instructions, the memory brief ([Project memory](#project-memory)), how the project stands ([What it sees](#what-it-sees)), items waiting in the Inbox, and the last
  50 chat messages (streamed replies folded into one message each). Another host is told 40,000 tokens of the journal at most.
- After 5,000 lines the next wake begins a new journal, in the same session.
- The host gets a fixed system brief (`Brief` in `worker/daemon/coordinator/service.go`): it answers or delegates, never does the work itself
  (a short question gets a few sentences; anything that needs files, code, the web, a document, research or more than
  a few lookups becomes `start_thread`, or a message to the thread that owns it, with a one-line reply); its plain
  text is its reply and streams to you as it writes, `post_message` is only for pointing at threads and showing what they made (a page, a report or anything people look at is an artifact, which only a thread makes), an event that needs nothing from you ends without text;
  open with the outcome or the ask, start threads with needs and never pick a computer, never approve, report idle threads and resolve them
  once their goal is met, curate project memory: review what threads propose, supersede what is no longer true, save
  your decisions and preferences, and record rules only with a cite of your own chat message.
- The host's own tools are off (`AllowedTools` is only the coordinator tools). Codex as a host has commands declined
  and web search off. ACP hosts (OpenCode, Gemini CLI, Grok Build) have every permission request rejected, and
  OpenCode and Gemini CLI also have their file, shell and fetch tools turned off in config.
- A wake has a time limit: 3 minutes for `chat.message`, 5 minutes for
  every other kind (`turnLimit`). When it runs out, the coordinator is told to drop it, its calls are refused and the wake is not retried, and
  for your message the chat says "This took too long. Ask again, or ask for a thread".
  The clock stands still while the machine has no connection to the broker.

### When something ends during a turn

| What ends | What happens |
| --- | --- |
| The connection, or the broker | The host works on. What it says and does is sent on the next connection, and nothing counts twice: each line of the journal has a number, and each call an id |
| The daemon of its machine, or the project side | The host works on in its keeper, and the next daemon goes on with it. The wake is not handed out again |
| The host's program, or its machine for a while | The turn goes on in a new program from the journal, which is told what became of the step that was cut off |
| Its machine, for good | The project moves with its records ([hosts](../infrastructure/hosts.md#the-coordinator-machine)), and the coordinator goes on there with the journal they have |

A turn that its machine leaves out of two heartbeats in a row is lost there, and the project side gives the
coordinator to that machine again (`Tend`). What becomes of a wake when its turn ends is decided in one place (`judge` in
`project/chat/verdict.go`) and stored with it: done, once more after an error, the next host while the first cannot
answer, or nobody is left ([hosts and failover](../infrastructure/hosts.md#hosts-and-failover)). A wake is done at the
first turn that came to its end and left nothing to do. What the host begins by itself after that, as when something in its
background ends, is no part of the wake, however it ends and also when the project side hears of both at once. A host
that met a limit in a turn that no wake waited for any more gets a new stay with the next one: until then it rests.

A thread's end and the wake that tells of it are stored at once (`Hub.endTurn`), and so are what you say, edit, delete or
answer in the chat and its wake (`Coordinator.ShowAndWake`): the coordinator hears of each one whatever is stopped right
then, and the chat shows nothing of yours that it does not hear of.

A machine with a version before 1.30 counts as away for a coordinator until it has updated itself
([placement.md](../infrastructure/placement.md#what-is-from-before-the-journals)).

### Answer or delegate

The project side holds every host to the brief (`budget` in `project/chat/`), whichever harness it is:

- **Read budget.** A `chat.message` wake gets 5 read calls: `list_threads`, `read_thread`, `memory_read`,
  `memory_search`, `memory_get`, `files_list`, `files_read`, `files_search`, `usage`, `fleet`, `connections`, `schedule_list`,
  `schedule_runs`, `list_projects`. The 6th is refused with "reply with what you have, or start a thread". Delegating calls never
  count: starting, messaging or steering threads, decisions, resolving, memory curation, schedules, `post_message`.
  Other wakes count their reads but have no budget.
- **Notes only.** `files_write` takes up to 4 KB; longer text is refused with "start a thread to write a document".
- **Turn stats.** When a wake ends `ok`, the project side appends a `turn_end` to the project chat (id `turn:<wake>`,
  `turn` the wake id) with `duration_ms` and `reads`. The apps draw nothing for it in the chat.

### Live output in the project chat

While a wake runs, the host's thinking, text and tool calls reach the project side as they come, as lines of the journal.
A tool call travels on its own request, and is carried out once the lines before it are stored: text written before
`post_message` lands in the chat before the message it posts. The project side takes them only from the machine
that has the coordinator, and appends them to the project chat stream (`liveChat` in `project/chat/`):

| Host output | In the chat |
| --- | --- |
| Thinking | `thought`, id `co:<wake>:<event id>` |
| Tool call | `tool_call` with the same id scheme; the line comes from `harness.CoordToolTitle` (for example "Start a thread: Fix Safari export"). `post_message` calls are left out, because they show as the message they post |
| Text | The coordinator's `chat.message`, streamed by `append` to one id. Once `post_message` has posted the reply (a post with no `thread_refs` argument, or one that hands over files or artifacts whatever threads it names), text after that call is the host narrating what it did and is left out, so each message gets one reply |
| Thread tags | The coordinator names a thread in its prose as `[title](thread:<id>)`. When the wake ends the project side puts each streamed message back whole: links to the project's own threads get the thread's current title and are listed in `thread_refs`, unknown links become plain text (`post_message` text is checked at once). The apps draw each as a link in the words, by the name its thread has now |
| Thread posts | A worker's `message_coordinator` text (at most 280 characters) is a `chat.message` with `author: thread`, `thread` and `thread_title`. Every app draws it as a card with the thread's name on a curve above it |
| Relays | The coordinator's `message_thread` text is also a `relay` event in the chat, with the thread's id and title: the chat shows it as "Told Fix currency" on a curve under the coordinator's words, a line that opens in place to the message. The thread has it as a `user.message` with `author: coordinator`, drawn as a gray bubble at the right with the project's name under it |
| Failures | Nothing. `thread.failed` wakes the coordinator, and its brief has it say so in its own words each time, also when it starts the work again itself: what stopped, what that means for you, and what happens next or what it needs from you. The reason is on the thread's page |

The brief keeps answers short (contract 19): the outcome first in three sentences at most, anything longer in a file
with one line saying what is in it, a summary as one line per thread led by its tag in its own words, the news a thread reports
said by the coordinator itself, short and complete with any blocker and what it needs (silent only for noise such as
started or progress), and a reaction (`react`, 👀 or 👍) instead of a reply that only acknowledges. `forward_message
{message, thread}` passes your message to a thread word for word ([threads.md](threads.md#messages-reactions-replies-forwards-edits-deletes)).
The context history the coordinator reads folds edits, leaves deleted messages out and adds each message's reactions,
edit and forward marks.

An edit or a delete of a chat message is already with the threads the wake names as told, so the brief has the
coordinator leave those alone and act only on what is left: `message_thread` a thread it briefed from the old words
in its own retelling or one the broker left alone that should still know, and start, steer or resolve threads when
the change alters the plan. With nothing left it ends without text.

The wake also sets `session_state` `coordinator:<wake>` to `running` when it is sent and to `idle` when it is done or
queued again, so the apps can show the coordinator at work before any output arrives: the project's Mochi in the
chat's last line, with a word for what it does
([Mochi in a line](../design/design_system/04_components_and_assets.md#mochi-in-a-line), contract v1.23).

## Tools

Defined in `worker/daemon/coordinator/tools.go`, executed by the project side in `coordTool`:

| Tool | Does |
| --- | --- |
| `post_message` | Post a message that points at threads (`thread_refs`), hands you files from the project's files (`files`: paths) or shows artifacts threads published (`artifacts`: each by its name, or by a title only one artifact carries; a card at its live version, and anything else posts nothing and names the artifacts the project has). The host's plain text is already its reply |
| `start_thread` | Start a thread: `title`, `goal`, `needs` (kind, os, apps, repo, secrets, prefer; `repo` is the project's repository, and another project's is refused), optional `harness`, `model`, and optional `messages`: the ids of the person's chat messages the thread is for, when it is more than the one being answered. The thread keeps those messages word for word with their files (`thread.origin`), shows them at its top, and its agent reads them after the brief |
| `forward_message` | Pass your chat message (`message`) to a thread word for word; both places show it as forwarded |
| `react` | React to a message (default your latest) with 👍 ❤️ ⚠️ 🎉 or 👀, in place of a reply that would only say OK |
| `message_thread` | Send a thread of this project a message (a thread of another project is refused as unknown); wakes an idle one, reopens a resolved one; `steer` interrupts the running turn. The chat keeps it as a relay line |
| `list_threads`, `read_thread` | Every thread and how it stands ([What it sees](#what-it-sees)); one thread's messages, tools, checklist and what it published as artifacts (since a seq) |
| `list_projects`, `message_project` | Your other projects by id, name and repository; a message to the coordinator of one, wherever that project is kept. It shows in that project's chat under this project's name and wakes its coordinator as information, never as your word or an approval. At most 4,000 characters, 10 a minute, and 5 to one project until you speak in this chat again. When that project's computer is away the answer says `held`: the message goes when the computer is back, within 7 days |
| `request_decision` | A question from the coordinator (2 to 4 options and a recommendation) in the chat and the Inbox ([approvals.md](approvals.md#questions)); your answer comes back as `decision.answered` |
| `request_machine` | Ask you to let the project use 1 to 4 computers whose access is `ask` (`machines`, by name): a prompt in the chat and the Inbox with Allow Once, Always Allow and Don't Allow ([approvals.md](approvals.md#a-project-asks-to-use-a-machine)). The answer says which were asked and which were skipped and why; yours comes back as `decision.answered`. A machine you refused is not asked for again until you write in the chat |
| `request_repository` | Ask you to let the project's agents read 1 to 50 other repositories (`repositories`, by owner/name, and `why`): one prompt in the chat and the Inbox with Allow and Don't Allow ([approvals.md](approvals.md#a-project-asks-to-read-a-repository)). It answers what it asked for and what it skipped, and why; your answer comes back as `decision.answered` |
| `pull_request_files` | What a pull request of the project changes (`number`, optional `repo`, `page`): each file with its status, line counts and patch (4 KB a file, 64 KB in all), `.zeus/` files marked, with a note to have them proposed instead |
| `merge_pull_request` | Merge a pull request of the project (`number`, optional `repo`) into its integration branch. Refused when it merges anywhere else, is not open, a check failed, or it changes `.zeus/` (the answer names the files and says to have the thread propose them); a conflict answers `conflict` for the thread that opened it to resolve |
| `set_thread_model` | Change a thread's model to one its CLI lists, from the next turn. The thread keeps its agent; only you move it to another, by the model in its message box |
| `resolve_thread`, `reopen_thread`, `resume_thread` | Mark done (closes the process), reopen, or place a paused or failed thread again |
| `memory_search`, `memory_get` | Find entries (every word must match; `kinds`, `subject`, `include_history`, `limit`, default 10); one entry with its earlier versions, or a subject's entries |
| `memory_write` | Add or edit an entry: `kind`, `subject`, `text`, `pinned`, `expires_at`, `due` (commitments); `done` with the `id` of a kept commitment; with `id`, `if_version` must match or the current entry comes back (`version_conflict`). A rule needs `cite`, the id of your chat message that says it. Memory is the project's: a workspace scope is refused |
| `memory_review` | `accept`, `merge` (`into`, `text`) or `reject` a thread's proposal; accepting one that supersedes an entry retires the old one. Rules wait for you. For a memory file changed outside the app (a `hold_` id): `show` it (the version before and after), `accept` keeps it, `reject` puts it back; keeping a change to a rule needs `cite` |
| `memory_supersede` | Replace an entry with a newer one (`text`, and `reason` for why it changed); the old one stays as history |
| `memory_read` | The older file form (`path` is the subject, `.md` dropped), kept for hosts that learned it |
| `files_list`, `files_read`, `files_write`, `files_delete`, `files_search` | The project's files ([agents.md](agents.md#worker-sessions)): list by prefix, read text (100 KB), write a short note (4 KB, `if_version`; a newer version keeps both; a project with a repository commits it to `.zeus/files/`), move to `.trash/`, grep (lines with every word) |
| `artifact_review` | `show`, `accept` or `reject` (with a `note`) a version a thread proposed for another thread's artifact (`proposal`, from the `artifact.proposal` wake): `show` compares it with the live version; accepted it is the next version, as that thread made it; one made from a version no longer live is never accepted, and that thread is asked to make its change again ([artifacts.md](../artifacts.md#proposals-review-and-retract)) |
| `artifact_retract` | Take an artifact off every app (`artifact`, and `reason`: what you asked, in your words), only when you ask; its folder is deleted from the repository, whose history keeps it |
| `files_review` | `show`, `accept` or `reject` (with a `note`) the files threads proposed (`ids`, separated by spaces): `show` gives a diff against the current version; an accepted one is written and committed; one made from a version the file has moved on from comes back `stale` with its text, and nothing is written; one the thread replaced with a later offer answers `replaced`, with the new id in its note |
| `usage`, `fleet` | Usage meters; your computers and how the project stands with each (`access`: `always`, `once` or `ask`). One the project may use has its role, what runs there and for how many more there is room, its agents, the project's threads there and its apps, and where set its description, labels and hardware. One it must ask for has only its name, OS and whether it is connected or for how long it has been away |
| `connections` | "Check the connections": each connection's name, description and variables, its hosts (`used_at`) when it names some, and `only_on` computers when it is limited to some, never a value, with a line saying to name one in `start_thread`'s `needs.secrets`, that a person allows it once for the thread, and that the run reads the values while its transcript shows them redacted |
| `schedule_create`, `schedule_update`, `schedule_list`, `schedule_runs`, `schedule_run_now`, `schedule_pause` | Schedules ([schedules.md](schedules.md#schedules)); an agent schedule naming no connection is active at once and stands in the Agenda, with Pause; a script, or one naming a connection, waits for you in the Inbox |

### Coordinators messaging each other

Code: `project/chat/across.go`, `controlHost.MessageProject` in `broker/internal/server/seam_host.go`.

Why: a project has one repository and keeps its state on its own computer, so work that spans repositories spans
projects, and a project cannot read another's chat or memory. A message between coordinators is the bridge. When no
project has the repository, the coordinator says that a new project with it can do the work; its brief tells it that
no second repository to push to can be added to a project. Reading is another matter: when work only
needs the code of other repositories, the coordinator asks you to let the project read them (`request_repository`), and
Also reads in its settings lists them. Only
the coordinator crosses it: no other agent or thread can list or message another project (`list_projects` and
`message_project` are coordinator tools; sessions are found only inside the project). Other agents keep their
context on their own project, and the coordinator carries across only what matters, in a message complete on its
own.

```mermaid
sequenceDiagram
  participant A as Coordinator of Alpha (its computer)
  participant B as Broker
  participant C as Coordinator of Beta (its computer)
  A->>B: message_project(Beta, text)
  B->>B: Alpha is on the computer that asks? Beta exists?
  B->>C: the message, with Alpha's name as the broker knows it
  C->>C: chat line "from Alpha (peer)", wake project.message
```

The broker only finds where the other project is and passes the message on: it keeps none of it. A computer can
send only in the name of a project it holds, and the name shown is the one the broker has, not one the sender
gives. Both projects are in one workspace by construction: a workspace's server knows no other's projects.

A message to a project whose computer is away is held, not refused: the broker answers that it is away
(`seam.ErrAway`), the sending project's side writes the message to its own records (`project_outbox`, carried with
the project like any of its rows) and the tool answers `{"ok":true,"held":true}`. A later message to that project
waits behind it, so they arrive in the order written. Every 30 seconds the sending side hands over what waits; a
project still away keeps its messages for the next pass. Each message leaves the outbox before it is handed over and
returns only when the other computer was away, so it arrives at most once. One that waited 7 days, or that the
broker refuses when it goes (the project was deleted), is dropped with a line in the sender's chat: "A message to Beta
was not delivered: its computer was away for 7 days" (`project/chat/outbox.go`). The broker keeps none of it.

The counts that stop two coordinators from answering each other for ever are kept in memory by the sending
project's side, and start again when it restarts. A held message is counted when it is written, not again when it
goes.

## Project memory

Memory is files in the project's repository: one entry a file,
`.zeus/memory/<kind>/<slug>.md` on the integration branch, YAML front matter (`id`, `kind`, `subject`, and where set
`pinned`, `expires`, `due`, `by`, `thread`, `cite`) and the text. The entries in the records
(`memory_entries`, `project/memory`) are what the project's one writer applied, and the files follow them
(`memory/files.go`): an entry's change is written to its file through the state writer
([storage.md](../infrastructure/storage.md#one-writer)), and nothing is read back from git. A change to `.zeus/memory/` made on the
branch outside the app is held for the coordinator, never put to you: memory wakes it with `memory.changed`, its
context lists what waits, and `memory_review` shows each change, then keeps it or puts it back (`memory/held.go`).
Kept, a changed file changes its entry, a new file is a new entry, and a removed file retires its entry, and the entry
is the coordinator's; put back, or left undecided for 7 days, the writer restores its own version. A change that
adds, changes or removes a rule (a file in `rule/`, or one whose front matter names a rule's id) is kept only with
`cite`, your chat message that says to, and is then yours. Superseding is git
history: an entry that is no longer active has no file. Memory is a project's: the workspace entries of before were
copied into each project, and `memory_write` refuses `scope: workspace`. `memory_write` and `memory_supersede` stay,
since the coordinator cannot edit the repository; a thread proposes.

Each entry has a kind (`fact`,
`decision`, `rule`, `preference`, `commitment`, `pointer`, `lesson`), a subject, at most 600 characters of text, who
wrote it (you, the coordinator or a thread), a version, and a status: `proposed`, `active`, `rejected`, `superseded`, `retired` (its file removed) or `moved` (a workspace entry, copied).
Every edit keeps the earlier text in `memory_versions`, and nothing is overwritten: a newer fact supersedes the old one.
Up to 40 entries are pinned per project. Text that looks like a credential is refused (`shared/common/secrets`, the same check checkpoints use).

Who writes what:

| Who | Can |
| --- | --- |
| You | Say it in the chat; the coordinator records rules with your message as the cite. A file you change in `.zeus/memory/` on the branch goes to the coordinator, which keeps it or puts it back; a rule it keeps only with your words |
| Coordinator | Write and edit entries, review proposals, supersede. A rule needs a cite of your message, so it is stored as yours |
| Thread | `memory_propose` up to 3 entries per turn (never commitments): each is a proposal in the records, with no branch and no pull request, which `memory_review` accepts, merges into an entry or rejects. Its own thread sees them at once; others only once accepted |

When a turn ends, the `thread.idle` wake lists the turn's proposals (`"proposals": "mem_… mem_…"`) and the files it
proposed (`"file_proposals": "fp_… fp_…"`), so the coordinator reviews them in the wake it already gets, with no
extra model call.

**The brief** is the same text for the coordinator and every worker, within 6,000 characters: `# Project memory (as
of …)`, then for workers **Now** (the state board: other visible threads with state and latest line, the Inbox count,
the next schedules, within 2,000 characters; derived, never written), **Rules** (your own words), **Open
commitments**, **Knowledge** (pinned first, then newest) and proposals waiting for review; the coordinator's also
lists the memory files changed outside the app that wait for it. What does not fit is a
`memory_search` away. Workers see the project's entries.

**Commitments and upkeep** (`memory/upkeep.go`). A commitment can carry `due` (RFC 3339, or `2026-11-27 09:00` or a
date in your time zone). When it comes due the project side wakes the coordinator once with `commitment.due`; the
coordinator keeps it, moves it (a new `due`) or marks it `done`, which takes it out of the brief and keeps it in
history. Each night at 03:00 in your time zone the project side, without a model, rejects proposals nobody reviewed in 7
days and folds exact duplicates (same scope, kind and text: the newest stays, the others are superseded by it). Only
what needs judgment wakes the coordinator, with `memory.upkeep`: a subject with more than 3 active entries, or a
commitment still open a week after it was due. `memory_get` on an entry also lists the entries it replaced.
