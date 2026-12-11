# Security hardening plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-10; approved by the owner (G.3); spikes recorded 2026-12-11.

## Constraints

- One pass (D1): one phase, P1, whose tasks are ordered below and may land as several pull requests on `main`
  (work on `main`, no feature branches). The release is one, in the order of the release plan.
- A contract change is one pull request: `proto/`, `mise run gen`, the broker, the daemon and every app (root
  `AGENTS.md`). The OpenAPI files change with the download route.
- Tests first, in every layer ([testing.md](../../engineering/testing.md)): unit tests beside the code in every
  module touched, an integration test where packages meet, an end-to-end test where a module boundary is crossed, and
  a property test for each rule a finding broke ([property-tests.md](../../engineering/property-tests.md)).
- Fail closed: a download that does not match is never run; a key that cannot be read is never made again; an action
  that cannot be classed keeps the agent's stated class.
- Only `lease` imports `vault`; harness adapters never import broker or daemon code. The classification lives in the
  runner, not in an adapter.
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a folder.
- Nothing in the relay changes (D2). No database migration.
- Docs ship with each task: `security.md`, `identity.md`, `secrets.md`, `storage.md`, `run-a-broker.md`,
  `agents/approvals.md`, `desktops.md`, the interaction contract, and the rows of `gaps.md` this closes.

## Spikes

Run on a throwaway branch before the task that rests on them; the code is not merged.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | A daemon built with `CGO_ENABLED=0`, calling Security.framework through `purego` and signed with a Developer ID by rcodesign on Linux, reads its Keychain item with no prompt after a self-update replaces the binary with a newer signed one | A prompt appears after the swap, or rcodesign's signature is refused by the Keychain's access check | A Mac on macOS 26, an Apple Developer ID, rcodesign on the Ubuntu runner, at `35f28ca9` | Half run, 2026-12-11, at `28101156` on a Mac (macOS 26, arm64, Go 1.27.5, purego v0.10.0), in a scratch module: a `CGO_ENABLED=0` binary, ad hoc signed, adds, reads back and deletes a login Keychain generic password through `purego` (`SecItemAdd`, `SecItemCopyMatching`, `SecItemDelete`) with no prompt. Not run: the Developer ID signature by rcodesign and the read after a signed self-update, since no Developer ID is on this machine (signing identities come only from the environment). Open | Not disproved, not proved: the build takes the fallback, so macOS keeps the 0600 file and its gap row stays open; the Keychain backend and the darwin signing wait for the rest of S1 |
| S2 | The Cua Linux desktop exposes AT-SPI names for buttons in Firefox and Chromium, and OCR of a 240 by 80 box reads 18 of 20 common buttons (Send, Buy now, Delete, Place order, ...) | AT-SPI gives no names, and OCR reads fewer than 15 of 20 | The sidecar's Cua image, Tesseract 5, at `35f28ca9` | Ran, 2026-12-11, at `2c92d7c5` on this Mac's Docker (arm64): the sidecar's Cua image `ghcr.io/trycua/linux:24.04` (Ubuntu 24.04.5, Xfce, AT-SPI bus running, python3 with the `Atspi` bindings), a page of 20 buttons (Send, Buy now, Delete, Place order, Post, Reply, Submit, Publish, Checkout, Pay, Subscribe, Remove, Discard, Empty trash, Share, Donate, Purchase, Erase, Close account, Tweet). AT-SPI hit test at each button's centre: Firefox 20 of 20; Chromium 0 of 20 by default (its tree is empty; `ACCESSIBILITY_ENABLED=1` and the a11y bus's `ScreenReaderEnabled` change nothing), 20 of 20 with `--force-renderer-accessibility`. Focus: after a click and two Tabs, the focused element named the right button. Tesseract 5.3.4 (installed in the container for the spike; the image has none) on the raw 240 by 80 crop: 2 of 20; with a threshold: 20 of 20 on grey buttons, 2 of 20 on blue buttons with white text; with the button cut out by its colour, scaled 4 times and its text made black: 20 of 20 grey and 20 of 20 blue. Not disproved: names come from Firefox, and from Chromium only with the flag; OCR reads 40 of 40 | AT-SPI first, then OCR, as designed; OCR runs in the sidecar with the computer's own `tesseract` where it has one (the Cua image is not ours to extend), after the button is cut out by its colour; a desktop with neither gives the intent alone. Chromium needs `--force-renderer-accessibility` for names, else OCR reads it |
| S3 | The web app runs in the Tauri shell under the CSP of section 9: sign-in, the socket, a LiveKit screen and the editor frame | Any of them is blocked in WebView2 or WebKitGTK | Windows 11 and Ubuntu 24.04, Tauri 2, at `35f28ca9` | Not run as written, 2026-12-11: no Windows 11 or Ubuntu 24.04 desktop here. Read in Tauri 2.12.7's source (`protocol/tauri.rs`, `manager/webview.rs`): the `csp` setting reaches only the pages the shell serves itself, and the shell navigates its window to the broker's own `https` origin (`lib.rs`), so the web app, the socket, LiveKit and the editor frame run under the CSP the broker's web server sends (H14), not this one. Run instead, at `2c92d7c5`: the shell's Server page served with section 9's policy plus the sha256 of its inline script and style, as Tauri adds them, in Playwright's Chromium and WebKit on macOS with Tauri's `invoke` stubbed: it styles, calls `start` and `use_broker`, and reports no violation; a script injected into the page is refused in both. WebView2, 2026-12-12, run on Windows 11 24H2 at 9b44478c by the cloudpc session; UAC off: the Server page loads under Tauri's CSP with no violation and navigates to `https://zeus.thinkmay.net`; the broker's origin cannot invoke the shell's commands ("start not allowed", "use_broker not allowed"); that origin's `/` sends `X-Frame-Options: DENY` and `nosniff` but no CSP (H14). Open: the run in WebKitGTK on Ubuntu 24.04 | The policy ships as section 9 has it. It protects the Server page, the one page that can call the shell's commands; the web app's own CSP stays with H14 (out of scope, a gap). S3 stays open for the two desktops |

Not spiked, because each rests on a documented API: DPAPI through `golang.org/x/sys/windows`, the sha256 tools each
OS ships, OpenBao Transit encrypt and decrypt (already used by the vault).

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | Every finding but H9 and H14: the checked download, the fingerprint, step-up for pairing and the editor with the web's step-up, the OS keystore, the broker's keys in OpenBao, task tokens dropped, computer action classes, sign-in audit, the desktop CSP | `mise run check`, `mise run //broker:check`, `mise run //project:check`, `mise run //shared:check`, `mise run //worker/daemon:check`, `mise run //worker/sandbox:test`, `mise run //apps/pwa:check`, `mise run integration` pass; T.1 to T.25 pass; S1 to S3 recorded |

No second phase: no migration forces one. The one-way moves (key files into OpenBao and the Keychain) are made at
start by the new broker and daemon, each after a read-back.

## Order

Tasks inside P1, in the order they are built:

1. **P1.1 Wire.** `Machine.fingerprint`, `Approval.fingerprint`, `RunAssigned` field 5 reserved, the action comment;
   `mise run gen`. First, because the broker, daemon and apps tasks build on it.
2. **P1.2 Fingerprint** (shared, broker, daemon). Small and independent; the card's line lands with P1.5.
3. **P1.3 Step-up on the broker** (pair approval, `machine.decide approve`, `editor.open`).
4. **P1.4 Step-up in the web app** (`stepped` helper, pair card, Machines, editor). Before the broker's release, so
   no owner is locked out of pairing from the web (H12).
5. **P1.5 Apps show the fingerprint**, and Apple's pair card goes through `stepped`.
6. **P1.6 Checked download** (broker release check, scripts, download route, OpenAPI).
7. **P1.7 Sign-in audit.**
8. **P1.8 Broker keys in OpenBao** (`blob.key`, setup token, `ca.key`, `vault.key`).
9. **P1.9 OS keystore** (macOS after S1, Windows, Linux unchanged; the move on `MarkHealthy`).
10. **P1.10 Computer action classes** (sidecar after S2, runner, MCP schemas, policy short list).
11. **P1.11 Desktop CSP** (after S3).
12. **P1.12 Docs and gaps**, then the release.

The trust chain (1 to 6) comes before the keys (7 to 9), as D1's recommendation had it, but ships in the same release.

## Test design

One row a behavior, refusals included. Names are fixed here and each test is written before its code. Unit and
property tests run in `mise run //<lane>:check`; the `integration` ones in `mise run integration`.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1.1 | `RunAssigned` keeps field 5 reserved; the fingerprint fields reach Go, Rust, TypeScript and Swift | `buf breaking` against `main`, and `mise run gen:verify` | lint, gen | `mise run //proto:breaking`, `mise run gen:verify` |
| P1.2 | The same key gives the same fingerprint in Go on both ends; any change of one key byte changes it | `TestMachineFingerprint`, property `TestFingerprintChangesWithTheKey` in `shared/common` | unit, property | `mise run //shared:test` |
| P1.2 | The daemon prints the fingerprint while it waits, and the pair card carries the same one | `TestPairingCardShowsTheFingerprint` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestPairingCardShowsTheFingerprint` |
| P1.3 | Approving a pair card or `machine.decide approve` without step-up is refused with reason `passkey` and the card stays pending; after step-up both work; deny and revoke never ask | `TestApprovingAComputerNeedsStepUp` in `e2e/go/fleet`; unit `TestResolvePairNeedsStepUp` in `project/inbox`; property `TestNoComputerIsApprovedWithoutStepUp` in `project/inbox` | e2e:go, unit, property | `cd e2e/go && go test ./fleet -run TestApprovingAComputerNeedsStepUp` |
| P1.3 | Opening the editor without step-up is refused and audited as `editor.refused`; after step-up it opens | `TestOpeningTheEditorNeedsStepUp` in `e2e/go/editor` | e2e:go | `cd e2e/go && go test ./editor -run TestOpeningTheEditorNeedsStepUp` |
| P1.4 | The web steps up when a pair card is approved (no undo hold) and in Machines; a cancelled passkey leaves the card pending with the message | `stepped.test.ts` in `@app/client`; `ApprovalDetail.test.tsx`; `inbox.spec.ts` (pair card) with a virtual authenticator | unit, e2e:web | `mise run //apps/pwa:test`; `pnpm --filter e2e-web e2e inbox.spec.ts` |
| P1.4 | The editor frame steps up before it opens | `EditorFrame.test.tsx`; `machines/editor.spec.ts` | unit, e2e:web | `pnpm --filter e2e-web e2e editor.spec.ts` |
| P1.5 | The pair card and a pending computer show the fingerprint line on the web | `inbox.spec.ts`, `machines/pair.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e inbox.spec.ts pair.spec.ts` |
| P1.5 | The same on iPhone, and approving steps up | `PairCardTests` in `e2e/apple` | e2e:apple | `gh workflow run apple.yml --ref main -f only=AppUITests/PairCardTests` |
| P1.6 | The broker serves only files the checked manifest names; a bad signature or hash serves nothing and offers no update | `TestReleaseIsCheckedBeforeItIsServed` in `broker/pkg/fleet`; property `TestOnlyCheckedFilesAreServed` | unit, property | `mise run //broker:test` |
| P1.6 | The install script installs a signed daemon, and stops before running a swapped one | `TestInstallScriptChecksTheDownload` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestInstallScriptChecksTheDownload` |
| P1.6 | The same for `install.ps1` | `TestWindowsInstallChecksTheDownload` in `e2e/go/fleet` (Windows runner) | e2e:go | `cd e2e/go && go test ./fleet -run TestWindowsInstallChecksTheDownload` |
| P1.6 | A broker with no signed release refuses, or with `-unsigned-downloads` installs with the warning (per D4) | `TestUnsignedReleaseFollowsTheOperator` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestUnsignedReleaseFollowsTheOperator` |
| P1.7 | Every sign-in method writes `auth.sign_in`; a failed passkey for a known user writes `auth.refused`; step-up and sign-out are written | `TestSignInsAreAudited` in `e2e/go/auth`; `OnSignIn` cases in `broker/pkg/auth` | e2e:go, integration | `cd e2e/go && go test ./auth -run TestSignInsAreAudited` |
| P1.8 | With `-bao`, `blob.key` becomes `blob.key.sealed`, files still open; the setup token is sealed and gone once an owner exists; `ca.key` and `vault.key` are deleted after their move | `TestBrokerKeysStayInOpenBao` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestBrokerKeysStayInOpenBao` |
| P1.8 | OpenBao down with sealed files: the broker stops and makes no new key | `TestBlobKeyNeedsOpenBao` in `project/blob`; property `TestASealedKeyIsNeverReplaced` | unit, property | `mise run //project:test` |
| P1.9 | Windows: the key moves into DPAPI, the file goes after a healthy trial, a copy of the folder opens on no other account | `keystore_windows_test.go` | unit (Windows, by hand) | `cd worker/daemon && go test ./utils/keystore` |
| P1.9 | macOS: the key moves into the Keychain and survives a signed self-update | `keystore_darwin_test.go`, and S1's steps run on a Mac | unit (macOS, by hand) | same |
| P1.9 | A failed trial rolls back to `daemon.old`, which still finds the file; a locked keystore stops the daemon and never makes a key | `TestKeyFileStaysUntilTheTrialPasses` in `worker/daemon/update`; property `TestTheMachineKeyIsNeverRemade` in `keystore` | unit, property | `mise run //worker/daemon:test` |
| P1.10 | `label_at` and `focused_label` answer the AT-SPI name, else OCR, else empty within 2 s | `tests/test_labels.py` | unit | `mise run //worker/sandbox:test` |
| P1.10 | Intent and label give the class; the stricter wins; a missing intent is a tool error | `TestComputerActionClass` in `worker/daemon/runner`; property `TestARiskyWordIsNeverPlainCuAction` | unit, property | `mise run //worker/daemon:test` |
| P1.10 | Policy asks for `cu_action:send`, `buy`, `delete` in every mode, over a saved Always | `TestComputerClassesAreOnTheShortList`; property `TestNoAllowRuleSkipsAComputerClass` in `project/policy` | unit, property | `mise run //project:test` |
| P1.10 | A click on "Send" asks in the Inbox for Claude Code, Codex and an ACP agent; denied, nothing is clicked; in a scheduled run it is refused at once | `TestComputerSendAsks` in `e2e/go/desktops` (fake sidecar backend draws a Send button) | e2e:go | `cd e2e/go && go test ./desktops -run TestComputerSendAsks` |
| P1.11 | `tauri.conf.json` has a CSP with no `unsafe-eval` and `object-src 'none'`; S3 recorded | `desktop.test.ts` in `apps/pwa/desktop` | unit | `mise run //apps/pwa:test` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1. Back up | The broker's data folder and OpenBao's volume, before anything else | | The backup opens: `bao operator raft snapshot inspect` or the file copy listed | None needed |
| 2. Web app | `stepped`, the pair card's step-up and fingerprint line, the editor's step-up | Against the old broker: the step-up runs and is never asked for; the fingerprint line is hidden when empty | Approve a pair card on the web: one passkey prompt | Previous web build |
| 3. Apple apps | Pair card through `stepped`, fingerprint line | Same as the web | TestFlight build approves a computer | Previous build in TestFlight |
| 4. Daemon release signed and placed | Prints the fingerprint; keystore; computer action classes; reads no `task_token` | An old daemon on the new broker keeps working: no fingerprint printed (the card still shows one), plain `cu_action` (allowed as today) until it takes the update offer | `release.json` checks against the release key; an updated daemon reports its version | Previous release files in the downloads folder |
| 5. Broker | Release check and new scripts, step-up, audit, keys into OpenBao (`ca.key`, `vault.key`, `blob.key`, setup token), short-list rule | Old apps: approving a computer as an owner with a passkey is refused with "confirm with your passkey" until they update (steps 2 and 3 first). Old daemons: as in step 4 | Broker healthy; `doctor` clean; machines reconnect; a sign-in writes `auth.sign_in`; with `-bao`, no `ca.key`, `vault.key`, `blob.key` left | Previous broker version with `-bao` still set (it reads OpenBao and the sealed files are unknown to it, so restore `blob.key` from step 1). Without `-bao`: restore the data folder from step 1 |
| 6. Watch 24 hours | Machines online, pairing approvals, `editor.refused`, computer questions | | Machines back online within 5 minutes of the restart; no daemon stopped on a keystore error; pairing works from web and iPhone | Steps 5, then 4, in reverse |
| 7. Desktop shell | The CSP | | S3's checks on the released build | Previous desktop build |
