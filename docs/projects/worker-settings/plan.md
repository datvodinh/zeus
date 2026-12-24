# Worker settings plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Approved by the owner on 2026-12-23, with the code read at `ad29edf0`.

## Constraints

- **One contract change**, in P1, on every platform: `proto/protocol/v1/machines.proto` and `frames.proto`,
  `mise run gen`, the next free contract version. The Swift wire types are generated with the pinned generator in a Swift
  container.
- **The app sends names, never commands** (D1). The command of each editor is written in the daemon, and an unknown
  name is refused by the broker and again by the daemon.
- **Nobody's setup changes by updating.** A computer with flags behaves as before (D2). The one intended change is
  that a computer where the sidecar is found starts to offer desktops (D7).
- **Three states a setting**: unset, on, off. Every field is `optional`, so an old app that sends none keeps them.
- New code in new places: the daemon's part is a package `worker/daemon/settings`, the broker's
  `broker/pkg/machinesettings`, the web's a folder `features/machines/settings/`. `daemon.go` is at 478 lines of 500,
  so it only calls them.
- The daemon's parts read their value through the settings package at the moment they use it; none keeps a copy.
- [durable-core](../durable-core/README.md) is changing `worker/daemon/runner` at the same time: P1 and P3 touch
  `run.go`, `base.go` and `connections.go` in a few lines each, and are rebased on it, not beside it.

## Wire

| Where | What |
| --- | --- |
| `MachineSettings` (new) | `optional string editor` (a name, or `off`), `optional bool desktops`, `optional int32 idle_minutes`, `repeated Checkout checkouts` in a message of its own so unset differs from none |
| `MachineDecide.settings` | The ones to change; needs `update` |
| `Machine.settings` (new `MachineSettingsState`) | `chosen` (what you chose), `applied` (what holds), `editors` (names found), `desktops_found`, `local` (settings a flag holds), `locked`, `errors` (setting to words), `editor_address` (the broker can show one, D14). Unset: a daemon too old |
| `Event.machine_settings` | Broker to daemon: all that was chosen, after each hello and at each change |
| `Request.settings_report` | Daemon to broker: the state above, and the facts that follow from it |

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | The daemon as a service finds code-server and VS Code by name on its `PATH`, and each starts with only the arguments the daemon has for it | A usual install is not on the service's `PATH` (then the daemon also looks in the usual folders), or one needs an argument only the person knows | This server (code-server 4.137.0, Linux, `ad29edf0`); a Mac (VS Code) | 2026-12-23, half run: with the installed service's own `PATH` code-server is found in `/usr/bin` and answers 200 on its socket with only the daemon's arguments. VS Code on a Mac not run | None |
| S2 | `sandbox-sidecar` on the `PATH` is enough to say desktops are found | It answers although Docker is missing or not allowed (then the daemon also asks Docker) | This server, `python -m sandbox cua` from the checkout | 2026-12-24, disproved: it starts and answers without asking Docker for anything, and `main()` never checks | The daemon says found only when Docker or Podman answers `info` too |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | The road and two settings, on the server side: the wire; the broker keeps, checks, audits, asks the passkey and sends; the daemon finds tools, applies the editor and the idle time live, keeps its copy, reports; `-lock-settings`; the passkey on Run Outside the Sandbox (it ships here with the web's sheet for it) | T.1 to T.10 pass; `//broker:check`, `//worker/daemon:check`, `//shared:check` pass |
| P2 | The web page: the Settings group with the editor and the idle time, every state of the prototype, the passkey sheet, the install command | T.11 to T.14 pass; the page matches the prototype in dark and light, at both sides of 700 px |
| P3 | Checkouts and agent desktops: checked paths, live change, desktops on where found; both on the web page | T.15 to T.20 pass |
| P4 | Apple: the same groups in the worker's Details on iPhone, iPad and Mac, the passkey or device key | T.21, T.22 pass on a Mac |
| P5 | The Remote Desktop row, in the release that carries its viewer (D16): the daemon finds the helper without a flag; the row on the web and Apple | T.23, T.24 pass; remote-desktop P2.9 and its helper for that platform are released |

## Order

S1 before P1, S2 before P3. P1, P2, P3 in order. P4 after P2 and may run beside P3, taking P3's rows when they land. P5 waits for
[remote-desktop](../remote-desktop/README.md) and holds nothing else up.
Each phase is one pull request and can stay the last one shipped.

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | A worker started with no editor flag offers none; you choose the one it found, and it opens | `TestAnEditorTurnedOnFromThePageOpens` in `e2e/go/editor` | e2e:go | `mise run e2e:go` |
| P1 | Turning it off closes the open editor and the next open is refused | the same test | e2e:go | same |
| P1 | A hello built from facts read before a change keeps the change | `TestAHelloKeepsWhatWasChosenMeanwhile` in `broker/pkg/fleet` | integration | `mise run integration` |
| P1 | Turning on the editor or Run Outside the Sandbox without a fresh passkey is refused with reason `passkey`; off is not | cases in `e2e/go/fleet/stepup_test.go` | e2e:go | same |
| P1 | A flag wins, and the row says it is set here; a locked computer takes nothing | `TestAFlagWinsOverThePage` in `e2e/go/fleet` | e2e:go | same |
| P1 | A change made while the worker is away holds when it is back; a daemon started with the broker away keeps its settings | `TestSettingsReachAWorkerThatWasAway` in `e2e/go/fleet` | e2e:go | same |
| P1 | A shorter idle time closes the next idle session; one idle already keeps its time | `TestTheIdleTimeIsReadWhenASessionGoesIdle` in `worker/daemon/runner` (the shortest time is 5 minutes, too long for a flow) | unit | `mise run //worker/daemon:check` |
| P1 | An unknown editor name, an idle time off the list and a role that takes none are refused | a table in `broker/pkg/machinesettings` | unit | `mise run //broker:check` |
| P1 | The daemon refuses a name it did not find, whatever the broker sends | a table in `worker/daemon/settings` | unit | `mise run //worker/daemon:check` |
| P1 | Any order of changes, hellos and restarts ends with what was chosen last, or the flag | `settings_prop_test.go` in `worker/daemon/settings` | property | same |
| P1 | A daemon from before settings connects and works, and its row carries none | a case of `TestAFlagWinsOverThePage` | e2e:go | `mise run e2e:go` |
| P2 | Off to code-server: the passkey sheet, the dots, then Open VS Code | `machines/settings/settings.spec.ts` in `apps/pwa/e2e` | e2e:web | `mise run e2e:web` |
| P2 | A cancelled passkey leaves the row as it was | same file | e2e:web | same |
| P2 | Not installed, set here, locked, offline, failed, no address on the server, too old | a table in `features/machines/settings` | unit | `mise run //apps/pwa:check` |
| P2 | Run Outside the Sandbox asks with the sheet | a case in `machines/machines.spec.ts` | e2e:web | `mise run e2e:web` |
| P3 | A checkout added on the page is where the thread works; removed, the next thread uses the clone | `TestACheckoutAddedOnThePageIsUsed` in `e2e/go/fleet` | e2e:go | `mise run e2e:go` |
| P3 | A path that is relative, missing, a home folder, inside a repository, a link out of it or another user's is refused with words | a table in `worker/daemon/settings` | unit | `mise run //worker/daemon:check` |
| P3 | A sandboxed script sees an added checkout and nothing beside it | `TestASandboxedScriptSeesACheckoutFromThePageOnly` in `e2e/go/desktops/settings_test.go` | e2e:go | `mise run e2e:go` |
| P3 | Desktops are on where the sidecar is found, off once you say so, and a run that has one keeps it | `TestDesktopsFollowThePage` in `e2e/go/desktops` | e2e:go | same |
| P3 | Adding a checkout without a fresh passkey is refused | a case in `e2e/go/fleet/stepup_test.go` | e2e:go | same |
| P3 | Adding and removing a checkout on the page | `machines/settings/settings.spec.ts` | e2e:web | `mise run e2e:web` |
| P4 | The editor turned on from the iPhone; the rows on the Mac | `Machines` in `e2e/apple` | Apple | `apple.yml` |
| P5 | A daemon with the helper beside it and no flag offers the remote desktop; without one it says `helper` | a case in `e2e/go/desktops/remote_test.go` | e2e:go | `mise run e2e:go` |
| P5 | The row on the page: on with a passkey, not installed, not on Linux | `machines/settings/settings.spec.ts` | e2e:web | `mise run e2e:web` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1 released | Broker and web first, then daemons update themselves when idle | An old daemon ignores the event and its page says "After its next update"; an old app is refused when it turns on Run Outside the Sandbox and shows the broker's words | Every worker is back online on the new version; a flagged one shows the same facts as before | The previous version. The facts keep the new key, which old code drops at the next hello, so choices are made again |
| P2, P3 released | The page; P3 may turn desktops on where the sidecar is found | As above | Turn the editor on for one worker and open it | The previous web image |
| P4 released | TestFlight | The broker serves both | The iPhone changes a setting | The previous build |

Docs that ship with the phases: `docs/product/infrastructure/workers.md` (flags, the editor), `security.md` (the
"taken over" row, H8, and the step-up list), `desktops.md`, `onboarding.md`, `docs/product/apps.md`,
`docs/product/interaction-contract.md`, `docs/engineering/structure.md` (the new packages), `gaps.md`, and a file in
`changes/` each.
