# Guided onboarding: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md#test-design).

- [ ] T.1 P1.1, real run: `configure` on an empty downloads folder builds the six daemon builds; `install.sh` gets 200. Result: the build step run alone, 2026-12-10: six builds in 10 s; the full `configure` run waits for the stack restart the owner confirms.
- [ ] T.2 P1.3, real run: doctor's first-run list; an older broker image is reported, not started. Result: 2026-12-10 on the local stack's older image: "the broker's image is older than this checkout: mise run up" (it had started a second broker before `-cmd`, fixed); the list itself waits for the restart.
- [x] T.3 P1.4, e2e:go: `setup-link` only while unclaimed, no new token. `TestSetupLinkOnlyWhileUnclaimed`, `TestSetupLinkMakesNoToken`, `TestUnknownCommandStartsNoBroker`. Result: 2026-12-10, pass.
- [ ] T.4 P1.5, real run: `configure --smtp` fills only empty values, twice. Result: waits for a stack the owner lets this run on.
- [x] T.5 P1.2, e2e:go and unit: `broker firstrun`. `TestFirstRunReport`, `TestFirstRunReportNoPasskey`; `firstrun_test.go`. Result: 2026-12-10, pass.
- [ ] T.6 P1, `mise run //broker:check`, `mise run lint`, `mise run docs`. Result:
- [x] T.7 P2.1, e2e:go: passkey claim with the token; refused without it or once claimed. `TestPasskeyClaim`,
      `TestPasskeyClaimRefusedWithoutToken`. Result: 2026-12-10 pass (`e2e/go/auth/claim_test.go`, with
      `TestRecoveryCodesWithoutPasskey` and `TestRecoveryCodesRefusedWithPasskey`; `./auth` and `./openapi` pass; broker
      `recovery_integration_test.go` passes).
- [x] T.8 P2.1, P2.2, e2e:web: Welcome with and without the link. `welcome.spec.ts`. Result: 2026-12-10 pass, 3 of 3
      (`tests/onboarding/welcome.spec.ts`); `signin.spec.ts` 3 of 3 after its Welcome steps changed.
- [x] T.9 P2.3, e2e:web: Add a Passkey; Not on This Device. `onboarding.spec.ts`. Result: 2026-12-10 pass, 3 of 3
      (moved to `tests/onboarding/`; its stale Dev tab click, gone since #209, removed).
- [ ] T.10 P2, e2e:apple: the same on iPhone and the Mac. `OnboardingTests`. Result: 2026-12-10 not run: written
      (`e2e/apple/Tests/Onboarding/OnboardingTests.swift`), but this Mac has only the command line tools, no Xcode, so
      the app was not built; swift format passes, SwiftLint needs Xcode. Dispatch `apple.yml`. The Mac has no onboarding until P4.
- [ ] T.11 P2, `mise run check`. Result: 2026-12-10 not green for reasons outside P2: P3's work in progress fails
      `PairScreen.test.tsx`, `AddMachineSheet.test.tsx`, clippy and Biome; `TestAnEmailCodeExpires` (integration) fails on
      the Docker clock. P2's own: Vitest 102 of 102 in App and onboarding, `//broker:test`, golangci-lint on `pkg/auth` and
      `e2e/go/auth`, `mise run docs`, the comments lint, and `mise run structure` for P2's files pass.
- [x] T.12 P3.1, P3.2, e2e:go: the pairing's stages reach the app. `TestPairingStatesReachTheApp`. Result: 2026-12-10
      pass (a83aa469); `e2e/go/fleet` whole package ok (137 s), `TestPairingMovesItsSetupCodeAndTellsTheApps` (integration) pass.
- [x] T.13 P3.2, e2e:go: each failure reaches the app; the daemon's errors unchanged. `TestPairingFailuresReachTheApp`. Result:
      2026-12-10 pass, 5 of 5 subtests (signature, used, expired, denial, time-out) (a83aa469).
- [ ] T.14 P3.3, e2e:go and property: an ended pairing is never approvable. `TestEndedPairingIsNeverApprovable`,
      `pairing_prop_test.go`. Result: 2026-12-10 pass (a83aa469); the property fails with `approvable` or
      `afterPairingEnded` broken; `//broker:integration` `pkg/fleet` ok.
- [x] T.15 P3.5, e2e:web and property: no silent code renewal. `pair-code.spec.ts`. Result: 2026-12-10 pass, 2 of 2
      (a83aa469); `usePairCode.prop.test.ts` pass, fails with the old renewal put back; `usePairCode.test.tsx` 13 of 13.
- [x] T.16 P3.4, e2e:web: the card's stages and failures. `pairing.spec.ts`. Result: 2026-12-10 pass, 3 of 3 (a83aa469);
      `tests/machines` and `tests/onboarding` 25 of 25 (`about`, `coordinator`, `machines` now press Done after approving).
- [x] T.17 P3.4, e2e:web: the no-contact hint. `pairing.spec.ts`. Result: 2026-12-10 pass (a83aa469).
- [x] T.18 P3.2, e2e:go: a pairing still needs approval; the code is still one use, 10 minutes. `TestPairingStillNeedsApproval`. Result:
      2026-12-10 pass (a83aa469).
- [ ] T.19 P3.6, e2e:apple: the card on iPhone and the Mac. `AddMachineTests`; then `mise run check`. Result: 2026-12-10
      not run: written (`e2e/apple/Tests/Machines/AddMachineTests.swift`), but this Mac has no Xcode; dispatch `apple.yml`.
      `mise run check` not green for reasons outside P3 (`pkg/auth` and `RecoverScreen.tsx` in flight, the `worker/daemon`
      comments lint, `TestAnEmailCodeExpires`); P3's own lanes pass: `//apps/pwa:check` (app 1599), `//apps/shared:check`,
      golangci-lint, `mise run structure`, `mise run docs`.
- [x] T.20 P4.1, e2e:web: Getting started. `getting-started.spec.ts`. Result: 2026-12-11 pass, 3 of 3 (the five
      items ticking live, dismissed and gone after a reload; ticked once then gone; the phone's Projects); Vitest
      `items.test.ts` and `GettingStarted.test.tsx` 12 of 12 (a85dc88a).
- [x] T.21 P4.2, e2e:web: Skip leads to Getting started; New Project names what is missing. `onboarding.spec.ts`. Result:
      2026-12-11 pass, 4 of 4 (a broker with no GitHub App: `noGitHubApp` in the web stack); `App.test.tsx` (Skip on
      Pair, Skip on New Project, the sidebar's list) and `NewProjectSheet.test.tsx` pass (a85dc88a).
- [ ] T.22 P4.3, e2e:apple: the Inbox list; the Mac's onboarding. `OnboardingTests`. Result: 2026-12-11 not run:
      written (`testSkipOnPairFinishesOnboardingAndGettingStartedHeadsTheInbox`,
      `testGettingStartedOnceDismissedStaysGone`; `MacShotsTests` marks its empty workspace onboarded), but this Mac has
      no Xcode, so the app was not built. Dispatch `gh workflow run apple.yml -f only=AppUITests/OnboardingTests`.
- [ ] T.23 P4, `mise run check`. Result: 2026-12-11 not green for a reason outside P4: `mise run lint` fails only on
      `tools/formal/check.test.mjs`, another session's untracked work, which stops `check` there. P4's own: `mise run
      structure` ok, `mise run docs` 0 problems, every other lint lane (golangci-lint 0 issues in `e2e/go`, comments,
      colors) passes, `//apps/pwa:check` passes (app 1623, ui 222, client 94). The Go lanes P4 does not touch were not run.
- [x] T.24 P4, e2e:web for onboarding and machines in full: `pnpm --filter e2e-web e2e onboarding.spec.ts machines`. Result:
      2026-12-11 `onboarding machines` 31 of 31 pass. The whole web suite: 86 pass, 5 skipped, 4 fail (`agents.spec.ts:41`,
      three in `screen.spec.ts`), and the same 4 fail with Getting started switched off, so not P4's.
- [x] T.25 P5.1, P5.2, e2e:go: the manifest flow. `TestGitHubAppManifestFlow`. Result: 2026-12-10 pass, against the
      stand-in GitHub (`e2e/go/codehost/manifest.go`); unit tests in `broker/pkg/githubapp` pass. `configure.sh`'s part
      (the move, `secret.sh`, the restart) is stood in for by the test and not run on a real stack (S1).
- [x] T.26 P5.1, e2e:go: its refusals. `TestGitHubAppManifestRefusals`. Result: 2026-12-10 pass (wrong, used and
      expired state; the command and both routes with an App set).
- [ ] T.27 P5, `mise run e2e:openapi`, `mise run //broker:check`. Result: 2026-12-10 `//broker:check` passes; `mise
      run docs` passes; `mise run lint` and `mise run structure` fail only on other work in progress (daemon
      `coordinator/live_test.go`, `e2e/go/stack/rawpair.go`, `usePairCode.ts`, a web spec's format, `core_test.rs`,
      `e2e/go/stack` and `e2e/apple/Tests` at 16 files). `mise run e2e:openapi` not run (the whole Go and web suites,
      with other phases half done): the codehost tests under `E2E_OPENAPI_COVER` drive `githubAppNew` and
      `githubAppCallback` to success with no violation; `./codehost ./auth ./openapi ./forge` pass.
- [x] T.28 P2.5, e2e:go: email off without mail, on with the outbox. `TestEmailSignInOffWithoutMail`,
      `TestEmailSignInOnWithOutbox`. Result: 2026-12-10 pass; unit `TestEmailSignInIsOffWithoutMail` and the providers
      table pass; `./auth` and `./openapi` pass.
- [x] T.29 P2.5, e2e:web: Welcome and Sign In with no mail. `welcome.spec.ts`. Result: 2026-12-10 pass;
      `tests/onboarding` 8 of 8, `signin` 4 of 4; Vitest app and onboarding 208 of 208, client `auth.test.ts` 32 of 32.
- [x] T.30 P2.6, e2e:go: the owner link. `TestOwnerLink` (refused unclaimed; file 0600 with no plain token; wrong,
      reused, replaced and expired refused; one user, two passkeys; the new passkey signs in). Result: 2026-12-10 pass;
      integration `TestAnOwnerLinkAddsAPasskeyToTheOwnerOnceWithAFullSession` passes.
- [x] T.31 P2.6, e2e:web: Add a New Passkey. `recover.spec.ts`. Result: 2026-12-10 pass.
- [x] T.32 P2.5, P2.6, `mise run //broker:check`, `mise run lint`, `mise run structure`, `mise run docs`. Result:
      2026-12-10 all pass (lint skips Swift: no SwiftLint without Xcode).
- [x] T.33 P3.7, unit and e2e:web: the fingerprint on the card through Is Ready, and Approve with Passkey.
      `approve.test.tsx`, `PairScreen.test.tsx`, `AddMachineSheet.test.tsx`; `pairing.spec.ts` (Approve with Passkey,
      the fingerprint on Is Ready), `onboarding.spec.ts` (no passkey on the device: Approve and Add; the fingerprint on
      the approval and on Is Ready). Result: 2026-12-14 pass: Vitest machines, onboarding and components 225 of 225;
      Playwright `pairing.spec.ts` and `onboarding.spec.ts` 7 of 7.
- [ ] T.34 P3.7, e2e:apple: `AddMachineTests` (the fingerprint on approval and on Is Ready, Approve with Passkey).
      Result: 2026-12-14 not run: written, but this Mac has no Xcode; dispatch `apple.yml`.
