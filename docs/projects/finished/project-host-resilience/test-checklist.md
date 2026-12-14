# Project host resilience: test checklist

One test run per item. Authoritative for test state. The behaviors and commands are in [plan.md](plan.md#test-design).

## P1

- [x] T1.1 integration: a copy is made again when the schema changes. `TestACopyIsMadeAgainWhenTheSchemaChanges`. Result:
      2026-12-11, passes (`mise run //broker:integration`), in `standby/schema_integration_test.go`, with
      `TestATakeoverWaitsForAStandbyWithANewerCopy` and `TestAnOlderCopyIsTakenOver`.
- [x] T1.2 integration (Postgres): an older copy is opened forward. `TestAnOlderCopyIsOpenedForward`. Result:
      2026-12-11, passes (`mise run //worker/daemon:integration`), in `host/take_integration_test.go`.
- [x] T1.3 integration (Postgres): a newer copy is refused and leaves nothing. `TestANewerCopyIsRefusedAndLeavesNothing`.
      Result: 2026-12-11, passes, same file.
- [x] T1.4 property: opening forward equals copying new. `TestOpeningForwardEqualsCopyingNew`. Result: 2026-12-11,
      passes (15 cases, every schema from 25); fails when the copy is not migrated forward or an older one refused.
- [x] T1.5 e2e:go: the standby takes over across a schema change. `TestTheStandbyTakesOverAcrossASchemaChange`. Result:
      2026-12-11, passes; fails with the takeover's old equal-schema rule.
- [x] T1.6 e2e:go: an older backup is restored. `TestAnOlderBackupIsRestored`. Result: 2026-12-11, passes; fails
      with the take's old equal-schema rule.
- [x] T1.7 `mise run //broker:check`, `//worker/daemon:check`, `//shared:check`. Result: 2026-12-11, pass, with
      `//project:check` and `mise run integration`.

## P2

- [x] T2.1 e2e:go: a standby takes over after a broker restart. `TestAStandbyTakesOverAfterABrokerRestart`. Result:
      2026-12-11, pass (3 runs, 64 to 73 s): with `-standby-after=2m`, a computer last heard 90 s before the broker
      stopped is taken over 60 to 61 s after the restart, once the first minute is up, not 30 s after (README,
      Changed in the build). The broker restarts within the test; SQL stands in for the 90 s while it is down.
      `go test ./chat -run TestAStandbyTakesOverAfterABrokerRestart` in `mise env`.
- [x] T2.2 integration: no takeover while computers reconnect. `TestNoTakeoverWhileComputersReconnect`. Result:
      2026-12-11, pass (`mise run //broker:integration`, `standby/restart_integration_test.go`, with
      `TestTheTimeAwayBeforeARestartCounts`); fails with the minute taken out.
- [x] T2.3 unit: away time. `TestAwayTime`. Result: 2026-12-11, pass (`mise run //broker:test`), with
      `TestOnlyAComputerHeardBeforeTheStartSettles` and the property `TestARestartNeverStartsTheWaitAgain`, which
      fails when the time before the restart is dropped.
- [x] T2.4 e2e:go: the Inbox of an away project survives a restart. `TestTheInboxOfAnAwayProjectSurvivesARestart`. Result:
      2026-12-11, pass (2 s): the card and the row, away, after a restart with the computer off; ready and the card
      once when it is back. Fails (no card in 30 s) when the kept events are not loaded. The whole `onhost` package
      passes (233 s).
- [x] T2.5 property: kept holds the latest of each item. `TestKeptHoldsTheLatestOfEachItem`. Result: 2026-12-11,
      pass; fails at once when Keep does not write through to the store. `TestTheNextBrokerReadsWhatWasKept` checks
      the Postgres store (integration).
- [x] T2.6 e2e:go: the passes run with records in the broker. `TestPassesRunWithRecordsInTheBroker`. Result:
      2026-12-11, pass (10 to 19 s); fails with the passes behind the flag. It found the snapshot bug (README,
      Changed in the build): `homes.TestOneSnapshotOfAComputerIsReadAtATime`.
- [x] T2.7 TLA+: `Hosts.cfg` passes, `Hosts.before.cfg` fails. Result: 2026-12-11, `mise run formal`: `Hosts.cfg`
      passes (128,374 states), `Hosts.before.cfg` violates `BoundedWait` in ten states (A goes off, the broker
      restarts before the wait is up, the wait starts again); the other three models as before.
- [x] T2.8 `mise run //broker:check`, `mise run integration`. Result: 2026-12-11, pass, with `//shared:check`,
      `//broker:integration`, `mise run lint`, `docs` and `structure`. The standby, backup, restore and schema tests
      of `e2e/go/chat` pass.

## P3

- [x] T3.1 e2e:go: a held message survives a restart. `TestAHeldMessageSurvivesARestart`. Result: 2026-12-11, pass
      (3 runs, 10 to 20 s): the message waits in the holding computer's `held_inputs`, its daemon restarts, and the
      run's computer back finds its run lost and starts it again with the message, once. `go test ./onhost -run
      TestAHeldMessageSurvivesARestart` in `mise env`.
- [x] T3.2 integration: held inputs go once, in order. `TestHeldInputsGoOnceInOrder`. Result: 2026-12-11, pass
      (`mise run //project:integration`): seen alive, moved and next run, each after a restart of the project side.
- [x] T3.3 TLA+: `Runs.cfg` with the restart action. Result: 2026-12-11, `mise run formal` ok: `Runs.cfg` passes
      (49,878 distinct states) with `Restart` and `HeldSurvivesRestart`; `Runs.before.cfg` still fails; with
      `Kept = FALSE` the rule fails in five steps (checked by hand, README of formal).
- [x] T3.4 e2e:go: a peer message waits for an away project. `TestAPeerMessageWaitsForAnAwayProject`. Result:
      2026-12-11, pass (4 runs, 5 to 41 s, the outbox pass is every 30 s): the tool says `held=true`, the message is
      in Alpha's `project_outbox` and in no broker event, and reaches Beta once when its computer is back.
- [x] T3.5 unit: the outbox expires and counts. `TestTheOutboxExpiresAndCounts`. Result: 2026-12-11, pass; needs
      Postgres, so in `outbox_integration_test.go` behind `integration` (README, Changed in the build).
- [x] T3.6 integration: carry takes held inputs and the outbox. `TestCarryTakesHeldAndOutbox`. Result: 2026-12-11,
      pass, with a schema that has neither table.
- [x] T3.7 property: the outbox delivers once, in order. `TestTheOutboxDeliversOnceInOrder`. Result: 2026-12-11,
      pass (100 cases, Postgres); fails when a message to a project with messages waiting is sent straight.
- [x] T3.8 `mise run //project:check`, `//worker/daemon:check`. Result: 2026-12-11, pass, with `//shared:check`,
      `//broker:check`, `mise run integration`, `lint`, `docs`, `structure`, in a worktree of HEAD and P3 only. Also
      passed: `e2e/go/threads` (all), and in `onhost` and `chat` the move, takeover, schema, restore,
      peer-message and soon-after-start tests. Two daemon unit tests (`script`, `update`) failed once each under
      load and passed alone.

## P4

- [x] T4.1 e2e:go: a moving project says so. `TestAMovingProjectSaysSo`. Result: 2026-12-11, pass (51 s): the row
      says `moving` to mac-studio on `projects` and in the list while mac-studio's records are held, `ready` from
      linux-01 again when the move is called off at the 15 s wait, then lands and says `ready` from mac-studio.
      `go test ./onhost -run TestAMovingProjectSaysSo` in `mise env`.
- [x] T4.2 unit: moving is laid over the row. `TestMovingIsLaidOverTheRow`. Result: 2026-12-11, pass
      (`mise run //broker:test`); with it `TestAMoveIsToldOnTheProjectsStream` (integration, `-tags integration`).
- [x] T4.3 e2e:web: "Moving to" on the web. `coordinator.spec.ts`. Result: 2026-12-11, pass: the Coordinator page and
      the chat read "Moving to mac-studio", Move To is off, and the line gives way once it lands; the spec's 6 tests
      pass (`CI=1`, after building the wasm core and the client).
- [ ] T4.4 e2e:apple: "Moving to" on iPhone and Mac. `CoordinatorStateTests`. Result: parked, 2026-12-11: written,
      not run, no Xcode on this machine; runs with `apple.yml` dispatched by hand. The app code passes swift format
      lint --strict and a swiftc type-check.
- [x] T4.5 `mise run gen` with no diff; `buf breaking`. Result: 2026-12-11: `mise run gen:verify` and
      `//apps/apple:gen:verify` pass; `mise run //proto:breaking` names only the expected removal (`CoordHello`
      deleted, field 80 `coord_hello` deleted, now reserved).
- [ ] T4.6 `mise run check`. Result: 2026-12-11: structure, docs, every lane check and actionlint pass; `lint`
      fails only on two findings in `e2e/go/chat/schemas_test.go`, the P1 work in progress, not P4's.

## P5

- [x] T5.1 e2e:go: late work becomes a thread. `TestLateWorkBecomesAThread`. Result: 2026-12-11, pass (25 to 28 s):
      with the standby off, the coordinator computer answers a message with a memory entry, a file and a thread; it
      goes away, the standby takes over, and back it reports: one thread "Work from coordinator after the takeover",
      `review_ready`, `late-records.md` with the exchange, the memory entry and the thread and not what the copy had,
      the file's bytes, the chat line, a `late.records` wake, the aside file gone, still one thread after another
      pass. `go test ./chat -run TestLateWorkBecomesAThread` in `mise env`.
- [x] T5.2 unit: the report holds only late records. `TestTheReportHoldsOnlyLateRecords`. Result: 2026-12-11, pass
      (`mise run //worker/daemon:test`), with `TestNothingLateIsNoReport`; the property
      `late.TestTheReportListsExactlyTheLateRecords` (`project/late`) fails when an event at the copy's head counts as
      late or a bigint is read as a float.
- [x] T5.3 e2e:go: no late work, no thread. `TestNoLateWorkNoThread`. Result: 2026-12-11, pass (13 to 19 s): the
      broker logs the report empty, the aside file and row are gone, no thread, no wake.
- [x] T5.4 unit and TLA+: the late report arrives once. `TestTheLateReportArrivesOnce`, `Hosts.tla` `LateOnce`.
      Result: 2026-12-11, pass, with Postgres (`mise run //worker/daemon:integration`, `late_integration_test.go`):
      the report sent again is answered `have`, one thread, one wake; fails with the take's `reported_thread` not
      read. `mise run formal`: `Hosts.cfg` passes (750,970 distinct states) with `LateOnce` and `LateKept`; with
      `Once = FALSE` `LateOnce` fails in eleven states (checked by hand). Broker side: `TestAPassCarriesTheReport`
      (a lost commit answer keeps the aside file, the next pass sends it again).
- [x] T5.5 e2e:go: late work after a restore. `TestLateWorkAfterARestore`. Result: 2026-12-11, pass (14 s): the
      work after the backup reaches linux-1, which runs the restored project, as one thread; the project stays there.
- [x] T5.6 integration: no late frames to an old daemon. `TestNoLateFramesToAnOldDaemon`. Result: 2026-12-11, pass
      (`mise run //broker:integration`), in `broker/internal/worker/late/late_integration_test.go`, with
      `TestNothingLateDeletesTheAside`: neither the one that set a project aside nor the one that holds it is sent a
      `late.*` frame on schema 51, and the aside is reported once it updates. Fails without the gate.
- [x] T5.7 `mise run //worker/daemon:check`, `//project:check`, `//broker:check`, `mise run integration`. Result:
      2026-12-11, pass, with `//shared:check`, `mise run formal`, `lint` (go, comments), `docs` and `structure`. The
      takeover, restore, backup, standby, schema and restart tests of `e2e/go/chat` pass.

## P6

- [x] T6.1 integration: a copy of a gone project is dropped. `TestACopyOfAGoneProjectIsDropped`. Result: 2026-12-11,
      passes (`mise run //broker:integration`), in `standby/orphan_integration_test.go`: only the copy of the project
      in no place goes; those of a held, a broker-held and a lost project stay. With `removed_integration_test.go`
      (taken over at once, left for a restore, lost, a project on its standby stays) and the property test
      `TestARemovedComputersProjectIsNeverLeftWithNothing`.
- [x] T6.2 integration: a backup of a gone project is deleted. `TestABackupOfAGoneProjectIsDeleted`. Result:
      2026-12-11, passes, in `backup/orphan_integration_test.go`: gone 8 days goes with its row and blob, gone 6 days,
      held, broker-held and seen gone for the first time stay; since when is read again by a new service. Property
      test `TestCleanupNeverDeletesTheBackupOfAProjectThatIsThere`.
- [x] T6.3 e2e:go: removing a computer hands its project to the standby. `TestRemovingAComputerHandsItsProjectToTheStandby`. Result:
      2026-12-11, passes (15 s, `go test ./chat` in `mise env`): with `-standby-after=10m` the standby runs the
      project within seconds and keeps it; no aside is left. With `TestRemovingTheComputerAStandbyRunsForKeepsItThere`
      (7 s): a project already on its standby stops waiting for the removed computer.
- [x] T6.4 e2e:go: a removed computer's project is restored. `TestARemovedComputersProjectIsRestored`. Result:
      2026-12-11, passes (8 s): away and not lost after the removal, restored onto linux-1, no aside left.
- [x] T6.5 e2e:go: a project lost with its computer (D5). `TestAProjectLostWithItsComputer`. Result: 2026-12-11,
      passes (5 s): `lost_with` names the computer, a message is refused, nothing restarts it, Archive moves it to the
      archived list. The web's `machines/lost.spec.ts` (e2e:web, `CI=1`, after the wasm core and the client build)
      passes with `coordinator.spec.ts`. Apple: `LostProjectTests` in `e2e/apple` is written and not run (no Xcode on
      this machine).
- [ ] T6.6 e2e:apple: a lost project on iPhone. `LostProjectTests`. Result: parked, no Xcode on this machine.
- [x] T6.7 `mise run //broker:check`, `mise run integration`. Result: 2026-12-11, pass, with `//shared:check`,
      `//worker/daemon:check` (`host.TestAProjectStaysOnItsStandbyWhenItsComputerIsRemoved`, Postgres),
      `//apps/shared:check`, `//apps/pwa:check`, `gen:verify`, `//apps/apple:gen:verify`, TLC on
      `Hosts.tla` (both configs; `AtOnce = FALSE` fails `RemovedAtOnce`), `lint`, `docs` and `structure`. The whole of
      `e2e/go/chat` and `e2e/go/projects` passes (5 min). `docs:diagrams` names two blocks in `identity.md`, not this
      change's.

## P7

- [x] T7.1 e2e:go: a workspace is removed. `TestAWorkspaceIsRemoved`. Result: 2026-12-11 pass (`go test ./auth`,
      15 s, in `mise env`); the computer is told "the workspace was removed" and its next dial fails on the CA.
- [x] T7.2 unit: remove refuses. `TestRemoveRefuses`. Result: 2026-12-11 pass (`mise run //broker:test`).
- [x] T7.3 integration: removing one workspace leaves the others. `TestRemovingOneWorkspaceLeavesTheOthers`. Result:
      2026-12-11 pass (`mise run //broker:integration`), with `TestARemovalThatStopsSaysWhatIsLeftAndFinishesWhenRunAgain`
      and the property test (100 cases).

## P8

- [x] T8.1 e2e:go: a project needs a computer. `TestAProjectNeedsAComputer`. Result: 2026-12-11, passes (`go test
      ./projects -run TestAProjectNeedsAComputer` in `mise env`, 47 s with the 20 s wake); also in the broker,
      `gateway.TestANewProjectNeedsAComputer` (`mise run //broker:integration`).
- [x] T8.2 e2e:web: New Project shows the refusal. `projects/new.spec.ts`. Result: 2026-12-11, passes: the chosen
      computer turned off while the sheet is open reads "linux-01 is offline: choose another computer or wait for
      it"; no_host's words are the vitest cases in `NewProjectSheet.test.tsx` (the sheet never sends a create with no
      computer).
- [x] T8.3 e2e:go: the drop waits for held projects. `TestTheDropWaitsForHeldProjects`. Result: 2026-12-14, passes
      (9 s, `go test ./onhost -run TestTheDropWaitsForHeldProjects` in `mise env`): on a database the release before
      left with a project in it, the broker exits naming "pr_held (Held by the broker)", the database stays at the
      frozen set with no control set, and once the row is gone the broker starts. The previous broker is not run: the
      database it would start on is checked instead. With `db.TestTheDropWaitsForHeldProjectsCheck` (Postgres).
      Its first half, every held project carried, was `onhost.TestEveryHeldProjectIsCarried` (2026-12-11, passed),
      removed with the flag in P8.4.
- [x] T8.4 integration: the broker has no project tables. `TestTheBrokerHasNoProjectTables`. Result: 2026-12-14,
      passes (`mise run //shared:integration`, `shared/db/up_integration_test.go`): after `UpBroker` the broker lacks
      exactly the 24 project tables, keeps the fleet, Inbox and projects streams, and is at `goose_broker_version` 1.
- [x] T8.5 integration: two sets come up. `TestTwoSetsComeUp`. Result: 2026-12-11, passes (`mise run
      //shared:integration`, `shared/db/sets_integration_test.go`), with spike S3.
- [x] T8.6 e2e:go: every project is on a computer. `TestEveryProjectIsOnAComputer`. Result: 2026-12-14, passes
      (`e2e/go/onhost/everyproject_test.go`): the broker refuses `-records-on-host` as an unknown flag, a request
      reaches the project's computer, an unknown project is `not_found`, the broker holds none and writes no chat or
      thread event.
- [x] T8.7 `mise run e2e:go` with the flag gone. Result: 2026-12-14, passes. The full run (in a worktree of
      00732907) passed 21 of 24 packages; three tests had waited on the broker answering for a project whose computer
      was still connecting (`TestCoordinatorRunsOnYourComputer`, `TestBlobsInABucket`, `TestScheduleRetriesAndCatchup`),
      fixed in f319b3df and 48e6d18f, and `chat`, `files` and `schedules` then passed (240 s, 62 s, 40 s).
- [x] T8.8 unit: the records version decides. `TestTheRecordsVersionDecides`. Result: 2026-12-11, passes, in
      `shared/db/sets_integration_test.go` (Postgres), not `host/move_test.go`: the daemon's schema is `db.Up`'s
      answer, which a control migration leaves as it was.
- [x] T8.9 `mise run check`, `mise run e2e`. Result: 2026-12-12, with the drop and the flag parked: `mise run e2e:web`
      118 passed; `mise run e2e:go` every package passed but connections (a test fixed and passed since, fe8234df)
      and inbox (`TestInlineThreadTags` once: the OpenAPI check read a passed checkpoint answer with no body; the
      package passed on its rerun). Runs while this Mac slept failed in clusters at the first approval ("Confirm with
      your passkey"): the step-up's two minutes are measured against the database's clock in Docker's VM, which lags
      after a sleep; the same tests pass under `caffeinate`. At the commit before P8, `e2e:go` failed only
      `fleet.TestDaemonSelfUpdate` and `e2e:web` only `settings.spec.ts:27`, both passing in the P8 runs. Stays
      unticked until T8.3, T8.4, T8.6 and T8.7 run. 2026-12-14,
      after P8 and P9: `mise run check` passes; `mise run e2e:web` 119 passed, 5 skipped; `e2e:go` as T8.7. Runs while
      this Mac slept failed again at "Confirm with your passkey" and passed under `caffeinate`.

## P9

- [x] T9.1 integration: a workspace opens on demand. `TestAWorkspaceOpensOnDemand`. Result: 2026-12-14, passes
      (`mise run //broker:integration`, 30 packages ok): closed at start with its pin known, opened by its owner's
      request and by its CA's name, closed with its lock let go once idle, kept open while a use is held.
- [x] T9.2 e2e:go: a computer opens its workspace. `TestAComputerOpensItsWorkspace`. Result: 2026-12-14, passes
      (`e2e/go/auth/opens_test.go`, 26 s with `TestAWorkspaceIsRemoved`, broker run with `-workspace-idle=3s`).
- [x] T9.3 property: no workspace closes in use. `TestNoWorkspaceClosesInUse`. Result: 2026-12-14, passes
      (`mise run //broker:check`; 3000 cases by hand), over the use counts the sweep reads.
