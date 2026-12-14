# Editor workspace: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-15: the owner asked to build it.
- [x] G.2 Prototype `prototype/index.html` approved by the owner. 2026-12-15, with G.1.
- [x] G.3 Plan and checklists approved; D14 and D15 answered; the branch merged to `main`. 2026-12-15: D14 and
      D15 taken at the recommendation when the owner asked to finish; merged as `7ad710bd`.

## Spikes

- [x] S1 Where each setting takes effect in the three servers (plan, Spikes). Before P2. VS Code's own server, 2026-12-15: the trust prompt stays off; the Welcome page ignores server settings, so the address carries `skipWelcome`. openvscode-server and code-server not run.
- [ ] S2 A rewritten workspace file changes read-only without a reload. Before P1.5.
- [x] S3 The server's environment reaches its terminal and Source Control; `?workspace=` opens a workspace. Before P1.4. The workspace opens with its folders named by title (T.27); the environment is checked with the stand-in (`TestTheEditorPushesTheThreadsBranchOnly`).

## P1: the trees and the workspace

Committed on `main` with P2 (the owner works on `main`, no pull requests).

- [x] P1.1 `proto/`: `EditorTree`, `EditorTreesGet`, `EditorTrees`; `EditorOpen.threads`, `EditorStart.trees`,
      `EditorReport.workspace`; `mise run gen`. Tests: covered by T.1 to T.8.
      2026-12-15: `EditorTree`, `editor.trees`, `EditorOpen.threads`, `EditorStart.trees`, `EditorReport.workspace` and `EditorSession.workspace`.
- [x] P1.2 Broker: the project's threads with their latest run's computer (a query in `threads.sql`); `editor.trees`
      for project members. Tests: T.1, T.2.
      2026-12-15: `ListThreadTrees` and `threads.Hub.Trees`; answered by the project side, so it reaches a project hosted on a computer. There are no project members, so the refusal is an unknown project (`not_found`).
- [x] P1.3 Broker: `editor.open` with `threads` checks each is the project's and on the asked computer, and passes
      their titles in `EditorStart.trees`; `editor.refused` with reason `tree`; `?workspace=` for a workspace path.
      Tests: T.5, T.6.
      2026-12-15: the gateway asks the project side for the trees and `editor.Pick` checks them in `EditorOpen`.
- [x] P1.4 Daemon: `editor/workspace.go` writes the session's workspace file, one folder per tree named by title, and
      reports `workspace`; the page's address opens it. Tests: T.3, T.4, T.8.
      2026-12-15: `editor/workspace.go`; the hub opens `?workspace=` only when the daemon says it made one.
- [x] P1.5 Daemon: `Runner.Busy` and the turn callback; the editor rewrites `files.readonlyInclude` from it. Tests:
      T.7.
      2026-12-15: `Runner.Busy` and `Config.OnTurn` (a turn runs from a message to its turn end); `Service.TurnChanged` rewrites the workspace. S2 is checked in T.27.

## P2: settings and git

Committed on `main` with P1.

- [x] P2.1 Daemon: `editor/settings.go` writes AI off, no welcome page and the trust banner hidden, where S1 found
      each takes effect, into a settings folder of the session's own. Tests: T.9.
      2026-12-15: `editor/settings.go`. The servers' data folder is the daemon's (`<state>/editor`, `--server-data-dir`, `--user-data-dir` for code-server), so settings and extensions start apart from the person's own VS Code.
- [x] P2.2 `GitCredentialGet.editor_session`; the broker answers for an open session of that computer and a
      repository of one of its threads, audited with the person; the daemon's credential socket per session. Tests:
      T.10, T.13, T.14.
      2026-12-15: the broker fills `threads` and `person` from its own session record (`Hub.Opened`) and routes to the threads' records; `forge.editorCredential` gives a token only for a thread's task repository.
- [x] P2.3 Daemon: `editor/hooks.go`, the session's `pre-commit` (refused while the agent runs a turn) and `pre-push`
      (only `refs/heads/thread/<id>`), each then running the repository's own hook. Tests: T.11, T.12, T.15.
      2026-12-15: `editor/git.go`; every git client hook is in the session's folder, so a repository's own hooks still run.

## P3: the editor page

Pull request:

- [x] P3.1 `features/editor/`: the page at `/p/:project/editor` and `/t/:thread/editor`, full width, the sidebar as
      icons; routes on Mac and phone widths. Tests: T.16. Done: `features/editor/EditorPage.tsx`, `app/editorPage.tsx`; `MacPlace.focus` narrows the sidebar.
- [x] P3.2 The top bar (project, computer menu, Open in new tab, panel toggles) and the read-only bar. Tests: T.19,
      T.20. Done; Open in New Tab opens the session's own address.
- [x] P3.3 The Trees panel: this computer's trees, other computers' greyed out, Show finished, switching computer.
      Tests: T.17. Done: `TreesPanel.tsx`, `trees.ts` (`groupTrees`, `pickMachine`).
- [x] P3.4 The Thread panel, given the thread's chat by the shell; the thread's ··· menu opens the page. Tests: T.18. Done: the shell hands in `ThreadScreen`; `ThreadEditorScreen` is gone.
- [x] P3.5 The Files tab is a list again, with "Open in editor"; `FilesScreen` loses the editor frame and the
      Project Folder row. Tests: T.16, T.21. Done: "Open in Editor" (`files-editor`).
- [x] P3.6 The phone width, as D14 answers. Tests: T.22. Done: the editor alone; the thread's ··· menu now offers it on a phone too.

## P4: the Outputs tab

Pull request:

- [x] P4.1 `Overview.tsx`: Threads · Files · Outputs · Schedules, `/p/:project/outputs`; Outputs merges pull requests
      by link with state, branch and threads. Tests: T.23, T.24. Done: `pulls.ts` (`tilesOf`), `PullTile.tsx`; `/library` opens Outputs.
- [x] P4.2 `gaps.md`: the Mac and iPhone keep files and outputs in one tab (D13). Tests: none, a docs row. Done: in the VS Code on a worker row.

## P5: current-state pages and the real run

Pull request:

- [x] P5.1 `docs/product/infrastructure/security.md` (The editor: the workspace, read-only, the credential and its
      limit, the hooks), `workers.md`, `apps.md`, `interaction-contract.md` (the next version: `editor.trees`,
      `EditorOpen.threads`, the Outputs tab), `gaps.md` (the VS Code on a worker row). Tests: T.25. Done: contract v1.81.
- [x] P5.2 The real editor run by hand with VS Code's own server. Tests: T.27. Done locally; the address now asks for no Welcome page.

## Finish

- [x] F.1 Current-state pages updated: the pages in P5.1.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap: shared files in the editor (D1, waits for
      git-source-of-truth phase 6), the Apple apps (D11, D13), Windows.
- [ ] F.3 Moved to `finished/`, row added.
