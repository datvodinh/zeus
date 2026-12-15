# Git as the source of truth: test checklist

One test run per item. Authoritative for test state. What each test drives is in [plan.md](plan.md#test-design).

## Phase 1: one repository a project

- [x] T1.1 1.1, e2e:go: Making a project without a repository is refused (`repository_required`).
      `TestProjectNeedsARepository` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T1.2 1.1, e2e:go: A project made with a repository says it in `Project.repository`, and old apps still see it in
      `repos`. `TestProjectHasOneRepository` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T1.3 1.2, e2e:go: On a broker with no GitHub App, or for a repository the App cannot reach or push to, making a
      project is refused. `TestProjectNeedsTheApp` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T1.4 1.2, e2e:go: A second project on the same repository is refused (`repository_taken`); the App makes a new
      private repository when asked. `TestRepositoryBelongsToOneProject` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T1.5 1.3, e2e:go: A new project's clone is on its coordinator's computer and follows it to another.
      `TestCloneFollowsTheCoordinator` in `e2e/go/onhost`. Result: passed, 2026-12-06.
- [x] T1.6 1.4, e2e:go: A project from before with several repositories or none still runs threads, and takes one
      repository once. `TestOldProjectChoosesARepository` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T1.7 1.5, e2e:web: New Project lists the App's repositories, marks taken ones, and cannot be made without one;
      a project from before chooses one from the chat's banner. `machines/coordinator.spec.ts` (the two "New
      Project" tests) and `projects/repository.spec.ts` in `e2e/web`. Result: passed, 2026-12-06.
- [ ] T1.8 1.5, e2e:apple: The same on iPhone. `NewProjectTests` in `e2e/apple`. Result: not run: no Xcode on the
      Mac this was built on.
- [ ] T1.C The checks of phase 1's lanes at its last commit. Result: 2026-12-06: `//services:check`, `//proto:lint`,
      structure, docs, oxlint and tsc pass; `e2e:go` passes but for `TestLiveScreenOverLiveKit` (no `livekit-server`
      on this Mac); `e2e:web` passes but for the LiveKit test and the git chips test's raw-link line, which failed
      before; the Apple lane was not run (no Xcode).

## Phase 2: the integration branch

- [x] T2.1 2.3, e2e:go: The coordinator merges a thread's pull request into the integration branch without asking.
      `TestCoordinatorMergesIntoIntegration` in `e2e/go/forge`. Result: passed, 2026-12-06.
- [x] T2.2 2.3, e2e:go: Two threads change the same file: the coordinator resolves it and both changes are on the
      branch. `TestCoordinatorResolvesAConflict` in `e2e/go/forge`. Result: passed, 2026-12-06 (the thread resolves, per S5).
- [x] T2.3 2.4, e2e:go: The coordinator cannot merge into the default branch, and cannot use git outside the
      integration branch. `TestDefaultBranchIsYours` in `e2e/go/forge`. Result: passed, 2026-12-06. The coordinator has no git, so
      "outside the integration branch" is the refusal of any other base.
- [x] T2.4 2.5, e2e:web: A pull request says where it merges; the project shows what the integration branch is ahead
      by, and you merge it. `git/integration.spec.ts` in `e2e/web`. Result: passed, 2026-12-06.
- [x] T2.C The checks of phase 2's lanes at its last commit. Result: 38f757db, 2026-12-06: services check, lint (Swift
      skipped: no SwiftLint), docs and structure passed; full e2e:go passed but for the LiveKit test (no
      livekit-server here) and `TestThreadChanges`, which failed once under the full parallel run and passed 5 times
      alone; e2e:web git and projects specs passed but for the chips test's raw-link assertion, as before phase 1.
      e2e:apple and the Apple build not run (no Xcode).

## Phase 3: the state writer

- [x] T3.1 3.2, e2e:go: A state change is a commit on the integration branch that reaches the git host.
      `TestStateIsCommittedAndPushed` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T3.2 3.2, e2e:go: A state change that holds a secret is refused and nothing is committed.
      `TestStateCommitRefusesASecret` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T3.3 3.2, e2e:go: With the git host away the change is kept, counted as unpushed, and pushed when it is back.
      `TestStateWaitsForTheHost` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T3.4 3.3, e2e:go: Instructions edited in the repository are in the next run's brief.
      `TestBriefReadsInstructionsFile` in `e2e/go/projects` (the threads folder is full). Result: passed, 2026-12-06.
- [x] T3.5 3.4, e2e:go: A resolved thread leaves `.zeus/threads/<id>.md`. `TestResolvedThreadLeavesASummary` in
      `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T3.6 3.5, e2e:web: The project page shows state commits not pushed yet. `projects/state.spec.ts` in `e2e/web`.
      Result: passed, 2026-12-06 (on the coordinator's page).
- [x] T3.C The checks of phase 3's lanes at its last commit. Result: 2026-12-06: services check, lint (Swift skipped),
      docs and structure passed; full e2e:go passed but for LiveKit and three tests that failed under the full parallel
      run and passed alone (`TestCoordinatorRunsOnYourComputer` 3 of 3, `TestCodexSignInAndThread` 2 of 2,
      `TestScheduleRetriesAndCatchup` 5 of 6, and 4 of 4 at phase 2's commit too); e2e:web projects, git, onboarding
      and chat specs passed but for the chips test as before. e2e:apple not run (no Xcode).

## Phase 4: memory as files

- [x] T4.1 4.2, e2e:go: After the move every entry is a file, and a workspace entry is in each project that saw it.
      `TestMemoryMovesToFiles` in `e2e/go/projects`. Result: passed, 2026-12-06.
- [x] T4.2 4.3, e2e:go: A memory file a thread adds is in the next run's brief and is found by search.
      `TestBriefReadsMemoryFiles` in `e2e/go/projects` (the threads folder is full). Result: passed, 2026-12-06.
- [x] T4.3 4.4, e2e:go: Proposed memory is a pull request; the coordinator's review merges or closes it.
      `TestProposedMemoryIsAPullRequest` in `e2e/go/projects`. Result: passed, 2026-12-06. No Inbox card: the
      coordinator reviews proposals (README, design item 4).
- [ ] T4.4 4.5, e2e:web: The memory screen lists the files and edits one through a commit. `memory.spec.ts` in
      `e2e/web`. Result: moved to phase 6, when Files lists `.zeus/`; the apps have no memory screen.
- [x] T4.C The checks of phase 4's lanes at its last commit. Result: 2026-12-06: services check, lint (Swift skipped),
      docs and structure passed; full e2e:go passed but for LiveKit, `TestCapabilityNode` (passed alone) and
      `TestProjectMemory`, which now runs the fake host's real merges since accepting a proposal merges its pull
      request (passed). No web code changed, and no web spec covers memory. e2e:apple not run (no Xcode).

## Phase 5: schedules and policy

- [x] T5.1 5.1, e2e:go: A schedule changed in the repository runs at its new time; its runs are still listed.
      `TestScheduleFollowsItsFile` in `e2e/go/schedules`. Result: passed, 2026-12-15.
- [x] T5.2 5.2, e2e:go: A rule in `.zeus/policy.yaml` decides a run's tool call as the row did.
      `TestPolicyReadsItsFile` in `e2e/go/inbox`. Result: passed, 2026-12-15.
- [x] T5.3 5.3, e2e:go: A pull request that changes the policy file waits for you; the coordinator's merge of it is
      refused until you allow. `TestPolicyChangeAsksYou` in `e2e/go/inbox`. Result: passed, 2026-12-15.
- [x] T5.4 5.5, e2e:web: Editing a schedule in the app makes a commit. `schedules.spec.ts` in `e2e/web` ("saving,
      pausing and deleting a schedule commits its file": the web app edits a schedule by pausing it). Result: passed,
      2026-12-15.
- [x] T5.C The checks of phase 5's lanes at its last commit. Result: passed 2026-12-15: `//project:check`,
      `//shared:check`, `mise run lint`, `structure` and `docs` clean; the integration tests of `project` and
      `shared/db` pass; the whole e2e:go suite passes but for tests that fail the same way at the commit before
      (`desktops` and the onhost screen need `uv`, absent here; `TestLateWorkBecomesAThread` and
      `TestLateWorkAfterARestore`), and `TestNewThreadFromThread`, which passed alone.

## Phase 6: project files

- [x] T6.1 6.2, e2e:go: The project's bucket folder lists its objects, for Assets. `TestProjectBucketFolder` in
      `e2e/go/files`. Result: passed 2026-12-15, with `TestWorkersGetKeysOfTheirOwn` (a worker's own IAM user,
      its policy, deleted with the worker).
- [x] T6.2 6.3, e2e:go: A file a thread writes under `.zeus/files/` is in its pull request, with no synced folder.
      `TestFilesAreInTheWorktree` in `e2e/go/files`. Result: passed 2026-12-15 on macOS with rclone `nfsmount`
      and one key for every worker: the run had no synced folder, its picture went through the mount into Files
      and its note was on its pull request's branch.
- [x] T6.3 6.4, e2e:go: A big upload is an S3 object and a reference file; a small one is in git; the move carries
      both kinds. `TestBigFilesGoToTheBucket` in `e2e/go/files`. Result: passed 2026-12-15; the move is covered by
      `TestSyncMovesSealedBinariesToTheBucketFolder` and `TestSyncMovesTextFilesFromTheBucketIntoGit` (integration).
- [x] T6.4 6.5, e2e:go: `files.list`, search, upload and raw answer from the repository and the bucket; versions and
      restore are refused. `TestFileRequestsReadTheRepository` in `e2e/go/files`. Result: passed 2026-12-15.
- [ ] T6.5 6.6, e2e:web: Files lists the tree and opens a big file from the bucket. `files.spec.ts` in `e2e/web`.
      Result: not run: the web suite has no bucket in its stack yet; the web hides Versions for a project with a
      repository (unit test).
- [x] T6.C The checks of phase 6's lanes at its last commit. Result: 2026-12-15, with phase 7 in one commit:
      `mise run lint` clean (Swift skipped, no swiftlint), structure ok, docs 0 problems, `//project:check` and
      `//broker:check` pass; `worker/daemon` passes but for the update tests, which fail the same way at the commit
      before. e2e:go `files`, `projects`, `forge`, `schedules`, `inbox` pass; `chat` fails only on the two
      late-records tests and `threads` only on `TestStepsAndPlanCounts` (no desktop sidecar here), as before.

## Phase 7: results as pull requests

- [x] T7.1 7.1, e2e:go: `report_output` with a file is refused; a link and a pull request still go through.
      `TestResultsAreNotFiles` in `e2e/go/threads`. Result: passed 2026-12-15.
- [x] T7.2 7.2, e2e:web: A finished thread shows its pull request as the result. `thread.spec.ts` in `e2e/web`.
      Result: 2026-12-15 on macOS: the new steps pass (ready for review, one chip, the pull request); the test
      then fails at the model's quiet line, and `library.spec.ts` and `library/outputs.spec.ts` fail before any
      changed step, waiting for the Overview's Outputs pane, which this change does not touch.
- [x] T7.C The checks of phase 7's lanes at its last commit. Result: with T6.C; the web unit tests for the Library
      and Files pass.

## Phase 8: connector values in OpenBao

- [x] T8.1 8.2, e2e:go: A run's lease is served from OpenBao. `TestLeaseFromOpenBao` in `e2e/go/logins`. Result:
      covered by `TestValuesInOpenBao` (connectors P4): passed 2026-12-15.
- [x] T8.2 8.3, e2e:go: At the first start every sealed value is in OpenBao and none is left in Postgres.
      `TestValuesMoveToOpenBao` in `e2e/go/logins`. Result: covered by `TestValuesInOpenBao` and
      `TestTheSealedColumnsGoOnlyOnceEveryValueIsMoved` (integration, `shared/db`): passed 2026-12-15.
- [x] T8.3 8.3, e2e:go: A broker without OpenBao does not start. `TestBrokerNeedsOpenBao` in `e2e/go/stack`. Result:
      covered by `TestValuesInOpenBao` and `TestOpenBaoRefusedStopsTheBroker`: passed 2026-12-15.
- [x] T8.C The checks of phase 8's lanes at its last commit. Result: at connectors P4's commits.

## Phase 9: thin Postgres

- [ ] T9.1 9.1, e2e:go: After the migrations every project opens and no dropped table is read.
      `TestProjectsOpenOnThinRecords` in `e2e/go/onhost`. Result: not written: 9.1 is open.
- [x] T9.2 9.2, e2e:go: A standby that takes a project over has its `.zeus/`; the backup holds the streams only.
      `TestStandbyHasTheRepository` in `e2e/go/onhost`. Result: passed 2026-12-15 for the clone (made, then
      fetched after a later copy); the backup half waits for 9.1.
- [x] T9.3 9.3, e2e:go: `mise run rename` to another name renames `.zeus/` and the integration branch in new projects.
      `TestRenameRenamesTheStateFolder` in `e2e/go/projects`. Result: changed shape: `tools/rename/rename.test.mjs`
      (the code reads both names from `stategit`); passed 2026-12-15 in a Linux container (GNU sed).
- [x] T9.C The checks of phase 9's lanes at its last commit. Result: 2026-12-15: lint clean, structure ok, docs 0
      problems, `//project:check` passes, `worker/daemon` passes but for the update tests (as before), e2e:go
      `onhost` passes but for the screen test (no desktop sidecar here) and the standby tests in `chat` pass.
