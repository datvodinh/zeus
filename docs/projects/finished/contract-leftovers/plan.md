# Contract leftovers plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

- Work on `main` (the owner's rule); no code before gate G.3, and no app code for a screen before its prototype's
  gate (G.2).
- A contract change is one pull request: `proto/` then `mise run gen`, `docs/product/interaction-contract.md` with its
  version and change log line, and every platform in the same pull request: broker and project side, daemon where it
  is touched, the Rust core (`apps/shared`), the web (`apps/pwa`) and the Apple apps (`apps/apple`).
- Removed fields are `reserved` by number and by name. No phase adds a field to `StreamEvent` or anything it carries:
  the Rust core refuses unknown fields there (`apps/shared/protocol/src/gen/protocol/v1/protocol.v1.serde.rs`), and
  old apps must keep reading new brokers.
- Structure: new code in new files, at most 500 lines a file and 15 source files a folder; no file on
  `tools/structure/baseline.json` grows. `apps/pwa/app/src/features/settings/` is full, so the Network page goes in
  `features/settings/network/`, and the Archived list in `features/projects/archived/`.
- Docs ship with each phase: the contract, `docs/product/apps.md`, `docs/product/infrastructure/protocol.md` (every
  request has a row; the docs check enforces it), `docs/product/infrastructure/hosts.md` for delete, and gaps.md.
- Delete is final: nothing deletes before the step-up check, the tombstone and the stop of every run.

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | Every project-side table that names a project can be cleared for one project in one transaction, and the blob store can drop one project's blobs | A table has no project column reachable from the project, or blobs are shared across projects | The project side's schema (migrations to `00048`) and `project/blob` at `286e6976`, macOS, Postgres of `e2e/compose.yaml`; `TestEveryTableThatNamesAProjectIsCarried` in `project/carry` | Held, 2026-12-11. Every table with a `project_id`, `thread_id`, `run_id` or `stream` column is in `carry`'s list, cascades from a row in it (`state_changes`), or is the control side's (`leases`, `project_homes`, `project_asides`, `project_backups`). Blob names are a project's own (file and version ids, checkpoint ids, `cover-<thread>`, `step-<thread>-<n>`; `carry.Blobs`). One thing the hypothesis left out: the project's events on the shared `inbox` and `projects` streams, picked by the project in their body as the broker's `Arrived` does | The delete also removes those shared events in its transaction |
| S2 | A worker keeps no folder of a project after its run ends | A daemon keeps a project's checkout or files between runs | `worker/daemon/runner` and `coordinator` at `286e6976`, read on macOS; the same paths on Linux | Disproved, 2026-12-11. A run's folder `work/<thread>` (a worktree of a listed repository, or a plain folder) and its copy of the project's files `work/projects/<project>/<thread>` with `<thread>.sync.json` stay after the run, so the thread's next run goes on there; the coordinator's computer keeps the project's clone in `project/repos/<project>`. Seen again in `TestDeleteProject` (e2e/go): both folders are there while the run works | The plan's fallback: every computer is told `ProjectForget {project}` (Event 38), at once or when it next connects (`project_drops`), and removes those folders, the clone and its standby copy (`worker/daemon/forget.go`, `runner.Forget`) |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | Removals and contract truths (v1.61): `Request.idem`, `Subscribe.detail`, `Settings.switch_on_limit` and `switch_back_after_reset`, `ask_each_time` on both credential messages, migration dropping `credentials.ask_each_time`; the switches and "Ask each time" leave every app; the Apple Outbox checks its echo before a retry; `Thread.desktop` marked as waiting; the ETA and machine frame gap rows removed | `mise run check`; T.1 to T.6 pass |
| P2 | Steps list in every app (v1.62): the core's `steps` view, the iPhone, iPad and Mac thread sheet, the web thread screen | T.7 to T.10 pass |
| P3 | Settings > Network in every app (v1.63), and the broker's refusal of an entry that is not a host | T.11 to T.14 pass |
| P4 | `project.delete` and the Archived list (v1.64): proto, the broker's tombstone migration and step-up check, the project side's delete, `copy.drop` on the standby, the backup deleted, the core's fold of `project.removed`, the Archived list and the delete sheet in every app | S1 and S2 recorded; T.15 to T.22 pass |
| P5 | Words (v1.65): onboarding's GitHub row shows the App only; sign-in wording in `screens.rs` and `wakes.go` | T.23 to T.26 pass |

## Order

P1 first: it only removes, and it clears the wire before anything is added. P2, P3 and P5 are independent of each
other and may land in any order after P1. P4 last: it is the one change that cannot be undone for a user, it needs
both spikes, and it needs every computer on a daemon that knows `project.delete` (the release plan). Its web delete
sheet also needs [security-hardening](../../security-hardening/plan.md) P1.4, the web app's step-up (the `stepped`
helper): the web never steps up today, so P4's web part lands after it or brings that helper itself.

## Test design

Unit tests are beside the code in every module (`docs/engineering/testing.md`); the end-to-end rows are the flows that
cross a module boundary. The Apple apps have no unit tests yet; their flows run in `e2e/apple` by dispatching
`apple.yml`.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | A request with `idem`, a subscribe with `detail` and settings with the switches from an old app are taken, the fields dropped | `TestOldFieldsAreDropped` in `shared/common/wire` | unit | `mise run //shared:test` |
| P1 | Settings no longer carry the switches; a saved row that holds them reads fine | `TestSettingsDefaults` in `project/side` | unit | `mise run //project:test` |
| P1 | A credential is stored and listed with no `ask_each_time`; the migration drops the column | `credentials_integration_test.go` in `broker/pkg/credentials` | integration | `mise run //broker:integration` |
| P1 | The coordinator fails over on a limit and comes back after the reset with no setting | `TestHostFailoverNeedsNoSwitch` in `e2e/go/chat` | e2e:go | `cd e2e/go && go test -count=1 ./chat -run TestHostFailoverNeedsNoSwitch` |
| P1 | The web's Coordinator page has no switches; the credential page has no "Ask each time" | `AgentsScreen.test.tsx`, `CredentialDetail.test.tsx`; `credentials.spec.ts` in `apps/pwa/e2e` | unit, e2e:web | `mise run //apps/pwa:test`; `pnpm --filter e2e-web e2e credentials.spec.ts` |
| P1 | The Apple Outbox does not send again when its message's echo arrived | `MessagesTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/MessagesTests` |
| P2 | The core pages `thread.steps`, folds live `step` events by index, never doubles a row | `steps_test.rs` in `apps/shared/client-core` | unit | `mise run //apps/shared:test` |
| P2 | A thread's steps reach an app in order across runs, with the picture of a computer step | `TestStepsAndPlanCounts` in `e2e/go/threads` (extended) | e2e:go | `cd e2e/go && go test -count=1 ./threads -run TestStepsAndPlanCounts` |
| P2 | Web: the list under the live screen; tapping a computer step shows its picture with Back to Live; a missing picture shows the label only | `steps.spec.ts` in `apps/pwa/e2e` | e2e:web | `pnpm --filter e2e-web e2e steps.spec.ts` |
| P2 | iPhone: the thread sheet lists steps; tapping one shows the screen as it was, Live goes back | `StepsTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/StepsTests` |
| P3 | Refused: a blocked entry that is not a host (`invalid`, reason `host`); a host, an address and a `*.` pattern are taken | `TestSaveSettingsRefusesANonHost` in `broker/internal/server` | unit | `mise run //broker:test` |
| P3 | A blocked host set from the screen stops a run reaching it; Only Listed Hosts stops an unlisted host | `TestNetworkFromSettings` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test -count=1 ./fleet -run TestNetworkFromSettings` |
| P3 | Web: add, remove, a refused entry's line, the switch saves | `network.spec.ts` in `apps/pwa/e2e`; `NetworkPage.test.tsx` | e2e:web, unit | `pnpm --filter e2e-web e2e network.spec.ts` |
| P3 | iPhone and Mac: the same page | `NetworkTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/NetworkTests` |
| P4 | Refused: no step-up (`forbidden`, `passkey`), unknown project, not archived, restoring, a computer on an old daemon; nothing is deleted on any refusal | `delete_test.go` in `broker/internal/server` and `project/projects` | unit | `mise run //broker:test`; `mise run //project:test` |
| P4 | The project side clears every row and blob of one project and none of another | `delete_integration_test.go` in `project/projects`, and the property test `TestDeleteLeavesOtherProjectsWhole` | integration, property | `mise run //project:integration` |
| P4 | Delete on a connected computer: runs stop, rows and blobs go, the standby's copy and the backup go, `project.removed` reaches every app, the repository is untouched | `TestDeleteProject` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test -count=1 ./projects -run TestDeleteProject` |
| P4 | Delete while the computer is away: Ok at once; the computer drops the project when it is back and never lists it again | `TestDeleteProjectWhileAway` in `e2e/go/projects` | e2e:go | `cd e2e/go && go test -count=1 ./projects -run TestDeleteProjectWhileAway` |
| P4 | The core folds `project.removed`: the row, its Inbox rows and open pages go | `projects_test.rs` in `apps/shared/client-core` | unit | `mise run //apps/shared:test` |
| P4 | Web: Archived appears with a count, Unarchive brings a row back, Delete asks the passkey, then the row is gone | `archived.spec.ts` in `apps/pwa/e2e` | e2e:web | `pnpm --filter e2e-web e2e archived.spec.ts` |
| P4 | iPhone: the same with Face ID (the device key) | `ArchivedProjectsTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/ArchivedProjectsTests` |
| P5 | Onboarding shows the App's state and stores no `github_token`, with and without an App | `onboarding.spec.ts` in `apps/pwa/e2e` | e2e:web | `pnpm --filter e2e-web e2e onboarding.spec.ts` |
| P5 | iPhone onboarding the same | `OnboardingTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/OnboardingTests` |
| P5 | The quiet lines say "no worker is signed in for" | `screens_test.rs`; `agents.spec.ts` in `apps/pwa/e2e`; `wakes_test.go` in `project/chat` | unit, e2e:web | `mise run //apps/shared:test`; `pnpm --filter e2e-web e2e agents.spec.ts` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1 migration | `credentials.ask_each_time` dropped | An old broker cannot run on the new schema: the migration ships with the broker that stops reading it | The column is gone and credentials list | Restore the column from the down migration; the values decided nothing |
| P1 broker | Fields dropped from the wire | Old apps still send `idem`, `detail`, the switches and `askEachTime`: protojson on the broker discards unknown fields (`shared/common/wire/conn.go:44`), so they are taken and ignored; old apps show the switches off and they do nothing, as before | An old web build sends a chat message and saves settings | Previous broker |
| P1 apps | Switches and keys gone | New apps against an old broker: they send less, and the old broker never read it. Settings and credentials from the old broker carry the old fields; the web and Swift decoders ignore unknown fields and the core does not decode them | The new apps against the previous broker in the e2e stack | Previous app build |
| P2, P3, P5 | Apps only (P3 adds a broker refusal) | Old apps never send what is refused differently; new apps against an old broker get no refusal for a bad host (it is trimmed, as today) | e2e rows above | Previous build |
| P4 migration | `deleted_projects` added | Additive; the previous broker ignores it | The table exists | Leave it |
| P4 daemon | Project side knows `project.delete` and `copy.drop` | Released first, so computers update before an app can delete; a computer still on an old daemon gets `conflict` `update_computer` and nothing is deleted | Every computer's daemon version in Machines | `daemon.old` |
| P4 broker | `project.delete` | An old app never sends it; `project.removed` is an event old apps already decode (field 44) and ignore | `TestDeleteProject` on the deployed stack with a test project | Previous broker; tombstones stay and are read again |
| P4 apps | Archived list and delete | A new app against an old broker: the old broker discards the unknown `projectDelete` and answers an error, shown as "Couldn't delete the project" | A new build against the previous broker | Previous app build |
