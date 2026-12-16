# Workers propose, one writer commits: test checklist

One test run per item. Authoritative for test state. What each test drives is in [plan.md](plan.md#test-design).

## Phase 1: proposals and one writer

- [x] T1.1 `TestWriterNeverOverwrites` in `e2e/go/projects`. Result: passed 2026-12-16; the stale commit is refused by
      the broker and held, never written over.
- [x] T1.2 `TestAnInstructionsEditOnTheBranchCountsOnceKept`, `TestAnInstructionsEditOnTheBranchThatIsDeniedIsPutBack` in
      `e2e/go/projects`. Result: passed 2026-12-16.
- [x] T1.3 `TestInstructionsFromBeforeAreKept` in `e2e/go/projects`, `TestTheWriterTakesTheBranchAsItIsOnce` in
      `project/state`. Result: passed 2026-12-16.
- [x] T1.4 `TestProposedMemoryWaitsForTheCoordinator`, `TestAMemoryFileAddedOnTheBranchIsMemoryOnceKept` in
      `e2e/go/projects`. Result: passed 2026-12-16.
- [x] T1.5 `TestProjectFiles`, `TestTextFilesAreKeptInGit`, `TestFileRequestsReadTheRepository` in `e2e/go/files`.
      Result: passed 2026-12-16; the stale proposal wrote nothing.
- [x] T1.6 `TestFileProposeFromTheWorktree`, `TestFilesAreInTheWorktree` in `e2e/go/files`. Result: passed 2026-12-16.
- [x] T1.7 `TestMergeRefusesStateFiles` in `e2e/go/forge`, `TestACoordinatorMergeOfAPolicyChangeIsRefused` in
      `e2e/go/inbox`. Result: passed 2026-12-16.
- [x] T1.8 `TestTheCoordinatorsScriptScheduleWaitsForYou`, `TestScheduleFollowsItsFileOnceKept` in `e2e/go/schedules`,
      `TestAScheduleNamesItsConnectors` in `e2e/go/connections`. Result: passed 2026-12-16.
- [x] T1.9 `TestPolicyReadsItsFile`, `TestAKeptPolicyChangeIsThePolicy` in `e2e/go/inbox`. Result: passed 2026-12-16.
- [x] T1.10 `TestLateWorkBecomesAThread`, `TestNoLateWorkNoThread`, `TestLateWorkAfterARestore`,
      `TestTheStandbyTakesOverAcrossASchemaChange`, `TestAnOlderBackupIsRestored` in `e2e/go/chat`,
      `TestWhatWaitsForTheWritersCommitGoesWithTheProject` in `project/carry`, `TestAPausedLoopCommitsOnlyOnceResumed` in
      `project/state`. Result: passed 2026-12-16; the late file was the project's only once kept.
- [x] T1.P `TestWriterNeverOverwritesProp` in `project/state`, `TestAProposalLandsOnlyOnWhatItWasMadeFromProp` in
      `project/files`. Result: passed 2026-12-16; each fails with its bug put back.

## Phase 2: workers lose write keys

- [ ] T2.1 `TestPushGateAllowsOwnBranch` in `e2e/go/forge`. Result:
- [ ] T2.2 `TestWritesOnlyFromTheProjectsComputer` in `e2e/go/onhost`. Result:
- [ ] T2.3 `TestRepositoryBelongsToOneProjectEverywhere` in `e2e/go/projects`. Result:

## Phase 3: bucket staging

- [ ] T3.1 `TestAssetsGoThroughStaging` in `e2e/go/files`. Result:
