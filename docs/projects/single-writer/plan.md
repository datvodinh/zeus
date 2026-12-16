# Workers propose, one writer commits: plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). The owner approved the design and D1 to D4 on 2026-12-16 and asked for it
built and fully tested; no screen changes, so there is no prototype: every decision the person makes is an Inbox
card the apps already draw from its action, detail and reason.

## Constraints

- No `proto/` change. A new kind of card is a new `Approval.action` string, which every app shows as it is.
- An old daemon keeps working against the new broker: a commit with no base is not checked, and a run's file
  upload keeps its answer's shape (a proposal answers the version the run had).
- The project side runs on the coordinator's computer, so phase 1 reaches a project when that computer's daemon
  updates. The broker updates first: it is what checks a base.
- Writes to a held file wait for the person; every other file keeps committing.
- A hold's card waits 7 days, then the change is put back, as any unanswered card is a no.
- New code goes in new files; no file over 500 lines (`docs/engineering/structure.md`).

## Phases

| # | Phase | Lanes | Done when |
| --- | --- | --- | --- |
| 1 | Proposals and one writer: bases on every commit, outside commits held, no read-back, memory and file proposals as rows, merges carry code only, schedules by tier | shared, broker, project, daemon, e2e | T1.1 to T1.10 pass; `mise run //shared:check //broker:check //project:check //worker/daemon:check` pass |
| 2 | Workers lose write keys: read tokens, the broker's push gate for a run's own branch, writes only from the project's computer, a repository bound to one project everywhere | broker, project, daemon, e2e | T2.1 to T2.3 pass |
| 3 | Bucket staging: a run's key writes its staging folder only; the writer promotes an accepted file | broker, project, daemon, e2e | T3.1 passes |

## Order

Phase 1 first: it is what makes a proposal the only way in, and what phases 2 and 3 route the last roads into.
Phase 2 closes the git roads (pushes, tokens, the fence). Phase 3 closes the bucket road.

## Test design

One row a behavior. Each phase also runs the checks of its lanes and the e2e tests of the features it touches.

| # | Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- | --- |
| T1.1 | 1.3 | A change made from an older version of a file is refused as stale by the broker, and the writer never commits over a version it has not seen | `TestWriterNeverOverwrites` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestWriterNeverOverwrites` |
| T1.2 | 1.3, 1.4 | A commit on the integration branch the writer did not make is held: the next brief does not have it and the Inbox has a card; Keep brings it into the brief; Put back restores the writer's version | `TestAnInstructionsEditOnTheBranchCountsOnceKept`, `TestAnInstructionsEditOnTheBranchThatIsDeniedIsPutBack` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run 'TestAnInstructionsEditOnTheBranch'` |
| T1.3 | 1.3 | A project from before takes the branch's `.zeus/` as it is, once, with no card, and its instructions are written out | `TestInstructionsFromBeforeAreKept` in `e2e/go/projects`; `TestTheWriterTakesTheBranchAsItIsOnce` in `project/state` | e2e:go, integration | `cd e2e/go && go test ./projects -run TestInstructionsFromBeforeAreKept` |
| T1.4 | 1.5, 1.4 | A worker's proposed memory is a row with no branch or pull request; accept writes its file through the writer, reject leaves nothing; a memory file added on the branch is memory once kept | `TestProposedMemoryWaitsForTheCoordinator`, `TestAMemoryFileAddedOnTheBranchIsMemoryOnceKept` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run 'TestProposedMemoryWaitsForTheCoordinator\|TestAMemoryFileAddedOnTheBranchIsMemoryOnceKept'` |
| T1.5 | 1.6, 1.4 | A file a run changes in its synced folder is a proposal: Files and other threads see it once the coordinator accepts it; a proposal whose base moved is stale, never written; a change on the branch is read once kept | `TestProjectFiles`, `TestTextFilesAreKeptInGit`, `TestFileRequestsReadTheRepository` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run 'TestProjectFiles\|TestTextFilesAreKeptInGit\|TestFileRequestsReadTheRepository'` |
| T1.6 | 1.6 | `file_propose` from a run's worktree proposes the file with the version its branch started from, is refused once the project's file moved on, and accepted, it is on the integration branch | `TestFileProposeFromTheWorktree`, `TestFilesAreInTheWorktree` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run 'TestFileProposeFromTheWorktree\|TestFilesAreInTheWorktree'` |
| T1.7 | 1.7 | The coordinator's merge of a pull request that touches `.zeus/` is refused, and `pull_request_files` lists what a pull request changes | `TestMergeRefusesStateFiles` in `e2e/go/forge`; `TestACoordinatorMergeOfAPolicyChangeIsRefused` in `e2e/go/inbox` | e2e:go | `cd e2e/go && go test ./forge -run TestMergeRefusesStateFiles` |
| T1.8 | 1.8, 1.4 | The coordinator's script schedule waits for the person and runs once allowed, and one naming a connection waits too until allowed or saved; an app's schedule is active at once; a schedule file changed on the branch is held | `TestTheCoordinatorsScriptScheduleWaitsForYou`, `TestScheduleFollowsItsFileOnceKept` in `e2e/go/schedules`; `TestAScheduleNamesItsConnectors` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./schedules ./connections -run 'TestTheCoordinatorsScriptScheduleWaitsForYou\|TestScheduleFollowsItsFileOnceKept\|TestAScheduleNamesItsConnectors'` |
| T1.9 | 1.4, 1.7 | A change to `.zeus/policy.yaml` on the branch is held; Keep makes it the project's policy, Deny puts it back | `TestPolicyReadsItsFile`, `TestAKeptPolicyChangeIsThePolicy` in `e2e/go/inbox` | e2e:go | `cd e2e/go && go test ./inbox -run 'TestPolicyReadsItsFile\|TestAKeptPolicyChangeIsThePolicy'` |
| T1.10 | 1.11 | A computer back after its standby took the project over writes nothing to its branch before it sets the project aside; a text file it committed after the copy is the project's once kept from the Inbox; with nothing late there is no thread; a copy from the older schema still opens | `TestLateWorkBecomesAThread`, `TestNoLateWorkNoThread`, `TestLateWorkAfterARestore`, `TestTheStandbyTakesOverAcrossASchemaChange`, `TestAnOlderBackupIsRestored` in `e2e/go/chat`; `TestWhatWaitsForTheWritersCommitGoesWithTheProject` in `project/carry`; `TestAPausedLoopCommitsOnlyOnceResumed` in `project/state` | e2e:go, integration | `cd e2e/go && go test ./chat -run 'TestLateWork\|TestNoLateWork\|SchemaChange\|OlderBackup'` |
| T2.1 | 2.1, 2.2 | A run's token reads and cannot push; its own `thread/<id>` branch pushes through the broker's gate; any other ref is refused | `TestPushGateAllowsOwnBranch` in `e2e/go/forge` | e2e:go | `cd e2e/go && go test ./forge -run TestPushGateAllowsOwnBranch` |
| T2.2 | 2.3 | A write to a project's repository from a computer that does not hold the project is refused | `TestWritesOnlyFromTheProjectsComputer` in `e2e/go/onhost` | e2e:go | `cd e2e/go && go test ./onhost -run TestWritesOnlyFromTheProjectsComputer` |
| T2.3 | 2.4, 2.5 | A project in another workspace cannot take a repository a project has; a thread cannot name another project's repository | `TestRepositoryBelongsToOneProjectEverywhere` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestRepositoryBelongsToOneProjectEverywhere` |
| T3.1 | 3.1, 3.2 | A run writes only its staging folder; an accepted file is copied into the project's assets with its reference committed | `TestAssetsGoThroughStaging` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run TestAssetsGoThroughStaging` |

The writer's rule is also a property test: whatever order writes, outside commits and decisions come in, the
branch never holds a version of a `.zeus/` file that is neither one the writer made nor one a person kept
(`TestWriterNeverOverwritesProp` in `project/state`). So is the proposals' rule: an accepted proposal lands only
while its file has the content it was made from (`TestAProposalLandsOnlyOnWhatItWasMadeFromProp` in
`project/files`).

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | The broker checks a commit's bases and serves blobs | An old project side commits with no base, as before | A state commit on the trial project lands; `stale` in the broker's log only for a real conflict | The previous release |
| 2 | Each project side updates with its computer's daemon: bases, holds, proposals | Old worker daemons upload files as before and get proposals; old apps show the new cards as generic approvals | A memory proposal on the trial project is a row and no pull request; an edit on GitHub shows a card | The previous daemon; the new tables are ignored |
| 3 | Phase 2: read tokens and the push gate | An old daemon's push goes to GitHub with a read token and is refused: daemons update with the broker | A run's push to its branch lands through the gate | The previous release gives write tokens again |
| 4 | Phase 3: staging keys | An old daemon mounts the assets folder read only | A run's file reaches assets only after it is accepted | The previous release |
