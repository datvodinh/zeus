# The web catches up: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-10.
- [x] G.2 Prototypes: none owed. Every screen copies a built Apple screen named in the README's Design; the
      desktop's Server page copies `App/SignIn.swift:177-222`. Confirmed by the owner with G.1, 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered (D1 to D4, the owner, 2026-12-10). 2026-12-10.

## P1: starting work

Pull request: none; committed on `main` (the owner's rule), waits for the push and the CI run.

- [x] P1.1 `features/thread/NewThreadSheet.tsx`: goal, title from the goal, Runs on; Start sends `thread.spawn`
      and opens the thread. The thread's ··· menu gains New Thread. Tests: T.1, T.3. 2026-12-11: built; Runs on is
      the web's `Popup` over approved computers; New Thread sits before Details as `ThreadMore.swift` draws it;
      Details moved to `Details.tsx` so `ThreadScreen.tsx` shrinks (332 to 262 lines).
- [x] P1.2 The Overview's plus follows its tab; `features/thread/NewThreadPage.tsx` at `/p/:project/threads/new` in
      both routers. Tests: T.2. 2026-12-11: built; New thread on Threads, New Schedule on Schedules, no plus on Files
      until P3's Add File; the phone's Threads page has the plus; the phone routes moved to `app/phoneRoutes.tsx`
      so `App.tsx` shrinks (412 to 362 lines); the model capsule reads "Automatic" before a pick, and a refused send
      keeps the words in the composer.
- [x] P1.3 Docs: `apps.md` (Web app, A thread; the Overview), `gaps.md` (The Overview's plus). Tests: none, docs.
      2026-12-11: `apps.md` Web app (A thread, The Overview's plus); `gaps.md` closes New Thread from a thread and
      New thread from the Overview, and The Overview's plus now names only Add File.

## P2: screens

Pull request: none yet.

- [x] P2.1 `@app/client`: `ThreadVm.planNow`, `planTotal`, `planStep`; rows and cards lead with the count.
      Tests: T.4. 2026-12-11: `PlanLine.tsx` on rows and mini cards; the link's peek says "Working · step n of t".
- [x] P2.2 `@app/client`: `watchDesktop(desktop, {thumb})`, one watch per desktop; `hooks/useDesktop.ts`.
      Tests: T.5. 2026-12-11: the watches in `packages/client/src/screens.ts`; `useDesktop` in `features/desktops/`
      (README, Changed in the build).
- [x] P2.3 `features/desktops/`: `DesktopGrid`, `DesktopPage`; `@app/ui` `DesktopTile`; the machine page's Screen
      group. Tests: T.5, T.6. 2026-12-11: the grid reaches the machine page through the shell's `screens` slot.
- [x] P2.4 `ControlPage`, `ControlBar`, `KeyBar`; Take Over by `desktop`; `/t/:thread/takeover` opens it; Take Over
      leaves `ThreadScreen.tsx`. Tests: T.6, T.7, T.9. 2026-12-11: with `Trackpad.tsx` and `useControl.ts`; the
      routes on Mac and phone.
- [x] P2.5 `RealScreenGroup` with the confirm sheet and `stepUp()`. Tests: T.8, T.9. 2026-12-11: `stepUp()`
      existed; `stepped()` and `needsPasskey()` added to `@app/client` for security-hardening to reuse.
- [x] P2.6 Docs: `apps.md` (Web app; Live screens), `gaps.md`. Tests: none, docs. 2026-12-11: `apps.md` Web app
      (The step count, Screens) and Live screens 7; `gaps.md` Machines > Screen now names only the Mac, Real screens
      and Live thread cards updated.

## P3: files

Pull request: none yet.

- [x] P3.1 `FolderList`, `FileRow`, `@app/ui` `FileIcon`: Recent, folders, Recently Deleted, live. Tests: T.10.
      2026-12-11: `FileRow` and the words in `components/files/`, the order in `features/files/order.ts`.
- [x] P3.2 `FileViewer`, `FileDocs`, `VersionsSheet`, `MoveSheet`, rename, conflict copies, Ask in Chat.
      Tests: T.11. 2026-12-11: rename is `RenameSheet.tsx`; the viewer opens from anywhere through `lib/fileOpen.ts`
      and `app/Hosts.tsx`.
- [x] P3.3 Delete with Undo, Restore. Tests: T.12. 2026-12-11: `Trash.tsx`; `SwipeDelete` gained an `action`.
- [x] P3.4 `FileSearch` with the project token. Tests: T.13. 2026-12-11: in place in the Files tab; every-project
      search finds nothing in projects on computers (`gaps.md`).
- [x] P3.5 `components/upload/`: Add File, the composer's plus menu, drop on the chat, the tray, `chat.send` with
      `attachments`. Tests: T.14, T.15. 2026-12-11: `Composer` gained `plus`, `tray` and `ready`; Add File on the
      Overview's plus and in the phone's Files header.
- [x] P3.6 Docs: `apps.md` (Web app, Files; Project files), `gaps.md` (Files panel in the apps). Tests: none, docs.
      2026-12-11: `apps.md` Web app (Files, Attachments, the Overview's plus) and Project files; `gaps.md` Files panel
      updated, the Overview's plus closed, Search across every project opened.

## P4: the phone tab bar

Pull request: none; committed on `main` (the owner's rule), waits for the push and the CI run.

- [x] P4.1 `app/PhoneTabs.tsx` and `app/phoneRoutes.tsx` out of `App.tsx`: four tabs, `/schedules`. Tests: T.16,
      T.19. 2026-12-11: Projects, Inbox (its count), Schedules, Machines, no Search button; the tab paths in
      `lib/router.ts` (`tabPaths`); `/schedules` is the agenda; `App.tsx` 359 to 320 lines.
- [x] P4.2 `features/projects/ProjectSearch.tsx`; `/search` focuses it. Tests: T.17. 2026-12-11: projects by name,
      threads by title or goal; the `search` feature folded into it; no project token or file hits (README, Changed in
      the build).
- [x] P4.3 The Overview on the phone; `/library` moved. Tests: T.18. 2026-12-11: `Overview.tsx` moved to `app/`, with
      Back, "Overview", the plus (New thread, Add File, New Schedule) and the tabs under them; P1's Threads plus and
      P3's Files-header Add File moved onto it; `/library` opens Projects on a phone (wide stays until P5).
- [x] P4.4 Machines with Agents and Credentials rows at phone width; the Settings rows removed. Tests: T.19.
      2026-12-11: `features/machines/PhoneRows.tsx` (harnesses; keys and how many ask), a Machines label over the
      tiles; Agents and Credentials go Back to Machines.
- [x] P4.5 Docs: `apps.md` (Web app), design system `03_layout_and_elements.md` (the web under 700 px). Tests: none,
      docs. 2026-12-11: both rewritten for the four tabs; `apps.md` Files and the Overview's plus updated.

## P5: the rest

Pull request: none; committed on `main` (the owner's rule), waits for the push and the CI run.

- [x] P5.1 `components/pip/PipTile.tsx`, `lib/pip.ts`. Tests: T.20. 2026-12-11: drawn by `app/Hosts.tsx`; the thread's
      page floats it on leaving when its screen was open big and the thread works (`floatsOnLeave`); hidden on the
      thread's page and its Control page; CSS in `app/styles/interaction/pip.css`.
- [x] P5.2 Spike S2; `lib/textSize.ts`, `features/settings/TextSize.tsx`, `index.html` applies it. Tests: T.21.
      2026-12-11: S2 kept `zoom` but found a menu at the pointer lands at the pointer times the zoom, so the glass menu,
      `useDock` and the tile's drag divide by `rootZoom()` (plan.md, S2).
- [x] P5.3 `app/mac/paletteHits.ts`: messages and files. Tests: T.22. 2026-12-11: the hits are
      `components/search/hits.ts` and `useSearchHits.ts`, since Projects' phone search lists the same; `/library` on a
      wide window opens the last project's Overview on Files (README, Changed in the build).
- [x] P5.4 `features/projects/ProjectSettings.tsx`, `MascotPicker.tsx`; the capsule opens it; the Coordinator page
      keeps the avatar. Tests: T.23. 2026-12-11: opened through `lib/projectSettings.ts` and drawn by `app/Hosts.tsx`;
      the phone chat bar's Coordinator button became a gear that opens it; Threads See as on Apple.
- [x] P5.5 Always Allow, Allow This Host, `RuleSheet.tsx` and `rulePattern` removed. Tests: T.24. 2026-12-11: a
      step's page offers Ask Why only where the Apple apps do; Settings > Agents Ask Before still lists and deletes.
- [x] P5.6 Spike S1; the desktop's Server page, `use_broker`, `broker.json`, the menu's Use Another Broker;
      `frontendDist` is the Server page. Tests: T.25, T.26. 2026-12-11: built and tested with cargo on macOS
      (`src/broker.rs`, `server/index.html`, commands `start` and `use_broker`, a Broker menu). S1 and T.26 are parked:
      they need a Windows and an Ubuntu machine, which the build did not have (plan.md, S1; `gaps.md`, The desktop's
      broker). `ci.yml` and `desktop.yml` run `cargo test -p desktop` and no longer build the wasm core for it.
- [x] P5.7 Docs: `apps.md` (Web app; the desktop row and Client core), `02_colors_and_typography.md` (Text size),
      `gaps.md` (The web app as the Mac's window, Project rows corrected). Tests: none, docs. 2026-12-11: `apps.md` Web
      app (palette, Project Settings, Picture in picture, Text size, the Inbox's step page, `/library`), a new section
      The desktop app, the table and Client core; the design system's Text size and Appearance; `gaps.md` Rows in the
      apps, the web's window table (Project rows and Text size closed, Picture in picture now inside the tab only) and
      The desktop's broker.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/apps.md`, `docs/product/design/design_system/`,
      `docs/engineering/gaps.md`. 2026-12-11: with P5.7; `apps/pwa/AGENTS.md` names the shell's Server page.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap. 2026-12-11: open are S1 and T.26 (the
      desktop on Windows and Linux: the owner, with a Windows and an Ubuntu machine and a broker behind a domain;
      `gaps.md`, The desktop's broker), the CI runs of P1 to P5 (they wait for the push), the desktop release (the
      deployment checklist), the tile outside the tab (`gaps.md`, Picture in picture) and a message hit that opens its
      chat not scrolled to it (`gaps.md`, Search). Settings' General, Usage and Advanced stay with the usage project (D3).
- [x] F.3 Moved to `finished/`, row added. 2026-12-14.
