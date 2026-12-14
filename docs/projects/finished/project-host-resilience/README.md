# Project host resilience

> Status, 2026-12-14: Finished. P1 to P9 built (not released): schema versions, restart-safe broker state, held and
> peer messages in the records, `moving`, the late records, cleanup and removed computers, workspace removal, the
> broker holding no project (D6 and D7: its own rows in control tables, the project flags sent in the mirror, the
> drop) and workspaces that open on demand. Left open (coding checklist, F.2, and the deployment checklist): the
> releases, the Apple UI tests T4.4 and T6.6, several brokers (D2), and the flaky
> `TestAnInboxEventOfAProjectOnAComputerGetsItsPlaceAndIsNotStored`, which failed as often before P8.
> Scope: broker (gateway, homes, standby, backup, workspaces), daemon (host, records), project side, shared
> (`db`, `tunnel`), web and Apple apps (one status line, a project lost with its computer); contract changes:
> `coord_hello` removed and its field reserved, `coordinator_state: moving` sent (v1.73), `Project.lost_with` (v1.75), `project.create` refused without a computer (v1.76); migrations: new tables in the broker and the records, then the
> migrations split in two and the broker's project tables dropped (last phase).
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/coordinator-state.html](prototype/coordinator-state.html) | "Moving to", New Project refused, a project lost with its computer; waiting for the owner's approval |

## Why

A project's records live on its coordinator's computer by default (`-records-on-host`), with a standby copy and a
sealed backup ([hosts](../../../product/infrastructure/hosts.md)). The steps that make that safe are built, but the edges
are not: what the first computer wrote after the last copy is set aside and never merged, a broker restart forgets who
is away and which messages are held, and the broker still keeps every project table. These are the leftovers of
[The coordinator on your machine](../../../engineering/gaps.md#the-coordinator-on-your-machine-2026-11-30).

## Findings

Every line was checked at `35f28ca9`. H4, H7, H9, H10 and H12 were corrected from the first audit at `4c9148ea`;
H14 to H17 are new.

| # | Finding | Evidence at `35f28ca9` | Effect |
| --- | --- | --- | --- |
| H1 | When a computer whose project its standby took comes back, its rows go into one sealed file, `copies/<project>.aside`, and nothing ever reads it. The rows are exported and deleted; the project's blobs stay in that computer's blob store | `worker/daemon/host/take.go:200-251`; [hosts.md](../../../product/infrastructure/hosts.md#the-standby-takes-over) | Work done just before a takeover is lost to the project |
| H2 | The away timer is a map in memory, and a computer first seen away starts it at the pass that sees it | `broker/internal/worker/standby/standby.go:24-27`, `takeover.go:37-41` | A broker restart starts every wait again and delays a takeover |
| H3 | The broker lays `away` and `restoring` over a row; the project side says `no_host`, `away`, `standby` or `ready`. `moving` is named on the wire and never set: a request during a move gets an error with reason `moving` instead | `broker/internal/gateway/homes/owner.go:189-192`, `project/projects/rows.go:117-127`, `broker/internal/gateway/route.go:204-206`, `proto/protocol/v1/common.proto:71-74` | The apps cannot show a move in progress |
| H4 | A standby takes over only with a copy in the schema its own records are on, and the computer refuses a copy or a move in another schema. A backup restore goes through the same take, so one in an older schema is refused | `broker/internal/worker/standby/takeover.go:45-48`, `worker/daemon/host/take.go:61-63`, `worker/daemon/host/move.go:98-99`, `broker/internal/server/moves_between.go:51-54` | Any migration that reaches one computer before the other strands the standby copy until both update; a computer that died before its update can never be restored |
| H5 | Messages held for a run that cannot take them are in the project side's memory | `project/threads/held.go:85-93` | After the project side restarts (the broker's, or a daemon's) the agent sees them only with the next message |
| H6 | The broker keeps the `inbox` and `projects` events of a project on its computer in memory only, and reads them again from that computer after a restart | `broker/internal/gateway/homes/shared.go:15-20`, `shared.go:25-53` | After a broker restart, while that computer is off, its Inbox cards are not shown |
| H7 | Removing a computer closes its socket and moves its runs; nothing looks at the projects whose records it holds. A standby with a copy still takes over after the wait, because a removed computer is never online again | `broker/pkg/fleet/machines.go:118-147`, `standby/takeover.go:33-49` | A project with no standby and no backup is listed away for ever |
| H8 | With `-records-on-host=false` the moves, standby and backup passes do not run at all | `broker/internal/server/server.go:369-375` | Projects that already moved lose their standby copies and backups; [run-a-broker.md](../../../product/infrastructure/run-a-broker.md) does not say so |
| H9 | A computer drops a copy only of a project that is still on a computer and has another standby; the backups are deleted only all at once, when backups are turned off. No request deletes a project today: `project.removed` is on the wire and nothing sends it | `standby/standby.go:71-79`, `broker/internal/worker/backup/backup.go:101-117`, `proto/protocol/v1/events.proto:462-465` | A copy or backup whose project left (a workspace removed, a project lost with its computer) stays for ever; each copy and backup is the whole project |
| H10 | The broker opens every workspace that has an owner when it starts, and there is only `broker workspace add` | `broker/internal/gateway/workspaces/host.go:132-144`, `registry.go:86-90`, `broker/cmd/broker/main.go:133-135` | A broker with many workspaces holds them all in memory; a workspace cannot be removed |
| H11 | Socket routing and approval waiters are in memory: one broker per database | gaps.md, Several brokers | No second broker for failover |
| H12 | A peer message goes to the other project's computer as a `side.call`; when that computer is away the call fails and the coordinator's tool returns the error | `broker/internal/server/seam_host.go:142-146`, `broker/internal/gateway/homes/sidecall.go:13-22`, `homes/owner.go:26-31`, `project/chat/across.go:103-105` | A peer coordinator has to retry |
| H13 | `CoordHello` is field 80 of `Request` and nothing sends or answers it | `proto/protocol/v1/coordinator.proto:13-17`, `proto/protocol/v1/frames.proto:134` | Dead wire |
| H14 | The broker and every computer's records run one set of migrations, so one schema version covers the control tables and the project tables | `shared/db/up.go:12-14`, `shared/db/migrations.go:1-2` | Dropping the project tables from the broker needs the set split; any broker-only table also changes the records' version (H4) |
| H15 | A new project is created in the broker when no computer can host it, and also when the computer you named cannot be woken | `broker/internal/gateway/route.go:155-170` | The broker holds projects as long as this path exists |
| H16 | The broker already stores when it last heard each computer (`machines.last_seen`, set on every heartbeat) | `shared/db/queries/machines.sql:24-27` | The away time can be read from Postgres instead of memory |
| H17 | 31 end-to-end tests start the broker with `-records-on-host` set, many of them `=false` to get a project the broker holds | `grep -rn records-on-host e2e/go` (31 lines), e.g. `e2e/go/onhost/inbox_test.go:161`, `e2e/go/chat/hostmachine_test.go:38` | Removing the flag rewrites those tests |

## What stays

- Records on the coordinator's computer; the broker as the only road between computers (they never talk directly).
- The standby's sealed copy, made whole each time, through the broker; the sealed backup that only the recovery
  phrase opens; the restore flow and its screens.
- Moves inside one transaction that locks the project's rows; the stream heads jump of a takeover (`seqGap`).
- The control side's tables in the broker: machines, sessions, settings, leases, credentials, usage, audit,
  `project_homes`, `project_asides`, `project_backups`, and the broker's own streams (`inbox`, `projects`, `fleet`).
- `-standby-after` (2 min), `-standby-every` (30 s), `-backup-every` (10 min) and their meaning.
- No new screen. The apps change one status line (`moving`), say a refused New Project in the words of D4, and show a
  project lost with its computer read only, with Archive (D5).

## Design

Grouped by what loses data first. The phases in [plan.md](plan.md) follow a different order, because every phase
adds a migration and H4 must be fixed before the next one reaches the computers.

### State that moves out of memory

| State | Today | Where it goes | Why there |
| --- | --- | --- | --- |
| How long a computer has been away (H2) | `standby.away`, a map | Read from `machines.last_seen` (H16) and a new one-row table `broker_clock (alive_at)` the broker writes every 10 s | Both are the broker's own facts about your computers; nothing about a project |
| The latest `inbox` and `projects` event of each item of a project on its computer (H6) | `homes.shared.kept` | A new broker table `shared_kept (stream, item, machine_id, seq, event)`, one row an item, replaced in place, and `shared_marks (machine_id, stream, seq)` for where each computer's own stream was read to | These two streams are the broker's already (a sign-in, a pairing card); the row is what the apps show, and a restart must not lose a card while its computer is off |
| Messages held for a run (H5) | `threads.Hub.held` | A records table `held_inputs (run_id, n, text, trust, steer, created_at)`, in the database of whoever runs the project side, carried by a move and a copy (`project/carry` table list) | It is a project's conversation, so it stays with the project's records, never in the broker |
| A peer message to a project whose computer is away (H12) | Refused | A records table `project_outbox` on the sender's records (below), carried with the project | The message is conversation; the broker keeps none |
| The heads of a taken copy (H1) | Not kept | A records table `project_takes (project_id, from_machine, taken_at, heads jsonb)` written by `copy.take` in the same transaction | The late-records report needs to know where the copy ended |
| A project being moved (H3) and being restored | `homes.moving`, `homes.restoring` | Stay in memory | Both end with the call that set them; a broker restart ends the call too, and the move rolls back |

The away time after a restart (H2): a computer counts as away for `(alive_at - last_seen) + (now - started)`, where
`alive_at` is the broker's last tick before it stopped and `started` its start. The standby takes over when that
reaches `-standby-after` and the broker has been up at least one minute, so computers that were only waiting for the
broker can reconnect first. Confidence 75%: the daemon reconnects with backoff (not measured how long after a broker
restart; spike S2 measures it).

Changed in the build (2026-12-11, P2):

- The away time counts from when the broker last heard the computer (`machines.last_seen`, every heartbeat), also
  without a restart; before, it counted from the pass that first saw it offline. A takeover therefore comes up to
  two heartbeats (30 s) sooner than it did. A computer never heard counts from the broker's start. The arithmetic is
  `standby/away.go`; `homes/clock` only reads and writes Postgres.
- `broker_clock` is written at start and every 10 seconds, not at shutdown: after a crash the last ten seconds before
  it are not counted.
- T2.1 sees the takeover once the first minute after the restart is up (60 s), not 30 s after it: the minute the
  design names comes first. The test stands in for the 90 s with SQL while the broker is down, so it takes about
  70 seconds.
- The first minute after a start holds back only a project whose computer was last heard before the start: a
  computer heard since then that leaves is away for real, and the end-to-end takeover tests, which run in a
  broker's first minute, waited for it otherwise.
- At start the broker says on `projects` that every project on a computer is away, because the kept row may say
  ready; the computer says ready again when its project side announces its rows after the first mirror.
- The three tables are one migration (`00050_broker_restart_state.sql`). `shared_kept` and `shared_marks` are
  listed with the control side's tables in `project/carry`'s check of every table that names a stream.
- T2.6 found a bug: a standby copy and a backup of one project read from its computer together, its daemon keeps
  one snapshot at a time, and the copy failed on the backup's pieces while the backup was kept with no bytes. One
  snapshot of a computer is now read at a time (`homes.Give`), for copies, backups and moves between computers;
  property test `homes.TestOneSnapshotOfAComputerIsReadAtATime`.
- `Hosts.tla` is new (no model of the hosts existed). Its `BoundedWait` allows one pass beyond `-standby-after`
  besides the first minute after each start: the pass that sees a computer away is one tick late in both versions.

### `moving` on the wire (H3)

`Project.coordinator_state` is already documented with `moving` (`common.proto:71-74`); no field is added. The broker
lays `moving` over a project's row, as it lays `away`, from `move.begin` (or `move.out.begin` between computers) until
`move.done` or `move.abort`, and sends the row on `projects` at both ends. `coordinator_machine` already names the
computer it goes to, so the apps read "Moving to mac-studio" in the chat's status line and the Coordinator page's
state line, as they read "Restoring on mac-studio" ([prototype](prototype/coordinator-state.html), G.2). A move that takes under a second may never
be seen; that is fine.

Changed in the build (2026-12-11):

- Between computers the mark is laid once `move.out.begin` is answered, not before it: a pass that finds work in
  flight there is refused at once, and laying the mark for it would make the row flicker every pass.
- The Coordinator page shows "Moving to mac-studio" under the computer it goes to (`coordinator_machine`), not under
  the one it leaves as the prototype drew it: the row does not name the computer it leaves, and no field was added.
- The tests hold the receiving computer's records with a Postgres lock on a table the move writes (in `e2e/go` and
  through a new web stack route, `hold`), so a move lasts as long as the test needs, and one held past the 15 s
  answer wait is called off.
- The contract change is v1.73, with `coord_hello`'s removal.

### Schema versions for the standby and the backup (H4)

1. **Copy again when the schema changes.** The standby pass compares the copy's schema with the schema of the
   computer that holds the project, not only the mark: when they differ and both computers are on the same version,
   it copies again. A copy is then current within one pass of both daemons updating.
2. **Open an older copy forward.** `copy.take` (and a backup restore, which ends in it) accepts a copy whose schema is
   older than the records. The computer opens the copy into a scratch Postgres schema in its own records database,
   runs the migrations up to the copy's version there, writes the rows, runs the remaining migrations, then copies
   the rows into the real tables in the same transaction as today, and drops the scratch schema. Spike S1 checks that
   goose runs into a second schema of one database. Confidence 70%.
3. **A newer copy waits.** A copy in a newer schema than the standby's records is refused as now, and the takeover
   waits: the standby's daemon updates itself from the signed release, and the next pass takes over. The broker logs
   the reason once a pass.

Changed in the build (2026-12-11, P1):

- A standby whose records are older than the project's computer gets no new copy, as the plan's constraints say: it
  keeps one it can open, so a takeover never waits on its own update, and item 1 copies again once it updates. A
  newer copy reaches a standby only from a backup, or from a copy made before its records went back.
- The scratch schema is lent the records' computers (`machines`) before the copy is written into it, because a run
  points at its computer. Its name carries a hash of the records' own schema: in the end-to-end tests several
  daemons' records share one database, and each drops only its own leftovers.
- T1.2, T1.3 and T1.4 need Postgres, so they run with `mise run //worker/daemon:integration` behind the
  `integration` tag (`take_integration_test.go`, `take_prop_test.go`), not with the unit tests. T1.1 is in a new
  file, `standby/schema_integration_test.go`, because `standby_integration_test.go` is near 500 lines; two more
  cases sit beside it (a newer copy waits, an older copy is taken over).
- T1.5 and T1.6 run the project's first computer on a daemon built with its migrations stopped one short of the
  newest (`-X example.com/app/shared/db.upTo`, a link-time variable only that test sets): the stack has no older
  daemon release to run.

### What the first computer did after the last copy (H1, D1)

When the first computer sets the project aside (`copy.aside`) it already exports the rows. From then on it also
builds the late-records report from that export and the heads in `project_takes` (sent with `copy.aside`): every
row and event newer than the copy.

- **What the coordinator gets: a summary file, not a diff.** One Markdown file, `late-records.md`, in this order:
  the window (from the copy to going away), the chat messages written in it (author, time, text, in order), each
  thread's events in it (started, posted, done or failed, its pull request), memory entries and schedules written or
  changed (the new text), and project files changed (path, size, and the file itself beside the report). Confidence
  75%: the coordinator reads Markdown and acts with its own tools (memory, files, schedules, a chat post); a row diff
  of two databases is unreadable to it, and the events are already time-ordered text.
- **How it arrives.** The first computer sends the report and the changed files through the broker to whichever
  computer now holds the project (`late.begin`, `late.piece`, `late.commit`, the pieces as in a copy). The receiving
  project side starts a thread titled "Work from linux-01 after the takeover", whose brief names the files, and wakes
  the coordinator with a new wake kind, `late.records`. The coordinator reviews, merges what matters, and resolves
  the thread. The chat says one quiet line, "linux-01 had work from after the takeover: Work from linux-01 after the
  takeover".
- **Once.** The aside file is deleted only after the receiving computer commits; a lost answer sends it again and
  the receiver drops a report it already has (by project and `taken_at`). With no late work (no newer row or event)
  no thread is made and the aside file is deleted.
- **Blobs.** A file version written late has its bytes in the first computer's blob store (the aside deletes rows,
  not blobs). Spike S4 checks this before P5 is built.

Changed in the build (2026-12-11, P5):

- **What late means.** `project_takes.heads` holds each stream's head in the copy and a hash of every other row the
  copy held, table by table, over the columns the row had (a column a later migration added is left out). A row of
  the aside file is late when the copy did not hold it as it is; an event when it is past its stream's head. A row
  gone since the copy is not reported. Migration 00052; the table is carried with the project, and the take also
  keeps the thread its report became (`reported_thread`): that is how a report sent again is dropped, not a lookup
  by project and `taken_at` among the threads.
- **The first computer's frames.** Beside `late.begin`, `late.piece` and `late.commit` on the receiver, the broker
  asks the computer that holds the project where its copy ended (`late.heads`) and pulls the report from the first
  computer as it pulls a copy (`late.list`, `late.out.begin`, `late.out.next`, `late.out.end`, `late.out.abort`). The
  report is built when the broker asks, from the aside file, not at `copy.aside`: so an aside file an older daemon
  wrote is reported once it updates, with no step of its own.
- **The gate** is the records schema (52, `tunnel.LateSchema`), as `project.delete`'s is, not `machines.version`.
- **The pass** is `broker/internal/worker/late`, every 5 seconds, not part of the standby pass; T5.6 is in its
  `late_integration_test.go`. It holds the receiving computer's snapshot (`homes.Give`) while it carries a report,
  so no move takes the project out halfway.
- **The thread** is made with no run, in state `review_ready`, its outputs the report and the files, under
  `late/<computer> <date time>/` in the project's files. The wake comes after the transaction that makes the thread:
  a daemon that stops between them leaves the thread without a wake.
- **The blobs** (spike S4) held: setting aside deletes rows, not blobs (`TestTheLateReportArrivesOnce`). They stay in
  the first computer's blob store after the report, as before; a late file whose blob is missing is left out with a
  warning in its log.
- The window starts at the copy's last event, the time the copy was made being kept nowhere.
- No wire change: the thread, its outputs and the chat line are events the apps already show. No contract version.
- T5.2 runs as a unit test of the daemon (`late_test.go`), T5.4 with Postgres (`late_integration_test.go`).
  `TestTheStandbyTakesOverAndGivesBack` and `TestAProjectIsRestoredFromItsBackup` check the broker's aside row instead
  of the aside file, which now goes once reported.

### Cleanup of copies and backups (H9)

- A computer lists its copies on every pass (`copy.list`). The pass drops a copy whose project is in no
  `project_homes` row as well as one whose project has another standby.
- The backup pass deletes a backup (its file and its `project_backups` row) whose project is in no `project_homes`
  row and not in the broker's own records, once it has been so for 7 days. The delay covers a project in the middle
  of a restore.
- Incremental copies and backups are not built here. The copy is rate-limited to one in ten times its own length, and
  [git-source-of-truth](../../git-source-of-truth/README.md) phase 9 leaves only the live streams in the records, which
  shrinks every copy. Confidence 70%; revisited if a copy of a real project passes one minute.

Changed in the build (2026-12-11, P6):

- A copy is dropped when its project is in no `project_homes` row and not in the broker's own records either
  (`homes.Known`); when those cannot be read only a deleted project's copy goes (`standby.dropCopy`).
- Since when a backup's project was in no place is kept in the broker's settings (`backup.gone`, by project), not
  in a column: a migration would change every computer's records schema for a broker table, as P7 found. A deleted
  project's backup goes at once (`delete` already removes it; this covers one that failed).
- T6.1 and T6.2 are in new files (`standby/orphan_integration_test.go`, `backup/orphan_integration_test.go`), since
  both named files are near 500 lines.

### A removed computer's projects (H7)

Removing a computer stays immediate: its socket is closed at once, because a removal may be for a lost or stolen
computer. Then, for each project in `project_homes` on it:

1. With a standby that has a copy: the standby takes it over now, without waiting for `-standby-after`, and the
   project stays there (`standby_for` empty, as after a restore), since the computer it was taken for never returns.
2. With a backup: the project stays `away`; the Coordinator page already offers Restore To for a project whose
   computer is removed (contract 20).
3. With neither: the project stays listed `away` until the person archives it (D5). The apps show what the broker
   still knows of it, read only, and Archive; nothing restarts it ([prototype](prototype/coordinator-state.html)). Starting again from the repository is a later
   project, once `.zeus/` holds the durable state.

The aside written down for a removed computer is cleared, since it never says hello again.

Changed in the build (2026-12-11, P6):

- **The wire.** The apps need the removed computer's name, which no longer appears in the fleet, so the row says it:
  `Project.lost_with` (33), contract v1.75. The broker writes it into the row it keeps (`homes.Lost`, stored in
  `project_homes.project`), since that computer never sends one again; `coordinator_state` stays `away`.
- **Archive.** `project.flags` on such a project is answered by the broker on that row (`gateway/lost.go`,
  `homes.FlagLost`) and audited; the project's computer cannot answer. An archived one is deleted as any other.
- **Where.** `Machines.Decide` calls a new `MachinesHost.ComputerRemoved`, which runs the standby pass at once in the
  background (`standby.ComputerRemoved`); the pass also hands on a removed computer's projects every time
  (`standby/removed.go`, `removedNext`), so a standby that was away takes over when it is back. A project is listed
  lost only when its standby is here and keeps no copy (or there is none) and there is no backup; with its standby
  away it waits, as away.
- **A project already on its standby** for the removed computer stays there: the broker asks the standby to stop
  waiting (`side.call` `standby.stays`, a new op in the daemon, `host.standbyStays`). An older daemon refuses it,
  and the project reads "until linux-01 is back" until that daemon updates.
- **The take** is the restore's (`CopyTake.lost`, no `made_ms`); the daemon's reason for moving the lost computer's
  runs says the computer was removed when `made_ms` is 0.
- **Cleared.** The asides and the deletes (`project_drops`) written down for any removed computer are deleted on
  removal and on every pass (`homes.ForgetRemoved`), since a takeover or a restore writes an aside for it after.
- `Hosts.tla` has `Remove`, `Forget`, the invariants `RemovedAtOnce` and `RemovedNeverRouted`, and a third switch,
  `AtOnce`.
- Tests beyond the plan: `TestRemovingTheComputerAStandbyRunsForKeepsItThere` (e2e), the web's
  `machines/lost.spec.ts`, and `LostProjectTests` in `e2e/apple` (written, not run: no Xcode on this machine).
- Not done: a project whose standby is the removed computer keeps it as its standby (the gap's row "clearing a
  standby whose computer is removed" stays).

### Workspace removal (H10)

- `broker workspace remove <id>` (the operator's, beside `add`), with `-yes` to confirm. It refuses the first
  workspace. It closes the workspace's server, revokes its computers (their records stay on them, the owner's),
  drops its Postgres schema and deletes its data folder (blobs, backups, CA, vault key), and writes it to the
  broker's log. Confidence 70%: nothing in the product asks for a screen; an operator removes a workspace.

  Changed in the build (2026-12-11, P7):

  - No migration marks a removal: a workspace beside the first with no people and no setup link is being removed,
    since nothing else makes one. A migration would change every daemon's records schema (H14) for a broker table.
  - The command runs beside the running broker, so it cannot close the server itself. It deletes the people first,
    the broker looks every two seconds and closes what is being removed, and a Postgres advisory lock the broker
    holds on each open workspace tells the command when (`-wait`, a minute). Only then is anything dropped.
  - The broker's token may not delete an OpenBao key (deploy/openbao/bootstrap.sh), so `broker-<id>` and `ca-<id>`
    stay; the command prints them as left. With S3 the workspace's prefix in the bucket is deleted too.
  - `broker workspace list` is new: `add` prints only the link, and removal needs the id.
  - The running broker logs `workspace removed`; the command prints each step it did. A removal that stopped part
    way is finished by the same command, and the broker logs it at start until then.
- Open on demand, after the broker holds no project (P8): a workspace opens when an app or a computer first reaches
  it, stays open while either is connected, and closes 10 minutes after the last leaves. Before P8 it cannot, because
  the broker's own project side runs schedules and timers for the projects it holds.

### A peer message held for an away project (H12)

The sender's project side writes the message to `project_outbox (id, to_project, text, created_at)` and the tool
answers `{"ok":true,"held":true}`; the coordinator's tool description says a held message goes when that project's
computer is back. The outbox is sent in order, per project it goes to, at each pass of the project side (every 30 s)
and when the `projects` stream says the other project is `ready`. A message older than 7 days is dropped with a chat
line in the sender's project. The rate limit counts a message when it is written, not when it goes. Confidence 75%.

Changed in the build (2026-12-11, P3, with H5's `held_inputs`):

- Migration 00051 (P2's is 00050). `held_inputs` keeps each message's place in line per run (`n`);
  `project_outbox` is `(project_id, n, to_project, text, created_at)`: the sender and its place in line, not an `id`.
  A message is taken with one `DELETE ... RETURNING`, so two takers never both get it.
- The outbox goes at the pass only, every 30 s: the `ready` event is not used, because the project side on a computer
  does not follow other projects' rows. A held message goes within 30 s of its computer's return.
- The sender holds a message only when it did not leave: the broker answers `seam.ErrAway` (code `seam_away` across
  the seam) when the other project's computer is away, and the sender's own link down is `away` too. A timeout may
  have delivered it, so it is an error as before. A message the broker refuses when it goes (`not_found`, the project
  deleted) is dropped with a chat line, as one past 7 days is.
- `project/carry` skips a table the schema lacks: a copy made on a schema before 00051 has neither table, and the
  P1 end-to-end tests run a daemon one migration short. The mark is unchanged: every held message and outbox write
  comes with an event on the thread or the chat, which moves it.
- T3.2, T3.5, T3.6 and T3.7 need Postgres, so they run behind the `integration` tag (`outbox_integration_test.go`,
  not `outbox_test.go`); the PR 127 property `TestHeldMessagesComeOutOnceInOrder` moved there too, with restarts.
- `Runs.tla` has a second switch, `Kept`; `Runs.before.cfg` stays the code at bc73ffa (Engineering, formal README).

### `coord.hello` removed (H13)

`CoordHello` and `Request.coord_hello` are deleted from `proto/`, and `Request` gets `reserved 80;` and
`reserved "coord_hello";` beside its other reserved numbers. `mise run gen` regenerates Go, Rust, TypeScript and
Swift; nothing outside the generated code names it.

### The broker holds no project (D4)

The last phase, and only when nothing reads the broker's project tables:

- **Nowhere else to wait.** A project needs a computer from its first moment. `project.create` with no computer that
  can host, or naming a computer that cannot be woken, is refused: `unavailable`, reason `no_host` ("Pair a computer
  that can run a coordinator first") or `away`. The apps show the message as they show any refused create; the New
  Project sheet's words are in the [prototype](prototype/coordinator-state.html) (G.2). Confidence 75%: the first user is a small team with a server
  paired before work starts, and the broker already offers this reason; it changes if onboarding must make a project
  before any pairing.
- **Held projects go first.** The release before the drop carries every project the broker still holds to a
  computer. The broker that drops the tables checks at start that its project tables are empty; when not, it refuses
  to start and logs each project and why no computer took it. The operator pairs a computer, starts the previous
  broker, and tries again.
- **The migrations split.** The shared set freezes at its last version. New migrations go into `control/` (run by the
  broker and by every computer's records, for the mirror) and `records/` (run by the records only), each with its own
  version table. The broker runs one more step of its own that drops the project tables (the list in
  `project/carry`, `held_inputs` and `project_outbox`) and deletes the project streams' rows from `events` and
  `stream_heads`, keeping its own streams. The schema a copy or move compares is the records set's. Spike S3 checks
  goose with two version tables on one database. Confidence 65%.
- **The flag goes.** `-records-on-host` is removed in the same phase, with the broker's own project side
  (`Routed.Local` for project requests, `moves.go`, the moves pass). Until then D3 holds: the standby and backup
  passes run whatever the flag says; only the moves pass follows it.

Changed in the build (2026-12-11, P8, first release):

- **Refused only with records on host.** `project.create` is refused (`no_host`, `away`) under `-records-on-host`, the
  default. With the flag off this release still creates in the broker, as D3 says until the flag goes: an operator
  who runs it off turns it on for this release, or the next one refuses to start (deployment checklist, R.9).
- **The words come from the broker.** The refusal's message is the prototype's line, with the computer's name for
  `away`; the web and Apple apps show the message for both reasons, so no app holds the words. Contract v1.76, no
  wire type changed. "Wait for it" is 20 seconds, the wake the broker already gave a named computer.
- **Every held project is carried.** The moves pass already carried a project whose computer is connected; it now
  also gives one with no computer, or whose computer was removed, the one its coordinator would take
  (`Coordinator.TakeHost`), archived ones included, and logs why each project stays each time the reason changes
  (`project held by the broker`). T8.3's first half is `TestEveryHeldProjectIsCarried` (e2e, onhost).
- **The end-to-end stack pairs a computer for a first project.** With no computer named and none connected that can
  host, `stack.App` pairs the owner's coordinator computer before `project.create` (`Options.NoAutoHost` turns it off),
  and `StartCoordinator` after that takes the scenario; the web stack's `project()` does the same. Tests that
  described a project held for want of a computer were removed (`TestAProjectMadeBeforeAnyComputerGoesToTheFirstOne`).
- **A project's state on its computer retries at the broker's pace.** `TestStateWaitsForTheHost`, now on a computer,
  found the daemon's state writer retried every minute whatever `-pull-poll` said; the mirror now sets it
  (`state.SetRetry`).
- **Moving every end-to-end test onto a computer found more of the same kind**, each fixed with a test beside it: a
  named computer that cannot host is refused `bad_request` before any wake (`Routed.CheckHost`); a file search with no
  project asks every computer (`everywhere`); a deleted rule and a changed computer reach the computers' mirror before
  they place again (`Homes.Sync`); removing a computer moves the runs the computers hold off it, after they took the
  mirror that says it is removed (`homes.ComputerRemoved`); `fleet` events from a computer get the broker's seq, as
  `inbox` and `projects` do; a re-subscribe no longer closes the app's socket mid-write (`wire.Conn.Write`); the
  retired-model line and "back on the first host" are written by the project side that holds the thread; a diff waits
  10 s, inside the relay's 15 s; `homes.Owner` waits for a computer that said hello but has no mirror yet.
- **Broker flags a computer does not take.** `-question-wait`, `-retention`, `-checkpoint-max` and `-checkpoint-keep`
  apply only to projects the broker holds; a computer's project side runs the defaults (gaps.md). Three end-to-end tests
  that need them (`TestQuestionsInChatThreadAndInbox`, the two in `threads/moves_test.go`) run a broker with
  `-records-on-host=false`. This is D7, and one reason the flag stays.

Changed in the build (2026-12-11, P8, second release):

- **Only the migrations split.** The shared set is frozen at 52 (`db.Frozen`); `control/` and `records/` are new, empty
  sets with their own version tables (`goose_control_version`, `goose_records_version`; spike S3 held). A computer's
  records run all three and report the records' version, which a copy and a move compare; the broker runs the frozen
  and control sets (`db.UpBroker`, which takes a start check that can stop it before the control set). An empty set is
  at version 0, so this release changes no schema and no version anyone compares.
- **The drop, the start check, the flag and the broker's own project side are parked** (D6, D7). The broker's own rows
  are in tables the plan calls project tables: a pairing card is an `approvals` row, Machines counts `runs` for usage,
  `leases` joins `runs` and `threads`, and `state_changes` is not in `project/carry`'s list. Dropping them needs those
  moved first; until the flag can go, a broker run with it off still holds projects, so a start check that refuses
  held projects would refuse it too.

Changed in the build (2026-12-14, P8, the drop, after D6 and D7):

- **The computers follow the broker's flags (D7).** The mirror's paces carry `-question-wait`, `-retention`,
  `-checkpoint-max` and `-checkpoint-keep`, as D7 says, and also `-approval-ttl`, `-schedule-jitter` and
  `-schedule-retry`, which would otherwise reach no project once the broker holds none (`homes.Paces`,
  `side.Follow`). No wire field: the paces are a JSON map in the mirror, so the contract stays at v1.76; a pace an
  older broker leaves out stays the computer's own.
- **The broker's own rows moved (D6).** A pairing card is a `machine_approvals` row (`fleet.Cards`, which also decides
  it from the Inbox, expires it and is the push badge's count); when a computer last ran a run is kept in
  `machine_runs`, updated from what the computers that hold projects report; `ListLiveLeases` reads the thread title
  the lease kept and no longer joins `runs` and `threads`, so a lease stays listed until it expires or is revoked
  (gaps.md); the first-run list's "first project" reads `project_homes`. One migration, `control/00001`, makes both
  tables and copies the pending pair cards and each computer's last run. `state_changes` is dropped with the project
  tables and stays out of `project/carry`: adding it would break a move to an older daemon (gaps.md).
- **The drop is a fourth set, the broker's own.** `shared/db/broker` (`goose_broker_version`) runs after `control/`
  in `db.UpBroker`, only on the broker: it drops the project tables (`project/carry`'s list and `state_changes`)
  and deletes the events and heads of `chat:`, `files:`, `schedules:` and `thread:` streams. A computer's records
  never run it.
- **What the broker answers itself.** `Routed.Local` is `server/own.go`: your agents and rules, the screens, the
  GitHub App's repositories, the usage meters (with no running thread: each computer adds its own) and a usage report
  with no run. Every other project-side request names a project, thread or run and goes to its computer; one that no
  computer holds is `not_found`, also for an HTTP route (404). A heartbeat's run that no computer holds is cancelled
  (`RunCancel` "moved") instead of being given to the broker's own side. The broker's project side is built but never
  started (no `Side.Start`, no `Side.Tick`); the broker compacts its own streams' events every hour instead.
- **What went with the broker's project side.** `moves.go`'s carrying of held projects and `Coordinator.TakeHost(s)`;
  the moves pass keeps only following the coordinator between computers (`moves_between.go` is now `moves.go`);
  `homes.Own` and `Hold`; the delete hook for a project the broker holds; the relay's fallback to the broker's
  `projects`; `logins.BackOnPrimary` (each computer does it at its next turn, `chat.backOnPrimary`); and the metric
  `broker_runs_going`, which counted only the broker's own runs.
- **End-to-end tests.** The tests that set the flag run with every project on a computer; three that only described
  a broker that holds projects are gone (`TestEveryHeldProjectIsCarried`, `TestAProjectTheBrokerHeldGoesToItsComputer`,
  `TestTheInboxOfACarriedProjectGoesWithIt`), with `TestPassesRunWithRecordsInTheBroker`. The blob-store tests
  (`TestBlobsInABucket`, `TestBrokerKeysStayInOpenBao`) use a project's sealed backup, the one blob the broker keeps
  now. P8.4 was built before P8.3's drop: nothing may read a table before it is dropped.

Changed in the build (2026-12-14, P9):

- **The first workspace stays open.** Only a workspace beside the first opens on demand and closes: the first is
  where a computer that names no workspace goes, and it serves the install scripts.
- **A closed workspace's computers find it by its pin.** At start the broker reads each claimed workspace's
  `ca.pem` for its fingerprint (`pinned`), so a computer's TLS name opens it; a removed one's pin is forgotten.
- **What counts as in it.** Each request to the workspace (an app's or a computer's), for as long as it lasts, so an
  open app socket or computer connection keeps it open; a sign-in's audit and a TLS handshake restart the wait. The
  sweep that closes removed workspaces closes idle ones too, every 2 s.
- **A new flag, `-workspace-idle`** (`BROKER_WORKSPACE_IDLE`, 10m), so the end-to-end test needs no 10-minute
  wait. A closed workspace runs none of its timers; `broker_backup_newest_age_seconds` reads the open ones only.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What happens to work the first computer did after the last copy (H1) | Merge it when the computer returns; offer it to the person; drop it | Offer it as a thread for the coordinator to merge | 50%: a merge of two record databases has no general answer | When that computer returns, its late records become a thread for the coordinator, which reviews and merges what matters. Presented as one summary file and the changed files (Design) | The owner, 2026-12-10 |
| D2 | Several brokers (H11) | Build now; after team workspaces; never | After team workspaces | 65%: one broker per server is enough for a small team | After team-workspaces, not in this project; the gap row stays | The owner, 2026-12-10 |
| D3 | `-records-on-host=false` (H8) | Keep the passes running; document that they stop | Keep them running | 70%: the projects that moved still need them | Keep the standby and backup passes running for projects already on a computer | The owner, 2026-12-10 |
| D4 | The broker's project tables (H7, H14, H15) | Drop them now; drop them last; keep them | Drop them last | 70%: a project must wait somewhere until then | Drop them in the last phase, only after nothing reads them, and remove `-records-on-host=false` in the same phase; until then D3 holds. A project no computer can take is refused at creation and held ones are carried first (Design) | The owner, 2026-12-10 |
| D5 | A project whose computer is removed with no standby copy and no backup (H7) | (a) It stays listed away until the person archives it; (b) apps offer "Start again from the repository" on another computer, from `.zeus/`; (c) removal is refused while such a project exists | (a) in this project, (b) as a later project once `.zeus/` holds the durable state | 60%: (c) blocks removing a stolen computer; (b) is a new screen and depends on git-source-of-truth phase 9 | (a): listed away until the person archives it; (b) later | The owner, 2026-12-10 |
| D6 | The broker's own rows in tables the plan drops (found in P8): pairing cards in `approvals`, usage counted from `runs`, `leases` joined to `runs` and `threads`, `state_changes` outside `project/carry` | (a) Move the broker's own rows to control tables (`machine_approvals`, a usage count kept by the broker) and drop the rest; (b) keep `approvals`, `runs` and `threads` in the broker, empty of projects, and drop the others; (c) drop nothing and keep only the start check | (a) | 60%: (b) leaves tables the broker must never write to a project's row; (a) is a migration in `control/` and a change in pairing and usage | (a) Move the broker's own rows to control tables and drop the rest | Owner, 2026-12-14 |
| D7 | Broker flags that apply only to projects the broker holds (`-question-wait`, `-retention`, `-checkpoint-max`, `-checkpoint-keep`) | (a) Send them to the computers in the mirror, as the pull pace is; (b) make them per computer settings; (c) drop them | (a) | 70%: the mirror already carries the pull pace, and the end-to-end tests need them short | (a) Send them to the computers in the mirror | Owner, 2026-12-14 |

## Out of scope

- Git as the store of durable state ([git-source-of-truth](../../git-source-of-truth/README.md)); the daemon socket's
  transport ([daemon-grpc](../../daemon-grpc/README.md)).
- Several brokers on one database (D2): after [team-workspaces](../../team-workspaces/README.md).
- Incremental copies and backups (Design, cleanup).
- A request that deletes a project: none exists; the cleanup above covers what such a request would leave.
- An app that showed what the first computer wrote after the last copy and keeps showing it until the chat is opened
  again ([gaps.md](../../../engineering/gaps.md#the-coordinator-on-your-machine-2026-11-30)): the late-records thread
  makes the work visible; the apps' stale lines stay a gap.
- Checking a computer's box key against the CA before a restore seals for it ([security-hardening](../../security-hardening/README.md)).
