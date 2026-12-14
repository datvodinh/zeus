# The checks cover everything: plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

- Work on `main`, one pull request per phase. CI changes take effect when they land on `main`.
- No contract change, no migration, no product behavior change except two bug fixes: H7 (the order of coordinator
  events) and the base branch fetch that spike S2 found (H6).
- Every new check is shown to fail before it is trusted: each row of the test design says how it is broken on a
  throwaway branch and what failure is expected.
- The self-hosted Mac's screen is never taken: nothing here runs `MacUITests` or opens an app there.
- Structure rules hold: new code goes in new files; no file on `tools/structure/baseline.json` grows.
- The docs that describe the checks change with them: [ci.md](../../../engineering/ci.md),
  [development.md](../../../engineering/development.md) (Generated code), [testing.md](../../../engineering/testing.md) (rule
  2's exceptions), [formal/README.md](../../../engineering/formal/README.md), [gaps.md](../../../engineering/gaps.md) (the
  "End-to-end on Linux", "Text before a coordinator tool call" rows close).

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | The Swift tokens and the CoreFFI bindings generate on Linux with Node and cargo only, and the output equals what is committed | A macOS-only tool is needed, or `git status` shows a change in `Tokens.gen.swift` or `CoreFFI/gen` after `mise run gen` on Linux | GitHub-hosted `ubuntu-latest` and the self-hosted Linux server, mise pins of `mise.toml`, at `35f28ca9` or later | Run 2026-12-10 at `249aca35`. Linux: Docker Desktop on the owner's Mac, image `golang:1.27.4-trixie` (arm64) with `git` and `curl`, mise installed in it and the pins of `mise.toml`, in a fresh `git clone` of the repo; `mise run gen`, then `git status --porcelain --untracked-files=all`. Holds: nothing macOS-only was needed (Node and `style-dictionary` wrote `Tokens.gen.swift`; `cargo xtask swift` built `libffi.so` and wrote `CoreFFI/gen`), and `git status` showed no change and no new file under any generated path, the Swift ones included. The only untracked files were pnpm's store, `.pnpm-store/` at the repo root, which pnpm puts there when its home store is on another file system (the container's volumes); no generated path holds it. The same `mise run gen` on the Mac also leaves the tree clean. Read before the run: `design/style-dictionary.config.mjs:20-27`, `apps/shared/xtask/src/main.rs:67-130`; only `xtask apple` needs `xcodebuild` | None: Tokens and CoreFFI join `gen:verify` on Linux as designed. Not compared on Linux: the Swift wire types, which stay on the Mac (`mise run //apps/apple:gen:verify`) |
| S2 | Addressing the fake GitHub as `localhost` and the "elsewhere" host by a non-loopback address makes both tests pass with the namespace on, and still pass on a Mac without it | Either test still fails on Linux, or fails on the Mac, or needs a product change | Linux with bubblewrap (hosted runner via dispatch, or the server) and the owner's Mac, at the commit the spike branches from | Run 2026-12-10 at `b474af86`. Linux: Docker Desktop on the owner's Mac (arm64), image `golang:1.27.4-trixie` with `bubblewrap`, `git`, `curl`, run `--privileged` as root on the `app-e2e` network, repo mounted read-only, `GOFLAGS=-buildvcs=false`, `E2E_DATABASE_URL` at the e2e Postgres; `cd e2e/go && go test -count=1 -run 'TestTheAgentSeesAStandIn\|TestCoordinatorMergesIntoIntegration' ./connections ./forge`. At `b474af86` both fail as in CI run 48516896202 ("the other host heard """, "the second thread did not start from the integration branch"); on the Mac both pass. Half disproved. `connections`: the hypothesis holds, with a name rather than an address: the "elsewhere" host addressed as `elsewhere.localhost` goes through the proxy, which reaches it on the host's loopback, and the test passes on both machines; no Inbox card, since a connection is never asked (`project/policy/policy.go:130-133`). `forge`: the fake GitHub already gave clones the `localhost` remote (`codehost.go:247,257`, since `38f757db`), so the cause was elsewhere. The daemon log said `base branch not fetched ... Failed to connect to 127.0.0.1 port 3128`: `runner/base.go` runs `git fetch` of the base branch on the computer, outside the namespace, with the run's environment, whose proxy is the bridge address `127.0.0.1:3128` that exists only inside it. A product bug: on every Linux computer with bubblewrap, threads started from the checkout instead of the integration branch. With the fetch pointed at the run's proxy as the computer reaches it (`egress.Proxy.URL`), both tests pass on Linux and on the Mac | The README's H6 finding and design: the `forge` failure is fixed in the daemon (`runner/base.go`, the fetch's environment), not the test stack; the namespace and the proxy are unchanged. The "elsewhere" host is a name, `elsewhere.localhost`, not a non-loopback address, which a CI machine may not route |
| S3 | Claude Code and Codex write the tool call to their output (stream JSON) before or around the MCP call, so the daemon sees a `ToolCall` event for every coordinator tool call | A real host's recorded stream has an MCP call with no matching tool-use item, or it comes more than 10 s later | The owner's Mac, the pinned harness versions, one wake that calls `list_threads` twice in one turn | Run 2026-12-10 at `db5a8ea2` on the owner's Mac, Claude Code 2.1.337 only: Codex, OpenCode and Gemini CLI are not installed there, so they were not run. A throwaway test (not merged) started the daemon's own Claude Code adapter with the coordinator's brief, tools and MCP server on HTTP, read its items as a wake does, and logged each `ToolCall` event and each call that reached the tool handler. Three wakes (haiku twice, sonnet once), each with two `list_threads` calls in one turn, one of them asked to call both in parallel: in all six calls the `in_progress` `ToolCall` (`mcp__coordinator__list_threads`) had been read before the call reached the handler, 5 to 23 ms ahead, and the `completed` one came after it; Claude Code ran even the parallel pair one after the other. Holds for Claude Code. For the others, read from the adapters: Codex's `mcpToolCall` item names `mcp__coordinator__<tool>` when it starts (`codex/mapper.go`); ACP hosts (OpenCode, Gemini CLI) name the tool in the title (`coordinator_<tool>` and the like), not in `native`, and may repeat a call's start in updates. When either comes late or not at all, the call goes on after the 10 s bound with a warning | The claim reads the tool from `native`, else from the title, takes only a call's start (not `completed` or `failed`) and only the first start of an event id. The README says so under H7, Changed in the build. Codex and the ACP hosts stay unproven until one runs on a computer that has them |

Spike code is not merged; each result is written in this table and, where it changes the design, in the README.

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 Generated code | S1; `gen:verify` covers Swift tokens and CoreFFI and fails on untracked files; the `proto` job runs on the `rust` lane too; `apple.yml`'s lint job compares the Swift wire types; development.md and ci.md updated | T.1 to T.5 pass; `mise run //tools:check` and `actionlint` pass |
| P2 Desktop job | A `desktop` job in `ci.yml` on the `desktop` lane, in `summary`'s needs; ci.md (jobs table, the server's packages) | T.6, T.7 pass |
| P3 Linux e2e | S2; the test stack's "elsewhere" host reachable through the proxy; the daemon fetches a thread's base branch through the run's proxy as the computer reaches it; gaps.md row closed | T.8 to T.10, T.9a, T.9b pass; `e2e-go` green on a pull request that touches `go` |
| P4 Coordinator race | S3; sequence numbers and the `ToolCall` claim in `liveOut`; the fake host writes its `ToolCall`; the skip removed; property test; gaps.md row closed | T.11 to T.13 pass; `mise run //worker/daemon:check` passes |
| P5 Unit tests | H3 and H4 as the README's tables say; `rename.sh` rewrites `stategit`; testing.md names the types-only exception | T.14 to T.19 pass; `mise run //shared:check`, `//project:check`, `//broker:check`, `//apps/shared:check`, `//tools:check` pass |
| P6 Small pins | `//apps/apple:test` runs `tuist test App`; gitleaks pinned; `snapshot.sh` message | T.20, T.21 pass |
| P7 TLC | `tools/formal/check.sh`, `mise run formal`, Java pinned, weekly `formal` job; formal/README.md and ci.md | T.22 to T.24 pass |

## Order

```mermaid
flowchart LR
  P3["P3 Linux e2e"] --> P1["P1 Generated code"]
  P3 --> P2["P2 Desktop job"]
  P3 --> P4["P4 Coordinator race"]
  P1 --> P5["P5 Unit tests"]
  P5 --> P6["P6 Small pins"]
  P6 --> P7["P7 TLC"]
```

P3 goes first: while `e2e-go` is red, `summary` fails on every Go change, so no later phase can show a green run. P1
and P2 are independent CI changes. P4 needs a green `e2e-go` to show the coordinator still works end to end. P5 to P7
are small and can merge in any order after.

## Test design

There are two kinds of rows. A check row says how the check is broken on a throwaway branch (never merged) and what
failure must appear; the check is trusted only after that. A behavior row names the test, which is written first and
fails on the current code.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1.1 | `gen:verify` fails when `Tokens.gen.swift` is edited by hand | Break: change one value in `Tokens.gen.swift`, commit | gen:verify | `mise run gen:verify` exits non-zero and names the file |
| P1.1 | `gen:verify` fails when `CoreFFI/gen/ffi.swift` is stale | Break: add a `#[uniffi::export]` function to `ffi` without regenerating | gen:verify | `mise run gen:verify` names `CoreFFI/gen` |
| P1.2 | `gen:verify` fails on an uncommitted new generated file | Break: add a `.proto` file, commit it without its output | gen:verify | `mise run gen:verify` lists the untracked files |
| P1.3 | A core-only change runs the comparison in CI | Break: the `ffi` change above on a pull request touching only `apps/shared/` | ci.yml `proto` | The `proto` job runs and fails |
| P1.4 | The Mac comparison fails on stale Swift wire types | Break: edit one `.pb.swift` on a branch | apple.yml `lint` | `gh workflow run apple.yml --ref <branch> -f lint=true` fails at the comparison step |
| P2.1 | A core change builds the desktop on Linux | Break: a clippy warning in `apps/pwa/desktop/src-tauri/src/lib.rs`, pushed with a change to `apps/shared/` only | ci.yml `desktop` | The `desktop` job runs and fails; `summary` fails |
| P2.1 | A docs-only change does not run it | A pull request touching only `docs/` | ci.yml | The `desktop` job is skipped |
| P3.1 | A connection's value reaches only its host, with the namespace on | `TestTheAgentSeesAStandIn` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test -count=1 -run TestTheAgentSeesAStandIn ./connections` on Linux with bubblewrap, and on the Mac |
| P3.1 | A thread starts from the integration branch, with the namespace on | `TestCoordinatorMergesIntoIntegration` in `e2e/go/forge` | e2e:go | `cd e2e/go && go test -count=1 -run TestCoordinatorMergesIntoIntegration ./forge`, both machines |
| P3.1 | The daemon fetches a thread's base branch through the run's proxy, also when the run's own proxy address is the bridge inside its namespace | `TestTheBaseBranchIsFetchedThroughTheRunsProxyOnThisComputer` in `worker/daemon/runner` | unit | `mise run //worker/daemon:test`; fails at `b474af86` |
| P3.1 | Property: whatever the computer's and the run's environments hold, the base fetch gets the run's proxy as the computer reaches it, and every other variable as the run has it | `TestTheBaseFetchUsesTheProxyThisComputerReaches` in `base_prop_test.go` | property | `mise run //worker/daemon:test`; break: drop the proxy from `baseEnv` |
| P3.2 | The whole suite is green on Linux | Every `e2e/go` test | e2e:go | `mise run e2e:go` in CI (`e2e-go` job, hosted runner with bubblewrap) |
| P4.1 | Text the host wrote before a tool call reaches the broker before the call | `TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt`, unskipped | unit | `cd worker/daemon && go test -count=200 -run TestAHostToolCall ./coordinator` passes 200 of 200 (fails about 3 in 5 today) |
| P4.1 | Property: for any interleaving of text, `ToolCall` events, slow reads and early tool calls, the broker sees every text before a call ahead of it, and the 10 s bound is never taken | `TestEveryTextBeforeAToolCallReachesTheBrokerFirst` in `live_prop_test.go` | property | `cd worker/daemon && go test -run TestEveryTextBeforeAToolCall ./coordinator` |
| P4.1 | A tool call whose `ToolCall` never comes still goes on after the bound, and is logged | `TestAToolCallWithNoEventInTheStreamGoesOnAfterTheBound` (fake clock) | unit | `mise run //worker/daemon:test` |
| P5.1 | `stategit` follows `product.json` | `TestTheStateFolderAndBranchFollowTheProductName` in `shared/common/stategit` | unit | `mise run //shared:test`; break: change `name` in a copy of `product.json` the test reads through a variable |
| P5.1 | `rename.sh` rewrites the two constants | A case in `tools/rename/rename.test.mjs` | unit | `mise run //tools:test` |
| P5.2 | `carry`: tables come after what they point to; `Import` refuses a table that holds no project, without a database; batches keep every row once, in order, and stay under `Piece` unless one row | `TestTablesComeAfterWhatTheyPointTo`, `TestImportRefusesATableThatHoldsNoProject`, `TestPiecesKeepEveryRowInOrder` (rapid) in `project/carry` | unit, property | `mise run //project:test`; break: swap two entries of `tables` |
| P5.3 | `standby`: when a project is copied and when a standby takes over | `TestACopyIsDueOnlyWhen`, `TestATakeoverIsDueOnlyWhen` (tables) in `broker/internal/worker/standby` | unit | `mise run //broker:test` |
| P5.4 | `lease`: the key file is the owner's only; a refusing OpenBao fails `Open` naming the key | `TestOpenWithNoOpenBaoKeepsTheKeyInTheDataFolder`, `TestOpenFailsWhenOpenBaoRefusesTheBroker`, moved to `lease_test.go` | unit | `mise run //broker:test` |
| P5.5 | `xtask`: the module map lists both headers; the library name per OS | `modulemap` and `host_lib` tests in `apps/shared/xtask` | unit | `mise run //apps/shared:test` |
| P6.1 | `//apps/apple:test` names the `App` scheme only | Read the task; dry run `tuist test App --help` on the Mac | manual | Recorded in the test checklist; no run on the self-hosted Mac |
| P6.2 | gitleaks comes from mise and the snapshot scan runs | `mise which gitleaks`; `mise run publish:snapshot` in a scratch folder | manual | Break: a fake AWS key in a scratch branch makes it refuse |
| P7.1 | Every `.cfg` passes and every `.before.cfg` fails with a violation | `mise run formal` | formal | `mise run formal` |
| P7.1 | A model that breaks is caught | Break: set `Fixed = FALSE` in `Runs.cfg` | formal | `mise run formal` fails naming `Runs.cfg` |
| P7.1 | A `.before.cfg` that no longer fails, or fails to parse, is caught | Break: `Fixed = TRUE` in `Delivery.before.cfg`; then a typo in `Subscribe.before.cfg` | formal | `mise run formal` fails both times, saying which |
| P7.2 | The weekly job runs | `formal` job in `ci.yml` | ci.yml | `gh workflow run ci.yml --ref main`, the `formal` job is green |

## Release plan

Nothing reaches users: the changes are CI, tests, tasks and one daemon fix. They land on `main` phase by phase.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P3 | Test stack, and the daemon's base branch fetch (`runner/base.go`) | Not affected: an old daemon keeps starting threads from the checkout on Linux with bubblewrap; the fix reaches computers with the next daemon release | The `e2e-go` job of the P3 pull request and the push to `main` are green | Revert the commit; release the previous daemon |
| P1, P2, P7 | `ci.yml`, `apple.yml`, `mise.toml` | Not affected | A workflow change is verified by its own run on the pull request (`ci.yml` runs every lane when `.github/` changes, `affected.sh:15`), then by a dispatch on `main` after merge: `gh workflow run ci.yml --ref main` for the weekly jobs, `gh workflow run apple.yml --ref main -f lint=true` for the Mac comparison, each watched with `gh run watch` | Revert the commit; `summary` stops needing the job |
| P4 | Daemon's coordinator: the order of live events and tool calls | The broker is unchanged; an old daemon keeps the old order. The fix reaches computers with the next daemon release, through the usual release-please pull request | T.11 to T.13; after the daemon release, one coordinator wake on the owner's computer shows text before the tool's post in the chat | Revert; release the previous daemon |
| P5, P6 | Tests, `rename.sh`, apple task, gitleaks pin | Not affected | Their lane checks on the pull request | Revert |
