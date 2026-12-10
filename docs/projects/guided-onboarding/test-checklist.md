# Guided onboarding: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md#test-design).

- [ ] T.1 P1.1, real run: `configure` on an empty downloads folder builds the six daemon builds; `install.sh` gets 200. Result: the build step run alone, 2026-12-10: six builds in 10 s; the full `configure` run waits for the stack restart the owner confirms.
- [ ] T.2 P1.3, real run: doctor's first-run list; an older broker image is reported, not started. Result: 2026-12-10 on the local stack's older image: "the broker's image is older than this checkout: mise run up" (it had started a second broker before `-cmd`, fixed); the list itself waits for the restart.
- [x] T.3 P1.4, e2e:go: `setup-link` only while unclaimed, no new token. `TestSetupLinkOnlyWhileUnclaimed`, `TestSetupLinkMakesNoToken`, `TestUnknownCommandStartsNoBroker`. Result: 2026-12-10, pass.
- [ ] T.4 P1.5, real run: `configure --smtp` fills only empty values, twice. Result: waits for a stack the owner lets this run on.
- [x] T.5 P1.2, e2e:go and unit: `broker firstrun`. `TestFirstRunReport`, `TestFirstRunReportNoPasskey`; `firstrun_test.go`. Result: 2026-12-10, pass.
- [ ] T.6 P1, `mise run //broker:check`, `mise run lint`, `mise run docs`. Result:
- [ ] T.7 P2.1, e2e:go: passkey claim with the token; refused without it or once claimed. `TestPasskeyClaim`,
      `TestPasskeyClaimRefusedWithoutToken`. Result:
- [ ] T.8 P2.1, P2.2, e2e:web: Welcome with and without the link. `welcome.spec.ts`. Result:
- [ ] T.9 P2.3, e2e:web: Add a Passkey; Not on This Device. `onboarding.spec.ts`. Result:
- [ ] T.10 P2, e2e:apple: the same on iPhone and the Mac. `OnboardingTests`. Result:
- [ ] T.11 P2, `mise run check`. Result:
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
