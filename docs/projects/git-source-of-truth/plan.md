# Git as the source of truth plan

Spec: [README.md](README.md). This page also holds the checklists. The owner approved the spec and this plan on
2026-12-06 with every question answered.

## Constraints

- A contract change is one pull request: `proto/` or `contract/`, `mise run gen`, the broker, the daemon and every
  app (root `CLAUDE.md`).
- Tests are end-to-end only. Each phase ships with the `e2e/go` test that drives it, and with `e2e/web` or
  `e2e/apple` tests where a screen changes.
- The conversation never leaves your machines (ADR 0007). Only `.zeus/` and the project's work reach the git host.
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

Run on a throwaway branch before the phase that rests on them. None has been run.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | A state commit and push from the coordinator's computer takes under one second, so a memory write can wait for the commit | The median is over one second against GitHub, or a push blocks a wake | | | |
| S2 | One file a memory entry keeps merges clean when threads and the coordinator write at once | More than one merge in twenty needs a hand resolution in a run of 200 mixed writes | | | |
| S3 | With a 1 MiB limit a year of a busy project's files keeps the clone under 500 MB | The clone of a replayed project folder passes 500 MB | | | |
| S4 | OpenBao's key-value store answers a lease in under 50 ms more than the sealed column | The added time is over 50 ms at the median | | | |
| S5 | A coordinator harness can resolve a merge conflict with git on one branch only, inside the policy | It needs shell or file tools outside the integration branch's worktree | | | |
| S6 | A GitHub App can make a repository in a personal account | GitHub refuses it with an installation token | | | |

## Phases

| # | Phase | Done when |
| --- | --- | --- |
| 1 | One repository a project. `Project.repository` replaces the list; New Project names one or makes one; the coordinator's computer keeps the project's clone | A new project cannot be made without a repository; its clone exists on its computer; an old project still runs |
| 2 | The integration branch. Threads branch from it and open pull requests against it; the coordinator merges and resolves conflicts there; only an app merges into the default branch | A thread's pull request is merged into the integration branch by the coordinator with no approval, and a merge into the default branch from the coordinator is refused |
| 3 | The state writer and its first files: `.zeus/instructions.md` and `.zeus/threads/<id>.md` | Editing a project's instructions in an app makes a commit on the integration branch that reaches the git host; a commit that holds a secret is refused |
| 4 | Memory as files. Entries are exported once; workspace entries are copied into each project that saw them; the memory tools shrink to what files cannot do | A memory written by a thread is a file in its pull request; the apps' memory screens show the files; no workspace entry is left |
| 5 | Schedules and policy as YAML. The scheduler and the policy check read the files; a change to the policy file asks you (D8) | A schedule edited in the repository runs at its new time; a pull request that touches `.zeus/policy.yaml` waits in the Inbox |
| 6 | Project files in the repository and the S3 folder. `.zeus/files/`, reference files for big ones, the project's folder in the bucket; the synced folder, its versions, `.trash/` and conflict copies go | An upload over the limit is an S3 object and a reference file; one under it is a file in git; the apps' Files list the same tree |
| 7 | Results as pull requests. `report_output` loses its `file` kind; a thread's result is its pull request | A thread that finishes shows its pull request as the result, and `report_output` with a file is refused |
| 8 | Connector values in OpenBao. Behind web-navigation's connector shape, values move out of `credentials.value_sealed`; a broker needs OpenBao | A lease is served from OpenBao; a broker started without `-bao` refuses to start; no sealed value is left in Postgres |
| 9 | Thin Postgres. Drop the emptied tables; the standby gets the clone and the backup covers the streams only; `tools/rename` renames `.zeus/` | The records database has no memory, schedule, policy or file table; a standby that takes a project over has its `.zeus/` |

## Order

1 and 2 come first: nothing can be stored in a repository the project does not own, on a branch the coordinator
cannot write. 3 builds the writer every later phase uses, on the two kinds of state with the least behavior. 4 to 6
are independent of each other once 3 is in; they are ordered from the smallest move to the largest. 7 needs 2 only.
8 waits for web-navigation phase 4 and can run beside 4 to 7. 9 is last.

## Tasks

Tick each with its date and a note in the same commit as the work.

### Gates

- [x] G.1 Spec approved by the owner. 2026-12-06.
- [x] G.2 Every question D1 to D16 answered. 2026-12-06; D5 and D9 differ from the recommendation.
- [x] G.3 The split with web-navigation confirmed by the owner. 2026-12-06.
- [x] G.4 Plan approved. 2026-12-06.

### Phase 1: one repository a project

- [x] 1.0 The wire and record shape: [repository-contract.md](repository-contract.md). 2026-12-06.
- [ ] 1.0a Spike S6; the code starts from the commit that lands web-navigation phase 4.
- [ ] 1.1 `proto/`: `Project.repository`; `project.create` requires it; contract section 20.
- [ ] 1.2 Broker and project side: name a repository the GitHub App can reach, or have the App make one; refuse
      anything else, and refuse to make a project when the broker has no App (D9).
- [ ] 1.3 Daemon: the project's clone in the state folder of the coordinator's computer; it follows the project
      when the coordinator's computer changes.
- [ ] 1.4 A project with several repositories or none: the app asks you to choose or name one (D10).
- [ ] 1.5 New Project in the web app (tell the web-navigation session first), iPhone, iPad and Mac.
- [ ] 1.6 Docs: `overview.md`, `threads.md`, `machines.md`, the gaps row "One repository a project".

### Phase 2: the integration branch

- [ ] 2.1 Spike S5.
- [ ] 2.2 The branch is made with the project (D2); threads start from it; `open_pull_request` targets it.
- [ ] 2.3 The coordinator's git: merge a pull request into the integration branch, resolve a conflict in a worktree
      of that branch only; policy rows for it.
- [ ] 2.4 `pr.merge` from an app stays the only way into the default branch; the refusal path for the coordinator.
- [ ] 2.5 Apps: a pull request shows where it merges; the project shows what the integration branch is ahead by.
- [ ] 2.6 Contract 21 and 3 rule 8; `coordinator.md`, `security.md`; the gaps row "The coordinator integrates".

### Phase 3: the state writer

- [ ] 3.1 Spike S1.
- [ ] 3.2 The writer on the project side: scan, commit to the integration branch, push, retry when the host is away
      (D12, D13).
- [ ] 3.3 `.zeus/instructions.md` replaces `projects.instructions`; the run brief reads the file.
- [ ] 3.4 `.zeus/threads/<id>.md` written when a thread resolves.
- [ ] 3.5 The project shows unpushed state commits.
- [ ] 3.6 Docs: `architecture.md` (storage), `machines.md` (records), the gaps row "Durable state in `.zeus/`".

### Phase 4: memory as files

- [ ] 4.1 Spike S2.
- [ ] 4.2 The file format (D6) and the one-time export of `memory_entries`; workspace entries copied to projects.
- [ ] 4.3 The memory brief and `memory_search` read files (and the index, D11); `memory_write` and
      `memory_supersede` go, since an agent edits files.
- [ ] 4.4 Proposed memory becomes a pull request (D7); the Inbox card follows.
- [ ] 4.5 Apps' memory screens; contract 13; `coordinator.md` (project memory); the gaps row "Memory as files".

### Phase 5: schedules and policy

- [ ] 5.1 `.zeus/schedules/<name>.yaml` and the export; the scheduler reads files; `schedule_runs` stays a table.
- [ ] 5.2 `.zeus/policy.yaml` and the export of the policy and network settings.
- [ ] 5.3 A pull request that changes the policy file asks you before the coordinator may merge it (D8).
- [ ] 5.4 The schedule tools shrink to `schedule_run_now` and `schedule_runs`.
- [ ] 5.5 Apps' Schedules and Approvals settings write through the state writer; docs and gaps rows.

### Phase 6: project files

- [ ] 6.1 Spike S3; the limit (D3) and the reference file (D4).
- [ ] 6.2 The project's S3 folder in the broker's bucket, objects not sealed (D5), and the request that lists it (the web's Assets tab builds on it).
- [ ] 6.3 `.zeus/files/` replaces the synced folder; the daemon's pull and push of the folder go; a run sees the
      files in its worktree.
- [ ] 6.4 The one-time move of `project_files`: small ones committed, big ones uploaded with a reference file;
      kept versions and `.trash/` are not carried.
- [ ] 6.5 `files.list`, `files.search`, upload and raw keep their names and read the clone and the bucket;
      `file.versions`, `file.restore` and `conflict.resolve` go.
- [ ] 6.6 Apps' Files on every platform; contract 13; `apps.md` (project files), `run-a-broker.md` (S3 is
      required), gaps rows.

### Phase 7: results as pull requests

- [ ] 7.1 `report_output` refuses kind `file` (D16); the brief tells agents to open a pull request.
- [ ] 7.2 A thread's result in the apps is its pull request; `threads.md`; the gaps row "Results as pull requests".

### Phase 8: connector values in OpenBao

- [ ] 8.1 Spike S4. Starts after web-navigation phase 4 reports.
- [ ] 8.2 `vault` reads and writes the key-value store, one path a connector; `lease` is the only caller.
- [ ] 8.3 The one-way move of sealed values at the first start; the broker refuses to start without `-bao`.
- [ ] 8.4 `deploy/` stacks, `run-a-broker.md`, `security.md`; the gaps rows "Connectors" and "OpenBao is the
      secret store".

### Phase 9: thin Postgres

- [ ] 9.1 Migrations that drop the emptied tables and columns.
- [ ] 9.2 The standby keeps a clone; the sealed backup covers the live streams only.
- [ ] 9.3 `tools/rename` renames `.zeus/` and the integration branch.
- [ ] 9.4 ADR 0007's two changed lines; the gaps section for ADR 0009 is empty.

### Finish

- [ ] F.1 Current-state pages updated in each phase's pull request.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.

## Test design

Test names are proposed. Each is written with its phase, before the code.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| 1.2 | Making a project on a broker with no GitHub App, or with a repository the App cannot reach, is refused | `TestProjectNeedsTheApp` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestProjectNeedsTheApp` |
| 1.1 | Making a project without a repository is refused | `TestProjectNeedsARepository` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestProjectNeedsARepository` |
| 1.3 | A new project's clone is on its coordinator's computer and follows it to another | `TestCloneFollowsTheCoordinator` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestCloneFollows` |
| 1.5 | New Project asks for a repository | `projects/new.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e new.spec.ts` |
| 2.3 | The coordinator merges a thread's pull request into the integration branch without asking | `TestCoordinatorMergesIntoIntegration` in `e2e/go/forge` | e2e:go | `go test ./forge -run TestCoordinatorMerges` |
| 2.3 | Two threads change the same file: the coordinator resolves it and both changes are on the branch | `TestCoordinatorResolvesAConflict` in `e2e/go/forge` | e2e:go | `go test ./forge -run TestCoordinatorResolves` |
| 2.4 | The coordinator cannot merge into the default branch | `TestDefaultBranchIsYours` in `e2e/go/forge` | e2e:go | `go test ./forge -run TestDefaultBranchIsYours` |
| 3.2 | An instruction edit is a commit on the git host | `TestStateIsCommittedAndPushed` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestStateIsCommitted` |
| 3.2 | A state change that holds a secret is refused and nothing is committed | `TestStateCommitRefusesASecret` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestStateCommitRefuses` |
| 3.2 | With the git host away the change is kept and pushed when it is back | `TestStateWaitsForTheHost` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestStateWaits` |
| 4.2 | After the move every entry is a file and a workspace entry is in each project that saw it | `TestMemoryMovesToFiles` in `e2e/go/projects` | e2e:go | `go test ./projects -run TestMemoryMoves` |
| 4.3 | A memory file a thread adds is in the next run's brief | `TestBriefReadsMemoryFiles` in `e2e/go/threads` | e2e:go | `go test ./threads -run TestBriefReads` |
| 5.1 | A schedule changed in the repository runs at its new time | `TestScheduleFollowsItsFile` in `e2e/go/schedules` | e2e:go | `go test ./schedules -run TestScheduleFollows` |
| 5.3 | A pull request that changes the policy file waits for you | `TestPolicyChangeAsksYou` in `e2e/go/inbox` | e2e:go | `go test ./inbox -run TestPolicyChange` |
| 6.2, 6.4 | A big upload is an S3 object and a reference file; a small one is in git | `TestBigFilesGoToTheBucket` in `e2e/go/files` | e2e:go | `go test ./files -run TestBigFiles` |
| 6.5 | The apps' file list is the tree in the repository | `files.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e files.spec.ts` |
| 7.1 | `report_output` with a file is refused | `TestResultsAreNotFiles` in `e2e/go/threads` | e2e:go | `go test ./threads -run TestResultsAreNotFiles` |
| 8.2 | A run's lease is served from OpenBao | `TestLeaseFromOpenBao` in `e2e/go/logins` | e2e:go | `go test ./logins -run TestLeaseFromOpenBao` |
| 8.3 | A broker without OpenBao does not start | `TestBrokerNeedsOpenBao` in `e2e/go/stack` | e2e:go | `go test ./stack -run TestBrokerNeedsOpenBao` |
| 9.2 | A standby that takes a project over has its `.zeus/` | `TestStandbyHasTheRepository` in `e2e/go/onhost` | e2e:go | `go test ./onhost -run TestStandbyHas` |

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
