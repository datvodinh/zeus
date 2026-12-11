# Security hardening: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner (D1 to D4 answered). 2026-12-10.
- [x] G.2 Prototypes: none planned; the pair card gains one line of an existing style (README, design section 2).
      The owner confirms no prototype is needed, or asks for `prototype/pair-card.html`. 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered. 2026-12-10.

## P1: the whole pass

Pull requests: one per task group below, each on `main`.

- [ ] S.1 Spike S1 (Keychain survives a signed self-update) recorded in the plan. Before P1.9. Half run, 2026-12-11:
      `purego` reads and writes the Keychain from a `CGO_ENABLED=0` binary with no prompt; the Developer ID and
      self-update half needs a Developer ID, which only the environment of a signing machine holds. Open; P1.9 took
      the fallback (macOS keeps the file).
- [x] S.2 Spike S2 (labels from AT-SPI and OCR) recorded. Before P1.10. 2026-12-11: run in the Cua image on Docker;
      AT-SPI names 20 of 20 in Firefox, Chromium only with `--force-renderer-accessibility`; Tesseract reads 40 of 40
      once the button is cut out (plan, Spikes).
- [ ] S.3 Spike S3 (the app under the desktop CSP) recorded. Before P1.11. Half run, 2026-12-11: the Server page
      under the policy in Chromium and WebKit on macOS, clean; the CSP covers only the shell's own pages (plan,
      Spikes). Open: WebView2 on Windows 11 and WebKitGTK on Ubuntu 24.04, which this machine has not. 2026-12-12:
      WebView2 passed (plan, S3); WebKitGTK on Ubuntu 24.04 still owed.
- [x] P1.1 Wire: `Machine.fingerprint` (29), `Approval.fingerprint` (25), `RunAssigned` field 5 and `task_token`
      reserved, the `Approval.action` comment; `mise run gen`; every platform builds. Tests: T.1. 2026-12-11,
      4ff9c152: the core's `MachineVm` and `ApprovalVm` carry the fingerprint to the web and Swift; contract v1.65.
      The Swift app is not built here (no Xcode); its bindings are generated.
- [x] P1.2 `common.MachineFingerprint`; the broker fills both fields; `daemon pair` prints it while it waits. Tests:
      T.2, T.3. 2026-12-11, 09aecc0b.
- [x] P1.3 Broker: step-up before a pair card is decided, on `machine.decide approve` and on `editor.open`; refusal
      `forbidden` / `passkey`; `editor.refused` audited. Tests: T.4, T.5. 2026-12-11, 04312b3c: also checked in the
      control side's `DecideMachine` (README, Changed in the build); the e2e helpers step up.
- [x] P1.4 Web: `stepped` in `@app/client`; the pair card steps up and sends without the undo hold; Machines'
      Approve and the editor frame use it. Tests: T.6, T.7. 2026-12-11: `stepped` reused from web-catches-up and
      extended to word a dismissed prompt with the broker's refusal; `useApprove` (Machines, Add a Machine, first
      run) and `EditorFrame` go through it.
- [x] P1.5 Web and Apple show the fingerprint on the pair card, a pending computer and About; Apple's pair card and
      Approve go through `stepped`. Tests: T.8, T.9. 2026-12-11: web built and tested; Apple written
      (`ApprovalScreen`, `ApproveGroups`, `ApproveDraft.stepped`, Details' Fingerprint) but not compiled: no Xcode on
      this machine, and `swift build` of `Shared` needs `CoreFFI.xcframework`; T.9 parked.
- [x] P1.6 Broker: `-release-key`, the manifest and hashes checked before anything is served or offered; the scripts
      carry and check the sha256; the download route serves checked files only; D4's rule for an unsigned release;
      OpenAPI updated. Tests: T.10 to T.13. 2026-12-11: `fleet/release.go` checks, `scripts.go` writes the scripts;
      the pairing screen refuses only where a downloads folder is set, and configure sets
      `BROKER_UNSIGNED_DOWNLOADS=1` for the builds it makes unsigned (README, Changed in the build). Windows run of
      the check parked (T.12).
- [x] P1.7 `auth.OnSignIn`; the host writes `auth.sign_in`, `auth.first_factor`, `auth.refused`, `auth.step_up`,
      `auth.sign_out`; `-trusted-proxy`. Tests: T.14. 2026-12-11: `auth/session.go` holds the sessions and the
      events (out of `auth.go`, near its size limit); `-trusted-proxy` defaults to none (README, Changed in the
      build).
- [x] P1.8 With `-bao`: `blob.key.sealed`, `owner-setup-token.sealed` (deleted once an owner exists, in both modes),
      `ca.key` and `vault.key` deleted after their move; `doctor` warns on an OpenBao volume with no recent backup.
      Tests: T.15, T.16. 2026-12-11: `lease.Sealer` carries the Transit key to `project/blob` and the setup token;
      the token goes at the owner's first sign-in; doctor reads `volumes/openbao/backups` (README, Changed in the
      build).
- [x] P1.9 Keystore: macOS Keychain through `purego` and Developer ID signing of darwin daemons in the release (per
      S1), Windows DPAPI, Linux file; the move after `MarkHealthy`; a locked keystore stops the daemon. Tests: T.17
      to T.19. 2026-12-11: `keystore.Store` with a backend per OS: DPAPI on Windows (`machine.key.dpapi`,
      `box.key.dpapi`), the 0600 files on Linux and, per S1's fallback, on macOS (no Keychain backend, no darwin
      signing yet). The daemon settles the files once `MarkHealthy` says its version took; a key that cannot be read
      is an error, never a new key (README, Changed in the build).
- [x] P1.10 Sidecar `label_at` and `focused_label`; `intent` on `computer_click` and `computer_key`; the runner
      classifies for every harness, the hook path included; ACP answers its own computer tools allow; the short-list
      rule for `cu_action:send`, `buy`, `delete`. Tests: T.20 to T.23. 2026-12-11: `sandbox/labels.py` (AT-SPI through the
      desktop's python3, OCR with the computer's `tesseract`), `runner/computerclass.go`; `computerAct` asks for every
      harness and the hook leaves the computer tools to it; `policy.ComputerClasses` on the short list (README,
      Changed in the build).
- [x] P1.11 `tauri.conf.json` CSP. Tests: T.24. 2026-12-11: section 9's policy; the test is Rust
      (`src-tauri/src/csp_test.rs`), not `desktop.test.ts`, since the shell has no TypeScript test set-up (README,
      Changed in the build).
- [x] P1.12 Docs: `infrastructure/security.md`, `identity.md`, `secrets.md`, `storage.md`, `run-a-broker.md`,
      `desktops.md`, `agents/approvals.md`, the interaction contract's change log; `gaps.md` rows closed (first
      download, pairing fingerprint, step-up to approve, keys outside the broker, sign-in audit, desktop CSP, task
      tokens, computer action classes; the keystore row narrowed to Linux) and opened (web CSP, a hosting daemon's
      `blob.key`). Tests: T.25.. 2026-12-11: `identity.md`,
      `workers.md`, `security.md`, `desktops.md`, `agents/approvals.md`, `apps.md` and the contract's v1.66 line for
      P1.9 to P1.11 (the earlier tasks updated their own pages, `secrets.md`, `storage.md` and `run-a-broker.md`
      with P1.8). In `gaps.md` the keystore row is narrowed to macOS and Linux, the computer action row to the
      labels, the desktop CSP row is replaced by the web app's, and a hosting daemon's `blob.key` is a row; the
      first download, fingerprint, step-up, sign-in audit and task token rows went with their tasks. Keys outside
      the broker stays, narrowed by P1.8 to the unseal key file.

## Finish

- [x] F.1 Current-state pages updated: the pages in P1.12. 2026-12-11, with P1.12.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap: the relay (D2, team-workspaces), the web
      CSP, Linux machine keys, non-English labels. 2026-12-11, each with what unblocks it:
      - The relay's sealing (H9): decided with [team-workspaces](../team-workspaces/README.md) (D2); `gaps.md`,
        "Everything through the relay, sealed".
      - The web app's CSP in `deploy/web/nginx.conf` (H14): a later change; `gaps.md`, "Web app CSP". The desktop
        shell's policy in WebView2 and WebKitGTK waits for a Windows 11 and an Ubuntu 24.04 desktop (S.3).
      - Machine keys on macOS: the Keychain backend waits for a Developer ID in a signing machine's environment and
        the rest of S1 (S.1); on Linux, a TPM or `systemd-creds` backend, not planned. `gaps.md`, "Machine key in
        the OS keystore on macOS and Linux".
      - A hosting daemon's `blob.key` stays a file; `gaps.md`, "A hosting computer's blob key".
      - Computer action labels in other languages, icons without text, Chromium without accessibility, computers
        without Tesseract, and the computer-use agent's missing intent; `gaps.md`, "Computer action labels".
      - The unseal key of OpenBao beside its data, from P1.8; `gaps.md`, "Keys outside the broker".
      - Tests T.17 and T.18 run on a Windows runner, which this build had not.
- [ ] F.3 Moved to `finished/`, row added.
