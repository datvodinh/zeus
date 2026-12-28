# Placement and moves

How the infrastructure layer picks a worker for a piece of work by fixed rules, and how work moves between workers.

## Workers and placement

A worker is a server or a desktop that stays on: a place where agents run 24/7, while nobody watches. A laptop that
sleeps or travels is not the computer to pair ([workers.md](workers.md#which-computers-to-pair)).

You never pick a machine. The coordinator says what a piece of work needs and which workers it prefers, and a pure
function picks a worker that has it. A preference only ranks, schedules' included. Machine and harness names stay out of
the chat and thread bodies; the machine stands in a thread's bar, the agent in the model picker.

## Placement

The coordinator states **needs**; `project/placement` (pure) picks the machine and harness.

```
needs = { kind: computer|code|capability, os?: macos|linux|windows, apps?: [...],
          repo?: owner/name, secrets?: [...], prefer?: [machine names], runtime?: sandbox|host }
```

**Filter:** approved and online; role fits the kind (`code` work runs on `code` or `computer` machines, `computer`
work only on `computer`, `capability` only on nodes); OS
and apps match; holds every named secret (a credential counts as held on every machine its scope
allows); has a harness that is allowed there, matches the thread's fixed harness if any, and has room (parallel cap,
the meter of what that computer runs it on not at its limit, spend cap on a key); Gemini CLI and the computer-use
agent only where the computer's sign-in row says it has their key ([harnesses.md](harnesses.md#what-the-broker-sees)); for
scripts, can sandbox or allows host scripts; fewer than `capacity` runs mid-turn (default 4). The computer-use agent
is offered only for `computer` work, and the script runner only for schedule scripts.

**Rank:** preference (`needs.prefer`: the machine the thread last ran on comes first, so a resume keeps its native
session; then what the coordinator passed, e.g. from an `@mention` in your message; a schedule's machine) >
already has the repo > idle > least busy > a `code` machine over a `computer` one for code work > name.

**Allowed for the project** (`placeAllowed` in `project/threads/place.go`). A thread is placed only on machines its
project may use: the one its coordinator runs on, the ones you always allowed (`Project.machines`, Machine ids) and
the ones you allowed this thread once (`Needs.granted`). It is a hard filter, not a preference. When none of them
fits and another approved machine would, the thread asks you for the best of those and waits (`needs_you`, "Waiting
for you to allow \<machine\>", fix "Answer in the Inbox"); an Allow Once given before any thread was named goes to
the first thread it fits. A machine you refused is not asked for again and a schedule's thread never asks: both
pause with the reason and the fix "Allow it in the project's settings"
([approvals.md](../agents/approvals.md#a-project-asks-to-use-a-machine)). Threads that wait for a machine are tried
again with the paused ones.

**Nothing fits:** the thread is `paused` with the most common reason and its fix. Paused threads are tried again
whenever a place may have opened: a machine joins or changes scope, a turn ends, a run ends or is lost, a thread is
paused or resolved, a computer's sign-in rows change, a limit resets (also one that the project's machine was
restarted before), or a key has room again: on the next day, or when you raise the daily limit. Reasons and fixes
include "No machine has a Gemini key" ("Set GEMINI_API_KEY on a machine, where it starts"), "No agent login has room
right now" ("It starts when a limit resets"), "The API key has reached its daily limit" ("It goes on tomorrow, or when
you raise the limit on the agent's page") and, for a missing secret, "Add \<names\> in Keys".

```mermaid
flowchart LR
  needs["Needs from the coordinator: kind, os, apps, repo, secrets, prefer"] --> filter["Filter: online, role fits, allowed for the project, OS and apps, secrets, a harness with room, capacity"]
  filter -->|none left| paused[The thread is paused with a reason and its fix]
  filter --> rank["Rank: preference, has the repo, idle, least busy, code over computer, name"]
  rank --> placed["run.placed: a machine and a harness"]
  paused -->|"a machine joins, a run ends, a limit resets"| filter
```

Every placement is a `run.placed` event ("Running on mac-mini · idle"); the thread's bar names the machine it is on.
Machine and harness names stay out of the chat and the thread body.

## Moves and checkpoints

A thread moves to another machine **between runs**; a program or a sandbox that runs is never migrated live. The next run
goes on from the agent's journal ([protocol.md](protocol.md#journals)) and from the newest work of its folder, also in the
middle of a turn.

When moves happen today:

- the machine misses two heartbeats (30 s) and stays away for `-move-after` (default 1 minute) without a break: coming
  back and leaving again starts the wait over. From then on the broker names it in every
  [mirror](workers.md#records), so its runs move also when the broker or the project's computer was off in that
  minute, and a project that comes to another computer later has its runs moved there;
- you remove (revoke) the machine.

In the middle of a turn the run is marked `failed` and the thread is placed again, avoiding that machine. Its agent is told
what was said and done, word for word, and that its turn was cut off because its computer went away, and goes on where
it stopped. Between turns the run just closes, and the next message starts one on another computer.

An agent also has to leave its machine when a credential that its run holds is revoked (a connection included), and
at the end of a turn when its API key has reached the daily limit ([usage meters](harnesses.md#usage-meters)). The run
is `finished`, and the thread is placed again, on that machine or another one, if a turn was open or something waits.

```mermaid
sequenceDiagram
  participant M1 as Old worker
  participant P as Project side
  participant M2 as New worker
  M1->>P: the journal's lines as they come, and the work after each turn and every five minutes in one
  M1--xP: misses two heartbeats (30 s)
  Note over P: waits move-after (1 minute) without a break
  P->>P: a run mid-turn is marked failed
  P->>M2: RunAssigned with the latest checkpoint and what waits for the agent
  M2->>P: journal.get, the lines it does not have
  M2->>M2: restores the work, goes on from the journal
  M1->>P: is back: ends its program, and what it did late is kept, but not gone on with
```

**One handoff.** A move, another agent, a retry and the end of a usage limit are the same step. The old run ends, its
machine brings what is not here yet (the last lines of the journal and the work folder), and the next run begins with
both. It waits for them for a minute at most, and not at all when that machine is away (`Hub.give`, `Hub.letGo`). A save
that does not arrive is sent again until it is here, and names the line of the journal it was made after, so that the
newest one is known. An agent whose files are older than its journal is told so before it goes on. What a run that is
moved in the middle of a turn changed in the project's own files since its last turn stays on its machine.

**One active run per thread.** A thread never has two runs that are queued, starting, running or handing off:
`Hub.Place` does nothing while one exists, and the `runs_one_active` unique index refuses a second one. A run that is
`finished` or `failed` never changes state again, and one that runs is not starting any more, however late that is
said (`SetRunState` matches no row for it).

**One at a time.** You can pause a thread, write to it or give it another agent in the very moment its machine speaks,
goes away or is given up. Whoever gives a thread a run, moves or ends that, or puts the thread to rest has the thread
for itself meanwhile (`Hub.alone`). How a run begins or ends and what becomes of its thread is one transaction.

**A thread that was left behind.** The project's computer can be stopped at any point, also right before a thread gets
its next run. Every 20 seconds the project side looks for threads that have something to do and no run, and places
them (`Hub.PlaceStrays`). One whose limits could not be read waits for that look too: a failed read never counts as
room. When the project side starts, it shows the apps each thread that they were last shown otherwise than it is
(`Hub.ShowThreads`).

**What is said to an agent** waits in the project's records until a line of its journal shows it (`agent_mail`): a message
of yours, the coordinator's or another thread's, a new model, a stop. The run that is there gets it at once, unless it
would begin a turn on a key at its daily limit. Else the next one gets it, and it is read once whatever is away or
restarts. A pause keeps what waits. When a thread is resolved nothing that was said before goes on: opened again, it
waits for what you say next.

**A restart of the daemon** ends no run: the next daemon goes on with its agents
([workers.md](workers.md#agents-that-outlive-the-daemon)). A computer that has lost their journals is given the same runs
once more, with the lines that the project has.

How runs follow each other is model-checked in [`formal/Runs.tla`](../../engineering/formal/README.md), and that an agent
reads everything once whatever ends is tested with made-up stories ([property-tests.md](../../engineering/property-tests.md)).
A move is a `run.moved` event, the thread's bar names the new machine, and the chat gets one plain note.

**Checkpoints** carry the work (`worker/daemon/checkpoint`, `project/threads/checkpoints.go`):

1. At every turn end the daemon archives the thread's folder: a git worktree becomes a work-in-progress commit of
   tracked and untracked, non-ignored files, carried as a git bundle against the base commit; a plain folder is a tar.
   Secret files are left out ([security.md](security.md#checkpoints)), and one that the branch has committed stands in
   the commit as it is there (as the base has it when the work is flattened), so it neither reads as deleted nor is gone where the thread moves. Only files that differ
   from the base are read for secrets. If the branch's own history holds a secret, the work is flattened onto the
   base. A file of a plain folder that grows meanwhile, as a log does, is saved as long as it was, and one that is
   gone by then is not in it.
2. It uploads the archive (`PUT /v1/checkpoints/{run}` on the daemon listener). One that breaks off on its way is not
   kept. The project's computer seals it per project and keeps the latest 3 per thread. The latest is the one of the
   thread's last run, so a machine that sends its work late does not take the thread back to it. Over 200 MB
   (`-checkpoint-max`) it refuses (413), and a git worktree is pushed to origin as the work branch `thread/<id>` with
   a quiet line in the thread and no card (audited as `checkpoint.push_branch`), so a move fetches it; a plain folder
   that large is not carried, and a move starts with an empty one.
3. A run that starts on a different machine gets the checkpoint in `RunAssigned` and restores it first (fetch the
   bundle, step back one commit so the changes are uncommitted again). An archive that does not get through whole is
   fetched again, up to ten times in about two minutes, not counting the time in which the project's computer is away.
   If restoring fails, it starts from `origin/HEAD`, its agent is told so, and the thread has a quiet line about it. A
   folder a checkpoint was put into names it (`<thread id>.from`), and that checkpoint is not put over the work done
   since.
4. Checkpoints are deleted 7 days after the thread is resolved (`-checkpoint-keep`).

**A turn that lasts** is saved on its way, every five minutes, so a machine that does not come back takes no more than that
with it (`worker/daemon/agents/saves.go`). Nobody sees such a save: the changes on the thread's card and the work branch
wait for the end of the turn, when the folder is saved in any case. After a large one the next comes later, so that no
more than 100 MB go up in an hour. One is left out when nothing has changed since the last, and while git is in the
middle of a rebase, which has the commits it did not pick yet on no branch. A turn that waits for a person is saved too,
because the answer can come hours later. A schedule's script is not: it begins again from its beginning.

**A worktree is whole, or it is made again** (`worker/daemon/checkpoint/making.go`). From before git starts until the
files, the base branch and the saved work are there, `<thread id>.making` stands beside the folder. A run that finds
it (the computer lost its power, the daemon was ended) removes what is there and makes the folder again; it waits
first for a git that outlived its daemon, which holds a lock on that file, because a git that fails removes the folder
it was making. A folder an older daemon left by half is known by the lock git itself keeps on a worktree until it has
finished. What a stopped git left in the checkout itself goes once it is a minute old (`gitclone.Unlock`): its locks on
branches and settings, and a worktree that it had only begun, with which every later fetch there fails. Threads that start
together share the checkout, with their agents, and git gives up at once when another git changes the same file in it or
makes a worktree of it, on Windows also when it only reads such a file: the daemon's own try again for a second or two
(`gitclone.Run`).

Beside that work branch, a thread's work reaches origin only through the agent's own `git push`, which the broker's
gate takes only to the thread's own branch `thread/<id>` ([secrets.md](secrets.md#the-push-gate)), and the pull
request it opens.

Thread history and state live in the project's records ([hosts.md](hosts.md#a-project-on-its-computer)), never on
the worker that runs the thread, so a move loses nothing but the process and, for computer threads, the desktop.

### A worker that is too old

A worker that is older than the signed release its broker has ([updates.md](updates.md#workers-follow-the-broker)) is given no
agent and no scheduled script until it has updated itself. The broker writes the version it needs beside what it knows of the
worker (`computers.Facts.UpdateTo`), and the mirror takes it to the computers that hold projects. A thread that fits only
there waits with "Every machine that fits has an older version of the app", and starts when one has updated itself.

### What is from before the journals

Agents have a journal since 1.30 ([protocol.md](protocol.md#journals)). What is older goes on like this:

- **A machine with an older version** is given no agent until it has updated itself, which it does as soon as nothing works
  on it any more ([updates.md](updates.md#self-update)). A thread that fits only there waits, and says so.
- **A thread that is older** begins its journal with what it shows of its talk until then (`threads/talk.go`). When the same
  agent starts on the same computer it goes on in the session that knows it, and is told again what was said after the last
  thing that was done there.
- **The records** change with the first start of a newer version (migration `00065`): a run without a journal ends, its thread
  goes on with a new one when it was in a turn, and the messages that waited for the run wait for the agent.
