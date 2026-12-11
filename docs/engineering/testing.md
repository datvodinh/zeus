# Testing

The rules for tests in every module, for people and agents. What runs where on GitHub is in [ci.md](ci.md).

## Why three layers

Until 2026-12-09 the repo had end-to-end tests only. They start the real binaries, so each one covers a lot, but a
suite of them is slow, a failure points at a flow and not at a function, and the error paths of a package are mostly
out of their reach. Unit and integration tests are now required in every module, and the end-to-end suites keep what
only they can show: a flow through the broker, a daemon and an app.

## Test layers

| Layer | What it covers | What is faked | Where it runs |
| --- | --- | --- | --- |
| **Unit** | One package or module alone: pure logic, parsing, state machines, encode and decode, every refusal it returns | Everything outside the package | `mise run test`, and in `mise run //<lane>:check` |
| **Property** | The rule a fixed bug broke, against generated inputs ([property-tests.md](property-tests.md)) | The same | With the unit tests |
| **Integration** | Two or more packages of one module wired together: a handler and its store, the egress proxy and an upstream, a feature screen and a faked client | Only what lies outside the module | With the unit tests when it runs in process; `mise run integration` when it needs Postgres |
| **End-to-end** | A flow across modules: real broker, real daemons, a fake harness CLI, a real app ([e2e/README.md](../../e2e/README.md)) | The harness CLIs and nothing between the modules | `mise run e2e:go`, `mise run e2e:web`, `apple.yml` |
| **Speed** | The paths people wait on ([performance.md](performance.md)) | Nothing | `mise run perf`, by hand |
| **Checked model** | Every order of events in the parts where order decides what is right: runs, delivery, subscriptions ([formal/README.md](formal/README.md)) | The code: a TLA+ model of its design | `mise run formal`; weekly and on dispatch in CI (`formal`) |

## Rules

1. **Test first.** New or changed behavior starts with a test that fails on the current code for the reason the
   change addresses. A bug fix starts with a test that reproduces the bug, and also ships its property test.
2. **Every package has unit tests** for its public behavior. They are deterministic: no sleep that waits on another
   process, no dependence on test order, no network beyond loopback, no Docker.
3. **Packages that call each other have an integration test** at the boundary where they meet, in process where that
   is honest (`httptest`, loopback, a temporary folder, a temporary git repository).
4. **A change to what one module sends another** (a wire type, an HTTP route, a daemon command, what an app reads)
   adds or changes an end-to-end test. Which flows deserve one follows the product: the paths a person or a machine
   really takes, not one test per function.
5. **Before every commit** that touches code, check whether the change needs a new test or changes an old one. When
   it needs none, say why in the pull request (a comment, regenerated code, a refactor the tests already cover).

Exceptions to rule 1: a comment-only edit, regenerated code, a refactor whose behavior existing tests cover.

Exceptions to rule 2: a package that holds only types or constants with no rule between them has nothing to observe,
so it has no test (`shared/common/who`, one struct). A constant that must follow something else does get one:
`shared/common/stategit` is tested against `product.json`. Where the logic of a package sits inside calls to a
database or another computer, the decisions move into small functions with unit tests and the calls stay with the
integration tests (`project/carry`, `broker/internal/worker/standby`). `apps/shared/uniffi-bindgen` and the Tauri
shell have none either: each is one call into UniFFI or the core, checked by `gen:verify` and the desktop build.

## Writing a test

- Assert what a caller can observe: a return value, an error, a status and its body, the rows written, the bytes on
  the wire, the text on the screen. A test that asserts which private helper ran breaks on every refactor.
- Fake at the module's own boundary, with the fakes the module already has. A new fake goes beside them.
- Every refusal path has a case. Anything read off the wire or from a file has cases for malformed, truncated and
  oversized input that assert an error and no panic.
- Cases that vary along one axis are a table; cases that share no state run in parallel; files go under a temporary
  folder; waiting is a poll with a deadline or an injected clock.
- A test's name states the behavior it pins (`TestRunIsLostAfterHeartbeatsInARowWithoutIt`).
- A new test must be able to fail: break the code by hand once and see it fail.
- A test file follows the lint and comment rules like any other file and is at most 500 lines. Test files do not
  count toward a folder's 15 source files ([structure.md](structure.md)).

## Modules

| Module | Unit | Integration | Commands |
| --- | --- | --- | --- |
| `shared/`, `project/`, `broker/`, `worker/daemon/` | `*_test.go` beside the code, standard library `testing`; `*_prop_test.go` with rapid | In process in the same run; with Postgres in `*_integration_test.go` behind the build tag `integration`, on a database of its own from `shared/db/dbtest` | `mise run //<module>:test`, `mise run //<module>:integration` |
| `apps/shared/` (Rust) | `#[cfg(test)]` beside the code, or a sibling `<name>_test.rs` when the tests are long | `client-core/tests/`: the core driven through its public API, and replays of the recorded streams in `proto/testdata` | `mise run //apps/shared:test` (cargo-nextest) |
| `apps/pwa/` | `<name>.test.ts(x)` beside the code, on Vitest | A feature screen rendered against a faked `@app/client` | `mise run //apps/pwa:test` |
| `worker/sandbox/` | `tests/test_*.py`, on pytest | The sidecar's loop over real pipes with the Cua SDK and Xlib faked | `mise run //worker/sandbox:test` |
| `tools/` | `<name>.test.mjs` beside each check, on Node's test runner, against a throwaway repository | | `mise run //tools:test` |
| `apps/apple/` | Swift Testing in `Shared/Tests/<Target>Tests`, for the Shared package's targets with no UI (`AppRules`); a property test draws its steps from a seeded generator | None: the app and the core meet in the end-to-end UI tests | `mise run //apps/apple:test` (`swift test`); `apple.yml` runs the end-to-end UI tests |
| `apps/landing/` | None: a static site with no logic | | `pnpm --filter landing build` |

`mise run test` runs every unit and in-process integration test and needs no Docker. `mise run integration` runs the
Go modules again with the tests that need Postgres; it starts the Postgres of `e2e/compose.yaml`, and each test makes
and drops its own database. `mise run //<lane>:check` runs the lane's unit tests after its lint and build.

## Integration tests on Postgres

`dbtest.New(t)` (`shared/db/dbtest`) makes a database with a random name on the Postgres at `E2E_DATABASE_URL`
(default: the one `e2e/compose.yaml` publishes on 127.0.0.1:54329), applies every migration and drops it when the
test ends. A test never shares a database with another, so they are safe side by side and beside an end-to-end run.
OpenBao and SeaweedFS are not started for these tests: a package that talks to one fakes it at its own
boundary, and the real ones are driven by `e2e/go`.

## End-to-end tests

They stay as they were ([e2e/README.md](../../e2e/README.md)) and are chosen by what the product does: a flow a person
or a machine takes gets one, at the layer that owns it (`e2e/go` for the broker and daemons, `apps/pwa/e2e` for the
web app, `e2e/apple` for the Apple apps). Do not add an end-to-end test for what a unit or integration test already
pins; do add one when a change crosses a module boundary.
