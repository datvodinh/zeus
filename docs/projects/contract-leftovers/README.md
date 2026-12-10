# Contract leftovers

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; design and questions next;
> nothing built.
> Scope: proto, broker, project side, client core, web and Apple apps; contract change (each item either built or
> taken out of the contract); migration none expected.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

The [interaction contract](../../product/interaction-contract.md) promises features that were designed with a
contract section, half built (usually the broker and the wire) and never finished in the apps, or never built at all.
Each is small; together they leave wire fields that nothing reads and screens that promise more than they do. This
project decides, item by item, whether to build it or take it out of the contract, so the contract says what is true.

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | `Thread.desktop` is in the contract (live thumbnails on cards) but not on the wire | `proto/protocol/v1/common.proto:100-143`, `interaction-contract.md:183` | No card can show a live thumbnail |
| H2 | `thread.steps` and the step pictures are built; no app or the core reads them | `proto/protocol/v1/threads.proto:73`, `project/side/http.go:10` | Tapping a step shows the tool call, not the screen as it was |
| H3 | Projects cannot be deleted; `ProjectRemoved` is defined and never sent; no app lists archived projects | `proto/protocol/v1/events.proto:462` | A project lives for ever |
| H4 | The push for a question names the project and thread only; Apple registers only an approval category | `broker/internal/server/devices.go:146-175`, `apps/apple/App/Sources/Services/Push.swift:26-29` | A question cannot be answered from the notification |
| H5 | `Settings.switch_on_limit` and `switch_back_after_reset` are set as defaults and read nowhere; failover always happens | `project/side/settings.go:16`, `project/chat/wakes.go:101-128` | The contract offers switches that do nothing (`interaction-contract.md:120`) |
| H6 | Settings > Network (block list, only listed hosts) is read by the broker and has no screen; the credentials' "Ask each time" switch is still shown and no longer asks | `project/policy/policy.go:89-126`, `apps/pwa/app/src/features/credentials/CredentialDetail.tsx:105`, `apps/apple/App/Sources/Features/Credentials/CredentialScreens.swift:225` | A switch that lies; a setting nobody can change |
| H7 | Onboarding's GitHub row still stores a `github_token` | `apps/pwa/app/src/features/onboarding/GitHubConnect.tsx:73`, `apps/apple/App/Sources/Features/Onboarding/OnboardingScreens.swift:121` | Against "nothing stored that a worker could hold itself" |
| H8 | The coordinator's quiet line says "no login for", not sign-in | `apps/shared/client-core/src/screens.rs:461` | Wording the contract retired |
| H9 | `Request.idem` and `Subscribe.detail` are never read | `proto/protocol/v1/frames.proto:40,267` | Wire fields that promise idempotency and summaries |
| H10 | One read mark per project, shared by the workspace | `project/projects/rows.go:109` | Becomes wrong with a second member |
| H11 | ETAs on covers and steps, and a machine's last frame on its tile | gaps.md, Protocol and clients | The design system draws what the broker cannot give |
| H12 | Thumbnails for PDFs and videos | `project/files/app.go:7-8,26`, `apps/apple/App/Sources/Features/Files/Files.swift:135` | Images only |
| H13 | The `open_pull_request` tool says base defaults to the default branch; the broker uses the integration branch | `worker/daemon/mcp/tools.go:36`, `project/forge/forge.go:197-201` | An agent is told the wrong base |

## What stays

Every contract section that is built and true. The question panels, the model capsule and sign-ins on each worker.

## Design

To write at stage 2: one row per finding, build or remove, each with the contract section it changes. Removals are
one pull request (contract, proto, every platform), as the repo's rules ask.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Live thumbnails on cards (H1) | Build `Thread.desktop`; remove from the contract | Wait for [remote-desktop](../remote-desktop/README.md) | 60%: that project changes how screens are served | | |
| D2 | Limit switches (H5) | Wire them up; remove them | Remove; the [usage](../usage/README.md) design replaces them | 70%: usage designs a backup at a limit | | |
| D3 | Project delete (H3) | Build with a step-up; archive only | Build with step-up | 65%: a small team will make test projects | | |
| D4 | ETAs and the machine frame (H11) | Build; take out of the design system | Take out | 70%: the broker has no estimate and no plan to make one | | |
| D5 | Read marks per person (H10) | Now; with team workspaces | With [team-workspaces](../team-workspaces/README.md) | 80%: one person today | | |

## Out of scope

The web catching up with the Mac ([web-catches-up](../web-catches-up/README.md)), the Mac app's own rows
([apple-apps-finish](../apple-apps-finish/README.md)), Effort and model lists ([harness-adapters](../harness-adapters/README.md)).
