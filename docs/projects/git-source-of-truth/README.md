# Git as the source of truth

> Status, 2026-12-15: In execution again: the owner resumed it on 2026-12-15 to build phases 5 to 9 and stop before
> the deployment checklist. Built: phases 1 to 8 (one repository a project, the integration branch, the state writer,
> memory as files, schedules and the policy as files, project files in git and the S3 folder, results as pull
> requests; phase 8 by connectors P4) and phase 9 but for 9.1. Open: 9.1, dropping the memory, schedule, policy and
> file tables, waits for the owner: since D11 and phases 4 to 6 those rows are the index of `.zeus/` and what a
> project with no repository runs on (coding checklist 9.1). Left unbuilt here: the Apple parts (D20), and the web
> Files on a bucket (T6.5). Every question (D1 to D20) is answered; the spec, the plan and the prototype are approved.
> Scope: `proto/`, the broker, the daemon, every app; contract sections 1, 3, 13, 20 and 21; migrations in the
> records database, and a one-way move of secret values into OpenBao.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The findings and every decision |
| [design.md](design.md) | The design: four stores, connectors, agents collaborating through git |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state: the gates and one item a task |
| [test-checklist.md](test-checklist.md) | Test state: one item a test run |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state: one item a production action |
| [prototype/index.html](prototype/index.html) | The seven screens this changes, from the app's tokens. Serve the repository root and open it |
| [repository-contract.md](repository-contract.md) | Phase 1's wire and record shape: a project's one repository |

## Why

[The design](design.md) decides that a project is one git repository
and one S3 folder, that durable agentic state is files in `.zeus/` in that repository, that secrets are connectors
in OpenBao, and that agents pass results as pull requests the coordinator integrates. None of it is built. This
project builds it in steps that each ship alone.

## Findings

Evidence for H1 to H8 is in the [audit of 2026-12-06](../../audits/git_source_of_truth_2026-12-06.md), gathered at
commit `8d6cbcc1`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | A project's repositories are an optional list, and a repository is a checkout on a worker with no origin required | `projects.repos` (array), `runner/start.go` `if !hasRepo`, the daemon's `-repo name=path` | Phase 1 has to make the repository a thing the project owns, with an origin, before anything can be stored in it |
| H2 | No code knows `.zeus/`, and nothing writes project state into a repository | No match for `.zeus` in `services/`, `crates/`, `packages/`, `proto/`, `contract/` | The writer of `.zeus/` is new code, built once and used by every later phase |
| H3 | Memory, schedules, policy, instructions and thread summaries are rows, several of them JSON | `memory_entries`, `schedules.body`, `settings.value`, `projects.instructions`, `threads.latest` | Each needs a file format and a one-time export, not a dump |
| H4 | Project files are a synced folder of sealed blobs with their own versions, trash and conflict copies | `project_files`, `project_file_versions`, `files/store.go` | The largest move, and the one the apps see most |
| H5 | There is no integration branch; only an app merges; the coordinator runs no git | No match for an integration branch; `project/side/git.go` | The coordinator gains git before `.zeus/` can be written on a branch it owns |
| H6 | A secret is one sealed value in Postgres; OpenBao holds only the sealing key and is optional | `credentials.value_sealed`; the broker's `-bao` | The move of values is one way and makes OpenBao required |
| H7 | Agents reach state through nine memory tools and six schedule tools | Tool names in `services/internal` | The tools shrink as each kind of state becomes a file |
| H8 | The standby's copy and the sealed backup carry the whole records database | [audit](../../audits/git_source_of_truth_2026-12-06.md), finding 5 | A standby also needs the repository's clone, and the backup gets smaller |
| H9 | The coordinator may merge into the integration branch by itself, and policy becomes a file there. An agent could then loosen its own policy with a pull request | A reading of the design's sections 2 and 4 together; a guess about the risk, not a tested attack | Question D8 |
| H10 | web-navigation phase 4 builds "Connections as groups of values with a description", which is the design's connector | [web-navigation plan](../web-navigation/plan.md), phase 4 | Two projects must not both define the connector's wire shape |

## What stays

- Where work runs, that the broker is a control plane, and where harness sign-ins are kept ([infrastructure/README.md](../../product/infrastructure/README.md#the-broker-is-a-control-plane)).
- The live streams: chat, the event log, the Inbox's open items, cursors, placement. They stay in the records
  database on the coordinator's computer, and the standby's copy and the sealed backup still cover them.
- The default branch is yours: only an app merges into it. The short list that always asks is unchanged.
- The approval, lease and egress rules. A secret still reaches a run through a lease.
- Checkpoints for work that is not committed (question D15).
- The wire requests the apps use for files and memory keep their names where they can; what answers them changes.

## Design

```mermaid
flowchart LR
  subgraph host[The coordinator's computer]
    side[Project side] --> writer[State writer]
    writer --> clone[(The project's clone)]
    side --> db[(Records database: live streams)]
  end
  clone -- push, fetch --> origin[(Your git host)]
  worker[A thread on any worker] -- "branch thread/&lt;id&gt;, pull request" --> origin
  side -- big files --> s3[(The project's S3 folder)]
  broker[Broker] -- leases --> bao[(OpenBao: connector values)]
```

1. **The repository.** It is a GitHub repository reached through the broker's GitHub App, and nothing else (D9):
   making a project names one the App can reach or has the App make one. A broker with no GitHub App can make no
   project.
1. **The project's clone.** The coordinator's computer keeps one clone of the project's repository in the daemon's
   state folder. Changed in phase 3: the project side reads and commits `.zeus/` through the GitHub App instead
   (item 3), so the clone is not on that path.
2. **The integration branch.** Threads branch from it and open pull requests against it. The coordinator merges
   them and resolves conflicts, with git on that branch and nothing else. `.zeus/` is read from its head (D1).
   Changed in phase 2 (S5): the coordinator has no git, so a conflict goes back to the thread. Revised 2026-12-10:
   the coordinator gets a workspace of its own ([persistent agents](../persistent-agents/README.md#the-coordinators-workspace-2026-12-10), D26 to D30).
3. **The state writer.** One small service on the project side: it takes a change (a memory file, a schedule, a
   thread summary), runs the secret scanner, commits to the integration branch and pushes. When the git host cannot
   be reached it commits and pushes later (D12). Built in phase 3 with the GitHub App's Git Data API rather than the
   clone: the project side may run in the broker, which has no clone, and the App then authors every commit (D13).
   A change waits as a records row, not a local commit, until it is on the git host.
4. **The layout of `.zeus/`.**

   | Path | Holds | Format |
   | --- | --- | --- |
   | `.zeus/instructions.md` | The project's instructions | Markdown |
   | `.zeus/memory/<kind>/<slug>.md` | One memory entry a file | Markdown with YAML front matter (D6) |
   | `.zeus/schedules/<name>.yaml` | One schedule a file | YAML |
   | `.zeus/policy.yaml` | The project's policy and network rules | YAML |
   | `.zeus/threads/<id>.md` | A thread's summary, written when it resolves | Markdown with YAML front matter |
   | `.zeus/files/...` | The project's files: uploads, outputs, topic folders | Text; a reference file for every binary |

   Changed in phase 4: `memory_entries` stays as the index over the memory files (D11) and the memory tools stay. The
   coordinator has no file tools, so `memory_write` and `memory_supersede` are how it writes memory; the project side
   mirrors an entry to its file and reads files changed in git back. A proposal is reviewed by the coordinator
   (`memory_review`), which merges or closes its pull request; there is no Inbox card for it. The apps' memory screen
   waits for phase 6, when Files lists `.zeus/`.

5. **Files and assets.** Text is committed to `.zeus/files/` (decided 2026-12-15). A binary, a text file of 5 MB or
   more and text holding a secret no one could redact go to the project's folder in the broker's bucket,
   `<workspace>/assets/<project>/<path>`, and git keeps a YAML reference file beside the path,
   `.zeus/files/<path>.ref.yaml`, with the object, its SHA-256, size and type (D3 and D4 as changed on 2026-12-10).
   The objects are not sealed (D5): whoever can read the bucket can read them. Every worker mounts the workspace's
   assets with rclone (D19) at a fixed folder, `assets/` in the daemon's state folder, with keys of its own minted through the S3
   server's IAM API and deleted with its pairing (D18). This is a second thing that leaves your machines beside
   `.zeus/`; the conversation still does not.
6. **What the scheduler and the policy read.** The scheduler and the policy check read the files at the head they
   trust (D8), cached in memory. Runs of a schedule and approvals stay rows: they are live state.
7. **Secrets.** Connector values move from `credentials.value_sealed` to OpenBao's key-value store, one path a
   connector. The lease path is unchanged for a run. The connector's wire shape and screens belong to
   web-navigation phase 4 (D14).
8. **Results.** `report_output` loses its `file` kind: a result is a branch and a pull request. Peer messages stay
   notices.

### Contract changes

Each is one pull request across `proto/`, the broker, the daemon and every app, in the phase named in the plan.

| Section | Change | Phase |
| --- | --- | --- |
| 20 | New Project takes one repository, required: name one or make one | 1 |
| 21, and 3 rule 8 | The coordinator merges into the integration branch; only you merge into the default branch | 2 |
| 13 | Memory is files in `.zeus/`, a project's only; no workspace memory | 4 |
| 13 | The project folder is `.zeus/files/` and the S3 folder; no kept versions, `.trash/` or conflict copies | 6 |
| 1 | Credentials become connectors (with web-navigation phase 4) | 8 |

## Questions

Every question is answered. Two answers differ from the recommendation (D5, D9); the design above follows the
answers. D18 to D20 were asked when the owner resumed the project on 2026-12-15.

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Which branch holds `.zeus/`? | The integration branch; the default branch; a branch of its own with no code | The integration branch: the coordinator already writes there, and state reaches the default branch when you merge | 70%: follows from "the default branch is yours"; changes if you want state visible on the default branch at once | The integration branch | Owner, 2026-12-06 |
| D2 | What is the integration branch called? | `zeus/integration`; `integration`; you choose per project | `zeus/integration`, renamed by `tools/rename` with the product | 60%: a naming choice | `zeus/integration` | Owner, 2026-12-06 |
| D3 | The size limit for git | 256 KB; 1 MiB; 5 MiB | 1 MiB a file, and only PNG, JPEG, GIF, WebP and SVG images in git at any size under it | 50%: not measured; spike S3 measures clone size | 1 MiB | Owner, 2026-12-06 |
| D4 | The reference file for a big file | Git LFS pointers; a YAML file `name.ext.ref.yaml` of our own | Our own YAML file: the S3 folder is not an LFS server, and a person can read it | 75%: LFS needs its own API on the host | Our own YAML file | Owner, 2026-12-06 |
| D5 | Are a project's S3 objects sealed, and does a project on its own computer use the broker's bucket? | Sealed in the broker's bucket; plain in the broker's bucket; kept on the computer as today | Sealed, in the broker's bucket: the design gives every project a folder, and sealing keeps the control plane's promise for content | 65%: changes "blobs stay on that computer"; changes if you want links that open without the broker | Plain (not sealed), in the broker's bucket | Owner, 2026-12-06 |
| D6 | The shape of memory files | One file an entry; one file a kind; one file a project | One file an entry, with `pinned`, `expires` and `due` in the front matter; superseding is git history | 70%: small diffs and few merge conflicts; spike S2 tests conflicts | One file an entry | Owner, 2026-12-06 |
| D7 | What becomes of proposed memory (`memory_propose`, `memory_review`)? | A pull request against the integration branch; a `proposed/` folder; dropped | A pull request: it is how every other result travels | 55%: changes the Inbox's memory review card | A pull request; changed 2026-12-16 by [single-writer](../finished/single-writer/README.md) D2: a proposal is a row in the records, applied by the writer | Owner, 2026-12-06 and 2026-12-16 |
| D8 | Who may change `.zeus/policy.yaml` and schedules? | The coordinator merges them like any file; a change to them always asks you; they take effect only from the default branch | A pull request that touches `.zeus/policy.yaml` always asks you; schedules merge freely | 80%: H9; without it an agent can widen its own rights | A change to `.zeus/policy.yaml` always asks you; schedules merge freely; changed 2026-12-16 by [single-writer](../finished/single-writer/README.md): no pull request may touch `.zeus/`, a commit the writer did not make waits for you (D4), and you approve script schedules and any naming a connection (D3) | Owner, 2026-12-06 and 2026-12-16 |
| D9 | What may a project's repository be? | Only a GitHub repository through the App; any git remote a worker can push to; a local repository with no remote | Any git remote; the App only makes one for you | 60%: a broker without the GitHub App could otherwise make no project; the design says "on your git host" | Only a GitHub repository through the App | Owner, 2026-12-06 |
| D10 | A project with several repositories, or none | You choose one and the rest become projects by hand; the system splits it; it stays as it is and cannot use `.zeus/` | You choose one; a project with none is given one before it moves; nothing is split for you | 70%: the design's consequence, made concrete | You choose one | Owner, 2026-12-06 |
| D11 | Is there a search index over `.zeus/`? | Agents and apps search files only; a rebuildable index in the records database | A rebuildable index, named as a cache: the apps search memory without a clone | 65%: a table whose reason is that the apps have no checkout | A rebuildable index | Owner, 2026-12-06 |
| D12 | What if the git host cannot be reached? | State changes are refused; they are committed and pushed later | Committed and pushed later, with the unpushed count shown on the project | 80%: a schedule edit should not fail because GitHub is down | Committed and pushed later | Owner, 2026-12-06 |
| D13 | Who is the author of a state commit? | The GitHub App's bot; you; a name per thread | The App's bot, with the thread or app that asked in the message | 60%: a naming choice | The App's bot | Owner, 2026-12-06 |
| D14 | Who builds the connector's wire shape and screens? | web-navigation phase 4, and this project only moves the values into OpenBao; this project builds all of it | web-navigation phase 4 | 70%: it is planned there already (H10); waits for that project's answer | web-navigation phase 4 | Owner, 2026-12-06 |
| D15 | Does work in flight move through git instead of checkpoints? | Checkpoints stay; uncommitted work is pushed to a branch on the host | Checkpoints stay: the design does not decide it, and pushing unapproved work breaks the push rule | 75%: out of scope unless you want it in | Checkpoints stay | Owner, 2026-12-06 |
| D16 | Does `report_output` keep any kind? | Links and pull requests only; nothing | Links and pull requests; the `file` kind goes | 70%: an agent still needs to point at a pull request | Links and pull requests only | Owner, 2026-12-06 |
| D17 | May two projects name the same repository? | Refuse it; allow it | Refuse it: both would write one `.zeus/` | 85%: two writers of one state folder | Refuse it | Owner, 2026-12-06 |
| D18 | How does a worker get the keys that mount the project bucket? | Per-worker keys minted at pairing; one shared key; the broker as an S3 gateway | Per-worker keys through the S3 server's IAM API (the stack's SeaweedFS, AWS), deleted when the worker is removed; an outside bucket with no IAM API uses one key you enter | 65%: keeps revocation with pairing without carrying files through the broker | Per-worker keys | Owner, 2026-12-15 |
| D19 | How does the mount reach a worker's disk? | The daemon ships rclone; you install rclone; no mount, a copy per run | The daemon downloads a pinned rclone: FUSE on Linux, `nfsmount` on macOS (no kernel extension), WinFsp on Windows | 60%: nfsmount and WinFsp untested here | The daemon ships rclone | Owner, 2026-12-15 |
| D20 | What of the Apple parts with no Xcode on the building Mac? | Write them unbuilt; leave them out | Write the Swift with unit tests; the Xcode build and e2e:apple stay open | 70%: as connectors and guided-onboarding did | Write, leave unbuilt | Owner, 2026-12-15 |

## Out of scope

- Splitting a project with several repositories for you (D10).
- Moving work in flight through git (D15, unless answered otherwise).
- Any git host other than GitHub through the App (D9).
- Moving the live streams anywhere.
