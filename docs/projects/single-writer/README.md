# Workers propose, one writer commits

> Status, 2026-12-17: In execution. The owner approved the design on 2026-12-16 with the four recommended answers
> (D1 to D4). Phase 1 (proposals and one writer), phase 2 (workers lose write keys) and phase 3 (bucket staging) are
> built, tested and released, 2026-12-16, as 1.5.0, 1.6.0 and 1.7.0. The trial broker runs 1.7.1 since 2026-12-17;
> its checks wait for a GitHub App and a bucket there, which it does not have.
> Scope: the project side, the broker, the daemon, `shared/seam`; no wire type change (the daemon listener's OpenAPI
> spec gains the push gate's two routes and the staged-file route); migrations in the records database.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The findings, the design and every decision |
| [plan.md](plan.md) | Constraints, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

The owner, 2026-12-15: the coordinator is the only one allowed to change a project's memory and shared files, and
workers only propose, so that workers writing at once cannot conflict. Today eight roads write `.zeus/` on the
integration branch, four of them with nobody reading the change, and whatever lands is in every brief within two
minutes. This project closes every road but one: a proposal that a rule, the coordinator or the person decides,
applied by one writer per project.

## Findings

Read from main at `a9f762d6` (1.4.1). The design page of 2026-12-15 has the same findings drawn.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | The writer commits whole files over the newest head, and the read-back skips a file with a write waiting, so a later write silently replaces an edit it never saw | `broker/pkg/github/contents.go` `Commit`; `project/memory/files.go` `reconcile` | A thread's memory merged through a pull request is gone the moment the coordinator writes the same file |
| H2 | Whatever lands on the integration branch is read back into the records every two minutes and before each brief | `project/memory/files.go` `reconcile`, `project/schedules/files.go` `readBack`, `project/files/git.go` `readBack`, `project/state/state.go` `Instructions` | No decision sits between the branch and every agent's brief; a schedule file can run a host script, resume a paused schedule, or delete one only the person may delete |
| H3 | Every run, editor, the coordinator's computer and the standby hold an installation token that writes the whole repository; only a push to the default branch asks | `project/forge/forge.go` `GitCredential`, `broker/pkg/github/github.go` `TokenFor`, `project/policy/policy.go` | Any run can push straight to `zeus/integration`, code and `.zeus/` alike |
| H4 | The coordinator merges a thread's pull request with no tool to read its files; the only file check is the policy file | `project/forge/integration.go` `CoordinatorMerge`, `project/forge/policy.go` | `.zeus/` edits in a pull request land unread |
| H5 | A run's synced folder is committed as it is, the last write winning, and the bucket mount writes any project's assets | `project/files/store.go` `putFile` (`base = -1`), `worker/daemon/runner/start.go`, `broker/pkg/bucket/iam.go` | Two threads writing one file: the later wins with no conflict copy |
| H6 | The broker runs any `github.repo.*` call for any computer, with no check of the project or the branch, and a repository is bound to one project only inside a workspace | `shared/seam/remote/server.go` `repo`, `project/projects` repository check | One project's computer can write another's repository |

## What stays

- `.zeus/` on `zeus/integration`, committed by the GitHub App's bot (git-source-of-truth D1, D2, D13); a change waits
  in the records while the git host is away (D12).
- The records rows are the index of `.zeus/`. They are now what the writer applied, never a copy of the branch, so
  git-source-of-truth 9.1 (dropping them) no longer applies.
- The coordinator merges threads' code into the integration branch without asking; only a person merges into the
  default branch.
- Rules, workspace memory and the project's instructions come only from the person, as now.

## Design

```mermaid
flowchart LR
  W[Worker run] -->|propose, with its base| P[(Proposals in the records)]
  C[Coordinator] -->|writes, decides| P
  Y[You, in the apps and the Inbox] -->|writes, decides| P
  P -->|accepted| R[Writer, one per project]
  R -->|commit only if each file is still its base| G[(zeus/integration .zeus/)]
  G -.->|a commit the writer did not make| H[Held for you in the Inbox]
  H -->|keep| R
  H -->|put back| R
```

1. **One writer.** The state writer on the project's computer is the only thing that commits `.zeus/`. It keeps the
   blob it last wrote or accepted at each path, and every change it commits names that blob as its base: the broker
   refuses the commit when the branch has anything else there (`stale`). Nothing is ever committed over a version
   the writer has not seen.
2. **No read-back.** Briefs, search, schedules, the policy and Files read the records, which hold what the writer
   applied. Git is never imported back.
3. **Outside commits are held.** Every two minutes the writer compares `.zeus/` at the head with what it wrote. A
   difference it did not make (a person's edit on GitHub, a push) becomes a card in the Inbox: Keep takes it into the
   records, Put back restores what the writer had. A card nobody answers in 7 days is put back, as an unanswered card
   is a no. Writes to a held file wait for the answer.
4. **Workers propose.** Memory proposals are rows (no branch, no pull request). A file a run changes in its synced
   folder, or offers with `file_propose`, is a file proposal with the version it read. The coordinator accepts or
   rejects both when the thread's turn ends; an accepted file whose base moved comes back stale, never overwritten.
5. **Merges carry code only.** The coordinator's merge refuses a pull request that touches `.zeus/`, and
   `pull_request_files` shows it what it merges.
6. **Tiers.** A rule applies thread summaries and the policy file rendered from Settings. The coordinator decides
   memory facts, shared files, agent schedules with no connection, and merges. The person decides rules,
   instructions, the policy, script schedules and any schedule naming a connection, deleting a schedule, and every
   commit the writer did not make.
7. **Workers lose write keys (phase 2).** Runs, editors, the coordinator's computer and the standby get read tokens.
   A push passes a gate in the broker that allows only the run's own `thread/<id>` branch, with the App's write key
   used by the broker alone. The broker runs a write only for the computer that holds the project, and binds a
   repository to one project across every workspace.
8. **Bucket staging (phase 3).** A run's key writes only its own staging folder; the writer copies an accepted file
   into the project's assets and commits its reference.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | How do workers stop writing? | A push gate in the broker; GitHub rulesets and a second App | The push gate: read tokens everywhere, pushes pass a broker gate that allows the run's own branch | 75%: works on every GitHub plan; rulesets on private repositories need Pro or Team, path rules Team | The push gate | Owner, 2026-12-16 |
| D2 | What is a proposal? | A row in the project's records; a pull request each, as memory does now | A row: typed, with its base, batched into one commit, no `memory/<id>` branches | 80%: a branch and a merge per proposal is what conflicts today | A row. Changes git-source-of-truth D7 | Owner, 2026-12-16 |
| D3 | Who approves schedules? | You for scripts and connections, the coordinator for agent schedules; the coordinator for all | You for script schedules and any naming a connection; a schedule file can no longer start, resume or delete one | 70%: a host script runs with the person's rights | You for scripts and connections. Changes git-source-of-truth D8 | Owner, 2026-12-16 |
| D4 | What happens to your own edits on GitHub? | Held until you accept them in the app; trusted as today | Held: a commit on the integration branch the writer did not make waits as a card | 70%: anyone with access to the repository would otherwise write every brief | Held until accepted | Owner, 2026-12-16 |

## Out of scope

- Persistent agents' notes (`.zeus/agents/<name>/notes/`): their rule tier is designed here, and is built when that
  project builds the notes.
- GitHub rulesets (D1's other option): a person may still add them where the plan allows.
