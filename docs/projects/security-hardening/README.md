# Security hardening

> Status, 2026-12-14: Built; the broker and the web app run on the server (`22e9db79`), the signed daemon, the Apple
> apps and the desktop shell are not released (the server still offers daemon 1.0.0). P1.1 to P1.12 built: fingerprints on the wire and the pair card,
> step-up to approve a computer and to open an editor on the broker, the web and the Apple apps, the checked daemon
> download, the sign-in audit, the broker's keys in OpenBao, the machine key in DPAPI on Windows (macOS keeps the
> file: S1 half run), computer actions that send, buy or delete ask for every harness (S2 ran), and a CSP for the
> desktop shell's own page (S3 half run). Left open: spikes S1 and S3, T.9, T.12, T.18, the deployment checklist, F.3. Spec and plan approved by the owner
> (G.1 to G.3); no prototype needed.
> Scope: broker, project side, daemon, sandbox sidecar, install scripts, web app, Apple apps, Tauri shell; contract
> change (`Machine.fingerprint`, `Approval.fingerprint`, `RunAssigned.task_token` reserved, computer tools' `intent`,
> `cu_action:send|buy|delete`, step-up refusals); no database migration; a one-way move of key files into OpenBao when
> `-bao` is set.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, the phase and its ordered tasks, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

The trust chain from a new computer to a run's secrets has holes that the design closes and the code does not:
a computer is approved without proof it is the one you ran the command on, the first daemon download is trusted on
web TLS alone, a stolen session cookie can approve its own computer, and some keys the broker holds sit in its data
folder. Each is a row in [gaps.md](../../engineering/gaps.md#security); together they decide whether the first small
team can trust a worker with production credentials ([product target user](../../product/model.md#who-it-is-for)).

Sandboxing and egress are not here ([agent-sandboxes](../agent-sandboxes/README.md), dropped on 2026-12-24), and secret
values out of the agent's context belong to [connectors](../connectors/README.md).

## Findings

Re-checked at `35f28ca9` (first written at `4c9148ea`). H12 and H13 are new; H1, H5 and H6 are corrected.

| # | Finding | Evidence at `35f28ca9` | Effect |
| --- | --- | --- | --- |
| H1 | The first daemon download is run with no checksum or signature check; the signed manifest is used only for later updates. Corrected: the CA pin is not compiled in, it comes with the setup code (`CODE#fingerprint`); only the release key is compiled in | `broker/pkg/fleet/install.go:51-54`, `:68-70`; manifest only in `OfferUpdate`, `:141-148`; CA pin `worker/daemon/pair.go:22-40`; release key `shared/common/buildinfo.go:8`, `worker/daemon/cmd/daemon/main.go:90` | The release key the daemon pins, and everything the daemon does, are only as good as the first download. A download folder written by someone else, or a cache or proxy on the way, can swap the binary |
| H2 | Pairing shows name, OS and role, no fingerprint of the machine key | `project/inbox/approvals.go:405-410` | Someone with a leaked setup code gets a card that looks like yours |
| H3 | Approving a computer asks for no step-up: `SteppedUp` is called only for the real screen | Step-up: `broker/internal/server/desktops_host.go:36`, `project/desktops/screen.go:135`. None in `project/inbox/approvals.go:299-363` (`Resolve`, pair at `:359-361`) or `broker/pkg/fleet/machines.go:119-149` (`Decide`) | A stolen session cookie can make a setup code and approve its own computer |
| H4 | Opening VS Code on a worker asks for no passkey either | `broker/internal/server/app.go:151-171` (`EditorOpen`, no `SteppedUp`) | A stolen session reaches a terminal |
| H5 | The machine key and the box key are files on every OS. Corrected: `doc.go` now says "a file (0600)"; the promise of an OS keystore is the comment in `keystore.go` | `worker/daemon/utils/keystore/keystore.go:16-49` (`machine.key`), `:52-68` (`box.key`), comment `:17`; `doc.go:1` | The keys are readable by any process of the user, and a copy of the data folder carries them |
| H6 | `blob.key` and the owner setup token are files in the data folder; a `ca.key` taken into OpenBao stays on disk with a warning only. New: `vault.key` also stays after its values move to OpenBao | `project/blob/blob.go:65-84`; `broker/internal/gateway/workspaces/host.go:88`, `:152-160`; `broker/pkg/pairing/ca.go:89-92`, `broker/internal/server/server.go:246-248`; `broker/pkg/vault/vault.go:53-63` | A copy of the data folder is enough to read project files, and to sign as the CA if `-bao` was turned on later |
| H7 | `RunAssigned.task_token` is on the wire and never set | `proto/protocol/v1/runs.proto:20`; no code outside generated files names it | Runs are told apart by the daemon's mTLS identity and `ownRun` (`broker/internal/server/convert.go:31`) |
| H8 | Every computer action is reported as plain `cu_action`; policy's short list has no rule for `cu_action:send`, `buy` or `delete`, and nothing sends them | `worker/daemon/hook/hook.go:59-60`; short list `project/policy/policy.go:127-134`; the classes only raise risk, `:342` | A computer-use agent sends, buys and deletes without asking ([approvals](../../product/agents/approvals.md#approvals-and-policy)) |
| H9 | The relay call is not sealed and the CA key signs the relay tokens; the relay carries whole app requests (`RelayCall.request`), not only `host_info` | `proto/protocol/v1/machines.proto:184`, `broker/internal/gateway/relay/relay.go:80-85`, `broker/pkg/pairing/ca.go:196` | The broker reads every relayed request; one key signs both certificates and tokens |
| H10 | Sign-ins are not written to `audit` | `broker/pkg/auth/auth.go:346-375` (`loginFinish`), `:405-425` (`startSessionMFA`); the package has no audit call, audit rows come only from `broker/internal/server/server.go:383` | No record of who signed in from where |
| H11 | The Tauri desktop sets `csp: null` | `apps/pwa/desktop/src-tauri/tauri.conf.json:13` | Any injected script runs with the shell's rights |
| H12 | The web app never steps up: `stepUp` in `@app/client` has no caller in the app; Apple has a `stepped` helper that answers a `passkey` refusal and retries | `apps/pwa/packages/client/src/auth.ts:150`; `apps/apple/App/Sources/Features/Desktops/RealScreen.swift:116-128` | Once approving a computer or opening the editor needs step-up, an owner with a passkey cannot do either from the web |
| H13 | Computer actions of Codex, OpenCode, Gemini CLI and Grok Build never reach policy as `cu_action`: the daemon asks before a computer action only for the `computer-use` harness, ACP reports the tool as `capability`, and Codex answers only command and file approvals | `worker/daemon/runner/tools.go:128-139`; `worker/daemon/harness/adapters/acp/acp.go:444-445`; `worker/daemon/harness/adapters/codex/codex.go:386-397`. A guess, not run: whether Codex's app-server raises an approval for an MCP call at all | Classifying actions in the hook alone would cover Claude Code only |
| H14 | The web app's own nginx sets no CSP either | `deploy/web/nginx.conf:19`, `:25` (only `Cache-Control`); seen 2026-12-12 from Windows 11: `https://zeus.thinkmay.net/` sends `X-Frame-Options: DENY` and `X-Content-Type-Options: nosniff`, no `Content-Security-Policy` | Recorded for [Out of scope](#out-of-scope) |

## What stays

Mutual TLS between daemon and broker, the CA and its 24-hour certificates, the setup code with its CA fingerprint,
passkeys and step-up as they are (two minutes, a passkey or the session's device key, and no step-up for an owner
with no passkey yet), the policy order (deny, short list, allow), the egress proxy, the self-updater's signed
manifests, the relay as it is (D2), and the audit table's shape.

## Design

Everything below ships in one pass (D1). The tasks are ordered in [plan.md](plan.md).

```mermaid
sequenceDiagram
  participant P as Person
  participant S as Install script
  participant B as Broker
  participant D as Daemon
  participant A as App (Inbox)
  B->>B: release.json checked against the release key, each file's sha256 checked
  P->>S: runs the command from the app
  S->>B: GET install.sh (holds the expected sha256 for each OS and arch)
  S->>B: GET the daemon binary
  S->>S: sha256 differs: stop, run nothing
  S->>D: daemon pair (setup code with the CA fingerprint)
  D->>P: prints "Fingerprint K7QF 2MXD 9RTA"
  D->>B: PairJoin with the machine's public key
  B->>A: pair card with the same fingerprint
  P->>A: Approve, then the passkey
  A->>B: approval.resolve, refused with reason passkey until stepped up
  B->>D: PairResult
```

### 1. A checked first download (H1)

- **The broker knows the release key.** A new flag `-release-key` (`BROKER_RELEASE_KEY`) holds the base64 Ed25519
  public key daemon releases are signed with. It defaults to the key built into the broker
  (`common.ReleaseKey`, set at build like the daemon's), so a released broker needs no setting.
- **The broker checks the release before it serves it.** When it reads `release.json` and `release.json.sig` from
  the downloads folder, it checks the signature with the release key and the sha256 of every `daemon-os-arch` file
  against the manifest. It keeps the result until the files change. This replaces the comment "the broker never
  checks signatures": it still never makes one.
- **The scripts check what they run.** `install.sh` and `install.ps1` are written with the manifest's sha256 for
  each OS and arch. After the download, and before `chmod`, `mv` or running it, the script compares
  (`sha256sum` on Linux, `shasum -a 256` on macOS, `Get-FileHash` on Windows) and stops with "The download does not
  match the signed release; nothing was installed" on a difference. No tool outside the OS is needed, which is why the
  script checks a hash the broker vouches for and not the signature itself (no Ed25519 tool ships with macOS or
  Windows).
- **What this protects.** A swapped or truncated binary in the downloads folder or on the way (a cache, a proxy, a
  mirror) is refused. A broker that serves a false script was already trusted with everything: it signs the
  computer's certificate. That limit is written in the security page.
- **Download route.** `GET /v1/download/{file}` serves only a file named in the checked manifest (and the manifest
  and its signature). An unchecked file is `404`. `proto/openapi/app.yaml` and `daemon.yaml` change in the same pull
  request.
- **A broker with no signed release** follows D4: the pairing screen and both scripts refuse with
  "This server has no signed release for machines", unless the operator starts the broker with
  `-unsigned-downloads`, in which case the scripts check the sha256 the broker computed of the file and print
  "Not signed: checked against this broker only".

### 2. A fingerprint on the pairing card (H2)

- **One function, both ends.** `common.MachineFingerprint(publicKey)` in `shared/common`: SHA-256 of the 32-byte
  Ed25519 key, the first 60 bits in Crockford base32, three groups of four (`K7QF 2MXD 9RTA`). 60 bits makes a key
  that matches a target fingerprint cost about 2^60 tries.
- **The daemon prints it** while it waits: "Waiting for you to approve this computer in the Inbox. Fingerprint
  K7QF 2MXD 9RTA: check the card shows the same." (`worker/daemon/pair.go`, from `st.publicKey()`).
- **The broker sends it.** `Approval.fingerprint` (new field 25) on the pair card, and `Machine.fingerprint` (new
  field 29) on every machine, from `machines.public_key`. No stored column: it is computed.
- **What the apps show.** The pair card (web `ApprovalDetail`, Apple `ApprovalScreen`) and a pending computer in
  Machines show one line under the name, OS and role: "Fingerprint K7QF 2MXD 9RTA", in the mono style the card
  already uses for a command, with the hint "Approve only if the computer you set up prints the same". An approved
  computer shows it in its About section. No prototype: the card gains one line of an existing style.

### 3. Step-up to approve a computer and to open the editor (H3, H4, H12)

- **Broker.** `machine.decide` with `approve`, and `approval.resolve` that allows a `pair` card, check
  `SteppedUp` first. Without it they answer `forbidden` with reason `passkey` and the message "Confirm with your
  passkey to approve a new computer". In `inbox.Resolve` the check runs before `DecideApproval`, so a refused
  approval stays pending (today the machine decision runs after the card is decided and its error is dropped,
  `approvals.go:359-361`). `revoke` and `deny` never ask. `editor.open` checks it the same way ("Confirm with your
  passkey to open an editor on" the computer's name) and writes `editor.refused` with reason `passkey`.
- **Web.** One helper in `@app/client`, `stepped(call)`: send; on `forbidden` with reason `passkey`, run `stepUp()`
  and send once more. Approving a pair card steps up at the tap and sends at once, without the four-second undo
  hold the other cards have, because the passkey prompt is the confirmation. Machines' Approve and the editor frame
  use the same helper.
- **Apple.** The Inbox pair card and Machines' Approve go through the existing `stepped`. The editor is not in the
  Apple apps.
- **Limit kept.** An owner with no passkey passes step-up (What stays); the security page says so.

### 4. The machine key in the OS keystore (H5)

The `keystore` package keeps its two functions and gains one backend per OS. `machine.key` and `box.key` move.

| OS | Backend | What it adds | Confidence |
| --- | --- | --- | --- |
| macOS | Login Keychain generic password items (service: the product's daemon id), through Security.framework called with `purego` (the daemon is built with `CGO_ENABLED=0`). Darwin daemons are signed with a Developer ID (rcodesign on the Linux release runner), so the item's access list names a signing identity that survives a self-update | Another process of the user cannot read the key without a Keychain prompt; a copy of the data folder carries no key | 60%: rests on spike S1 |
| Windows | DPAPI, user scope (`CryptProtectData` from `golang.org/x/sys/windows`), in `machine.key.dpapi` and `box.key.dpapi` | A copy of the data folder opens on no other account or computer. Another process of the same user still can | 85%: a documented API with no cgo |
| Linux | The 0600 file stays. Secret Service needs a D-Bus session and an unlocked login keyring, which an always-on server running the daemon under systemd or `nohup` does not have, and it hands any process of the user the secret anyway | Nothing new; the security page says so | 80%: read from the Secret Service spec; changes if a headless keyring proves usable |

- **Move.** The new daemon reads an existing file, writes the key into the keystore, reads it back and compares.
  It deletes the file only after its update trial passes (`MarkHealthy`), so a rollback to `daemon.old` still finds
  the file. The machine's identity does not change: no re-pairing.
- **Failure.** A keystore that cannot be read (a locked Keychain at boot, a prompt nobody answers) stops the daemon
  with "The machine key is in the Keychain and the Keychain is locked: sign in to this Mac" and never makes a new
  key, since a new key is a new, unpaired machine.
- **If S1 fails** (a prompt after each update), macOS keeps the file and the gap row stays open for macOS.

### 5. The broker's keys in OpenBao when `-bao` is set (H6)

- **`blob.key`.** With `-bao`, the blob store's key is sealed by the workspace's Transit key (`broker-` plus the
  workspace id, which the broker's OpenBao policy already lets it use) and kept as `blob.key.sealed`. At start the
  broker opens it through OpenBao and holds the key in memory only. An existing `blob.key` is sealed, the sealed file
  is opened and compared, then the plain file is deleted. Without `-bao` nothing changes. The daemon that hosts a
  project keeps its own `blob.key` (Out of scope).
- **The owner setup token.** With `-bao` it is sealed the same way (`owner-setup-token.sealed`), opened at start
  only while no owner exists, and logged as the setup link as today. In both modes the token file is deleted once
  the workspace has an owner, and not made again.
- **`ca.key` and `vault.key`.** Once the CA's key signs through OpenBao (the start-up probe passes) and, for the
  vault, every value has moved, the broker deletes `ca.key` and `vault.key` and logs it. OpenBao's storage is then
  the only copy of the CA key (Transit keys are not exportable): the operator backs up OpenBao's data before the
  first start (a deployment item), and `mise run doctor` warns when OpenBao's volume has no recent backup.
- **Failure.** OpenBao down at start: the broker stops with the reason, as it does for the CA today; it never makes
  a new `blob.key`, since a new key cannot open old files.

### 6. Task tokens dropped (H7, D3)

`RunAssigned` reserves field 5 and the name `task_token`. The gap row "Task tokens" and its design line are removed
from `gaps.md`; runs stay identified by the daemon's mTLS identity and `ownRun`.

### 7. Computer actions that send, buy or delete ask (H8, H13)

**How an action is classified: the agent states intent, and the daemon reads the label under the action; the
stricter wins.** Confidence 65%: the agent's word alone is what a manipulated agent controls; the label alone misses
Enter in a message box, icons without text and other languages. Together they catch the common case and leave the
rest to the agent's brief. Rejected: a model that classifies each action (it adds a call to every click, cannot be
tested deterministically, and can itself be talked round by text on the screen).

- **Intent.** `computer_click` and `computer_key` get a required `intent`: `look`, `navigate`, `fill`, `send`,
  `buy` or `delete`, described in the tool schema ("send: posts, mails or submits something others see; buy: pays or
  commits money; delete: removes something that cannot be brought back"). A call without one is refused with a tool
  error that says to state it. `computer_type`, `computer_scroll` and `computer_screenshot` take none: typing commits
  nothing until a click or a key. The `computer-use` harness drives Anthropic's own computer tool, whose schema the
  daemon cannot extend, so its actions get the label only.
- **Label.** Before a click, and before a key that commits (`enter`, `return`, `space`, `ctrl+enter`,
  `cmd+enter`), the daemon asks the sidecar for the text there: a new sidecar method `label_at {x, y}` for a click and
  `focused_label {}` for a key. The sidecar reads the accessibility name (AT-SPI) of the element under the point or
  in focus, and falls back to OCR of a 240 by 80 pixel box around the point. The daemon matches the words against a
  list per class (English first): send (send, post, reply, submit, publish, share, tweet), buy (buy, pay, purchase,
  checkout, place order, subscribe, donate), delete (delete, remove, erase, discard, empty trash, close account).
  The sidecar answers within 2 s or the label is empty.
- **Class.** If either the intent or the label names a class, the action is `cu_action:` plus that class; when they
  name two, buy wins over delete over send. Otherwise it stays plain `cu_action`. The approval's `detail` is as today;
  its `facts` add `intent send` and `label Send`.
- **One place for every harness.** The runner classifies in `computerAct` for every harness, and Claude Code's hook
  path calls the same classification before it asks, so the check is no longer limited to `computer-use` (H13). ACP
  agents' permission requests for the agent's own `computer_*` tools are answered allow in their protocol, because
  `computerAct` asks policy itself.
- **Policy.** The short list gains a firm rule: ask for `cu_action:send`, `cu_action:buy`, `cu_action:delete`, in
  every mode, over any allow rule; a saved Always never covers them. A scheduled run is refused at once, as for every
  short-list item. The question reads, for example, "Send on the desktop: click Send (intent send)".
- **Every desktop.** Sandbox desktops and the real screen alike; on the real screen the person can also take over.

### 8. Sign-in audit (H10)

`auth` gains a hook beside `OnSignOut`: `OnSignIn(ctx, userID, method, ok)`, with the request's address and user
agent. The workspace host writes it to that workspace's `audit` table through the server's `Audit`:

| Action | When | Detail |
| --- | --- | --- |
| `auth.sign_in` | A session starts with both factors | `method` (passkey, email, github, apple, recovery, device), `ip`, `user_agent` |
| `auth.first_factor` | A first factor passed and the passkey step is still owed | the same |
| `auth.refused` | A first factor or a passkey failed for a known user | the same, and `reason` |
| `auth.step_up` | A step-up passed | `method` (passkey, device), `ip` |
| `auth.sign_out` | A session ends | `ip` |

The address is the connection's remote address, or the first `X-Forwarded-For` hop only when the request came from
the stack's own proxy (the broker's `-trusted-proxy` addresses, default the compose network). A failed attempt for
no known user writes nothing, since there is no workspace to write it to; the broker's log keeps it.

### 9. The desktop's CSP (H11)

`tauri.conf.json` sets a policy instead of `null`: `default-src 'self'; script-src 'self'; style-src 'self'
'unsafe-inline'; img-src 'self' data: blob: https:; media-src 'self' blob: https:; connect-src 'self' ipc:
http://ipc.localhost https: wss:; frame-src https:; object-src 'none'; base-uri 'none'; form-action 'none'`.
`connect-src` and `frame-src` allow any `https:` because the person picks their broker and the editor's host. Tauri
adds its own hashes to `script-src`. Spike S3 checks the app, LiveKit and the editor frame work under it.

### 10. The relay (H9, D2)

Not built here. Sealing the relay is decided with [team-workspaces](../team-workspaces/README.md); the gap row stays.

### Contract changes

One pull request with `proto/` and every platform (root `AGENTS.md`):

| Where | Change |
| --- | --- |
| `proto/protocol/v1/common.proto` | `Machine.fingerprint` (string, 29); `Approval.fingerprint` (string, 25); the `Approval.action` comment lists `cu_action:send`, `cu_action:buy`, `cu_action:delete` |
| `proto/protocol/v1/runs.proto` | `RunAssigned`: `reserved 5; reserved "task_token";` |
| Daemon MCP tools (`worker/daemon/mcp/tools.go`) | `computer_click` and `computer_key` take a required `intent` |
| Sidecar JSON-RPC (`worker/sandbox`) | `label_at {x, y}` and `focused_label {}` answer `{label, source}` (`ax`, `ocr` or empty) |
| Refusals | `forbidden` with reason `passkey` on `machine.decide approve`, `approval.resolve` of a pair card, `editor.open` |
| `proto/openapi/app.yaml`, `daemon.yaml` | `/v1/download/{file}` serves only checked files; the scripts' text changes |
| `docs/product/interaction-contract.md` | A change-log line in section 8 naming the above |

No database migration: the fingerprint is computed, the audit rows use the `audit` table as it is.

### Failure and refusal paths

| Path | What happens | Who sees it |
| --- | --- | --- |
| Download differs from the manifest | Script stops before running anything | The person at the terminal |
| Broker's release signature fails | No download is served; no update is offered; the broker logs it | Operator; the pairing screen says no signed release (D4) |
| Fingerprints differ | The person denies the card; the computer is revoked | Inbox |
| Approve without step-up | `forbidden` / `passkey`; the card stays pending; the apps prompt for the passkey and retry once | Web, Apple |
| Editor without step-up | The same; an `editor.refused` audit row | Web |
| Keychain locked or prompt unanswered | Daemon stops with the reason; no new key | Daemon log, the computer goes offline in Machines |
| OpenBao down at start with sealed files | Broker stops with the reason | Operator |
| Computer action classed send, buy or delete | A question in chat, thread and Inbox; denied, the tool call fails with the reason | The agent and the person |
| Same, in a scheduled run | Refused at once, a line in the run's log | The run's log |
| Computer tool call without `intent` | Tool error asking for it; nothing is done | The agent |
| Label unreadable | The class comes from the intent alone | Nobody: the approval's facts show no label |

### Changed in the build

- **`buf breaking` reports the reserved field (P1.1).** `proto/buf.yaml` checks `PACKAGE`, whose `FIELD_NO_DELETE`
  rule reports a removed field even when its number and name are reserved, so `mise run //proto:breaking` names
  `RunAssigned` field 5. That is the deletion D3 decided and nothing else; CI runs `buf breaking` only on pull
  requests, and this landed on `main`. No rule was switched off.
- **`stepped` words a dismissed prompt (P1.4).** web-catches-up's `stepped(call)` and `needsPasskey(e)` are reused;
  `stepped` now rejects with the broker's refusal ("Confirm with your passkey to approve a new computer") when the
  browser's passkey prompt is dismissed or times out (`NotAllowedError`, `AbortError`), instead of the browser's
  words. Any other step-up failure still passes through, so the real screen's sheet is unchanged.
- **The broker checks step-up in three places (P1.3).** The app socket's `machine.decide` refuses an approve before
  it sets the computer's role or agents; the project side's `approval.resolve` refuses before the card is decided;
  and the control side's `DecideMachine`, which a pair card reaches through the seam (from a computer that holds
  projects too), checks again. A decided card whose computer is then not decided is logged, no longer dropped.
- **Test helpers step up (P1.3, P1.4).** Every end-to-end helper that approves a computer now steps up first, as the
  apps do: `stack.ApprovePairing` and `App.StepUp` in `e2e/go`, the web stack's `stepup` (with the stack's passkey,
  else marked in the database; `{"off": true}` ends it, so a helper leaves no step-up behind) used by
  `apps/pwa/e2e/support/stack.ts` and `e2e/apple/Tests/Stack.swift`. Web specs that approve in the page with the
  stack's passkey call `broker.stepUp()` first; three Go tests that test a passkey refusal after pairing clear the
  session's step-up first.
- **Apple's pair card and Approve and Add share `ApproveDraft.stepped`**, which throws so each screen shows the
  refusal where its error line is (the real screen's `RealScreen.stepped` toasts instead).
- **The pairing screen refuses only where a downloads folder is set (P1.6).** A broker started with no `-downloads`
  still makes setup codes, for a daemon installed by hand (`daemon pair`); its scripts refuse. A broker with no
  release key counts a signed folder as unsigned. `release.json` and its signature are served only for a signed
  release, as the broker checked them.
- **configure allows the builds it makes unsigned (P1.6).** `mise run configure` builds the downloads unsigned
  unless `RELEASE_SIGNING_KEY` is set; it then sets `BROKER_UNSIGNED_DOWNLOADS=1` in `.env` and says so, so a first
  install on a new stack works as before, checked against the broker only; doctor's first-run list marks it, and
  marks downloads pairing refuses. `.env` gains `RELEASE_KEY`, built into the downloads and passed to the broker.
- **`install.ps1` stops the running daemon after the check (P1.6),** not before the download, so a refused
  download leaves the old daemon running.
- **The self-update e2e test changed (P1.6).** A release signed by another key is now offered only by a broker
  started with that key (the daemon still refuses it), and a tampered binary is refused by the broker before any
  offer; the daemon's own check of a tampered binary stays in `update`'s unit tests.
- **`-trusted-proxy` defaults to none (P1.7),** not the compose network: the stack's broker ends its own TLS with no
  proxy in front, and Docker's published ports show its gateway as the address of every client, so trusting that
  network would let any client write the audited address. An operator with a proxy names it.
- **The setup token goes at the owner's first sign-in (P1.8),** and at any start that finds an owner. Once it is
  gone the broker no longer writes the workspace's setup step, which needs the token. `broker -cmd setup-link`
  opens a sealed token with the same `-bao` settings.
- **The key files are deleted, not left with a warning (P1.8).** `ca.key` once OpenBao signs with it, `vault.key`
  once every value moved (a move that fails keeps it); the logs say `deleted ca.key` and `deleted vault.key`.
  `stack.Broker.SetupToken` in `e2e/go` keeps the token it first read, since the claim deletes the file.
- **doctor's backup check reads `volumes/openbao/backups` (P1.8),** a folder the stack mounts into OpenBao at
  `/openbao/backups` for `bao operator raft snapshot save`; it warns when no file there is under 7 days old.
- **macOS keeps the key files (P1.9).** S1 ran only its `purego` half here (README of the plan, Spikes): with no
  Developer ID on this machine the signed self-update was not tried, so the build takes S1's fallback. Windows keeps
  the keys in DPAPI (`machine.key.dpapi`, `box.key.dpapi`) and Linux and macOS in the 0600 files; darwin daemons are
  not Developer ID-signed yet.
- **A key that cannot be read stops the daemon (P1.9).** The file backend made a new machine key whenever
  `machine.key` could not be read (a permission error included), not only when there was none; now only a missing
  key is made, a new key file is never written over one, and a key file and keystore that disagree are both refused.
  `MarkHealthy` reports whether this version took, and the daemon deletes the moved files only then.
- **The computer tools ask when they act, for every harness (P1.10).** Claude Code's hook now allows the agent tools,
  computer ones included, and `computerAct` in the runner asks policy before each action for every harness, so the
  label is read right before the action and a call is asked once, not twice. The order: intent check (a click or key
  without one is a tool error), wait while the person drives, the label, the question, the action.
- **OCR runs in the sidecar with the computer's own Tesseract (P1.10, S2).** The Cua image is not ours to extend, so
  `label_at` cuts the button out of a screenshot and runs `tesseract` where the computer has it; without it the label
  comes from AT-SPI alone. `focused_label` reads AT-SPI only: a key press has no point to read around. A Chromium
  started without `--force-renderer-accessibility` gives no names (S2), so OCR reads it.
- **A classed action's card (P1.10).** Its detail is the action and what it hit (`click Send`, `press enter on
  Reply`), its question "Send on the desktop: click Send (intent fill)", its facts `intent`, `label` and the agent's
  `why`; a push on the phone reads "Send on a screen". The commit keys also count `ctrl+return` and `cmd+return`.
- **The desktop CSP covers the Server page (P1.11, S3).** Tauri applies `csp` only to the pages it serves, and the
  shell opens the broker's own origin, so the policy guards the Server page, the one page that can call the shell's
  commands; the web app runs under its server's CSP (H14, a gap). The test is Rust (`csp_test.rs`) beside the shell's
  other tests, not `desktop.test.ts`.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Which of H1 to H11 come first | All in one pass; the trust chain first (H1, H2, H3, H4), keys after | The trust chain first | 75%: those are reachable from outside; the keys need a stolen disk | All findings in one pass: one phase, its tasks in a sensible order; no separate releases for the trust chain and the keys | The owner, 2026-12-10 |
| D2 | Should the relay be sealed end to end (H9) | Seal now; keep it readable until team workspaces | Decide with [team-workspaces](../team-workspaces/README.md) | 50%: sealing changes what the broker can route | Decided with team-workspaces: out of this project's build; recorded here, the gap stays | The owner, 2026-12-10 |
| D3 | Task tokens (H7): build them or drop the field | Build; drop | Drop, keep mTLS plus `ownRun` | 60%: nothing needs a token a daemon could not already prove | Drop: remove `RunAssigned.task_token` from the wire (reserve the field number) and the design line | The owner, 2026-12-10 |
| D4 | What a broker with no signed daemon release does at install (H1) | Refuse to install; install with a warning; refuse unless the operator passes `-unsigned-downloads`, then install with a warning | Refuse unless `-unsigned-downloads` | 70%: `mise run downloads` signs only when `RELEASE_SIGNING_KEY` is set (`mise.toml:64-66`, `worker/daemon/mise.toml:49`), so brokers that serve unsigned builds exist today and would stop pairing; changes if every broker gets its daemons from the signed release | Refuse unless the operator starts the broker with `-unsigned-downloads`; then the scripts check the broker's sha256 and print the warning (Design, download route) | The owner, 2026-12-10 |

## Out of scope

- Sandboxes and egress ([agent-sandboxes](../agent-sandboxes/README.md)), secret values in a run
  ([connectors](../connectors/README.md)), team roles and the relay's sealing ([team-workspaces](../team-workspaces/README.md), D2).
- The web app's own CSP in `deploy/web/nginx.conf` (H14): a gap row at build, a later change.
- The `blob.key` of a daemon that hosts a project (`worker/daemon/host/host.go:89`): it stays a file beside the
  machine key; a gap row at build.
- A TPM or `systemd-creds` backend for Linux machine keys.
- Labels in languages other than English for computer actions.
