# The checks cover everything: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-10.
- [x] G.2 Prototypes: none, because the project changes no screen. 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered. 2026-12-10.

## P3: Linux e2e

Pull request: not opened (committed on `main`, not pushed).

- [x] P3.0 Spike S2 run and recorded in plan.md. 2026-12-10: run in a Linux container with bubblewrap (Docker on the
      Mac) and on the Mac. Half disproved: the `forge` failure was a daemon bug, not the fake GitHub; the README's H6
      and design say so.
- [x] P3.1 `e2e/go/codehost` gives clones the `localhost` remote; `standIns` puts its "elsewhere" host on an address
      that goes through the proxy; the test allows a new host in the Inbox if asked. Tests: T.8, T.9. 2026-12-10:
      `codehost` already did (no change). The other host is `elsewhere.localhost`; no Inbox card comes, since a
      connection is never asked. Shape changed: the daemon's base branch fetch (`runner/base.go`, `baseEnv`) gets the
      run's proxy as the computer reaches it, with a unit and a property test (T.9a, T.9b); property-tests.md row.
- [x] P3.2 gaps.md "End-to-end on Linux" row closed. Tests: T.10. 2026-12-10: row removed. T.10 waits for the push
      and the `e2e-go` job.

## P1: Generated code

Pull request: not opened (committed on `main`, not pushed).

- [x] P1.0 Spike S1 run (its first task: `mise run gen` on Linux, then `git status` on the Swift paths) and recorded.
      2026-12-10: in a Linux container (Docker on the Mac) at `249aca35`: no Mac tool needed, no change and no new
      file under any generated path. Recorded in plan.md; the design holds.
- [x] P1.1 `gen:verify` paths gain `Tokens.gen.swift` and `CoreFFI/gen`, read from one variable. Tests: T.1, T.2.
      2026-12-10: `[vars] generated` in the root `mise.toml`, read by both lines of `gen:verify`.
- [x] P1.2 `gen:verify` fails on untracked files under those paths. Tests: T.3. 2026-12-10: `git status --porcelain
      --untracked-files=all` on the same list, printing the files.
- [x] P1.3 `ci.yml` `proto` job runs on the `rust` lane too. Tests: T.4. 2026-12-10: its `if` reads either lane.
- [x] P1.4 `apple.yml` `lint` job runs `mise run //apps/apple:gen` and the same two checks on `Wire/gen`. Tests: T.5.
      2026-12-10: shape changed: the two checks are a task, `mise run //apps/apple:gen:verify`, so they also run by
      hand on a Mac; the `lint` job runs that task after SwiftLint.
- [x] P1.5 development.md (Generated code) and ci.md (jobs table) updated. Tests: none, because docs. 2026-12-10:
      also ci.md's `apple.yml` row (`-f lint=true`).

## P2: Desktop job

Pull request: not opened (committed on `main`, not pushed).

- [x] P2.1 `desktop` job in `ci.yml` on the `desktop` lane, apt step guarded for hosted runners, in `summary`'s needs.
      Tests: T.6, T.7. 2026-12-10: steps as `desktop.yml`'s Linux half, with sccache as the `rust` job. Shape
      changed: the shell did not build, so the job would have been red from its first run (as `desktop.yml` has
      been): two clippy findings (`build.rs`, `main.rs`, a missing `;`) fixed; the icons `tauri::generate_context!`
      needs added from the iPhone app's icon (`src-tauri/icons/`, named in `tauri.conf.json`); and a step that builds
      the wasm core before the Tauri build, in this job and in `desktop.yml`. The job packages only a `.deb`
      (`--bundles deb`); the README says why.
- [x] P2.2 ci.md: the job, and WebKitGTK among the server's packages. Tests: none, because docs. 2026-12-10: also
      development.md's workflow and affected-lanes tables.

## P4: Coordinator race

Pull request: not opened (committed on `main`, not pushed).

- [x] P4.0 Spike S3 run and recorded. 2026-12-10: on the Mac with Claude Code 2.1.337, six calls in three wakes, each
      `ToolCall` read before its call reached the handler. Codex, OpenCode and Gemini CLI are not installed there, so
      not run; plan.md says what their adapters write instead.
- [x] P4.1 Property test and the unskipped test written first and seen failing. Tests: T.11, T.12. 2026-12-10: the
      fake host writes its `tool_use` and `tool_result`, the skip is gone, and the test failed 12 of 200 on the old
      `settle`; `TestEveryTextBeforeAToolCallReachesTheBrokerFirst` failed on the old `settle` (wrapped as `claim`).
- [x] P4.2 `liveOut` sequence numbers, the `ToolCall` claim, the 10 s bound with its warning; the fake host writes its
      `ToolCall`; `DAEMON_KNOWN_RACES` removed. Tests: T.11 to T.13. 2026-12-10: `settle` gave way to `claim`; the
      sender is `run(send)`, so the tests drive it. Shape changed: the claim reads the tool from `native`, else the
      title, and takes only a call's first start (README, H7, Changed in the build). The old two `settle` properties
      gave way to the new one; property-tests.md's row says so.
- [x] P4.3 gaps.md "Text before a coordinator tool call" row closed. Tests: none, because docs. 2026-12-10: row
      removed.

## P5: Unit tests

Pull request: not opened (committed on `main`, not pushed).

- [x] P5.1 `stategit` test; `rename.sh` rewrites the constants. Tests: T.14, T.15. 2026-12-11: the test reads
      `product.json` through `productFile`; `rename.sh` reads `name` first (fails before any edit when it is missing)
      and rewrites `Folder` and `IntegrationBranch` in lower case.
- [x] P5.2 `carry`: the order test, `Import` refusal, batching moved to a pure function with its property test.
      Tests: T.16. 2026-12-11: `pieces(rows, limit)` holds `Export`'s batching unchanged; the property's row is in
      property-tests.md, Rules that never broke.
- [x] P5.3 `standby`: copy and takeover decisions as pure functions with table tests. Tests: T.17. 2026-12-11:
      `decide.go`: `nextCopy` (none, open the standby's records, or check the mark), `copyStale`, `takeoverDue`.
      What the computers are asked, and in which order, is unchanged.
- [x] P5.4 `lease`: the two database-free tests moved to `lease_test.go`. Tests: T.18. 2026-12-11: they pass nil
      queries to `Open`.
- [x] P5.5 `xtask`: module map and library name as pure functions with tests. Tests: T.19. 2026-12-11:
      `modulemap`, `host_lib` and the `BOUND` crate list; `cargo xtask swift` writes the same bindings as before.
- [x] P5.6 testing.md names the types-only exception (`who`). Tests: none, because docs. 2026-12-11: "Exceptions
      to rule 2", which also names `uniffi-bindgen` and the Tauri shell.

## P6: Small pins

Pull request: not opened (committed on `main`, not pushed).

- [x] P6.1 `apps/apple/mise.toml` `test` runs `tuist test App`, description says why. Tests: T.20. 2026-12-11: the
      description names the iPad's `--device` and why `AppMac` never runs; extra arguments reach `tuist test App`.
      `apps/AGENTS.md` says the same. The run itself is parked (T.20).
- [x] P6.2 gitleaks pinned in `mise.toml`, version noted here; `snapshot.sh` names `mise install`. Tests: T.21.
      2026-12-11: `gitleaks = "8.30.1"` (aqua backend), the latest release. The refusal says to run `mise install`,
      with its case in `snapshot.test.mjs` changed first. development.md and public-release.md say gitleaks is
      pinned.

## P7: TLC

Pull request: not opened (committed on `main`, not pushed).

- [x] P7.1 `tools/formal/check.sh` with pinned `tla2tools.jar` and checksum; `mise run formal`; Java pinned. Tests:
      T.22, T.23. 2026-12-11: `tla2tools.jar` 1.7.4, SHA-256 `936a2620...e050e88` in the script; Java
      `temurin-25.0.5.1+2.0.LTS` in `mise.toml`. Shape changed: 1.7.4, not 1.8.0, which is a rolling release (README,
      H10, Changed in the build); the script has its own tests (`check.test.mjs`, 5, stand-in `java` and `curl`),
      seen failing when a `.before.cfg` passed on any non-zero exit. `tools/AGENTS.md` and the root `AGENTS.md` name
      it.
- [x] P7.2 Weekly `formal` job in `ci.yml`, in `summary`'s needs; formal/README.md and ci.md. Tests: T.24.
      2026-12-11: runs on `schedule` and `workflow_dispatch` only, on the same runner choice as the other Linux jobs;
      `actionlint` passes. formal/README.md (Running them), ci.md (jobs table), testing.md (a layers row) and
      development.md (tools, `ci.yml` row). T.24 waits for the push and the CI run.

## Finish

- [x] F.1 Current-state pages updated: `docs/engineering/ci.md`, `development.md`, `testing.md`, `formal/README.md`,
      `gaps.md`. 2026-12-11: each as P1 to P7 changed it (P1 to P5 in their own commits); also `public-release.md`,
      the root `AGENTS.md`, `apps/AGENTS.md` and `tools/AGENTS.md`. gaps.md: the "End-to-end on Linux" and "Text
      before a coordinator tool call" rows closed (P3, P4), two rows opened (below), and the Machines and operations
      index names apple-apps-finish in place of this project.
- [x] F.2 What is left open is named (H5 stays with apple-apps-finish), and in `gaps.md` where it is a gap.
      2026-12-11. Left open:
      - H5, the Apple unit test target: [apple-apps-finish](../../apple-apps-finish/README.md) H8 and D3; gaps.md "Apple
        unit tests". Its H11 also turns `//apps/apple:test` into `swift test`, replacing P6.1's task.
      - T.20, `tuist test App` run: the owner, on a Mac with Xcode and an iPhone simulator that is not the
        self-hosted runner; unblocked by installing Xcode here or using another Mac.
      - The CI runs: T.4 to T.7, T.10, T.24 and the deployment checklist (R.1 to R.7): the owner; unblocked by the
        push of these commits to `main`, then the dispatches it names.
      - Codex, OpenCode and Gemini CLI under the H7 fix (spike S3 ran Claude Code only): unowned; unblocked by a
        computer with them installed. gaps.md "Text before a coordinator tool call on every host".
      - The public snapshot refuses at `main` on test fixtures (found in P6): unowned until a public release is
        planned; gaps.md "Public snapshot".
      - The `e2e-web` failures of CI runs 48516896202 and 48519943733: out of scope (README), not audited.
- [x] F.3 Moved to `finished/`, row added. 2026-12-14.
