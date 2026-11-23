# End-to-end tests

Only end-to-end tests live in this repo: they start the real binaries and drive them the way people and machines do.

- `go/`: the broker, the coordinator service and paired daemons on fresh ports and a fresh database. A fake Claude Code CLI
  (`go/fakes/claude`) speaks the real stream-json protocol, runs the real approval hook and calls the real agent MCP
  server, following a per-test scenario. A software passkey signs the owner in. Run `mise run e2e:go`.
- `web/`: Playwright against the built web app on real brokers (started by `go/` TestWebStack), at Mac width
  (`mac` project) and iPhone width (`phone` project, `*.phone.spec.ts`). Run `mise run e2e:web`; it builds the wasm
  core and the web app first. `SHOTS=<dir>` with `shots*.spec.ts` saves screenshots of every screen.
- `apple/`: XCUITest flows (run on a Mac).

Postgres comes from `deploy/compose.yaml` (`docker compose up -d postgres`); each test creates and drops its own database.
Set `E2E_LOGS=1` to print every process log.

Scheduled scripts run in a bubblewrap sandbox, and agents in a network namespace whose only way out is the egress
proxy, where the computer can make one. Where unprivileged user namespaces are blocked (Ubuntu's default AppArmor
rule), `TestScriptSandbox` and `TestAgentNetworkOnlyThroughTheProxy` check the unsandboxed half only; CI turns the rule
off so both halves run. To run the sandboxed half on such a computer without sudo,
run the suite as root in a privileged container with bubblewrap and curl installed (`docker run --privileged
--network host`, the repo and Go toolchain mounted read-only, `GOFLAGS=-buildvcs=false`).

Live screens over WebRTC run against a real LiveKit server: the pinned `livekit-server` from `mise install`, started per
test on loopback ports (`go/stack/livekit.go`). The sidecar publishes the screen with the `livekit` Python package.
