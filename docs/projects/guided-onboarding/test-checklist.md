# Guided onboarding: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md#test-design).

- [ ] T.1 P1.1, e2e:go: `configure` leaves downloads `install.sh` can fetch. `TestConfigureLeavesDaemonDownloads`. Result:
- [ ] T.2 P1.3, e2e:go: doctor's first-run list and its warnings. `TestDoctorFirstRunList`. Result:
- [ ] T.3 P1.4, e2e:go: `setup-link` only while unclaimed, no new token. `TestSetupLinkOnlyWhileUnclaimed`. Result:
- [ ] T.4 P1.5, e2e:go: `configure --smtp` fills only empty values. `TestConfigureSMTPFillsOnlyEmpty`. Result:
- [ ] T.5 P1.2, e2e:go: `broker firstrun` reports and sends nothing out. `TestFirstRunReport`. Result:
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
