# Security hardening: test checklist

One test run per item. Authoritative for test state. Designs and commands are in [plan.md](plan.md#test-design).

- [x] T.1 P1.1, lint and gen: field 5 reserved, fields generated. `mise run //proto:breaking`, `mise run gen:verify`.
      Result: 2026-12-11, 4ff9c152: `gen:verify` and `buf lint` pass; `buf breaking` (`PACKAGE`) names only the
      reserved `RunAssigned` field 5, the deletion D3 decided (README, Changed in the build).
- [x] T.2 P1.2, unit and property: `TestMachineFingerprint`, `TestFingerprintChangesWithTheKey` in `shared/common`.
      Result: 2026-12-11, 09aecc0b: pass (`mise run //shared:check`), with `machinePB` and `RequestPair` cases.
- [x] T.3 P1.2, e2e:go: `TestPairingCardShowsTheFingerprint` in `e2e/go/fleet`. Result: 2026-12-11, 09aecc0b: pass.
- [x] T.4 P1.3, e2e:go, unit, property: `TestApprovingAComputerNeedsStepUp` in `e2e/go/fleet`;
      `TestResolvePairNeedsStepUp`, `TestNoComputerIsApprovedWithoutStepUp` in `project/inbox`. Result: 2026-12-11,
      04312b3c: pass; the two `project/inbox` tests need Postgres (`integration` tag), plus
      `TestApprovingAComputerAsksForStepUpFirst` in `broker/internal/gateway`. `e2e/go` fleet, editor, inbox and auth
      pass; `desktops/realscreen_test.go` (changed to clear the step-up) needs Linux X11 and runs in CI only.
- [x] T.5 P1.3, e2e:go: `TestOpeningTheEditorNeedsStepUp` in `e2e/go/editor`. Result: 2026-12-11, 04312b3c: pass.
- [x] T.6 P1.4, unit and e2e:web: `stepped.test.ts`, `ApprovalDetail.test.tsx`, `inbox.spec.ts` (pair card with a
      virtual authenticator). Result: 2026-12-11: pass, with `WaitingMachine.test.tsx` for Machines' Approve. A
      cancelled passkey is covered by the unit tests only: the virtual authenticator always says yes.
- [x] T.7 P1.4, unit and e2e:web: `EditorFrame.test.tsx`, `editor.spec.ts`. Result: 2026-12-11: pass.
- [x] T.8 P1.5, e2e:web: the fingerprint line in `inbox.spec.ts` and `pair.spec.ts`. Result: 2026-12-11: pass
      (`pairing.spec.ts`, the file's name), with `MachineAbout.test.tsx` for About. `CI=1` Playwright over
      `inbox.spec.ts`, `machines/`, `onboarding/` and `phone.spec.ts`: 46 passed.
- [ ] T.9 P1.5, e2e:apple: `PairCardTests`, `gh workflow run apple.yml --ref main -f only=AppUITests/PairCardTests`.
      Result: parked, 2026-12-11: no Xcode on this machine; dispatched by hand per `docs/engineering/ci.md`.
- [x] T.10 P1.6, unit and property: `TestReleaseIsCheckedBeforeItIsServed`, `TestOnlyCheckedFilesAreServed` in
      `broker/pkg/fleet`. Result: 2026-12-11: pass (`mise run //broker:check`), with `TestTheShellScriptRunsOnlyAMatchingDownload`
      (install.sh run with `sha256sum` and with `shasum` on macOS), `TestSetupCodeFollowsTheDownloads` (integration)
      and the first-run list's cases; the property fails with the check taken out of `Download`.
- [x] T.11 P1.6, e2e:go: `TestInstallScriptChecksTheDownload` in `e2e/go/fleet`. Result: 2026-12-11: pass on macOS,
      with `TestInstallScriptPairsAComputer` and `TestDaemonSelfUpdate` changed to sign their downloads.
- [ ] T.12 P1.6, e2e:go on Windows: `TestWindowsInstallChecksTheDownload`. Result: parked, 2026-12-11: written; it
      checks the sums `install.ps1` carries everywhere and runs the swapped download only where PowerShell is, and
      this Mac has none. Runs on a Windows runner or by hand. 2026-12-12, not run on Windows (run on Windows 11 24H2
      at 9b44478c by the cloudpc session; UAC off): no Docker there, and `e2e/go/fleet` did not compile on Windows
      (`syscall.Kill`). Unblocked by 8221a4b7; still needs Docker.
      2026-12-15, not run on Windows (cloudpc, Windows 11 Pro 26100, at 255bc7f1): `e2e/go/fleet` compiles and vets
      there; the run stops at `start postgres: exec: "docker": executable file not found`. Blocked only by Docker
      (Postgres and OpenBao from `e2e/compose.yaml`).
- [x] T.13 P1.6, e2e:go: `TestUnsignedReleaseFollowsTheOperator` (D4). Result: 2026-12-11: pass.
- [x] T.14 P1.7, e2e:go and integration: `TestSignInsAreAudited` in `e2e/go/auth`; `OnSignIn` cases in
      `broker/pkg/auth`. Result: 2026-12-11: pass: `TestOnSignInHearsEverySignIn`,
      `TestOnSignInHasTheAddressAndTheBrowser` (integration), `TestSignInDetailHoldsWhatTheStepHas`,
      `TestClientAddress`, `TestProxiesReadsAddressesAndCIDRs`. The e2e test drives GitHub, passkey, email and
      recovery; Apple and the device key are covered by the unit and integration cases only.
- [x] T.15 P1.8, e2e:go: `TestBrokerKeysStayInOpenBao` in `e2e/go/fleet`. Result: 2026-12-11: pass, with
      `TestMachineCAKeyMovesToOpenBao` and `TestCredentialsSealedByOpenBao` changed to expect the deleted key files.
- [x] T.16 P1.8, unit and property: `TestBlobKeyNeedsOpenBao`, `TestASealedKeyIsNeverReplaced` in `project/blob`.
      Result: 2026-12-11: pass, with `TestTheStoreKeyMovesIntoOpenBao`, `TestAMoveThatStoppedHalfWayEnds`; the
      property fails when a sealed key that does not open is replaced by a new one.
- [x] T.17 P1.9, unit on Windows by hand: `keystore_windows_test.go`. Result: parked, 2026-12-11: written
      (`TestTheKeysMoveIntoDPAPI`) and compiled for Windows (`GOOS=windows go vet ./utils/keystore`, the lint clean);
      no Windows machine here. Runs by hand on Windows. 2026-12-12, run on Windows 11 24H2 at 9b44478c by the cloudpc
      session; UAC off: the DPAPI read-back and no-plaintext checks passed; `Settle` named only machine.key because
      the test wrote box.key straight into DPAPI, a test bug fixed in 8221a4b7 (box.key now starts as a file too).
      Rerun on Windows after 8221a4b7. 2026-12-12, rerun at daad5243 on the same machine: `go test ./utils/keystore/...`
      passes, `TestTheKeysMoveIntoDPAPI` included, and `go vet ./...` is clean.
- [ ] T.18 P1.9, unit on macOS by hand: `keystore_darwin_test.go`, and a signed self-update with no prompt. Result:
      parked, 2026-12-11: rests on the half of S1 not run (no Developer ID here); macOS keeps the file, so there is
      no darwin backend to test yet.
- [x] T.19 P1.9, unit and property: `TestKeyFileStaysUntilTheTrialPasses` in `worker/daemon/update`,
      `TestTheMachineKeyIsNeverRemade` in `keystore`. Result: 2026-12-11: pass (`go test ./update ./utils/keystore`),
      with `TestMarkHealthyReportsWhetherThisVersionTook` and the move, lock, read-back and disagreement cases in
      `move_test.go`; the property fails with a key made on an unreadable file, and with one made on a locked
      keystore.
- [x] T.20 P1.10, unit: `tests/test_labels.py` in `worker/sandbox`. Result: 2026-12-11: pass (`mise run
      //worker/sandbox:check`, 180 tests): the name first, OCR on the cut-out button, empty within the wait, the Cua,
      real-screen and drawn backends, the sidecar answering both methods.
- [x] T.21 P1.10, unit and property: `TestComputerActionClass`, `TestARiskyWordIsNeverPlainCuAction` in
      `worker/daemon/runner`. Result: 2026-12-11: pass, with `TestEveryHarnessAsksBeforeAComputerAction`, the
      missing-intent refusal and property `TestNoComputerActionSkipsPolicy` (H13) over a fake sidecar; the ACP case
      `TestAPermissionForAComputerToolIsAllowedWithoutAsking`. Both properties fail with their bug put back.
- [x] T.22 P1.10, unit and property: `TestComputerClassesAreOnTheShortList`, `TestNoAllowRuleSkipsAComputerClass` in
      `project/policy`. Result: 2026-12-11: pass; the property fails with the rule taken out.
- [x] T.23 P1.10, e2e:go: `TestComputerSendAsks` in `e2e/go/desktops`. Result: 2026-12-11: pass (`mise exec -- go
      test -count=1 ./desktops -run TestComputerSendAsks`, 19 s): Claude Code, Codex and OpenCode each ask before
      clicking Send and a denial leaves the screen untouched; a scheduled run is refused with the reason in its line.
- [x] T.24 P1.11, unit: `desktop.test.ts` in `apps/pwa/desktop`; S3 recorded. Result: 2026-12-11: pass as
      `csp_test.rs` (`cargo test -p desktop`, clippy clean): no `unsafe-eval`, `object-src 'none'`, scripts only
      from the shell, and a Server page with no inline handler or style attribute a hashed policy would block. S3
      recorded, half run.
- [x] T.25 Lane checks at the last commit: `mise run check`, `mise run //broker:check`, `//project:check`,
      `//shared:check`, `//worker/daemon:check`, `//worker/sandbox:test`, `//apps/pwa:check`, `mise run integration`,
      `mise run docs`, `mise run structure`. Result: 2026-12-11: pass, each lane by name (`//broker`, `//project`,
      `//shared`, `//worker/daemon`, `//worker/sandbox`, `//apps/pwa:check`; `cargo test -p desktop` and clippy),
      `mise run integration`, `lint`, `docs`, `structure`. The e2e:go `desktops`, `threads`, `logins` and `inbox`
      packages pass but for `TestLiveScreenOverLiveKit` (no `livekit-server` here) and `TestCodexSignInAndThread` and
      `TestARetiredModelRunsOnTheDefault`, which fail the same way at 2c92d7c5, before P1.10.
