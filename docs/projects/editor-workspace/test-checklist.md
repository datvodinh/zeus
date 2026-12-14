# Editor workspace: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md), Test design.

## P1

The e2e:go tests share a stack per test, so one test covers several items. All run with
`go test -count=1 ./editor` in `e2e/go` (the e2e Postgres up).

- [x] T.1 P1.2, e2e:go: `editor.trees` names each thread's computer, title, branch and turn.
      `TestTheEditorOpensTheAgentsTrees` in `e2e/go/editor/trees_test.go`. Result: 2026-12-15, passed.
- [x] T.2 P1.2, e2e:go: `editor.trees` of an unknown project is refused (there are no project members to refuse
      by). Same test. Result: 2026-12-15, passed.
- [x] T.3 P1.4, e2e:go: a workspace of the agents' trees named by title, no synced copies, the settings in the
      workspace and the server's data folder. Same test. Result: 2026-12-15, passed.
- [x] T.4 P1.4, e2e:go: from a thread, only its tree. Same test. Result: 2026-12-15, passed.
- [x] T.5 P1.3, e2e:go: a tree that is not the project's is refused with reason `tree` and audited. Same test; the
      other computer's and the never-run cases in `TestPickRefusesATreeThatIsNotThere`
      (`broker/internal/gateway/editor/trees_test.go`). Result: 2026-12-15, passed.
- [x] T.6 P1.3, e2e:go: an older app's thread editor (`thread`, no `threads`) still opens that tree. Same test.
      Result: 2026-12-15, passed.
- [x] T.7 P1.5, e2e:go: read-only during a turn, editable after. `TestATreeIsReadOnlyWhileItsAgentRuns` in
      `e2e/go/editor/trees_test.go`. Result: 2026-12-15, passed.
- [x] T.8 P1.4, unit: an older computer opens a folder and the session says so.
      `TestAnOlderComputerOpensAFolderAndTheSessionSaysSo` in `broker/internal/gateway/editor/hub_trees_test.go`:
      the e2e stack runs one daemon build, so an old daemon is a unit test. Result: 2026-12-15, passed.

## P2

- [x] T.9 P2.1, unit and e2e:go: the settings written, the person's own kept.
      `TestMachineSettingsKeepThePersonsOwnAndGoInTheServersDataFolder` in `worker/daemon/editor/workspace_test.go`,
      and T.3. Result: 2026-12-15, passed.
- [x] T.10 P2.2, e2e:go: the editor pushes the thread's branch with an App token for its repository alone.
      `TestTheEditorPushesTheThreadsBranchOnly` in `e2e/go/editor/trees_test.go`. Result: 2026-12-15, passed.
- [x] T.11 P2.3, e2e:go: a push to `main` refused, `main` unmoved. Same test; the integration branch and another
      thread's branch in `TestTheEditorPushesOnlyTheThreadsBranch` (`worker/daemon/editor/git_test.go`, real git).
      Result: 2026-12-15, passed.
- [x] T.12 P2.3, e2e:go: no commit while the agent runs a turn. T.7's test. Result: 2026-12-15, passed.
- [x] T.13 P2.2, integration: the credential only for the session's threads' repositories, written down with the
      person. `TestTheEditorsCredentialIsTheThreadsRepoOnly` in `project/forge/editor_integration_test.go`; a push
      to another repository gets none in T.10. The person's audit line is in the project's records, which the
      e2e stack keeps on the coordinator's computer. Result: 2026-12-15, passed.
- [x] T.14 P2.2, e2e:go: a run's own push unchanged. `TestGitHubPushAndPullRequest`. Result: 2026-12-15, passed.
- [x] T.15 P2.3, unit with real git: the repository's own hooks still run. `TestTheRepositorysOwnHooksStillRun` in
      `worker/daemon/editor/git_test.go`. Result: 2026-12-15, passed.

## P3

- [x] T.16 P3.1, P3.5, e2e:web: Files is a list; Open in editor opens the full-width page with Trees.
      `apps/pwa/e2e/tests/editor/editor-page.spec.ts`. Result: pass, "Files is a list; Open in Editor asks for the passkey, then opens the trees full width with the Trees panel".
- [x] T.17 P3.3, e2e:web: the Trees panel, other computers greyed out, Show finished, switching computer.
      `trees.spec.ts`. Result: pass, "trees on another computer are greyed out and switch the editor there; Show Finished adds the done ones".
- [x] T.18 P3.4, e2e:web: from the thread's ··· menu with the Thread panel. `editor-page.spec.ts`. Result: pass, "a thread's ··· menu opens its tree with the conversation beside it; the bar follows the agent's turn".
- [x] T.19 P3.2, e2e:web: the read-only bar follows the agent's turn. `editor-page.spec.ts`. Result: pass, the same test: read-only in the workspace and the bar while the turn runs, idle after.
- [x] T.20 P3.2, e2e:web: Open in new tab. `editor-page.spec.ts`. Result: pass, in T.16's test: the new tab opens the session's address.
- [x] T.21 P3.5, e2e:web: no editor without step-up on the new page. `editor-page.spec.ts`. Result: pass, in T.16's test: the frame comes only after the step-up's answer.
- [x] T.22 P3.6, e2e:web: the phone width as D14 answers. `editor.phone.spec.ts`. Result: pass, "the editor alone at a phone's width, from the thread's ··· menu" (the menu now offers it on a phone).

## P4

- [x] T.23 P4.1, e2e:web: the Outputs tab lists a pull request once with its state, branch and threads.
      `apps/pwa/e2e/tests/library/outputs.spec.ts`. Result: pass, "a pull request two threads recorded is one tile with its state, its branch and both threads".
- [x] T.24 P4.1, e2e:web: the phone's tabs. `tabs.phone.spec.ts`. Result: pass, tabs.phone.spec.ts and navigation.spec.ts moved to Outputs.

## Checks and the real run

- [x] T.25 `mise run docs`, `mise run structure`, `mise run gen:verify` at the P5 commit. Result: pass: docs 0 problems, structure ok, gen:verify ok.
- [x] T.26 `mise run //broker:check`, `//project:check`, `//worker/daemon:check`, `//apps/pwa:check` at each phase's
      commit. Result: pass for all four Go lanes and `//apps/pwa:check` (1931 app tests). The whole e2e:web run: 2 failures, both also failing on a clean origin/main (thread.spec model line, files.spec versions).
- [x] T.27 By hand, VS Code's own server: `E2E_REAL_EDITOR="code serve-web --accept-server-license-terms"`,
      `editor-workspace.real.spec.ts`; then once on `zeus.thinkmay.net` after deployment R.2. Result: pass locally with `code` 1.150.0: the workspace named by the thread's title, its file, no trust prompt; the Welcome page showed until the editor's address carried `skipWelcome`. Still to run on zeus.thinkmay.net after R.2.
