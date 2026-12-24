# Placement and moves

How the infrastructure layer picks a worker for a piece of work by fixed rules, and how work moves between workers.

## Workers and placement

A worker is a server or a desktop that stays on: a place where agents run 24/7, while nobody watches. A laptop that
sleeps or travels is not the computer to pair ([workers.md](workers.md#which-computers-to-pair)).

You never pick a machine. The coordinator says what a piece of work needs and which workers it prefers, and a pure
function picks a worker that has it. In the design a **pin** also holds work to one worker when results only compare
there; today a preference only ranks, schedules' included. Machine and harness names stay out of the
chat and thread bodies; they show in thread Details, Settings and the model picker.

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
paused or resolved, a computer's sign-in rows change, or a limit resets (also one that the project's computer was
restarted before). Reasons and fixes include "No worker has a Gemini key" ("Set GEMINI_API_KEY in a worker's daemon
environment"), "No agent login has room right now" ("It starts when a limit resets") and, for a missing secret, "Add
\<names\> in Connections".

```mermaid
flowchart LR
  needs["Needs from the coordinator: kind, os, apps, repo, secrets, prefer"] --> filter["Filter: online, role fits, allowed for the project, OS and apps, secrets, a harness with room, capacity"]
  filter -->|none left| paused[The thread is paused with a reason and its fix]
  filter --> rank["Rank: preference, has the repo, idle, least busy, code over computer, name"]
  rank --> placed["run.placed: a machine and a harness"]
  paused -->|"a machine joins, a run ends, a limit resets"| filter
```

Every placement is a `run.placed` event in thread Details ("Running on mac-mini · idle"). Machine and harness names
stay out of the chat and the thread body.

## Moves and checkpoints

A thread moves to another machine **between runs**; a running sandbox is never migrated live.

When moves happen today:

- the machine misses two heartbeats (30 s) and stays away for `-move-after` (default 1 minute) without a break: coming
  back and leaving again starts the wait over. From then on the broker names it in every
  [mirror](workers.md#records), so its runs move also when the broker or the project's computer was off in that
  minute, and a project that comes to another computer later has its runs moved there;
- you remove (revoke) the machine;
- a credential the run holds is revoked (a connection included).

A run mid-turn is marked `failed` and the thread is placed again (avoiding that machine) with "You are continuing on
another computer", the last summary and the checklist. A run between turns just closes; the next message starts on
another computer.

```mermaid
sequenceDiagram
  participant M1 as Old worker
  participant B as Broker
  participant M2 as New worker
  M1--xB: misses two heartbeats (30 s)
  Note over B: waits move-after (1 minute) without a break
  B->>B: a run mid-turn is marked failed
  B->>M2: RunAssigned with the latest checkpoint
  M2->>M2: restores the bundle, continues from the summary and checklist
```

**One active run per thread.** A thread never has two runs that are queued, starting, running or handing off:
`Hub.Place` does nothing while one exists, and the `runs_one_active` unique index refuses a second one. A run that is
`finished` or `failed` never changes state again, and one that runs is not starting any more, however late that is
said (`SetRunState` matches no row for it).

**One at a time.** You can pause a thread, write to it or give it another agent in the very moment its machine speaks,
goes away or is given up. Whoever gives a thread a run, moves or ends that, or puts the thread to rest has the thread
for itself meanwhile (`Hub.alone`). How a run begins or ends and what becomes of its thread is one transaction.

**A thread that was left behind.** The project's computer can be stopped at any point, also right before a thread gets
its next run. Every 20 seconds the project side looks for threads that have something to do and no run, and places
them (`Hub.PlaceStrays`). When it starts, it shows the apps each thread that they were last shown otherwise than it is
(`Hub.ShowThreads`).

**A message while the run's computer is away** (its socket dropped, and `-move-after` has not passed) is held for that
run (`threads/held.go`), not placed as a second run. It goes in when the computer is back and a heartbeat lists the
run, moves with the run when the computer stays away (the new run's prompt ends with it), or starts the next run when
this one ends. Pause and resolve drop it; it stays in the thread. Held messages are kept in the records of whoever runs
the project's side (`held_inputs`, in line per run), so a restart of the broker or of the project's computer keeps
them, and a move or copy of the project carries them; each is taken once, whoever takes it.

**A run lost in a daemon restart.** A daemon that dies takes its harness processes with it. When it is back before
`-move-after`, its runs do not move, and it no longer has them. Each heartbeat therefore also checks the other way
(`threads/lost.go`): a run the broker shows as `running` that two heartbeats in a row did not list is lost. Mid-turn,
or with a message held, it is marked `failed` and the thread is placed again from its summary and checklist, on the
same computer when it fits (which resumes the harness session), with the line "`<computer>` restarted, so this run
started again from where it stopped". Between turns it just closes.

**A run that ends before its agent began** passes on the words it was started with. They stand with the run
(`runs.prompt`) until its agent's first event or summary is stored: a computer that went away before that is given the
same words when it is back, and a thread whose run was moved, lost, paused or failed before it gives them to its next
run. Once the agent has begun, the next run gets the goal, where the last one stopped and the checklist instead
(`goOn` in `threads/moves.go`).

These rules are model-checked in [`formal/Runs.tla`](../../engineering/formal/README.md). Details shows "Moved from linux-02 to mac-mini" (`run.moved`) and the chat gets one plain note.

**Checkpoints** carry the work (`worker/daemon/checkpoint`, `project/threads/checkpoints.go`):

1. At every turn end the daemon archives the thread's folder: a git worktree becomes a work-in-progress commit of
   tracked and untracked, non-ignored files, carried as a git bundle against the base commit; a plain folder is a tar.
   Secret files are left out ([security.md](security.md#checkpoints)); if the branch's own history holds a secret,
   the work is flattened onto the base. A file of a plain folder that grows meanwhile, as a log does, is saved as long
   as it was, and one that is gone by then is not in it.
2. It uploads the archive (`PUT /v1/checkpoints/{run}` on the daemon listener). One that breaks off on its way is not
   kept. The project's computer seals it per project and keeps the latest 3 per thread. The latest is the one of the
   thread's last run, so a machine that sends its work late does not take the thread back to it. Over 200 MB
   (`-checkpoint-max`) it refuses (413), and a git worktree is pushed to origin as the work branch `thread/<id>` with
   a quiet line in the thread and no card (audited as `checkpoint.push_branch`), so a move fetches it; a plain folder
   that large is not carried, and a move starts from the summary.
3. A run that starts on a different machine gets the checkpoint in `RunAssigned` and restores it first (fetch the
   bundle, step back one commit so the changes are uncommitted again). An archive that does not get through whole is
   fetched again, up to ten times in about two minutes, not counting the time in which the project's computer is away.
   If restoring fails, it starts from `origin/HEAD` with the checklist and summary in the prompt and a quiet line in
   the thread. A folder a checkpoint was put into names it (`<thread id>.from`), and that checkpoint is not put over
   the work done since.
4. Checkpoints are deleted 7 days after the thread is resolved (`-checkpoint-keep`).

**On the durable core** ([durable-core](../../projects/durable-core/README.md), switched off for every project so far)
a thread takes its newest work along. Its next run waits until the machine that had the agent has brought the last
lines of the journal and the work folder, at most a minute, and not at all when that machine is away (`Hub.give`,
`Hub.letGo`). A save that does not arrive is sent again until it is here, and names the line of the journal it was
made after, so that the newest one is known. An agent whose files are older than its journal is told so before it goes
on. What a run that is moved in the middle of a turn changed in the project's own files since its last turn stays on
its machine.

**A worktree is whole, or it is made again** (`worker/daemon/checkpoint/making.go`). From before git starts until the
files, the base branch and the saved work are there, `<thread id>.making` stands beside the folder. A run that finds
it (the computer lost its power, the daemon was ended) removes what is there and makes the folder again; it waits
first for a git that outlived its daemon, which holds a lock on that file, because a git that fails removes the folder
it was making. A folder an older daemon left by half is known by the lock git itself keeps on a worktree until it has
finished. Locks a stopped git left on the checkout's branches and settings go once they are a minute old
(`gitclone.Unlock`).

Beside that work branch, a thread's work reaches origin only through the agent's own `git push`, which the broker's
gate takes only to the thread's own branch `thread/<id>` ([secrets.md](secrets.md#the-push-gate)), and the pull
request it opens.

Thread history and state live in the project's records ([hosts.md](hosts.md#a-project-on-its-computer)), never on
the worker that runs the thread, so a move loses nothing but the process and, for computer threads, the desktop.
