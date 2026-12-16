# Artifacts: test checklist

The tests of [plan.md](plan.md)'s test design. Authoritative for test state: an item is ticked when it passes,
with the date and the commit.

## Phase 1

- [ ] T1.1 A worker publishes a doc, and its next version (`TestAWorkerPublishesADoc`).
- [ ] T1.2 A stale base and another thread's artifact are refused (`project/artifacts` integration).
- [ ] T1.3 Secrets are refused on the worker and at the broker (`TestPublishRefusesSecrets`,
      `TestIntakeRefusesAWorkspaceValue`, `TestASecretNeverReachesAnArtifact`).
- [ ] T1.4 An html page runs in the sandbox under its token only (`TestContentToken*`,
      `TestAnHTMLPageRunsInTheSandbox`).
- [ ] T1.5 The coordinator attaches and never publishes (`TestCoordinatorToolsHaveNoPublish`,
      `TestPostMessageAttachesArtifacts`).
- [ ] T1.6 Claude Code's own artifact tools are off (`TestArtifactToolsAreOff`).
- [ ] T1.7 The core's artifact records and views (`artifacts_test.rs`).
- [ ] T1.8 The web app's row, See all, chips and viewer (`Artifacts*.test.tsx`, `artifacts.spec.ts`).
- [ ] T1.9 The Apple apps' rules and screens (`ArtifactRulesTests`, `ArtifactsUITests`).
