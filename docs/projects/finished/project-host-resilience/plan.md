# Project host resilience plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-10; waits for the owner's approval; D1 to D5 answered.

## Constraints

- Work on `main` (the owner's rule); each phase is its own commits and pull request.
- A contract change is one pull request: `proto/`, `mise run gen`, the broker, the daemon and every app (P4).
- Tests first, in every layer ([testing.md](../../../engineering/testing.md)): unit tests beside the code in each module
  touched, integration tests where packages meet (`*_integration_test.go` behind `integration` when it needs
  Postgres), an end-to-end test for every flow that crosses the broker and a daemon, and a property test for each
  rule a fix restores ([property-tests.md](../../../engineering/property-tests.md)).
- A change to a run's or a takeover's states changes its TLA+ model in `docs/engineering/formal` in the same pull
  request.
- The broker stores no conversation: held messages, peer messages and late records stay in a project's records.
- Each phase leaves a project on an old daemon working. The broker gates every new host frame on the computer's
  daemon version (`machines.version`), and refuses to move or copy a project onto a computer with an older records
  schema than the project's.
- P1 ships before any other migration: every migration in the shared set changes the records' schema version (H14),
  and before P1 that strands a standby copy (H4).
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a folder.
  `broker/internal/gateway/homes` has 15 source files already: new code there goes in a new package
  (`homes/kept`, `homes/clock`).
- The broker runs on a server. `-records-on-host=false` stays a supported setting until P8 removes it, and with it
  the standby and backup passes still run (D3).

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | goose can bring a second Postgres schema of one database to a chosen version (`UpTo`) and then to the newest, inside the records the daemon runs | goose needs its own database, or the migrations name the `public` schema | macOS arm64, Postgres 18 (e2e/compose.yaml), goose v3.30.1, 2026-12-11 | Holds: with `search_path` on the second schema goose keeps its version table there (it looks for it in `current_schema()`), no migration names `public`, and the first schema is untouched (`shared/db` `TestUpInBringsASecondSchemaToAVersionAndOn`). A schema that does not exist must be refused first, or goose finds another schema's version table | `db.UpIn` checks the schema exists |
| S2 | Every daemon reconnects within one minute of a broker restart | A daemon's backoff after a broker that was down 5 minutes is over one minute | macOS arm64, an e2e/go stack at `cb82445c` with one daemon, the broker stopped 5 minutes, 2026-12-11 | Holds: the daemon was connected 0.9 s after the broker started. Its retry doubles from 1 s to at most 30 s (`worker/daemon/daemon.go`), so it tries within 30 s of any moment the broker is up | None: the first minute stays |
| S3 | goose runs two migration folders with two version tables on one database, and the broker's set can drop tables the other set made | The provider shares one version table, or a down step of one set touches the other | macOS arm64, Postgres 18 (e2e/compose.yaml), goose v3.30.1, 2026-12-11 | Holds for the sets: `goose.WithTableName` keeps a version table a set, from an empty database and from the frozen version, and a set with no migration is at 0 (`TestTwoSetsComeUp`). The drop was not tried: it is parked (D6) | Three sets, not two: the frozen one keeps `goose_db_version` |
| S4 | After `copy.aside`, the blobs of every late file version are still in the first computer's blob store | A late file version's blob is missing after the aside | macOS arm64, Postgres 18 (e2e/compose.yaml), the P5 tree, 2026-12-11 | Holds: the aside deletes rows (`carry.Delete`), and blobs go only by name from rows, so nothing deletes them; `host.TestTheLateReportArrivesOnce` checks it and `TestLateWorkBecomesAThread` reads the late file's bytes | None |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | Schema versions: the standby copies again when the schema changes; `copy.take` and a restore open an older copy forward in a scratch schema; a newer copy waits (H4) | `mise run //broker:check`, `//worker/daemon:check`, `//shared:check`; T1.1 to T1.6 pass |
| P2 | Restart-safe broker state: the away time from `machines.last_seen` and `broker_clock`; `shared_kept` and `shared_marks`; the standby and backup passes run with `-records-on-host=false` (H2, H6, D3) | `//broker:check`, `mise run integration`; T2.1 to T2.7 pass; `Hosts.tla` passes |
| P3 | Records-side durability: `held_inputs` and `project_outbox`, both carried by moves and copies; the peer message held for an away project (H5, H12) | `//project:check`, `//worker/daemon:check`; T3.1 to T3.7 pass; `Runs.tla` passes with the restart action |
| P4 | `moving` sent and shown; `coord_hello` removed and field 80 reserved (H3, H13); contract section 20 | `mise run check`; T4.1 to T4.5 pass |
| P5 | The late records: the report built at `copy.aside`, carried through the broker, a thread and a `late.records` wake for the coordinator (H1, D1) | `//worker/daemon:check`, `//project:check`, `//broker:check`; T5.1 to T5.6 pass; `Hosts.tla` passes with the late report |
| P6 | Cleanup and removed computers: orphan copies and backups; a removed computer's projects taken over at once or left for a restore; one with neither listed away until archived, D5 (H7, H9) | `//broker:check`; T6.1 to T6.5 pass |
| P7 | `broker workspace remove` (H10, first half) | `//broker:check`; T7.1 to T7.3 pass |
| P8 | The broker holds no project: creation refused without a computer, held projects carried first, migrations split, the project tables dropped, `-records-on-host` and the broker's own project side removed (D4) | `mise run check`, `mise run e2e`; T8.1 to T8.8 pass; no project table in the broker's schema |
| P9 | Workspaces open on demand and close when idle (H10, second half) | `//broker:check`; T9.1 to T9.3 pass |

## Order

P1 first: every later phase adds a migration, and a copy must survive the daemons updating one after another. P2 and
P3 next, because they lose data on every restart today. P4 is small and independent, and bundles the only wire
removal. P5 needs P1 (the aside of an older daemon is read by a newer one) and P3 (`held_inputs` is among the
rows it compares). P6 needs P5, because a removed computer's aside is cleared there. P7 is independent and can run
beside P5 or P6. P8 is last of the data work (D4): it needs every earlier phase, and one release in which the broker
carries every held project. P9 needs P8, because before it the broker's own project side runs timers for its projects.

## Test design

One row a behavior, refusals included. Names are fixed here and each test is written with its task, before the code.
Run state is in [test-checklist.md](test-checklist.md). End-to-end commands run from `e2e/go`
(`go test ./<package> -run <Name>`); unit and integration tests run with `mise run //<module>:test` and
`mise run //<module>:integration`.

| # | Task | Behavior | Test | Layer | Command |
| --- | --- | --- | --- | --- | --- |
| T1.1 | P1.1 | A standby whose copy is in an older schema than its project gets a new copy within one pass once both computers are on one version | `TestACopyIsMadeAgainWhenTheSchemaChanges` in `broker/internal/worker/standby/standby_integration_test.go` | integration | `mise run //broker:integration` |
| T1.2 | P1.2 | A copy in an older schema is opened forward and runs: rows, blobs and stream heads as after a take in one schema | `TestAnOlderCopyIsOpenedForward` in `worker/daemon/host/take_test.go` | unit | `mise run //worker/daemon:test` |
| T1.3 | P1.2 | Refused: a copy in a newer schema; the records are untouched and the scratch schema is gone | `TestANewerCopyIsRefusedAndLeavesNothing` in `worker/daemon/host/take_test.go` | unit | same |
| T1.4 | P1.2 | Property: for any copy made at any older version, opening it forward gives the same rows as making it at the newest | `TestOpeningForwardEqualsCopyingNew` in `worker/daemon/host/take_prop_test.go` | property | same |
| T1.5 | P1.3 | The standby takes a project over after its own daemon was updated and the first computer's was not | `TestTheStandbyTakesOverAcrossASchemaChange` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestTheStandbyTakesOverAcrossASchemaChange` |
| T1.6 | P1.3 | A backup made on an older schema is restored onto a newer computer | `TestAnOlderBackupIsRestored` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestAnOlderBackupIsRestored` |
| T2.1 | P2.1 | The away time counts the time before a broker restart: a computer away 90 s before a restart is taken over 30 s after it (with `-standby-after 2m`), not 2 min after | `TestAStandbyTakesOverAfterABrokerRestart` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestAStandbyTakesOverAfterABrokerRestart` |
| T2.2 | P2.1 | Refused: within the first minute after a broker start no takeover happens, and a computer that reconnects in it is never taken | `TestNoTakeoverWhileComputersReconnect` in `broker/internal/worker/standby/standby_integration_test.go` | integration | `mise run //broker:integration` |
| T2.3 | P2.1 | Away time arithmetic for every order of last seen, last tick and start | `TestAwayTime` in `broker/internal/worker/standby/away_test.go` | unit | `mise run //broker:test` |
| T2.4 | P2.2 | After a broker restart, while the project's computer is off, its Inbox card and its row are shown | `TestTheInboxOfAnAwayProjectSurvivesARestart` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestTheInboxOfAnAwayProjectSurvivesARestart` |
| T2.5 | P2.2 | Property: the kept stream holds exactly the latest event of each item in seq order, whatever order events, restarts and re-reads come in | `TestKeptHoldsTheLatestOfEachItem` in `broker/internal/gateway/homes/kept/kept_prop_test.go` | property | `mise run //broker:test` |
| T2.6 | P2.3 | With `-records-on-host=false`, a project already on a computer still gets standby copies and backups; a held project is not moved | `TestPassesRunWithRecordsInTheBroker` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestPassesRunWithRecordsInTheBroker` |
| T2.7 | P2.1 | Model: at most one computer runs a project, and the first sets it aside before anything is routed to it, with broker restarts | `Hosts.tla` with `Hosts.cfg` (passes) and `Hosts.before.cfg` (the memory timer, fails) | TLA+ | `java -cp tla2tools.jar tlc2.TLC -deadlock -config Hosts.cfg Hosts.tla` |
| T3.1 | P3.1 | A message held for a run whose computer is away reaches the run after the project side restarts | `TestAHeldMessageSurvivesARestart` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestAHeldMessageSurvivesARestart` |
| T3.2 | P3.1 | Held messages go in order, once, when the run is seen alive, moves, or starts the next run | `TestHeldInputsGoOnceInOrder` in `project/threads/held_integration_test.go` | integration | `mise run //project:integration` |
| T3.3 | P3.1 | Model: a held message is never forgotten, now with a restart of the place that holds it | `Runs.tla` with a `Restart` action, `Runs.cfg` | TLA+ | `java -cp tla2tools.jar tlc2.TLC -deadlock -config Runs.cfg Runs.tla` |
| T3.4 | P3.2 | A peer message to a project whose computer is away is held, the tool says so, and it arrives when that computer is back | `TestAPeerMessageWaitsForAnAwayProject` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestAPeerMessageWaitsForAnAwayProject` |
| T3.5 | P3.2 | Refused: a held message past 7 days is dropped with a line in the sender's chat; the rate limit counts held messages | `TestTheOutboxExpiresAndCounts` in `project/chat/outbox_test.go` | unit | `mise run //project:test` |
| T3.6 | P3.3 | `held_inputs` and `project_outbox` go with a move and a copy | `TestCarryTakesHeldAndOutbox` in `project/carry/carry_integration_test.go` | integration | `mise run //project:integration` |
| T3.7 | P3.2 | Property: every outbox message is delivered at most once and in the order written, whatever the order of passes and returns | `TestTheOutboxDeliversOnceInOrder` in `project/chat/outbox_prop_test.go` | property | `mise run //project:test` |
| T4.1 | P4.1 | During a move the project's row says `moving` on `projects`, and `ready` after; a failed move says what it said before | `TestAMovingProjectSaysSo` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestAMovingProjectSaysSo` |
| T4.2 | P4.1 | `moving` is laid over the row from begin to done or abort, never left after a broker restart | `TestMovingIsLaidOverTheRow` in `broker/internal/gateway/homes/moving_test.go` | unit | `mise run //broker:test` |
| T4.3 | P4.2 | The web chat and Coordinator page read "Moving to mac-studio" | `coordinator.spec.ts` in `apps/pwa/e2e` | e2e:web | `mise run e2e:web` (coordinator.spec.ts) |
| T4.4 | P4.2 | The same on iPhone and Mac | `CoordinatorStateTests` in `e2e/apple` | e2e:apple | `mise run //e2e/apple:test` |
| T4.5 | P4.3 | Field 80 of `Request` is reserved and no generated code names `CoordHello` | `buf breaking` and `mise run gen` with no diff | check | `mise run gen && git diff --exit-code` |
| T5.1 | P5.1 | Work the first computer did after the last copy (a chat message, a thread's post, a memory entry, a file) becomes a thread with `late-records.md` and the file, and the coordinator is woken with `late.records` | `TestLateWorkBecomesAThread` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestLateWorkBecomesAThread` |
| T5.2 | P5.1 | The report lists only what is newer than the taken copy, in time order | `TestTheReportHoldsOnlyLateRecords` in `worker/daemon/host/late_test.go` | unit | `mise run //worker/daemon:test` |
| T5.3 | P5.2 | With no late work, no thread is made and the aside file is deleted | `TestNoLateWorkNoThread` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestNoLateWorkNoThread` |
| T5.4 | P5.2 | A lost answer to `late.commit` sends the report again and only one thread is made | `TestTheLateReportArrivesOnce` in `worker/daemon/host/late_test.go`, and `Hosts.tla` rule `LateOnce` | unit, TLA+ | `mise run //worker/daemon:test` |
| T5.5 | P5.2 | After a restore (not a return), the report reaches the computer that runs the project | `TestLateWorkAfterARestore` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestLateWorkAfterARestore` |
| T5.6 | P5.3 | Refused: an old daemon gets no `late.*` frame; its aside file stays until it updates | `TestNoLateFramesToAnOldDaemon` in `broker/internal/worker/standby/standby_integration_test.go` | integration | `mise run //broker:integration` |
| T6.1 | P6.1 | A copy of a project in no `project_homes` row is dropped on the next pass | `TestACopyOfAGoneProjectIsDropped` in `broker/internal/worker/standby/standby_integration_test.go` | integration | `mise run //broker:integration` |
| T6.2 | P6.1 | A backup of a project gone for 7 days is deleted with its row; one gone for less stays | `TestABackupOfAGoneProjectIsDeleted` in `broker/internal/worker/backup/backup_integration_test.go` | integration | `mise run //broker:integration` |
| T6.3 | P6.2 | Removing a computer: a project with a standby copy runs on the standby at once and stays there | `TestRemovingAComputerHandsItsProjectToTheStandby` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestRemovingAComputerHandsItsProjectToTheStandby` |
| T6.4 | P6.2 | Removing a computer: a project with only a backup stays away and is restored onto another | `TestARemovedComputersProjectIsRestored` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestARemovedComputersProjectIsRestored` |
| T6.5 | P6.3 | A project with neither copy nor backup stays listed away, read only, until archived; Archive works (D5) | `TestAProjectLostWithItsComputer` in `e2e/go/chat` | e2e:go | `go test ./chat -run TestAProjectLostWithItsComputer` |
| T7.1 | P7.1 | `broker workspace remove` drops the schema and the data folder and revokes its computers; its sign-ins stop working | `TestAWorkspaceIsRemoved` in `e2e/go/auth` | e2e:go | `go test ./auth -run TestAWorkspaceIsRemoved` |
| T7.2 | P7.1 | Refused: the first workspace; without `-yes`; an unknown id | `TestRemoveRefuses` in `broker/internal/gateway/workspaces/registry_test.go` | unit | `mise run //broker:test` |
| T7.3 | P7.1 | Other workspaces keep working while one is removed | `TestRemovingOneWorkspaceLeavesTheOthers` in `broker/internal/gateway/workspaces/host_integration_test.go` | integration | `mise run //broker:integration` |
| T8.1 | P8.1 | Refused: `project.create` with no computer that can host (`no_host`) or a named computer that cannot be woken (`away`); nothing is written | `TestAProjectNeedsAComputer` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestAProjectNeedsAComputer` |
| T8.2 | P8.1 | New Project shows the refusal on the web | `projects/new.spec.ts` in `apps/pwa/e2e` | e2e:web | `mise run e2e:web` (new.spec.ts) |
| T8.3 | P8.2 | A broker whose project tables are not empty refuses to start and names the projects; the previous broker starts on the same database | `TestTheDropWaitsForHeldProjects` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestTheDropWaitsForHeldProjects` |
| T8.4 | P8.3 | The broker's database has no project table and keeps its own streams; a computer's records have every table | `TestTheBrokerHasNoProjectTables` in `shared/db/up_integration_test.go` | integration | `mise run //shared:integration` |
| T8.5 | P8.3 | Each migration set comes up from empty and from the frozen version, in its own version table | `TestTwoSetsComeUp` in `shared/db/up_integration_test.go` | integration | same |
| T8.6 | P8.4 | `-records-on-host` is an unknown flag; every project request reaches a computer | `TestEveryProjectIsOnAComputer` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestEveryProjectIsOnAComputer` |
| T8.7 | P8.4 | The 31 end-to-end tests that set the flag pass without it (rewritten, H17) | `mise run e2e:go` | e2e:go | `mise run e2e:go` |
| T8.8 | P8.3 | A copy and a move compare the records set's version only | `TestTheRecordsVersionDecides` in `worker/daemon/host/move_test.go` | unit | `mise run //worker/daemon:test` |
| T9.1 | P9.1 | A workspace opens when its app or a computer first reaches it, and closes 10 minutes after the last leaves | `TestAWorkspaceOpensOnDemand` in `broker/internal/gateway/workspaces/host_integration_test.go` | integration | `mise run //broker:integration` |
| T9.2 | P9.1 | A computer of a closed workspace connects and is served at once | `TestAComputerOpensItsWorkspace` in `e2e/go/auth` | e2e:go | `go test ./auth -run TestAComputerOpensItsWorkspace` |
| T9.3 | P9.1 | Property: a workspace is never closed while a session or a computer of it is connected | `TestNoWorkspaceClosesInUse` in `broker/internal/gateway/workspaces/open_prop_test.go` | property | `mise run //broker:test` |

## Release plan

A computer that holds records on an old daemon is the main risk: it keeps the project's only records. Each step below
says what that computer does. Daemons update themselves from the signed release within the update pass, so "old"
lasts minutes to hours, and longer for a computer that is off.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1 daemon | Opens an older copy forward; scratch schema | No change for it; its copies are taken as before. A copy from it to a new standby is opened forward | T1.5 passes; on the broker, `standby took the project over` logs with no `schema` refusal | Previous daemon (`daemon.old`); a copy taken forward stays taken |
| P1 broker | Copies again on a schema change | An old standby with a newer copy: takeover waits (logged) until it updates | Every standby's copy schema equals its project's after one pass (`copy.list`) | Previous broker |
| P2 broker, migration | `broker_clock`, `shared_kept`, `shared_marks`; passes run with the flag off | Unaffected: nothing new on the tunnel | After a restart, the Inbox of an away project is still shown; the takeover log says the away time including before the restart | Previous broker; the tables are additive |
| P3 daemon, migration | `held_inputs`, `project_outbox` in the records | An old daemon keeps holding in memory, as today. A project cannot move from a new daemon to an old one (schema differs, refused as now) until it updates | A held message reaches a run after a daemon restart | Previous daemon; the tables are additive and an old daemon ignores them |
| P3 broker | Nothing on the broker but the shared migration | | | |
| P4 all | `moving` sent, `coord_hello` gone | Old apps ignore `moving` and show the row as it was; nothing sends `coord_hello` | The web and Apple apps show "Moving to" during a move | Previous broker; old apps keep working |
| P5 daemon, then broker | Late report; `late.*` frames; `late.records` wake | The broker sends `late.*` only to daemons of this release or later; an old daemon's aside file waits until it updates, then is reported | A takeover with late work in the field makes one thread | Previous broker: no report is sent; aside files stay |
| P6 broker | Orphan cleanup; removal hands projects over | Old daemons answer `copy.drop` as today | The broker's log lists dropped copies; backups of gone projects disappear after 7 days | Previous broker; a deleted backup is not recovered, so the 7-day wait is the safety |
| P7 broker | `workspace remove` | | Removal in the operator's runbook on a test workspace | None after a removal: restore Postgres and the data folder from the backup taken before |
| P8 broker (first release) | Creation refused without a computer; every held project carried | Old daemons receive projects through `move.begin` as today | The broker's project tables are empty (`SELECT count(*) FROM projects` is 0) | Previous broker |
| P8 broker (second release) | Migrations split; project tables dropped; flag removed | Old daemons keep their records: their schema is the frozen set, which the records set continues from; a copy from one to a new daemon is opened forward (P1) | The broker starts; `\dt` lists no project table; every project answers through its computer | Restore Postgres from the backup taken just before, and the first P8 release |
| P8 daemon | Runs the `control` and `records` sets | An old daemon is still served: the broker's mirror and frames do not change | A computer's records report the records set's version in `hello` | Previous daemon |
| P9 broker | Workspaces open on demand | | A workspace with nobody connected closes after 10 minutes and opens on the next sign-in | Previous broker |
