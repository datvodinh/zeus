# Git as the source of truth plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). The owner approved the spec and this plan on 2026-12-06 with every question
answered; the [prototype](prototype/index.html) of the changed screens waits for approval, and no app code is
written before it.

## Constraints

- A contract change is one pull request: `proto/` or the interaction contract, `mise run gen`, the broker, the daemon and every
  app (root `AGENTS.md`).
- Tests are end-to-end only. Each phase ships with the `e2e/go` test that drives it, and with `e2e/web` or
  `e2e/apple` tests where a screen changes.
- The conversation never leaves your machines. Only `.zeus/` and the project's work reach the git host.
- The secret scanner runs on every commit the system makes to `.zeus/`.
- Only `lease` imports `vault`; the coordinator's new git reaches the integration branch and nothing else.
- Each phase leaves the system working for a project that has not moved yet. A project moves one kind of state at a
  time, and the tables a phase empties stay readable for one release before phase 9 drops them.
- The state lives on the coordinator's computer, so each phase needs the daemon that knows it. The broker refuses
  to move a project whose computer runs an older daemon.
- New code goes in new files in the target layout; no file over 500 lines (`docs/engineering/structure.md`).
- [web-navigation](../web-navigation/plan.md) owns every `apps/client` screen and, in its phase 4, the connector's
  wire shape. Its session is editing the credentials, logins, lease and gateway code now: phases here that touch
  those (8) start only after it reports. Tell that session before editing the New Project sheet (phase 1).

## Spikes

Run on a throwaway branch before the phase that rests on them. S1, S2 and S5 were settled without a run (below); the others have not been run.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | A state commit and push from the coordinator's computer takes under one second, so a memory write can wait for the commit | The median is over one second against GitHub, or a push blocks a wake | Not run, 2026-12-06 | Not needed: no write waits for its commit. A write is a records row at once and the writer commits it after, so a slow or absent GitHub delays the push, never the write or a wake | The writer commits through the GitHub App's API from the project side (README, design item 3), not from the clone |
| S2 | One file a memory entry keeps merges clean when threads and the coordinator write at once | More than one merge in twenty needs a hand resolution in a run of 200 mixed writes | Not run, 2026-12-06 | Not needed: the coordinator never merges a memory file. The project side commits each entry's file through the App with a fast-forward ref move and retries on a moved branch; a thread's proposal is its own file on its own branch, so two writes never touch one file | None |
| S3 | With a 1 MiB limit a year of a busy project's files keeps the clone under 500 MB | The clone of a replayed project folder passes 500 MB | | | |
| S4 | OpenBao's key-value store answers a lease in under 50 ms more than the sealed column | The added time is over 50 ms at the median | Not run, 2026-12-15 | Not needed: connectors P4 built the store before this phase and dropped the sealed column, so there is nothing left to compare against | None |
| S5 | A coordinator harness can resolve a merge conflict with git on one branch only, inside the policy | It needs shell or file tools outside the integration branch's worktree | Not run, 2026-12-06: read from the code at 824a3a6a | Disproved by design: the coordinator's host runs with its own tools off (`coordinator.md`), and no harness offers git without a shell, which is exactly what it would need | The coordinator merges with a tool (`merge_pull_request`, integration branch only); a conflict goes back to the thread that opened the pull request, which merges the integration branch into its branch and pushes. 2.3's "worktree of that branch only" is dropped |
| S6 | A GitHub App can make a repository in a personal account | GitHub refuses it with an installation token | | | |

## Phases

| # | Phase | Lanes | Done when |
| --- | --- | --- | --- |
| 1 | One repository a project. `Project.repository` replaces the list; New Project names one or makes one; the coordinator's computer keeps the project's clone | proto, broker, daemon, web, Apple | A new project cannot be made without a repository; its clone exists on its computer; an old project still runs |
| 2 | The integration branch. Threads branch from it and open pull requests against it; the coordinator merges and resolves conflicts there; only an app merges into the default branch | proto, broker, daemon, web, Apple | A thread's pull request is merged into the integration branch by the coordinator with no approval, and a merge into the default branch from the coordinator is refused |
| 3 | The state writer and its first files: `.zeus/instructions.md` and `.zeus/threads/<id>.md` | broker, daemon, web, Apple | Editing a project's instructions in an app makes a commit on the integration branch that reaches the git host; a commit that holds a secret is refused |
| 4 | Memory as files. Entries are exported once; workspace entries are copied into each project that saw them; the memory tools shrink to what files cannot do | proto, broker, daemon, web, Apple | A memory written by a thread is a file in its pull request; the apps' memory screens show the files; no workspace entry is left |
| 5 | Schedules and policy as YAML. The scheduler and the policy check read the files; a change to the policy file asks you (D8) | broker, daemon, web, Apple | A schedule edited in the repository runs at its new time; a pull request that touches `.zeus/policy.yaml` waits in the Inbox |
| 6 | Project files in the repository and the S3 folder. `.zeus/files/`, reference files for big ones, the project's folder in the bucket; the synced folder, its versions, `.trash/` and conflict copies go | proto, broker, daemon, web, Apple | An upload over the limit is an S3 object and a reference file; one under it is a file in git; the apps' Files list the same tree |
| 7 | Results as pull requests. `report_output` loses its `file` kind; a thread's result is its pull request | proto, broker, daemon, web, Apple | A thread that finishes shows its pull request as the result, and `report_output` with a file is refused |
| 8 | Connector values in OpenBao. Moved to [connectors](../connectors/plan.md) P4 on 2026-12-07 (its D11) | broker, deploy | A lease is served from OpenBao; a broker started without `-bao` refuses to start; no sealed value is left in Postgres |
| 9 | Thin Postgres. Drop the emptied tables; the standby gets the clone and the backup covers the streams only; `tools/rename` renames `.zeus/` | broker, daemon, tools | The records database has no memory, schedule, policy or file table; a standby that takes a project over has its `.zeus/` |

## Order

1 and 2 come first: nothing can be stored in a repository the project does not own, on a branch the coordinator
cannot write. 3 builds the writer every later phase uses, on the two kinds of state with the least behavior. 4 to 6
are independent of each other once 3 is in; they are ordered from the smallest move to the largest. 7 needs 2 only.
8 waits for web-navigation phase 4 and can run beside 4 to 7. 9 is last.

## Test design

One row a behavior, refusals included. Names are fixed here and each test is written with its task, before the code.
Run state is in [test-checklist.md](test-checklist.md). Each phase also runs the checks of its lanes
(`mise run //services:check`, `mise run check` for a contract change).

| # | Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- | --- |
| T1.1 | 1.1 | Making a project without a repository is refused (`repository_required`) | `TestProjectNeedsARepository` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestProjectNeedsARepository` |
| T1.2 | 1.1 | A project made with a repository says it in `Project.repository`, and old apps still see it in `repos` | `TestProjectHasOneRepository` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestProjectHasOneRepository` |
| T1.3 | 1.2 | On a broker with no GitHub App, or for a repository the App cannot reach or push to, making a project is refused | `TestProjectNeedsTheApp` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestProjectNeedsTheApp` |
| T1.4 | 1.2 | A second project on the same repository is refused (`repository_taken`); the App makes a new private repository when asked | `TestRepositoryBelongsToOneProject` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestRepositoryBelongsToOneProject` |
| T1.5 | 1.3 | A new project's clone is on its coordinator's computer and follows it to another | `TestCloneFollowsTheCoordinator` in `e2e/go/onhost` | e2e:go | `cd e2e/go && go test ./onhost -run TestCloneFollowsTheCoordinator` |
| T1.6 | 1.4 | A project from before with several repositories or none still runs threads, and takes one repository once | `TestOldProjectChoosesARepository` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestOldProjectChoosesARepository` |
| T1.7 | 1.5 | New Project lists the App's repositories, marks taken ones, and cannot be made without one | `projects/new.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e new.spec.ts` |
| T1.8 | 1.5 | The same on iPhone | `NewProjectTests` in `e2e/apple` | e2e:apple | `mise run //e2e/apple:test` |
| T2.1 | 2.3 | The coordinator merges a thread's pull request into the integration branch without asking | `TestCoordinatorMergesIntoIntegration` in `e2e/go/forge` | e2e:go | `cd e2e/go && go test ./forge -run TestCoordinatorMergesIntoIntegration` |
| T2.2 | 2.3 | Two threads change the same file: the coordinator resolves it and both changes are on the branch | `TestCoordinatorResolvesAConflict` in `e2e/go/forge` | e2e:go | `cd e2e/go && go test ./forge -run TestCoordinatorResolvesAConflict` |
| T2.3 | 2.4 | The coordinator cannot merge into the default branch, and cannot use git outside the integration branch | `TestDefaultBranchIsYours` in `e2e/go/forge` | e2e:go | `cd e2e/go && go test ./forge -run TestDefaultBranchIsYours` |
| T2.4 | 2.5 | A pull request says where it merges; the project shows what the integration branch is ahead by, and you merge it | `git/integration.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e integration.spec.ts` |
| T3.1 | 3.2 | A state change is a commit on the integration branch that reaches the git host | `TestStateIsCommittedAndPushed` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestStateIsCommittedAndPushed` |
| T3.2 | 3.2 | A state change that holds a secret is refused and nothing is committed | `TestStateCommitRefusesASecret` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestStateCommitRefusesASecret` |
| T3.3 | 3.2 | With the git host away the change is kept, counted as unpushed, and pushed when it is back | `TestStateWaitsForTheHost` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestStateWaitsForTheHost` |
| T3.4 | 3.3 | Instructions edited in the repository are in the next run's brief | `TestBriefReadsInstructionsFile` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestBriefReadsInstructionsFile` |
| T3.5 | 3.4 | A resolved thread leaves `.zeus/threads/<id>.md` | `TestResolvedThreadLeavesASummary` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestResolvedThreadLeavesASummary` |
| T3.6 | 3.5 | The project page shows state commits not pushed yet | `projects/state.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e state.spec.ts` |
| T4.1 | 4.2 | After the move every entry is a file, and a workspace entry is in each project that saw it | `TestMemoryMovesToFiles` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestMemoryMovesToFiles` |
| T4.2 | 4.3 | A memory file a thread adds is in the next run's brief and is found by search | `TestBriefReadsMemoryFiles` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestBriefReadsMemoryFiles` |
| T4.3 | 4.4 | Proposed memory is a pull request with an Inbox card; Keep merges it, Discard closes it | `TestProposedMemoryIsAPullRequest` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestProposedMemoryIsAPullRequest` |
| T4.4 | 4.5 | The memory screen lists the files and edits one through a commit | `memory.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e memory.spec.ts` |
| T5.1 | 5.1 | A schedule changed in the repository runs at its new time; its runs are still listed | `TestScheduleFollowsItsFile` in `e2e/go/schedules` | e2e:go | `cd e2e/go && go test ./schedules -run TestScheduleFollowsItsFile` |
| T5.2 | 5.2 | A rule in `.zeus/policy.yaml` decides a run's tool call as the row did | `TestPolicyReadsItsFile` in `e2e/go/inbox` | e2e:go | `cd e2e/go && go test ./inbox -run TestPolicyReadsItsFile` |
| T5.3 | 5.3 | A pull request that changes the policy file waits for you; the coordinator's merge of it is refused until you allow | `TestPolicyChangeAsksYou` in `e2e/go/inbox` | e2e:go | `cd e2e/go && go test ./inbox -run TestPolicyChangeAsksYou` |
| T5.4 | 5.5 | Editing a schedule in the app makes a commit | `schedules.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e schedules.spec.ts` |
| T6.1 | 6.2 | The project's bucket folder lists its objects, for Assets | `TestProjectBucketFolder` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run TestProjectBucketFolder` |
| T6.2 | 6.3 | A file a thread writes under `.zeus/files/` is in its pull request, with no synced folder | `TestFilesAreInTheWorktree` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run TestFilesAreInTheWorktree` |
| T6.3 | 6.4 | A big upload is an S3 object and a reference file; a small one is in git; the move carries both kinds | `TestBigFilesGoToTheBucket` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run TestBigFilesGoToTheBucket` |
| T6.4 | 6.5 | `files.list`, search, upload and raw answer from the repository and the bucket; versions and restore are refused | `TestFileRequestsReadTheRepository` in `e2e/go/files` | e2e:go | `cd e2e/go && go test ./files -run TestFileRequestsReadTheRepository` |
| T6.5 | 6.6 | Files lists the tree and opens a big file from the bucket | `files.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e files.spec.ts` |
| T7.1 | 7.1 | `report_output` with a file is refused; a link and a pull request still go through | `TestResultsAreNotFiles` in `e2e/go/threads` | e2e:go | `cd e2e/go && go test ./threads -run TestResultsAreNotFiles` |
| T7.2 | 7.2 | A finished thread shows its pull request as the result | `thread.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e thread.spec.ts` |
| T8.1 | 8.2 | A run's lease is served from OpenBao | `TestLeaseFromOpenBao` in `e2e/go/logins` | e2e:go | `cd e2e/go && go test ./logins -run TestLeaseFromOpenBao` |
| T8.2 | 8.3 | At the first start every sealed value is in OpenBao and none is left in Postgres | `TestValuesMoveToOpenBao` in `e2e/go/logins` | e2e:go | `cd e2e/go && go test ./logins -run TestValuesMoveToOpenBao` |
| T8.3 | 8.3 | A broker without OpenBao does not start | `TestBrokerNeedsOpenBao` in `e2e/go/stack` | e2e:go | `cd e2e/go && go test ./stack -run TestBrokerNeedsOpenBao` |
| T9.1 | 9.1 | After the migrations every project opens and no dropped table is read | `TestProjectsOpenOnThinRecords` in `e2e/go/onhost` | e2e:go | `cd e2e/go && go test ./onhost -run TestProjectsOpenOnThinRecords` |
| T9.2 | 9.2 | A standby that takes a project over has its `.zeus/`; the backup holds the streams only | `TestStandbyHasTheRepository` in `e2e/go/onhost` | e2e:go | `cd e2e/go && go test ./onhost -run TestStandbyHasTheRepository` |
| T9.3 | 9.3 | `mise run rename` to another name renames `.zeus/` and the integration branch in new projects | `TestRenameRenamesTheStateFolder` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test ./projects -run TestRenameRenamesTheStateFolder` |

## Release plan

One row a phase. Every phase releases the broker and the daemon together; the daemon updates itself.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | Projects name one repository | An old app can open projects but not make one; an old daemon runs threads as before | A new project's clone exists on its computer | The previous broker; `repository` is ignored |
| 2 | The integration branch | An old daemon's coordinator does not merge: pull requests wait | A test project's pull request is merged by the coordinator | The previous version; open pull requests stay open |
| 3 to 6 | One kind of state moves, a project at a time | The broker does not move a project whose computer runs an older daemon. An old app sees the moved state read-only | The exported files match the rows (count and content hash) before the rows stop being written | Before phase 9 the rows are still there: the project is switched back to them and the commits stay in git |
| 7 | `report_output` refuses files | An old daemon still accepts them for its runs | No new file output on a moved project | The previous version |
| 8 | Values in OpenBao | No daemon or app change | Every connector opens through a lease after the move | None once values are moved: restore Postgres from the backup taken before the step |
| 9 | Tables dropped | None | The records database has none of the dropped tables and every project opens | Restore the backup taken before the step |
