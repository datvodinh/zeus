# The durable core plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-23; the owner approved all of it that day and wants no stop
between stages. This page plans stage 1 in full; each later stage gets its own section here before its first line of
code.

## Constraints

- **No flow changes.** [What the apps see](README.md#what-the-apps-see) is the contract. `apps/**` and `design/**`
  belong to the new interface design; this project does not touch them before stage 4, and stage 4 starts after that
  design is merged.
- **Beside, not instead.** Every part goes to `main` switched off. A project moves to the new core one at a time, and
  back as long as the old one is there.
- **The seam stays.** The project side and a computer keep talking in runs (`RunAssigned`, `RunInput`, `RunFinish`,
  `Heartbeat.runs`). Additions only, so an older daemon and an older broker go on working. Contract numbers are taken
  at the merge: the interface design has v1.94.
- **Every computer.** Linux, macOS and Windows. What was not run on one is said so, here and in
  [gaps.md](../../engineering/gaps.md).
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

## Parts of stage 1

| Part | Work | Done when |
| --- | --- | --- |
| P1 | **The core.** Lines, items, `Read`, `Next` and the note to the next program, as pure functions, with made-up stories as property tests | Tests T.1 to T.6 pass; each rule's test fails when the rule is taken out |
| P2 | **The keeper.** `daemon keep`: hosts a harness adapter, its tool socket, its way out and its SSH agent; numbered records, orders with ids; a control group on Linux, a session on macOS, a group of its own on Windows | T.7 to T.13 pass on Linux, macOS and Windows |
| P3 | **What a stay has on its computer** comes out of `runner`: folder, lease, env file, project files, way out, sign-in, desktops, briefs, tools, checkpoints, used by both cores | The daemon's tests and the end-to-end suite pass, unchanged |
| P4 | **Threads on the new core.** The journal in SQLite, the loop, the mailbox (`agent_mail`), the copy of the lines (`agent_lines`), the wire, the switch per project | The whole Go and web end-to-end suite passes with the new core on; T.14 to T.24 pass |
| P5 | **One handoff.** A switch and a move in the middle of a turn, the whole talk for another harness, a limit, a retry | T.25 to T.29 pass |
| P6 | **At once.** What a stay asks for comes with its assignment; a program is opened before its folder's slow parts where it can be; an update no longer waits for agents | T.30 to T.32 pass; the timings of `mise run perf` are in this plan |
| P7 | **The coordinator** on the new core | T.33 to T.37 pass; its end-to-end tests pass with the new core on |
| P8 | **Commands that outlive the harness.** The keeper owns the commands of a harness that lets it (Claude Code, OpenCode) | T.38 and T.39 pass |
| P9 | **Moving over.** On for new projects, then for the others; scripts and the computer-use loop too; the old parts deleted | The old parts are gone from the code and the docs |

### P1: the core

`shared/agent/`: used by the daemon, and by the project side for what a line means.

- `line.go`: the kinds of line, as Go types over the wire messages of P4.
- `read.go`: a journal as a state: what waits, what a turn took and did not finish, the sessions and how far each
  knows, limits, failures, cuts, what the last program is and where in its records the journal is.
- `next.go`: `Next`, and nothing else that decides.
- `note.go`: what the next program is told.
- `story_prop_test.go`: a computer, a keeper, harnesses that behave badly, a project side and a connection, all made
  up, driven by random events. After every story: every message was answered once, in order; every step was done once;
  nobody waits for something that will not come.

### P2: the keeper

`worker/daemon/keeper/`. The daemon talks to it over a unix socket, one JSON object a line, as `toolsock` does.

| Order | Does |
| --- | --- |
| `from <n>` | Sends every record after `n`, then each new one |
| `start` | Starts a program: the adapter's name and its `Spec`, with an id |
| `send`, `interrupt`, `model` | What `harness.Process` has, each with an id and done once |
| `answer` | Answers a call; what it says is in no record |
| `hide` | The values to hide from now on |
| `have <n>` | The journal has the records up to `n`, so they can go |
| `stop`, `end` | Ends the program; ends the box |
| `ping` | Answered at once. A keeper that does not is taken for hung and ended |

Records: a program's items (as `harness.Item`), a call (tool, hook, host, approval, credential), a call that nobody
waits for any more, an order that was carried out, a program's end.

- **Its own control group.** On Linux with a user's systemd the daemon starts it with `systemd-run --user --scope`,
  which needs no change to a unit that is already installed; ending it is `cgroup.kill`. Without systemd it is a
  session of its own, and what it left behind is found by a variable in its environment. macOS: a session of its own,
  which launchd leaves alone when a job ends. Windows: outside the job, with a job object of its own.
- **What a program talks to** moves with it: the tool socket (`hook`, `mcp`, `git-credential`), the egress proxy,
  whose question for a new host is a call, the SSH agent. A push goes through the daemon as today: the keeper passes
  its bytes on and has no credential to do it with.
- **A box folder** in the state folder says what a daemon needs to go on: the stay, the program, the socket, the boot
  it is from. It is written before the program starts, and nothing secret is in it.

### P4: threads on the new core

The daemon's side, `worker/daemon/agents/`: one file `agents.db` in the state folder (SQLite in WAL mode, every write
on the disk before it counts), one journal for each agent, one loop for each agent that is here.

The project side:

| Table | Holds |
| --- | --- |
| `projects.core` | 0 or 1: which core the project's agents use |
| `agent_mail` | What was said to an agent and is in no line of its journal yet: id, agent, order, item |
| `agent_lines` | The copy of each journal: agent, number, stay, line |
| `agent_calls` | A stay's calls and their answers, so that one sent again is not carried out again; gone with the stay |

The wire, additions to `runs.proto` and `frames.proto`:

| Message | What for |
| --- | --- |
| `DaemonHello` fact `agents` | This daemon has the new core |
| `RunAssigned.core`, `.lines` | Use the new core; how far the project side has the journal |
| `JournalGet` {run, after} | A computer asks for the lines it does not have |
| `RunInput.id`, `.item` | The item, with its id. Sent again until its line is here |
| `RunLines` {run, after, lines} | The journal's new lines. Answered with the last number stored. A line that has an event for the apps carries it |
| `call` on `AgentToolCall`, `ApprovalAsk`, `LeaseGet`, `GitCredentialGet` | The call's id |

A line is opaque to everything but the agent's computer, but for its number, its stay, the event it has for the apps
and the ids of the messages it shows as received. That is what stage 3 seals.

### Later stages

| Stage | Starts when | First to settle |
| --- | --- | --- |
| 2. The wall | P9 is done | A container's image and what it may see; what Windows and macOS get (D8 and D9 of [agent-sandboxes](../agent-sandboxes/README.md)) |
| 3. The post office | Stage 2 is done | Whose key seals the lines, so that a new phone needs nobody's yes; the move of the records from Postgres to SQLite |
| 4. Apps with a copy | Stage 3 is done and the new interface design is merged | What a copy holds and for how long, on a phone and in a browser |
| 5. Lasting agents | Stage 4 is done | The [persistent agents](../persistent-agents/README.md) design, read again on the new core |

## Order

P1, P2 and P3 do not depend on each other and are built in that order. P4 needs all three. P5, P6 and P7 need P4; P8
needs P4; P9 needs all of them. Every part is one or more pull requests to `main`, each with its tests and its docs,
and each is switched off until P9.

## Test design

`e2e:go` tests live in `e2e/go/<feature>`; a property test's name ends in what it promises. The suite that proves that
no flow changed is the one that exists: `AGENT_CORE=1` turns the new core on for a test stack.

| # | Part | Behavior | Test |
| --- | --- | --- | --- |
| T.1 | P1 | Whatever happens in between, every message is answered once and in order | `TestEveryMessageIsAnsweredOnce` |
| T.2 | P1 | A journal read twice, or in two pieces, says the same | `TestAJournalSaysTheSameHoweverItIsRead` |
| T.3 | P1 | An agent never waits for something that will not come | `TestNobodyWaitsForever` |
| T.4 | P1 | A program that hangs, dies or does nothing is started again, and after the limit the thread fails | `TestAProgramThatDoesNotWorkIsNotForever` |
| T.5 | P1 | What a new program is told holds every word it does not know, and nobody can write the note's mark | `TestTheNoteTellsWhatTheSessionDoesNotKnow` |
| T.6 | P1 | A limit, a pause and a switch keep what was open | `TestWhatWasOpenStaysOpen` |
| T.7 | P2 | A program goes on while its daemon is replaced, and the next daemon hears everything once | `TestAProgramOutlivesItsDaemon` |
| T.8 | P2 | An order sent twice is carried out once | `TestAnOrderSentTwiceIsDoneOnce` |
| T.9 | P2 | A call waits through any number of daemons and is answered once | `TestACallWaitsForTheNextDaemon` |
| T.10 | P2 | Nothing of a box is left when it was ended, whatever its program started | `TestNothingIsLeftOfABox` |
| T.11 | P2 | A keeper that hangs is found and ended | `TestAKeeperThatHangsIsEnded` |
| T.12 | P2 | A leased value is in no record and in no file of the box | `TestNoValueIsWrittenDown` |
| T.13 | P2 | It outlives a restart of the service it was started from | `TestItOutlivesTheService` (systemd, launchd) |
| T.14 | P4 | A daemon is stopped, killed or updated in the middle of a command: the command ends once, the thread's stream has no gap, nothing twice and no line about it | `TestARestartInTheMiddleOfACommand` in `e2e/go/threads` |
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
| T.30 | P6 | A thread's program starts without waiting for the broker | `TestAThreadStartsAtOnce` |
| T.31 | P6 | An update is taken while agents work, and they do not notice | `TestAnUpdateWhileAgentsWork` in `e2e/go/onhost` |
| T.32 | P6 | An update that does not hold goes back, and the agents still work | `TestAnUpdateThatFailsWhileAgentsWork` |
| T.33 | P7 | The project's computer restarts in the middle of a coordinator's turn: your message is answered once | `TestACoordinatorsTurnOutlivesItsDaemon` in `e2e/go/chat` |
| T.34 | P7 | Your words come before news that waits | `TestYourWordsComeFirst` |
| T.35 | P7 | A coordinator's tool that starts a thread starts one, however often the call is sent | `TestOneThreadForOneCall` |
| T.36 | P7 | Another harness for the coordinator knows the talk so far | `TestAnotherHarnessForTheCoordinator` |
| T.37 | P7 | No host left, a limit and a turn that ran out of time show what they show today | the chat suite, unchanged |
| T.38 | P8 | The harness dies while a command runs: the command goes on, and the next program is told how it ended | `TestACommandOutlivesItsHarness` |
| T.39 | P8 | Stopping a turn ends its command | `TestStopEndsTheCommand` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| Each part to `main` | New code, switched off; new empty tables | Nothing uses it | The suite, once with the core off and once with it on | The release before |
| On for one project | The owner's trial broker, one project, by hand | A computer with an older daemon runs its threads as today | Threads, a restart of the daemon in the middle of one, a switch, a move, for some days | The project's switch, at a thread's next stay |
| On for new projects | `project.create` sets the switch | As above | The same, and the broker's log of refused lines and failed stays, which has to stay empty | The default |
| The others | Each project's switch, at a thread's next stay: its first journal line is the talk so far, from the thread's stream | As above | As above | The project's switch |
| The old parts go | The runner, held messages, the notes, the coordinator's turns | A daemon that is too old for the new core is told to update, as today | The whole suite | None after it: the step before stays until no project used the old core for a week |
