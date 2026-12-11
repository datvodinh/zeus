# Contract leftovers: test checklist

One test run per item. Authoritative for test state. Rows and commands are in [plan.md](plan.md#test-design).

## P1

- [x] T.1 P1.1, unit: old fields from an old app are taken and dropped. `TestOldFieldsAreDropped` in
      `shared/common/wire`, `mise run //shared:test`. Result: 2026-12-11, pass (`mise run //shared:check`, exit 0);
      it failed before `mise run gen` on the kept `idem`.
- [x] T.2 P1.3, unit: settings without the switches; an old saved row reads. `TestSettingsDefaults` in `project/side`,
      `mise run //project:test`. Result: 2026-12-11, pass (`mise run //project:check`, exit 0).
- [x] T.3 P1.2, integration: credentials without `ask_each_time`, the migration. `credentials_integration_test.go`,
      `mise run //broker:integration`. Result: 2026-12-11, pass (`TestCredentialsHaveNoAskEachTime`; `mise run
      integration`, every Go module, exit 0).
- [x] T.4 P1.3, e2e:go: failover and return need no setting. `TestHostFailoverNeedsNoSwitch` in `e2e/go/chat`,
      `cd e2e/go && go test -count=1 ./chat -run TestHostFailoverNeedsNoSwitch`. Result: 2026-12-11, pass (14.7 s),
      with `TestCoordinatorHostFailover` and `TestCoordinatorFailsOverToCodex` in `./threads` and `./connections`.
      `./chat`'s `TestPairingDenyAndRevoke` fails on the install script, at `5e30bc34` too: not this phase.
- [x] T.5 P1.4, unit and e2e:web: no switches, no "Ask each time". `mise run //apps/pwa:test`,
      `pnpm --filter e2e-web e2e credentials.spec.ts`. Result: 2026-12-11, pass: `mise run //apps/pwa:check` (1860 app,
      112 client, 237 ui tests); `CI=1` e2e:web `credentials.spec.ts agents.spec.ts`, 9 passed, after building the
      wasm core and the client.
- [ ] T.6 P1.5, e2e:apple: the Outbox does not send twice. `gh workflow run apple.yml -f only=AppUITests/MessagesTests`.
      Result: parked, no Xcode on this machine. `testAMessageWhoseAnswerIsLostIsSentOnce` is written (`-state
      unanswered`); ClientKit and the App's sources type-check with `swiftc` for macOS and `swift format lint` passes.
      Waits for a dispatch of `apple.yml` by hand.

## P2

- [x] T.7 P2.1, unit: the core's steps view. `steps_test.rs`, `mise run //apps/shared:test`. Result: 2026-12-11,
      pass: `mise run //apps/shared:check` (180 tests), with `src/steps_test.rs` (11), the property test
      `tests/steps_prop_test.rs` (200 generated histories of pages, live steps and replays) and the `ffi` and `wasm`
      surface tests.
- [x] T.8 P2.4, e2e:go: steps in order with pictures. `TestStepsAndPlanCounts` in `e2e/go/threads`,
      `cd e2e/go && go test -count=1 ./threads -run TestStepsAndPlanCounts`. Result: 2026-12-11, pass (13.2 s),
      extended to a second run: the numbering carries on, the page after the first run starts where it ended, and the
      second run's computer step keeps its picture. It needs `uv` on the path (the drawn test screen), as under mise.
- [x] T.9 P2.3, e2e:web: the list and the step picture. `steps.spec.ts`, `pnpm --filter e2e-web e2e steps.spec.ts`.
      Result: 2026-12-11, pass: `CI=1` e2e:web `threads/steps.spec.ts screen.spec.ts thread.spec.ts`, 9 passed, after
      building the wasm core and the client; `screen.spec.ts`'s LiveKit case fails to start its broker here (no
      `livekit-server` on this machine), not this phase. `mise run //apps/pwa:check` passes (1867 app, 114 client,
      237 ui tests), with `StepsList.test.tsx` (7) and the client's `pageSteps` tests.
- [ ] T.10 P2.2, e2e:apple: the thread sheet's steps. `gh workflow run apple.yml -f only=AppUITests/StepsTests`.
      Result: parked, no Xcode on this machine. `StepsTests` is written (`e2e/apple/Tests/Threads`); the Shared
      modules and the App type-check with `swiftc` for macOS and `swift format lint --strict` passes. Waits for a
      dispatch of `apple.yml` by hand.

## P3

- [x] T.11 P3.1, unit: a blocked entry that is not a host is refused. `TestSaveSettingsRefusesANonHost`,
      `mise run //broker:test`. Result: 2026-12-11, pass; it failed first (the save went on to the store). With
      `TestBlockedHostTakesANameAnAddressOrAPattern`, `TestBlockedHostRefusesWhatIsNotAHost` and the property test
      `TestABlockedEntryIsTakenOnlyAsAHost` in `project/policy`, and `TestSaveSettingsKeepsBlockedHostsAsThePolicyReadsThem`
      (integration, Postgres of `e2e/compose.yaml`).
- [x] T.12 P3.4, e2e:go: the screen's settings reach the egress policy. `TestNetworkFromSettings` in `e2e/go/fleet`,
      `cd e2e/go && go test -count=1 ./fleet -run TestNetworkFromSettings`. Result: 2026-12-11, pass (8.0 s), with
      `TestEgressThroughTheProxy`: a `*.` pattern blocks a host under it, a URL is refused and nothing is saved, Only
      Listed Hosts refuses an unlisted host.
- [x] T.13 P3.2, e2e:web: the Network page. `network.spec.ts`, `pnpm --filter e2e-web e2e network.spec.ts`. Result:
      2026-12-11, pass: `CI=1` e2e:web `settings/network.spec.ts`, after building the wasm core and the client;
      `settings.spec.ts` passes too. `NetworkPage.test.tsx` (7) and `SettingsScreen.test.tsx` in `mise run //apps/pwa:check`.
- [ ] T.14 P3.3, e2e:apple: the Network page. `gh workflow run apple.yml -f only=AppUITests/NetworkTests`. Result:
      parked, no Xcode on this machine. `NetworkTests` is written (`e2e/apple/Tests/Settings`); the App type-checks
      with `swiftc` for macOS and `swift format lint --strict` passes. Waits for a dispatch of `apple.yml` by hand.

## P4

- [x] T.15 P4.1, P4.2, unit: every refusal of `project.delete` deletes nothing. `delete_test.go`,
      `mise run //broker:test`, `mise run //project:test`. Result: 2026-12-11, pass. `TestDeletingAProjectAsksForStepUpFirst`
      (`broker/internal/gateway`, unit: `forbidden` `passkey` before the project side hears of it); with Postgres,
      `TestEveryRefusalComesBeforeAnythingIsWritten` (`not_found`, `not_archived`, `restoring`, `update_computer`
      "Update old to delete this project"), `TestARefusalOfTheBrokersOwnRecordsTakesTheTombstoneBack` and the
      property test `TestARefusedDeleteChangesNothing` in `broker/internal/gateway/deletes` (it failed with the
      tombstone written before the checks), and `TestDeleteRefusesWhatIsNotAnArchivedProjectAndDeletesNothing` in
      `project/projects`.
- [x] T.16 P4.3, integration and property: one project's rows and blobs go, no other's.
      `TestDeleteLeavesOtherProjectsWhole`, `mise run //project:integration`. Result: 2026-12-11, pass, with
      `TestDeleteRemovesEveryRowAndBlobOfTheProjectAndNoOther` (a row in every table that holds a project, shared
      events, five kinds of blob), `TestProjectDeleteTakesOnlyAnArchivedProjectAndSaysItWasRemoved` (`project/side`)
      and `TestEveryTableThatNamesAProjectIsCarried` (S1). The property test failed with the archived check taken
      out. The daemon's side: `TestADeletedProjectsCopyAndAsideGoAndAnotherStays`,
      `TestForgetRemovesADeletedProjectsThreadFoldersAndNoOther`, `TestForgetCloneRemovesOnlyThatProjectsClone`.
- [x] T.17 P4.2, P4.3, e2e:go: delete on a connected computer. `TestDeleteProject` in `e2e/go/projects`,
      `cd e2e/go && go test -count=1 ./projects -run TestDeleteProject`. Result: 2026-12-11, pass (12.0 s, inside
      `mise env`): the step-up, not archived and unknown refusals delete nothing; then the run stops, the records on
      the coordinator's computer, the worker's `work/<thread>` and `work/projects/<project>`, the standby copy and
      the backup (list and `GET /v1/backups/{project}` 404) go, `project.removed` reaches the app, the tombstone and
      one audit row stay, and the repository is free in `repository.list`. `./projects` and `./onhost` whole, and the
      standby, takeover and restore tests in `./chat`, pass with it.
- [x] T.18 P4.2, e2e:go: delete while the computer is away. `TestDeleteProjectWhileAway`,
      `cd e2e/go && go test -count=1 ./projects -run TestDeleteProjectWhileAway`. Result: 2026-12-11, pass (10.8 s):
      Ok at once with `project.removed`, the records stay while it is away, and go when it is back; the project is
      never listed again.
- [x] T.19 P4.4, unit: the core folds `project.removed`. `projects_test.rs`, `mise run //apps/shared:test`. Result:
      2026-12-11, pass: `mise run //apps/shared:check` (185 tests), with `client-core/src/projects_test.rs` (3) and
      the `ffi` and `wasm` surface tests.
- [x] T.20 P4.5, e2e:web: Archived, Unarchive, delete with the passkey. `archived.spec.ts`,
      `pnpm --filter e2e-web e2e archived.spec.ts`. Result: 2026-12-11, pass: `CI=1` e2e:web
      `projects/archived.spec.ts` after building the wasm core and the client (a second window of the project closes
      with the toast). The whole e2e:web suite: 115 passed, `screen.spec.ts`'s LiveKit case fails to start its broker
      (no `livekit-server` here), not this phase. `ArchivedScreen.test.tsx` (6), `useDeleted.test.tsx` (2), the
      sidebar's Archived row in `MacShell.test.tsx` and the client's `project.removed` test in
      `mise run //apps/pwa:check` (1885 app, 115 client, 237 ui tests).
- [ ] T.21 P4.6, e2e:apple: the same with Face ID. `gh workflow run apple.yml -f only=AppUITests/ArchivedProjectsTests`.
      Result: parked, no Xcode on this machine. `ArchivedProjectsTests` is written (`e2e/apple/Tests/Projects`); the
      App type-checks with `swiftc` for macOS and `swift format lint --strict` passes. Waits for a dispatch of
      `apple.yml` by hand.
- [x] T.22 P4, lanes: `mise run //broker:check`, `mise run //project:check`, `mise run //worker/daemon:check`,
      `mise run //apps/shared:check`, `mise run //apps/pwa:check`. Result: 2026-12-11, pass (each exit 0), with
      `//shared:check`, `mise run integration` (every Go module, exit 0), `gen:verify`, `//apps/apple:gen:verify`,
      `//proto:breaking`, `lint`, `docs` (164 pages, 0 problems) and `structure`.

## P5

- [x] T.23 P5.1, e2e:web: onboarding shows the App and stores no token. `onboarding.spec.ts`,
      `pnpm --filter e2e-web e2e onboarding.spec.ts`. Result: 2026-12-11, pass: `CI=1` e2e:web `onboarding/` (12
      passed) after building the wasm core and the client: with the App, "Connected · N repositories" and no
      `github_token` after Continue; without one, "This broker has no GitHub App." and the command.
      `ConnectScreen.test.tsx` (6) in `mise run //apps/pwa:check`.
- [ ] T.24 P5.1, e2e:apple: onboarding. `gh workflow run apple.yml -f only=AppUITests/OnboardingTests`. Result:
      parked, no Xcode on this machine. `OnboardingTests` checks the App's row and that no `github_token` is stored;
      the App type-checks with `swiftc` for macOS and `swift format lint --strict` passes. Waits for a dispatch of
      `apple.yml` by hand.
- [x] T.25 P5.2, unit and e2e:web: sign-in wording. `screens_test.rs`, `wakes_test.go`, `agents.spec.ts`,
      `mise run //apps/shared:test`, `pnpm --filter e2e-web e2e agents.spec.ts`. Result: 2026-12-11, pass:
      `mise run //apps/shared:check`, `TestNoHostLeftSpeaksOfSignIns` in `mise run //project:check`, and `CI=1`
      e2e:web `agents.spec.ts onboarding/ settings/` (20 passed) after rebuilding the wasm core.
- [x] T.26 P5, lanes: `mise run check`. Result: 2026-12-11, pass (exit 0) with P3 and P5 in the tree: shared,
      project, broker, worker/daemon (with `release:check`), worker/sandbox, apps/shared, apps/pwa, apps/landing, tools,
      lint, docs, structure. Nothing generated changed (no core export), so `gen:verify` was not needed.
