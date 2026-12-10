# Contract leftovers: test checklist

One test run per item. Authoritative for test state. Rows and commands are in [plan.md](plan.md#test-design).

## P1

- [ ] T.1 P1.1, unit: old fields from an old app are taken and dropped. `TestOldFieldsAreDropped` in
      `shared/common/wire`, `mise run //shared:test`. Result:
- [ ] T.2 P1.3, unit: settings without the switches; an old saved row reads. `TestSettingsDefaults` in `project/side`,
      `mise run //project:test`. Result:
- [ ] T.3 P1.2, integration: credentials without `ask_each_time`, the migration. `credentials_integration_test.go`,
      `mise run //broker:integration`. Result:
- [ ] T.4 P1.3, e2e:go: failover and return need no setting. `TestHostFailoverNeedsNoSwitch` in `e2e/go/chat`,
      `cd e2e/go && go test -count=1 ./chat -run TestHostFailoverNeedsNoSwitch`. Result:
- [ ] T.5 P1.4, unit and e2e:web: no switches, no "Ask each time". `mise run //apps/pwa:test`,
      `pnpm --filter e2e-web e2e credentials.spec.ts`. Result:
- [ ] T.6 P1.5, e2e:apple: the Outbox does not send twice. `gh workflow run apple.yml -f only=AppUITests/MessagesTests`.
      Result:

## P2

- [ ] T.7 P2.1, unit: the core's steps view. `steps_test.rs`, `mise run //apps/shared:test`. Result:
- [ ] T.8 P2.4, e2e:go: steps in order with pictures. `TestStepsAndPlanCounts` in `e2e/go/threads`,
      `cd e2e/go && go test -count=1 ./threads -run TestStepsAndPlanCounts`. Result:
- [ ] T.9 P2.3, e2e:web: the list and the step picture. `steps.spec.ts`, `pnpm --filter e2e-web e2e steps.spec.ts`.
      Result:
- [ ] T.10 P2.2, e2e:apple: the thread sheet's steps. `gh workflow run apple.yml -f only=AppUITests/StepsTests`.
      Result:

## P3

- [ ] T.11 P3.1, unit: a blocked entry that is not a host is refused. `TestSaveSettingsRefusesANonHost`,
      `mise run //broker:test`. Result:
- [ ] T.12 P3.4, e2e:go: the screen's settings reach the egress policy. `TestNetworkFromSettings` in `e2e/go/fleet`,
      `cd e2e/go && go test -count=1 ./fleet -run TestNetworkFromSettings`. Result:
- [ ] T.13 P3.2, e2e:web: the Network page. `network.spec.ts`, `pnpm --filter e2e-web e2e network.spec.ts`. Result:
- [ ] T.14 P3.3, e2e:apple: the Network page. `gh workflow run apple.yml -f only=AppUITests/NetworkTests`. Result:

## P4

- [ ] T.15 P4.1, P4.2, unit: every refusal of `project.delete` deletes nothing. `delete_test.go`,
      `mise run //broker:test`, `mise run //project:test`. Result:
- [ ] T.16 P4.3, integration and property: one project's rows and blobs go, no other's.
      `TestDeleteLeavesOtherProjectsWhole`, `mise run //project:integration`. Result:
- [ ] T.17 P4.2, P4.3, e2e:go: delete on a connected computer. `TestDeleteProject` in `e2e/go/projects`,
      `cd e2e/go && go test -count=1 ./projects -run TestDeleteProject`. Result:
- [ ] T.18 P4.2, e2e:go: delete while the computer is away. `TestDeleteProjectWhileAway`,
      `cd e2e/go && go test -count=1 ./projects -run TestDeleteProjectWhileAway`. Result:
- [ ] T.19 P4.4, unit: the core folds `project.removed`. `projects_test.rs`, `mise run //apps/shared:test`. Result:
- [ ] T.20 P4.5, e2e:web: Archived, Unarchive, delete with the passkey. `archived.spec.ts`,
      `pnpm --filter e2e-web e2e archived.spec.ts`. Result:
- [ ] T.21 P4.6, e2e:apple: the same with Face ID. `gh workflow run apple.yml -f only=AppUITests/ArchivedProjectsTests`.
      Result:
- [ ] T.22 P4, lanes: `mise run //broker:check`, `mise run //project:check`, `mise run //worker/daemon:check`,
      `mise run //apps/shared:check`, `mise run //apps/pwa:check`. Result:

## P5

- [ ] T.23 P5.1, e2e:web: onboarding shows the App and stores no token. `onboarding.spec.ts`,
      `pnpm --filter e2e-web e2e onboarding.spec.ts`. Result:
- [ ] T.24 P5.1, e2e:apple: onboarding. `gh workflow run apple.yml -f only=AppUITests/OnboardingTests`. Result:
- [ ] T.25 P5.2, unit and e2e:web: sign-in wording. `screens_test.rs`, `wakes_test.go`, `agents.spec.ts`,
      `mise run //apps/shared:test`, `pnpm --filter e2e-web e2e agents.spec.ts`. Result:
- [ ] T.26 P5, lanes: `mise run check`. Result:
