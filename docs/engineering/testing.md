# Testing

The rules for tests in every module, for people and agents. What runs for a change, and what never does, is at the top
of [AGENTS.md](../../AGENTS.md); how the runs work is in [ci.md](ci.md).

## Why the layers

The end-to-end suites are the base. They start the real binaries, so one test runs a whole flow as a person or a
machine takes it, and together they run most of the code: 81% of the Go statements any test ran when it was measured
([tests_2026-12-17](../audits/tests_2026-12-17.md)). A unit or integration test is written for what those flows cannot
show: an error path no flow takes, a table of inputs, a rule about timing or limits, the security packages. A test
that only repeats a flow costs time and breaks on a refactor without catching anything the flow misses,
so the repo keeps none.

## Test layers

| Layer | What it covers | What is faked | Where it runs |
| --- | --- | --- | --- |
| **Unit** | What no flow shows of one package or module alone: its refusals, tables of inputs to its parsing and state machines, its rules about timing and limits | Everything outside the package | `mise run test`, and in `mise run //<lane>:check` |
| **Property** | The rule a fixed bug broke, against generated inputs ([property-tests.md](property-tests.md)) | The same | With the unit tests |
| **Integration** | Two or more packages of one module wired together, where no flow crosses: a handler and its store, the egress proxy and an upstream, a feature screen and a faked client | Only what lies outside the module | With the unit tests when it runs in process; `mise run integration` when it needs Postgres |
| **End-to-end** | A flow across modules: real broker, real daemons, a fake harness CLI, a real app ([e2e/README.md](../../e2e/README.md)) | The harness CLIs and nothing between the modules | Only in the daily run on `main` ([ci.md](ci.md#the-daily-run)), never for a change |
| **Real programs** | What the fakes cannot tell: that the agents' own CLIs go on after a restart, a power cut, an update, a switch and the loss of their computer, many at once, and refuse a step that nobody could be asked about ([below](#the-agents-own-programs)) | Nothing | `mise run e2e:real`, only when the owner asks |
| **Speed** | The paths people wait on ([performance.md](performance.md)) | Nothing | `mise run perf`, only when the owner asks |
| **Checked model** | Every order of events in the parts where order decides what is right: runs, delivery, subscriptions ([formal/README.md](formal/README.md)) | The code: a TLA+ model of its design | `mise run formal`, and in `mise run verify` when a model changed |

## Rules

1. **Test first.** New or changed behavior starts with a test that fails on the current code for the reason the
   change addresses. A bug fix starts with a test that reproduces the bug, and also ships its property test. You run
   the unit and integration tests you write; an end-to-end test you write and do not run (rule 7).
2. **Start at the flow.** Behavior a person or a machine reaches through the product is pinned by the end-to-end
   test of that flow. Which flows deserve one follows the product: the paths really taken, not one test per function.
   A change to what one module sends another (a wire type, an HTTP route, a daemon command, what an app reads) adds
   or changes one.
3. **A unit test is for what no flow shows.** Write one for an error or refusal no flow takes, a table of inputs to
   one function (parsing, formatting, the steps of a state machine), and a rule that depends on the data and not on
   the path: two callers at once, the same call twice, a limit, a restart half way, another project's rows. The
   security packages (seal, capability, relay token, secrets, pairing, vault, lease, grants, policy, egress, key
   store, push gate) are tested in full. Do not write one for the plain path of code a flow already runs. Unit tests
   are deterministic: no sleep that waits on another process, no dependence on test order, no network beyond
   loopback, no Docker.
4. **An integration test is for a boundary no flow crosses.** Packages that call each other get one where they meet
   only when the end-to-end suites do not pass there or cannot set up the case, in process where that is honest
   (`httptest`, loopback, a temporary folder, a temporary git repository).
5. **One test per behavior.** Before adding a test, read the ones in the same file (the same `describe` on the web).
   When one already takes that path, add a case or an assertion to it.
6. **Before every commit** that touches code, check whether the change needs a new test or changes an old one. When
   it needs none, say why in the pull request (a comment, regenerated code, a refactor the tests already cover, a
   path an end-to-end test already pins).
7. **No end-to-end test runs for a change**, not a suite and not a single one, in a simulator or a browser or against
   the binaries. The lint and the builds read a new one, and the next daily run is the first to run it. What
   that run finds is fixed the same way: reproduce it with a unit test or by hand, and the next one shows whether the fix holds.

Exceptions to rule 1: a comment-only edit, regenerated code, a refactor whose behavior existing tests cover.

A package with nothing from rule 3 has no unit test file: its flows are its tests. Where the logic of a package sits
inside calls to a database or another computer, the decisions move into small functions whose cases are a table
(`project/carry`, `broker/internal/worker/standby`) and the calls stay with the integration and end-to-end tests.

## Try it by hand

To see how a change looks and works, use the release build yourself, the way a person would, never through an
automated UI test or a run that takes pictures. Neither the merge nor the release waits for it (the owner's rule, 2026-12-28).

| Changed | The release build to try |
| --- | --- |
| The Mac app | `apps/apple/mac-install.sh` on a Mac with Apple silicon puts the Release app in Applications; open it there, in the background when someone works on that Mac |
| The iPhone or iPad app | The app in a simulator on a Mac, from scheme `App` built with `-configuration Release` and, as the Rust core has no x86_64 slice, `ARCHS=arm64` |
| The web app | `mise run //apps/pwa:build`, served by a broker |
| The broker or the daemon | A stack of its own on a laptop, `mise run configure` ([run-a-broker.md](../product/infrastructure/run-a-broker.md#the-stack)) |

- Walk the flow you changed from its start to its end, then what stands next to it on the same screen. Try what goes
  wrong too: no connection, an empty list, a second press.
- The release app comes to the front when a page in it opens. To press its buttons from outside while somebody works on that
  Mac, start a Debug build with `E2E_BEHIND=1` (`TestLaunch.staysBehind`): it stays behind the other windows.
- Say in the pull request what you tried, on what, and what you saw. When nobody has tried it yet, say that instead.
- Never on the broker, projects or data that people work with, unless its owner asked for that.
- Docs, tests and tools have nothing to try.

## Writing a test

- Assert what a caller can observe: a return value, an error, a status and its body, the rows written, the bytes on
  the wire, the text on the screen. A test that asserts which private helper ran breaks on every refactor.
- Fake at the module's own boundary, with the fakes the module already has. A new fake goes beside them.
- The refusals of one function are one table, not a test each. Anything read off the wire or from a file has cases
  in it for malformed, truncated and oversized input that assert an error and no panic.
- Cases that vary along one axis are a table; cases that share no state run in parallel; files go under a temporary
  folder; waiting is a poll with a deadline or an injected clock.
- A test that reads what a background pass also writes stops the pass and runs it when it wants its result. The
  daemon's project side moves a project's memory and text files into git a second after it opens, so the tests that
  compare its records stop its passes (`records` in `worker/daemon/host`) and call `Tick` themselves.
- A test that follows a movement films what is painted (`apps/pwa/e2e/support/pictures.ts`). What a script reads
  between two frames can be a layout that is never on the screen: it already has a chat's messages at their new place,
  and the app starts them from their old one before the next paint.
- Another machine is slower: GitHub's Windows took four times as long for the agents' tests as the one on the server, and
  a test that waited two seconds for a program failed there by chance. What should come has a minute to come, and
  nothing counts on what was done by some moment. A fifth of a core shows such a test before GitHub does:

  ```sh
  cd worker/daemon/agents && go test -c -o /tmp/agents.test .
  GOMAXPROCS=4 systemd-run --user --scope -q -p CPUQuota=20% /tmp/agents.test -test.v
  ```
- A test's name states the behavior it pins (`TestRunIsLostAfterHeartbeatsInARowWithoutIt`).
- A new unit or integration test must be able to fail: break the code by hand once and see it fail.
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
Go packages that have tests needing Postgres, side by side (`integration:*` in each module's `mise.toml`); it starts the Postgres of `e2e/compose.yaml`, and each test makes
and drops its own database. A check that passed is skipped until a file it reads changes ([ci.md](ci.md#what-is-remembered)).
A new package with such tests, or in `e2e/go`, gets a line there: `mise run verify` says so. `mise run //<lane>:check` runs the lane's unit tests after its lint and build.

## Integration tests on Postgres

`dbtest.New(t)` (`shared/db/dbtest`) makes a database with a random name on the Postgres at `E2E_DATABASE_URL`
(default: the one `e2e/compose.yaml` publishes on 127.0.0.1:54330), a copy of one with every migration applied, and
drops it when the test ends. `dbtest.Empty(t)` has no migration applied. That Postgres is in memory, and nothing waits for a disk. A test never shares a database with another, so they are safe side by
side and beside an end-to-end run.
OpenBao and SeaweedFS are not started for these tests: a package that talks to one fakes it at its own
boundary, and the real ones are driven by `e2e/go`.

## End-to-end tests

They are chosen by what the product does ([e2e/README.md](../../e2e/README.md)): a flow a person or a machine takes
gets one, at the layer that owns it (`e2e/go` for the broker and daemons, `apps/pwa/e2e` for the web app, `e2e/apple`
for the Apple apps). Do not add a unit test for what an end-to-end test already pins; do add an end-to-end test when a
change crosses a module boundary.

### The agents' own programs

`mise run e2e:real` runs `e2e/go/real` with the agent CLIs that are installed on this computer, signed in as you are:

| Test | What happens |
| --- | --- |
| One thread, every agent | A restart and a power cut in the middle of a command of each, a switch from one to the next, and in the end its computer is gone |
| Many agents at once | Two of each program at a command, while the daemons, the broker, the project's computer and the line go away and come back; then each switches to another program in the middle of a command, back again, and to another model; then one of two computers is gone |
| Agents that ask each other | One waits for the answer of another program's agent while their daemon restarts |
| An agent at a screen | A restart between two steps, and a power cut |
| A long talk | Longer than an agent is told word for word: the one that takes over looks up what it was not told |
| A coordinator | A restart, a power cut, a long text and a switch to every agent; a thread on every agent at once, while its own computer has a power cut and theirs is gone |
| One computer for everything | The broker, the project and its agents lose their power together, while a coordinator and its threads work |
| A step that nobody could be asked about | It is not taken |

It is no part of `mise run verify`, because it costs some of your subscription (short prompts to each one's smallest
model, some 30 minutes for all) and a model's words differ from run to run. No change and no release needs it: propose it
when how agents run has changed or a CLI got a new version, and run it when the owner says so.

- `REAL=claude-code,opencode mise run e2e:real` takes only those agents, and `-- -run TestManyAgentsAtOnce` only that test.
- `FROM=<path>` names an older daemon. The computers have it at first, and this version's from the first restart on.
- `CODEX_HOME=<path>` is where Codex is signed in, when that is not `~/.codex`. The test's daemons have that folder as
  their own, as after a sign-in made in the app.

What is left out, and why, is in its first lines, and an agent that is at its limit fails its test: leave it out then.
