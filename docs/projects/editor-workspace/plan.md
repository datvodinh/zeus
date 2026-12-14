# Editor workspace plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-15 at `661ebcf0` and approved by the owner the same day; D14 and
D15, which the plan raised, were taken at the recommendation.

## Constraints

- Work on `main` (the owner's rule). The design and this plan are on the branch `editor-workspace` until they are
  approved; they are merged to `main` before any code is written.
- Tests first, in every layer ([testing.md](../../engineering/testing.md)). No phase fixes a bug, so no phase owes a
  property test.
- The editor's security design holds at every phase: its own origin, step-up before it opens, the computer owner's
  opt-in (`-editor`), the unix socket, the audit lines ([infrastructure/security.md](../../product/infrastructure/security.md#the-editor)).
  Every refusal below has a test row.
- A wire change is one pull request: `proto/`, `mise run gen`, broker, daemon, web. The Apple apps get only what
  `mise run gen` gives them (D11, D13). The editor's requests go over the app socket, not plain HTTP, so
  `proto/openapi/` does not change.
- Every wire change is additive. An old app, an old daemon and an old broker each keep today's behavior against the new
  others (Release plan).
- No migration (README, Scope). Which computer holds a thread's tree is read from the `runs` table.
- One stack, `.env` decides. Nothing here adds a setting to the stack: the editor stays the daemon's `-editor` flag.
- New code in new files; no file on `tools/structure/baseline.json` grows; at most 500 lines a file and 15 source files
  a folder. `worker/daemon/editor/editor.go` is 248 lines: the workspace file, the settings and the git hooks each go in
  a file of their own beside it. The web editor page goes in a new feature folder, `features/editor/`.
- In `apps/pwa/app`, a feature never imports another. The editor page's Thread panel shows the thread's conversation:
  the shell (`src/app/`) hands the page the thread's chat through a prop, so `features/editor` does not import
  `features/thread` or `features/chat`.

## Spikes

Run before the phase that rests on them, on the server's worker that runs the real editor (`zeus.thinkmay.net`), and
on a Mac with code-server and openvscode-server for the other two commands the daemon accepts. None has been run.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | Settings the daemon writes take effect in all three servers: `chat.disableAIFeatures` (AI off, D6), `workbench.startupEditor: none` (no welcome), `security.workspace.trust.banner: never` with trust kept on (D5). The first two from the workspace file; the banner, an application setting, from the server's machine settings (`--server-data-dir`, or `--user-data-dir` for code-server) | A setting has no effect from either place in one server (then the plan says which server keeps it, and the gap is recorded in `gaps.md`) | `code serve-web` as the server runs it (`code --version` recorded), code-server and openvscode-server latest; `661ebcf0` | | |
| S2 | VS Code applies a rewritten `.code-workspace` file without a reload: a new `files.readonlyInclude` makes an open folder read-only within 2 s, and removing it makes it editable again | The change needs a window reload, or is not seen at all (then the daemon makes the change through VS Code's own settings sync, or D2 becomes a banner with no lock, a new question) | As S1 | | |
| S3 | The server's environment reaches its integrated terminal and its Source Control git: `GIT_CONFIG_*` set on the server sets the credential helper and `core.hooksPath` for both, and the page opens a workspace from `?workspace=<path>` | Either does not see the variables (then the daemon writes the settings into the tree's `.git/config.worktree`, which `git worktree` keeps per tree) | As S1 | | |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | The trees and the workspace: which computer holds each thread's tree on the wire; the editor opens a workspace of the named trees, each folder named by its thread's title; a tree is read-only while its agent runs a turn | S2, S3 recorded; `mise run gen:verify`; `mise run //broker:check`, `//project:check`, `//worker/daemon:check`; T.1 to T.8 pass |
| P2 | The editor's settings and git: AI features, welcome page and trust banner; a credential for the tree's repository; commit only while the agent is idle; push only to the thread's branch | S1 recorded; `mise run //broker:check`, `//project:check`, `//worker/daemon:check`; T.9 to T.15 pass |
| P3 | The editor page on the web: full width, the top bar, the Trees and Thread panels, opened from the thread's ··· menu and from the Files tab; the Files tab is a list again | `mise run //apps/pwa:check`; T.16 to T.22 pass |
| P4 | The Outputs tab on the web: the project's tabs become Threads · Files · Outputs · Schedules; each pull request once, with its state, branch and threads | `mise run //apps/pwa:check`; T.23 and T.24 pass |
| P5 | The current-state pages and the real run: security, workers, apps, the interaction contract, `gaps.md`; the real editor run by hand | `mise run docs`; `mise run structure`; T.25 to T.27 pass |

## Order

The spikes run first; S2 and S3 decide P1's shape and S1 P2's. P1 carries the only `proto/` change and comes before
everything. P2 needs P1's workspace and the runner's turn state. P3 needs P1 (the trees, `EditorOpen.threads`) and
shows P2's read-only bar; it can start once P1 is merged. P4 needs nothing from the others and can run beside P2 or P3.
P5 is last: the real run checks the whole page with VS Code's own server.

## Design for the build

### P1: the trees on the wire

- `proto/protocol/v1/machines.proto`:
  - `EditorTree {thread, title, state, active, machine, machine_name, branch, finished}`: one thread's tree, on its
    latest run's computer. `branch` is `thread/<id>` when the thread works in a repository, else empty.
  - `EditorTreesGet {project}` answered by `EditorTrees {repeated EditorTree trees}`: `editor.trees` on the app
    socket. The Trees panel asks again on each `thread.state` of the project, so `active` stays current.
  - `EditorOpen` gains `repeated string threads`: the trees to open. Empty with `thread` set is today's thread editor,
    for an old app.
  - `EditorStart` gains `repeated EditorTree trees`: the broker gives the daemon the titles it does not know
    (finding 7).
  - `EditorReport` gains `bool workspace`: the daemon opened a workspace. The page says so when an old daemon opened
    a folder instead.
- Broker (`project/threads`, a new query in `shared/db/queries/threads.sql`): the project's threads with their latest
  run's machine and its name. `editor.open` checks that each named thread is the project's and that its latest run was
  on the asked computer; otherwise it refuses and writes `editor.refused` with reason `tree`.
- Daemon (`worker/daemon/editor/workspace.go`): writes `<session dir>/trees.code-workspace` with one folder per tree
  (`<work>/<thread>`, named by title; two equal titles get the thread's short id after them), and reports its path as
  the folder. The broker opens `?workspace=` for a path ending in `.code-workspace`, else `?folder=` as today.
  A tree whose folder is not on this computer is left out and named in the report.
- Read-only (D2): `runner.Runner` gains `Busy(thread) bool` and a callback on each turn's start and end. The editor
  rewrites the workspace's `files.readonlyInclude` from it (S2).

### P2: settings and git

- Settings (`worker/daemon/editor/settings.go`): in the workspace file and the server's own settings folder, where S1
  says each one takes effect. The daemon passes the server a settings folder of the session's own, so nothing is
  written into the person's VS Code settings.
- The credential (D3): the editor's server gets the same credential helper as a run, pointed at a socket of the
  session's. The daemon asks with `GitCredentialGet` and a new `editor_session` field. The broker answers only for an
  open session that this computer started, for a repository of one of the session's threads, and writes
  `git.credential` with the person who opened the editor. Anything else is empty and audited as `git.credential_refused`.
- Hooks (D2, D8): the server's `core.hooksPath` points at hooks the daemon writes per session. `pre-commit` refuses
  while the tree's agent is running a turn. `pre-push` refuses every ref but `refs/heads/thread/<id>` of that tree.
  Each then runs the repository's own hook of the same name, if any.
- The limit (D15): an installation token can push to any branch, and the hooks are on the computer. A person in the
  editor's terminal can bypass them, as they can do anything the daemon's user can (security.md, The editor). Only
  the forge's branch protection makes `main` and the integration branch safe from a token.

### P3: the editor page

- Routes `/p/:project/editor?machine=` and `/t/:thread/editor` (kept) in `features/editor/`. The sidebar shrinks to its
  icon strip while the page is open.
- Top bar: the project, the computer (a menu when more than one computer holds trees), "Open in new tab", the Trees
  and Thread toggles.
- The bar above the editor: "\<agent\> is working: read-only" or "Editable: your changes are in the tree at the next
  turn", from `Thread.active`.
- Trees panel: `editor.trees`, this computer's first, then other computers' greyed out with their names (D4); finished
  threads behind "Show finished" (D9). Choosing a tree elsewhere switches the computer and reopens the editor there.
  Showing finished trees reopens the editor with them.
- Thread panel: the focused tree's conversation, from the shell.
- Files tab: the editor frame and the Project Folder / VS Code row are removed. "Open in editor" shows when a computer
  offering an editor holds a tree of the project.

### P4: the Outputs tab

- `Overview.tsx`: tabs Threads · Files · Outputs · Schedules (D12), route `/p/:project/outputs`. The Files tab shows
  `FilesScreen` alone.
- Outputs groups `pr` outputs by URL. Each row shows the PR's title, state and branch from `prGet` and `pr.changed`,
  plus the threads that recorded it. Files, screenshots and links stay tiles as today.
- The Mac and iPhone keep one tab: a row in `gaps.md` (D13).

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1.2 | `editor.trees` lists each thread of the project once, on its latest run's computer, with title, state, `active` and branch | `TestEditorTreesNameEachThreadsComputer` in `e2e/go/editor/trees_test.go` | e2e:go | `mise run e2e:go -- -run TestEditorTrees ./editor/` |
| P1.2 | Refusal: `editor.trees` for a project you are not a member of answers `forbidden` | `TestEditorTreesRefusedOutsideTheProject` in `e2e/go/editor/trees_test.go` | e2e:go | same |
| P1.4 | Opened from a project with its threads, the editor opens a workspace: one folder per tree named by its title, no synced copies, no state files | `TestTheEditorOpensTheAgentsTrees` in `e2e/go/editor/workspace_test.go` | e2e:go | `mise run e2e:go -- -run TestTheEditor ./editor/` |
| P1.4 | Opened from a thread, the workspace holds only that thread's tree | `TestTheEditorFromAThreadOpensItsTree` in `e2e/go/editor/workspace_test.go` | e2e:go | same |
| P1.3 | Refusal: a thread of another project, or one whose tree is on another computer, is refused and audited `editor.refused` with reason `tree` | `TestTheEditorRefusesATreeElsewhere` in `e2e/go/editor/workspace_test.go` | e2e:go | same |
| P1.3 | An old app's `editor.open` (thread, no threads) still opens that thread's tree | `TestAnOldAppStillOpensAThreadsTree` in `e2e/go/editor/workspace_test.go` | e2e:go | same |
| P1.5 | A tree is read-only while its agent runs a turn and editable when the turn ends | `TestATreeIsReadOnlyWhileItsAgentRuns` in `e2e/go/editor/readonly_test.go` | e2e:go | `mise run e2e:go -- -run TestATree ./editor/` |
| P1.4 | An old daemon (no `workspace` in its report) opens the project folder, and the session says so | `TestAnOldDaemonOpensAFolder` in `e2e/go/editor/workspace_test.go` | e2e:go | same |
| P2.1 | The workspace and the server's settings folder carry AI off, no welcome, the trust banner hidden; the person's own VS Code settings are untouched | `TestTheEditorsSettings` in `e2e/go/editor/settings_test.go` | e2e:go | `mise run e2e:go -- -run TestTheEditorsSettings ./editor/` |
| P2.2 | A push of `thread/<id>` from the editor's environment reaches the fake forge with a credential from the broker, audited `git.credential` with the person | `TestTheEditorPushesTheThreadsBranch` in `e2e/go/editor/git_test.go` (codehost) | e2e:go | `mise run e2e:go -- -run 'TestTheEditor.*(Push\|Branch\|Commit\|Credential\|Hooks)' ./editor/` |
| P2.3 | Refusal: a push to `main` or to the integration branch is refused by the hook with its reason; the forge receives nothing | `TestTheEditorRefusesOtherBranches` in `e2e/go/editor/git_test.go` | e2e:go | same |
| P2.3 | Refusal: a commit while the agent runs a turn is refused; after the turn it succeeds | `TestTheEditorCommitsOnlyWhenTheAgentIsIdle` in `e2e/go/editor/git_test.go` | e2e:go | same |
| P2.2 | Refusal: a credential for a closed session, another computer's session, or a repository that is not the thread's is empty and audited `git.credential_refused` | `TestTheEditorsCredentialIsTheThreadsRepoOnly` in `e2e/go/editor/git_test.go` | e2e:go | same |
| P2.3 | The repository's own `pre-commit` hook still runs, and its refusal stands | `TestTheRepositorysOwnHooksStillRun` in `e2e/go/editor/git_test.go` | e2e:go | same |
| P2.2 | A run's own credential is unchanged: it still pushes its branch | `TestGitHubPushAndPullRequest` (exists) in `e2e/go/forge/github_test.go` | e2e:go | `mise run e2e:go -- -run TestGitHubPushAndPullRequest ./forge/` |
| P3.1 | The Files tab is a list; "Open in editor" opens `/p/:id/editor` full width, with the sidebar as icons and the Trees panel open | `editor-page.spec.ts` in `apps/pwa/e2e/tests/editor/` | e2e:web | `mise run e2e:web -- tests/editor` |
| P3.3 | The Trees panel lists this computer's trees, then other computers' greyed out with their names; finished ones behind "Show finished"; a tree elsewhere switches the computer | `trees.spec.ts` in `apps/pwa/e2e/tests/editor/` | e2e:web | same |
| P3.4 | The thread's ··· menu opens its tree with the Thread panel showing its conversation | `editor-page.spec.ts` | e2e:web | same |
| P3.2 | The bar says read-only while the agent works and editable after its turn | `editor-page.spec.ts` | e2e:web | same |
| P3.2 | "Open in new tab" opens the editor's address in a new tab, and the app's page stays | `editor-page.spec.ts` | e2e:web | same |
| P3.5 | Refusal: without step-up the page asks for the passkey and opens nothing (existing behavior, kept on the new page) | `editor-page.spec.ts` | e2e:web | same |
| P3.6 | At phone width the page follows D14's answer | `editor.phone.spec.ts` in `apps/pwa/e2e/tests/editor/` | e2e:web | same |
| P4.1 | The tabs read Threads · Files · Outputs · Schedules; Outputs lists a pull request two threads recorded once, with its state, branch and both threads | `outputs.spec.ts` in `apps/pwa/e2e/tests/library/` | e2e:web | `mise run e2e:web -- tests/library` |
| P4.1 | At phone width the Outputs tab is there and the Files tab shows files only | `tabs.phone.spec.ts` (updated) | e2e:web | `mise run e2e:web -- tests/navigation` |
| P5.2 | With VS Code's own server: no trust banner, no Copilot or chat, no welcome page; folders named by titles; a running tree refuses edits; Source Control commits and pushes the thread's branch | `editor-workspace.real.spec.ts` in `apps/pwa/e2e/tests/editor/` | e2e:web, by hand | `E2E_REAL_EDITOR="code serve-web --accept-server-license-terms" mise run e2e:web -- tests/editor` |

## Release plan

The broker and the web app ship in one image; daemons update from the broker's downloads.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| 1 | Broker and web app with P1 to P4 (the server) | An old daemon ignores `EditorStart.trees` and opens the project's folder; the page says that computer's daemon is older. An old web app sends `editor.open` with `thread` only and gets that tree, as today. The Apple apps send nothing new | `mise run doctor`; the Files tab is a list and Outputs is a tab; T.27 on the server | The previous image; nothing stored changed |
| 2 | Daemons with P1 and P2, on the computers that offer an editor | A new daemon against an old broker gets no trees in `EditorStart` and opens the thread's folder or the project's folder, as today | Opening the editor from the project shows the trees named by title; a push of a thread's branch is audited | The previous daemon from the downloads |
| 3 | Watch for one day | | The audit log's `editor.open`, `editor.refused` and `git.credential*` lines; the broker log's editor errors stay at their usual level | Step 1 or 2's rollback |
