# Artifacts: plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). The owner approved the design, D1 to D4 and the layout picks L1 to L3 on
2026-12-16, added D5, and asked for it built, tested, merged and released phase by phase.

## Constraints

- A contract change is one pull request a phase: `proto/`, `mise run gen`, and every platform that reads it.
- The broker keeps no project records: the index, versions and bytes stay on the project's computer, and the broker
  only signs, checks and passes (phase 3 is the one place it keeps a copy: a shared version).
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
| 3 | Links: `artifact_share`, the ask, Share in the viewer, the public viewer, revoke, expiry, the broker's copy | the same | T3.x pass |
| 4 | Live pages: the bridge, edits in the app, `daemon artifact` for scripts and schedules | the same | T4.x pass |

## Order

Phase 1 first: it is the road from an agent to a screen that every later phase uses. Phase 2 makes the result
something people work on; phase 3 lets it leave the project, once comments and versions exist to review it with;
phase 4 makes pages that change on their own.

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

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | The broker: the intake check, the token and the content route | Old daemons have no artifact tools; old apps skip the new events | `GET /c/<forged>/` answers 404; the release workflow publishes the version | The previous release |
| 2 | Each project side updates with its computer's daemon: the records, the writer's folder, the events | A project side that has not updated answers 404 to a publish, which the tool reports | A trial thread publishes a doc and the apps show it | The previous daemon; the new tables are ignored |
| 3 | The apps: the web app with the broker; the Apple apps through Xcode Cloud | — | The trial project's Overview shows the row and the viewer opens a doc and a page | The previous web build |
