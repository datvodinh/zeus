# The durable core

> Status, 2026-12-25: In execution, and near its end. The owner approved the design on 2026-12-23. All of it is released
> as 1.30.0 and on for every project; what is left is to delete the old parts, once no project has needed them for a week.
> The stages that were to follow are dropped, but for one that is not decided ([below](#where-it-ends)).
> Scope: `worker/daemon`, `project/`, `shared/`, `proto/`, `broker/`, `e2e/go`; contract change: yes, additions only;
> migrations: yes, in the records database.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | Why, the findings, the design, [what the apps see](#what-the-apps-see) and every decision |
| [plan.md](plan.md) | Constraints, what was tried before, the parts of stage 1, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

An agent has to outlive everything it runs on. A daemon is updated, a computer restarts, a connection drops, a limit
is reached, a person picks another model or another harness: none of it may cost the agent what it knows, what it was
told or the step it is in the middle of. Today each of those is a case of its own, with its own code and its own note
to the next agent, and most of them end the agent's program.

The new core has one idea: **an agent is a mailbox and a journal that belong to the project. Harness, model, daemon,
computer, connection and server come and go.** Every case above is then the same step: read the journal, do the next
thing it names.

**Nothing a person sees or does in the apps changes with it** (the owner, 2026-12-23). Screens and flows change only
with the new interface design, which is built beside this project.

## Findings

At `b82ca15c`. Line numbers are of that commit.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | A daemon that stops ends every agent on its computer: it kills them itself, and its systemd unit takes down the whole control group | `worker/daemon/runner/runner.go:160` (`StopAll`); `broker/pkg/userservice/sh.go:86-89`, no `KillMode` | A restart costs a command that ran for an hour. The thread starts again from a summary |
| H2 | What an agent did and the broker does not have yet is only in the daemon's memory | `worker/daemon/utils/spool/spool.go:12` | A crash at that moment loses it, and nobody can tell what was done |
| H3 | A message to a running agent is sent once and nobody answers for it | `project/threads/held.go:85` ignores the error; `RunInput` has no id and no answer | A connection that drops at that moment loses the message |
| H4 | Whether a thread still works is counted in the project side's memory, message by message | `project/threads/hub.go:105-116`, `project/threads/runs.go:213-228` | One message more or less than counted, or a restart, and a finished thread shows as working |
| H5 | Seven places write their own note for the agent that goes on, each from a summary and the checklist | `project/threads/state.go:214-220`, `project/threads/moves.go:33`, `:61`, `:105`, `:173`; `worker/daemon/runner/start.go:177`; the coordinator's context pack | What an agent knew is cut down to its last message, and each note says something else |
| H6 | A switch of agent or a move ends the program and starts another from that note, also in the middle of a turn | `project/threads/moves.go:142` (`setAgent`), `:81` (`MoveRun`) | The turn's work so far is retold in a line |
| H7 | Messages during a turn are queued in three ways | `worker/daemon/harness/adapters/codex/codex.go:261-275`, `adapters/acp/acp.go:255-300`, and Claude Code's own queue | The queue dies with the program, and each fix is made three times |
| H8 | Nothing watches a running turn | `worker/daemon/runner/run.go:107` only reads what comes | A program that hangs holds its thread until a person notices |
| H9 | A turn without a word or a step counts as done | `project/threads/runs.go:270` | A failure looks finished |
| H10 | A thread's first word waits for one answer after another from the broker: the project's files, the lease, the credential for the clone, the brief | `worker/daemon/runner/start.go:33`, `:37`, `:129`, `base.go:53` | Far from the broker, a thread starts late |
| H11 | An update waits until no agent runs | `worker/daemon/update/update.go:202` | A busy computer is never updated |
| H12 | A coordinator's turn starts its program, reads its context and only then hears the words it is for | `worker/daemon/coordinator/service.go:140` | The first answer comes late, and it knows of the last turn what its context pack says |

## What stays

- **What you see and do in every app.** [The list below](#what-the-apps-see) is the check.
- The harness adapters and what they send. `harness.Adapter` stays the contract.
- Placement, checkpoints, project files, artifacts, desktops, connections, the Inbox, policy, sign-ins on each
  computer, pairing, secrets, schedules.
- The project side and its records, in the Postgres of the project's computer.
- The broker as a control plane. It runs no agent, and it keeps no harness sign-in.
- The harnesses: Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, and the two loops built into the daemon.

## Design

### One agent

```mermaid
flowchart LR
  you([You]) --> mail
  coord[The coordinator] --> mail
  thread[Another thread] --> mail
  subgraph agent [An agent, on the computer that has it]
    mail[Mailbox] --> journal[(Journal)]
    journal --> next{{What to do next}}
    next -->|open, give, steer, cut, close| program[Harness program]
    program -->|words, steps, calls| journal
  end
  journal -->|a copy of each line| project[(The project's records)]
  project --> apps[Every app]
```

- **Mailbox.** Whoever says something to an agent keeps it, with an id, until a line of the agent's journal shows that
  the agent has it. Until then it is sent again; the id makes the second time nothing.
- **Journal.** Everything said to the agent and everything it did, one numbered line after another, in one SQLite file
  on the computer that has the agent. A line is on the disk before it has an effect in the world. A harness's own
  session is only a cache of it.
- **One step.** `Next(journal, now)` is a function without a clock, a network or a database. It names the one thing to
  do now. A start, a retry, a resume, a restart, a move and a switch are all this function reading another journal.

| It says | When |
| --- | --- |
| open | There is work and no program. The new program learns what it does not know: nothing, what others said since, or the whole talk |
| give | The program is between turns, and something waits |
| hand over | A turn runs, and the harness reads messages in the middle of one |
| cut | You stopped the turn, or wrote "now" |
| close | The program is not wanted any more: another harness was chosen, the agent went to another computer, it was paused, or it had nothing to do for ten minutes. Or it does not work: 5 minutes and it did not start, 30 without a word, 3 hours in one step. While it waits for an answer of ours it may be quiet for as long as it takes |
| wait | A program was lost and the next one waits a little: the first is replaced at once, the later ones after half a second to half a minute |
| leave | The stay is over: its reason came, there is nothing to do, or it failed |

A turn ends in one of four ways: done, stopped, at the limit, failed. A turn without a word and without a step is given
once more, and has failed when that comes to nothing too. An error of the harness at the end of a turn fails the thread
at once, as today. So do three programs in a row that end before a word, and six that are lost in one turn. The thread
then shows what it shows today, with Retry, and any word to it starts the counts again.

### The keeper

```mermaid
flowchart TB
  subgraph unit [The daemon's service]
    daemon[Daemon]
  end
  subgraph box1 [A box, with a control group of its own]
    k1[Keeper] --- h1[Harness program]
    h1 --- c1[Its commands]
    k1 --- s1[Tool socket, way out to the network, SSH agent]
  end
  daemon <-->|"unix socket: orders with ids, records with numbers"| k1
  daemon -.->|stopped, updated, crashed| daemon2[The next daemon]
  daemon2 <-->|reads on after the last number it has| k1
```

The keeper is the daemon's own binary run as `daemon keep`, one process for each agent that has a program. It owns the
harness program and everything that program talks to: its standard input and output, the socket of its tools and
hooks, its way out to the network, its SSH agent. What the program does gets a number and goes into the keeper's own
file. A call of the agent's waits in the keeper until a daemon answers it, however many daemons that takes.

A daemon that starts looks for the keepers that live, reads on after the last number its journal has, and answers the
open calls. The agent does not notice. A keeper that nobody asks for anything ends by itself some time after its turn
is over.

The keeper holds no way to the broker and no credential of the computer. What it holds is what the harness program was
given anyway, and only in memory.

### A stay

An agent is on one computer at a time. A **stay** is the time from being placed there to leaving: it is today's `runs`
row, and `runs_one_active` is what makes it one. Everything the apps show of a run stays as it is.

```mermaid
sequenceDiagram
  participant P as Project side
  participant D as Daemon
  participant K as Keeper
  participant H as Harness
  P->>D: RunAssigned, a stay, with what waits
  D->>P: JournalGet, if it has less of the journal
  D->>K: open the program
  K->>H: start
  P->>D: RunInput, a message with an id
  D->>D: write it in the journal
  D->>K: give it
  H-->>K: words, steps
  K-->>D: records 1, 2, 3
  D->>P: RunLines, what the project does not have
  P->>P: keep the lines,<br/>show their events
  P-->>D: has them up to line n
  Note over P: the message leaves<br/>the mailbox
```

Ten minutes after its last turn a stay ends as a run does today, and its place is free. The next message begins
another one, on the same computer when that is there: the journal is, and the harness session with it.

### One handoff

Whoever goes on is told by one function, from the journal, whatever the reason is:

| The new program | Is told |
| --- | --- |
| Has the session, and the session has everything | Only what is new |
| Has the session, and others spoke since | What was said and done since |
| Has no session: another harness, another computer, a session that is lost | The whole talk up to 200,000 characters, else a package of 32,000: the goal, the checklist, the newest first |

A session is trusted up to a minute before its program ended, and the last minute is told again: a harness writes its
session a little late, and a power cut takes more of it. Where the end was not our choice, or came in the middle of
something, the program is also told its last words that reached the app, so that it says again what nobody read.

What was open when the last program ended is told as it is. A call of one of our tools: done, with its result; under way,
and its result comes as a message; or never made. A step of the harness's own may be done or not, so the agent is told to
look first.

### When a computer is gone

Nobody keeps a copy of an agent, and none is carried over to another computer. What lasts is what the project has, and
a new agent goes on from that. A thread waits a minute for a computer that went away; then it is placed on another one:

| The new agent gets | It does not get |
| --- | --- |
| The goal, the checklist and what was said and done, up to the last line that the project has | What the old one did in its last moments, if the connection was gone before |
| The project's instructions, memory and files | Changes to the project's files that were not proposed yet |
| The thread's folder as it was saved last: at the end of a turn, and every five minutes in a long one | What was changed there since and not pushed; what is never saved: files that git ignores, files with secrets, a plain folder over 200 MB |

It is told that what was done last is lost with the computer, so it looks before it relies on it, and does again what is
missing. The coordinator hears that the computer is gone and which threads this happens to. When no computer can take a
thread, it waits and says why, as before.

### Calls are carried out once

Every call of an agent to one of our tools has an id, from the keeper. The project side keeps the answer until a line
shows that the agent has it, or until the end of a turn no longer lists the call. A call sent again after a connection
dropped or a daemon was replaced gets the same answer and is not carried out again. An agent that has left its computer
when an answer comes gets one again.

### The coordinator

The coordinator is an agent like the others, on the project's computer: its wakes are its mailbox. It keeps what makes
it the coordinator (one per project, no shell, writes only in the project's `.zeus` folder, its own tools and limits)
and gets what threads have: a turn that outlives a restart, one handoff, a program that stays open and takes your
words first.

It knows how its project stands. Of each computer that the project may use: is it there or since when is it away, what
runs on it, which agents could start on it. Of each thread: is its agent there or why not, where, and when did it do
something last. That comes with what a person writes and when a computer is gone, and two of its tools answer with it
(`project/chat/now.go`).

### Where it ends

The journal, the mailbox, the keeper and the one handoff replace the runner, the held messages, the coordinator's queue
and the seven notes. They also bring most of what [harness-adapters](../harness-adapters/README.md) designed: its
supervisor, its queue and its handoff.

Four more stages were planned after this one. On 2026-12-24 the owner dropped three of them, to keep the code small:

| Stage | Answer |
| --- | --- |
| A container for each thread, and one gate in front of every step | Dropped. Every thread works in a folder and on a branch of its own, and that is enough |
| A sealed copy of every line on the broker, takeover in seconds, and one SQLite file in place of Postgres on each computer | Dropped. A new agent goes on from the project's progress, memory and files; nobody needs the old one's copy |
| Apps with a copy of their own, which work offline | Not decided |
| Lasting agents | Dropped. An agent is there for its thread |

### Beside the old core

The new core grew beside the one that ran. A project is on one of the two (`projects.core`), and an agent uses the new
one where its project and its computer's daemon both have it. All projects moved over with one release
([P9](plan.md#p9-moving-over)); the old parts are deleted once none has needed them for a week.

## What the apps see

This is the promise, taken from the code of today, and the test design checks it: the whole end-to-end suite runs with
the new core on, unchanged. Event ids are what the apps merge by, so they keep their form.

### A thread's stream

| Event | Id | Stays |
| --- | --- | --- |
| `thread_started`, `thread_state` | `thread` | The thread's state, reason, fix, `active`, `plan_step`, `plan_now`, `plan_total`, `latest` |
| `thread_origin` | `origin` | Unchanged |
| `run_placed` | `run:<run>` | `queued`, `starting`, `running`, `finished`, `failed`, with the computer and its reason. A stay is a run |
| `user_message` | made by the project side | Shown the moment you send it, before the agent has it, as today |
| `thought`, `agent_message`, `tool_call`, `plan`, `cu_step`, `session_state`, `turn_end` | `<run>:<id>` | Meaning and order as the adapters send them today; text still streams as it comes |
| `step` | `step:<n>` | Unchanged |
| `screen` | `<run>:screen` | Unchanged |
| `thread_finished` | `finished:<run>` | `thread.idle`, `thread.failed`, `thread.done` |
| `model_changed` | | Unchanged, with the harness on a switch |
| `run_moved` | `move:<run>` | Unchanged |
| `quiet_line` | `restore:<run>`, `retired:<thread>:<model>` | Unchanged |
| `quiet_line` | `lost:<run>` | "... restarted, so this run started again from where it stopped" no longer appears where the agent went on by itself |

### The project's chat

| Event | Id | Stays |
| --- | --- | --- |
| `thread_started`, `thread_state` | `card:<thread>` | Unchanged |
| `session_state` | `coordinator:<turn>` | `running` when the coordinator begins on something, `idle` when it is done |
| `thought`, `tool_call`, `chat_message` | `co:<turn>:<id>` | In order, with `turn` set |
| `turn_end` | `turn:<turn>` | With its duration and how much it read |
| `host_changed`, `relay`, `quiet_line` | | Unchanged |

### What you do

| You | Stays |
| --- | --- |
| Write during a turn | Claude Code reads it at its next step, the others when the turn ends |
| Steer | The turn is stopped and the agent goes on with your words |
| Stop | The turn ends, the agent keeps what it knows |
| Pause, resume, resolve, reopen | Unchanged |
| Pick another model | From the next turn |
| Pick another harness | At once when a turn runs, else with your next message. It now knows the whole talk instead of a summary |
| Reach a limit | "Waiting for the limit reset at 14:00", and the thread goes on by itself |
| Lose a computer | After a minute its threads go on elsewhere, "moved to another computer, nothing lost" |
| Retry a failed thread | It goes on where it stopped |

### What does change, in what an app already shows

- Fewer interruptions: no line about a restart where nothing was lost, and no failed thread for a program that a
  second start brings back.
- A thread that says it works, works. One that hung is started again, or fails with Retry.
- Two messages that waited for the same turn are read together by every harness, as Claude Code does today.
- A desktop that an agent works on goes on over a restart too, and is shown again as soon as the connection is there.

If a part cannot be built without changing a flow, it is left out and brought to the owner.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Build stage 1, the durable core? | Yes; small repairs of today's core only | Yes | 85%: a prototype ran 40,000 made-up stories and 2,478 random kills of real processes and lost nothing | Yes | Owner, 2026-12-23 |
| D2 | Repair three faults of today's core first? | Now; with the new core | Now | 90%: each is small, and each can stop a thread or a coordinator today | Now | Owner, 2026-12-23 |
| D3 | May the broker keep a sealed copy of every line? | Yes, sealed with the project's key; no copy | Yes | 80%: without it an agent waits for its computer; the broker cannot read it | No copy. The answer of 2026-12-23 was yes | Owner, 2026-12-24 |
| D4 | What holds a project's records on a computer? | One SQLite file; Postgres as today | One SQLite file | 80%: one program less to install, start, update and back up | Postgres as today: the move was a part of the stage that is dropped | Owner, 2026-12-24 |
| D5 | Does the coordinator get a shell? | No; a workspace with git | No | 75%: it decides and delegates; what it writes goes through the project's one writer | No shell. This replaces D26 to D30 of [persistent-agents](../persistent-agents/README.md) | Owner, 2026-12-23 |
| D6 | May a flow or a screen change with the core? | No; where it helps | No | Owner's rule | No. Only the new interface design changes them | Owner, 2026-12-23 |
| D7 | Who goes on when a computer does not come back? | The same agent, from a copy; a new one, from a handoff | None asked for | Owner's rule | [A new one](#when-a-computer-is-gone): the coordinator and the project keep the progress, the memory and the files | Owner, 2026-12-24 |
| D8 | Are there agents that last? | Yes; only for a thread | None asked for | Owner's rule | No. An agent is there for its thread and ends with it. This drops [persistent-agents](../persistent-agents/README.md) | Owner, 2026-12-24 |
| D9 | Does each thread get a container? | Yes; a folder of its own | None asked for | Owner's rule | No. A worktree or a new folder on a branch of its own is enough, and a container makes the code harder. This drops the rest of [agent-sandboxes](../agent-sandboxes/README.md) | Owner, 2026-12-24 |
| D10 | What does the coordinator know of machines and threads? | What it asks for; how all of them stand | None asked for | Owner's rule | How every machine of its project stands, and whether the agent of each thread is alive | Owner, 2026-12-24 |

## Out of scope

- Looks, screens and flows. They belong to the new interface design.
- Sign-in, pairing and recovery stay as they are.
- More harnesses, an effort picker, accounts to fall back on at a limit.
- Billing, limits on use.
