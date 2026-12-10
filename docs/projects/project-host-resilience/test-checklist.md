# Project host resilience: test checklist

One test run per item. Authoritative for test state. The behaviors and commands are in [plan.md](plan.md#test-design).

## P1

- [ ] T1.1 integration: a copy is made again when the schema changes. `TestACopyIsMadeAgainWhenTheSchemaChanges`. Result:
- [ ] T1.2 unit: an older copy is opened forward. `TestAnOlderCopyIsOpenedForward`. Result:
- [ ] T1.3 unit: a newer copy is refused and leaves nothing. `TestANewerCopyIsRefusedAndLeavesNothing`. Result:
- [ ] T1.4 property: opening forward equals copying new. `TestOpeningForwardEqualsCopyingNew`. Result:
- [ ] T1.5 e2e:go: the standby takes over across a schema change. `TestTheStandbyTakesOverAcrossASchemaChange`. Result:
- [ ] T1.6 e2e:go: an older backup is restored. `TestAnOlderBackupIsRestored`. Result:
- [ ] T1.7 `mise run //broker:check`, `//worker/daemon:check`, `//shared:check`. Result:

## P2

- [ ] T2.1 e2e:go: a standby takes over after a broker restart. `TestAStandbyTakesOverAfterABrokerRestart`. Result:
- [ ] T2.2 integration: no takeover while computers reconnect. `TestNoTakeoverWhileComputersReconnect`. Result:
- [ ] T2.3 unit: away time. `TestAwayTime`. Result:
- [ ] T2.4 e2e:go: the Inbox of an away project survives a restart. `TestTheInboxOfAnAwayProjectSurvivesARestart`. Result:
- [ ] T2.5 property: kept holds the latest of each item. `TestKeptHoldsTheLatestOfEachItem`. Result:
- [ ] T2.6 e2e:go: the passes run with records in the broker. `TestPassesRunWithRecordsInTheBroker`. Result:
- [ ] T2.7 TLA+: `Hosts.cfg` passes, `Hosts.before.cfg` fails. Result:
- [ ] T2.8 `mise run //broker:check`, `mise run integration`. Result:

## P3

- [ ] T3.1 e2e:go: a held message survives a restart. `TestAHeldMessageSurvivesARestart`. Result:
- [ ] T3.2 integration: held inputs go once, in order. `TestHeldInputsGoOnceInOrder`. Result:
- [ ] T3.3 TLA+: `Runs.cfg` with the restart action. Result:
- [ ] T3.4 e2e:go: a peer message waits for an away project. `TestAPeerMessageWaitsForAnAwayProject`. Result:
- [ ] T3.5 unit: the outbox expires and counts. `TestTheOutboxExpiresAndCounts`. Result:
- [ ] T3.6 integration: carry takes held inputs and the outbox. `TestCarryTakesHeldAndOutbox`. Result:
- [ ] T3.7 property: the outbox delivers once, in order. `TestTheOutboxDeliversOnceInOrder`. Result:
- [ ] T3.8 `mise run //project:check`, `//worker/daemon:check`. Result:

## P4

- [ ] T4.1 e2e:go: a moving project says so. `TestAMovingProjectSaysSo`. Result:
- [ ] T4.2 unit: moving is laid over the row. `TestMovingIsLaidOverTheRow`. Result:
- [ ] T4.3 e2e:web: "Moving to" on the web. `coordinator.spec.ts`. Result:
- [ ] T4.4 e2e:apple: "Moving to" on iPhone and Mac. `CoordinatorStateTests`. Result:
- [ ] T4.5 `mise run gen` with no diff; `buf breaking`. Result:
- [ ] T4.6 `mise run check`. Result:

## P5

- [ ] T5.1 e2e:go: late work becomes a thread. `TestLateWorkBecomesAThread`. Result:
- [ ] T5.2 unit: the report holds only late records. `TestTheReportHoldsOnlyLateRecords`. Result:
- [ ] T5.3 e2e:go: no late work, no thread. `TestNoLateWorkNoThread`. Result:
- [ ] T5.4 unit and TLA+: the late report arrives once. `TestTheLateReportArrivesOnce`, `Hosts.tla` `LateOnce`. Result:
- [ ] T5.5 e2e:go: late work after a restore. `TestLateWorkAfterARestore`. Result:
- [ ] T5.6 integration: no late frames to an old daemon. `TestNoLateFramesToAnOldDaemon`. Result:

## P6

- [ ] T6.1 integration: a copy of a gone project is dropped. `TestACopyOfAGoneProjectIsDropped`. Result:
- [ ] T6.2 integration: a backup of a gone project is deleted. `TestABackupOfAGoneProjectIsDeleted`. Result:
- [ ] T6.3 e2e:go: removing a computer hands its project to the standby. `TestRemovingAComputerHandsItsProjectToTheStandby`. Result:
- [ ] T6.4 e2e:go: a removed computer's project is restored. `TestARemovedComputersProjectIsRestored`. Result:
- [ ] T6.5 e2e:go: a project lost with its computer (D5). `TestAProjectLostWithItsComputer`. Result:

## P7

- [ ] T7.1 e2e:go: a workspace is removed. `TestAWorkspaceIsRemoved`. Result:
- [ ] T7.2 unit: remove refuses. `TestRemoveRefuses`. Result:
- [ ] T7.3 integration: removing one workspace leaves the others. `TestRemovingOneWorkspaceLeavesTheOthers`. Result:

## P8

- [ ] T8.1 e2e:go: a project needs a computer. `TestAProjectNeedsAComputer`. Result:
- [ ] T8.2 e2e:web: New Project shows the refusal. `projects/new.spec.ts`. Result:
- [ ] T8.3 e2e:go: the drop waits for held projects. `TestTheDropWaitsForHeldProjects`. Result:
- [ ] T8.4 integration: the broker has no project tables. `TestTheBrokerHasNoProjectTables`. Result:
- [ ] T8.5 integration: two sets come up. `TestTwoSetsComeUp`. Result:
- [ ] T8.6 e2e:go: every project is on a computer. `TestEveryProjectIsOnAComputer`. Result:
- [ ] T8.7 `mise run e2e:go` with the flag gone. Result:
- [ ] T8.8 unit: the records version decides. `TestTheRecordsVersionDecides`. Result:
- [ ] T8.9 `mise run check`, `mise run e2e`. Result:

## P9

- [ ] T9.1 integration: a workspace opens on demand. `TestAWorkspaceOpensOnDemand`. Result:
- [ ] T9.2 e2e:go: a computer opens its workspace. `TestAComputerOpensItsWorkspace`. Result:
- [ ] T9.3 property: no workspace closes in use. `TestNoWorkspaceClosesInUse`. Result:
