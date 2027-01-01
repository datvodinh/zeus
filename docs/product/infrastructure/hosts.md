# Where projects and coordinators run

A project's records and its coordinator live on one of your own computers; this page says which, how it moves and what the broker keeps.

## A project on its computer

Partly built ([the git-as-source-of-truth design](../../projects/git-source-of-truth/design.md)): the records database keeps only the live streams (chat, the event log). Memory, schedules,
policy, the project's instructions and thread summaries become Markdown or YAML in the `.zeus/` folder of the
project's one repository, pushed to your git host; the instructions, thread summaries and memory entries are there now
([Storage](storage.md#storage)). What follows is what is built.

A new project keeps its records on its coordinator's computer: the one you chose, or, when you named
none, the one its coordinator would take at its first turn (the first connected computer that has the host's
harness, one paired for coordinators before the others). The project is created there, so the broker holds nothing
of it even before its first message. A project needs a computer from its first moment: with no computer that can run
a coordinator, `project.create` is refused `unavailable` with reason `no_host` ("Pair a computer that can run a
coordinator first"), and when the computer named (or picked) does not wake within 20 seconds, with reason `away`
("linux-01 is offline: choose another computer or wait for it"); nothing is written. New Project shows the words over
Create.
The computer runs the project side on its own database ([workers.md](workers.md#records)); the broker
writes down only which computer holds the project (`project_homes`) and is the road for everything about it. The
broker holds no project: its database has no project table ([The broker's own records](#the-brokers-own-records)),
and a request about a project, a thread or a run that no computer holds is `not_found`. Where a project is, is written
down. A request about anything else is `unavailable`, with reason `away`, as long as a computer that holds projects and
cannot be asked now may be the one (`homes.Whose`). A project that is in no place
(no `project_homes` row, not deleted) is the computer's that sends its row: a computer paired before with another
broker keeps the projects it made there, and the broker writes down where they are when it first hears of each
(`homes.heard`).

```mermaid
sequenceDiagram
    participant A as App
    participant B as Broker
    participant H as Computer with the records
    A->>B: project.create {coordinator_machine}
    B->>H: relay_request {request} (the app's own request, with a token)
    H->>H: create the project in its records
    H->>B: relay.reply {response}
    B->>B: project_homes: project is on H
    B->>A: project
    A->>B: chat.send {project}
    B->>H: relay_request {request}
    H->>H: store the message, queue the coordinator's wake
    H->>B: host_frame emit {chat event}
    B->>A: the event, with the seq H's log gave it
    H->>B: host_frame machine.event {run_input} for the coordinator's computer
    B->>H: run_input (on its daemon socket, like any computer)
    H->>B: run.lines, agent.tool (as any computer sends them)
    B->>H: host_frame machine.request (the broker sees whose run it is and passes it on)
```

| What | How it travels | Code |
| --- | --- | --- |
| An app's request about the project (it names the project, a thread, or a stream of either) | `relay_request` carrying the request itself, with a token naming who asked; the answer is that computer's response | `gateway/route.go` (`Routed`), `relay.Ask`, `worker/daemon/relay.go` |
| The lists that span projects (projects, approvals, questions, every project's schedules) | Each such computer's, with the broker's own part: the cards of computers that want to join for approvals (`fleet.Cards`) | `Routed.everywhere`, `Routed.own` |
| The Inbox and the list of projects (`inbox`, `projects`: one stream each for all your projects) | The project's computer stores the event in its own log and sends it (`emit`). The broker gives it the next seq of its stream of that name and keeps the latest event of each item with that seq (`shared_kept`), apart from its own events, and how far it read each computer's own stream (`shared_marks`); a replay is what the broker stored itself (a sign-in, a computer asking to join) and what it kept, in seq order. Both survive a broker restart, so an app that opens while a project's computer is off still has its cards; at start the broker says every such project is away. When a computer's project side is ready the broker reads that computer's own `inbox` and `projects` streams from where it stopped. A live event that is not the next of its computer's stream is not taken; the gap is read the same way | `homes/shared.go` (`share`, `readShared`, `Kept`, `LoadShared`), `homes/kept`, `eventlog.Pass`, `gateway.RoutedStreams.Replay` |
| A project whose computer is off | The broker keeps the project's row as that computer last sent it, without the words of its last message (`project_homes.project`; the full row only in memory), lists it marked `away`, and says so on `projects` when the computer leaves. A computer that still counts as running and does not answer the list (its connection is ending) has its projects listed the same way, so none drops out for that moment. A request for the project is `unavailable` (reason `away`). When the computer is back it sends every row again, and an app that began to follow one of the project's streams meanwhile reads it then | `homes.AwayProjects`, `homes.MachineGone`, `homes.catchUp`, `worker/daemon/host/mirror.go` |
| HTTP about the project: an app's file upload, download, thumbnail, a thread's cover or step picture; a computer's checkpoint and its run's project files | The broker takes the request as always (the app's session, the computer's certificate), finds whose records it is about from the project, thread or run in the path, and passes it on: `http.open`, the body in `http.write` pieces of 512 KB, `http.head` for the status and headers, `http.read` for the answer's pieces. Each step is a call, so nothing is held whole on the way and the broker stores none of it. When whoever asked goes away, or their body breaks, `http.drop` ends the request on that computer, whichever step it was at; an answer that breaks there ends as a broken one for them | `broker/internal/server/passed.go`, `homes.Pass`, `worker/daemon/host/http.go`, `side.AppRoutes`, `side.MachineRoutes` |
| The screen of a run of the project | Shown by the broker, as every screen: frames go from the computer that runs the thread to the apps that watch, and are stored nowhere. The broker asks the project's computer which computer and thread the run is on (`run.info`), and has it write who drives into the thread (`stream.append`). The still for the thread's cover goes to the project's computer | `homes/screens.go`, `side.Elsewhere`, `Routed.FromMachine` |
| Git for the project: pull requests and a thread's changes | The project's computer asks the broker for what only the broker has, the GitHub App: tokens (ones that only read, for a computer's git), permits to push through the gate, and each read or change of a repository cross as `control.call` (`github.*`). The broker runs a change, and gives a permit, only for the computer that holds the project. A thread's changes are asked of the computer that ran it (`diff_get`), and its answer goes back to the computer that asked | `seam/remote/github.go`, `seam/remote/writes.go`, `homes.Writes`, `homes.toMachine` |
| An answer to an approval or a question | The broker finds whose records hold it and passes the request on | `homes.Owner` |
| A capability node's recent calls | Each place keeps the calls its own projects' threads made: the broker asks every computer that holds projects and shows the latest of them all | `Routed.Request`, `addNodeCalls` |
| An "always allow" answered on such a card | The computer asks the broker to add the rule to the workspace's saved rules (`control.call` `control.save_rule`); the broker saves it and sends every such computer the new mirror | `seam/remote`, `controlHost.SaveRule` |
| A stream of the project (`chat:`, `thread:`, `files:`, `schedules:`) | Reading it: `host_frame` `stream.head` and `stream.replay`, answered from that computer's log. Following it: the computer sends each event it stores (`emit`), and the broker hands it to the apps that follow the stream without storing it. An app that sees a gap reads it again | `gateway.RoutedStreams`, `homes/streams.go`, `worker/daemon/host/uplink.go` |
| Which streams an app follows now | `host_frame` `stream.watched`, the whole list, when it changes and when the computer's project side starts. The computer keeps an open pull request current at the faster pace while a stream that names it is on someone's screen; the two paces themselves come with the mirror | `homes.TellWatched`, `eventlog.SetWatched`, `forge.SetPace` |
| Events on the streams every project shares (`inbox`, `projects`, and `fleet`, where the project side reports a sign-in's usage) | The computer sends them the same way, and the broker adds them to its own stream of that name. A word on `fleet` about a computer that is not in the broker's `machines` (one a computer knew under another broker) is dropped and read past, so no app lists a computer New Project would be refused. So is a word about a project that another computer holds: it comes from one that was away while a standby or a restore took the project over, and is old. Of a usage meter the broker keeps the latest of each computer, and the apps get one meter for all of them ([harnesses.md](harnesses.md#usage-meters)) | `homes.emitted`, `homes.strangerMachine`, `homes.elsewhere`, `homes/kept/meters.go` |
| What the project side sends one of your computers (a wake, a run, a capability node's call) | `host_frame` `machine.event`; the broker pushes it on that computer's own socket and remembers whose run, turn or call it is. Frames keep the order they were sent in (the broker handles a computer's tunnel frames one after another), so a message for a run never passes the assignment that starts it | `homes.toMachine` |
| What that computer answers (a turn's or a run's events, tool calls, approval asks, the end, a node's result) | The broker finds whose records hold the run, the turn or the call (what it remembered, else it asks: `owns`) and passes the request on as `machine.request`; one about a run nobody holds is `not_found`. When that computer is connected and has not said hello or taken its first mirror yet, as just after a broker restart, the request waits for it (up to 30 seconds) rather than fail as `away` or `not_found` | `Routed.FromMachine`, `homes.Owner`, `homes.readyHome` |
| What the control side asks the project side (a run or a thread it must read, a thread that now waits for a sign-in, a run to stop because a secret it holds was revoked, paused threads to place again, how busy a computer is) | `host_frame` `side.call`, answered from that computer's records. Sign-ins, secrets and your computers read no thread or run table of their own: a run's sign-in report stays with the control side whoever holds the run, Machines adds up the runs every such computer counts and keeps when a computer last ran one (`machine_runs`), and a project's computer is found in `project_homes` | `broker/internal/server/across.go`, `homes.Side`, `worker/daemon/host/sidecall.go` |
| What the project side asks the control side (a lease of a thread's secrets, a model list, a push to your phone) | `host_frame` `control.call`, answered by the control side's own services | `shared/seam/remote` |

### The broker's own records

The broker's database keeps your computers, sign-ins, secrets and leases, settings, the cards of computers that want to
join (`machine_approvals`), when each computer last ran a run (`machine_runs`), which computer holds each project
(`project_homes`), the projects' backups and standby marks, and its own streams (`inbox`, `projects`, `fleet`). It has
no project table: the release that took the projects' records out of the broker dropped
them, with every event of a project's streams (`shared/db/broker`). That release starts only once none of those
tables holds a project; until then it refuses, naming each project, and leaves the database as the release before
left it ([run-a-broker.md](run-a-broker.md#updating)). The release before carried every project the broker still held
to a computer.

### Following the coordinator

A project's records follow its coordinator. When you choose another computer for a project's coordinator
([workers.md](workers.md)) while its records are on the first, a pass every second carries them across once both
computers are connected and nothing is in flight (`broker/internal/server/moves.go`, `worker/daemon/host/moveout.go`). Your
computers do not talk to each other, so the broker is the road: it has the first computer hold the rows still
(`move.out.begin`), asks it for one piece after another (`move.out.next`, each a `move.rows`, `move.blob` or
`move.blob.end` frame) and hands each to the second, has the second keep them (`move.commit`), and only then has the
first let go (`move.out.end`), and writes the new computer in `project_homes`. The broker stores none of it. When the
answer to `move.out.end` is lost, the second computer keeps what it has and the next pass finds out which of the two
holds the project: the first is asked first, and the second's copy is dropped only when the first still has it.

While a move runs, the broker lays `moving` over the project's row, as it lays `away` and `restoring`
(`homes.MoveBegun`, `MoveEnded`): from the moment the first computer gives the project (`move.out.begin`) until it
lands or the move is called off. It sends the row on `projects` at both ends and lists it
so; a row the computer sends meanwhile says `moving` too, and is stored as the computer sent it. A move called off
tells the row as it was; one that landed is told by the computer it went to, which sends its row at `move.done`.
`coordinator_machine` already names that computer, so the apps read "Moving to mac-studio". The mark lives only in
the broker's memory: a broker restart ends the move with it, and nothing says `moving` after the start.

A computer's heartbeat lists its running runs. The broker gives each computer that holds projects only its own part
of that list (`Routed.heartbeat`), because it cancels a run it does not know and takes one it does not hear of for
lost. A run no computer holds is cancelled, but only once every computer that holds projects has answered that the
run is not its own (`homes.Whose`). The broker remembers no owner across a restart, so right after one, or while a
project's computer is away, nobody can say whose a run is: it is left to work, and a later heartbeat decides. A
computer you removed is not waited for. Until its project's computer is back, such a run's steps that ask the
project's rules are refused and its lines wait in the journal there. When a computer stays away too long
every mirror names it from then on, and each such computer moves its own runs, also one that was not there in that
moment or was stopped in the middle of it. A computer that is back by then keeps its runs.
What a run sends is `unavailable`, with reason `away`, while its project's computer may only be away, so that its own
computer keeps it and tries again, and `not_found` once no computer holds the run. A
coordinator's run (`cs_<project>_…`) goes the same way.

Not built for a project kept on a computer ([gaps.md](../../engineering/gaps.md#the-coordinator-on-your-machine-2026-11-30)):
one say across places on which agent has a computer's real screen, and one count of a subscription's running threads
across the places that hold projects (each counts its own against the limit).

### The standby's copy

A project can have a standby computer ([coordinator.md](../agents/coordinator.md)). The broker keeps a copy of the project on
it (`broker/internal/worker/standby`): every `-standby-every` (30 s) it asks the project's computer for the project's mark
(`copy.mark`: a hash of its row and the heads of its streams, which every message, step, file and schedule moves)
and, when the standby's copy has another mark or another schema (below), carries a new copy across. The road is the one a move takes, with two
differences. The first computer opens a read-only snapshot (`copy.out.begin`) instead of holding the rows still, so
the project keeps working and nothing leaves. The standby writes the pieces into one file under `project/copies/`
in its state folder, sealed with a key of that folder (`copy.begin`, `copy.piece`, `copy.commit`), and not into its
records: its project side never sees a copy, so no schedule runs twice and no thread is listed twice. The copy
before stays in place until the new one is whole. Each copy it keeps also clones or fetches the project's repository
into `project/repos/<project>` with the project's credential, which the project side gives the standby as it gives
the coordinator's computer, so a project it takes over has its `.zeus/` before its first turn there.

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant S as Standby
    B->>H: copy.mark
    B->>S: copy.list
    Note over B: marks differ
    B->>H: copy.out.begin (snapshot, returns its mark)
    B->>S: copy.begin {project, schema, mark, from}
    loop each piece
        B->>H: move.out.next
        B->>S: copy.piece
    end
    B->>S: copy.commit
    B->>H: move.out.abort (the snapshot is let go)
```

A copy is the whole project each time, so a project is not copied again sooner than ten times as long as its last
copy took. A computer that is no longer a project's standby drops its copy on the next pass (`copy.drop`), and so
does one whose project is gone: deleted, or in no place (in no `project_homes` row and not in the broker's own
records; when those cannot be read, only deleted ones go). The broker stores none of it.

### The standby takes over

The same pass watches for a project whose computer is away (`broker/internal/worker/standby/takeover.go`). Once it has been away for
`-standby-after` (2 min) and the standby is connected with a copy on the schema its records are on or an older one
(see [Copies on another schema](#copies-on-another-schema)):

1. The broker writes down that the first computer must set the project aside (`project_asides`). If that computer
   is back by then, nothing happens.
2. The standby opens its copy into its records (`copy.take`): the rows and blobs as a move writes them, the row's
   `coordinator_machine` set to the standby and `standby_for` to the first computer, running wakes queued again,
   the runs on the lost computer moved. The heads of its streams jump ahead (by 2^20), so an event written on the
   standby never has the number of one the first computer wrote after the copy. The copy is used up.
3. The broker points `project_homes` at the standby and has it say the project's row and Inbox, as after a move.
   Every app that follows one of the project's streams reads what it lacks from the standby (`homes.Moved`).

When the first computer connects again, the broker asks it to set the project aside (`copy.aside`) before it sends
the first mirror, so before anything is routed to its project side: the rows go out of its records into one sealed
file, `copies/<project>.aside`, because they are older than what the standby has and two computers must not run one
project. When that fails, as while its own coordinator still writes, the broker asks again. Until then nothing it says of
the project counts. Once the first computer's late records are reported ([below](#the-late-records)), so that no rows
set aside later take the place of these, the broker asks the standby to give the project back (`copy.return`): the row names the first
computer as the coordinator's again and the standby as the standby, and the ordinary move between computers carries
the records once nothing is in flight. A computer's state writer commits and watches nothing from its hello until the
mirror that answers it, so it never writes to the branch of a project its standby runs ([storage](storage.md#one-writer)).

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant S as Standby
    Note over H: away longer than -standby-after
    B->>B: project_asides (H must set the project aside)
    B->>S: copy.take {project, machine, for}
    S->>S: copy into records, row: on S for H
    B->>B: project_homes: S
    Note over H: back
    H->>B: hello
    B->>H: copy.aside (rows into copies/<project>.aside)
    B->>H: mirror
    B->>S: late.heads (where the copy ended)
    B->>H: late.out.begin, late.out.next (the report)
    B->>S: late.begin, late.piece, late.commit (a thread, a late.records wake)
    B->>H: late.out.end (the aside file goes)
    B->>S: copy.return
    S->>H: the project, as in a move between computers (through the broker)
```

### The late records

What the first computer wrote between the last copy and going away is not on the standby; it is in the file set
aside. When it is back, it reports it, and the project's coordinator reviews it in a thread (`project/late`,
`broker/internal/worker/late`, `worker/daemon/host/late.go`):

1. **Where the copy ended.** `copy.take` notes it in the standby's records, in the same transaction that opens the
   copy (`project_takes`: the project, the computer it was taken from, when, and `heads`): each stream's head in the
   copy, and a hash of every other row it held, table by table, over the columns the row had. A restore notes the
   backup's the same way. The row is carried with the project.
2. **The report.** Every 5 seconds the broker asks each running computer which projects it keeps set aside
   (`late.list`), asks the computer that holds each project where its copy from that computer ended (`late.heads`),
   and has the first computer compare its aside file with it (`late.out.begin`). Late is an event past its stream's
   head and any other row the copy did not hold as it is, new or changed, on every table a project is carried in
   (what waits for an agent and the outbox among them); a column a later migration added is left out of the comparison, and so
   are the tables that follow other records (the policy file, and the state writer's: what it committed, the branch
   it took, what waits for its commit).
3. **One summary file and the changed files.** The first computer writes `late-records.md`: the window (from the
   copy's last event to the last record it wrote), the chat messages in it, each thread's events, the memory entries,
   schedules, messages to an agent and outbound ones written or changed, the project files changed (path, size), and a count of
   every other table's late rows. A changed file's bytes go beside the report under `files/`: a sealed file's from
   its blob, still in the first computer's blob store since setting aside deletes rows and not blobs, and a text
   file's from its write still waiting for the state writer's commit. A text file the first computer committed before
   the takeover is on the branch instead, a change the project's writer did not make, held in the Inbox, or for the
   coordinator when it is memory ([storage](storage.md#one-writer)): the report names it there, and the project has
   it once it is kept.
4. **Carried and kept once.** The broker carries the pieces (`late.out.next`) to the computer that holds the project
   (`late.begin`, `late.piece`, `late.commit`), holding that computer's snapshot meanwhile (`homes.Give`) so no move
   takes the project out halfway. The receiver writes the files into the project's files, under
   `late/<computer> <date time>/`, makes a thread "Work from linux-01 after the takeover" whose brief names them, in
   state `review_ready` with the files as its outputs, notes the thread on the take (`reported_thread`, in the same
   transaction), puts "linux-01 had work from after the takeover: Work from linux-01 after the takeover" in the chat,
   and wakes the coordinator with `late.records`. The coordinator merges what matters and resolves the thread.
5. **Then the file goes.** Only after the commit is answered does the first computer delete its aside file
   (`late.out.end`). A lost answer sends the report again on a later pass, and the receiver drops a report of a take
   it has (`late.begin` answers `have`). With nothing late there is no thread, and the file goes at once.

The late frames go only to a computer whose records are on schema 52 (`project_takes`) or later, as the first
computer and as the one that holds the project (`tunnel.LateSchema`); an older daemon's aside file waits until it
updates, and is reported then. Nothing of the report is stored in the broker. The model, with lost answers and an old
daemon, is in `Hosts.tla`.

The time away is read from Postgres, not kept in memory, so a broker restart does not start the wait again
(`standby/away.go`, `homes/clock`). The broker writes when it last heard each computer on every heartbeat
(`machines.last_seen`) and that it is alive every 10 seconds (`broker_clock`). A computer last heard while this broker
runs has been away since then; one last heard before it started has been away for the time between that and the
last tick of the broker before, plus the time since this one started: the time the broker was down is not counted,
because its computers may only have been waiting for it. In the first minute after a start no project of a
computer last heard before the start is taken over, so the computers that were waiting reconnect first. The model of this, with restarts, is `Hosts.tla`
([formal](../../engineering/formal/README.md)).

One snapshot at a time is read from a computer (`homes.Give`): its daemon keeps one, and the start of a second drops
the first. A standby copy, a backup or a move between computers that finds one being read waits for the next pass.

### Copies on another schema

Every migration changes the schema version of a computer's records, and daemons update one after another, so a copy
can be on another schema than the records that open it. `copy.begin` carries the schema of the computer the copy was
made on, and the standby keeps it beside the copy (`copy.list`).

- **The copy is made again when both computers updated.** The pass copies a project again when the standby's copy is
  on another schema than the project's computer and both computers are on that schema, so a copy is current within
  one pass of both daemons updating (`standby.copyStale`). A standby whose records are older than the project's
  computer's gets no new copy: it keeps the one it can open until its daemon updates.
- **An older copy is opened forward.** `copy.take` accepts a copy made on an older schema
  (`worker/daemon/host/forward.go`). The standby makes a scratch schema in its records database (`copy_forward_`,
  then a hash of its own schema's name), runs the migrations up to the copy's version there (`db.UpIn`), lends it
  its computers (the runs point at them) and writes the copy into it; then it runs the remaining migrations there,
  so every migration that changes rows changes the copy's, and copies the project's rows into its records in the
  transaction of the take. The scratch schema is dropped after, and one left by a daemon that stopped midway is
  dropped by the next take. The blobs go into the blob store as in any take.
- **A newer copy waits.** A copy on a newer schema than the standby's records is refused and nothing is written. The
  pass does not take the project over and logs why once a pass; the standby's daemon updates itself from the signed
  release, and the next pass takes the project over.

A restore ends in the same take, so a backup made on an older schema is restored onto a computer that has updated
since, and one made on a newer schema is refused until that computer updates. A move between computers still needs
both on one schema.

### The sealed backup

A standby is a second computer. The backup is for the day there is none, or both are gone: the broker keeps the
newest snapshot of each project, sealed so that only your backup phrase opens it
([identity.md](identity.md#the-tunnel-to-a-computer-with-records)). The app makes the phrase and from it a key pair, and sends the
broker only the public half (`backup.key_set`). From then on a pass (`broker/internal/worker/backup`, with the housekeeping tick)
asks each connected computer for the mark of each project it holds, and when the backup the broker has is of
another mark or sealed for another key, has a new one made:

```mermaid
sequenceDiagram
    participant H as Project's computer
    participant B as Broker
    participant D as Broker's blob store
    B->>H: copy.mark
    H-->>B: the mark, other than the backup's
    B->>H: backup.out.begin (project, public key)
    Note over H: a snapshot as for a copy,<br/>sealed for the key as it is read
    loop until the snapshot ends
        B->>H: move.out.next
        H-->>B: backup.piece (sealed bytes)
        B->>D: append
    end
    B->>D: blob backup-<project>, in place of the one before
```

The computer reads the project in one read-only snapshot, as for a standby's copy, and writes the records of a
copy (the head, the rows, the blobs) into one sealed stream (`shared/common/sealstream`): a fresh data key sealed for the
public key, then chunks bound to their place, so a backup that was cut short or joined to another does not open.
The broker puts the pieces into its blob store as `backup-<project>` (on disk, or in the bucket with `-s3`), which
replaces the one before only once the last piece has come and keeps at most `-backup-max` (4 GiB); it notes the
mark, size and time in `project_backups`.
A project that keeps changing is backed up at most every `-backup-every` (10 min). Replacing the key makes every
backup again; turning backups off (an empty key) deletes them all. The same pass deletes the backup of a project
that is gone: a deleted one's at once, and one in no place once it has been so for 7 days, which covers a project
caught between two places by a restore or a move and is the only safety, since a deleted backup is never recovered.
Since when each was in no place is kept in the broker's settings (`backup.gone`), so a restart does not start the
wait again. `backup.list` says what the broker has and
`GET /v1/backups/{project}` gives the sealed bytes to a signed-in app.

A backup is restored when the project's computer is away or gone, onto another of your computers
(`backup.restore`, `broker/internal/worker/backup/restore.go`). The data key never reaches the broker in the open: the app opens
it with the key the phrase makes and seals it again for the box key of the computer that restores.

```mermaid
sequenceDiagram
    participant A as App (has the phrase)
    participant B as Broker
    participant T as Computer that restores
    A->>B: backup.list
    B-->>A: the data key, sealed for the backup key
    A->>B: backup.box (computer)
    B-->>A: that computer's box key
    Note over A: opens the data key with the phrase,<br/>seals it for the box key
    A->>B: backup.restore (project, computer, sealed key)
    B->>T: backup.in.begin (sealed key)
    loop the sealed backup
        B->>T: backup.piece
    end
    B->>T: copy.commit
    Note over T: opened as it arrives,<br/>kept as a standby's copy
    B->>T: copy.take
    Note over T: the project runs here
    B-->>A: done
```

The computer opens the stream as it arrives and keeps it as a standby keeps a copy; a backup that does not open
whole, or whose head names another project, is not kept. From there the road is the one a takeover goes
(`standby.TakeOver`): the first computer is written down to put its rows aside if it returns, the copy is opened
into the records, the streams jump ahead, and the broker points the project at its new computer. The one
difference is that the project is not taken for the first computer: `standby_for` stays empty and the project
stays where it was restored. A restore is refused while the project's computer is connected, and it is in the
audit log (`backup.restore`).

While a restore runs the broker marks the project's row `restoring` with the computer it is restored on
(`homes.SetRestoring`, in memory, laid over the row as `away` is): the project's own computer cannot say so. The
mark ends with the call; a restore that failed leaves the row away. The take carries the time the broker took the
backup (`CopyTake.made_ms`), and the computer that restored writes "Restored from the backup of 03:40" into the
project's chat in your time zone (`worker/daemon/host/restoredline.go`). That time is the broker's word.

### A removed computer's projects

Removing a computer (`machine.decide` `revoke`) closes its socket at once, since it may be lost or stolen, moves its
runs, and then has the standby pass hand on each project whose records it held at once, not at its next tick
(`broker/internal/worker/standby/removed.go`). A removed computer never connects again
(it comes back only as a new one, [onboarding.md](onboarding.md)), so nothing waits for it:

```mermaid
flowchart TD
    removed["Its computer was removed"] --> copy{"A standby keeps a copy<br/>it can open?"}
    copy -- yes --> take["The standby takes it over at once<br/>and keeps it (standby_for empty)"]
    copy -- "the standby is away" --> backed1{"A backup?"}
    backed1 -- yes --> restore
    backed1 -- no --> wait["Listed away until the standby is back"]
    copy -- no --> backed2{"A backup?"}
    backed2 -- yes --> restore["Listed away: Machines<br/>offers Restore this project here"]
    backed2 -- no --> lost["Lost with it: listed away, read only,<br/>until you archive it"]
```

1. **A standby with a copy** runs the project at once, without `-standby-after`, and keeps it: the take names no
   computer to go back to (`CopyTake.lost`, no `made_ms`), as a restore does. A copy on a newer schema than the
   standby's records waits for it to update, as a takeover does, and a standby that was away takes it over once it
   is back with its copy. A project its standby already ran for the removed
   computer stays there too: the standby is told to stop waiting for it (`side.call` `standby.stays`).
2. **A backup** leaves the project away; Machines, in the project's settings, offers Restore this project here, as for any computer
   that is gone. While the broker cannot look up whether it keeps one, the project waits for the next pass.
3. **Neither** (D5 of [project-host-resilience](../../projects/finished/project-host-resilience/README.md)): the
   broker writes the removed computer's name into the row it keeps (`Project.lost_with`) and tells the apps. The
   project stays listed away with what the broker still knows of it, and nothing restarts it; its chat is read only,
   with the reason and Archive in place of the message box, and Machines names the computer as Removed and offers no
   other. Archive (`project.flags`) is answered by the broker on that row (`gateway/lost.go`); an archived one can be
   deleted as any other. Starting again from the repository is a later project.

The asides and deletes written down for a removed computer are cleared (`homes.ForgetRemoved`), on removal and on
every pass after it, since it would read them only at its next hello. Its own records and copies stay on it.

### Deleting a project

`project.delete {id}` deletes an archived project for good, everywhere but its repository
(`broker/internal/gateway/deletes`). The socket refuses it without a passkey step-up in the last two minutes
(`forbidden`, reason `passkey`). Then, before anything is written, the broker refuses an unknown or deleted
project (`not_found`), one that is not archived (`conflict` `not_archived`, from its own records or the row its
computer last sent), one a restore is running for (`restoring`), and one whose computer is connected on records
older than the schema that came with deletes (`tunnel.DeleteSchema`, migration 00049): `update_computer`,
"Update linux-01 to delete this project".

```mermaid
sequenceDiagram
    participant A as App
    participant B as Broker
    participant H as Project's computer
    participant C as Every computer
    A->>B: project.delete (stepped up)
    B->>B: deleted_projects, and project_drops for each computer
    B->>H: project.delete (host frame)
    Note over H: stop its runs, delete its rows,<br/>shared events, blobs and copies
    H-->>B: emit project.removed on projects
    B->>C: ProjectForget (folders, clone, standby copy)
    B->>B: backup, project_homes, asides, audit project.deleted
    B-->>A: Ok
```

The tombstone (`deleted_projects`) is kept for good, with what each computer still has to remove
(`project_drops`: `records` for the project's computer, `files` for every computer). The project side
(`project/projects/delete.go`) tells each run of the project that is not over to end, then deletes in one
transaction every row `project/carry` moves (with `state_changes`, which cascades), the project's events on the
`inbox` and `projects` streams, and then its blobs: files and their versions, checkpoints, covers and step
pictures, and its artifacts' files. Each computer, on `ProjectForget` (`worker/daemon/forget.go`), removes the folders its runs left
(`work/<thread>` and `work/projects/<project>`, a worktree leaving its repository's list too; a run still there
keeps its folder), the coordinator's clone (`project/repos/<project>`) and its copies (`copies/<project>` and the
rows it set aside, `<project>.aside`). The broker deletes the sealed backup and its row, `project_homes`, the asides
written down for the project and what it keeps of it in memory (its row, its Inbox items), and audits
`project.deleted` with the project's name.

A computer that is away does not hold the delete up. The broker answers Ok, says `project.removed` for it, and
takes nothing of the project from it again (`homes.Deleted`). When it says hello, before its first mirror, the
broker sends it the delete (`homes.drops`); its other files go with `ProjectForget` when it connects. A daemon
from before deletes cannot take the host frame: its records keep the project until it is updated, and nothing of
them is listed meanwhile. The standby pass drops the copy of a deleted project on any daemon with `copy.drop`. A
coordinator that is at work ends with the project's runs. The repository, its
`zeus/integration` and `thread/` branches, `.zeus/` and its pull requests are the git host's and stay.

## The coordinator machine

Each project has one machine that runs its coordinator (`projects.coordinator_machine`, `Project.coordinator_machine`
on the wire). A project keeps its machine until you move it.

- **Choosing it.** New Project has Machine, filled in with the first machine that can host; `project.create` takes
  `coordinator_machine`. A project made with none takes one as it is made: the first connected, approved machine that
  has the host's harness, a machine paired in the `coordinator` role before the others, then the longest paired. With
  no such machine yet it takes one the same way as soon as one connects or is approved. If the machine was removed,
  the project takes another the same way.
- **Which machines can host.** An approved machine that has one of the host harnesses (the agents that run your
  projects, [Hosts and failover](#hosts-and-failover)), whatever its role, except a capability node.
  `Machine.can_host` says so, `Machine.host_blocker` says why not (`capability`, `no_agent`), and
  `Machine.hosted_projects` lists the projects a machine hosts. The broker refuses any other machine
  (`projects.CheckHost`, `fleet.CanHost`).
- **Moving it.** Machines, in the project's settings, has a row for each machine; the one that holds the project says
  "Runs this project" and how it is. Picking that for another that can host sends `project.update` with the new `coordinator_machine` (empty keeps the current one). The
  host's session lives on the machine that ran it, so the coordinator begins a new one there, with a fresh context pack
  and its journal. The apps do not offer a move while the project's machine is off.
- **State.** `Project.coordinator_state` is `ready`, `away` (its machine is offline), `no_host` (none yet: a project
  the broker held from before, or one whose machine was removed) or
  `standby` (it runs on its standby machine, and `Project.standby_for` is the machine it goes back to), sent on the
  `projects` stream when it changes.

While the machine is offline the project's wakes stay queued and run when it is back: your messages are stored and
shown, and the coordinator answers once its machine reconnects. The chat says "linux-01 is offline" under the
project's name and "Sends when linux-01 is back" under your last message. A turn that was running when the machine
dropped goes on there, and what it said and did reaches the chat when the machine is back
([coordinator.md](../agents/coordinator.md#when-something-ends-during-a-turn)).

```mermaid
stateDiagram-v2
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
([workers.md](workers.md#records)), and the project's records live there
([A project on its computer](#a-project-on-its-computer)). Choosing another machine carries the records to it.

A project can have a standby machine (`Project.coordinator_standby`, set with `project.update`; `none` turns it
off). It is another of your machines that can run a coordinator, never the coordinator's own, and a project with no
machine yet has none. Moving the coordinator onto its standby leaves the project without one. The standby
keeps a copy of the project, sealed and apart from its own records, which the broker brings up to date within about
half a minute of a change while both machines are connected
([The standby's copy](#the-standbys-copy)). 

Apart from the standby, the broker can keep a sealed backup of each project that only your backup phrase opens
([The sealed backup](#the-sealed-backup)). It is made on the project's machine. When that machine is away or
gone, the project is restored from it onto another of your machines (`backup.restore`) and stays there; the first
machine puts its own rows aside if it returns. Meanwhile the project's state is `restoring` and the apps read
"Restoring on mac-studio"; afterwards the chat has the line "Restored from the backup of 03:40".

When the project's machine has been away for `-standby-after` (2 minutes), the standby opens its copy and runs the
project: the row names the standby as `coordinator_machine`, the first machine as `standby_for`, and the state is
`standby`. The chat has everything up to the last copy; what the first machine did after it is not there. A turn
that was running goes on on the standby from there, and runs on the lost machine move as they do when any machine is
lost. When the first machine is back it puts its own, older rows of the project aside (kept sealed in
`project/copies/<project>.aside`), the project is carried back to it once nothing is in flight, with what happened
on the standby, and the standby is its standby again
([The standby takes over](#the-standby-takes-over)). Choosing a coordinator machine yourself while the
project runs on its standby ends the stay: the project goes where you say.

In the apps Machines has "If linux-01 is off": a menu with It waits (the default) and Use, for each of your other machines
that can host. While the project runs on its standby the machine's state reads "Until linux-01 is back" and the row is not
shown, and under the project's name in the chat stands "On mac-studio until linux-01 is back" while no thread is at
work.

## Hosts and failover

The agents that run your projects are an ordered host list (`Settings.coordinator_hosts`: harness and model), which
the message box of a project's chat writes: the agent you pick there is the first, and the one before it steps in for it.
Somebody whose list had one agent when the choice of who steps in went from the apps (contract v1.107) keeps nobody
(`Settings.coordinator_alone`): a pick replaces it. Default: Claude Code with no model
set, so the CLI picks. Built hosts: Claude Code, Codex, and the ACP harnesses (OpenCode, Gemini CLI, Grok Build).

When a turn ends (`judge` in `project/chat/verdict.go`):

- `ok`: the wake is done. The next one goes on in the same session.
- `timed_out`: the wake fails without a retry ([time limits](../agents/coordinator.md#one-wake-step-by-step)).
- `error`: tried once more on the same host, and then as below. A host whose program does not start is not tried again.
- `limit`, `no_login`: the next host in the list has the wake. It goes on where the last one stopped, with a context pack
  and up to 40,000 tokens of the journal.
- `spent`: the API key that the host is on has cost its daily cap ([usage meters](harnesses.md#usage-meters)). No turn
  ends so: a wake is not given to such a host (`hostFor` in `project/chat/coordinator.go`), and the next one in the list
  with another agent has it. A turn that has begun is not cut off.
- When the list runs out, the wake fails and the chat says "No agent can answer right now: every host is at
  its limit" (or "Codex is not signed in on linux-01", or "Claude's API key has reached its daily limit. Raise it on the
  agent's page, or ask again tomorrow", or after an error "its turn failed on every host. Ask again in a
  moment"). A wake that ends any way but `ok` is one line in the daemon's log and one in the project side's, with the
  outcome and the error.

The next host only stands in: the first one is tried again as soon as it may work (`triesFirst` in
`project/chat/coordinator.go`), and there is no setting for it.

| What kept the first host from a wake | The chat says | It is tried again with the first wake |
| --- | --- | --- |
| Its limit | "On Claude until the limit resets" (event `coordinator.host_changed`, reason `limit`) | After the reset, or after an hour when the agent does not name the time |
| It is not signed in | "On Claude for now: Codex is not signed in on linux-01" | Once its machine does not say so any more |
| Its API key has cost the daily cap | "On Codex for now: Claude's API key has reached its daily limit" | Once the key has room again: on the next day, or when the cap is raised |
| It failed | "On Claude for now: Codex failed" | After five minutes |

When a try comes to nothing, the host that stood in has the wake next, and the chat says no word of it, unless it was a
limit. "Back on Codex" (reason `back`) follows the first host's answer. The project keeps which host it has as a
place in the list (`coordinator_state`), so a list in another order, or with another model, begins with its first host
again (`mirrorSettings` in `worker/daemon/host/mirror.go`). While the settings cannot be read, no wake is given.

Sign-ins per wake: the host runs on what the coordinator's computer is signed in with, like a worker; the broker
sends no sign-in and no key. Claude Code, Codex and Grok Build run on what a thread there runs on
([harnesses.md](harnesses.md#how-an-agent-signs-in-on-a-worker)): the sign-in made in an app or in a terminal, or the
key in the daemon's environment (`asCoordinator` in `worker/daemon/workplace`). Gemini CLI and OpenCode are in `Login` in
`worker/daemon/coordinator/service.go`. Gemini CLI runs on `GEMINI_API_KEY` from the daemon's environment. OpenCode on an
OpenAI model runs on the ChatGPT sign-in it keeps in the host's own folder, or starts that device sign-in (the Inbox row
"… for your projects") and takes `OPENAI_API_KEY` meanwhile; on another provider it runs on that provider's key from the
daemon's environment, written to a `{file:}` in the host's own home and removed when its program ends; its free
`opencode/` models need nothing. A host with nothing to run on ends the wake `no_login`: a thread waits until you signed
in, a coordinator does not.

The apps say so of a host the broker thinks cannot run anywhere: `SettingsGet` sets `no_login` on it when no approved
computer that can host says `yes` or `unknown` for its harness (a computer whose daemon sends no row counts as
possible; OpenCode's free models are never flagged), and the apps show "No machine is signed in" at that agent. Saving
the list refuses no host.

## Running it

Nothing to run: the daemon (`daemon run`) is given a coordinator on its broker connection, like the agent of a thread. The
hosts work in an empty folder under `<daemon state>/coordinator`, where OpenCode also has a home of its own
(`homes/opencode`), and `-harness-bin name=path` overrides a host executable as it does for agents. A turn outlives the
connection it came on, and a restart or an update of its daemon
([coordinator.md](../agents/coordinator.md#when-something-ends-during-a-turn)).
