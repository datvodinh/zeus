# The web catches up plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

- Work on `main` (the owner's rule); no worktree.
- No wire change: every request and route is in `proto/` and `proto/openapi/app.yaml` already. If a phase finds it
  needs one, it stops and the change goes into the README first, as one pull request across every platform.
- Copy the built Apple screen each design section names; a difference is written into the README before the code.
- In `apps/pwa/app`, a feature never imports another feature; what two share goes in `components/`, `hooks/` or
  `lib/`. `@app/ui` never imports `@app/client`. Colors only from `styles/theme.css`.
- New code in new files; 500 lines a file, 15 source files a folder (tests not counted). `App.tsx` (360 lines) and
  `ThreadScreen.tsx` (332) only shrink: the phone routes, the tabs and Take Over move out.
- Tests first: a Vitest test beside each new file, and a Playwright spec at Mac width and at phone width for each
  flow.
- Docs ship with each phase: `docs/product/apps.md` (Web app), design system `03_layout_and_elements.md` (the web under
  700 px), and `docs/engineering/gaps.md` (The web app as the Mac's window, Memory and project files).

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | A Tauri 2 window that loads a broker's HTTPS address keeps the session cookie and runs passkeys (WebAuthn) on Windows (WebView2) and Linux (WebKitGTK 4.1) | Sign-in or step-up fails in either webview | A Windows 11 and an Ubuntu 24.04 machine, the shell from a throwaway branch, a broker from `mise run configure` behind a domain | Not run, 2026-12-11: the build had only a Mac (no Windows or Ubuntu machine, no WebView2 or WebKitGTK). The shell was built and its broker file tested with cargo on macOS; whether the cookie and passkeys work in the two webviews is open (`gaps.md`, The desktop's broker) and T.26 waits for it. Windows part, 2026-12-12, run on Windows 11 24H2 at 9b44478c by the cloudpc session; UAC off: passed; in WebView2 the Server page loads under the shell's CSP with no violation, navigates to `https://zeus.thinkmay.net`, and the broker's origin cannot invoke `start` or `use_broker`. Linux (WebKitGTK) still owed | None yet: if WebKitGTK refuses passkeys, Linux signs in with email or GitHub and the gap is written in `gaps.md` |
| S2 | `zoom` on the root scales the web app's layout, LiveScreen input and the context menu's placement correctly in Chrome, Safari and Firefox | A click lands off its target at a step other than 1 | 2026-12-11, macOS, Playwright's Chromium 159, WebKit 27.2 and Firefox 159, a page with LiveScreen's mapping (`toScreen`) and a menu placed at the pointer, each of the five steps; then the app itself in `text-size.spec.ts` | Partly disproved. Clicks land on their targets and LiveScreen maps a click to the picture's point within 2 of 800 at every step in all three engines (pointer and box positions come on the screen's scale). A fixed element placed at the pointer lands at the pointer times the zoom in all three (at 1.47, 298 becomes 438) | The scale stays `zoom` on the root; what is placed at a pointer or measured against a box divides by the zoom (`rootZoom` in `lib/textSize.ts`: the glass menu, the composer's dock, the tile's drag) |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 Starting work | New Thread from a thread's menu (sheet); the Overview's plus follows its tab; the empty New thread page | `mise run //apps/pwa:check` passes; T.1 to T.3 pass |
| P2 Screens | `ThreadVm` plan fields and the step count; `watchDesktop` in `@app/client`; Screen grid, a desktop's page, the Control view (wide and phone), the real-screen switches with step-up | `mise run //apps/pwa:check`; T.4 to T.9 pass |
| P3 Files | Lists with Recent and Recently Deleted, the viewer, versions, rename and move, delete and restore, search, Add File and the composer's uploads | `mise run //apps/pwa:check`; T.10 to T.15 pass |
| P4 The phone tab bar | Four tabs; search on Projects; the Overview on the phone; `/schedules` agenda; Machines with Agents and Credentials rows; Settings rows removed; `/library` and `/search` moved | `mise run //apps/pwa:check`; T.16 to T.19 pass; the phone shots look like the iPhone's |
| P5 The rest | Picture in picture; Text size; the palette's messages and files; Project Settings with the Mascot; Always Allow removed; the desktop's Server page and stored broker | `mise run //apps/pwa:check`; desktop clippy and build; S1, S2 run; T.20 to T.27 pass |

## Order

P1 first: it is small and gives the Overview's plus that P3's Add File and P4's phone Overview reuse. P2 next, since
it needs only the client and its own feature folder. P3 after P1. P4 after P1 and P3, because the phone's Library is
the Overview's Files tab. P5's items are independent of each other; the desktop item runs S1 first and can ship
before the rest of P5. Each phase is one pull request and ships alone.

## Test design

Unit tests are Vitest beside the code (`mise run //apps/pwa:test`). End-to-end specs are in `apps/pwa/e2e/tests`,
run on real brokers; a `*.phone.spec.ts` runs at 393 by 852, every other spec at 1360 by 860. One spec:
`pnpm --dir apps/pwa --filter e2e-web e2e tests/<file>` after the build steps of `mise run e2e:web`.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | A thread's menu has New Thread; Start sends `thread.spawn` with `from_thread`, the goal, the title and Runs on, then opens the new thread | `NewThreadSheet.test.tsx`; `tests/threads/new-thread.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/threads/new-thread.spec.ts` |
| P1 | The Overview's plus on Threads opens the empty page; the first message starts a thread in the project and its page replaces the empty one; back with nothing typed sends nothing | `NewThreadPage.test.tsx`; same spec, and `new-thread.phone.spec.ts` | Vitest, e2e:web | same, with `tests/threads/new-thread.phone.spec.ts` |
| P1 | Refused: Start is off with an empty goal; a refused spawn shows the broker's words and keeps the sheet | `NewThreadSheet.test.tsx` | Vitest | `mise run //apps/pwa:test` |
| P2 | A row and a card lead with "2/5" and the step; a thread with no plan shows none | `ThreadsScreen.test.tsx`, `ThreadFace.test.tsx` | Vitest | `mise run //apps/pwa:test` |
| P2 | A machine's page shows a tile per desktop with its driver, fed by thumbnails; one watch per desktop however many views | `DesktopGrid.test.tsx`, `client.screens.test.ts`; `tests/machines/screens.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/machines/screens.spec.ts` |
| P2 | A desktop's page; Open boots the standing sandbox; Control takes it (asking first when an agent drives), sends input by `desktop`, and leaving hands back | `DesktopPage.test.tsx`, `ControlPage.test.tsx`; same spec | Vitest, e2e:web | same |
| P2 | At phone width, Control's trackpad and key bar send moves, clicks and keys; a hidden tab sends `background` | `ControlBar.test.tsx`, `KeyBar.test.tsx`; `tests/machines/screens.phone.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/machines/screens.phone.spec.ts` |
| P2 | Show Real Screen asks, then sends `machine.decide`; a `passkey` answer runs the step-up and sends again; Let Agents Use It is off until it is on | `RealScreenGroup.test.tsx`; `tests/machines/screens.spec.ts` | Vitest, e2e:web | same as above |
| P2 | Refused: a lost computer shows "Lost" with Try Again; a step-up cancelled leaves the switch off | `ControlPage.test.tsx`, `RealScreenGroup.test.tsx` | Vitest | `mise run //apps/pwa:test` |
| P3 | Files shows Recent, the folders in order and Recently Deleted; a new file appears live | `FolderList.test.tsx`; `tests/files/files.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/files/files.spec.ts` |
| P3 | A file opens in the viewer (Markdown, text, image, PDF); Versions opens an older one; Rename and Move move it | `FileViewer.test.tsx`, `VersionsSheet.test.tsx`, `MoveSheet.test.tsx`; same spec | Vitest, e2e:web | same |
| P3 | Delete moves it to Recently Deleted with Undo; Restore puts it back; Memory is read only | `Trash.test.tsx`; same spec | Vitest, e2e:web | same |
| P3 | Search finds names and lines; a line opens the file there; backspacing the token searches every project | `FileSearch.test.tsx`; same spec | Vitest, e2e:web | same |
| P3 | Add File and the composer's Upload File upload at once; the message waits as Sending and goes with `attachments`; a failed upload retries from its × | `uploads.test.ts`; `tests/files/uploads.spec.ts`, `uploads.phone.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/files/` |
| P3 | Refused: an upload the broker refuses shows its words and nothing is sent | `uploads.test.ts` | Vitest | `mise run //apps/pwa:test` |
| P4 | The phone has four tabs, Inbox with its count, and no Search button | `PhoneTabs.test.tsx`; `tests/navigation/tabs.phone.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/navigation/tabs.phone.spec.ts` |
| P4 | Projects' field finds projects and threads; `/search` focuses it | `ProjectSearch.test.tsx`; same spec | Vitest, e2e:web | same |
| P4 | The threads button pushes the Overview on a phone; Files holds the Library; `/library` opens Projects | `routes.test.tsx`; same spec | Vitest, e2e:web | same |
| P4 | Schedules is the agenda; Machines lists Agents and Credentials rows; Settings has no Machines, Agents or Credentials rows on a phone | `SettingsScreen.test.tsx`; same spec | Vitest, e2e:web | same |
| P5 | Leaving a working thread with its screen open floats the tile; it settles in a corner; a click opens the thread | `PipTile.test.tsx`; `tests/thread/pip.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/thread/pip.spec.ts` |
| P5 | Text size has five steps, applies live and survives a reload | `textSize.test.ts`; `tests/settings/text-size.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/settings/text-size.spec.ts` |
| P5 | The palette lists projects, threads, messages and files; a file opens the viewer | `paletteHits.test.ts`, `Palette.test.tsx` | Vitest | `mise run //apps/pwa:test` |
| P5 | The capsule opens Project Settings; a new Mochi saves with `project.update` and shows in the row | `ProjectSettings.test.tsx`, `MascotPicker.test.tsx`; `tests/projects/mascot.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/projects/mascot.spec.ts` |
| P5 | A step's page has no Always Allow or Allow This Host; saved rules still list and delete in Settings | `ApprovalDetail.test.tsx`, `Pages.test.tsx`; `tests/inbox.spec.ts` | Vitest, e2e:web | `pnpm --dir apps/pwa --filter e2e-web e2e tests/inbox.spec.ts` |
| P5 | The desktop: no `broker.json` shows Server; a broker that answers is stored and loaded; one that does not keeps Server with the error; Use Another Broker forgets it | Rust tests beside `broker.rs` | cargo | `cd apps/shared && cargo test -p desktop` |
| P5 | The desktop signs in and opens a project against a real broker (S1) | Run by hand on Windows and Linux; recorded in T.26 | manual | `mise run //apps/pwa/desktop:build` |

## Release plan

The web app is built into the stack's web image (`deploy/docker/web.Dockerfile`) and ships with the broker's
release. The Windows and Linux desktop ships through `desktop.yml`, called by `release.yml` when release-please cuts
an `apps/pwa/desktop` release.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| Each phase's web image | The web app's screens | No wire change: old Apple apps and daemons are untouched; an open tab loads the new build on its next load (`index.html` is `no-cache`) | Open the changed screens at Mac and phone widths on the live broker; `/v1/health` answers | The previous web image |
| P5 desktop release | The shell: Server page, `broker.json`, the menu item; the web build no longer bundled | An installed old desktop still opens its bundled build, which reaches no broker (as today) | Install on Windows and Linux, choose the broker, sign in, open a project | The previous installer from the GitHub release |
