# The checks cover everything

> Status, 2026-12-11: Built (not released). Every phase is built and pushed to `main`: P3 (Linux
> e2e, with the daemon's base branch fetch fixed), P1 (every generated file in `gen:verify`), P2 (the `desktop` job),
> P4 (the coordinator race), P5 (unit tests), P6 (`//apps/apple:test` runs only `App`; gitleaks pinned) and P7
> (`mise run formal` and a weekly `formal` job; all three models pass and their `.before.cfg` fail as recorded).
> Along the way CI was made green again on `eb6a8167` (Java only for TLC, free disk, the Postgres cache, and the
> product bugs the e2e runs caught). Owed: the CI runs that prove P1 to P3 and P7 (T.4 to T.7, T.10, T.24) and the
> deployment checklist; since 2026-12-11 GitHub starts no job on this repository until the account's billing is
> fixed. T.20 is parked (no Xcode on this Mac). Then F.3.
> Scope: CI workflows (`ci.yml`, `apple.yml`), mise tasks and pins, tests in Go, Rust and Node, `tools/formal`, two
> Go fixes in the daemon (the coordinator, the base branch fetch), the `e2e/go` test stack; no contract change; no
> migration.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, the spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state and the stage gates |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state: what lands on `main` and is watched |

## Why

[testing.md](../../engineering/testing.md) says every package has unit tests and [development.md](../../engineering/development.md)
says CI fails on generated drift. Neither is fully true. Two end-to-end tests fail on Linux, so CI's `e2e-go` job is
red on every Go change, and one known race is skipped. A check that does not run is a promise nobody keeps, so this
project makes the checks match the rules.

## Findings

Every finding was checked again at `35f28ca9`. The audit that opened the project was at `4c9148ea`; corrections are
marked "Corrected".

| # | Finding | Evidence at `35f28ca9` | Effect |
| --- | --- | --- | --- |
| H1 | `gen:verify` does not diff `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` or `apps/apple/Shared/Sources/CoreFFI/gen`, though `mise run gen` already writes both on Linux. The Swift wire types are outside `gen` and `gen:verify` | `mise.toml:69-71` (gen), `mise.toml:119-121` (gen:verify), `apps/apple/mise.toml` `[tasks.gen]` | Generated Swift can drift unseen |
| H1a | New: `gen:verify` uses `git diff --exit-code`, which ignores untracked files. A new generated file that was never committed passes | `mise.toml:121` | A new proto file's output can be missing from the repo and CI stays green |
| H1b | New: `gen:verify` runs only in the `proto` job, and the `proto` lane is set only by `proto/`, `design/`, the interaction contract, `mise.toml` and `.github/`. A change under `apps/shared/ffi` or `client-core` changes the Swift bindings but never runs it | `.github/workflows/ci.yml:95-110`, `tools/affected/affected.sh:15-17` | Even with H1 fixed, a core change would not be checked |
| H2 | Corrected: `tools/affected/affected.sh` already sets a `desktop` lane for `apps/shared/` and `apps/pwa/`, and `ci.yml` lists it, but no job in `ci.yml` reads it. `desktop.yml` runs only on `apps/pwa/desktop/**` | `tools/affected/affected.sh:18-20`, `.github/workflows/ci.yml:52`, `.github/workflows/desktop.yml:6-12` | A core or web change breaks the desktop until the weekly run |
| H3 | No `_test.go` in `shared/common/stategit` and `shared/common/who`; only integration-tagged tests in `project/carry`, `broker/internal/worker/standby`, `broker/pkg/lease`. Corrected: `stategit` holds two constants and `who` one struct, so neither has behavior to test as it stands. `stategit`'s comment says `mise run rename` rewrites it, and `tools/rename/rename.sh` does not | `shared/common/stategit/stategit.go:1-10`, `shared/common/who/who.go:1-12`, `tools/rename/rename.sh:15-20`, `project/carry/carry_integration_test.go:1`, `broker/pkg/lease/lease_integration_test.go:1` | `mise run test` checks nothing there; a product rename would leave `.zeus` and `zeus/integration` behind |
| H4 | No tests in `apps/shared/xtask`, `apps/shared/uniffi-bindgen` and the Tauri shell | `apps/shared/xtask/src/main.rs` (170 lines), `apps/shared/uniffi-bindgen/src/main.rs` (3 lines), `apps/pwa/desktop/src-tauri/src/lib.rs` (14 lines) | See the design: only `xtask` has logic worth a test |
| H5 | The Apple project has no unit test target | `apps/apple/Project.swift:148-167` | Owned by [apple-apps-finish](../apple-apps-finish/README.md) H8 and D3; listed so the rule's exceptions are in one place. Not planned here |
| H6 | Corrected: two end-to-end tests fail on Linux with the agent's network namespace on, and this includes GitHub's own runner, since `ci.yml` installs bubblewrap there. The fake hosts are on raw `127.0.0.1`, which the run's proxy settings send direct (`NO_PROXY`), and inside the namespace `127.0.0.1` is the run's own loopback. Corrected by spike S2: that is the `connections` failure only. The fake GitHub was already addressed as `localhost`; `forge` fails because the daemon fetches the base branch on the computer with the run's proxy address, the bridge `127.0.0.1:3128` that exists only inside the namespace, so on every Linux computer with bubblewrap a thread starts from the checkout, not the integration branch (at `b474af86`: `worker/daemon/runner/base.go:26-31`, `runner/start.go:66-74`) | `.github/workflows/ci.yml:211-216`, `worker/daemon/egress/egress.go:83-88`, `worker/daemon/runner/sandbox.go:86-93`, `e2e/go/connections/standin_test.go:106`, `e2e/go/codehost/codehost.go:183,246-256`; CI run 48516896202 at `76e1a507`: "the other host heard \"\"" and "the second thread did not start from the integration branch" | `e2e-go`, and so `summary`, fail on every Go change |
| H7 | `coordinator.TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt` is skipped. `settle` waits only for events already read from the host's output; the tool call comes over another path, so text still in the output pipe can land after it | `worker/daemon/coordinator/wake_test.go:104-107`, `worker/daemon/coordinator/live.go:82-100`, `worker/daemon/coordinator/service.go:150-171` | A known ordering bug in the chat |
| H8 | Corrected: `//apps/apple:test` runs `tuist test` with no scheme, so it runs both schemes, `App` (iPhone and iPad, `AppUITests`) and `AppMac` (`MacUITests`). The iPhone and iPad share the one scheme `App` | `apps/apple/mise.toml:23-24`, `apps/apple/Project.swift:169-180` | Running it on the self-hosted Mac takes the owner's screen |
| H9 | Corrected: `gitleaks` is not pinned by mise. When it is missing the snapshot refuses (it does not skip); when present, the result depends on whatever version is installed | `mise.toml:15-35`, `tools/publish/snapshot.sh:46-50` | The public snapshot's secret scan is not reproducible |
| H10 | No task or job runs the TLA+ models | `docs/engineering/formal/README.md` (Running one), no `formal` task in `mise.toml` | A change to runs can break a model silently |

## What stays

- The test layers and their rules in [testing.md](../../engineering/testing.md); the end-to-end suites and what they
  assert.
- The product's isolation. The egress proxy, `NO_PROXY` (raw loopback only), bubblewrap's namespace: H6 is fixed in
  the test stack and in where the daemon's own fetch finds the proxy.
- `desktop.yml`: it keeps the Windows build, the weekly run and the release build. `ci.yml` gains a Linux job; it does
  not replace `desktop.yml`.
- Apple tests stay dispatched by hand, and nothing in this project runs `MacUITests` on the self-hosted Mac.
- `summary` stays the one required check.
- The broker, daemon and app versions: nothing here changes a wire type or what an old daemon sees.

## Design

### H1, H1a, H1b: every generated file is compared

One task, `gen:verify`, compares everything `mise run gen` writes on Linux:

```mermaid
flowchart LR
  gen["mise run gen<br/>proto, design, cargo xtask swift"] --> diff["git diff --exit-code<br/>on every generated path"]
  gen --> new["git status --porcelain<br/>on the same paths"]
  diff --> ok{"both empty?"}
  new --> ok
  ok -- yes --> pass[pass]
  ok -- no --> fail["fail, naming the files"]
```

- The paths gain `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` and `apps/apple/Shared/Sources/CoreFFI/gen`.
  Both generators run on Linux (spike S1 in [plan.md](plan.md)).
- A second line fails when `git status --porcelain --untracked-files=all` lists any file under those paths, so a new
  generated file that was never committed fails too (H1a). The path list lives in one place, a mise variable both
  lines read.
- The `proto` job in `ci.yml` runs when the `proto` lane or the `rust` lane is touched, so a change to the core runs
  the comparison (H1b). Its `buf breaking` step stays as it is (it compares only `proto/`).
- The Swift wire types are generated with `protoc-gen-swift`, built by SwiftPM, so they are compared on the Mac:
  `apple.yml`'s `lint` job runs `mise run //apps/apple:gen`, then the same two checks on
  `apps/apple/Shared/Sources/Wire/gen`. That job builds nothing and opens no app.
- Changed in the build: the Mac's two checks are a task, `mise run //apps/apple:gen:verify`, which the `lint` job runs,
  so they also run by hand on a Mac. Spike S1 ran `mise run gen` on Linux and found the output equal to what is
  committed, so nothing else changed.

### H2: the desktop lane runs on every change that can break it

A `desktop` job in `ci.yml` runs when the `desktop` lane is set (core, web app or shell changes). It runs on the same
runner choice as the other Linux jobs: the GitHub-hosted runner installs WebKitGTK and friends behind
`runner.environment == 'github-hosted'`, and the self-hosted server needs them installed once (named in
[ci.md](../../engineering/ci.md), Where a Linux job runs). Steps: `pnpm --dir apps/pwa install --frozen-lockfile`,
`cargo clippy -p desktop -- -D warnings`, then `pnpm --dir apps/pwa --filter desktop build`. The job joins `summary`'s
`needs`. Windows stays in `desktop.yml`.

Changed in the build: the shell did not build at `249aca35`, on any runner, and `desktop.yml`'s runs failed the
same way. Clippy refused two missing semicolons (`build.rs`, `main.rs`); `tauri::generate_context!` failed with no
`icons/icon.png`, since the icons were never made; and the Tauri build's web app imports the wasm core, which no step
built. The job would have been red from its first run, so P2 fixes all three: the semicolons; the Windows and Linux
icons, made from the iPhone app's icon with `pnpm tauri icon` and named in `tauri.conf.json` (`src-tauri/icons/`,
where structure.md lets the desktop keep its icons); and a step that builds the wasm core
(`pnpm --filter @app/client wasm`) before the Tauri build, in the new job and in `desktop.yml`. The new job packages
only a `.deb` (`--bundles deb`): the AppImage runs `linuxdeploy`, itself an AppImage, which failed in the Linux
container the build was tried in, and one package is enough to show the shell builds. The AppImage, rpm and Windows
packages stay with `desktop.yml`.

### H3: in-process tests where there is behavior

| Package | What gets an in-process test | Why that and no more |
| --- | --- | --- |
| `shared/common/stategit` | `Folder` is `.` plus the lower-case `name` of `product.json`, and `IntegrationBranch` is that name plus `/integration`. `tools/rename/rename.sh` learns to rewrite the two constants, with a case in `rename.test.mjs` | It is the only behavior the package has, and today the promise in its comment is false |
| `shared/common/who` | No test. `testing.md`'s exceptions to rule 2 name a package of only types or constants | A struct has nothing to observe |
| `project/carry` | (1) Every table named inside a `where` clause comes earlier in `tables`, so rows are written after the rows they point to. (2) The batching in `Export` moves into a pure function, tested and property-tested: every row comes out once, in order, and a batch is over `Piece` only when it is one row. (3) `Import` refuses a table that holds no project before it touches the transaction | The rest is SQL, which the integration tests already drive on Postgres |
| `broker/internal/worker/standby` | The decisions move into pure functions with table tests: whether a project is copied now (standby set and not its own computer, both connected, not held back, mark changed) and whether a standby takes over (away longer than `after`, a copy of the standby's schema, not held back) | The copy itself talks to computers through `homes`, which the integration tests drive |
| `broker/pkg/lease` | `Open` with no OpenBao and no database writes `vault.key` readable only by its owner; `Open` against an OpenBao that refuses fails with an error naming `broker-<workspace>`. Both move out of the integration file (they need no Postgres: `vault.Open` takes a nil `*store.Queries`) | `Put`, `Secret`, `Named` and `Values` are one line each over the vault, whose own unit tests cover the sealing |

Changed in the build: the copy decision is a step, not a yes or no (`nextCopy`: nothing, ask the standby to open its
records, or compare the mark), since the pass also asks a standby whose records are closed to open them; the mark
comparison is its own function (`copyStale`), because the mark is asked of the computer only once the step says so.

### H4: Rust tooling

| Crate | Test | Why |
| --- | --- | --- |
| `xtask` | The module map text and the library file name per OS move into pure functions with unit tests | `swift` copies files whose names the Swift package depends on; a wrong module map fails only in Xcode |
| `uniffi-bindgen` | None | Three lines that call UniFFI's own `main`. Its output is checked by `gen:verify` |
| Tauri shell | None beyond clippy and the build (H2) | One command that returns `client_core::version()`. A test would repeat the core's own |

### H6: the test stack's fake hosts are reachable through the proxy

Inside the namespace the run has only its own loopback and the egress bridge. The proxy env sends raw `127.0.0.1` and
`::1` direct and everything else, names included, through the proxy (`egress.go:86-87`). So the test stack addresses
its fake hosts in a way that goes through the proxy, and the proxy, which runs on the host, reaches them:

- The fake GitHub (`e2e/go/codehost`): `Checkout` already sets the clone's remote to the `localhost` name
  (`Host.Web()`); nothing changes there.
- The "elsewhere" host of `standIns` is addressed as `elsewhere.localhost`: a name, so it goes through the proxy, and
  not `localhost`, which the connection is bound to. A name and not the machine's first non-loopback address, which a
  CI machine may not route. The proxy asks nothing: a connection is never an Inbox card.
- Changed in the build (spike S2): the daemon fetches a thread's base branch (`runner/base.go`) on the computer, not
  in the namespace, so the fetch now gets the run's proxy as the computer reaches it (`egress.Proxy.URL`) instead of
  the bridge address the run itself uses. It still goes through the run's proxy and its allowlist. This is a product
  bug fix, outside D3's "the product is unchanged", which was about the namespace: the namespace and the proxy stay
  as they are. It has a unit test and a property test (`runner.TestTheBaseFetchUsesTheProxyThisComputerReaches`).

Spike S2 ([plan.md](plan.md)) ran both tests in a Linux container with bubblewrap and on the Mac.

### H7: text before a tool call always reaches the broker first

Every host adapter emits a `ToolCall` event in its output before, or while, it calls the tool. That event is the
signal that all text before it has been read. The fix uses it instead of guessing from the queue:

```mermaid
sequenceDiagram
  participant H as Host process
  participant R as Output reader
  participant L as liveOut
  participant T as Tool handler
  participant B as Broker
  H->>R: text "before the tool"
  H->>R: ToolCall list_threads
  H->>T: MCP call list_threads
  T->>L: wait for an unclaimed ToolCall named list_threads
  R->>L: add(text), add(ToolCall) with sequence numbers
  L->>B: CoordEvents (text, ToolCall)
  L-->>T: claimed, everything up to it is sent
  T->>B: CoordTool list_threads
```

- `liveOut.add` gives each event a sequence number; the sender records the highest number the broker acknowledged.
- The tool handler claims the oldest unclaimed `ToolCall` whose name matches (`mcp__coordinator__list_threads` and
  `list_threads` both match), then waits until the sender has sent up to that event's number.
- A bound stays: after 10 seconds with no matching event the call goes on and a warning is logged. The test and the
  property test fail if that path is ever taken.
- The fake host in `helpers_test.go` writes its `ToolCall` like a real host does. Spike S3 confirms Claude Code and
  Codex write it before the MCP call reaches the daemon, or at least at all.
- The skip and `DAEMON_KNOWN_RACES` go. The property test in `live_prop_test.go` drives random interleavings of text,
  `ToolCall` events, slow reads and tool calls that arrive early, and checks that the broker saw every text written
  before a call ahead of that call.
- Changed in the build: what a claim matches. Hosts name a call differently: Claude Code and Codex put
  `mcp__coordinator__<tool>` in `native`, ACP hosts put their kind there and the tool in the title
  (`coordinator_<tool>`). So `add` reads the coordinator tool from `native`, else from the title, as a whole name
  (`list_threads_x` is not `list_threads`). Only a call's start is claimable, not its `completed` or `failed` event,
  and an event id's first start only, since ACP hosts repeat it in updates. The 10 s bound covers the wait for the
  event and the broker's answer together, and the call then goes on without waiting for anything. A `ToolCall` past
  the full queue (1024 events) is not sent, and its claim waits only for what was queued before it. Spike S3 ran
  Claude Code only (plan.md); Codex and the ACP hosts are not proven.

### H8: `//apps/apple:test` tests the iPhone and iPad only

`[tasks.test]` runs `tuist test App`: the `App` scheme, whose test target is `AppUITests`, on the iPhone simulator by
default. The iPad is the same scheme with an iPad destination, so the task passes the destination through
(`mise run //apps/apple:test -- --device "iPad Pro 13-inch (M4)"`). `AppMac` is never named, and the task's
description says why.

Built as designed, but its run is not proven: the Mac it was built on has no Xcode, so T.20 is
parked. [apple-apps-finish](../apple-apps-finish/README.md) H11 plans to make the task the Shared package's
`swift test`; until then it is the iPhone UI tests.

### H9: gitleaks pinned

`mise.toml` pins `gitleaks` at its current release (version recorded in the coding checklist when pinned).
`snapshot.sh` keeps its refusal when it is missing, and its message names `mise install`.

Found in the build: pinned at 8.30.1. The snapshot already refuses at `HEAD`, on test fixtures, not secrets: gitleaks
reports 16 made-up tokens and keys in Go and Python tests (`stripe-access-token`, `generic-api-key`, `private-key`,
`curl-auth-user`), and the script's own checks find `/home/ubuntu/` in `tools/lint/comments.test.mjs` and
`BEGIN ... PRIVATE KEY` in five tests. Making the snapshot pass is left open (gaps.md, Machines and operations); this
project only pins the scanner.

### H10: TLC weekly

- `tools/formal/check.sh` downloads a pinned `tla2tools.jar` (version and SHA-256 in the script), then for each
  `docs/engineering/formal/*.tla`: `<Model>.cfg` must exit 0, and `<Model>.before.cfg` must end with an invariant or
  property violation (TLC exit 12 or 13). A parse error (any other exit) fails the check, so a broken `.before.cfg`
  cannot pass as "failed". A model without both files fails.
- Java is pinned in `mise.toml`; the task is `mise run formal`.
- A `formal` job in `ci.yml` runs on the weekly schedule and on dispatch, and joins `summary`.

Changed in the build: `tla2tools.jar` is pinned at 1.7.4, not the latest 1.8.0: 1.8.0 is a rolling release whose jar
is replaced in place (its asset was rebuilt on 2026-12-06), so no checksum would hold. The jar is fetched once into
`~/.cache/tla2tools/1.7.4/` and checked on every run; `TLA2TOOLS_JAR` names another jar to use as it is. Java is
Temurin 25 (LTS). The script has its own tests (`tools/formal/check.test.mjs`, a stand-in `java` and `curl`), as
every tool in `tools/` does. Java was first in the root `mise.toml`'s tools, so every CI job that ran `mise-action`
installed it, and its new cache key sent every job through a cold install, which fills `e2e-go`'s disk (as earlier
cold installs had); Java is now pinned on the `formal` task alone (`tools =`), and `e2e-go` frees disk first ([ci.md](../../engineering/ci.md)). The first real run, 2026-12-11 on the Mac: every `.cfg` passes and every `.before.cfg`
fails with the violation its comment names ([test checklist](test-checklist.md), T.22), in about half a minute.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Swift generation in `gen:verify` (H1) | On a Mac job; leave it out and say so; split by where it generates | Tokens and CoreFFI in `gen:verify` on Linux, Swift wire types on the Mac | 85%: both Linux generators are Node and cargo only and already run in the `proto` job (spike S1); changes if the Linux bindings differ from the committed ones | Split by where it generates: Swift tokens and CoreFFI bindings in `gen:verify` on Linux; Swift wire types compared on the Mac in `apple.yml`'s lint run (`mise run //apps/apple:gen`, then `git diff`) | The owner, 2026-12-10 |
| D2 | TLC in CI (H10) | Weekly job; by hand only | Weekly job | 70%: the models take seconds | A weekly job in `ci.yml` checks every model's `.cfg` (must pass) and `.before.cfg` (must fail) | The owner, 2026-12-10 |
| D3 | The two Linux e2e failures (H6) | Change the product (let the namespace reach host loopback); change the test stack | Change the test stack | 75%: the product's isolation is right; the tests assumed no namespace | The test stack binds its fake hosts and fake GitHub on an address the namespace can reach; the product is unchanged | The owner, 2026-12-10 |
| D4 | What else is in scope | The ten findings; a subset | All but H5 | 80%: each is small and closes a stated rule | Also in scope: the desktop job, the unit tests of H3 and H4 (say which deserve tests), the coordinator race with its property test, `//apps/apple:test` on iPhone and iPad, gitleaks pinned. H5 belongs to apple-apps-finish | The owner, 2026-12-10 |

## Out of scope

- The Apple unit test target: [apple-apps-finish](../apple-apps-finish/README.md) H8 and D3.
- Hosting the CI runner: [operations-and-release](../operations-and-release/README.md) H6.
- The `e2e-web` failures seen in CI runs 48516896202 and 48519943733: not audited here.
- Agent sandboxes beyond the network namespace: [agent-sandboxes](../agent-sandboxes/README.md).
