# Editor workspace: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md), Test design.

## P1

- [ ] T.1 P1.2, e2e:go: `editor.trees` names each thread's computer. `TestEditorTreesNameEachThreadsComputer` in
      `e2e/go/editor/trees_test.go`. Result:
- [ ] T.2 P1.2, e2e:go: `editor.trees` refused outside the project. `TestEditorTreesRefusedOutsideTheProject`.
      Result:
- [ ] T.3 P1.4, e2e:go: a workspace of the agents' trees, named by title, no synced copies.
      `TestTheEditorOpensTheAgentsTrees` in `e2e/go/editor/workspace_test.go`. Result:
- [ ] T.4 P1.4, e2e:go: from a thread, only its tree. `TestTheEditorFromAThreadOpensItsTree`. Result:
- [ ] T.5 P1.3, e2e:go: a tree of another project or computer refused, audited with reason `tree`.
      `TestTheEditorRefusesATreeElsewhere`. Result:
- [ ] T.6 P1.3, e2e:go: an old app's thread editor still opens. `TestAnOldAppStillOpensAThreadsTree`. Result:
- [ ] T.7 P1.5, e2e:go: read-only during a turn, editable after. `TestATreeIsReadOnlyWhileItsAgentRuns` in
      `e2e/go/editor/readonly_test.go`. Result:
- [ ] T.8 P1.4, e2e:go: an old daemon opens a folder and the session says so. `TestAnOldDaemonOpensAFolder`. Result:

## P2

- [ ] T.9 P2.1, e2e:go: the settings written, the person's own untouched. `TestTheEditorsSettings` in
      `e2e/go/editor/settings_test.go`. Result:
- [ ] T.10 P2.2, e2e:go: the editor pushes the thread's branch, audited with the person.
      `TestTheEditorPushesTheThreadsBranch` in `e2e/go/editor/git_test.go`. Result:
- [ ] T.11 P2.3, e2e:go: a push to `main` or the integration branch refused, nothing reaches the forge.
      `TestTheEditorRefusesOtherBranches`. Result:
- [ ] T.12 P2.3, e2e:go: no commit while the agent runs a turn. `TestTheEditorCommitsOnlyWhenTheAgentIsIdle`. Result:
- [ ] T.13 P2.2, e2e:go: the credential only for an open session's thread repositories.
      `TestTheEditorsCredentialIsTheThreadsRepoOnly`. Result:
- [ ] T.14 P2.2, e2e:go: a run's own push unchanged. `TestGitHubPushAndPullRequest` in
      `e2e/go/forge/github_test.go`. Result:
- [ ] T.15 P2.3, e2e:go: the repository's own hooks still run. `TestTheRepositorysOwnHooksStillRun`. Result:

## P3

- [ ] T.16 P3.1, P3.5, e2e:web: Files is a list; Open in editor opens the full-width page with Trees.
      `apps/pwa/e2e/tests/editor/editor-page.spec.ts`. Result:
- [ ] T.17 P3.3, e2e:web: the Trees panel, other computers greyed out, Show finished, switching computer.
      `trees.spec.ts`. Result:
- [ ] T.18 P3.4, e2e:web: from the thread's ··· menu with the Thread panel. `editor-page.spec.ts`. Result:
- [ ] T.19 P3.2, e2e:web: the read-only bar follows the agent's turn. `editor-page.spec.ts`. Result:
- [ ] T.20 P3.2, e2e:web: Open in new tab. `editor-page.spec.ts`. Result:
- [ ] T.21 P3.5, e2e:web: no editor without step-up on the new page. `editor-page.spec.ts`. Result:
- [ ] T.22 P3.6, e2e:web: the phone width as D14 answers. `editor.phone.spec.ts`. Result:

## P4

- [ ] T.23 P4.1, e2e:web: the Outputs tab lists a pull request once with its state, branch and threads.
      `apps/pwa/e2e/tests/library/outputs.spec.ts`. Result:
- [ ] T.24 P4.1, e2e:web: the phone's tabs. `tabs.phone.spec.ts`. Result:

## Checks and the real run

- [ ] T.25 `mise run docs`, `mise run structure`, `mise run gen:verify` at the P5 commit. Result:
- [ ] T.26 `mise run //broker:check`, `//project:check`, `//worker/daemon:check`, `//apps/pwa:check` at each phase's
      commit. Result:
- [ ] T.27 By hand, VS Code's own server: `E2E_REAL_EDITOR="code serve-web --accept-server-license-terms"`,
      `editor-workspace.real.spec.ts`; then once on `zeus.thinkmay.net` after deployment R.2. Result:
