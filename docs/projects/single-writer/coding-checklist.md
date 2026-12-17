# Workers propose, one writer commits: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Test items are
in [test-checklist.md](test-checklist.md).

## Gates

- [x] G.1 Design approved by the owner, with D1 to D4 answered as recommended. 2026-12-16.
- [x] G.2 Plan written; no screen changes, so no prototype. 2026-12-16.

## Phase 1: proposals and one writer

- [x] 1.1 Seam and broker: a file change names its base, `stale` when the branch has anything else there, blobs read
      by name, listings walk to their folder; the remote seam and the fake code host carry them. 2026-12-16.
- [x] 1.2 Records: what the writer wrote at each path, where it adopted the branch, held changes, file proposals. 2026-12-16.
- [x] 1.3 The writer: bases on every commit, adoption, the watch pass, holds as Inbox cards, keep and put back. 2026-12-16.
- [x] 1.4 No read-back: memory, schedules, Files, instructions and the policy read the records; kept holds are
      imported by their feature. 2026-12-16.
- [x] 1.5 Memory proposals are rows; `memory_review` merges nothing. 2026-12-16.
- [x] 1.6 File proposals: a run's synced folder, `file_propose`, `files_review`, listed in the turn's wake. 2026-12-16.
- [x] 1.7 Merges carry code only: `.zeus/` refused, `pull_request_files`; the policy's pull request card goes. 2026-12-16.
- [x] 1.8 Schedules (D3): the coordinator's script schedules and any naming a connection wait for the person. 2026-12-16.
- [x] 1.9 The worker's brief and the tools' descriptions. 2026-12-16.
- [x] 1.10 Docs: the product and engineering pages, `gaps.md`, a change file. 2026-12-16.
- [x] 1.11 A computer back from away: its writer waits for the broker's mirror, what waits for a commit moves with the
      project, and a late text file goes beside the report or is held in the Inbox. 2026-12-16.

## Phase 2: workers lose write keys

- [x] 2.1 Read tokens for runs, editors, the project's clone and the standby. 2026-12-16.
- [x] 2.2 The broker's push gate: a run's own `thread/<id>` branch only, granted through the credential helper; runs
      reach it through their egress proxy, editor sessions through a proxy of their own. 2026-12-16.
- [x] 2.3 Writes only from the computer that holds the project. 2026-12-16.
- [x] 2.4 A repository bound to one project across every workspace. 2026-12-16.
- [x] 2.5 A thread cannot name another project's repository. 2026-12-16.
- [x] 2.6 Docs: the product and engineering pages, `gaps.md`, a change file. 2026-12-16.

## Phase 3: bucket staging

- [x] 3.1 A computer's key writes only its staging folder and reads its workspace's assets, through a mount that is
      read only; the broker sets every key's policy again at start. A run leaves a new asset in `$PROJECT_STAGING`,
      sent and proposed at turn end. Reads stay workspace-wide, as a computer runs threads of every project
      (`gaps.md`). 2026-12-16.
- [x] 3.2 The writer copies an accepted file into assets, checked against its proposal's hash, and commits its
      reference; the project side on a computer has the broker write, delete and unstage. 2026-12-16.
- [x] 3.3 Docs: the product and engineering pages, `gaps.md`, the OpenAPI spec, a change file. 2026-12-16.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/infrastructure/storage.md`, `secrets.md`, `workers.md`,
      `hosts.md`, `run-a-broker.md`, `docs/product/agents/coordinator.md`, `schedules.md`, `approvals.md`,
      `docs/engineering/gaps.md`. 2026-12-16, with each phase.
- [x] F.2 What is left open is named, and in `gaps.md`: one key for every worker on a server with no IAM API, which
      the broker cannot scope, so only the read-only mount keeps such a worker from writing the assets; and reads by
      project, as a worker reads every project's assets in its workspace. Both are the owner's to take up: the first
      needs another way to scope a bucket's keys, the second a mount per project. 2026-12-17.
- [x] F.3 Moved to `finished/`, row added. 2026-12-17.
