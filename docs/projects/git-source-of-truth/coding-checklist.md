# Git as the source of truth: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed. Test items are in
[test-checklist.md](test-checklist.md).

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-06.
- [x] G.2 Every question D1 to D16 answered. 2026-12-06; D5 and D9 differ from the recommendation.
- [x] G.3 The split with web-navigation confirmed by the owner. 2026-12-06.
- [x] G.4 Prototype `prototype/index.html` approved by the owner (seven screens). 2026-12-06.
- [x] G.5 Plan approved. 2026-12-06.

## Phase 1: one repository a project

- [x] 1.0 The wire and record shape: [repository-contract.md](repository-contract.md). 2026-12-06.
- [x] 1.0a Spike S6, settled from GitHub's API: an App makes a repository in an organization only
      ([repository-contract.md](repository-contract.md#settled-before-the-build)). The code went to main before
      web-navigation phase 4 at the owner's word (2026-12-06), so phase 4 takes migration numbers after `00032`. 2026-12-06.
- [x] 1.1 `proto/`: `Project.repository`; `project.create` requires it; contract section 20 (v1.49). Tests: T1.1, T1.2.
      2026-12-06.
- [x] 1.2 Broker and project side: name a repository the GitHub App can reach, or have the App make one; refuse
      anything else, and refuse to make a project when the broker has no App (D9). Tests: T1.3, T1.4. 2026-12-06.
- [x] 1.3 Daemon: the project's clone in the state folder of the coordinator's computer; it follows the project
      when the coordinator's computer changes. Tests: T1.5. 2026-12-06.
- [ ] 1.4 A project with several repositories or none: the app asks you to choose or name one (D10). Tests: T1.6.
      Built: the broker side and the web app's banner. Left: the banner in the Apple apps.
- [ ] 1.5 New Project in the web app (tell the web-navigation session first), iPhone, iPad and Mac. Tests: T1.7, T1.8.
      Built: the web app, and the Apple code and its test. Left: build the Apple app and run T1.8 on a Mac with Xcode
      (the Mac this was written on has none).
- [x] 1.6 Docs: `overview.md`, `machines.md`, `apps.md`, `security.md`, the gaps row "One repository a project"
      (`threads.md` had nothing to change). Tests: none, docs or a spike. 2026-12-06.

## Phase 2: the integration branch

- [x] 2.1 Spike S5. Tests: none, docs or a spike. Settled without a run; see plan.md S5.
- [x] 2.2 The branch is made with the project (D2); threads start from it; `open_pull_request` targets it.
      Tests: none, docs or a spike.
- [x] 2.3 The coordinator's git: merge a pull request into the integration branch, resolve a conflict in a worktree
      of that branch only; policy rows for it. Tests: T2.1, T2.2. Changed by S5: a tool, and the thread resolves.
- [x] 2.4 `pr.merge` from an app stays the only way into the default branch; the refusal path for the coordinator.
      Tests: T2.3.
- [ ] 2.5 Apps: a pull request shows where it merges; the project shows what the integration branch is ahead by.
      Tests: T2.4. Web done (the coordinator's page); the Apple apps show where it merges, no integration group yet.
- [x] 2.6 Contract 21 and 3 rule 8; `coordinator.md`, `security.md`; the gaps row "The coordinator integrates".
      Tests: none, docs or a spike.

## Phase 3: the state writer

- [x] 3.1 Spike S1. Tests: none, docs or a spike. Settled without a run; see plan.md S1.
- [x] 3.2 The writer on the project side: scan, commit to the integration branch, push, retry when the host is away
      (D12, D13). Tests: T3.1, T3.2, T3.3.
- [x] 3.3 `.zeus/instructions.md` replaces `projects.instructions`; the run brief reads the file. Tests: T3.4.
- [x] 3.4 `.zeus/threads/<id>.md` written when a thread resolves. Tests: T3.5.
- [x] 3.5 The project shows unpushed state commits. Tests: T3.6. Web only; the Apple apps do not yet.
- [x] 3.6 Docs: `architecture.md` (storage), `machines.md` (records), the gaps row "Durable state in `.zeus/`".
      Tests: none, docs or a spike.

## Phase 4: memory as files

- [x] 4.1 Spike S2. Tests: none, docs or a spike. Settled without a run; see plan.md S2.
- [x] 4.2 The file format (D6) and the one-time export of `memory_entries`; workspace entries copied to projects.
      Tests: T4.1.
- [x] 4.3 The memory brief and `memory_search` read files (and the index, D11). `memory_write` and
      `memory_supersede` stay: the coordinator has no file tools. Tests: T4.2.
- [x] 4.4 Proposed memory becomes a pull request (D7); the coordinator's review merges or closes it. Tests: T4.3.
- [ ] 4.5 Apps' memory screens; contract 13; `coordinator.md` (project memory); the gaps row "Memory as files".
      Tests: T4.4. Docs and contract done; the screen moves to phase 6 (Files lists `.zeus/`).

## Phase 5: schedules and policy

- [x] 5.1 `.zeus/schedules/<name>.yaml` and the export; the scheduler reads files; `schedule_runs` stays a table.
      Tests: T5.1. 2026-12-15: the read-back loop follows the pace a computer learns from its mirror, and a file taken
      from git is not rewritten (`records/00053`, `schedules.rendered`), which raced a removal.
- [x] 5.2 `.zeus/policy.yaml` and the export of the policy and network settings. Tests: T5.2. 2026-12-15: the file
      holds the mode, Network and the saved rules that apply to the project (`policy.File`), rendered from Settings
      and rewritten when they change; the check reads the trusted version only (`records/00054`, `policy_files`), and any other is put
      back.
- [x] 5.3 A pull request that changes the policy file asks you before the coordinator may merge it (D8). Tests: T5.3.
      2026-12-15: a `policy_change` card a pull request and head; allowing wakes the coordinator, which merges.
- [x] 5.4 The schedule tools shrink to `schedule_run_now` and `schedule_runs`. Tests: none, docs or a spike.
      2026-12-15, changed: the coordinator has no file tools, so its `schedule_*` tools stay and write the files (as
      4.3 kept the memory tools); a thread changes a schedule by editing its file in a pull request.
- [x] 5.5 Apps' Schedules and Approvals settings write through the state writer; docs and gaps rows. Tests: T5.4.
      2026-12-15: no app change: every change from an app reaches the files on the project side (the schedule's mirror,
      the policy file rendered from Settings); `schedules.md`, `approvals.md`, `storage.md`, `workers.md`, gaps.

## Phase 6: project files

- [x] 6.1 Spike S3; the limit (D3) and the reference file (D4). Tests: none, docs or a spike.
      2026-12-15: rclone `nfsmount` mounts without root on macOS and uploads after its write-back delay; SeaweedFS
      4.56 serves an IAM API on its S3 port once started with `-s3.iam.readOnly=false`, turns a policy into its own
      actions (a bucket-wide action such as `GetBucketLocation` becomes reading the whole bucket, so the policy has
      none), loses a change made at the same time as another (the broker makes one at a time), and a key it makes
      can take minutes to work. The limit is the 5 MB rule of 2026-12-15; the reference file is
      `<path>.ref.yaml` (design, section 5).
- [x] 6.2 The project's S3 folder in the broker's bucket, objects not sealed (D5), and the request that lists it (the web's Assets tab builds on it).
      Tests: T6.1. 2026-12-15: `project/assets`, `asset.list`, per-worker keys (`broker/pkg/bucket`,
      `bucket.access_get`).
- [x] 6.3 `.zeus/files/` replaces the synced folder; the daemon's pull and push of the folder go; a run sees the
      files in its worktree. Tests: T6.2. 2026-12-15: changed shape: a run in a worktree on a worker that mounts
      the bucket gets `$PROJECT_ASSETS` and no synced folder; a run with no worktree or no mount keeps the folder
      (gaps.md), so the pull and push code stays for those.
- [x] 6.4 The one-time move of `project_files`: small ones committed, big ones uploaded with a reference file;
      kept versions and `.trash/` are not carried. Tests: T6.3. 2026-12-15: 50 files a pass with the files read-back;
      versions and `.trash/` from before stay until upkeep drops them.
- [x] 6.5 `files.list`, `files.search`, upload and raw keep their names and read the clone and the bucket;
      `file.versions`, `file.restore` and `conflict.resolve` go. Tests: T6.4. 2026-12-15: they stay on the wire for
      projects with no repository and are refused for one with a repository; the rows stay as the index.
- [ ] 6.6 Apps' Files on every platform; contract 13; `apps.md` (project files), `run-a-broker.md` (S3 is
      required), gaps rows. Tests: T6.5. 2026-12-15: in part: the web hides Versions and Undo in a project with a
      repository; `apps.md`, `run-a-broker.md`, `storage.md` and the gaps rows are current; S3 stays optional (a
      broker with none keeps binaries sealed). Left: the Apple apps (unbuilt here, D20) and contract 13.

## Phase 7: results as pull requests

- [x] 7.1 `report_output` refuses kind `file` (D16); the brief tells agents to open a pull request. Tests: T7.1.
      2026-12-15: the project side refuses any kind but `pr` and `link`, and a `project:` url; the daemon no longer
      copies a reported file into the project files. No wire change: `Output.file` stays for outputs from before.
- [x] 7.2 A thread's result in the apps is its pull request; `threads.md`; the gaps row "Results as pull requests".
      Tests: T7.2. 2026-12-15: the web already drew a pull request as its chip with its state; the Library's
      filters are All, PRs and Links. The Apple apps are unchanged (D20).

## Phase 8: connector values in OpenBao

- [x] 8.1 Spike S4. Starts after web-navigation phase 4 reports. Tests: none, docs or a spike. 2026-12-15: not
      needed (plan.md, S4).
- [x] 8.2 `vault` reads and writes the key-value store, one path a connector; `lease` is the only caller. Tests: T8.1.
- [x] 8.3 The one-way move of sealed values at the first start; the broker refuses to start without `-bao`.
      Tests: T8.2, T8.3.
      2026-12-14: 8.2 and 8.3 are built by connectors P4 (`ad13c5dc`): one KV mount with a prefix a workspace,
      the move as a migration step before the sealed columns are dropped ([connectors](../connectors/README.md)).
- [x] 8.4 `deploy/` stacks, `run-a-broker.md`, `security.md`; the gaps rows "Connectors" and "OpenBao is the
      secret store". Tests: none, docs or a spike. 2026-12-15: done by connectors P4: `compose.yaml` runs OpenBao,
      `run-a-broker.md` and `security.md` say it is required, "OpenBao is the secret store" is gone and
      "Connectors" names only what is left of that project.

## Phase 9: thin Postgres

- [ ] 9.1 Migrations that drop the emptied tables and columns. Tests: T9.1. 2026-12-15: open, for the owner. No
      table is emptied: D11 keeps `memory_entries` as the index of the memory files, phase 5 keeps the schedule rows
      as the scheduler's mirror and `policy_files` as the trusted policy, phase 6 keeps `project_files` as the index,
      and a project from before with no repository runs on all of them. The sealed columns went with connectors P4.
      Dropping the rest means the apps and the coordinator's tools read git with no index, and those projects
      moved to a repository: a change of D11 and of phases 4 to 6.
- [x] 9.2 The standby keeps a clone; the sealed backup covers the live streams only. Tests: T9.2. 2026-12-15: in
      part: each copy a standby keeps clones or fetches the project's repository, with the project's credential,
      which the forge now gives the standby too. The copy and the backup still cover the whole records database,
      which keeps the index tables (9.1).
- [x] 9.3 `tools/rename` renames `.zeus/` and the integration branch. Tests: T9.3. 2026-12-15: it rewrote the two
      constants already; it now also rewrites both names in briefs, tool descriptions and docs, leaving audits and
      finished projects as written.
- [ ] 9.4 The two changed lines of [the broker as a control plane](../../product/infrastructure/README.md#the-broker-is-a-control-plane); the gaps section for this design is empty. Tests: none, docs or a spike.
      2026-12-15: the two lines say what is built (state in `.zeus/` and the bucket, the records keep an index of
      it, the standby keeps the clone). The gaps section is not empty: its rows name what 9.1, D20 and the
      connectors project leave open.

## Finish

- [x] F.1 Current-state pages updated in each phase's pull request.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap. 2026-12-15: 9.1 (owner), the Apple parts
      (D20), T6.5, and the deployment checklist, which was not run.
- [ ] F.3 Moved to `finished/`, row added.
