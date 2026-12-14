# Connectors: test checklist

One test run per item. Authoritative for test state.

- [x] T1 P1, e2e:go: the agent sees a stand-in; the host gets the value; the echo comes back as the stand-in; another
      host gets the stand-in. `TestTheAgentSeesAStandIn` in `e2e/go/connections`. Result: 2026-12-07, passes for a project held
      by the broker and one on its computer; fails as it should with the answer's swap-back taken out.
- [x] T2 P1, e2e:go: refusals and plain connections. `TestAConnectionHoldsSeveralValuesWithADescription`. Result:
      2026-12-07, passes.
- [x] T3 P1, e2e:web: Add Connection with hosts or plain. `credentials.spec.ts` (the connection test). Result:
      2026-12-07, passes at Mac width.
- [x] T4 P1: `mise run //services:check`, `mise run lint` (Swift skipped: no Xcode here), docs, structure, the web
      build. Result: 2026-12-07, clean. Also run: e2e:go `logins`, `chat`, `fleet`, `forge` pass; `schedules`
      `TestScheduleFollowsItsFile` fails waiting for a schedule file (the paused schedules-as-files work, which this
      change does not touch; not rerun on the commit before). `logins` failed once of four runs, under load beside `chat`.
- [x] T5 P2, e2e:go: `TestSSHKeyThroughAnAgent`. Result: 2026-12-14, passes: `ssh-add -L` in the run lists the key
      under its variable, `printenv` has no `DEPLOY_KEY`, no line of the key reaches the thread. Unit:
      `runenv.TestTheRunsAgentListsItsKeysAndSignsWithThem`, `runner.TestAPrivateKeyLeavesTheEnvironmentForTheAgent`.
- [x] T6 P3, e2e:go: `TestOneKind`. Result: 2026-12-14, passes: a database and data folder as the release before
      left them (env var, secret, SSH key, login sealed under `vault.key`) come up as four plain connections, the
      run gets the token and the SSH key through its agent, an env var is refused. Also: integration
      `db.TestOldKindsBecomeConnections`, `vault.TestAMovedValueOpensOnlyInTheConnectionItWasMovedTo`; e2e:web
      `credentials.spec.ts` 3 passed (Mac width); web unit 1895 passed. Apple: waiting for an `apple.yml` dispatch.
- [x] T7 P4, e2e:go: `TestValuesInOpenBao`. Result: 2026-12-14, passes: the value is at
      `secret/workspaces/<id>/connectors/deploy/token`, no sealed column is left, `credential_values` holds the
      variable and hint only, a scheduled run gets the value, a broker without OpenBao does not start. Also:
      `TestOneKind` moves values sealed under `vault.key` into OpenBao and deletes the file; integration
      `vault.TestMove*`, `db.TestTheSealedColumnsGoOnlyOnceEveryValueIsMoved`, the broker's and the credentials'.
      The full e2e:go run then failed 4 tests: 2 on files now in OpenBao (fixed), 2 on a raw daemon connecting
      before the project's computer saw the old one go (fixed in those tests and in `logins`, `threads`).
- [x] T8 P5, e2e:go: `TestTheRunSourcesItsFile`. Result: 2026-12-14, passes: `printenv` has no value, the file is
      mode 400 and named by `CONNECTORS_FILE`, a command that sources it gets the token, the file is gone once the
      thread resolves. Unit: `runner.TestLeasedValuesGoToTheRunsFileAndOutOfItsEnvironment`,
      `TestAFileThatRunsOutIsDeleted`, `runenv.TestARunsFileReadsBackAndOnlyItsUserMayReadIt`.
- [x] T9 P5, e2e:go: `TestAPrintedValueIsRedacted`. Result: 2026-12-14, passes: a value echoed to stdout or
      stderr and the file printed whole show `[redacted DEPLOY_TOKEN]`; the token is nowhere in the thread or the
      broker's log. Property: `runenv.TestNoValueSurvivesTheStream`; unit:
      `runner.TestACommandOfARunWithAFileIsWrappedToRedactItsOutput`,
      `runenv.TestAWrappedCommandKeepsItsStatusAndLosesItsValues`. The full e2e:go run after P5: every package passes but
      `projects`, whose `TestProjectsAreAChatList` failed once on a chat race this does not touch and passed twice
      on its own.
- [x] T10 P6, e2e:go and e2e:web: `TestAConnectorIsApprovedOncePerThread`. Result: 2026-12-14, passes: the
      thread's question names the connection, allowed the running run's file gets the value, the thread's next turn
      does not ask and the answer is kept as `secret|deploy`; another thread asks, denied its run never gets it.
      e2e:web: `credentials.spec.ts` answers the question in the thread pane (3 passed, with `inbox.spec.ts` and
      `schedules.spec.ts`, 12 in all). Unit: `policy.TestAConnectionAsksOncePerThreadInEveryMode`,
      `runner.TestAConnectionAllowedDuringTheRunIsAddedToItsFile`.
- [x] T11 P6, e2e:go: `TestAScheduleNamesItsConnectors`. Result: 2026-12-14, passes: a schedule you saved gets
      its connection with no card; one the coordinator made is refused at once with a line in its thread, then gets
      it once you save the schedule. Integration:
      `schedules.TestAScheduleTheCoordinatorNamesConnectionsInWaitsForAPerson`.
- [x] T12 P7, e2e:go: `TestNoStandIns`. Result: 2026-12-14, passes: the host a connection names gets the value the
      run sent, the run reaches it with no network question once the connection is allowed, no CA variable is set,
      and the transcript shows no value. Integration: `side.TestAThreadMayReachTheHostsOfTheConnectionsItWasAllowed`,
      `db.TestPlainGoesAndHostsStay`.
- [x] T13 P8, e2e:go: `TestAConnectionListsWhereItIsAllowed`, with its property test. Result: 2026-12-14, passes
      (allow, schedule, revoke, asks again, re-allow, resolve, delete), and the whole `connections` package; the
      property test and the broker's integration tests in `pkg/credentials` pass.
- [x] T14 P8, e2e:web: `connections.spec.ts`. Result: 2026-12-14, 4 passed, with navigation, phone and
      tabs.phone (14 in all); the app's unit tests 1902 passed.
- [ ] T15 P8, Apple: the Connections UI test, dispatched by hand. Result: not run; the Shared package's unit tests
      pass (95), the app is not built (no Xcode on the machine that wrote it).
