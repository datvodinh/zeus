# The web catches up

> Status, 2026-12-11: Built (not released). P1 (starting work): New Thread from a thread's menu, the Overview's plus
> following its tab, and the empty New thread page. P2 (screens): the step count on rows, a machine's Screen grid, a
> desktop's page, Control and the real-screen switches with step-up. P3 (files): the Files tab's lists, the viewer and
> its sheets, Recently Deleted, search, Add File and the composer's uploads. P4 (the phone tab bar): the iPhone's four
> tabs, search on Projects, the phone Overview, the agenda, Agents and Credentials on Machines. P5 (the rest): picture
> in picture, Text size, messages and files in the palette, Project Settings with the Mascot, no Always Allow, the
> desktop's Server page. Open: the CI runs (pushed; GitHub starts no job until the account's billing is fixed), spike S1 and T.26 (the desktop on Windows and
> Linux, parked for want of those machines) and F.3. H1 and most of H2 closed by `c214d1f5` (PR 216); H3 by P1; H4 and
> H5 by P2; H6 by P3; H9 by P4; H7, H8, H10 and the rest of H2 by P5.
> Scope: `apps/pwa/app`, `apps/pwa/packages/ui`, `apps/pwa/packages/client`, `apps/pwa/desktop/src-tauri`; no
> contract change (the wire already carries everything); no migration.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

On 2026-12-07 the owner chose that the web app copies the Mac app screen for screen
([apps.md](../../product/apps.md#web-app)). The iPhone and the Mac were built first, so the web lacks what they have:
new threads from a thread or the Overview, the Screen list, files you can open. Message actions and hold menus
landed in PR 216. The [web-navigation](../web-navigation/README.md) project owns the sidebar sections it designed
(VS Code on a worker, assets, worker facts, connections); this project owns the rest of the distance to the Mac and
the iPhone.

## Findings

Evidence is at `35f28ca9` unless it says otherwise. Apple paths are under `apps/apple/App/Sources/`; web paths
under `apps/pwa/`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | Closed by `c214d1f5`: reactions, Reply, Copy, Forward, Edit and Delete from the message menu, with their marks | `app/src/feed/actions/` | None left |
| H2 | Mostly closed by `c214d1f5`: right-click and hold menus on messages, project rows, Inbox rows, schedule rows and thread links. Corrected: the Apple row menus have only Pin, Mute and Archive; the Mascot is a group in Project Settings, opened from the chat's capsule. The web has no Mascot picker anywhere, and its capsule opens the Coordinator page, which sends `avatar: ""` | `App/Mac/MacSidebar.swift:145-163`, `Features/Projects/ProjectsScreen.swift:157-175`, `Features/Projects/ProjectSettingsScreens.swift:92-93`, `Features/Chat/ChatBar.swift:22`; web `app/src/features/projects/CoordinatorScreen.tsx:37-47` | A project's Mochi cannot be changed on the web; `gaps.md` (Project rows) says the Mac's row menu has Mascot, which it does not |
| H3 | No New Thread from a thread's menu or the Overview's plus; nothing in the web app sends `thread.spawn` | `app/src/features/thread/ThreadScreen.tsx:165-184` (menu), `app/src/app/mac/Overview.tsx:35-48` (a plus only on Schedules); no `threadSpawn` under `app/src` | Work starts only from the chat |
| H4 | No Screen list on a machine, no standing desktop, no Control view, no real-screen switches; Take Over only from a thread, by run. The client watches by run only, with no `desktop` and no thumbnails | `app/src/features/machines/MachineDetail.tsx:62-68`, `app/src/features/thread/ThreadScreen.tsx:272-331`, `packages/client/src/client.ts:280-305`; the core already folds desktops (`packages/client/src/types.ts:174-188`, `FleetVm.desktops`) | The web cannot watch or drive a computer outside a thread |
| H5 | No step count on thread rows. The wasm core already sends `planNow`, `planTotal` and `planStep`; the TypeScript `ThreadVm` leaves them out | `apps/shared/client-core/src/view/thread.rs:32-35`, `packages/client/src/types.ts:5-25`, `app/src/features/threads/ThreadsScreen.tsx:97-113` | Rows say less than on the Mac and the iPhone |
| H6 | Files lists folders one level at a time and opens a file in a new browser tab: no viewer, search, upload, versions or trash. The composer's plus does nothing | `app/src/features/files/FilesScreen.tsx:26,105`, `packages/ui/src/components/chat/Composer.tsx:69-70` | Files must be opened elsewhere; nothing can be attached |
| H7 | No picture in picture and no Text size | `docs/engineering/gaps.md` (The web app as the Mac's window, Picture in picture and Text size); `app/src/features/settings/SettingsList.tsx` has Appearance but no Text size | A thread's screen closes with its page; only the browser's zoom |
| H8 | The palette searches thread titles and project names only; the Mac's lists projects, threads, messages and files. The Library is reachable only at `/library` | `app/src/app/mac/Palette.tsx:26-55`, `app/src/app/mac/routes.tsx:100`; `App/Mac/MacPaletteHits.swift:6-60` | `apps.md` (The Mac window, Search) says more |
| H9 | Under 700 px the tab bar is Projects, Inbox and Library with a Search button, not the iPhone's Projects, Inbox, Schedules, Machines; no agenda and no Overview at that width; Machines, Agents and Credentials are Settings rows | `app/src/app/App.tsx:284-319` (phone routes, no `/schedules`), `app/src/app/App.tsx:343-359` (tabs); `app/src/features/settings/SettingsList.tsx:70-91`; `App/Root.swift:124-170` | The phone web differs from the iPhone and from the design system |
| H10 | The Inbox still offers Always Allow and Allow This Host with a 7, 30 or 90 day rule sheet; the Apple apps dropped them | `app/src/features/inbox/ApprovalDetail.tsx:97-100,178-188`, `app/src/features/inbox/RuleSheet.tsx:65-95` | Two answers to one card |
| H11 | Settings has General, Usage and Advanced; the Mac has none of them | `app/src/features/settings/SettingsList.tsx:118-132` | Out of scope (D3) |
| H12 | The Windows and Linux desktop bundles the web build and runs it on its own origin; it cannot pick a broker. The shell exposes only `core_version` | `desktop/src-tauri/src/lib.rs:3-15`, `desktop/src-tauri/tauri.conf.json` (`frontendDist: ../../app/dist`) | The desktop app reaches no broker |

## What stays

- The Mac shell at 700 px and wider, `@app/ui` as the board kit, the routes the web-navigation project built.
- The wire: every request and route used here already exists (`thread.spawn`, `screen.watch` with `desktop` and
  `thumb`, `screen.control`, `screen.input`, `machine.decide` with `host_screen` and `agents_on_host`,
  `files.search`, `file.versions`, `file.move`, `file.delete`, `file.restore`, `POST /v1/files/{project}/upload`,
  `chat.send` with `attachments`, `rule.list`, `rule.delete`, `project.update` with `avatar`).
- The client core: it already folds desktops and the plan count. Only the TypeScript view types gain fields.
- Saved approval rules: listed and deleted in Settings > Agents Ask Before (`features/settings/Approvals.tsx`), as
  in `Features/Settings/ApprovalSettings.swift`.
- Settings' General, Usage and Advanced (D3).

## Design

Every screen copies a built Apple screen; the Swift file named is the approved board. No screen here lacks one, so
there is no prototype in `prototype/`: the desktop's broker page copies the Apple apps' Server page.

### Starting work (H3)

- **New Thread from a thread.** The thread's ··· menu gains New Thread, after Details, as in
  `Features/Thread/ThreadMore.swift:36`. It opens a sheet copied from `Features/Desktops/NewThreadSheet.swift`: the
  goal ("What should it do?"), Title filled from the goal's first sentence until edited, and Runs on (Coordinator
  picks, or an approved computer). Start sends `thread.spawn {from_thread, goal, title, needs.prefer}` and opens the
  new thread. At wide widths the sheet covers the window like the other sheets.
- **The Overview's plus.** The Overview's toolbar plus follows its tab, as on the iPhone
  (`Features/Overview/OverviewScreen.swift:69-82`): New thread on Threads, Add File on Files (see Files), New
  Schedule on Schedules. New thread pushes an empty thread page copied from `Features/Thread/NewThreadPage.swift`:
  back, the capsule "New thread", the strip waiting for a computer, the composer focused with the model capsule. The
  first message sends `thread.spawn {project, goal, harness, model}`; the thread's page replaces it. Back with nothing
  typed leaves nothing.
- Web files: `features/thread/NewThreadSheet.tsx`, `features/thread/NewThreadPage.tsx`, the route
  `/p/:project/threads/new` in both routers. No new `@app/ui` component; the sheet uses `Sheet`, `Cell` and
  `Segmented`.

### Screens (H4, H5)

- **Screen list.** A machine's page gains the iPhone's Screen group under its live picture
  (`Features/Desktops/DesktopsScreen.swift:132`): a two-column grid of thumbnails, one per desktop in
  `FleetVm.desktops` for that machine (agents' desktops, the standing sandbox, the real screen), each with its title
  and who drives it. Thumbnails come from `screen.watch {desktop, thumb: true}`. At wide widths the grid sits in the
  reading column, as the Mac lays out pages it has no layout of its own for.
- **A desktop's page.** Copies `Features/Desktops/DesktopScreen.swift`: the picture at its own shape, the latest steps
  of the thread on it, Open Thread and Control pinned to the bottom (Open boots the standing sandbox). Taking a
  desktop from an agent asks first. Route `/machines/:id/desktops/:desktop`.
- **Control view.** Replaces `TakeoverScreen` for every desktop, named by `desktop` (`run:`, `sandbox:`, `host:`).
  At wide widths it is today's Take Over (the pointer and keys go straight to the picture) with Hand Back. At phone
  width it copies `Features/Desktops/ControlScreen.swift`: the picture takes touch, the room under it is a trackpad,
  and the glass bar has Full Screen, Keyboard and More (Paste, Right Click); the key bar has esc, tab, ctrl, option,
  cmd, arrows and Paste. Leaving the page hands back. A hidden tab sends `screen.control {background: true}`. The old
  `/t/:thread/takeover` opens the thread's desktop in it.
- **Real screen.** Under the grid, the iPhone's Real screen group (`Features/Desktops/RealScreen.swift:8-45`): Show
  Real Screen and Let Agents Use It (the second off until the first is on). Turning either on opens the confirm sheet
  and sends `machine.decide`; when the broker answers `passkey`, the web runs `stepUp()` from `@app/client` and sends
  again. Control of the real screen does the same step first.
- **Step count.** `ThreadVm` in `@app/client` gains `planNow`, `planTotal` and `planStep`. The Overview's rows and
  the thread cards lead their line with "2/5" in Geist Mono and the step, as `Features/Overview/OverviewThreads.swift:170-173`
  and `Feed/Actions/Messages.swift:265`; the thread link's peek says "Working · step 2 of 5".
- Web files: `features/desktops/` (a new feature: `DesktopGrid.tsx`, `DesktopPage.tsx`, `ControlPage.tsx`,
  `ControlBar.tsx`, `KeyBar.tsx`, `RealScreenGroup.tsx`, `index.ts`); `hooks/useDesktop.ts`; `@app/client` gains
  `watchDesktop(desktop, {thumb})` beside `watchScreen`, keyed by desktop. `@app/ui` gains `DesktopTile`
  (component group `cards`) and reuses `LiveScreen` for input.

### Files (H6)

Copies the iPhone's Files (`Features/Files/`), which follows the approved files design.

- **Lists.** The Overview's Files tab: Recent (the four newest, `files.list {order: modified_desc, limit}`), the
  folders (Outputs and Uploads first, yours A to Z, Memory last and read only), the root's files, and Recently Deleted
  (`.trash`). A folder lists folders, then files newest first, each conflict copy under its original
  (`FileScreens.swift:5-9`). Rows copy `Files.swift:135-218`: a thumbnail (`/v1/files/{project}/thumb`) or the kind's
  glyph, the name, "who · when · size". Lists stay live from `files:<project>`. The project's Library stays under
  them, as now.
- **Viewer.** A file opens over the window, not in a new tab (`FileViewer.swift:6-9`): close, the name, More, and
  "who · version · time · size". Markdown at chat size, code and text in wrapped mono, a PDF in the browser's own
  viewer in a frame, an image that fits and zooms. More has Versions, Rename, Move, Download, Delete; a conflict copy
  offers Delete Copy and Use This One (`conflict.resolve`). Ask in Chat puts the file on the composer as a path
  attachment.
- **Versions** (`FileSheets.swift:6-7`): `file.versions`, newest first; one opens with `raw?v=`. **Move**
  (`FileSheets.swift:80-81`): the project's folders, then `file.move`. **Rename**: `file.move` in the same folder.
- **Trash.** Delete sends `file.delete` with the toast's Undo; Recently Deleted lists `.trash` and Restore sends
  `file.restore` (right-click or hold on a wide window, swipe on a phone, as the Inbox's rows).
- **Search.** The Files tab's search button opens search with the project as a token (backspace it for every
  project): "File names" and "Inside files", tapping a line opens the file at that line (`files.search`).
- **Upload.** The Overview's plus on Files is Add File: the browser's file picker, then
  `POST /v1/files/{project}/upload`. The composer's plus opens a menu with Upload File and Project Files; uploads
  start at once (a ring on each, a red × retries) and the message waits as Sending until they are done, then goes as
  `chat.send` with `attachments`. Dropping files on the chat does the same.
- Web files: `features/files/` grows to `FilesScreen.tsx`, `FolderList.tsx`, `FileRow.tsx`, `FileViewer.tsx`,
  `FileDocs.tsx`, `VersionsSheet.tsx`, `MoveSheet.tsx`, `FileSearch.tsx`, `Trash.tsx`, `uploads.ts`, `words.ts`;
  `components/upload/` holds what the composer and Files share (the tray, `useUploads`). `@app/ui` gains `FileIcon`.

### The phone tab bar (H9, D1)

Under 700 px the web copies `App/Root.swift:124-170`:

- The floating glass tab bar has four tabs: Projects (`grid`), Inbox (`inbox`, with its count), Schedules
  (`calendar`) and Machines (`monitor`). No Search button beside it.
- **Search** is the Projects page's field, always shown under its title (`Features/Projects/ProjectsScreen.swift:65-70`):
  projects, threads and, with a project token, files. `/search` opens Projects with the field focused.
- **Library** is where the iPhone has it: the Overview's Files tab. The phone gains the Overview as a pushed page
  (the chat's threads button pushes it: back, "Overview", the plus that follows the tab, the segmented control),
  the same `Overview` component as the pane. `/library` opens the Projects list on a phone and the last project's
  Overview on Files on a wide window, as `Nav.select(.library(nil))` does.
- **Schedules** is the agenda (`AgendaScreen`) at `/schedules`, as `SchedulesHome`.
- **Machines** copies `Features/Machines/MachinesScreen.swift:111-122`: Agents and Credentials as rows that push
  their pages, then a Machines label over the tiles. Machines, Agents and Credentials leave the Settings list.
- Web files: `app/PhoneTabs.tsx` (out of `App.tsx`), `app/phoneRoutes.tsx`; `features/projects/ProjectSearch.tsx`.

### The rest

- **Picture in picture (H7).** Leaving a thread's page while its screen is open and the thread works floats its
  screen in a tile over the app, copied from `Features/Thread/ThreadLive.swift:222` (`PipScreen`): what it does now
  and the plan count; a drag settles it in the nearest corner; a click opens the thread again; close on hover. It is
  306 wide at wide widths (the Mac's tile) and the iPhone's size at phone width. It floats inside the tab only.
  Web files: `components/pip/PipTile.tsx`, `lib/pip.ts`.
- **Text size (H7).** Settings gains the Text size row above Appearance, copied from
  `Features/Settings/SettingsScreens.swift:64-65`: a small A, five steps, a large A, the whole app following live.
  Kept in this browser's localStorage like Appearance and applied before the first paint by `index.html`. The steps
  are the iPhone's Dynamic Type sizes over its default (0.89, 1, 1.1, 1.21, 1.47), applied as `zoom` on the root.
  Web files: `lib/textSize.ts`, `features/settings/TextSize.tsx`.
- **The palette (H8).** Copies `App/Mac/MacPaletteHits.swift`: Projects (4), Threads (6, title or goal), Messages
  (6, from the chats the client holds) and Files (6, `files.search` with no project, debounced). A file opens the
  viewer; a message opens its project's chat. The Library leaves the global address as in the phone section.
  Web files: `app/mac/paletteHits.ts`.
- **Mascot (H2, corrected).** The chat's capsule opens Project Settings as a sheet, copied from
  `Features/Projects/ProjectSettingsScreens.swift`: Name, Instructions, Messages from threads, Repositories, a
  Coordinator row that opens today's Coordinator page, the Mascot group (`MascotPicker`, `ProjectRows.swift:182-184`:
  twelve busts in four columns, three tones) and Save (`project.update` with `avatar`). The row menus stay Pin, Mute,
  Archive, as on the Mac and the iPhone. Web files: `features/projects/ProjectSettings.tsx`,
  `features/projects/MascotPicker.tsx`; the Coordinator page stops sending an empty avatar.
- **Always Allow removed (H10, D2).** A step's page keeps Deny, Approve and Ask Why; Always Allow, Allow This Host
  and `RuleSheet.tsx` go, with `rulePattern` in `inbox/words.ts`. Saved rules stay listed and deletable in Settings >
  Agents Ask Before.
- **The desktop's broker (H12).** Copies the Apple apps' Server page (`App/SignIn.swift:177-222`) and Account's Use
  Another Broker (`Features/Settings/SettingsScreens.swift:309`):
  - The shell bundles one small local page, Server: a field (`https://`), the error line, Continue. Continue calls the
    Tauri command `use_broker(url)`, which checks `GET /v1/health` on it and stores the URL in `broker.json` in the
    app's config folder (`app_config_dir`), then loads the broker's own address in the main window.
  - The window runs the web build the broker serves, on the broker's origin. So the wasm core, the socket
    (`wss://` on that origin), the session cookie, passkeys and file routes work exactly as in a browser; nothing in
    `@app/client` changes. The desktop's look always matches the broker it talks to.
  - On start the shell reads `broker.json` and opens the broker, or the Server page when there is none or it does not
    answer (with the error). The window's menu has Use Another Broker, which forgets the file and shows Server.
  - The broker's pages get no Tauri commands: the capability stays on the local page. The desktop's CSP belongs to
    [security-hardening](../security-hardening/README.md).
  - `frontendDist` becomes the Server page alone (`desktop/src-tauri/server/`); the web build is no longer bundled.

```mermaid
flowchart LR
  start["Shell starts"] --> read{"broker.json?"}
  read -- "no, or no answer" --> server["Local Server page"]
  server -- "use_broker(url): GET /v1/health, write broker.json" --> load
  read -- yes --> load["Main window loads the broker's address"]
  load --> web["Web build from the broker: wasm core, wss socket, cookie, passkeys on one origin"]
  web -- "menu: Use Another Broker" --> server
```

## Changed in the build

- P1, 2026-12-11: New Thread sits before Details in the thread's menu, as `ThreadMore.swift` draws it (the design
  said after). Runs on is the web's `Popup` (as New Schedule's Runs on), not `Segmented`. The Overview's plus has no
  Files action until P3's Add File. The phone's Threads page carried the same plus until P4's phone Overview took
  it. The model capsule reads "Automatic" before a pick, as the Apple capsule does, and opens on the first agent.
  `@app/ui`'s `Composer` keeps the words when a send is refused, so the New thread page keeps what you wrote. To keep
  `App.tsx` and `ThreadScreen.tsx` shrinking, the phone routes moved to `app/phoneRoutes.tsx` (P4.1 names that file)
  and Details to `features/thread/Details.tsx`.
- P2, 2026-12-11: `useDesktop` lives in `features/desktops/`, not `hooks/`, which is at its 15 files. `stepUp()`
  already existed in `@app/client`; P2 adds `stepped(call)` (retry once after the passkey when the broker refuses with
  reason `passkey`) and `needsPasskey(e)`, which security-hardening can reuse, and `RequestError` carries the
  refusal's `reason`. The screen watches moved from `client.ts` to `packages/client/src/screens.ts`, one watch per
  key with the strongest mode winning; `watchScreen(run)` is `watchDesktop("run:<run>")`. The sheet's button reads
  "Continue with Passkey", not Face ID, since a browser cannot name the authenticator. The grid sits on the
  machine page through a slot the shell fills, so the machines feature does not import desktops. Right click is the
  picture's context menu when wide and More, Right Click on a phone. The desktop's page has no Full Screen button;
  the phone's Full Screen is an overlay with the bar on its side and no touch-mode switch. Control's title is the
  computer's name.
- P3, 2026-12-11: `FileRow`, the words and the upload store live in `components/files/` and `components/upload/`,
  not `features/files/` (`uploads.ts`, `words.ts`), since the chat and the feed use them and a feature never imports
  another. The viewer opens from anywhere through `lib/fileOpen.ts`, drawn by `app/Hosts.tsx`. The folder you are in
  is the tab's own state, not an address. Search opens in place in the Files tab, not as a separate page; Rename is a
  sheet (`RenameSheet.tsx`). A PDF shows in an `<embed>` of the downloaded bytes, not a frame. On a phone Add File
  sat in the Files header until P4's phone Overview took it as its plus. `SwipeDelete` gained an `action` (Restore),
  and `Composer` gained `plus`, `tray` and `ready` (Send with only files). Send with a failed upload in the tray is refused
  at once and keeps the words, where the iPhone would wait. The tray has no Download; the viewer's More has it.
  Search with the project token backspaced sends `files.search` with no project, but the broker answers only from its
  own projects, so projects on computers find nothing (`gaps.md`, Search across every project).
- P4, 2026-12-11: the tab bar's paths live in `lib/router.ts` (`tabPaths`), which already kept them for the tab
  motion. `Overview.tsx` moved from `app/mac/` to `app/`, since both widths draw it; on a phone its tabs sit under the
  nav row, and a tab of the Overview draws no bar of its own at any width (`Tbar`), so the Threads page's Close and the
  Threads/Schedules control (`components/chrome/PhoneTabs.tsx`) went. Projects' search finds projects by name and
  threads by title or goal; messages and files, which the iPhone's search also lists, wait for P5's palette (the
  same hits), and Files' search stays in place in the Files tab (P3), so the Projects field has no project token. The
  `search` feature folded into `features/projects/ProjectSearch.tsx`. On a wide window `/library` still opens the
  every-project Library in the main column until P5 moves it with the palette; on a phone it opens Projects. The
  phone's `/p/<id>/files`, `/artifacts`, `/artifacts/files`, `/artifacts/assets` and `/library` open the Overview's
  Files tab, as on the wide window. The routing rows of T.18 are in `phoneRoutes.test.tsx`, not `routes.test.tsx`.
- P5, 2026-12-11: the tile's CSS is `app/styles/interaction/pip.css`, it is drawn by `app/Hosts.tsx`, it hides on its
  thread's Control page as well as its page, and its e2e is `tests/threads/pip.spec.ts`. Text size is `zoom` on the
  root as designed, but spike S2 found a menu placed at the pointer lands at the pointer times the zoom, so the glass
  menu, the dock and the tile's drag divide by `rootZoom()`. The palette's hits are `components/search/hits.ts` and
  `useSearchHits.ts`, not `app/mac/paletteHits.ts`, since Projects' phone search lists the same messages and files; an
  empty palette still lists the newest threads and projects. A message hit opens its project's chat, not scrolled to
  the message (`gaps.md`, Search). On a wide window `/library` opens the last project's Overview on Files. Project
  Settings opens through `lib/projectSettings.ts`, drawn by `app/Hosts.tsx`; its thread row is Threads See, as
  `ProjectSettings.swift` has it, not "Messages from threads"; Save sits in the sheet's foot; the phone chat bar's
  Coordinator button became a gear that opens it, and the Coordinator page is a row in it. The desktop checks a
  broker with `ureq` (`GET /v1/health`), drops `client-core` and `core_version`, serves the Server page from
  `desktop/src-tauri/server` (`frontendDist`), asks `start` when it loads, and puts Use Another Broker in a Broker
  menu after the default ones; CI runs `cargo test -p desktop` in place of the wasm build. Spike S1 and T.26 are
  parked: no Windows or Ubuntu machine in the build.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | The phone web's tab bar (H9) | Copy the iPhone's four tabs; keep Library and Search | Copy the iPhone | 70%: the design system names one tab bar | Copy the iPhone: Projects, Inbox, Schedules, Machines; Library and Search move where the iPhone has them; Machines, Agents and Credentials leave the Settings list at phone width | The owner, 2026-12-10 |
| D2 | Always Allow on the web (H10) | Remove, as on Apple; bring it to Apple too | Remove | 65%: the product says allow by default with a short list | Remove from the web; saved rules stay listable and deletable (`rule.list`, `rule.delete`) where the apps show them | The owner, 2026-12-10 |
| D3 | Usage in Settings (H11) | Keep on the web and add to Apple; move it to Machines | Decide with [usage](../usage/README.md) | 50%: that project redesigns the page | General, Usage and Advanced are decided with the usage project; left as is here | The owner, 2026-12-10 |
| D4 | The desktop's broker picker (H12) | In scope; leave paused | In scope | 70%: the desktop reaches no broker today | In scope: the shell lets the person choose the broker URL; the CSP belongs to security-hardening | The owner, 2026-12-10 |

## Out of scope

- The web-navigation project's own rows (VS Code on a worker, assets, worker facts, connections).
- Settings' General, Usage and Advanced (D3, the usage project).
- The desktop's CSP and any IPC for the broker's pages ([security-hardening](../security-hardening/README.md)).
- A Mac layout for Machines and the Screen list: the Mac has none yet, so the web uses the iPhone's pages.
- Picture in picture outside the browser tab, and keyboard and drag extras the Mac does not have built.
- Signing the desktop installers.
