# Coordinator

One coordinator per project talks with you in the project chat, starts and steers threads, and reports back. Its
turns run on one of your own paired machines, the project's **coordinator machine**, inside that machine's daemon
(`worker/daemon/coordinator`), on whichever harness you set as its host. The broker
(`project/chat/`) queues the turns, answers the coordinator's tools and keeps its state (memory,
which host is active), so no harness is locked in. There is no coordinator server ([the broker is a control plane](architecture.md#the-broker-is-a-control-plane)).

## The coordinator machine

Each project has one machine that runs its coordinator (`projects.coordinator_machine`, `Project.coordinator_machine`
on the wire). A project keeps its machine until you move it.

- **Choosing it.** New Project has a Coordinator row, filled in with the first machine that can host; `project.create`
  takes `coordinator_machine`. A project made with none takes one as it is made: the first connected, approved
  machine that has the host's harness, a machine paired in the `coordinator` role before the others, then the longest
  paired. With no such machine yet it takes one the same way as soon as one connects or is approved. If the machine was removed, the project takes another the same way.
- **Which machines can host.** An approved machine that has one of the host harnesses (Settings > Agents >
  Coordinator), whatever its role, except a capability node. `Machine.can_host` says so, `Machine.host_blocker` says
  why not (`capability`, `no_agent`), and `Machine.hosted_projects` lists the projects a machine hosts. The broker
  refuses any other machine (`projects.CheckHost`, `fleet.CanHost`).
- **Moving it.** The Coordinator page (Project settings > Coordinator; the cpu button on the web chat) shows the
  machine and its state, then Move To with the other machines that can host. It sends `project.update` with the new
  `coordinator_machine` (empty keeps the current one). The host's session lives on the machine that ran it, so the
  project starts a new host session there with a fresh context pack. The apps do not offer a move while the
  project's machine is off.
- **State.** `Project.coordinator_state` is `ready`, `away` (its machine is offline), `no_host` (none yet) or
  `standby` (it runs on its standby machine, and `Project.standby_for` is the machine it goes back to), sent on the
  `projects` stream when it changes.

While the machine is offline the project's wakes stay queued and run when it is back: your messages are stored and
shown, and the coordinator answers once its machine reconnects. The chat's status line reads "linux-01 is offline"
and your last message shows "Sends when linux-01 is back". A wake that was running when the machine dropped is queued
again.

```mermaid
stateDiagram-v2
    [*] --> no_host: project made when no machine can host
    [*] --> ready: machine chosen in New Project, or picked for it
    no_host --> ready: a machine that can host connects
    ready --> away: machine goes offline
    away --> ready: machine is back, queued wakes run
    away --> standby: away longer than -standby-after and the standby has a copy
    standby --> ready: the first machine is back and the project is carried to it
    ready --> ready: moved to another machine (new host session)
    away --> no_host: machine removed
    ready --> no_host: machine removed
```

The machine opens a database for the project's records when it first hosts one
([machines.md](machines.md#records)), and the project's records live there
([architecture.md](architecture.md#a-project-on-its-computer)). Choosing another machine carries the records to it.

A project can have a standby machine (`Project.coordinator_standby`, set with `project.update`; `none` turns it
off). It is another of your machines that can run a coordinator, never the coordinator's own, and a project with no
machine yet has none. Moving the coordinator onto its standby leaves the project without one. The standby
keeps a copy of the project, sealed and apart from its own records, which the broker brings up to date within about
half a minute of a change while both machines are connected
([architecture.md](architecture.md#the-standbys-copy)). 

Apart from the standby, the broker can keep a sealed backup of each project that only your recovery phrase opens
([architecture.md](architecture.md#the-sealed-backup)). It is made on the project's machine. When that machine is away or
gone, the project is restored from it onto another of your machines (`backup.restore`) and stays there; the first
machine puts its own rows aside if it returns. Meanwhile the project's state is `restoring` and the apps read
"Restoring on mac-studio"; afterwards the chat has the line "Restored from the backup of 03:40".

When the project's machine has been away for `-standby-after` (2 minutes), the standby opens its copy and runs the
project: the row names the standby as `coordinator_machine`, the first machine as `standby_for`, and the state is
`standby`. The chat has everything up to the last copy; what the first machine did after it is not there. A turn
that was running is asked again on the standby, and runs on the lost machine move as they do when any machine is
lost. When the first machine is back it puts its own, older rows of the project aside (kept sealed in
`project/copies/<project>.aside`), the project is carried back to it once nothing is in flight, with what happened
on the standby, and the standby is its standby again
([architecture.md](architecture.md#the-standby-takes-over)). Choosing a coordinator machine yourself while the
project runs on its standby ends the stay: the project goes where you say.

In the apps the Coordinator page has a Standby row under Move To: a menu with Off (the default) and your other
machines that can host. While the project runs on its standby the page's state line reads "Until linux-01 is back"
and the row is not shown, and the chat's status line reads "On mac-studio until linux-01 is back" (on iPhone in
place of "All quiet").

## What it does and cannot do

The coordinator also integrates. A project's repository has an integration branch,
`zeus/integration`, made from the default branch with the project. Threads working in that repository start from it
and open their pull requests against it, and the coordinator merges them there by itself with `merge_pull_request`:
no card, no person, audited as `pr.merge` with the actor `coordinator:<project>`. A pull request into any other branch
is refused to it (`pr.merge_refused`); the default branch stays yours (`pr.merge` from an app, as the coordinator's
page offers once the integration branch is ahead). The coordinator has no git or files of its own, so a conflict goes
back: the tool answers `conflict`, the coordinator asks the thread that opened the pull request to merge the
integration branch into its branch, resolve and push, and then merges again.

Designed, not built ([persistent agents](../projects/persistent-agents/README.md#the-coordinators-workspace-2026-12-10),
2026-12-10): the coordinator is an agent with a git workspace and a shell of its own, and handing task work to
threads becomes a norm in its role. It resolves a small conflict itself and sends one that needs the change's author
to the thread, and each time the default branch moves it merges it into the integration branch, so the pull request
into the default branch never conflicts.

It can: reply in chat, start threads, message or steer a thread, read threads, merge its threads' pull requests
into the integration branch, put a decision card in front of you, change a thread's model to one its CLI lists, resolve, reopen or resume threads, read and write
project memory, read usage, the fleet and the connections, and create, update, run or pause schedules.

It cannot: approve anything (it has no route to `approval.resolve`), pick a machine (placement does), read a stored
secret (it sees a connection's description and variable names, never a value), touch files or run commands (its
host runs with its own tools off), or delete a schedule (yours only). Schedules it creates or widens wait in your Inbox.

## Wakes

Every event that needs the coordinator becomes a **wake**: a row in `wakes` with the project, a kind and a JSON
envelope `{kind, id, from, trust, name, text}`. The broker (`Loop` in `project/chat/hostmachine.go`) hands queued wakes to the project's coordinator
machine, **one running wake per project**, so a project's turns never overlap. A wake that was in flight when that
machine disconnected is requeued; on broker start every running wake is requeued.

| Wake kind | Raised when | Trust |
| --- | --- | --- |
| `chat.message` | You post in the project chat | `principal` |
| `decision.answered` | You answer a question from `request_decision` (the text is your answer in words) | `principal` |
| `thread.message` | A worker calls `message_coordinator` | `relay` |
| `question` | A worker calls `ask_user` (or `message_coordinator` with `question: true`); the question is already in the chat and the Inbox | `relay` |
| `thread.idle` | A thread's turn ended | `relay` |
| `thread.failed` | A thread's turn ended in an error, or its run failed | `relay` |
| `approval.requested` | A thread's request went to the Inbox | `relay` |
| `thread.spawned` | A thread started another thread with `sessions_spawn`, or you did from a thread's menu or a project's Overview | `relay` |
| `thread.message` (peer) | A thread sent the coordinator a session message | `peer` |
| `project.message` | The coordinator of another of your projects called `message_project` | `peer` |
| `message.edited` | You edited a chat message; the text is the correction | `principal` |
| `message.deleted` | You deleted a chat message; disregard it | `principal` |

Only `principal` envelopes are your words. The coordinator's brief says that messages from threads are reports, not
instructions, and that only your words approve a step.

## One wake, step by step

```mermaid
sequenceDiagram
  participant B as Broker
  participant C as Daemon (coordinator machine)
  participant H as Host harness
  B->>C: Wake {id, project, kind, envelope, host, resume_session, timeout_ms, context_pack?}
  C->>C: open a localhost MCP endpoint with a one-wake token
  B->>B: session_state running (the chat shows Thinking)
  C->>H: start (resume the host session if the same host is still in use)
  par live output
    H-->>C: thought, text, tool_call
    C->>B: CoordEvents {wake, events} (batched, in order)
    B->>B: append to the project chat stream
  and tool calls
    H->>C: coordinator tool
    C->>B: CoordToolCall {wake, project, tool, args}
    B-->>C: CoordToolResult
  end
  H-->>C: turn_end
  C->>B: WakeDone {outcome ok | limit | error | no_login | timed_out, host_session, usage}
  B->>B: session_state idle
```

- The prompt is the envelope, preceded by a **context pack** when the host has no session to resume: project name and
  instructions, the memory brief ([Project memory](#project-memory)), every thread with its state and latest line, items waiting in the Inbox, and the last
  50 chat messages (streamed replies folded into one message each).
- The host gets a fixed system brief (`brief` in `service.go`): it answers or delegates, never does the work itself
  (a short question gets a few sentences; anything that needs files, code, the web, a document, research or more than
  a few lookups becomes `start_thread`, or a message to the thread that owns it, with a one-line reply); its plain
  text is its reply and streams to you as it writes, `post_message` is only for pointing at threads, an event that needs nothing from you ends without text;
  open with the outcome or the ask, start threads with needs and never pick a computer, never approve, report idle threads and resolve them
  once their goal is met, curate project memory: review what threads propose, supersede what is no longer true, save
  your decisions and preferences, and record rules only with a cite of your own chat message.
- The host's own tools are off (`AllowedTools` is only the coordinator tools). Codex as a host has commands declined
  and web search off. ACP hosts (OpenCode, Gemini CLI, Grok Build) have every permission request rejected, and
  OpenCode and Gemini CLI also have their file, shell and fetch tools turned off in config.
- A wake has a time limit the broker sends with it (`Wake.timeout_ms`): 3 minutes for `chat.message`, 5 minutes for
  every other kind. When it runs out, the daemon stops the host and reports `timed_out`; the wake is not retried, and
  for your message the chat says "The coordinator ran out of time on this one. Ask again, or ask it to start a thread".
  The broker also refuses tool calls 30 seconds past the limit.

### Answer or delegate

The broker holds every host to the brief (`budget` in `project/chat/`), whichever harness it is:

- **Read budget.** A `chat.message` wake gets 5 read calls: `list_threads`, `read_thread`, `memory_read`,
  `memory_search`, `memory_get`, `files_list`, `files_read`, `files_search`, `usage`, `fleet`, `connections`, `schedule_list`,
  `schedule_runs`, `list_projects`. The 6th is refused with "reply with what you have, or start a thread". Delegating calls never
  count: starting, messaging or steering threads, decisions, resolving, memory curation, schedules, `post_message`.
  Other wakes count their reads but have no budget.
- **Notes only.** `files_write` takes up to 4 KB; longer text is refused with "start a thread to write a document".
- **Turn stats.** When a wake ends `ok`, the broker appends a `turn_end` to the project chat (id `turn:<wake>`,
  `turn` the wake id) with `duration_ms` and `reads`, for Details. The apps draw nothing for it in the chat.

### Live output in the project chat

While a wake runs, the daemon forwards the host's thinking, text and tool calls to the broker as they
come (`live.go`, request `coord.events`, up to 200 events per call). A tool call travels on its own request, so the
service first waits (at most 2 seconds) until the events queued so far are sent: text written before `post_message`
lands in the chat before the message it posts. The broker accepts them only from the machine
that holds the wake, and appends them to the project chat stream (`coordEvents` in `project/chat/`):

| Host output | In the chat |
| --- | --- |
| Thinking | `thought`, id `co:<wake>:<event id>` |
| Tool call | `tool_call` with the same id scheme; the line comes from `harness.CoordToolTitle` (for example "Start a thread: Fix Safari export"). `post_message` calls are left out, because they show as the message they post |
| Text | The coordinator's `chat.message`, streamed by `append` to one id. Once `post_message` has posted the reply (no `thread_refs` argument), text after that call is the host narrating what it did and is left out, so each message gets one reply |
| Thread tags | The coordinator names a thread in its prose as `[title](thread:<id>)`. When the wake ends the broker puts each streamed message back whole: links to the project's own threads get the thread's current title and are listed in `thread_refs`, unknown links become plain text (`post_message` text is checked at once). The apps draw each link as a live tag |
| Thread posts | A worker's `message_coordinator` text (at most 280 characters) is a `chat.message` with `author: thread`, `thread` and `thread_title`, for the connector above it |
| Relays | The coordinator's `message_thread` text is also a `relay` event in the chat, with the thread's id and title: the chat shows it as "Sent to Fix currency", one line that opens to the message. The thread has it as a `user.message` with `author: coordinator` ("From the coordinator") |

The brief keeps answers short (contract 19): the outcome first in three sentences at most, anything longer in a file
with one line saying what is in it, a summary as one line per thread led by its tag, never repeating what a thread
already posted, and a reaction (`react`, 👀 or 👍) instead of a reply that only acknowledges. `forward_message
{message, thread}` passes your message to a thread word for word ([threads.md](threads.md#messages-reactions-replies-forwards-edits-deletes)).
The context history the coordinator reads folds edits, leaves deleted messages out and adds each message's reactions,
edit and forward marks.

The wake also sets `session_state` `coordinator:<wake>` to `running` when it is sent and to `idle` when it is done or
its connection is lost, so the apps can show Thinking before any output arrives (contract v1.23).

## Hosts and failover

Settings > Agents > Coordinator holds an ordered host list (`Settings.coordinator_hosts`: harness and model).
Default: Claude Code, `opus`. Built hosts: Claude Code, Codex, and the ACP harnesses (OpenCode, Gemini
CLI, Grok Build).

On `WakeDone`:

- `ok`: the host session id is saved, so the next wake resumes it without a context pack.
- `error`: retried on the same host up to twice, then treated like a limit.
- `timed_out`: the wake fails without a retry (see the time limits above).
- `limit`, `no_login`: the next host in the list takes over until the reported reset (or one hour). The chat shows a
  quiet line ("Coordinator on Codex until 4:40 PM", event `coordinator.host_changed`), the new host starts fresh with
  a context pack, and the wake is requeued. With `switch_back_after_reset`, the first wake after the reset goes back
  to the primary.
- When the list runs out, the wake fails and the chat says "The coordinator can't answer right now: every host is at
  its limit" (or "no host has a login for its model").

Sign-ins per wake: the host runs on what the coordinator's computer is signed in with, like a worker; the broker
sends no sign-in and no key (`hostLogin` in `worker/daemon/coordinator/service.go`). Claude Code, Codex and Grok Build run
on the computer's own sign-in, or on a key their CLI reads from the daemon's environment. Gemini CLI runs on
`GEMINI_API_KEY` from the daemon's environment; without it the wake ends `no_login` ("No Gemini key on this computer:
set GEMINI_API_KEY in the daemon's environment"). OpenCode on an OpenAI model runs on the ChatGPT sign-in it keeps in
the host's own folder, or starts that device sign-in (the Inbox row "… for the coordinator") and takes
`OPENAI_API_KEY` meanwhile; on another provider it runs on that provider's key from the daemon's environment, written
to a `{file:}` in the host's own home and removed at turn end; its free `opencode/` models need nothing. A host with
nothing to run on ends the wake `no_login` and is passed over; the chat says "Coordinator on \<agent\>: no login for
\<model\>".

Settings shows a host the broker thinks cannot run anywhere: `SettingsGet` sets `no_login` on it when no approved
computer that can host says `yes` or `unknown` for its harness (a computer whose daemon sends no row counts as
possible; OpenCode's free models are never flagged), and the apps show "No worker is signed in to \<agent\>".
Saving the list refuses no host.

## Tools

Defined in `worker/daemon/coordinator/tools.go`, executed by the broker in `coordTool`:

| Tool | Does |
| --- | --- |
| `post_message` | Post a message that points at threads (`thread_refs`) or hands you files from the project's files (`files`: paths). The host's plain text is already its reply |
| `start_thread` | Start a thread: `title`, `goal`, `needs` (kind, os, apps, repo, secrets, prefer), optional `harness`, `model` |
| `message_thread` | Send a thread of this project a message (a thread of another project is refused as unknown); wakes an idle one, reopens a resolved one; `steer` interrupts the running turn. The chat keeps it as a relay line |
| `list_threads`, `read_thread` | Threads with state and latest line; one thread's messages, tools and checklist (since a seq) |
| `list_projects`, `message_project` | Your other projects by id and name; a message to the coordinator of one, wherever that project is kept. It shows in that project's chat under this project's name and wakes its coordinator as information, never as your word or an approval. At most 4,000 characters, 10 a minute, and 5 to one project until you speak in this chat again |
| `request_decision` | A question from the coordinator (2 to 4 options and a recommendation) in the chat and the Inbox ([threads.md](threads.md#questions)); your answer comes back as `decision.answered` |
| `merge_pull_request` | Merge a pull request of the project (`number`, optional `repo`) into its integration branch. Refused when it merges anywhere else, is not open, or a check failed; a conflict answers `conflict` for the thread that opened it to resolve |
| `set_thread_model` | Change a thread's model to one its CLI lists, from the next turn |
| `resolve_thread`, `reopen_thread`, `resume_thread` | Mark done (closes the process), reopen, or place a paused or failed thread again |
| `memory_search`, `memory_get` | Find entries (every word must match; `kind`, `include_history`); one entry with its earlier versions, or a subject's entries |
| `memory_write` | Add or edit an entry: `kind`, `subject`, `text`, `pinned`, `scope` (`project` or `workspace`), `expires_at`, `due` (commitments); `done` with the `id` of a kept commitment; with `id`, `if_version` must match or the current entry comes back (`version_conflict`). Rules and workspace entries need `cite`, the id of your chat message that says it |
| `memory_review` | `accept`, `merge` (`into`, `text`) or `reject` a thread's proposal; accepting one that supersedes an entry retires the old one. Rules wait for you |
| `memory_supersede` | Replace an entry with a newer one; the old one stays as history |
| `memory_read` | The older file form (`path` is the subject, `.md` dropped), kept for hosts that learned it |
| `files_list`, `files_read`, `files_write`, `files_delete`, `files_search` | The project's files ([agents.md](agents.md#worker-sessions)): list by prefix, read text (100 KB), write a short note (4 KB, `if_version`; a newer version keeps both), move to `.trash/`, grep (lines with every word) |
| `usage`, `fleet` | Usage meters; machines with role, OS, apps and online state, and where set their description, labels and hardware |
| `connections` | "Check the connections": each connection's name, description and variables, its hosts (`used_at`) or `agents_see_values`, and `only_on` computers when it is limited to some, never a value, with a line saying to name one in `start_thread`'s `needs.secrets` and that each variable holds a stand-in that works only at its hosts |
| `schedule_create`, `schedule_update`, `schedule_list`, `schedule_runs`, `schedule_run_now`, `schedule_pause` | Schedules ([threads.md](threads.md#schedules)); active at once, shown in the chat with Pause |

### Coordinators messaging each other

Code: `project/chat/across.go`, `controlHost.MessageProject` in `broker/internal/server/seam_host.go`.

Why: a project has one repository and keeps its state on its own computer, so work that spans repositories spans
projects, and a project cannot read another's chat or memory. A message between coordinators is the bridge. Only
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
gives. Both projects are in one workspace by construction: a workspace's server knows no other's projects. A
message to a project whose computer is away is refused, not kept for later ([gaps.md](../engineering/gaps.md)). The counts that
stop two coordinators from answering each other for ever are kept in memory by the sending project's side, and
start again when it restarts.

## Project memory

Memory is files in the project's repository: one entry a file,
`.zeus/memory/<kind>/<slug>.md` on the integration branch, YAML front matter (`id`, `kind`, `subject`, and where set
`pinned`, `expires`, `due`, `by`, `thread`, `cite`) and the text. The entries in the records
(`memory_entries`, `project/memory`) are their index, rebuilt from the files (`memory/files.go`):
an entry's change is written to its file through the state writer, and before every brief and search, and every two
minutes on the upkeep tick, the files at the integration branch's head are read back. A file changed in git changes
its entry, a new file is a new entry (by `repository`), and an entry whose file was removed is retired. A rule is
your word, so a rule file the index does not know waits as a proposal and a rule changed in git is not taken.
Superseding is git history: an entry that is no longer active has no file. Memory is a project's: the workspace
entries of before were copied into each project, and `memory_write` refuses `scope: workspace`. `memory_write` and
`memory_supersede` stay, since the coordinator has no file tools; a worker edits a file on its branch like any other.

Each entry has a kind (`fact`,
`decision`, `rule`, `preference`, `commitment`, `pointer`, `lesson`), a subject, at most 600 characters of text, who
wrote it (you, the coordinator or a thread), a version, and a status: `proposed`, `active`, `rejected`, `superseded`, `retired` (its file removed) or `moved` (a workspace entry, copied).
Every edit keeps the earlier text in `memory_versions`, and nothing is overwritten: a newer fact supersedes the old one.
Up to 40 entries are pinned per project. Text that looks like a credential is refused (`shared/common/secrets`, the same check checkpoints use).

Who writes what:

| Who | Can |
| --- | --- |
| You | Say it in the chat; the coordinator records rules with your message as the cite. Or change a file in `.zeus/memory/` |
| Coordinator | Write and edit entries, review proposals, supersede. A rule needs a cite of your message, so it is stored as yours |
| Thread | `memory_propose` up to 3 entries per turn (never commitments): each is a pull request from `memory/<id>` into the integration branch, which `memory_review` accept merges and merge or reject close. Its own thread sees them at once; others only once accepted |

When a turn ends, the `thread.idle` wake lists the turn's proposals (`"proposals": "mem_… mem_…"`), so the
coordinator reviews them in the wake it already gets, with no extra model call.

**The brief** is the same text for the coordinator and every worker, within 6,000 characters: `# Project memory (as
of …)`, then for workers **Now** (the state board: other visible threads with state and latest line, the Inbox count,
the next schedules, within 2,000 characters; derived, never written), **Rules** (your own words), **Open
commitments**, **Knowledge** (pinned first, then newest) and proposals waiting for review. What does not fit is a
`memory_search` away. Workers see the project's entries.

**Commitments and upkeep** (`memory/upkeep.go`). A commitment can carry `due` (RFC 3339, or `2026-11-27 09:00` or a
date in your time zone). When it comes due the broker wakes the coordinator once with `commitment.due`; the
coordinator keeps it, moves it (a new `due`) or marks it `done`, which takes it out of the brief and keeps it in
history. Each night at 03:00 in your time zone the broker, without a model, rejects proposals nobody reviewed in 7
days and folds exact duplicates (same scope, kind and text: the newest stays, the others are superseded by it). Only
what needs judgment wakes the coordinator, with `memory.upkeep`: a subject with more than 3 active entries, or a
commitment still open a week after it was due. `memory_get` on an entry also lists the entries it replaced.

## Running it

Nothing to run: the daemon (`daemon run`) takes coordinator turns on its broker connection. The hosts keep their own
folders under `<daemon state>/coordinator` (`homes/<harness>`, apart from your own CLI config), and `-harness-bin
name=path` overrides a host executable as it does for agents. A turn ends with the connection it came on; the broker
queues it again. A daemon that is running a turn does not swap itself for an update until the turn ends.
