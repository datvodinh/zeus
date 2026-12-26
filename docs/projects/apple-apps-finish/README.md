# Finish the Apple apps

> Status, 2026-12-14: Built (not released); ready to finish once the Xcode runs are in. P1 to P7 and Finish F.1 and F.2 are done: the `AppRules` target and
> `swift test`, the iPad on the Mac's desk, the Mac's gaps, keyboard and drag, live workers, Connections and Hardware,
> VoiceOver (all 109 findings; the New Project sheet's 4 were fixed in `fe48b23c`), and the Mac's pictures in
> light with Add a Machine and the menu bar window. Since 2026-12-14 GitHub's `xcode-27` runners build the apps and
> run the unit tests and the iPhone UI tests a change touches, and the Mac's pictures run by dispatch (taken for
> 1.18.0's desk and again on 2026-12-21). The iPad's UI tests ran on 2026-12-24, on the pages of
> [new-look](../finished/new-look/README.md); the Mac's (`gaps.md`, Tests on the Mac) have not, and spike S3 found no Xcode
> Cloud run of them, so M.1 to M.3 are manual checks ([Left open](#left-open)). F.3 (moving to `finished/`) waits for
> those.
> The pages and the tests named here were drawn and written anew in [new-look](../finished/new-look/README.md) (2026-12-24); what
> they do stayed, and what no run has checked is in `gaps.md` under the new names.
> Scope: `apps/apple`, `e2e/apple`, `.github/workflows/apple.yml`; no contract change; no migration.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state and the gates |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/index.html](prototype/index.html) | The screens with no approved board, waiting for the owner |

## Why

The iPhone is the most finished app. The Mac and the iPad were built from it and still differ from their designs in
ways [gaps.md](../../engineering/gaps.md#the-mac-app-mac-spec-v11-designed-2026-11-28) lists, and the iPad's layout is
its own. Accessibility is unchecked and the Apple project has no unit tests. This project closes the Apple apps' own
rows.

## Findings

Checked at `35f28ca9`. No commit after the audit (`4c9148ea`) touched `apps/apple` or `e2e/apple`
(`git log 4c9148ea..HEAD -- apps/apple e2e/apple` is empty), so the line numbers hold; three findings are corrected
below the table.

| # | Finding | Evidence at `35f28ca9` | Effect |
| --- | --- | --- | --- |
| H1 | The iPad sidebar is New Project, Search, Inbox, Machines, Agents, Credentials, then the projects as icon rows under a Projects header; no Schedules row. A project is one page with a Chat, Threads, Schedules, Library segmented control, not the chat with the Overview pane | `apps/apple/App/Sources/App/Root.swift:226-304` (`SplitRoot`, `Sidebar`), `:347-366` (`ProjectRow`); `App/ProjectTabs.swift:5-58`, applied in `ChatScreen.swift:105`, `ThreadsScreen.swift:57`, `SchedulesScreen.swift:95`, `LibraryScreens.swift:325` | The iPad is a third layout to keep; `03_layout_and_elements.md` documents it as it is |
| H2 | Keyboard: Command N is New Project and Command Shift N a new message; no Command F, no number keys to answer, no Up to edit, no file drag in or out | `App/App.swift:116-139`; no `onDrop`, `dropDestination` or `draggable` anywhere in `App/Sources` | The Mac spec's keyboard is half built |
| H3 | The thread's ··· menu has no Open in New Window; Escape closes the pane even while the live frame is open | `Features/Thread/ThreadMore.swift:19-59`; `App/Mac/MacRoot.swift:87`; the frame is a `@State` of the thread page (`Features/Thread/ThreadScreen.swift:17,65`), out of the window's reach | |
| H4 | A message found by search opens its project's chat at the end, not at the message | `App/Mac/MacPaletteHits.swift:54` (`opens: .project`), `App/Mac/MacPalette.swift:141` | |
| H5 | The Mac's Settings window has no General or Advanced | `Features/Settings/SettingsScreens.swift:186-202` (`#if os(iOS)`) | Time zone, Model for New Threads and the Advanced rows are out of reach on the Mac |
| H6 | The Mac's pictures are taken in dark only; the menu bar, the Dock badge and Add a Machine are in no picture | `e2e/apple/mac_pictures.py:458` runs four boards (first run, chat, schedules, git); the app is opened without `E2E_APPEARANCE`, so `App/App.swift:101` picks dark; the script may not open menus (`mac_pictures.py:6`, `ALLOWED` at `:34`) | Light mode and three surfaces are unreviewed |
| H7 | SwiftLint's `accessibility_label_for_image` and `accessibility_trait_for_button` are left out of the opt-in rules, with 109 findings recorded | `apps/apple/.swiftlint.yml:53-54` (the count is the file's own; not recounted here, since this Mac has no Xcode for SwiftLint's SourceKit) | VoiceOver labels unchecked |
| H8 | No unit test target anywhere: the Shared package has no test target, and the project has only the two UI test targets | `apps/apple/Shared/Package.swift:16-26`; `apps/apple/Project.swift:148-167` | A rule like `Nav.barHidden` (`App/Nav.swift:293`) cannot get a property test |
| H9 | The sign-in screens were type-checked from a scratch build only: never built with Xcode, and `AgentSignInTests` never run in `e2e/apple`. `Client.workers` is read once when a page opens | gaps.md, The Apple apps (contract 17); `Shared/Sources/ClientKit/ClientAgents.swift:20-25`; `.task { loadWorkers() }` in `Features/SignIn/AgentRow.swift:45`, `SignedInOn.swift:36`, `Harnesses.swift:57`, `Features/Machines/MachineSignIns.swift:33` | A sign-in made on a worker shows only after the page is opened again. The broker already sends it: `computer.updated` on `fleet` (`broker/internal/gateway/signins.go:37`) |
| H10 | Connections can be read but not added or edited: Add a Credential offers Environment Variable, SSH Key and Login only, and Edit saves the scope only. A machine's page shows its sign-ins but not processor, memory or disk | `Features/Credentials/CredentialScreens.swift:353-372` (types), `:258-270` (save); `ConnectionSections.swift:7-20`; the web's `Hardware` in `apps/pwa/app/src/features/machines/MachineAbout.tsx:82-110` | The Apple apps lag the web on two pages |
| H11 | `mise run //apps/apple:test` runs `tuist test`, every scheme, and the `AppMac` scheme tests `MacUITests`, which must never run on the self-hosted Mac | `apps/apple/mise.toml:23-24`; `Project.swift:176-181` | A task that would take the owner's mouse and keyboard |
| H12 | `apple.yml` runs only `WideTests` and `LiveScreenTests` on the iPad and ignores `only` there | `.github/workflows/apple.yml:225` (the iPad step sets its own `only`) | New iPad test classes cannot be dispatched |
| H13 | `e2e/apple/Tests` holds 15 source files and `App/Sources/App/Mac` holds 15: both at the folder limit | `ls`; [structure.md](../../engineering/structure.md) | New tests and new desk views go in new folders |

Corrected against the audit:

- D3's basis said the Shared package "already has `ClientKitTests`". It has no test target at all (H8). The owner's
  answer stands; this project adds the package's first test targets.
- Touch control on the iPhone and the Mac's right-click menu, which the audit said to remove from gaps.md, are
  already gone from it at `35f28ca9` (`docs-match-code`). Nothing is owed there.
- The audit's H10 (no place lists archived projects) belongs to
  [contract-leftovers](../finished/contract-leftovers/README.md) H3 and is dropped here. Its H11 and H12 are H10 and H11 above;
  H12 and H13 are new.
- Whether `ProjectTabs` draws its segmented control on the Mac too (its condition is `Theme.mac || !nav.compact`,
  `ProjectTabs.swift:33`) is a guess not checked in a picture; removing it settles it either way.

## What stays

- The iPhone app and its four tabs. An iPad in a compact width (Slide Over, a narrow split) keeps the iPhone's layout,
  as it does today (`Root.swift:57-65`).
- The Mac window as built: split view, toolbar, the pane as the inspector, the palette, the live screen's windows,
  the menu bar extra.
- No wire change and no broker change: every behavior here reads what the broker already sends.
- TestFlight only on the owner's word (`mise run testflight`); the rule that no run on the self-hosted Mac takes its screen; `MacUITests` on Xcode Cloud
  only.

## Design

### The iPad takes the Mac's layout (H1, D1)

Copies the approved Mac window board (`mac-spec.md` v1.1, The window and Sidebar). No prototype.

- An iPad in a regular width draws the Mac's window: the sidebar, the main column and the pane. `MacRoot`,
  `MacPane`, `MacSidebar`, `MacMachines`, `MacPalette` and `MacColumn` become one desk layout built for both, in a new
  folder `App/Sources/App/Desk/` (H13). What only the Mac has stays behind `#if os(macOS)`: the Settings scene, the
  screen and diff windows, `MacSidebarPin`, the menu bar and the Dock.
- `Nav.desk` becomes a variable: true on the Mac and on an iPad in a regular width. `SignedIn` sets it with
  `compact`.
- The sidebar is the Mac's: New Project, the search capsule, Inbox (with its count), Schedules and Machines, then the
  projects as the Mochi chat list (`ProjectRowView` at the sidebar's sizes, with the hold menu for Pin, Mute,
  Archive), and the account row at the bottom. On the iPad the account row's Settings opens the Account sheet, as
  the iPhone's avatar does.
- A project opens to its chat, with the Overview (Threads, Files, Schedules) in the pane beside it, and a thread, a
  folder or a pull request pushed in the pane over the Overview. Under 1100 points wide with the pane open, the
  sidebar hides behind its button, as on the Mac. An 11-inch iPad in portrait is under that width, so it shows the
  chat and the pane.
- Search is the palette over the window. Rows take a tap; arrows, Return and Escape work from a hardware keyboard.
- The live screen on the iPad keeps the iPhone's Full Screen cover and the floating picture in picture (`PipScreen`),
  since it has no second window.
- Removed: `SplitRoot`, `Sidebar`, `ProjectRow`, `ProjectIcon`, `ProjectTabs` and `ProjectPage`. The Go menu's
  Command 1 to 4 become Chat, Threads, Files and Schedules: the chat and the Overview's three tabs, which is what
  Threads and Library already opened on the Mac (`Nav.swift:144-151`).

Changed in the build (P2, 2026-12-11):

- The rules are in `AppRules` (`Desk.swift`), tested with `swift test`: `AppLayout.of` picks the layout (the Mac
  always the desk, an iPhone always the phone, an iPad the desk only in a regular width), `Desk` says which project's
  chat fills the main column, when the pane shows and when the sidebar hides (pane open, under 1100), and `GoPage` is
  the Go menu (Command 1 to 4, Chat and the Overview's three tabs; `nav.go`). `SignedIn` draws by `AppLayout` and
  tells `Nav` with `lay`.
- Not in the design: an iPad that changes width (Slide Over, a split) carries its Projects stack across. `DeskPane`
  reads an iPhone stack as the desk's chat and pane and writes it back, keeping the page on top; two property tests
  (phone to desk to phone keeps the top page and the bar, desk to phone to desk is the same desk).
- `Nav.compact` is a constant `true`: both layouts move the stacks, and `section` and `path` (the old iPad split's)
  are gone. The screens' branches for a false `compact` (the old wide inspector, the Machines list beside a detail)
  are unreached now and are left for when those screens next change; some were in files P5 changed at the same time.
- The Mac files moved to `App/Desk` renamed `Desk*` (`DeskRoot`, `DeskPaneColumn`, `DeskSidebar`, `DeskMachines`,
  `DeskPalette`, `DeskColumn`, `deskPage`); `MacSidebarPin` and the Mac's scenes stay in `App/Mac`. The window's
  Mac-only modifiers (no title, no toolbar band, Escape, Settings and picture in picture windows) are one `MacWindow`
  modifier, and the account row sets `nav.account`, which the Mac turns into its Settings window and the iPad into
  the Account sheet.
- `ChatBar` picks its desk items by `nav.desk`, not `#if os(macOS)`, so the iPad gets the pane's plus and the
  thread's ··· in the chat's toolbar. On the iPad's desk picture in picture closes the thread in the pane
  (`nav.back()`), so the floating screen shows over the app. The Overview takes the asked tab each time
  `nav.overviewAsks` moves, so Command 3 and 4 switch an Overview already open in the pane (on the Mac too).
- The palette's Escape also works from a keyboard on the iPad (`onKeyPress`); Escape closing the pane stays with P3.
- `DeskTests` joins `WideTests` and `LiveScreenTests` as the iPad's default classes in `apple.yml`. `WideTests` opens
  the thread in the pane in landscape; `LiveScreenTests` runs the iPhone's path on the iPad (strip, Full Screen,
  picture in picture) and keeps the Mac's early return.
- Checked without Xcode: the App type-checks for macOS and for Mac Catalyst (`-target arm64-apple-ios26.0-macabi`
  with the macOS SDK's iOSSupport), which compiles the `#if os(iOS)` code: 0 errors in both. The Catalyst check
  leaves out ActivityKit (`GlanceWriter`, unavailable in Catalyst). The UI tests are not compiled here (no XCTest in
  the Command Line Tools).

### Keyboard and drag (H2, D2)

Command N stays New Project and Command Shift N a new message (D2). The rest copies the Mac spec's keyboard; the
screens it adds have no board and are drawn in the prototype.

- **Command F, find in chat.** In a chat or a thread it opens a find bar at the top of that column: a field, "3 of
  12", previous and next, Done. Matches are found in the messages the chat has loaded, case ignored, newest last.
  Return or Command G goes to the next match, Shift Return or Command Shift G to the previous one; the current match
  is scrolled to the middle and its bubble shows the found-message fill (below). Escape or Done closes the bar and
  leaves the chat where it is. On an iPad with a keyboard it is the same. Prototype: "Find in chat".
- **Number keys answer.** While an open question shows in the chat, the thread or the Inbox item, and the keyboard
  focus is not in a text field, keys 1 to 9 pick that option, as a tap does. On the Mac and on an iPad with a
  keyboard each option shows its number at the trailing edge in the tertiary text color. Prototype: "Answer with a
  number".
- **Up edits.** In an empty composer, Up puts your last message of that chat or thread in the box as the Edit card,
  as Edit in the message menu does (contract 19). Escape drops it.
- **Files in.** Dropping files on a chat or a thread adds them to the composer as attachments, as the plus's Files
  does (`Feed/Attach.swift`). While a drag is over it, the column shows a dashed outline and "Drop to attach".
  Prototype: "Drop files on the chat".
- **Files out.** An attachment in the feed and a file row in Files drag out to Finder or another app as the file
  itself (a `Transferable` file representation that downloads it when dropped).

Changed in the build (P4, 2026-12-12):

- The rules are in `AppRules`, tested with `swift test`: `Finder` (the matches, case ignored, oldest first; it starts
  on the newest, next goes down and previous up, each wrapping; "3 of 12", and "No matches" for words found nowhere,
  which the prototype does not draw), `FindPlace` (which column Command F opens in), `AnswerKey` (which question and
  option a key picks, which numbers show), `ComposerKey` (when Up edits, and which message) and `FileDrop` (what a
  drop attaches, and its one toast). `FindTests` has a property test: for any feed and steps, the current match is a
  hit, the count names its place, and n steps there and back return to it.
- On the desk, with a thread in the pane beside the chat, Command F opens in the column you last typed in, else the
  chat. A new message under an open bar keeps the current match; a match that goes moves to the newest. Matches are
  read from the words as shown (Markdown dropped), so a link's address never matches.
- The current match is filled behind its whole row, as the prototype's "A found message"; the prototype's marks on
  the matched words inside the text are not drawn. The fill is held while the match is current; the found message
  from search (P3) fades. They are two modifiers (`FoundFill`, P3's `FoundMark`) drawing the same fill.
- The number keys answer the newest open question on screen (when a chat shows several), and only that panel shows
  its numbers. The Mac reads the keys with an event monitor (a menu key without a modifier would take the digit from a
  text field); the iPad with hidden key commands on that panel, which UIKit gives a focused text field after its own
  typing. The menu bar's panel takes no keys. Numbers show on an iPad only while a hardware keyboard is connected.
- A thread takes no file drop: `thread.send` has no attachments, so a file could not go with a thread's message (no
  wire change in this project). The drop is on the chat, as on the web. Dropped folders are refused with a toast.
- Files out: a sent attachment, a file chip and a row in Files drag out on the desk (the Mac and the iPad); the
  iPhone keeps its long press for the menus.
- Command F, G and Shift G are in the Edit menu before the system's Find, so Command F finds in the chat even with the
  focus in the composer.
- Spike S2 was not run here (plan.md): the keyboard tests are in `e2e/apple/Tests/Keyboard`, which `AppUITests` and
  `MacUITests` both compile, so if the iPad simulator cannot send modified keys they run on the Mac on Xcode Cloud
  unchanged. The drag test is `MacDragTests`, not the plan's `MacKeyboardTests`, which P3 uses for its Escape test.

### The live screen (H3)

Copies the Mac board (mac-spec, The live screen). No prototype.

- The thread's ··· menu gets Open in New Window while its screen is live, first in the top section. It opens the
  screen's window (`MacScenes.screen`), as Full Screen on the frame does. Mac only.
- Whether the live frame is open moves from the thread page's state into `Nav` (`nav.frame`, the thread's id). Escape
  closes the frame first, the pane on the next press.

### Search opens a message at the message (H4)

- A message hit opens its project's chat and asks it to show that message (`nav.reveal`, the message id). The feed
  scrolls it to the middle and its bubble shows the found-message fill, white at 13% as a selected sidebar row,
  fading out over 1.5 seconds. The same fill marks the current match of Command F. Prototype: "A found message".

### General and Advanced on the Mac (H5)

- The Mac's Settings window gets the iPhone's last group: General and Advanced, each pushed inside the window as on
  the iPhone. The Mac Settings board has no such rows, so it is drawn in the prototype ("Mac Settings").

Changed in the build (P3, 2026-12-12):

- The rules are in `AppRules`, tested with `swift test`: `EscapeStep` (the palette, then the live frame, then the
  pane, then nothing; a frame counts only while its thread is the page on top of a shown pane) and `FoundMessage` (a
  chat waits until it is the message's own and loaded, then shows the message, or drops it when it is gone).
- Escape also closes the palette first, through the same rule. On the iPad it is a hidden key command
  (`keyboardShortcut(.escape)`), off while it would close nothing so the key still reaches the focus; whether UIKit
  gives it to a focused text field first (P4's Escape drops an Edit in the composer) is unchecked without Xcode.
- `nav.frame` is cleared when the pane closes and when a thread page leaves with its frame open. `nav.reveal` sets
  `nav.found` (project and message); opening another project's chat drops it. Only the desk's palette lists messages:
  the iPhone's search has none, as before.
- The fill is behind the whole row, held 0.4 s while the scroll lands, then fading over 1.5 s (`FoundMark`); P4's
  `FoundFill` draws the same fill for Command F's current match, held.
- Open in New Window shows while the thread's screen is live (`screen.live`), with Pause in the menu's top section,
  which now also shows for it alone.
- The picture run may not open menus or press Command comma, so a DEBUG launch setting, `E2E_SETTINGS=1`, opens the
  Settings window at launch; `mac_pictures_settings.py` takes `Msettings` and `Msettings-appearance` (the window is tabs since 2026-12-20), and the search
  board presses a message hit and takes `Mfound`.
- The cleanup P2 left: `Nav.compact` is gone with every branch for its false value. Removed: the chat's and the
  thread's wide inspectors (`WideInspector`) and the thread's wide toolbar; the list beside a detail in Agents,
  Schedules, Credentials and Machines; the wide Inbox item and approval layouts; ThreadsScreen's filter; the wide
  thread skeleton; `AddAgentSheet`, which only the wide Agents page opened; and the feed's rows only the wide layout
  drew (`ToolGroup`, `ToolRow`, `OutputPeek`, `DoneLine`). What shows is unchanged.

### The Mac's pictures (H6)

- Light mode: `mac_pictures.py` runs every board twice, dark then light (`E2E_APPEARANCE=light`), and names the
  second set `M<board>-light.png`.
- Add a Machine: a new board opens Machines and presses the plus (a ref click, as New Project's) and captures the
  sheet.
- The menu bar extra: the script may not open menus or click the status item. A DEBUG launch setting
  (`E2E_MENU_BAR_WINDOW=1`) also opens the extra's content (`MacMenuBar`) in a plain window of the app's own, which
  the script captures as `Mmenubar.png`.
- The menu bar icon and the Dock badge are drawn by the system outside the app's windows, so no picture here can
  take them. They are taken by `MacShotsTests` on Xcode Cloud if its workflow runs the Mac tests (spike S3), and
  otherwise checked by a person on the owner's Mac, recorded in the test checklist.

Changed in the build (P7, 2026-12-12):

- What a test launch asks for is a rule in `AppRules`, tested with `swift test`: `TestLaunch.look` (the look
  `E2E_APPEARANCE` names, "keep" leaves the last choice, anything else dark) and `TestLaunch.windows` (the windows
  opened at launch: `E2E_SETTINGS` and `E2E_MENU_BAR_WINDOW`, each with "1", Settings first). `TestHooks` and the
  Mac window read it.
- The light pass names each picture `M<board>-light.png` (and a sheet `M<board>-light-2.png`); dark keeps the plain
  names, so the earlier reviews still compare. The accessibility trees carry the look in their names. A run takes
  about twice as long.
- The menu bar window is a Debug-only `Window` scene holding `MacMenuBar`, suppressed at launch and opened by the flag.
  It has the system's window ground, not the menu bar panel's material, so its edge differs from the real panel.
  Two pictures: `Mmenubar-quiet` (Nothing needs you) and `Mmenubar` after a question and a thread start.
- Add a Machine is its own board (`Maddmachine`, the sheet as `Maddmachine-2`), taken once the sheet's command shows.
- Light-mode fixes, found by reading the tokens against the views (the pictures will show whether more are owed):
  the screen window (`MacScreenWindow`) stays dark in both modes, as Full Screen does (design system, Always dark),
  while its title bar follows the app; the picture in picture tile's close and full size glyphs, which sit on the
  picture, use the on-picture ink instead of `Theme.text`, which turns near-black in light; a screen tag
  (`ScreenTag`) keeps its dark material under its scrim; Back to Live in a step's look uses `Theme.glass`, so it has
  an edge in light. Dark is unchanged by all four.
- Spike S3 was read from GitHub, not App Store Connect (plan.md, Spikes): Xcode Cloud reports only `App | TestFlight`,
  so the fallback holds. M.1 to M.3 are manual checks until the owner adds a Test action for `AppMac`.

### VoiceOver labels (H7)

- The two rules join `opt_in_rules` in `.swiftlint.yml`, and every finding is fixed by hand: an image that carries
  meaning gets a spoken label in plain words; a decorative one is hidden; a tappable view becomes a `Button`, or says
  it is one. No finding is silenced except on its own line with the reason.
- An end-to-end test runs XCUITest's accessibility audit on the main screens (iPhone and iPad).

Changed in the build (P6, 2026-12-12):

- SwiftLint runs on a Mac with only the Command Line Tools: they ship SourceKit, and `lint.sh` points SwiftLint at it
  with `TOOLCHAIN_DIR`. So the rules were run, not searched for by hand: the same 109 findings the file recorded
  (97 images, 12 tap gestures). The first full run also found 16 findings of other rules and one `swift format`
  indent in code from P1 to P5 and earlier (`Self` in static references, `isEmpty` in `FmtTests`, one
  `scaledToFit`), fixed with it.
- 105 are fixed: 65 glyphs hidden, 33 spoken labels, 8 traits, a few `accessibilityElement` groupings; nothing drawn
  moved. A glyph beside its word is hidden, so the word is said once (chevrons, a check beside "Signed in", a file's
  icon beside its name); a glyph that stands alone says its word: a thread chip's state, a schedule's Paused or
  Scheduled, a desktop's Locked or Off (`AppRules.Spoken`, `SpokenTests`), a file's Read only, Conflict copy and Not
  downloaded, a failed step's Failed. Close, Try Again and More on the round buttons; a screen picture is "Screen";
  a picture of a file says the file's name. A selection check is hidden and its row gets `isSelected`. The toggle
  (`BoardSwitch`) says it is a toggle button with On or Off.
- Seven are silenced on their own line with the reason: five images made in a helper that returns `Image` (labelled
  or hidden where they are drawn) and two views that are buttons only while failed (the bubble adds `.isButton`
  then, and the tray's failed overlay is a button).
- Not fixed: the 4 findings in the New Project sheet (`CoordinatorRow` 49, `RepoRow` 23, `NameWell` 12, `MochiRow`
  27), left to project-host-resilience, which is changing the sheet now. Each is one line: hide the chevron, hide the
  selection check (the row already says `isSelected`), hide each Mochi bust (the row is one adjustable element), and
  silence the name well's tap on its own line (it only focuses its field). Until then `mise run //apps/apple:lint`
  fails on them.
- `AccessibilityTests` (`e2e/apple/Tests/Access`) runs the audit for missing descriptions and wrong traits, the
  plan's "no unlabeled element"; contrast, hit regions and text size are other audits, left for later. It ignores
  the 1-point region markers DEBUG builds add for the tests (`region` in `Theme.swift`). It is iOS only and unrun:
  this Mac has no XCTest.

### Sign-ins and workers (H9)

- The sign-in screens are built with Xcode (`build_only`) and `AgentSignInTests` runs on the iPhone; tests are added
  for the machine page's Signed in group and Open Sign In on a thread waiting for a sign-in.
- `Client.workers` follows the `fleet` stream: while it is watched, each `computer.updated` reads `machine.list` again
  (at most once a second), so a sign-in made on a worker shows on an open page.

### Connections and a machine's hardware (H10)

Neither has an approved Apple board; both are drawn in the prototype.

- **Add and Edit Connection** on the iPhone, the iPad and the Mac: the connection as the web and the
  [connectors](../connectors/README.md) project define it today: a name, What it is for, values as rows of variable
  and value, and Where it is used (hosts) or Agents see the values. Edit changes the description, the rows and the
  hosts; a value left empty keeps the stored one. When connectors P3 makes the connection the only kind, Add a
  Credential's type step goes and this sheet is the whole flow; whichever lands second follows the other.
  Prototype: "Add Connection" and "Edit Connection".
- **Hardware** on a machine's page, after its sign-ins: Processor (with the cores), Graphics, then Processor Load,
  Memory and Disk as meters while the machine is online, as plain values when it is not; the group is absent for a
  daemon too old to say. The same group as the web's (`MachineAbout.tsx:82-110`). Prototype: "Machine hardware".

Changed in the build (P5, 2026-12-11):

- `Client.watchingWorkers()` takes the place of each page's one `loadWorkers`: it reads `machine.list`, keeps `fleet`
  subscribed, and reads again on every `computer.*` event, not only `computer.updated`, since a machine that goes
  offline changes its Hardware group. `AppRules.Pace` spaces the reads: at most one a second, and a change that
  arrives after a read started gets a read of its own once the second is up, so none is lost (a property test). The
  Hardware group also asks every 15 seconds, as the web's does: the broker sends no event for a load reading.
- Connection is the first type in Add a Credential and the one picked at first, as on the web; Continue opens Add
  Connection, which saves with Add. A connection gets no Who Can Use It step (the prototype has none): it starts
  usable by every computer and agent for an hour's lease, changed on its page. Edit Connection keeps the scope.
- Edit Connection also has the "Agents see the values" switch, which the prototype's Edit leaves out: without it a
  plain connection could never get hosts. The hosts are typed in one field, split on spaces and commas, as on the web.
- Sizes drop a trailing ".0" ("1 TB", "8 GB"), as the prototype writes them; the web writes "1.0 TB".
- Found and fixed: a connection's Who Can Use It sheet sent no hosts, so the broker refused any scope change of a
  connection bound to hosts. It now sends the hosts and the switch as stored; `ConnectionTests` changes a lease
  length after the edit. The request is built in the App target, out of `swift test`'s reach, so this fix has an
  end-to-end test and no property test.
- The form rules (`ConnectionForm`: variable names, hosts, when Add is on, what is sent) and the Hardware rows and
  sizes are in `AppRules`, tested with `swift test`. iOS-only lines (`textInputAutocapitalization`, `keyboardType`)
  are not type-checked on a machine without Xcode.

### Unit tests and the test task (H8, H11, H12, D3)

- A new Shared target, `AppRules`, Foundation only (no `CoreFFI`): `Fmt` moves into it from `ClientKit` (ClientKit
  re-exports it, so no call site changes), and the navigation rules move out of `Nav`: `Route`, `PhoneTab`,
  `ChangeTarget`'s value, `OverviewTab`, and a `Stacks` value holding the four tab stacks with push, select, back,
  `replaceTop`, `returnToChat` and `barHidden`. `Nav` keeps its observable state and delegates to `Stacks`.
- A test target `AppRulesTests` beside it, run with `swift test` in `apps/apple/Shared`, with a property test for
  `barHidden`: for any sequence of navigation steps on any tab, the bar is hidden exactly while a page that owns the
  screen is in that tab's stack, it shows again on the step that pops the last such page (not later), and the answer
  depends on the stack alone, never on how it was reached. The property-tests page moves the row from "Fixes with no
  property test yet" to its tests.
- `mise run //apps/apple:test` becomes the Shared package's `swift test`. Nothing in it starts an app or a UI test.
- `apple.yml` gains a `unit` input that runs that task, and the iPad step honors `only`.

Changed in the build (P1, 2026-12-11):

- Spike S1 was disproved: SwiftPM refuses the package while `CoreFFI.xcframework` is missing, and building it needs
  Xcode. So `Package.swift` keeps `CoreFFIBinary`, `CoreFFI`, `ClientKit` and the `Shared` product only when the
  xcframework is there; every build of the app makes it first (`core`, `ci_post_clone.sh`, the workflows), and
  `swift test` needs nothing but the Command Line Tools.
- The tests use Swift Testing: the Command Line Tools have no XCTest. Their Swift Testing is outside the default search
  paths, so the test task adds `-F` and two `-rpath`s when `xcode-select -p` is the Command Line Tools.
- `Stacks` holds the tab and the four stacks; its moves are `select(tab, path)`, `push`, `back`, `returnTo` (which
  `returnToChat` and `returnToThread` both use), `replaceTop` and `barHidden`. `Nav` keeps its four stored stacks, which
  the views bind to, and writes through `Stacks` only what changed; `current`, `top` and `barHidden` read the one
  stack they need, so a view watching one stack is not redrawn when another moves. `select`'s sheets, search and the
  desk stay in `Nav`.
- `ChangeTarget` moved whole; `PhoneTab` is `CaseIterable`. `lint.sh` and `.swiftlint.yml` cover `Shared/Tests`.
- With `only` set, the iPad step runs those classes in place of `WideTests` and `LiveScreenTests` (and in place of the
  screenshot classes with `shots`), as the iPhone step does.

## Left open

What this project built and could not run here, and what it found outside its scope (2026-12-12). Each is in
[gaps.md](../../engineering/gaps.md) where it is a gap (The Mac app: Tests on the Mac, Keys on an iPad).

- Every run that needs Xcode, a simulator or a dispatch: T.4 to T.12, T.14 to T.19 and T.21 to T.29 on the Mac
  runner (`gh workflow run apple.yml --ref main -f ...`, each command in the test checklist), with T.12 and T.29 also
  by `e2e/apple/mac-pictures.sh` on a Mac with Xcode. Spike S2 is answered by the first `KeyboardTests` run.
- On Xcode Cloud, or by hand while S3 stands: `MacKeyboardTests` (M.3), `MacDragTests` (M.2), `MacShotsTests`'s menu
  bar icon and Dock badge (M.1).
- P6.2: the New Project sheet's 4 SwiftLint findings (`CoordinatorRow`, `RepoRow`, `NameWell`, `MochiRow`), left to
  project-host-resilience; `mise run //apps/apple:lint` fails until they are fixed, and gaps.md's VoiceOver row closes
  with them and T.28.
- Found in P4: a thread's composer shows the project chat's tray and offers Send with files alone, but `thread.send`
  carries no files, so a file attached there is not sent with the thread's message; it stays in the tray for the
  chat. Fixed by hiding the tray in a thread, or by files on `thread.send` (a contract change).
- Asked in P3: whether the iPad's Escape key command reaches a focused text field first (P4's Escape drops an Edit in
  the composer). Unchecked without Xcode; `DeskTests.testEscapeOrder` and `KeyboardTests` answer it.
- D2: the Mac spec outside the repo still says Command N is a new thread; the design thread updates it (asked of the
  owner).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | The iPad (H1) | Make it the Mac's layout; document it as it is | Make it the Mac's layout | 60%: one wide layout is less to keep; the iPad's tabs work well on touch | The Mac's layout: the sidebar with Schedules (New Project, Search, Inbox, Schedules, Machines, then projects as the Mochi chat list, account and Settings); a project opens to its chat with the Overview pane beside it. ProjectTabs goes away on iPad | The owner, 2026-12-10 |
| D2 | Command N (H2) | New thread, as designed; New Project, as built | New Project, and update the spec | 55%: a new thread needs a project chosen first | As built: Command N is New Project, Command Shift N a new message; the Mac spec is updated | The owner, 2026-12-10 |
| D3 | Unit tests (H8) | A unit test target in the app; tests only in the `Shared` package | Tests in `Shared`, and move logic there | 65%: the package already builds alone (the original basis named a `ClientKitTests` that does not exist) | In the Shared package: move testable logic (`Nav.barHidden`, formatting, navigation rules) there and test with `swift test`; a property test for `Nav.barHidden` | The owner, 2026-12-10 |
| D4 | Scope | | | | Also in scope: the keyboard and drag, Open in New Window and Escape, search scrolled to a message, General and Advanced on the Mac, Mac pictures in light and of the menu bar, Dock and Add a Machine (a manual check where they cannot be taken), VoiceOver labels, the sign-in screens built and run, `Client.workers` live, Connections add and edit, a machine's hardware, `//apps/apple:test` that never runs `MacUITests` | The owner, 2026-12-10 |

No question is open. The prototype's seven screens are product shape and wait for the owner's approval (gate G.2).

## Out of scope

- What the web lacks ([web-catches-up](../finished/web-catches-up/README.md)).
- Question notification actions and the archived projects list
  ([contract-leftovers](../finished/contract-leftovers/README.md)).
- The Mac's live screen transport ([remote-desktop](../remote-desktop/README.md)).
- The connection's later shape (one kind, the env file, approval per thread): [connectors](../connectors/README.md).
- The Mac layouts of the sheets (gaps.md, The Mac app, Sheets) and releasing the Mac app (gaps.md, Release images and
  installers).
