# Project host resilience: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-10.
- [x] G.2 Prototype `prototype/coordinator-state.html` approved: the "Moving to mac-studio" status line in the chat and
      on the Coordinator page, New Project's refusal when no computer can host, and a project lost with its computer
      (D5). Drawn 2026-12-10; P4.2, P6.3 and P8.1's app work wait for the approval. 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered (D1 to D5). 2026-12-10.

## P1: schema versions

Pull request:

- [x] P1.1 Broker: the standby pass copies again when the copy's schema differs from the project's computer's and
      both computers are on one version. Tests: T1.1. 2026-12-11: `standby.copyStale` takes both schemas; a standby
      older than the project's computer gets no new copy (README, Changed in the build).
- [x] P1.2 Daemon: `copy.take` opens an older copy forward in a scratch schema; a newer one is refused and leaves
      nothing. Spike S1 first. Tests: T1.2, T1.3, T1.4. 2026-12-11: `worker/daemon/host/forward.go`, `db.UpIn` in
      `shared/db/up.go`; S1 passed (`TestUpInBringsASecondSchemaToAVersionAndOn`).
- [x] P1.3 Broker: the takeover and the restore no longer skip an older copy; a newer one waits and is logged.
      Tests: T1.5, T1.6. 2026-12-11: `standby.takeoverDue` returns whether it waits; the restore needed no broker
      change, since it ends in the daemon's take.
- [x] P1.4 Docs: `hosts.md` (the standby takes over, the sealed backup), `gaps.md`. 2026-12-11: `hosts.md`, Copies
      on another schema; `gaps.md`, the standby and backup rows; `property-tests.md`, the H4 row.

## P2: restart-safe broker state

Pull request:

- [x] P2.1 Migration `broker_clock`; the away time from `machines.last_seen` and the clock; one minute after start
      with no takeover. Spike S2 first. Tests: T2.1, T2.2, T2.3, T2.7 (`Hosts.tla`). 2026-12-11: migration 00050,
      `homes/clock` (start, tick every 10 s, last seen), `standby/away.go` (`awayFor`, `settle`); the away time
      counts from the last heartbeat, also without a restart (README, Changed in the build). `Hosts.tla` is new.
      S2 held (plan.md, Spikes). A computer heard since the start is not held back the first minute (README).
- [x] P2.2 Migration `shared_kept`, `shared_marks`; the shared log in a new package `homes/kept`, read at start.
      Tests: T2.4, T2.5. 2026-12-11: `kept.Log` over a `Store` (`kept.Postgres`), loaded by `homes.LoadShared`
      when a workspace opens, which also says every project on a computer is away.
- [x] P2.3 `server.go`: the standby and backup passes run whatever `-records-on-host` says (D3). Tests: T2.6.
      2026-12-11: and one snapshot of a computer is read at a time (`homes.Give`), a bug T2.6 found (README,
      Changed in the build).
- [x] P2.4 Docs: `hosts.md`, `run-a-broker.md` (the flag and the passes), `docs/engineering/formal/README.md`
      (`Hosts.tla`), `gaps.md`. 2026-12-11: also `property-tests.md` (three rows).

## P3: held messages and peer messages in the records

Pull request:

- [x] P3.1 Migration `held_inputs`; `project/threads` holds in it and sends from it. Tests: T3.1, T3.2, T3.3
      (`Runs.tla` restart). 2026-12-11: migration 00051 (P2's is 00050), `threads/held.go` over `HoldInput` and
      `TakeHeldInputs` (`shared/db/queries/held.sql`); `Runs.tla` gained `Restart` and the `Kept` switch.
- [x] P3.2 Migration `project_outbox`; `message_project` holds for an away project; the pass and the `ready` event
      send it; 7-day expiry. Tests: T3.4, T3.5, T3.7. 2026-12-11: `project/chat/outbox.go`, sent by
      `side.Tick` every 30 s; the `ready` event is not used (README, Changed in the build). The broker answers
      `seam.ErrAway` for an away project (`server/seam_host.go`, the only broker change) and the daemon's tool
      description says a message can be held.
- [x] P3.3 `project/carry`: both tables carried. Tests: T3.6. 2026-12-11: also skips a table the schema lacks, for a
      copy made before 00051.
- [x] P3.4 Docs: `agents/coordinator.md` (peer messages), `agents/threads.md` (held messages), `gaps.md`.
      2026-12-11: held messages are described in `infrastructure/placement.md`, not `threads.md`; also
      `communication.md`, `property-tests.md` and `formal/README.md`. `gaps.md`: the held-messages row is gone and
      the peer-messages row says they wait.

## P4: `moving` and `coord_hello`

Pull request:

- [x] P4.1 Broker: `moving` laid over the row from move begin to done or abort, sent on `projects`. Tests: T4.1,
      T4.2. 2026-12-11: `homes.MoveBegun`, `MoveEnded`, `Lay` (memory only), laid over the list and over what the
      computer sends meanwhile; from `move.begin` for a carry from the broker, from `move.out.begin`'s answer between
      computers (README, Changed in the build).
- [x] P4.2 Web, iPhone, Mac: "Moving to mac-studio" in the chat and on the Coordinator page (after G.2). Tests: T4.3,
      T4.4. 2026-12-11: the chat's status line keeps its counts beside it; Move To is off; the page shows the line
      under the computer it goes to (README, Changed in the build). Apple code checked with swift format and a
      swiftc type-check; its UI test is written and not run (T4.4).
- [x] P4.3 `proto/`: `CoordHello` deleted, `reserved 80; reserved "coord_hello";` in `Request`; `mise run gen`.
      Tests: T4.5. 2026-12-11: Go, Rust, TypeScript and Swift regenerated; no generated code names `CoordHello`.
- [x] P4.4 Docs: interaction contract section 20 (state), `hosts.md`, `protocol.md`, `gaps.md`. 2026-12-11: contract
      v1.73; also `apps.md`.

## P5: the late records

Pull request:

- [x] P5.1 Daemon: `project_takes` written by `copy.take`; the report and the changed files built at `copy.aside`.
      Spike S4 first. Tests: T5.1, T5.2. 2026-12-11: migration 00052, `project/late` (`Took`, `Late`, `Build`),
      `worker/daemon/host/late.go`; the report is built when the broker asks, from the aside file, not at
      `copy.aside` (README, Changed in the build). S4 held (plan.md).
- [x] P5.2 Tunnel and broker: `late.begin`, `late.piece`, `late.commit`; the receiver makes the thread and the
      `late.records` wake once; the aside file deleted after commit. Tests: T5.3, T5.4, T5.5. 2026-12-11: also
      `late.list`, `late.heads` and `late.out.*` (`shared/common/tunnel/late.go`); the pass is
      `broker/internal/worker/late`; once is the take's `reported_thread`; `Hosts.tla` has `Report`, `Update`,
      `LateOnce`, `LateKept` and the `Once` switch. The coordinator's brief names the wake.
- [x] P5.3 Broker: `late.*` only to daemons of this release or later. Tests: T5.6. 2026-12-11: gated on the records
      schema (52, `tunnel.LateSchema`), not `machines.version`.
- [x] P5.4 Docs: `hosts.md`, `agents/coordinator.md` (the wake kind), `formal/README.md`, `gaps.md`. 2026-12-11:
      `hosts.md`, The late records; also `property-tests.md`.

## P6: cleanup and removed computers

Pull request:

- [x] P6.1 Standby and backup passes: orphan copies dropped, orphan backups deleted after 7 days. Tests: T6.1,
      T6.2. 2026-12-11: `standby.dropGone` over `homes.Known` (no `project_homes` row and not in the broker's
      records), `backup/gone.go` with since when in the `backup.gone` setting, not a column (README, Changed in the
      build). Property tests `TestARemovedComputersProjectIsNeverLeftWithNothing` and
      `TestCleanupNeverDeletesTheBackupOfAProjectThatIsThere`.
- [x] P6.2 Fleet: removing a computer hands each project to a standby with a copy at once, leaves one with a backup
      away, clears its asides. Tests: T6.3, T6.4. 2026-12-11: `MachinesHost.ComputerRemoved` runs the standby pass at once
      (`standby/removed.go`); a project its standby already runs stays there (`side.call` `standby.stays`, daemon);
      asides and deletes of removed computers cleared every pass (`homes.ForgetRemoved`); `Hosts.tla` `AtOnce`.
- [x] P6.3 A project with no copy and no backup stays listed away, read only, until archived (D5). Tests: T6.5.
      2026-12-11: `Project.lost_with` (contract v1.75) written by the broker into the row it keeps; Archive answered
      by the broker (`gateway/lost.go`); web (`features/chat/Lost.tsx`, the status line, the Coordinator page) and
      Apple (`LostSheet.swift`, `ChatStatusLine`, `CoordinatorPage`) in the prototype's words. Apple code checked
      with swift format and a swiftc type-check; its UI test `LostProjectTests` is written and not run (no Xcode on
      this machine).
- [x] P6.4 Docs: `hosts.md`, `workers.md`, `gaps.md`. 2026-12-11: `hosts.md`, A removed computer's projects; also
      the interaction contract (section 20, v1.75), `apps.md`, `property-tests.md` and `formal/README.md`.

## P7: workspace removal

Pull request:

- [x] P7.1 `broker workspace remove` with `-yes`. Tests: T7.1, T7.2, T7.3. 2026-12-11: `workspaces.Remove`
      (`remove.go`): people first, then waits on an advisory lock the running broker lets go once its 2 s sweep
      closed the workspace (`closing.go`, `Server.Shut`, `App.CloseAll`), then schema, bucket prefix
      (`blob.DropS3`), folder, row. No migration; OpenBao keys stay and are printed; `workspace list` is new
      (README, Changed in the build). Property test `TestRemovingAWorkspaceLeavesEveryOtherWhole` (Postgres).
- [x] P7.2 Docs: `run-a-broker.md`, `gaps.md`. 2026-12-11: also `broker.md`, `storage.md`, `overview.md`.

## P8: the broker holds no project

Pull requests: one for each broker release.

- [x] P8.1 `project.create` refused with `no_host` or `away`; apps show it (after G.2). Tests: T8.1, T8.2.
      2026-12-11: `gateway/create.go` (with records on host; `bad_request` first for a computer that cannot host);
      the broker's words, shown by web and Apple; contract v1.76. Every held project carried: the moves pass gives one
      with no computer, or a removed one, the computer its coordinator would take and logs why each stays
      (`TestEveryHeldProjectIsCarried`). The e2e stacks pair a coordinator computer for a first project; the tests
      that read the broker's tables read the computer's; product gaps this found are fixed (README, Changed in the
      build). The New Project files also carry the four SwiftLint accessibility fixes apple-apps-finish P6 asked for.
- [x] P8.2 The broker refuses to start the drop while its project tables hold a row, and names the projects. Tests:
      T8.3. 2026-12-14 (after D6 and D7 were answered): `db.RefuseHeld` (`shared/db/held.go`) is the check
      `server.Migrate` gives `db.UpBroker`, between the frozen and the control set; a refusal names each project as
      "id (name)" and leaves the database as the release before left it.
- [x] P8.3 Migrations split into the frozen set, `control/` and `records/`; the broker's drop step; the version a
      copy compares is the records set's. Spike S3 first. Tests: T8.4, T8.5, T8.8. 2026-12-11: the split is built
      (`shared/db/up.go`, `db.Frozen` 52, S3 held, T8.5 and T8.8 pass). 2026-12-14 (after P8.4, which it needs): the
      drop is a fourth set, `shared/db/broker` (`goose_broker_version`), run only by `db.UpBroker` after the check
      and `control/`: it deletes the project streams' events and drops the 24 project tables (00732907).
- [x] P8.4 `-records-on-host`, `moves.go`, the moves pass and `Routed.Local` for projects removed; the 31 end-to-end
      tests rewritten. Tests: T8.6, T8.7. 2026-12-14: D7 (a) in a00fd7a3 (the computers follow the broker's
      project-side flags); D6 (a) and the removal in 32fd0cb5. What names no project is the broker's own
      (`server/own.go`); a request about a project no computer holds is `not_found`. The pass that moves projects
      between computers stays (`moves_between.go` renamed `moves.go`); the carrying half is gone.
- [x] P8.5 Docs: `hosts.md`, `broker.md`, `run-a-broker.md`, `storage.md`, `structure.md` (migration sets),
      `gaps.md` (the broker stores no conversation). 2026-12-11: `hosts.md`, `run-a-broker.md`, `storage.md`,
      `structure.md`, `gaps.md`, `git.md` and the interaction contract for what is built; `broker.md` waits for P8.4.
      2026-12-14: all of them for the drop and P8.4, with `identity.md`, `workers.md` and the infrastructure README.

## P9: workspaces open on demand

Pull request:

- [x] P9.1 Open on first reach, close 10 minutes after the last leaves. Tests: T9.1, T9.2, T9.3. 2026-12-14:
      `workspaces/open.go`; the first workspace stays open; `-workspace-idle` (README, Changed in the build).
- [x] P9.2 Docs: `run-a-broker.md`, `gaps.md`. 2026-12-14, with `broker.md`.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/infrastructure/hosts.md`, `broker.md`, `workers.md`,
      `run-a-broker.md`, `docs/product/agents/coordinator.md`, `docs/engineering/formal/README.md`. 2026-12-14:
      the first four with P8.5 and P9; the coordinator's turns, tools and upkeep are the project side's, and
      `Delivery.tla`'s store is the project side.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap: several brokers (D2), incremental copies.
      2026-12-14: several brokers names D2; the standby's copy and the sealed backup already say each is the whole
      project; the broker's own leftovers (the push badge, the schedule lag metric, `state_changes`) are in the row
      "The broker stores no conversation".
- [x] F.3 Moved to `finished/`, row added. 2026-12-14.
