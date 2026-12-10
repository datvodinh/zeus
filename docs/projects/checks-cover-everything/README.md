# The checks cover everything

> Status, 2026-12-10: Designing. Findings written from an audit of the repo at `4c9148ea`; design and questions next;
> nothing built.
> Scope: CI workflows, mise tasks, tests in Go, Rust, TypeScript and Swift; no contract change; no migration.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

[testing.md](../../engineering/testing.md) says every package has unit tests and [development.md](../../engineering/development.md)
says CI fails on any generated drift. Neither is fully true, two end-to-end tests fail on Linux, and one known race is
skipped. A check that does not run is a promise nobody keeps, so this project makes the checks match the rules.

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | `gen:verify` does not diff `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` or `CoreFFI/gen`, and Swift wire types are outside it | `mise.toml:121` | Generated Swift can drift unseen |
| H2 | No CI job builds the Tauri shell when `apps/shared/` or `apps/pwa/app` change; `desktop.yml` runs only on `apps/pwa/desktop/**` | `.github/workflows/ci.yml:52`, `desktop.yml:6-12` | A core change breaks the desktop until the weekly run |
| H3 | No `_test.go` in `shared/common/stategit`, `shared/common/who`; only integration-tagged tests in `project/carry`, `broker/internal/worker/standby`, `broker/pkg/lease` | the packages | `mise run test` checks nothing there |
| H4 | No tests in the Rust `xtask`, `uniffi-bindgen` and the Tauri shell | `apps/shared/`, `apps/pwa/desktop/src-tauri` | |
| H5 | The Apple project has no unit test target | `apps/apple/Project.swift:151,161` | Owned by [apple-apps-finish](../apple-apps-finish/README.md) H8; listed here so the rule's exceptions are in one place |
| H6 | Two end-to-end tests fail on Linux with the agent's network namespace on: `connections` `TestTheAgentSeesAStandIn` and `forge` `TestCoordinatorMergesIntoIntegration` | [gaps.md](../../engineering/gaps.md#machines-and-operations) | The suite is red on the server it is meant to run on |
| H7 | `coordinator.TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt` is skipped: a tool call can overtake the text before it | `worker/daemon/coordinator/wake_test.go:105`, `live.go` | A known ordering bug in the chat |
| H8 | `//apps/apple:test` runs every scheme, the Mac UI tests included | `apps/apple/mise.toml` | Running it on the self-hosted Mac takes the owner's screen |
| H9 | `gitleaks` is not pinned by mise | `tools/publish/snapshot.sh:46-49` | The public snapshot's refusal check depends on what is installed |
| H10 | No task or job runs the TLA+ models | `docs/engineering/formal/` | A change to runs can break a model silently |

## What stays

The test layers and rules; the end-to-end suites; Apple tests dispatched by hand.

## Design

To write at stage 2: extend `gen:verify` (H1), add the desktop lane to `ci.yml` (H2), write the missing unit tests
(H3, H4), fix the two Linux failures and the race (H6, H7), scope `//apps/apple:test` to the iPhone and iPad schemes
(H8), pin gitleaks (H9).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Swift generation in `gen:verify` (H1) | On a Mac job; leave it out and say so | Tokens and CoreFFI in `gen:verify` on Linux if they generate there, Swift wire types on the Mac | 55%: needs a check of which generators run on Linux | | |
| D2 | TLC in CI (H10) | Weekly job; by hand only | Weekly job | 70%: the models take seconds | | |

## Out of scope

Hosting the CI runner ([operations-and-release](../operations-and-release/README.md) H6).
