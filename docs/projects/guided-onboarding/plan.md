# Guided onboarding plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-10 and approved by the owner the same day; D1 to D8 answered.

## Constraints

- Work on `main` (the owner's rule); no worktree.
- Tests first, in every layer ([testing.md](../../engineering/testing.md)). W2 and W3 are bugs: each fix ships a
  property test for the rule it restores ([property-tests.md](../../engineering/property-tests.md)).
- No security check is removed, weakened or made optional; the invariants in the spec hold at every phase. A test row
  below pins each refusal that onboarding sits next to.
- A wire change is one pull request: `proto/`, `mise run gen`, broker, web and Apple. A plain HTTP route changes its
  spec in `proto/openapi/` in the same pull request ([openapi.md](../../engineering/openapi.md)).
- One stack, `.env` decides: `configure` and doctor grow flags and checks, never a second stack or a mode.
- `configure` never overwrites a value; a new flag only fills an empty one or asks.
- Product name only in `product.json`: copy in the apps and scripts reads it like today's.
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a folder
  (`apps/pwa/app/src/features/onboarding` has 15 entries: the Getting started list goes in a new feature folder,
  `features/getting-started`, used by the shell through its `index.ts`).
- What other projects own is shown when present and not built here: the machine fingerprint and step-up on approve
  ([security-hardening](../security-hardening/README.md)), Finish setup ([operations-and-release](../finished/operations-and-release/README.md)),
  the GitHub row ([contract-leftovers](../finished/contract-leftovers/README.md) H7).

## Spikes

Run before the phase that rests on them. None has been run.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | GitHub's App manifest flow completes against a broker at `http://localhost:8080` and at a domain: GitHub redirects back with a code the broker exchanges for the App's id, key and webhook secret | GitHub refuses a localhost redirect, or the exchange needs more than the one code | A throwaway GitHub organization; a local stack and a domain stack | | |
| S2 | A passkey registration carrying the setup token claims the workspace in Safari and Chrome on macOS, Chrome on Linux and Windows, and the iPhone app | Any of them fails to register a resident key (then that platform leads with email, D1's basis) | `249aca35` local stack; macOS 26, Ubuntu 24.04, Windows 11, iOS 26 | | |
| S3 | The first run after the claim, walked in a browser on a fresh local stack at desktop and phone width, shows no finding the spec lacks | A new finding (then it goes into the spec and, if it changes a screen, the prototype, before P2) | `mise run configure` at `249aca35`, Chrome, 1300 px and 390 px | | |
| S4 | `configure` can fetch the daemon binaries and the signed manifest of the stack's version from the release, without goreleaser on the server | No release holds them yet (then `configure` builds them with `mise run downloads` when goreleaser is there, and doctor says what to run when it is not) | A fresh Linux server, the release of operations-and-release P3 or P4 | Disproved, 2026-12-10: no daemon release exists (`gh release list` shows only a draft). `VERSION=0.0.0-dev mise run //worker/daemon:dist` built all six in 10 s on a warm Mac | `configure` builds the downloads with the goreleaser mise pins; fetching from a release waits for operations-and-release |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | The operator's first run: `configure` gets the daemon downloads; the first-run list at the end of `configure` and in doctor; `mise run setup-link`; `configure --smtp`; `broker firstrun` with times taken from the records (D8: no counters of their own) | S4 recorded; `mise run //broker:check`; `mise run lint`; T.1 to T.6 pass |
| P2 | Claiming and the passkey: Welcome with and without the setup link, Create a Passkey first (D1), the required passkey step with Not on This Device (D2); web and Apple | S2, S3 recorded; `mise run check`; T.7 to T.11 pass |
| P3 | Pairing that shows its progress: the setup code's pairing state on the wire, pushed as a fleet event; the card's stages and failures on web and Apple; no silent renewal (D6); an ended pairing never offered for approval; the no-contact hint (D5) | `mise run check`; `mise run //broker:check`; T.12 to T.19 pass |
| P4 | The Getting started list (D4); Skip on Pair leads to it; New Project names what is missing; onboarding on the Mac | `mise run check`; T.20 to T.24 pass |
| P5 | The GitHub App from `configure --github-app` through the manifest flow (D3) | S1 recorded; `mise run //broker:check`; `mise run e2e:openapi`; T.25 to T.27 pass |

## Order

S3 runs first: it may add findings before any screen is built. P1 and P2 are independent. P3 is the core of the
worker journey and carries the only `proto/` change; it shows the fingerprint and step-up once security-hardening's
sections 2 and 3 are in, and Approve without step-up until then, as today. P4 reads what P1 to P3 report, so it comes
after them. P5 waits for S1 and is the only phase with a new HTTP route.

## Contract

- `proto/`: `SetupCode` gains `PairingState state` (`waiting`, `joining`, `awaiting_approval`, `approved`,
  `online`, `failed`) and `PairingFailure failure` (`code_used`, `code_expired`, `signature`, `denied`,
  `approval_timeout`), plus the machine id once known; the fleet stream emits `setup_code.updated`. Additive: an old
  app ignores it.
- `interaction-contract.md`: v1.61 (P2) for the passkey step and Welcome, v1.62 (P3) for the pairing stages in Add a
  Machine, then Getting started in P4. contract-leftovers had planned v1.61 to v1.65 for itself; it takes the next
  numbers when it is built.
- `proto/openapi/`: `POST /v1/auth/recovery/new` and `recoveryCodes` in the auth state (P2); `GET
  /v1/github/app/new` and its callback (P5).
- No migration for P3 if the state lives on the setup code row's existing columns plus one; the plan settles it in
  P3.1, and any migration is additive.

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | `configure` on a computer whose downloads folder is empty builds the six daemon builds there, so `install.sh` gets 200 for each OS. The e2e suites never use the stack (deploy/AGENTS.md), so this is a recorded real run | a real `mise run configure` on a fresh stack | real run | `mise run configure`, then `curl -fsSI <public-url>/v1/download/daemon-linux-amd64` |
| P1 | doctor prints the broker's first-run list, and a broker image older than the scripts is reported, not started a second time | a real `mise run doctor` on the stack before and after `mise run up` | real run | `mise run doctor` |
| P1 | A command the broker does not know, as a word or `-cmd`, exits at once and starts no broker | `TestUnknownCommandStartsNoBroker` in `e2e/go/auth` | e2e:go | `cd e2e/go && go test ./auth -run TestUnknownCommandStartsNoBroker` |
| P1 | `setup-link` prints the claim link while unclaimed and refuses once claimed; it never makes a new token | `TestSetupLinkOnlyWhileUnclaimed`, `TestSetupLinkMakesNoToken` in `e2e/go/auth` | e2e:go | `cd e2e/go && go test ./auth -run TestSetupLink` |
| P1 | `configure --smtp` fills only empty mail settings in OpenBao, takes the URL off the command line, and restarts the broker | a real `mise run configure --smtp` on a stack, run twice | real run | `mise run configure --smtp` |
| P1 | `broker firstrun` reports downloads, mail, the claim (with the link only while unclaimed), passkeys, computers, the GitHub App and projects, with times taken from the records | `TestFirstRunReport`, `TestFirstRunReportNoPasskey` in `e2e/go/auth`; render tests in `broker/internal/gateway/workspaces/firstrun_test.go` | e2e:go, unit | `cd e2e/go && go test ./auth -run TestFirstRun`; `mise run //broker:test` |
| P2 | A passkey registration with the setup token claims the workspace; without it, or once claimed, it is refused | `TestPasskeyClaim`, `TestPasskeyClaimRefusedWithoutToken` in `e2e/go/auth` | e2e:go | `cd e2e/go && go test ./auth -run TestPasskeyClaim` |
| P2 | Welcome with `#setup=` offers Create a Passkey first; without it, says the broker has no owner and shows no sign-in field | `welcome.spec.ts` in `apps/pwa/e2e/tests` | e2e:web | `pnpm --filter e2e-web e2e welcome.spec.ts` |
| P2 | An owner who claimed with email meets Add a Passkey; Not on This Device shows recovery codes and leaves the Getting started item | `onboarding.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e onboarding.spec.ts` |
| P2 | The same on iPhone, and the Mac | `OnboardingTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/OnboardingTests` |
| P3 | The setup code's state moves waiting, joining, awaiting approval, approved, online as a daemon pairs, and the app hears each | `TestPairingStatesReachTheApp` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestPairingStatesReachTheApp` |
| P3 | Refused: a used code, an expired code, a bad signature, a denial and a time-out each end the pairing with its failure on the code, and the daemon still gets today's error | `TestPairingFailuresReachTheApp` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestPairingFailuresReachTheApp` |
| P3 | W3: a machine whose pairing ended is never offered for approval, and approving it is refused | `TestEndedPairingIsNeverApprovable` in `e2e/go/fleet`; `pairing_prop_test.go` in `broker/pkg/fleet` | e2e:go, property | `cd e2e/go && go test ./fleet -run TestEndedPairingIsNeverApprovable`; `mise run //broker:test` |
| P3 | W2: a code is never replaced without the card marking the old command expired | `pair-code.spec.ts` in `apps/pwa/e2e/tests/machines`; a property test beside `usePairCode` | e2e:web, property | `pnpm --filter e2e-web e2e pair-code.spec.ts` |
| P3 | The Add a Machine card and the Pair step show each stage and each failure with its action | `pairing.spec.ts` in `apps/pwa/e2e/tests/machines` | e2e:web | `pnpm --filter e2e-web e2e pairing.spec.ts` |
| P3 | No contact for a minute shows the hint; contact replaces it | `pairing.spec.ts` | e2e:web | as above |
| P3 | The same card on iPhone and the Mac | `AddMachineTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/AddMachineTests` |
| P3 | Invariant kept: a pairing still needs the owner's approval and cannot be always-allowed; the code is still one use, 10 minutes | `TestPairingStillNeedsApproval` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestPairingStillNeedsApproval` |
| P4 | Getting started shows the five items, ticks them as they happen, stays until done or dismissed | `getting-started.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e getting-started.spec.ts` |
| P4 | Skip on Pair leads to Getting started; New Project names the missing host and repository and offers the step | `onboarding.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e onboarding.spec.ts` |
| P4 | Getting started heads the Inbox on iPhone; the Mac runs onboarding on a new workspace | `OnboardingTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml -f only=AppUITests/OnboardingTests` |
| P5 | `broker -cmd github-app` gives a link; GitHub's callback hands the code to the command, which writes the key to the data folder and prints the id, never a secret; with them in the broker's settings (what `configure` puts in OpenBao before its restart) repositories list | `TestGitHubAppManifestFlow` in `e2e/go/codehost` (GitHub faked) | e2e:go | `cd e2e/go && go test ./codehost -run TestGitHubAppManifestFlow` |
| P5 | Refused: a link or callback with a wrong, reused or expired state, or once an App is set | `TestGitHubAppManifestRefusals` in `e2e/go/codehost` | e2e:go | `cd e2e/go && go test ./codehost -run TestGitHubAppManifestRefusals` |
| P5 | The new routes match their OpenAPI spec | the OpenAPI check | e2e:go | `mise run e2e:openapi` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | `configure`, doctor, `setup-link` (P1) | Not affected: scripts only, and one read-only broker command | On the owner's server: `mise run doctor` shows the first-run list; a fresh local stack fetches downloads | `git checkout` the previous scripts |
| 2 | Broker and web app with P2 | Old apps keep email-first sign-in; the broker accepted a passkey claim already | A fresh local stack claimed with a passkey | Previous broker and web images |
| 3 | Broker, web app with P3 (wire v1.62) | Old daemon: unchanged, the stages are the broker's. Old apps: ignore the new event and keep "Waiting for your computer" | Pair a computer on the owner's server and watch the stages | Previous images; the fields are additive |
| 4 | Apple apps with P2 to P4 | An old broker: the app hides stages it does not get | TestFlight build on an iPhone and the Mac against the owner's broker | Previous TestFlight build |
| 5 | Web app with P4 | — | Getting started on a new workspace | Previous web image |
| 6 | Broker with P5 | — | `configure --github-app` on a local stack and on the owner's server | Previous broker; the App stays in OpenBao |
