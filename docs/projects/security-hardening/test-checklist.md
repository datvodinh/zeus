# Security hardening: test checklist

One test run per item. Authoritative for test state. Designs and commands are in [plan.md](plan.md#test-design).

- [ ] T.1 P1.1, lint and gen: field 5 reserved, fields generated. `mise run //proto:breaking`, `mise run gen:verify`.
      Result:
- [ ] T.2 P1.2, unit and property: `TestMachineFingerprint`, `TestFingerprintChangesWithTheKey` in `shared/common`.
      Result:
- [ ] T.3 P1.2, e2e:go: `TestPairingCardShowsTheFingerprint` in `e2e/go/fleet`. Result:
- [ ] T.4 P1.3, e2e:go, unit, property: `TestApprovingAComputerNeedsStepUp` in `e2e/go/fleet`;
      `TestResolvePairNeedsStepUp`, `TestNoComputerIsApprovedWithoutStepUp` in `project/inbox`. Result:
- [ ] T.5 P1.3, e2e:go: `TestOpeningTheEditorNeedsStepUp` in `e2e/go/editor`. Result:
- [ ] T.6 P1.4, unit and e2e:web: `stepped.test.ts`, `ApprovalDetail.test.tsx`, `inbox.spec.ts` (pair card with a
      virtual authenticator). Result:
- [ ] T.7 P1.4, unit and e2e:web: `EditorFrame.test.tsx`, `editor.spec.ts`. Result:
- [ ] T.8 P1.5, e2e:web: the fingerprint line in `inbox.spec.ts` and `pair.spec.ts`. Result:
- [ ] T.9 P1.5, e2e:apple: `PairCardTests`, `gh workflow run apple.yml --ref main -f only=AppUITests/PairCardTests`.
      Result:
- [ ] T.10 P1.6, unit and property: `TestReleaseIsCheckedBeforeItIsServed`, `TestOnlyCheckedFilesAreServed` in
      `broker/pkg/fleet`. Result:
- [ ] T.11 P1.6, e2e:go: `TestInstallScriptChecksTheDownload` in `e2e/go/fleet`. Result:
- [ ] T.12 P1.6, e2e:go on Windows: `TestWindowsInstallChecksTheDownload`. Result:
- [ ] T.13 P1.6, e2e:go: `TestUnsignedReleaseFollowsTheOperator` (D4). Result:
- [ ] T.14 P1.7, e2e:go and integration: `TestSignInsAreAudited` in `e2e/go/auth`; `OnSignIn` cases in
      `broker/pkg/auth`. Result:
- [ ] T.15 P1.8, e2e:go: `TestBrokerKeysStayInOpenBao` in `e2e/go/fleet`. Result:
- [ ] T.16 P1.8, unit and property: `TestBlobKeyNeedsOpenBao`, `TestASealedKeyIsNeverReplaced` in `project/blob`.
      Result:
- [ ] T.17 P1.9, unit on Windows by hand: `keystore_windows_test.go`. Result:
- [ ] T.18 P1.9, unit on macOS by hand: `keystore_darwin_test.go`, and a signed self-update with no prompt. Result:
- [ ] T.19 P1.9, unit and property: `TestKeyFileStaysUntilTheTrialPasses` in `worker/daemon/update`,
      `TestTheMachineKeyIsNeverRemade` in `keystore`. Result:
- [ ] T.20 P1.10, unit: `tests/test_labels.py` in `worker/sandbox`. Result:
- [ ] T.21 P1.10, unit and property: `TestComputerActionClass`, `TestARiskyWordIsNeverPlainCuAction` in
      `worker/daemon/runner`. Result:
- [ ] T.22 P1.10, unit and property: `TestComputerClassesAreOnTheShortList`, `TestNoAllowRuleSkipsAComputerClass` in
      `project/policy`. Result:
- [ ] T.23 P1.10, e2e:go: `TestComputerSendAsks` in `e2e/go/desktops`. Result:
- [ ] T.24 P1.11, unit: `desktop.test.ts` in `apps/pwa/desktop`; S3 recorded. Result:
- [ ] T.25 Lane checks at the last commit: `mise run check`, `mise run //broker:check`, `//project:check`,
      `//shared:check`, `//worker/daemon:check`, `//worker/sandbox:test`, `//apps/pwa:check`, `mise run integration`,
      `mise run docs`, `mise run structure`. Result:
