# End-to-end tests

The end-to-end tests start the real binaries and drive them the way people and machines do. Unit and integration
tests live beside the code they test (`docs/engineering/testing.md`).

- `go/`: the broker and paired daemons (one of them hosts each project's coordinator) on fresh ports and a fresh database. A fake Claude Code CLI
  (`go/fakes/claude`) speaks the real stream-json protocol, runs the real approval hook and calls the real agent MCP
  server, following a per-test scenario. A fake Codex (`go/fakes/codex`) does the same over the app-server JSON-RPC:
  device and API key sign-in in `CODEX_HOME`, thread start and resume, turns, approvals as server requests. One fake
  ACP agent (`go/fakes/acp`) is built as `opencode`, `gemini` and `grok` and plays the one its name says: ACP over
  stdio (`opencode acp`, `gemini --acp`, `grok agent --no-leader stdio`: sign-in methods, sessions, load with history
  replay, prompts, cancel, model, permission requests, a `limit` step) and the device sign-ins (`opencode auth login`,
  `grok login --device-auth`). A software passkey signs the owner in. The tests are one package per feature
  (`go/threads`, `go/chat`, `go/inbox`, …) on the shared `go/stack`, with helpers several features use in `go/kit`.
  Every broker the tests start checks its plain HTTP, and its clients', against `proto/openapi`, and a violation
  fails the test (`docs/engineering/openapi.md`); `mise run e2e:openapi` also checks that the suite drives every
  operation. Run `mise run e2e:go`, which skips the groups that passed for these files, or one feature with `cd go && go test -count=1 ./inbox`. `go/perf` holds the speed tests
  (`mise run perf`, skipped without `PERF=1`; `docs/engineering/performance.md`), and `go/real` drives the agents' own
  programs, signed in as you are (`mise run e2e:real`, skipped without `REAL`; `docs/engineering/testing.md`).
- `apps/pwa/e2e` (package `e2e-web`, outside this folder): Playwright against the built web app on real brokers (started by `go/webstack` TestWebStack), at Mac width
  (`mac` project) and iPhone width (`phone` project, `*.phone.spec.ts`). Run `mise run e2e:web`; it builds the wasm
  core and the web app first. `SHOTS=<dir>` with `shots*.spec.ts` saves screenshots of every screen.
- `apple/`: XCUITest flows, run by `apple.yml` on GitHub's macOS runners, in the daily run.
  A test that reads the text of a page in a web view has the runner evaluate its queries (`XCTDisableRemoteQueryEvaluation`,
  as in `ArtifactsTests`): evaluated in the app on iOS 27, the first query to reach into the page stalled for 30 s.
  `AppCase.launch` has a Debug app never ask for notifications (`E2E_NO_NOTIFICATIONS`, `TestLaunch.asksNotifications`):
  the alert of a first launch takes whichever tap comes after it, and XCTest answering it can jam the test runner. A
  test that reads a page reads and taps inside it last: on the runner's simulator a stuck Screen Time service soon
  leaves the app unable to take a tap after that. The first test to open the app on the runner's iPad takes its slow first launch (two to
  three minutes), so a class's first desk test, by name, is a short one (`ArtifactsTests`, `ArtifactKindsTests`). On
  the iPad simulator GitHub runs, a key `typeKey` presses with no text field focused (Escape) never reaches the app,
  whichever side evaluates the queries, while its touches and the text typed into a field do: it shows the software
  keyboard, so no hardware keyboard is attached (an event log in the app, 2026-12-17). `DeskTests.testEscapeOrder`
  cannot pass there, and `KeyboardTests`' keys are unproven; the desk's Escape is `EscapeTests`' order in `AppRules`
  and a check by hand.

The daily run has all three on the newest `main` (`docs/engineering/ci.md`, The daily run); a change runs none of them, not even one test, and the commands on this page are
for that run and for when the owner asks.

Postgres comes from `e2e/compose.yaml` (`database`, kept in memory), started by the tests themselves; each test creates and drops its own database.
The tests of the vault's keys in OpenBao (`go/logins/openbao_test.go`) and of blobs in a bucket (`go/files/bucket_test.go`)
start OpenBao and SeaweedFS from the same file (`go/kit/devstack.go`); a bucket is made for one test and removed after it.
Every broker keeps its keys in that OpenBao; on a computer without Docker (the Mac runner) the stack uses the one
already answering on 127.0.0.1:8210.
Set `E2E_LOGS=1` to print every process log. A web test that fails keeps its broker's logs as `stack-logs.txt` in its
`test-results/<part>` folder (the suite runs in four parts). A broker that did not start for a web test says why, with its log, once the web suite ends.

Scheduled scripts run in a bubblewrap sandbox, and agents in a network namespace whose only way out is the egress
proxy, where the computer can make one. Where unprivileged user namespaces are blocked (Ubuntu's default AppArmor
rule), `TestScriptSandbox` and `TestAgentNetworkOnlyThroughTheProxy` check the unsandboxed half only, and
`tools/verify/sandbox.sh` runs the sandboxed half in a privileged container (the daily run does it after the suite;
by hand, `mise exec -- tools/verify/sandbox.sh`).

An agent's screen reaches the apps as frames over the broker's socket, so no media server runs in the tests.

Fake Claude scenarios: rules match the prompt by substring, first match wins, so put rules for messages before
`start:` rules (peer and resume prompts quote thread titles). Besides text, tools and MCP calls, a step can sleep
(`sleep_ms`, cut short by an interrupt, which is how steer is tested), hit the usage limit (`limit`), end the turn with
an error (`error`, as when the model's service refuses), crash (`fail`), answer the messages that came meanwhile
(`reads`), end the turn without a word (`empty`) or end the turn and then exit (`exit`, a process that closes between
turns). Text and MCP arguments take templates: `{{env.x}}`, `{{last.x}}` (the last MCP result) and `{{var.x}}`; each
`start_thread` result sets `{{var.thread1}}`, `{{var.thread2}}` and so on, in order. A rule's `capture` keeps the first
group of each pattern it finds in the prompt as `{{var.name}}`, such as the id of the comment a thread was woken to answer. `E2E_TIME_MARK_SECONDS` (debug
builds) shortens the gap before the app draws a time mark in the chat. Fake Codex steps use `cmd` and `write`
instead of tools (each asks for approval); it is signed in unless `FAKE_CODEX_SIGNED_OUT` is set, and a device sign-in
finishes when the test creates `codex-device-ok` (or `codex-device-deny`, or `codex-device-expire` for a code that
runs out) in the machine's fake folder. The fake ACP agent takes the same steps; its sign-in finishes on `opencode-device-ok`
(or `grok-device-ok`) and refuses to start on `opencode-device-broken` (or `grok-device-broken`). Moves are tested with real git: a bare
origin and one clone per machine (`moves_test.go`), and the broker's sealed checkpoints under `<data>/blobs`.

A project asks before it uses a machine, and the tests are not about that: every stack lets each project always use
each computer it pairs (`stack.AllowMachines` in `go/stack/access.go`, the web stack's `POST /broker/{id}/allow`,
called by `project()` and `machine()` in the Playwright and XCUITest stacks). A test of the asking turns it off
(`Options.AskFirst` in Go, `broker.asksFirst = true` in Playwright and XCUITest), and its projects start, as yours
do, with only the computer their coordinator runs on (`go/inbox/machines_test.go`, `tests/machines/access.spec.ts`,
`MachineAccessTests`).

A lost connection is tested with a proxy between a computer and the broker (`Machine.Behind`, `go/stack/proxy`):
`Cut` ends every connection as a restarted router does, `Lose` stops carrying anything and tells neither end, as
leaving a Wi-Fi does, `Mute` loses only what comes back, and all leave the daemon and the broker running
(`go/chat/dropped_test.go`).

An agent's program is a process of its own and outlives the daemon, so `Machine.PowerCut` ends both. The prompt of a
program that goes on holds the talk so far, so a rule for a later message
stands before those for earlier ones.
`DAEMON_AGENT_LIMITS` in a machine's `ExtraEnv` shortens what an agent waits for, such as `{"Quiet":2000}`.

Capability nodes are real daemons paired with role `capability` and a commands file (`MachineOpts.Commands`, the
`-commands` flag); their commands run real programs (`sh`, `seq`, `echo`) and read their secret from the daemon's own
environment, so the tests check that it is redacted before anything leaves the node (`capability_test.go`, `nodes.spec.ts`).

Self-update is tested with real releases: daemons built at given versions (`stack.DaemonAt`), signed with the `release`
tool's keys, served from the broker's downloads folder, and a broken release that never connects (`update_test.go`).
`Broker.Upgrade` starts a broker of a later version on the same data, for what its computers do then (`upgrade_test.go`). The
PowerShell installer and the Windows daemon download are checked everywhere; the printed Windows command itself runs
only on a Windows computer with PowerShell (`windows_install_test.go`).
