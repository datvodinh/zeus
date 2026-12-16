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

- [x] T2.1 `TestPushGateAllowsOwnBranch` in `e2e/go/forge`. Result: passed 2026-12-16; the thread's branch landed
      through the gate, a push naming the integration branch and another thread's was refused whole, and git with a
      token from the credential helper and no gate was refused by GitHub.
- [x] T2.2 `TestWritesOnlyFromTheProjectsComputer` in `e2e/go/onhost`. Result: passed 2026-12-16; another computer was
      refused a commit, a branch, a pull request, a merge and a permit, and the repository did not change.
- [x] T2.3 `TestRepositoryBelongsToOneProjectEverywhere` in `e2e/go/projects`. Result: passed 2026-12-16; a second
      workspace was refused the repository without its project's id, and `start_thread` on another project's
      repository was refused while the project's own started.
- [x] T2.P `TestAPushReachesGitHubOnlyWhenThePermitNamesEveryRefProp` in `broker/pkg/pushgate`,
      `TestAThreadNamesOnlyItsProjectsRepository` in `project/threads`. Result: passed 2026-12-16; each fails with its
      bug put back.

## Phase 3: bucket staging

- [x] T3.1 `TestAssetsGoThroughStaging` in `e2e/go/files`. Result: passed 2026-12-16; a worker with keys of its own
      mounted the still empty assets folder read only, the frame its run left in `$PROJECT_STAGING` landed in the
      project's folder only once accepted, with its reference on the integration branch and nothing left staged, and
      its keys were refused the assets and another computer's staging folder.
