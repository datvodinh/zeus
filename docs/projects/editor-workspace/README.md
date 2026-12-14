# Editor workspace: every agent's git tree in a full-width editor

> Status, 2026-12-15: Built, deploying. P1 to P5 are on `main` with their tests, and the real VS Code server ran
> locally; the deployment on `zeus.thinkmay.net` (deployment checklist R.1 to R.4) is next. Open: S2, whether a
> rewritten workspace changes read-only in the real server without a reload.
> Scope:
> - `apps/pwa`: the editor page, the Files and Outputs tabs.
> - `worker/daemon`: the editor's workspace, settings, read-only trees and push rule.
> - `proto/`: additive. `editor.trees`, the trees an editor opens, and the editor's git credential (plan, P1 and P2).
> - The broker: the trees' computers, and the editor's git credential.
> - `e2e/`.
>
> The Apple apps are not in scope (D11, D13). No migration.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| File | Holds |
| --- | --- |
| This README | The why, the findings, the design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/index.html](prototype/index.html) | The screens this project changes: today's Files tab (before), the editor page opened from a project and from a thread, the editor's clean-up, and the Outputs tab |

To see the prototype, serve the repository root and open the page:

```sh
python3 -m http.server 8765 --bind 127.0.0.1
# http://127.0.0.1:8765/docs/projects/editor-workspace/prototype/index.html
```

## Why

The owner opened VS Code from a project's Files tab on 2026-12-15, and the page made no sense:
- It squeezed the whole VS Code window into the 600 px side panel, above the outputs gallery.
- It opened the wrong folder: thread folders named by raw ids, and each thread twice.
- It showed VS Code's Restricted Mode banner and a Copilot sign-in.

The owner wants the editor to show what each agent is working on: its own git tree. They don't want the per-thread
copies of the shared files.

## Findings

At `1cd69a2d`.

1. **The project-level editor opens the synced copies, not the git trees.**
   - `folder()` in `worker/daemon/editor/editor.go:76-91` opens `<work>/<thread>` when a thread is given. Otherwise it
     opens `<work>/projects/<project>`.
   - `runner/files.go:21-23` says that folder holds one synced copy of the project's files per run, at
     `projects/<project>/<thread>/`, each with a state file beside it.
   - That is what the screenshot shows: `th_…` folders and `th_….json` files under `p_…`.
2. **Each thread's git tree already exists on the computer that ran it.**
   - `workdir()` in `runner/start.go:203-235` makes `<work>/<thread>` a git worktree of the project's repository, on
     branch `thread/<id>`.
   - A thread with no repository gets a plain folder.
   - A thread that came from another computer gets its tree restored from its checkpoint.
   - Opened from a thread (`/t/<id>/editor`, `ThreadEditorScreen.tsx`), the editor already opens that tree.
3. **The Files tab stacks two screens.**
   - `Overview.tsx:70-72` renders `FilesScreen` and then `LibraryScreen` in the same tab.
   - `FilesScreen.tsx:41-59` puts the Project Folder / `VS Code on <worker>` row and the editor frame above the
     outputs.
   - The editor gets the side panel's width, about 600 px, and VS Code's own sidebars leave its code column about
     80 px wide.
4. **The outputs gallery shows one pull request twice.** It lists one card per output
   (`LibraryScreen.tsx:40-45`), and two threads recorded PR #462. Each card shows an empty "PR" image.
5. **VS Code runs with its defaults.** The daemon starts `code serve-web` with the socket and base-path flags only
   (`editor.go`, `args`). It writes no settings, so Restricted Mode, Copilot's sign-in and the welcome view are all on.
6. **A run already pushes its own branch with short-lived credentials.**
   - `runner/start.go:88-93` points git's credential helper at the daemon.
   - The daemon asks the broker for a token for the run's task.
   - Nothing gives the editor's terminal or Source Control panel a credential today. Checked for the plan: the helper
     is set only in a run's environment (`runner/start.go:88-93`). The broker answers only for a run's task
     repositories or a project's clone (`project/forge/forge.go:126-160`).
   - The token is a GitHub App installation token for the repository, so it can push to any branch of it. Pushes are
     limited by the commands policy allows, not by the token.
7. **The daemon learns a thread's title only when it runs that thread** (`r.a.Thread.Title`,
   `runner/start.go:110`). Naming every tree's folder needs the titles of threads that are not running.

## Design

### The editor page (option B of the review)

A page of its own, full width:
- The app's sidebar shrinks to an icon strip.
- VS Code fills the page.
- A thin top bar shows the project, the computer (a menu, when more than one computer holds trees) and
  "Open in new tab".
- Two side panels can be toggled:
  - **Trees**: the agents' trees on this computer, then those on other computers greyed out with their computer's
    name (D4). Finished threads are hidden behind "Show finished" (D9).
  - **Thread**: the conversation of the focused tree's thread.

It opens from two places (D7):
- **The thread's ··· menu**: that thread's tree. The Thread panel is open and Source Control comes first.
- **The project's Files tab**, with "Open in editor": every active tree of the project on the chosen computer. The
  Trees panel is open.

The editor no longer opens inside the side panel. The Files tab becomes a list again.

### What VS Code opens

The daemon writes a VS Code workspace file:
- One folder per tree, named by its thread's title.
- From a thread, only that thread's tree.
- The synced copies and their state files are not in it. Shared files come later (D1).

The daemon also writes VS Code's settings:
- AI features off (D6).
- No welcome page.
- The Restricted Mode banner hidden, with Restricted Mode itself kept (D5).

### Editing and git

- A tree is read-only while its agent runs a turn, and editable when the agent is idle (D2). The bar above the
  editor says which. What a person changes is in the tree when the next turn starts.
- A person can commit and push from the editor (D3), to the thread's own branch only (D8). Pushing to the integration
  branch or `main` is refused. Those stay the coordinator's.

### The Outputs tab (web only)

- The project's tabs become Threads · Files · Outputs · Schedules (D12).
- Outputs lists each pull request once, merged by its link, with its state, branch and the threads that made it, in
  place of the empty image.
- The Mac and iPhone keep files and outputs together (D13). This is recorded as a gap until the Apple apps catch up.

### What stays

- The editor's security design: its own origin, step-up before it opens, and the editor's opt-in on each computer
  ([security.md](../../product/infrastructure/security.md#the-editor), The editor).
- The VS Code server and the broker's proxy, as web-navigation built them.
- The synced project folder and the Files list, until git-source-of-truth phase 6 replaces them.
- The Mac app: it still has no editor (D11).

## Questions

D1 to D13 were answered by the owner on 2026-12-15. D14 and D15 came from the plan; the owner asked to finish the project the same day, and both were taken at the recommendation.

| # | Question | Options | Recommendation | Confidence | Answer |
| --- | --- | --- | --- | --- | --- |
| D1 | What does the editor's Shared files folder show? | Trees now, shared later; the thread's synced copy now; a real bucket mount; none | Trees now, shared later | 75%: git-source-of-truth phase 6 removes the synced copies | Trees now. Shared files are added once phase 6 decides the bucket folder |
| D2 | What happens when a person edits a tree whose agent is running? | Read-only while running; editable with a warning; pause the agent | Read-only while running | 70% | Read-only while running |
| D3 | Which git actions does the editor allow? | Commit, no push; view only; commit and push | Commit, no push | 55% | Commit and push |
| D4 | How do trees on other computers show? | Greyed out; hidden; restored here | Greyed out | 70% | Greyed out, with their computer's name |
| D5 | Restricted Mode? | Keep it and hide the banner; trust the agents' trees; VS Code's default | Keep it, hide the banner | 70%: a cloned repository's tasks should not run unasked | Keep it, hide the banner |
| D6 | VS Code's Copilot and AI chat? | Off; on; off with a setting | Off | 75%: the agents are in the Thread panel | Off |
| D7 | Where does the editor page open from? | Thread menu; project's Files tab; computer page; a shortcut | Thread menu and Files tab | 65% | Thread menu and Files tab |
| D8 | Which branches may the editor push to? | The thread's own branch; any; thread and integration | The thread's own branch | 75%: the integration branch and `main` are the coordinator's | The thread's own branch |
| D9 | Finished threads' trees? | Hidden with "Show finished"; all shown; removed | Hidden with "Show finished" | 65% | Hidden with "Show finished" |
| D10 | The project's folder name | editor-workspace; agent-trees; code-view | editor-workspace | 60% | editor-workspace |
| D11 | Which apps get the editor page? | Web and the desktop shell; also the Mac app | Web and the desktop shell | 70%: the Mac has no editor by design | Web and the desktop shell |
| D12 | Split the outputs from Files? | Their own Outputs tab; keep under Files; out of scope | Their own tab | 65% | Their own Outputs tab |
| D13 | The Apple apps keep files and outputs in one tab. Do they split too? | Split on Apple too; web only for now; keep together | Split on Apple too | 50%: the web app copies the Mac | Web only for now, recorded as a gap |
| D14 | What does the editor page do at phone width (the thread's ··· menu offers the editor there today)? | The editor alone, with the top bar, no panels; not offered on a phone; the same page with panels as sheets | The editor alone, no panels | 60%: the phone is for following work, not editing; today's phone route already shows the bare editor | The editor alone, no panels: taken at the recommendation when the owner asked to finish the project, 2026-12-15 |
| D15 | D8 refuses pushes to `main` and the integration branch. The token can push to any branch, and a hook on the computer can be bypassed from the editor's terminal. Is that enough? | Hooks, with the limit written in security.md; also check the repository's branch protection and warn in the editor when `main` or the integration branch is unprotected; push through the broker, which checks the branch | Hooks and the limit written down | 65%: the editor's user is already the daemon's user, who can do the same; a broker push proxy is a project of its own | Hooks and the limit written down: taken at the recommendation when the owner asked to finish the project, 2026-12-15 |

## Depends on

- [git-source-of-truth](../git-source-of-truth/README.md), phase 6: what Shared files becomes (D1).
- [web-navigation](../web-navigation/README.md), phase 3: the editor this project reshapes. It is ready to finish, and
  this project does not reopen it.
