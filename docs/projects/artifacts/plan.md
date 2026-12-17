# Artifacts: plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). The owner approved the design, D1 to D4 and the layout picks L1 to L3 on
2026-12-16 and added D5. On 2026-12-17 the owner asked for everything left in one change, tested once, merged and
released, and kept artifacts in the project (D3): phases 1, 2 and 4 ship together in PR 239, and there is no phase 3.

## Constraints

- A contract change is one pull request: `proto/`, `mise run gen`, and every platform that reads it.
- The broker keeps no project records: the index, versions, rows and bytes stay on the project's computer, and the
  broker only signs, checks and passes.
- Built on the single writer (PR 237): `.zeus/artifacts/` is written only through `project/state`, and a change on
  the branch is held for the person like any other.
- An old daemon keeps working: it has no artifact tools, and the new events are unknown to old apps, which skip them.
- Old apps never show an html page: only the new viewer asks for a token.
- No file over 500 lines and no folder over 15 source files (`docs/engineering/structure.md`).

## Phases

| # | Phase | Lanes | Done when |
| --- | --- | --- | --- |
| 1 | Publish and view: `doc` and `html`, the publish, intake and view gates, project only; cards, the row on the Overview, See all, thread chips and the viewer on iPhone, Mac and web; Claude Code's own artifact tools off | proto, shared, project, broker, worker/daemon, apps/shared, apps/pwa, apps/apple, e2e | T1.1 to T1.9 pass; the checks of every lane touched pass |
| 2 | Kinds and comments: `deck`, `table`, `chart`, `diagram`, `media`; the version menu; comments that wake the thread; the coordinator's review and retract; pinned libraries | the same | T2.x pass |
| 4 | Live pages: the bridge, edits in the app, `daemon artifact` for scripts and schedules | the same | T4.x pass |

## Order

Phase 1 first: it is the road from an agent to a screen that every later phase uses. Phase 2 makes the result
something people work on; phase 4 makes pages that change on their own. All three ship in one change.

## Test design

One row a behavior. Each phase also runs the checks of its lanes and the e2e tests of the features it touches.

| # | Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- | --- |
| T1.1 | 1.3, 1.4, 1.5 | A worker's `artifact_publish` of a doc makes v1: the chat stream has its record, `artifact_list` lists it, the files are in the records and in `.zeus/artifacts/<name>/` through the writer; the next version on the live base is v2 | `TestAWorkerPublishesADoc` in `e2e/go/artifacts` | e2e:go | `cd e2e/go && go test ./artifacts -run TestAWorkerPublishesADoc` |
| T1.2 | 1.4 | A version built on an older base is refused with the live version; another thread's artifact is refused with its owner | `TestAStaleBaseIsRefused`, `TestOnlyTheOwnerPublishesTheNextVersion` in `project/artifacts` | integration | `cd project && go test -tags integration ./artifacts` |
| T1.3 | 1.3, 1.6 | A file holding the run's connector value is refused by the daemon with the file and line and never the value; one holding another connection's value is refused by the broker; a `.env` file is refused by name | `TestPublishRefusesSecrets` in `worker/daemon/runner`; `TestIntakeRefusesAWorkspaceValue` in `broker/internal/server`; `TestASecretNeverReachesAnArtifact` in `e2e/go/artifacts` | unit, e2e:go | `cd e2e/go && go test ./artifacts -run TestASecretNeverReachesAnArtifact` |
| T1.4 | 1.6 | An html page is served under its token with the sandbox CSP, no `X-Frame-Options`, `no-referrer` and `noindex`; a forged, expired or other-version token reads nothing; `/v1/` is not reachable on the content host | `TestContentToken*` in `broker/internal/server`; `TestAnHTMLPageRunsInTheSandbox` in `e2e/go/artifacts` | unit, e2e:go | `cd e2e/go && go test ./artifacts -run TestAnHTMLPageRunsInTheSandbox` |
| T1.5 | 1.7 | The coordinator has no publish tool; its `post_message` with `artifacts` carries a card naming the live version, and an unknown name is refused | `TestCoordinatorToolsHaveNoPublish` in `worker/daemon/coordinator`; `TestPostMessageAttachesArtifacts` in `project/chat` | unit | `mise run //worker/daemon:test //project:test` |
| T1.6 | 1.8 | Claude Code runs disallow its own artifact tools, with or without a tool list | `TestArtifactToolsAreOff` in `worker/daemon/harness/adapters/claudecode` | unit | `cd worker/daemon && go test ./harness/adapters/claudecode` |
| T1.7 | 1.9 | The core keeps each artifact's newest record from either stream, lists a project's newest first, gives messages their cards and a thread's page its publish item | `artifacts_test.rs` in `client-core` | unit | `mise run //apps/shared:test` |
| T1.8 | 1.10 | The web Overview leads with the artifacts and See all; a thread row's chip opens its artifact; a doc opens drawn as Markdown and an html page in a sandboxed frame under the app's strip | `Artifacts*.test.tsx` in `apps/pwa/app`; `artifacts.spec.ts` in `apps/pwa/e2e` | unit, e2e:web | `mise run //apps/pwa:test`; `mise run e2e:web -- artifacts` |
| T1.9 | 1.11 | The Apple apps show the row, See all, chips, cards and the viewer, and the page's web view refuses a navigation off its bundle | `ArtifactRulesTests` in `Shared/Tests/AppRulesTests`; the UI test `ArtifactsUITests` | apple | `mise run //apps/apple:test` (dispatched) |
| T2.1 | 2.1 | Each kind's entry is found and checked: a valid deck, table (JSON and CSV), chart, diagram and media pass; every refusal names the field and what it allows; an unknown field is refused | `TestKind*` in `shared/common/artifact` | unit | `mise run //shared:test` |
| T2.2 | 2.1 | The core's views: a deck's slides, a table's rows and keys, a chart's ticks and labels, a diagram laid out with no box over another and every edge ending at its boxes, media items, a doc's sections, and each anchor's label | `kinds_test.rs`, `tests/diagram_prop_test.rs` in `client-core` | unit | `mise run //apps/shared:test` |
| T2.3 | 2.1, 2.2 | The web draws each kind, lists the versions and shows an older one with the way back | `kinds.test.tsx`, `Versions.test.tsx`, `Comments.test.tsx` in `apps/pwa/app`; `kinds.spec.ts`, `kinds.phone.spec.ts` in `apps/pwa/e2e` | unit, e2e:web | `mise run //apps/pwa:test`; `mise run e2e:web -- artifacts` |
| T2.4 | 2.2, 2.3 | `ArtifactVersions` lists newest first; a comment is kept and told to the apps; sent to the agent it wakes the thread with its id; the 31st in an hour is refused; `artifact_reply` answers it and names a newer version | `TestComment*`, `TestVersions*` in `project/artifacts` | integration | `cd project && go test -tags integration ./artifacts` |
| T2.5 | 2.3 | A person's comment reaches the thread that made the artifact, which reads it with `artifact_comments`, publishes the change and answers with `artifact_reply` | `TestACommentWakesTheThreadThatAnswersIt` in `e2e/go/artifacts` | e2e:go | `cd e2e/go && go test ./artifacts -run TestACommentWakesTheThreadThatAnswersIt` |
| T2.6 | 2.4 | Another thread's version is a proposal; the coordinator's review shows it, accept makes the next version, reject tells the thread, a stale one is never accepted; retract takes the artifact off every app and git keeps its history | `TestProposal*`, `TestRetract*` in `project/artifacts`; `TestTheCoordinatorShowsArtifactsButNeverMakesThem` in `worker/daemon/coordinator`; `TestAProposalIsReviewedByTheCoordinator` in `e2e/go/artifacts` | integration, unit, e2e:go | `cd e2e/go && go test ./artifacts -run TestAProposalIsReviewedByTheCoordinator` |
| T2.7 | 2.5 | `/lib/` serves a pinned file only when its bytes have the pinned SHA-256, refuses any other path, answers 503 when it cannot fetch, and a page's CSP allows it | `TestLib*` in `broker/internal/gateway/content`; `TestAPageLoadsOnlyPinnedLibraries` in `e2e/go/artifacts` | unit, e2e:go | `cd e2e/go && go test ./artifacts -run TestAPageLoadsOnlyPinnedLibraries` |
| T2.8 | 2.1 to 2.3 | The Apple apps draw each kind, the version sheet and comments | `ArtifactWordsTests` in `Shared/Tests/AppRulesTests`; the UI test `ArtifactKindsTests` | apple | `mise run //apps/apple:test` (dispatched) |
| T4.1 | 4.1 | A page's rows are kept by key with who wrote them, every app hears the record again, a key, value or count past its limit is refused, and from a run only the thread that made the page changes them | `TestRowsAreKeptCheckedAndToldToEveryApp` in `project/artifacts` | integration | `cd project && go test -tags integration ./artifacts` |
| T4.2 | 4.1, 4.3 | The agent writes rows with `artifact_rows`, the app reads and changes them as a page's bridge does, a script changes them with `daemon artifact rows`, another thread's write is refused, and the content host serves `/lib/bridge.js` | `TestALivePageKeepsRowsEveryoneChanges` in `e2e/go/artifacts` | e2e:go | `cd e2e/go && go test ./artifacts -run TestALivePage` |
| T4.3 | 4.2 | A person's edit is the next version in their name, the thread keeps the artifact and hears nothing, and a stale, unchanged or media edit is refused | `TestAnEditIsTheNextVersionInYourName` in `project/artifacts`; `TestYourEditIsTheNextVersion` in `e2e/go/artifacts` | integration, e2e:go | `cd e2e/go && go test ./artifacts -run TestYourEdit` |
| T4.4 | 4.3 | A schedule's later run publishes the next version of an earlier run's artifact with no proposal and takes it on | `TestAScheduleLaterRunTakesItsArtifactOn` in `project/artifacts` | integration | `cd project && go test -tags integration ./artifacts` |
| T4.5 | 4.1, 4.2 | The web answers a page's bridge and a preview only reads; a row put in one app shows at once in another's page; Edit saves the next version and the viewer moves to it | `bridge.test.ts`, `Edit.test.tsx` in `apps/pwa/app`; `live.spec.ts` in `apps/pwa/e2e` | unit, e2e:web | `mise run //apps/pwa:test`; `mise run e2e:web -- artifacts` |
| T4.6 | 4.1, 4.2 | The Apple apps take only a page's own calls, and Edit saves a doc's next version | `ArtifactBridgeCallTests` in `Shared/Tests/AppRulesTests`; the UI test `ArtifactsTests.testYourEditOfADocIsItsNextVersion` | apple | `mise run //apps/apple:test` (dispatched) |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | The broker: the intake check, the token and the content route | Old daemons have no artifact tools; old apps skip the new events | `GET /c/<forged>/` answers 404; the release workflow publishes the version | The previous release |
| 2 | Each project side updates with its computer's daemon: the records, the writer's folder, the events | A project side that has not updated answers 404 to a publish, which the tool reports | A trial thread publishes a doc and the apps show it | The previous daemon; the new tables are ignored |
| 3 | The apps: the web app with the broker; the Apple apps through Xcode Cloud | — | The trial project's Overview shows the row and the viewer opens a doc and a page | The previous web build |
