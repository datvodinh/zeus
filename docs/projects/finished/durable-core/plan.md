# The durable core plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-23, the day the owner approved it. It is one stage: the ones
that were to follow are dropped or not decided ([README](README.md#where-it-ends)).

## Constraints

- **No flow changes.** [What the apps see](README.md#what-the-apps-see) is the contract. `apps/**` and `design/**`
  belong to the new interface design; this project does not touch them.
- **Beside, not instead.** The old core stays until no project has needed it for a week, so a project can go back to it.
  P1 to P4 went to `main` switched off; the release with P5 to P7 and P9 turns the new core on for every project. The
  owner had the old core deleted on the day of that release.
- **The seam stays.** The project side and a computer keep talking in runs (`RunAssigned`, `RunInput`, `RunFinish`,
  `Heartbeat.runs`). Additions only, so an older daemon and an older broker go on working. Contract numbers are taken
  at the merge: P4 has v1.96, P7 has v1.98.
- **Every computer.** Linux, macOS and Windows. What was not run on one is said so, here and in
  [gaps.md](../../../engineering/gaps.md).
- **No secret on disk that is not there today.** The keeper gets the program's environment, its keys and what to hide
  over its own socket, and keeps them in memory. Values are hidden before a record is written.
- **An old keeper talks to a new daemon.** The socket's messages only ever gain fields.
- Harness adapters import neither daemon nor broker code; `project` imports only `shared`; records migrations go in
  `shared/db/records/`; 500 lines a file, 15 source files a folder.
- Tests first; one test a behavior; a rule about time, order or crashes is a property test.

## What was tried before

On a prototype of 5,000 lines and with small programs, on Ubuntu with Go 1.27 on 2026-12-23. None of its code is
merged as it is.

| # | Hypothesis | Disproved if | Result | Changed in the design |
| --- | --- | --- | --- | --- |
| S1 | One pure function over the journal covers start, retry, resume, restart, switch, move and limit | A made-up story ends with a message lost, answered twice or never | 40,000 stories, 48 million steps, 168,311 crashes, 89,128 switches, 64,271 moves: holds | Eleven gaps closed, among them giving up where nothing starts, and a box that is still being made taken for silence |
| S2 | Real processes survive random kills of daemon, keeper, harness and server | A message without an answer, a file change lost | 8 runs of 4 minutes, 2,478 breaks: all 7,756 messages answered, all 6,436 file changes there | A program that is over can begin nothing: each has its own address |
| S3 | A step is done once, wherever the break is | A step done twice or never | 330 of 330 kinds of call and break; 1,398 breaks in one short step | A yes is used up when the command begins, not when it is heard |
| S4 | A keeper outlives its daemon under systemd | It ends with the unit | Restart: back after 0.08 s; killed: 0.23 s; hung: 1.85 s, the command never noticed. With `KillMode=process` in a unit made for the test | Existing installs have no such unit, so the keeper starts in a scope of its own (P2) |
| S5 | A control group for each box ends everything in it | A process left over | Five processes in three sessions of their own were over 0.7 ms after `cgroup.kill` | A process number is never enough to end a box |
| S6 | Claude Code and OpenCode go on from the journal | A wrong or a missing answer | Nine tests, three times each: 27 of 27 | What the core tells an agent stands in a marked note, which nobody else can write |
| S7 | A file with every line on the disk first is fast enough | A turn that waits for the disk | First words after 135 to 181 ms with the server 60 ms away | |

Not tried: Codex, Gemini CLI and Grok Build with their real programs, macOS, Windows. P2 runs its tests on GitHub's
macOS and Windows machines. The fakes in `e2e/go/fakes` stand for the CLIs, as they do today.

## Parts

| Part | Work | Done when |
| --- | --- | --- |
| P1 | **The core.** Lines, items, `Read`, `Next`, the note to the next program and the loop around them, with made-up stories as property tests | Tests T.1 to T.6 and T.42 to T.47 pass; each rule's test fails when the rule is taken out |
| P2 | **The keeper.** `daemon keep`: hosts a harness adapter, its tool socket, its way out and its SSH agent; numbered records, orders with ids; a control group on Linux, a session on macOS, a job on Windows | T.7 to T.13 pass on Linux, macOS and Windows |
| P3 | **What a stay has on its computer** comes out of `runner`: folder, lease, env file, project files, way out, sign-in, desktops, briefs, tools, checkpoints, used by both cores | The daemon's tests and the end-to-end suite pass, unchanged |
| P4 | **Threads on the new core.** The journal in SQLite, the loop, the mailbox (`agent_mail`), the copy of the lines (`agent_lines`), the wire, the switch per project | The whole Go and web end-to-end suite passes with the new core on; T.14 to T.24 pass |
| P5 | **One handoff.** A switch and a move in the middle of a turn, the whole talk for another harness, a limit, a retry, a folder that goes on from its newest work, and one place that says where a thread runs | T.25 to T.29 and T.49 to T.54 pass |
| P6 | **At once.** A stay asks for all that it needs at the same time, over one connection; an update no longer waits for agents | T.30 to T.32 pass; the timings are in this plan |
| P7 | **The coordinator** on the new core. It sees how its computers and threads stand, and hears when a computer is gone | T.33 to T.37, T.55, T.56 and T.61 pass; its end-to-end tests pass with the new core on |
| P8 | **Commands that outlive the harness.** [Left out](#p8-commands-that-outlive-the-harness) | |
| P9 | **Moving over.** On for every project, new and old, with what was said and done in its threads so far; scripts, the computer-use loop and the agents' desktops too; then the old parts deleted | T.40, T.41 and T.57 to T.60 pass; the old parts are gone from the code and the docs |

### P1: the core

`worker/daemon/agents/agent/`, used by the daemon only: the project side needs of a line what stands outside its body
(below, P4). It does no work of its own: disk, box, connection and clock are given to it.

| File | Holds |
| --- | --- |
| `line.go` | The kinds of line and of item, and how a turn ends |
| `box.go` | What a keeper is told (`Order`) and what it says (`Record`) |
| `read.go` | `State`: a journal read line by line. What waits, what a turn took and did not finish, the open calls, the sessions and how far each knows, what was lost in a row |
| `next.go` | `Next`: the one thing to do now, and every limit. Nothing else decides |
| `talk.go`, `note.go` | A journal as another program reads it, and what the next one is told of it |
| `agent.go`, `act.go`, `hear.go`, `begin.go` | `Agent`, the loop: it writes a line, does what follows from it, and asks `Next` again. `Begin` starts a stay, `Load` goes on with one after a restart |

- **Lines first.** What an agent hears is read into the state, the lines go on the disk together, and only then the
  orders, calls and answers that follow from them go out. After a restart each of those is given again under its id.
- **An agent that met an error is thrown away.** The daemon reads the journal again and goes on, the same as after a
  crash, so there is one way back and it is used often.
- **A text is told to a program once.** One that was handed over in the middle of a turn is in the next one that the
  program begins by itself. When it does not begin one within ten seconds, the program is ended and the next one gets
  the text: told again it could be done twice, since a slow program still goes on with the first.
- **Three clocks.** The time of day is for people. How long an agent has waited is added up while its computer is
  awake. When something happened in a box is counted from when the box was made, since that says what a session holds.
- **The stories** (T.1): computers with daemons, keepers, harnesses and their session files, a project side and a
  person, all made up, on one clock, driven by drawn events. The model in them does what a good one would, and only
  from what it was told. At the end everything heals, and then: every message was answered once, in order; every step
  and call was done once; every program that began a turn knew the whole journal; nobody waits.

Run on 2026-12-23: 9,800,000 made-up stories, and 141 rules of the code taken out one at a time, each noticed by a test
at the size that runs every time.

### What the core asks of the parts around it

Found by the stories. Each is a rule of the part that is named.

| Part | Rule |
| --- | --- |
| Keeper | Each order is done once by its id, and `Did` is recorded for a start, a turn, a text and an interrupt. A start that fails is an end with its reason |
| Keeper | An interrupt names the last record the daemon knew (`Order.Heard`). It is for the turn that ran then: when a turn has ended since, it is dropped. An interrupted turn ends as "interrupted", also where the harness says "error" |
| Keeper | To a daemon that comes back it says which calls and questions wait, and which texts its program has not read |
| Keeper | `Record.Ms` counts from when the box was made. Its file is on the disk within a second; on an orderly shutdown of the computer it ends its program, writes that down and syncs |
| Adapters | A program does nothing before its first text, also when it goes on with a session. It says when it has read a text (Claude Code: `command_lifecycle` "started", for a message sent with a `uuid`); one that cannot is not given texts in the middle of a turn |
| Adapters | A program waits for an answer of ours longer than we do ourselves (`harness.ToolWait`). Gemini CLI does not: after ten minutes its call has failed, and the answer finds nobody |
| Daemon | A box is heard to its last record before the agent is told that it is lost, and before it is told that it was found again |
| Daemon | When it starts it ends and removes every box but the last one of the journal. A box that cannot be opened is over: it is ended, heard to its end, lost, and removed. What is open is told to the agent (`Found`) only for a box that another daemon made |
| Daemon | An older stay on the same computer ends first, its box heard to the end, and only then the next one begins; again and again while the disk is full |
| Daemon | A folder goes on from the newest work that was saved, when that is another computer's. Its own folder is never put back to an older save of its own. An agent whose files lack something that its journal says was done is told so before it goes on ([P5](#p5-one-handoff)) |
| Daemon | The project's files are written out before a turn is given, staged when it ended, and a checkpoint follows |
| Daemon | `Prepare` always ends in `Ready`, and a `Shut` in `Lost`. Lines that did not arrive are sent again with `Online`. When a stay cannot begin, the project side is asked for it again |
| Daemon | A call that is carried out on this computer and cannot be made twice, and that this daemon did not hear itself (`Call.Old`), is answered with "nobody knows whether this was done: look first" |
| Daemon | One daemon at a time has the journals and the boxes. An update's trial runs beside the daemon that it replaces, so that one lets go of them first, and takes them back when the trial fails |
| Project side | A stay is assigned with everything that waits. A stay that only heard of it later could be over before it did, and the next one too |
| Project side | Whenever something is said, everything that waits goes out, in order, in one message: one item alone could overtake an older one that was lost |
| Project side | It says how far it has the journal and what waits whenever it is asked, and it is at every connection. It can have less of the journal than before |
| Project side | Lines of a stay that is not the latest are refused. A call is carried out once its line is there, for the latest stay, once for each id, and not at all when a turn has ended since whose end does not list it |
| Project side | It keeps a call and its answer until a line has the answer (`Got`) or the end of a turn does not list it (`Waits`). When the thread is on no computer by then, or leaves the one it is on, it is given one again |
| Project side | When a stay is over it forgets a waiting change of model, since the next begins with it, and a waiting stop of a thread that is idle. A turn that ends with `More`, or with something in the mailbox, leaves the thread working |

### P2: the keeper

`worker/daemon/keeper/`, which the daemon runs as `daemon keep --dir <box>`. A box is for one stay: a folder in the state
folder with whose it is, its socket and the boot it is from (`box.json`), the records, what has to be ended when the
keeper cannot do that itself (`mark.json`), and a lock that the keeper holds for as long as it lives. Nothing in it
is secret. The daemon talks to the keeper over the socket, one JSON object a line. Fields are only ever added: a keeper
lives longer than the daemon that made it.

| Order | Does |
| --- | --- |
| `from <n>` | Sends every record after `n`, then what is open, then each new record |
| `start` | Starts a program, with an id: harness, model and session, and beside them its opening, which is the rest of the adapter's `Spec`, the daemon's own environment and what its connections give. The program before it ends first |
| `send`, `interrupt` | What `harness.Process` has, each with an id and done once. A `send` changes to its model first |
| `reply` | Answers a call or a question; what it says is in no record |
| `let` | What the agent's connections give from now on: the file a command reads the values from, the keys, what to hide. A value that was given before stays hidden |
| `have <n>` | The journal has the records up to `n`, so they can go |
| `kill`, `shut` | Ends the program; ends the box |
| `ping` | Answered at once |

Records: a program's items (as `harness.Item`), a text it has read, a call or a question, one that nobody waits for any
more, an order that was carried out, a program's end. Each has its number and the milliseconds since the box was made.

- **Daemons come and go.** They count in the order in which they came: one that is gone by now can be heard late, and
  does not push out the one after it. A daemon hears every record after the last that it has, and then once what is
  open: the calls and questions that wait, what each question asks, and the texts that the program has not read.
- **Calls and questions.** A call of one of our tools is a record with its arguments, a value of a connection in them as
  a mark that only this call can turn back, and the core has it answered. A question (may this step happen, may this
  host be reached, which credential is for this repository) is a record without what it asks: that goes to the daemon
  beside the record, and the daemon answers with the broker's word. Both end with the turn they were asked in. A program
  that is being ended hears nothing any more, since it would go on with a "nobody answered" for as long as it lives.
- **A program that does not read** holds whoever writes to it. Each program's orders are carried out one after another
  on their own, and `kill` and `shut` wait for none of them.
- **The file of records** is what the keeper sends from: JSON lines, in pieces of 1 MB, and a piece goes once the
  journal has all of it. What the journal does not have is synced every second. What a full disk does not take stays in
  memory, and the program waits until there is room. A box whose keeper is gone is read to its last whole line; a
  record that is missing before it is an error.
- **What ends with a program.** In the middle of a turn, in a jail, or when its start failed: all that it has started,
  since the next program does the turn again. Between two turns only the harness itself: a server that an agent has
  left running for its person stays, as it does today. After a keeper that was killed or that hangs, the daemon ends
  all of the box.
- **Apart from the daemon** (`keeper/apart`). On Linux with systemd the keeper is started in a scope of its own
  (`systemd-run --scope`, of the user, or of the computer for root), which needs no change to a unit that is already
  installed. Each program has a control group of its own in it, ended with `cgroup.kill`. On macOS, and on Linux where
  that does not work, it is a session of its own. What comes from the program is then found in the process table, five
  times a second, and written into `mark.json`. A process whose parent came and went between two looks is missed. On
  Windows it is outside the daemon's job, with a job object of its own that ends everything together with the keeper.
- **To end what the process table has.** Whoever is found is killed, again and again until two looks in a row find
  nobody. macOS says who started a process also when that one is gone, by ids that it never gives twice, so who starts
  another before it is killed is no way out. Linux does not, so there all of it is stopped before any of it is killed.
- **Nothing else is ever ended.** Only the control group with this box's name, or a process that a look has seen with the
  id that was written down (macOS counts them, on Linux it is the number with the time of the start), and only in the
  boot it was written down in. Everybody comes from the computer's first process, so that counts for nobody, whatever a
  file says. A look that fails says nothing: nobody is taken for gone.
- **Who gives orders.** The socket is the person's own, and a process of the box is not heard there: it could answer its
  own questions. Without control groups, one that has got rid of its parents is taken for somebody else.
- **Hung.** The daemon asks every 3 seconds. After 20 questions without an answer it ends the box and hears the rest
  from the file. Questions are counted and not time, so that a computer that slept takes nobody for hung.
- **Nobody comes.** A keeper that had no daemon and nothing new to write down for an hour ends itself; one that no
  daemon ever came to does after a minute, and one whose box was removed at once.
- **What a program talks to** moves with it: the tool socket (`hook`, `mcp`, `git-credential`), the egress proxy, whose
  question for a new host is a question of the program's, the SSH agent, the file with the values of its connections.
  It is one package, `worker/daemon/doors`, taken out of `runner` and used by both cores. A push goes through the daemon
  as today: the keeper passes its bytes on and has no credential to do it with, and waits a minute for a daemon.

### P3: what a stay has on its computer

One package, `worker/daemon/workplace`, taken out of `runner`. `Places` is the computer's side of it (its folders, the
clones, the sandboxes); `Places.Open` gives a `Place` for one stay. Today's runs use it from this part on, so the whole
suite says whether it still does what it did.

| A place gives | With |
| --- | --- |
| The folder, with the project's files and the saved work | `Folder`, `FromBase` |
| What may be used and for how long | `Lease`, `Keep`, `File`, `Given` |
| What a program is started with | `Doors`, `Program` (sign-in, home, brief, variables, tools), `Prompt` |
| Our tools and the desktop | `Tool`, `Allow`, `Credential`, `Desk` |
| What is kept of the work | `SyncDown`, `SyncUp`, `SaveCheckpoint`, `PushBranch` |
| The words a thread shows of a step | `Steps` |

Everything a place says goes to a `Stream` that it is given: a run sends it to the broker at once, and the new core
writes it into the journal first. The values of the connections are hidden there, in one place for both. A place knows
nothing of programs, turns and orders, and nothing in it outlives the daemon but its files: a daemon that comes back
opens the place again.

### P4: threads on the new core

An agent is a thread, and a stay is a run: the agent's id is the thread's, and the stay's is the run's. A run uses the
new core when its project does and its computer has it. The next run of a thread can be one of the old core and the one
after that a stay again, on another computer or the same.

The daemon's side is `worker/daemon/agents/`, around the core of P1, with a goroutine for each agent that is here:

| File | What it does |
| --- | --- |
| `agents.go` | The stays that are here. A daemon that starts goes on with those of the last one, and ends the boxes that belong to none |
| `stay.go` | One stay, from its assignment until nothing is left to do: one life after another, the next where the last could not go on |
| `life.go` | A core that has read the journal: what it orders is done beside it, and what comes of that is told to it one after another |
| `ready.go`, `box.go`, `calls.go` | The place and the keeper that it works with, the orders over the line, our tools and the questions |
| `post.go` | What the project side is told, in its order: that the program runs, the lines, what a turn used between the lines before and after it, and last that the stay is over |
| `gate.go` | The push gate for programs that outlived the daemon they were started by |
| `disk/` | `agents.db` in the state folder, SQLite in WAL mode: every write is on the disk before it counts. A journal goes a week after its agent's last stay |

The project side is `project/threads/journal.go` with `project/journals` (the tables) and `project/inbox/wait.go` (a
question that is asked again):

| Table | Holds |
| --- | --- |
| `projects.core`, `runs.core` | 0 or 1: which core a project's agents use from their next run on, and which one a run uses |
| `agent_journals` | How far the copy of each journal is, which run may add to it, and what the last turn's end said |
| `agent_lines` | The copy: agent, number, run, line |
| `agent_mail` | What was said to an agent and is in no line of its journal yet, in order |
| `agent_calls` | The calls that an agent still wants, with their answers, so that one sent again is not carried out again. They outlive a stay |
| `approvals.calls` | The questions that wait on a card, by their ids |

The wire (contract v1.96, and v1.98 for the first row):

| Message | What for |
| --- | --- |
| `Machine.all_agents` in the hello | This daemon keeps the journals of all its agents. Those of 1.28 and 1.29 say `agents`, which nobody listens to any more: they know no talk (P9), no scripts and no coordinator |
| `RunAssigned.agent` (`AgentStay {lines, items}`) | The run is a stay: how many lines the project side has, and what waits for the agent |
| `RunInput.items` | Everything that waits, each with its id. Sent again until a line shows it |
| `RunLines {run, after, lines}`, `RunLinesAck {upto, items}` | The journal's next lines, and how far the project side has them, with what waits for the agent. Without lines it only asks |
| `JournalGet {run, after}`, `AgentLines {lines, more}` | The lines that a computer does not have, a page at a time |
| `AgentToolCall.call`, `.line`, `AgentToolResult.refused` | The call's id and the line that shows it. `refused` is the tool's own no, which is an answer; an error is none |
| `ApprovalAsk.call` | The question's id |

A line is opaque to everything but the agent's computer, but for its number, its run, the event it has for the apps,
the id of the item or the call whose answer it shows as received (`got`), whether the agent has something to do now
(`more`), and at a turn's end which results the agent still wants (`over.waits`).

How both sides keep one journal:

| When | What happens |
| --- | --- |
| A stay begins | The computer asks for the lines from the last one that the project side was known to have, and compares. What it has beyond them stays, unless others came since |
| Its folder and its keeper | are made meanwhile, beside each other, so that a thread starts as fast as today and an editor can be opened on it at once |
| Lines come twice | They have to be the ones that are there: with others the computer has another journal, as after its disk was put back, and loses the agent (`conflict`). So how far the project side says it is counts only up to the last line that was sent |
| A computer loses its journals while it has an agent | The project side gives it the same run once more. It begins with the lines from there, in a program with the next number |
| The project side gave a run up that was still there | Its lines are taken all the same, until the agent has a newer run |
| The project side is away | The agent works on. It is asked every few seconds with nothing first, since what waits can be megabytes; a stay that has to begin waits without an end, since nobody could be told why it fails |
| The project side has fewer lines than before, as after a move to its standby | The computer asks at each connection how many there are, and sends the rest again |
| You write while the computer is off | The next daemon makes the box at once, and starts a program in it when the project side has said what waits, or after ten seconds: later it would come in the middle of a turn, and not every harness reads it there. A program that is still there goes on at once |
| A program asks for a yes | The card comes after what the agent said before: the question waits for those lines to get there, for two seconds at most |
| You write as a turn ends | The mail is read again before the thread counts as idle and right after, so either the thread stays in a turn or the message puts it in one |
| Nothing is left to do | With a program the stay waits for more, as long as its computer closes idle sessions after (ten minutes, or what you set). Without one it is over at once, unless the answer of a call is still to come |

No line has the value of a connection. What a program calls a tool with has a mark in its place, which only this very
call can turn back; what a tool says has the name of the variable.

`AGENT_CORE=0` in a daemon's environment turns the new core off on its computer: it no longer says that it has it, and
the projects made there get today's core. `DAEMON_AGENT_LIMITS` changes the limits of [P1](#p1-the-core) for an
end-to-end test, as JSON in milliseconds.

### P5: one handoff

A move is a new stay on another computer, and so is a switch of harness, on the same computer or another one. A switch
of model is an item (`model`). There is one way to hand an agent over, and it is always the same: the old stay ends,
its computer brings what is not here yet, and the next stay begins with the journal and the newest work.

```mermaid
sequenceDiagram
  participant A as Computer that has the agent
  participant P as Project side
  participant B as Next computer
  P->>P: the run is over, the next one is made and waits
  P->>A: RunCancel
  A->>P: the last lines of the journal
  A->>P: the work folder as it is after them
  A->>P: RunFinish: nothing more comes
  P->>B: RunAssigned, with the journal and the newest work
```

| When | What happens |
| --- | --- |
| The computer that has the agent is there | The next run is made at once and stays `queued` until that computer says that its stay is over: with that it has brought the last lines, and after them the work folder (`Hub.give`, `Hub.letGo`) |
| That computer is away, goes away, or takes longer than a minute | The next run begins with what is here. A heartbeat of either of the two looks again |
| It knows nothing of the stay any more | Two heartbeats without it let the agent go |
| The next stay is on the same computer | It waits for nothing: journal and folder are there |
| A folder is saved | after each turn, and when a stay is over also in the middle of one, but only once the project side has the lines up to it. It is sent again until it is kept, by the next daemon too (`agents/saves.go`). One that is refused, as one that is too large, is not sent again before more was done |
| A turn lasts | The folder is saved every five minutes too, from an index of its own, so that nothing of the agent's is touched. That save is for a computer that does not come back: it shows nowhere, and the one at the end of the turn is made in any case. It is broken off when that one is due |
| Saves arrive in any order | The newest is that of the thread's last run, and of one run that after the later line of the journal: each says after which line it was made (`line` in the checkpoint's description) |
| It cannot be fetched whole | It is fetched again, ten times in two minutes, not counting the time in which the project side is away |
| The files are older than the journal, or could not be restored | The agent is told so once, as an item of ours, before it goes on |
| A turn was cut off | The next program gets the turn again, with all that was said and done in it, and hears why it was cut off |

One place says where a thread runs, and that holds for both cores:

| What can happen | Rule |
| --- | --- |
| You do something in the moment a computer speaks, goes away or is given up | Whoever gives a thread a run, moves or ends that, or puts the thread to rest has the thread for itself meanwhile (`Hub.alone`). What others are told of it comes after |
| The project side is stopped in the middle | How a run begins or ends and what becomes of its thread is one transaction, and so is a message or a new model with what the agent is told of it. A thread with something to do and no run is found and placed, every 20 seconds (`Hub.PlaceStrays`) |
| It is stopped right after | At its start it shows the apps each thread that they were last shown otherwise (`Hub.ShowThreads`), and waits for the limits that threads wait for (`Hub.AwaitResets`) |
| A computer is gone for good | Each mirror of the broker names the computers that have been away for `-move-after`, so a restart in that minute does not lose it (`Side.StayAway`) |

Left as it is: what others are told of a thread's new state (a schedule's end, a thread that asked another one) is lost
when the project side is stopped right after it. Its coordinator's wake is stored with the state (P7). What a turn that
is cut off by a move changed in the project's own files stays on its computer: only a turn that ended sends them.
Work over 200 MB goes to its branch once, so a later move starts from that.

### P6: at once

**A thread's start.** A broker that is far away was asked thirteen things, one after another and some of them over a new
connection each: what the agent's connections give, the project's files, the credential of its repository, what the
project remembers. Now all of it is asked for at the same time (`Place.Ready`), over one connection.

| What | How |
| --- | --- |
| One connection | All plain requests of a daemon share one (HTTP/2, `reach.Web`, `link.HTTPClient`). It is asked every 10 seconds whether it still leads somewhere, and goes with the certificate it shows and with a new socket |
| The project's files | 16 at a time. One that another agent on this computer has with the same SHA-256 is taken from that copy, so the second thread of a project asks for the list alone (`workplace/bring.go`) |
| The repository | Threads that start together share one fetch: one that began after a thread asked is new enough for it (`gitclone.Shared`). The base branch comes with it, where it took a second fetch before |
| The files again | They are asked for as the folder is made and not once more, when they were asked for after the stay came |

Measured with a line that takes one second each way (T.30): the program began after 23.4 seconds, and now after 3.2. With
the broker beside it, it is 0.5 and 0.4.

What a stay needs could also come with its assignment. That would save one more round trip, put its credentials into an
event and into `agents.db`, and hold the thread while the broker is asked for them, so it is left.

**An update.** A daemon waited until no agent worked. Now it waits for what would end with it, which is a run or a
coordinator's turn of the old core. The agents of the new core go on, and so do their desktops (P9).

| When | What happens |
| --- | --- |
| The new version is there | The daemon lets go of the journals and the boxes, and starts it as a trial. Programs work on: their network, tools and hooks are the keeper's. A push that is on its way may end first, for ten seconds |
| It connects | It goes on with every agent |
| It does not connect | After 45 seconds the last version is back. That is less than the minute after which the project gives the threads to another computer |
| It cannot open the journals | It ends at once, and says no hello |
| A tool that cannot be used twice was at work | The agent hears that nobody knows whether it was done, as after any restart |

What has to hold from now on, since both versions are there at the same time:

- A keeper runs on from the version that started it, and the helpers of its program (`hook`, `mcp`) are the new version's.
  In what they say to each other fields are only ever added.
- A daemon passes over a kind of line that it does not know. So a new kind is written only once the version that one could
  go back to knows it.
- On Windows the file of a program that runs can get another name, and cannot be removed. The binary of the version before
  the last one, from which a keeper may run, is put aside (`Updater.clear`).

### P7: the coordinator

A project's coordinator is an agent like those of its threads: its computer keeps its journal and has it in a stay, and
its program is in a keeper's box. What wakes it is one thing said to it (an item). It hears them one at a time, so each
has its own turn, tools and time limit, as today. One row says where it stands (`coordinator_agents`).

```mermaid
sequenceDiagram
  participant T as What happens in the project
  participant P as Project side
  participant C as Computer that has the coordinator
  T->>P: a wake: your message, a thread that is done, a schedule
  Note over P: it waits in "wakes" until the one before it is done
  P->>C: the wake, as one item of its mail
  C->>P: the lines of its journal, which the chat shows
  C->>P: calls of its tools
  C->>P: the end of its turn
  Note over P: what becomes of the wake is stored with it, and the next one is given
```

| What can happen | What happens |
| --- | --- |
| Several things wait | What a person wrote, decided, changed or took back comes before news, on both cores |
| The daemon ends in the middle of a turn | The program works on, and nothing is handed out again |
| The program or its computer is lost | The coordinator goes on in its next stay, from its journal |
| A turn ends | One step says what becomes of its wake, the same on both cores (`judge`): it is done, it is tried once more after an error, the next host takes it at a limit or without a sign-in, or nobody is left |
| Its time is over (3 minutes for your message, 5 for anything else, as today) | It has failed. The coordinator is told to drop it, its calls are refused, and the next wake waits until it has ended. Time counts while its computer is there |
| It calls a tool | It is carried out once, however often the call is sent. The step is in the journal before the call goes out, so what was said before it is in the chat before it (`keeper/steps.go`) |
| Another host takes over | It begins in the middle of what the one before it did, with the same journal. It is told 40,000 tokens of it at most |
| There is nothing to do | The program ends. The next wake begins one in the harness's own session |
| The journal has more than 5,000 lines | The next wake begins a new one, with the session, and with what a new host is told of the project today |
| The project's computer has an older daemon | It has the coordinator as today, and its journal is dropped: the next one begins with what a new host is told |

What it knows of its computers and threads (`chat/now.go`). It is told all of it when it begins with a new journal or a
new host, the open threads and all computers with each word of a person and when a computer is gone, and its tools
`fleet` and `list_threads` answer with it at any time:

| Of | It sees |
| --- | --- |
| Each computer that the project may use | Whether it is there or since when it is away, its role, how many agents run there and for how many more there is room, which of its threads are there, which agents a thread could start with and what keeps it from others: no key, a limit, no sign-in |
| Each thread | Whether its agent is alive, starts, or rests between turns, or why there is none; where it is; when it did something last, and what |

A computer that is given up (away for more than a minute, revoked, or kept for coordinators) wakes the coordinators of
the projects whose threads were at work there (`machine.gone`), with the names of these threads. The project side knows
since when a computer is away also after it was started again itself: the broker's mirror brings the time.

A thread's end, and the wake by which the coordinator hears of it, are one transaction (`Hub.endTurn`). Before, the wake
came after it and was lost when the project side was stopped in between: nobody told the coordinator that the thread was
done, on either core.

### P8: commands that outlive the harness

Left out. Most of what it was for is there without it: a daemon that restarts, is updated or crashes leaves the harness
and its commands alone (P2). What is left is a harness that dies by itself in the middle of a command. It takes the
command with it, and the next program hears which step was cut off, looks, and does it again.

| Way to keep the command | Why not |
| --- | --- |
| The keeper runs every command, and the harness a stand-in that waits for it (a hook of Claude Code that rewrites the command, a plugin of OpenCode) | Every command of every thread runs another way for the sake of a rare case: its input, its time limit, how it is stopped and what of its output the agent reads would each have to stay as they are |
| The command alone is left to run when its harness dies | The keeper has to know which of the harness's processes is the command of which step. No harness says so |

### P9: moving over

The new core is on for every project from the release that has P5 to P7: for new ones (`side.Config.Core`) and for those
that are there (records migration `00064`, when the project's computer has the new version). A thread moves with its next
run, so a run that is under way ends the way it began. A coordinator moves with the next thing that wakes it.

An agent that had no journal so far does not begin from nothing:

| What it had | What becomes of it |
| --- | --- |
| A session of the same harness on the same computer | The first program of its journal goes on in that session (`AgentStay.session`), and is told only what is new |
| What was said and done in its thread | One item of a kind of its own (`talk`), made of what the thread shows: who said what, each step with what came of it, the last checklist, at most 100,000 characters (`threads/talk.go`). It is a line of the journal like any other. A program that goes on in the session of then is not told it; every other one is, today or after a later switch |
| Something to do now | Comes after the talk, in today's words: your message, or where a turn that was cut off had stopped |
| A run without a journal in between, on a computer with an older daemon | Works as today, from today's few words about the run before. When the thread is back in its journal, what was open there is settled, and what that run did is told as the talk |

The way back of 1.30.0, in case something had been wrong with the new core. Each held from a thread's next run on:

| For | How |
| --- | --- |
| One project | `UPDATE projects SET core = 0 WHERE id = '...';` in the records of its computer |
| One computer | `AGENT_CORE=0` in its daemon's environment |
| An older release | The projects first, since that release has the new core too, but not all of these parts: the statements in [the deployment checklist](deployment-checklist.md#back-to-an-older-release). A thread goes on with its next message or with Retry, from a few words about the talk so far |

**What used to run in the daemon** came over too, so nothing of an agent ends with its daemon any more:

| What | How |
| --- | --- |
| A schedule's script | It is an agent whose program is one command: the last one that the app itself gave it. Nothing that anybody else says is ever run. It goes on over a restart, and starts from its beginning when its program is lost, as before |
| The computer-use loop | It runs in the keeper as the other programs do. What it can do on the screen is given to it as data (`Opening.Offers`), and each step goes out as a call (`Spec.Call`) |
| A run's desktop | A process of its own holds it (`daemon desk`, `worker/daemon/desktops/holder`), in a box under `desks/` in the state folder, as the keeper does with a program. The next daemon finds it (`desktops.Set`). It ends with its run, or by itself when no daemon came for an hour. A power cut ends it, and the agent's next step on the screen starts another |
| What the broker knows of desktops | Each daemon says at every new connection which ones are up, and says it again while the project's computer is away; the answer says who watches. Before, a desktop that was up when a connection broke was shown nowhere until it changed, and who watched one saw a still picture after a restart of its daemon |

**The old parts** were the way back, and were to stay until no project had needed them for a week. The owner had them
deleted on 2026-12-25, the day of the release, once every project was on the new core and every computer of the workspace
said `all_agents`. They went in one pull request:

| Where | What goes |
| --- | --- |
| `worker/daemon` | `runner/`, `utils/spool/`; in `coordinator/` `run`, `turns.go` and `live.go`, after which `doc.go` and `forget.go` join what is left; in `workplace` what only `runner` uses (`SaveCheckpoint`, `Save` with no line, `CallTool`, `Prompt`, `Stream.Settle`, the second way to set up a folder); `RunSetModel` |
| `project` | `threads/held.go`; `RunEvents` and what follows it in `threads/runs.go`; `resumePrompt` and the note of summary and checklist, which is written in three places (`threads/state.go`, twice in `threads/moves.go`); in `chat` the turns in `wakes.go`, `handWake`, `giveBack`, `Reconcile` and `sweep` |
| Records and wire | `held.sql`, `projects.core`, `runs.core`, `AGENT_CORE`, `RunAssigned.prompt` and `.resume_session`, and that the tests run on both cores |
| It stays | `threads/talk.go`: somebody can open a thread from before the journals at any time |

What they left open in the records goes on with a journal (records migration `00065`). The messages that only they used
stay in the contract, marked as deprecated, because `buf breaking` lets none go.

A computer that was off for months comes back with a daemon that runs no agent until it has updated itself, which it does
within a minute of its first connection. Until then its threads wait and say so, as they did for a daemon that was too
old before.

## Order

P1, P2 and P3 do not depend on each other and are built in that order. P4 needs all three. P5, P6 and P7 need P4, and P9
needs P5 to P7. P1 to P4 were pull requests of their own, switched off. All the rest goes out together, as one pull
request and one release (the owner, 2026-12-24); only the old parts were deleted later, the same day.

## Test design

`e2e:go` tests live in `e2e/go/<feature>`; a property test's name ends in what it promises. The suite that proves that
no flow changed is the one that exists. It ran on the new core, and with `AGENT_CORE=0` on the old one while that was
there. The tests that compared the two went with it: T.23, T.24, T.40 and the last one of T.57.

| # | Part | Behavior | Test |
| --- | --- | --- | --- |
| T.1 | P1 | Whatever happens in between, every message is answered once and in order | `TestEveryMessageIsAnsweredOnce` |
| T.2 | P1 | A journal read twice, or in two pieces, says the same | `TestAJournalSaysTheSameHoweverItIsRead` |
| T.3 | P1 | An agent never waits for something that will not come | `TestNobodyWaitsForever` |
| T.4 | P1 | A program that hangs, dies or does nothing is started again, and after the limit the thread fails | `TestAProgramThatDoesNotWorkIsNotForever` |
| T.5 | P1 | What a new program is told holds every word it does not know, and nobody can write the note's mark | `TestTheNoteTellsWhatTheSessionDoesNotKnow`, `TestNobodyElseCanWriteANote` |
| T.6 | P1 | A limit, a pause and a switch keep what was open | `TestWhatWasOpenStaysOpen` |
| T.42 | P1 | The project side gets every line in order, whatever becomes of the connection and of its own copy | `TestTheProjectSideGetsEveryLine` |
| T.43 | P1 | A daemon that ends between any two things is followed by one that gives the last order again, and nothing else | `TestTheNextDaemonGoesOn` |
| T.44 | P1 | A stay begins with one journal, whatever lines its computer and the project side have | `TestAStayBeginsWithOneJournal` |
| T.45 | P1 | What a program reads late or begins by itself is taken for what it is | `TestWhatAProgramDoesByItself` |
| T.46 | P1 | The apps hear of every end once, and of nothing they did not see begin | `TestTheAppsHearOfEveryEnd` |
| T.47 | P1 | A stop is for everything the agent was about to do, a message that wants to be first only for the turn | `TestWhatAStopEnds` |
| T.7 | P2 | A program goes on while its daemon is replaced, and the next daemon hears everything once | `TestAProgramOutlivesItsDaemon` |
| T.8 | P2 | An order sent twice is carried out once | `TestAnOrderSentTwiceIsDoneOnce` |
| T.9 | P2 | A call waits through any number of daemons and is answered once | `TestACallWaitsForTheNextDaemon` |
| T.10 | P2 | Nothing of a box is left when it was ended, whatever its program started | `TestNothingIsLeftOfABox` |
| T.11 | P2 | A keeper that hangs is found and ended | `TestAKeeperThatHangsIsEnded` |
| T.12 | P2 | A leased value is in no record and in no file of the box | `TestNoValueIsWrittenDown` |
| T.13 | P2 | It outlives a restart of the service it was started from | `TestItOutlivesTheService` (systemd, launchd, Windows' task scheduler) |
| T.48 | P2 | The core on a real keeper: every message is answered while daemons, programs and keepers end at any moment | `TestAnAgentAndItsKeeper` |
| T.14 | P4 | A daemon is stopped or killed in the middle of a command (an update is T.31): the command ends once, the thread's stream has no gap, nothing twice and no line about it | `TestARestartInTheMiddleOfACommand` in `e2e/go/agents` |
| T.15 | P4 | The harness is killed in the middle of a turn: the thread goes on by itself | `TestAHarnessThatDies` |
| T.16 | P4 | Keeper and harness are gone after a power cut: the thread goes on from its journal | `TestAPowerCut` |
| T.17 | P4 | The broker goes away and comes back: messages sent meanwhile arrive once, what the agent did meanwhile is all there | `TestTheBrokerGoesAway` |
| T.18 | P4 | The computer that has the project goes away and comes back | `TestTheProjectsComputerGoesAway` |
| T.19 | P4 | A tool call that was sent when the connection dropped is carried out once | `TestAToolCallIsCarriedOutOnce` |
| T.20 | P4 | A program that goes quiet is ended and the turn goes on; a command that runs long is not | `TestAProgramThatGoesQuiet` |
| T.21 | P4 | A turn without a word or a step fails, with Retry | `TestAnEmptyTurnFails` |
| T.22 | P4 | A thread that is done shows it, whatever number of messages came during its turn | `TestAThreadThatIsDoneSaysSo` |
| T.23 | P4 | An older daemon in a project of the new core runs the thread as today; an older broker with a new daemon too | `TestBothCoresSideBySide` |
| T.24 | P4 | The stream of a thread is the same on both cores, event by event | `TestTheAppsSeeTheSame` |
| T.25 | P5 | Another harness in the middle of a turn: the new one knows what was said and done | `TestASwitchInTheMiddleOfATurn` |
| T.26 | P5 | A computer goes away in the middle of a turn: the next one has the journal up to the last line the project has | `TestAMoveInTheMiddleOfATurn` |
| T.27 | P5 | The computer comes back: it ends its box, and what it did late is not taken for the agent's | `TestTheOldComputerComesBack` |
| T.28 | P5 | The limit resets: the thread goes on with what was open | `TestTheLimitResets` |
| T.29 | P5 | Retry goes on where it stopped | `TestRetryGoesOn` |
| T.49 | P5 | Saved work that could not be fetched because a connection broke is fetched again | `TestSavedWorkIsFetchedAgain` |
| T.50 | P5 | Whichever save of a folder ends last and whenever a daemon ends, a thread goes on from its newest work | `TestTheNewestWorkIsWhatGoesOn`, `TestNothingDoneIsLeftBehind`, `TestAThreadGoesOnWithItsNewestWork` |
| T.51 | P5 | A thread that leaves a computer in the middle of a turn takes all of its work along | `TestAThreadTakesItsNewestWorkAlong` |
| T.52 | P5 | Whatever you do in the moment a computer speaks, goes away or is given up, a thread is where its agent is | `TestAThreadIsWhereItsAgentIs`, `TestAPersonAndAComputerAtOnce`, `TestTwoThingsAtOnce` |
| T.53 | P5 | Whenever the project side is stopped in the middle of something, everything goes on once there is another | `TestTheProjectsSideIsStoppedInTheMiddle` |
| T.54 | P5 | A computer that is gone for good is missed, also when the broker or the project's computer was started again since | `TestAComputerThatIsGoneForGoodIsMissed` in `e2e/go/threads`, `TestEveryProjectKnowsWhichComputersStayAway` |
| T.62 | P5 | The computer of an agent goes away for good in a long turn: the next one has what was done until a few minutes before | `TestAMoveInTheMiddleOfATurn`, `TestALongTurnIsSavedOnItsWay`, `TestWhatIsSentMidwayInATurn`, `TestWorkMidwayInATurnIsNeverPushed` |
| T.30 | P6 | A thread's program starts after three round trips to the broker at most, however much there is to ask | `TestAThreadStartsAtOnce` in `e2e/go/agents` |
| T.31 | P6 | An update is taken while agents work, and they do not notice | `TestAnUpdateWhileAgentsWork` in `e2e/go/agents` |
| T.32 | P6 | An update that does not hold goes back, and the agents still work | `TestAnUpdateThatFailsWhileAgentsWork` |
| T.33 | P7 | The project's computer restarts in the middle of a coordinator's turn: your message is answered once | `TestACoordinatorsTurnOutlivesItsDaemon` in `e2e/go/chat` |
| T.34 | P7 | Your words come before news that waits | `TestYourWordsComeFirst` |
| T.35 | P7 | A coordinator's tool that starts a thread starts one, however often the call is sent | `TestOneThreadForOneCall` |
| T.36 | P7 | Another harness for the coordinator knows the talk so far | `TestAnotherHarnessForTheCoordinator` |
| T.37 | P7 | No host left, a limit and a turn that ran out of time show what they show today | the chat suite, unchanged |
| T.55 | P7 | Whatever happens in between, a coordinator is done with each thing that woke it once, and the chat shows what it said once | `TestACoordinatorIsDoneWithEachThingOnce` |
| T.56 | P7 | Whenever the project side is stopped, the coordinator hears once of a thread that is done | `TestTheCoordinatorHearsOnceOfAThreadThatIsDone` |
| T.61 | P7 | The coordinator sees its computers and whether agents are alive, and hears that a computer is gone, with the threads that go on elsewhere or wait | `TestTheCoordinatorSeesItsMachinesAndWhetherAgentsAreAlive`; `TestTheCoordinatorHearsThatAMachineIsGone` in `e2e/go/chat` |
| T.40 | P9 | A project whose computers get the new version in the middle of its work: the turn under way ends as it began, each thread goes on in its session, and another harness knows the whole talk | `TestAProjectMovesOverInTheMiddleOfItsWork` in `e2e/go/agents` |
| T.41 | P9 | The real Claude Code, Codex and OpenCode go on after a restart, a switch and a move, and know what was said | `mise run e2e:real`, by hand, on small models |
| T.57 | P9 | What an agent from before the journal is told is what its thread shows, and it is told it once | `TestATalkSaysWhatTheThreadShows`, `TestTheTalkFromBeforeTheJournal`, `TestAThreadGoesFromOneCoreToTheOtherAndBack`; half of the made-up stories (T.1) begin with such an agent |
| T.58 | P9 | A script goes on over a restart of its daemon, runs once, and runs nothing but its command | `TestAScriptAndARestart` in `e2e/go/agents`, `TestAScriptRunsUntilItsEnd`, `TestAScriptRunsNothingElse` |
| T.59 | P9 | The computer-use agent goes on over a restart and a power cut | `TestTheComputerUseAgentAndARestart`, `TestTheComputerUseAgentAndAPowerCut` in `e2e/go/desktops` |
| T.60 | P9 | An agent's desktop is there and shown after a restart, a crash and a time without a connection, and after a power cut there is another | `TestAnAgentsDesktopAndARestart` in `e2e/go/desktops`, `TestTheBrokerKnowsTheDesktopsThatAreUp`, `TestADaemonKnowsWhoWatches` |
| T.64 | P9 | What the old core left in a project's records goes on with a journal; a thread and a coordinator wait for a computer with an older daemon until it has updated itself | `TestWhatHadNoJournalGoesOnWithOne` in `shared/db`, `TestAThreadWaitsForAnOlderDaemonToUpdateItself`, `TestACoordinatorWaitsForItsComputerToUpdateItself`; by hand with the programs of 1.29.0 and 1.30.0 |
| T.63 | P9 | The agents, their folders and their saves on macOS and Windows | `go test ./agents/... ./checkpoint ./workplace` in `worker/daemon`, in `native.yml` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1 to P4 to `main` | New code, switched off; new empty tables | Nothing uses it | The suite, once with the core off and once with it on | The release before |
| P5 to P7 and P9, in one release | On for every project, at a thread's next run | A computer with an older daemon runs its threads as today | The suite on both cores, T.40, T.41. Then on the owner's trial broker: threads, a restart in the middle of one, a switch, a move; its log of refused lines and failed stays, which has to stay empty | [The way back](#p9-moving-over), for one project, one computer or all |
| The old parts go | The runner, held messages, the notes, the coordinator's turns | A daemon that is too old for the new core runs no agent until it has updated itself | The whole suite, T.64 | [To 1.30.0](deployment-checklist.md#back-to-1300), with the records set back |
