# The checks cover everything: test checklist

One test run per item. Authoritative for test state. A check item passes only after it was seen failing on the break
[plan.md](plan.md) names for it.

- [x] T.1 P1.1, gen:verify: hand edit of `Tokens.gen.swift` fails it, then a clean tree passes. `mise run gen:verify`.
      Result: 2026-12-10, in a scratch clone on the Mac, the edit committed on a detached commit: the old task passes
      it, the new one exits 1 with the diff of `Tokens.gen.swift`; a clean tree passes both, and the main tree passes.
- [x] T.2 P1.1, gen:verify: an unregenerated `ffi` export fails it on `CoreFFI/gen`. `mise run gen:verify`. Result:
      2026-12-10, same scratch clone: a committed `#[uniffi::export] fn spike_break` passes the old task; the new one
      exits 1 with the diff of `CoreFFI/gen/ffi.swift`.
- [x] T.3 P1.2, gen:verify: an uncommitted generated file fails it. `mise run gen:verify`. Result: 2026-12-10, same
      scratch clone: a new `spike.proto` committed with the changed Rust output but without its new files passes the
      old task; the new one exits 1 listing `?? shared/gen/protocolv1/spike.pb.go` and
      `?? apps/pwa/packages/protocol/src/gen/protocol/v1/spike_pb.ts`.
- [ ] T.4 P1.3, ci.yml: a pull request touching only `apps/shared/` runs the `proto` job. Result: waits for the push
      and the CI run. So far: `affected.test.mjs` already proves `apps/shared/` sets the `rust` lane, the job's `if`
      reads it, and `actionlint` passes.
- [ ] T.5 P1.4, apple.yml: a stale `.pb.swift` fails `gh workflow run apple.yml --ref` (branch) `-f lint=true`.
      Result: waits for the push and the CI run (a dispatch after the push, deployment R.2). So far, 2026-12-10 on
      the Mac in the scratch clone: `mise run //apps/apple:gen:verify`, the task the job runs, passes on a clean tree
      and exits 1 with the diff of `protocol_v1_inbox.pb.swift` after a committed edit to it; it passes in the main
      tree.
- [ ] T.6 P2.1, ci.yml: a clippy warning in the shell with an `apps/shared/` change fails `desktop` and `summary`.
      Result: waits for the push and the CI run. So far, 2026-12-10: at `249aca35` the job's clippy step fails on the
      shell's own two findings (on the Mac, and as in `desktop.yml` run 48202219578), which is the break; after the
      fix the job's steps pass in a Linux container (`golang:1.27.4-trixie`, arm64, the apt packages of the job):
      clippy, the wasm core, then `pnpm --dir apps/pwa --filter desktop build --bundles deb` writes
      `Zeus_0.0.0_arm64.deb`. Clippy passes on the Mac. `actionlint` passes.
- [ ] T.7 P2.1, ci.yml: a docs-only pull request skips `desktop`. Result: waits for the push and the CI run. So far:
      `affected.test.mjs` already proves a `docs/` path sets no lane, and the job's `if` reads only `desktop`.
- [x] T.8 P3.1, e2e:go: `TestTheAgentSeesAStandIn` passes on Linux with bubblewrap and on the Mac. Result:
      2026-12-10, failed at `b474af86` in the Linux container ("the other host heard """), passes after P3.1 there
      and on the Mac (`go test -count=1 ./connections`).
- [x] T.9 P3.1, e2e:go: `TestCoordinatorMergesIntoIntegration` passes on Linux with bubblewrap and on the Mac.
      Result: 2026-12-10, failed at `b474af86` in the Linux container ("did not start from the integration branch"),
      passes after P3.1 there and on the Mac, with the rest of `./forge`; `fleet`'s
      `TestAgentNetworkOnlyThroughTheProxy` ran its jailed half there, so the namespace was on.
- [x] T.9a P3.1, unit: `TestTheBaseBranchIsFetchedThroughTheRunsProxyOnThisComputer`. Result: 2026-12-10, fails on
      the old `startFromBase` on the Mac, passes on the fix; `mise run //worker/daemon:check` passes.
- [x] T.9b P3.1, property: `TestTheBaseFetchUsesTheProxyThisComputerReaches`. Result: 2026-12-10, fails with the
      proxy dropped from `baseEnv` ("HTTPS_PROXY is """), passes on the fix.
- [ ] T.10 P3.2, e2e:go: the `e2e-go` job is green on a pull request that touches `go`. Result: waits for the push
      of the P3 commit to `main` and its `e2e-go` run on GitHub's runner. The whole suite was not run in the Linux
      container: it has no `docker`, LiveKit or sandbox sidecar, which other packages need.
- [x] T.11 P4.1, unit: `TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt` passes with `-count=200`. Result:
      2026-12-10 on the Mac, `cd worker/daemon && go test -count=200 -run TestAHostToolCall ./coordinator`: unskipped,
      with the fake host's `tool_use`, it failed 12 of 200 on the old `settle` ("the broker saw ["tool" "before the
      tool" ...]"); on the fix 200 of 200 pass, twice, and 50 of 50 with `-race`. It also fails if the bound's
      warning is logged.
- [x] T.12 P4.1, property: `TestEveryTextBeforeAToolCallReachesTheBrokerFirst` fails on the old `settle`, passes on
      the fix. Result: 2026-12-10, failed on the first run against the old `settle` ("the call of t:2 reached the
      broker before x1"); on the fix it passes with the default 100 cases and with `-rapid.checks=1000`, and the
      package passes 3 times with `-race`.
- [x] T.13 P4.1, unit: `TestAToolCallWithNoEventInTheStreamGoesOnAfterTheBound`; `mise run //worker/daemon:check`.
      Result: 2026-12-10, the call waits with only another tool's start and a `completed` event in the stream, goes
      on when the fake clock fires, asks for 10 s and logs a warning naming the tool. `mise run
      //worker/daemon:check` passes (one run before hit `records.TestFreePortIsOneThatCanBeListenedOn`, "address
      already in use", a port race outside this change; it passed on the run after).
- [x] T.14 P5.1, unit: `stategit` test fails on a changed product name. `mise run //shared:check`. Result:
      2026-12-11, `TestTheStateFolderAndBranchFollowTheProductName` passes; pointed at a copy of `product.json` named
      "Acme" it fails naming `.acme` and `acme/integration`. `mise run //shared:check` passes.
- [x] T.15 P5.1, unit: `rename.test.mjs` case for the constants. `mise run //tools:check`. Result: 2026-12-11, two
      cases (a new name renames both in lower case; no name fails before any edit). All 7 rename tests pass in a Linux
      container (`node:24-bookworm`, GNU sed and jq); on the Mac they skip as before (no GNU sed). `mise run
      //tools:check` passes.
- [x] T.16 P5.2, unit and property: `carry` tests; swapping two tables fails the order test.
      `mise run //project:check`. Result: 2026-12-11, swapping `schedules` and `schedule_runs` fails
      `TestTablesComeAfterWhatTheyPointTo`; dropping the `size > 0` guard makes `TestPiecesKeepEveryRowInOrder` find an
      empty batch. `mise run //project:check` passes; `go test -tags integration ./carry` on Postgres passes (13).
- [x] T.17 P5.3, unit: `standby` decision tables. `mise run //broker:check`. Result: 2026-12-11,
      `TestACopyIsDueOnlyWhen`, `TestACopyIsMadeOnlyWhenTheMarkMoved`, `TestATakeoverIsDueOnlyWhen` pass and fail when a
      boundary is moved (`<` to `<=` on the wait, `After` to not `Before`). `mise run //broker:check` passes; the
      standby and lease integration tests pass on Postgres.
- [x] T.18 P5.4, unit: `lease` tests run without Postgres. `mise run //broker:test`. Result: 2026-12-11, both pass
      in `lease_test.go` with no build tag and nil queries.
- [x] T.19 P5.5, unit: `xtask` tests. `mise run //apps/shared:check`. Result: 2026-12-11, `modulemap` and `host_lib`
      tests pass (166 of 166 in the workspace); `cargo xtask swift` leaves `CoreFFI/gen` unchanged.
- [ ] T.20 P6.1, manual: the task names only `App`; nothing ran `MacUITests`. Result: parked, 2026-12-11: this Mac
      has only the Command Line Tools (no Xcode, no `simctl`), so `tuist test App` cannot run here; it stops at
      `xcrun simctl list runtimes` before building anything. Unblocked by a Mac with Xcode and an iPhone simulator
      that is not the self-hosted runner. So far: `mise tasks info //apps/apple:test` shows `tuist install`, then
      `tuist test App`; `mise run //apps/apple:test -- --device X` ran `tuist test App --device X`; `tuist test App
      --help` takes the scheme and `--device`. No Xcode, so nothing could have run `MacUITests`.
- [x] T.21 P6.2, manual: `mise which gitleaks` is the pinned version; a planted fake key makes the snapshot refuse.
      Result: 2026-12-11, `mise which gitleaks` is `installs/gitleaks/8.30.1`, `gitleaks version` 8.30.1. In a scratch
      clone, `mise run publish:snapshot` ran the scan and reported 16 leaks; with a fake AWS key committed it reported
      18, the two new ones in `planted.txt` (`aws-access-token`, `generic-api-key`), and refused. Run without mise on `PATH` it
      refuses with the new message. The test changed first failed on the old message and passes (13 of 13). Found:
      the snapshot refuses at `HEAD` already, on test fixtures (named in the README, H9).
- [x] T.22 P7.1, formal: `mise run formal` passes at the merge commit. Result: 2026-12-11 on the Mac (Temurin
      25.0.5.1, TLC 1.7.4), the P7 tree, 37 s with the jar's first fetch: `Runs.cfg` no error (309,034 states
      generated, 49,878 distinct); `Runs.before.cfg` exit 12, `OneActiveRun` violated; `Delivery.cfg` no error
      (4,896, 3,187); `Delivery.before.cfg` exit 12, `ExactlyOnceInOrder` violated; `Subscribe.cfg` no error (116,
      68); `Subscribe.before.cfg` exit 13, `CaughtUp` (temporal) violated. Each as its config's comment expects; no
      spec was changed. Run again in the clean tree of the commit before committing.
- [x] T.23 P7.1, formal: `Fixed = FALSE` in `Runs.cfg`, `Fixed = TRUE` in `Delivery.before.cfg` and a typo in
      `Subscribe.before.cfg` each fail it, naming the file. Result: 2026-12-11, each on a copy of the folder
      (`tools/formal/check.sh <copy>`), exit 1 every time: "FAIL Runs.cfg: exit 12"; "FAIL Delivery.before.cfg:
      passes: the counterexample it keeps is gone"; with `InOrderNoGapp`, "FAIL Subscribe.before.cfg: exit 151, not
      a violation (12 or 13): TLC could not check it" and TLC's "not defined in the specification". The other five
      configs passed each time. `check.test.mjs` covers the same cases with a stand-in `java`.
- [ ] T.24 P7.2, ci.yml: dispatched run on `main` shows the `formal` job green. Result: waits for the push and the
      CI run (`gh workflow run ci.yml --ref main`, deployment R.5). So far: `actionlint` passes.
