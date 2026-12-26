# Finish the Apple apps: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-10.
- [x] G.2 Prototype `prototype/index.html` approved by the owner, screen by screen: Find in chat, Answer with a number,
      Drop files on the chat, A found message, Mac Settings, Add Connection and Edit Connection, Machine hardware. The
      iPad layout, Open in New Window and the Escape order copy the approved Mac board and need no prototype. 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered (D1 to D4 are). 2026-12-10.

## Spikes

- [x] S1 `swift test` in Shared without `CoreFFI.xcframework`. Result goes into plan.md, Spikes. 2026-12-11: disproved
      as written (SwiftPM refuses the package); the package leaves the core's targets out while the xcframework is
      missing, and Swift Testing runs from the Command Line Tools with three flags. plan.md, Spikes.
- [ ] S2 `typeKey` with modifiers and `performAccessibilityAudit` on the iPad simulator in `apple.yml`. Parked
      2026-12-12: needs Xcode and the simulator (only the Command Line Tools here) and a dispatch; the first
      `KeyboardTests` run answers it, and its fallback is built in (plan.md, Spikes).
- [x] S3 Xcode Cloud's workflow runs `MacUITests` and keeps their screenshots (read in App Store Connect). 2026-12-12:
      run from what Xcode Cloud reports to GitHub (only `App | TestFlight` on any commit), not in App Store Connect,
      which needs the owner's sign-in; treated as disproved and the fallback followed (M.1 to M.3 by hand, in
      gaps.md). The owner confirms it in App Store Connect (plan.md, Spikes).

## P1: unit tests and the test task

Pull request: none; committed on `main` (the owner's rule).

- [x] P1.1 `AppRules` target in `Shared/Package.swift`, Foundation only; `Fmt` moved in from `ClientKit`, re-exported
      by `ClientKit/Exports.swift`. Tests: T.1. 2026-12-11: `Format.swift` moved as `AppRules/Fmt.swift` unchanged;
      `AppRules` is also in the `Shared` product.
- [x] P1.2 `Route`, `PhoneTab`, `OverviewTab`, the value part of `ChangeTarget` and a `Stacks` value moved into
      `AppRules`; `Nav` delegates its stack rules and `barHidden` to it. Tests: T.2, T.3, T.5. 2026-12-11:
      `ChangeTarget` moved whole (it had no other part). `Nav` keeps its stored stacks, which the views bind to, and
      moves them through `Stacks` (README, Changed in the build). The App type-checks for macOS with the Command Line
      Tools (scratch `swiftc` build, 0 errors); the iOS build waits for Xcode (T.5, T.6).
- [x] P1.3 `AppRulesTests` test target: `FmtTests`, `StacksTests`, `BarHiddenPropertyTests` (a seeded generator, no
      new dependency). Tests: T.1 to T.3. 2026-12-11: Swift Testing (the Command Line Tools have no XCTest).
- [x] P1.4 `apps/apple/mise.toml`: `test` runs `swift test` in `Shared` (after `core` if S1 says so), never
      `tuist test`. Tests: T.4. 2026-12-11: no `core` step (S1); the Command Line Tools' Swift Testing flags are
      added when `xcode-select -p` points at them.
- [x] P1.5 `apple.yml`: a `unit` input that runs the task; the iPad step takes `only` when given. Tests: T.4, T.10.
      2026-12-11: `unit` is its own job, as `lint` is, and the build job skips. actionlint passes; the run on the
      Mac runner waits for a dispatch (T.4).
- [x] P1.6 Docs: property-tests.md, testing.md, ci.md, apple-runner.md, `apps/AGENTS.md`, `apps/apple/README.md`,
      gaps.md (Apple unit tests). Tests: T.6. 2026-12-11: and `lint.sh` and `.swiftlint.yml` cover `Shared/Tests`.

## P2: the iPad takes the Mac's layout

- [x] P2.1 `App/Sources/App/Desk/`: the window, pane, sidebar, Machines and palette shared by the Mac and the iPad;
      Mac-only parts behind `#if os(macOS)`. Tests: T.7, T.11. 2026-12-11: nine files moved from `App/Mac` as
      `Desk*`; the Mac-only modifiers in `MacWindow` and `SidebarPin`; the rules in `AppRules` (`AppLayout`, `Desk`,
      `DeskPane`, `GoPage`) with `DeskTests` and `DeskPaneTests` (two property tests). The App type-checks for macOS
      and for Mac Catalyst (the `#if os(iOS)` code), 0 errors; the Xcode build waits for T.11.
- [x] P2.2 `Nav.desk` true on the Mac and on an iPad in a regular width; `SignedIn` draws the desk on both.
      Tests: T.7, T.9. 2026-12-11: `SignedIn` draws by `AppLayout` and calls `nav.lay`, which carries the Projects
      stack across a width change; `compact` is a constant (README, Changed in the build (P2)).
- [x] P2.3 Removed: `SplitRoot`, `Sidebar`, `ProjectRow`, `ProjectIcon`, `ProjectTabs.swift` and its four uses; the
      Go menu's Command 1 to 4 are Chat, Threads, Files, Schedules. Tests: T.8. 2026-12-11: and `SidebarRow`,
      `AccountFooter`, `Nav.section` and `Nav.path`; the four uses set the plain title they set before; `nav.go`.
- [x] P2.4 The iPad account row opens the Account sheet; search opens the palette. Tests: T.8. 2026-12-11: the row
      sets `nav.account` on both (the Mac opens its Settings window); the palette's Escape also by `onKeyPress`.
- [x] P2.5 `e2e/apple/Tests/Desk/DeskTests.swift`; `WideTests` and `LiveScreenTests` rewritten. Tests: T.7 to T.10.
      2026-12-11: written; `DeskTests` is in the iPad's default classes. Not compiled here (no XCTest in the Command
      Line Tools); the runs are parked (T.7 to T.10).
- [x] P2.6 Docs: `03_layout_and_elements.md`, apps.md. Tests: T.6 rerun. 2026-12-11: and `apps/apple/README.md`,
      apple-runner.md; `mise run docs` passes; `structure` and `lint` fail only on other projects' files in the tree.

## P3: the Mac's gaps

- [x] P3.1 Open in New Window in `ThreadMore` while the screen is live (Mac). Tests: T.13. 2026-12-12: first in the
      menu's top section while `screen.live`, opening `MacScenes.screen`; `MacKeyboardTests` written (Xcode Cloud).
- [x] P3.2 The live frame's state moves into `Nav`; Escape closes the frame before the pane. Tests: T.13, T.15.
      2026-12-12: `nav.frame`; `EscapeStep` in `AppRules` (palette, frame, pane, nothing; `EscapeTests`); the Mac's
      exit command and the iPad's hidden key command both call `nav.escape`.
- [x] P3.3 A message hit opens its chat at the message (`nav.reveal`), with the found-message fill. Tests: T.12, T.14.
      2026-12-12: `FoundMessage` in `AppRules` (`FoundMessageTests`); `RevealScroll` and `FoundMark` in
      `Features/Chat/Found.swift`; the fill held 0.4 s, then fading over 1.5 s.
- [x] P3.4 General and Advanced in the Mac's Settings window. Tests: T.12. 2026-12-12: the iPhone's group, pushed
      inside the window; `E2E_SETTINGS=1` (DEBUG) opens the window for the pictures.
- [x] P3.5 Docs: apps.md (The Mac window), gaps.md (The Mac app). Tests: T.16. 2026-12-12: and ci.md (the pictures'
      Settings flag) and `apps/apple/README.md`. Also the cleanup P2 owed: `Nav.compact` and every branch for its
      false value removed (README, Changed in the build (P3)). Type-checked for macOS and Mac Catalyst, 0 errors of
      P3's; `swift format lint --strict` passes.

## P4: keyboard and drag

- [x] P4.1 Command F: the find bar in a chat and a thread. Tests: T.17. 2026-12-12: `Feed/Keyboard/FindBar.swift` in
      the feeds' header slot, the current match with the found-message fill; `Finder` and `FindPlace` in `AppRules`
      (`FindTests`, a property test). Command F, G and Shift G in the Edit menu.
- [x] P4.2 Number keys answer an open question outside a text field; the numbers shown with a keyboard. Tests: T.18.
      2026-12-12: `Feed/Keyboard/AnswerKeys.swift`: the newest open question on screen; an event monitor on the Mac,
      key commands on the iPad, numbers while a keyboard is connected; `AnswerKey` in `AppRules` (`KeysTests`).
- [x] P4.3 Up in an empty composer edits your last message. Tests: T.19. 2026-12-12: in `Composer`, with Escape
      dropping the edit; `ComposerKey` in `AppRules` (`KeysTests`).
- [x] P4.4 Files dropped on a chat or thread attach; attachments and file rows drag out. Tests: T.20. 2026-12-12:
      `FileDrop.swift` and `FileDrag.swift` in `Feed/Keyboard`; `FileDrop` in `AppRules` (`DropTests`). A chat only: a
      thread's message carries no files (README, Changed in the build (P4)). Drag out on the desk only.
- [x] P4.5 Docs: the keyboard as built (D2: Command N is New Project, Command Shift N a new message) in apps.md and
      gaps.md; the owner is asked in the pull request to update the Mac spec outside the repo. Tests: T.21.
      2026-12-12: apps.md (The Mac window), gaps.md (Keyboard and drag, what is left unrun). No pull request (work on
      `main`): the Mac spec's update is asked of the owner in the phase's report, for the design thread.

## P5: sign-ins, workers, Connections and hardware

- [x] P5.1 `Client.workers` reads `machine.list` again on `computer.updated` while `fleet` is watched (at most once a
      second). Tests: T.22. 2026-12-11: `Client.watchingWorkers()` on every page that shows workers, on any
      `computer.*` event, spaced by `AppRules.Pace` (`PaceTests`, a property test); README, Changed in the build (P5).
- [ ] P5.2 Tests for the machine's Signed in group and Open Sign In; `AgentSignInTests` run. Tests: T.23. 2026-12-11:
      written (`testAMachinesSignedInGroup`, `testOpenSignInOnAWaitingThread`, `testSignInShowsTheCodeAndSaysWhenItIsDone`);
      the run is parked: no Xcode on this machine, it waits for a dispatch (T.22, T.23).
- [x] P5.3 Add Connection and Edit Connection on the iPhone, iPad and Mac, in new files under
      `Features/Credentials/`. Tests: T.24, T.25. 2026-12-11: `ConnectionFields.swift`, `ConnectionSheets.swift`;
      `AddCredentialSheet` moved to its own file with Connection first; the form rules in `AppRules.ConnectionForm`
      (`ConnectionFormTests`). Also fixed: the scope sheet of a connection now sends its hosts. Type-checked for macOS
      (0 errors); the UI tests wait for a dispatch.
- [x] P5.4 The Hardware group on a machine's page, in a new file under `Features/Machines/`. Tests: T.26.
      2026-12-11: `MachineHardware.swift` after the Signed in group; the rows and sizes in `AppRules.Hardware`
      (`HardwareTests`). Type-checked for macOS; the UI test waits for a dispatch.
- [x] P5.5 Docs: gaps.md (contract 17's Apple row, What a worker says of itself, Connections), apps.md. Tests: T.6
      rerun. 2026-12-11: and property-tests.md (the `Pace` row, the scope fix); `mise run docs`, `structure` and
      `lint` pass.

## P6: VoiceOver

- [x] P6.1 `accessibility_label_for_image` and `accessibility_trait_for_button` in `opt_in_rules`; the comment
      updated. Tests: T.27. 2026-12-12: both on; `lint.sh` sets `TOOLCHAIN_DIR` on the Command Line Tools, so
      SwiftLint runs on this Mac (README, Changed in the build (P6)).
- [x] P6.2 Every finding fixed by hand: labels in plain words, decorative images hidden, tappable views as buttons.
      Tests: T.27, T.28. 2026-12-12: 105 of 109 fixed (65 hidden, 33 labels, 8 traits, 7 silenced on their own line
      with the reason); the words that come from data in `AppRules.Spoken` (`SpokenTests`). Left: the 4 in the New
      Project sheet (`CoordinatorRow`, `RepoRow`, `NameWell`, `MochiRow`), whose files project-host-resilience is
      changing now; the one-line fix of each is in the README. Type-checked for macOS and Mac Catalyst (0 errors).
      2026-12-14: the New Project sheet's 4 are fixed in `fe48b23c` (project-host-resilience P8): the chevron, the
      check and each Mochi bust hidden, the name well's tap silenced on its own line with the reason.
- [x] P6.3 `e2e/apple/Tests/Access/AccessibilityTests.swift`. Tests: T.28. 2026-12-12: written (iOS only, the
      description and trait audits on Projects, a chat, a thread, Inbox, Machines and Settings); unrun and not
      type-checked: no XCTest on this Mac. It waits for T.28's dispatch.
- [x] P6.4 Docs: gaps.md (VoiceOver labels closed). Tests: T.6 rerun. 2026-12-12: the gaps.md row is rewritten, not
      closed: it closes with the New Project sheet's 4 findings and T.28's first run. apps/apple/README.md (lint on
      the Command Line Tools), the design system's Accessibility; `mise run docs`, `structure` and `lint` pass.
      2026-12-24: closed, T.28 passes on the iPhone and the iPad (new-look).

## P7: the Mac's pictures

- [x] P7.1 `mac_pictures.py`: every board again in light, named `M<board>-light.png`. Tests: T.29. 2026-12-12: every
      flow runs in dark, then in light; the app gets `E2E_APPEARANCE` from the run, read by `AppRules.TestLaunch`
      (`TestLaunchTests`). Light-mode fixes from reading the tokens against the views: the screen window stays dark
      (as Full Screen), the picture in picture controls and a screen tag keep their on-picture colors, Back to Live is
      `Theme.glass` (README, Changed in the build (P7)). The run is parked (T.29).
- [x] P7.2 An Add a Machine board. Tests: T.29. 2026-12-12: `mac_pictures_machine.py`: Machines, the plus by ref,
      the sheet once its command shows (`Maddmachine`, the sheet as `Maddmachine-2`).
- [x] P7.3 `E2E_MENU_BAR_WINDOW=1` (DEBUG) opens the extra's content in a window of the app's own; a board captures it.
      Tests: T.29. 2026-12-12: a Debug-only `Window` scene (`MacScenes.menuBarWindow`) opened at launch with Settings'
      flag through `TestLaunch.windows`; `mac_pictures_menubar.py` takes `Mmenubar-quiet`, then `Mmenubar` with a
      question and a working thread. Type-checked for macOS with `-D DEBUG` (0 errors).
- [x] P7.4 The menu bar icon and the Dock badge in `MacShotsTests` (S3), or M.1. Tests: T.30. 2026-12-12: M.1, since
      S3 found no Xcode Cloud run of the Mac tests; nothing to build (the manual check is in the test checklist).
- [x] P7.5 Docs: ci.md (The Mac app's pictures), gaps.md (Appearance, Menu bar and Dock, Add a Machine). Tests: T.6
      rerun. 2026-12-12: and the design system's Always dark, apps.md (the screen window), `apps/apple/README.md`;
      `mise run docs`, `structure` and `lint` pass on these files.

## Finish

- [x] F.1 Current-state pages updated: apps.md, `03_layout_and_elements.md`, ci.md, apple-runner.md, testing.md,
      property-tests.md, `apps/apple/README.md`, `apps/AGENTS.md`. 2026-12-12: each read against the code at P7;
      changed: apps.md, ci.md, apple-runner.md (`mac_pictures` in both looks), `apps/apple/README.md` (the pictures,
      `MacShotsTests` waiting for a Test action), the design system's colors; the others were already current.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap (manual checks M.1 to M.3 if S3 is
      disproved). 2026-12-12: gaps.md, The Apple apps' unrun tests (every parked dispatch and M.1 to M.3), the thread
      composer and the project's tray, Escape on the iPad with a focused field, and the Mac spec's Command N (in
      Keyboard and drag); the README's Left open lists them with S2 and P6.2.
- [ ] F.3 Moved to `finished/`, row added.
