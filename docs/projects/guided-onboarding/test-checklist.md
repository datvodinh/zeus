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
- [ ] T.12 P3.1, P3.2, e2e:go: the pairing's stages reach the app. `TestPairingStatesReachTheApp`. Result:
- [ ] T.13 P3.2, e2e:go: each failure reaches the app; the daemon's errors unchanged. `TestPairingFailuresReachTheApp`. Result:
- [ ] T.14 P3.3, e2e:go and property: an ended pairing is never approvable. `TestEndedPairingIsNeverApprovable`,
      `pairing_prop_test.go`. Result:
- [ ] T.15 P3.5, e2e:web and property: no silent code renewal. `pair-code.spec.ts`. Result:
- [ ] T.16 P3.4, e2e:web: the card's stages and failures. `pairing.spec.ts`. Result:
- [ ] T.17 P3.4, e2e:web: the no-contact hint. `pairing.spec.ts`. Result:
- [ ] T.18 P3.2, e2e:go: a pairing still needs approval; the code is still one use, 10 minutes. `TestPairingStillNeedsApproval`. Result:
- [ ] T.19 P3.6, e2e:apple: the card on iPhone and the Mac. `AddMachineTests`; then `mise run check`. Result:
- [ ] T.20 P4.1, e2e:web: Getting started. `getting-started.spec.ts`. Result:
- [ ] T.21 P4.2, e2e:web: Skip leads to Getting started; New Project names what is missing. `onboarding.spec.ts`. Result:
- [ ] T.22 P4.3, e2e:apple: the Inbox list; the Mac's onboarding. `OnboardingTests`. Result:
- [ ] T.23 P4, `mise run check`. Result:
- [ ] T.24 P4, e2e:web for onboarding and machines in full: `pnpm --filter e2e-web e2e onboarding.spec.ts machines`. Result:
- [ ] T.25 P5.1, P5.2, e2e:go: the manifest flow. `TestGitHubAppManifestFlow`. Result:
- [ ] T.26 P5.1, e2e:go: its refusals. `TestGitHubAppManifestRefusals`. Result:
- [ ] T.27 P5, `mise run e2e:openapi`, `mise run //broker:check`. Result:
