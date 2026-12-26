# Finish the Apple apps: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md), Test design. Nothing here
runs `MacUITests` on the self-hosted Mac.

## P1: unit tests and the test task

- [x] T.1 P1, swift test: `Fmt` as before. `FmtTests`, `mise run //apps/apple:test`. Result: 2026-12-11, passed (7
      tests) on the owner's Mac with the Command Line Tools only.
- [x] T.2 P1, swift test: the stacks' moves. `StacksTests`, same command. Result: 2026-12-11, passed (6 tests).
- [ ] T.3 P1, swift test, property: the bar is hidden exactly while a screen-owning page is on the stack.
      `BarHiddenPropertyTests`, same command; fails with `ownsScreen` read from the top page only. Result:
      2026-12-11, passed (1,000 seeded runs of 40 steps, 0.34 s); with `barHidden` read from the top page only it
      failed ("hidden exactly while owned").
- [ ] T.4 P1, apple.yml: the `unit` input runs the Shared tests and opens nothing.
      `gh workflow run apple.yml --ref main -f unit=true`. Result: parked 2026-12-11: this session may not dispatch
      workflows; actionlint passes and the task runs locally.
- [ ] T.5 P1, e2e/apple: the iPhone's bars settle as before. `TransitionTests`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/TransitionTests`. Result: parked 2026-12-11: needs the
      iOS build and a simulator (Xcode, the Mac runner), and a dispatch.
- [ ] T.6 P1: `gh workflow run apple.yml --ref main -f lint=true`, `mise run docs`, `mise run structure`. Result:
      2026-12-11, `mise run docs`, `mise run structure`, `mise run lint` and `swift format lint --strict` over the
      hand-written Swift pass. SwiftLint is parked: it needs Xcode's SourceKit, so it waits for `-f lint=true`.

## P2: the iPad takes the Mac's layout

- [ ] T.7 P2, e2e/apple iPad: the Mac's sidebar, chat and pane. `DeskTests.testSidebarChatAndPane`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/DeskTests -f pad=true`. Result: parked 2026-12-11: no
      Xcode on this machine; dispatch `apple.yml -f only=AppUITests/DeskTests -f pad=true`. The rules under it pass in
      `swift test` (`DeskTests`, `DeskPaneTests`).
- [ ] T.8 P2, e2e/apple iPad: no project tabs; the places; Settings as the Account sheet.
      `DeskTests.testNoProjectTabsAndThePlaces`, same command. Result: parked 2026-12-11: no Xcode on this machine;
      dispatch `apple.yml -f only=AppUITests/DeskTests -f pad=true`.
- [ ] T.9 P2, e2e/apple iPad: narrow hides the sidebar. `DeskTests.testNarrowHidesTheSidebar`, same command. Result:
      parked 2026-12-11: no Xcode on this machine; dispatch `apple.yml -f only=AppUITests/DeskTests -f pad=true`.
- [ ] T.10 P2, e2e/apple iPad: `WideTests` and `LiveScreenTests` rewritten for the new layout,
      `gh workflow run apple.yml --ref main -f only="AppUITests/WideTests AppUITests/LiveScreenTests" -f pad=true`.
      Result: parked 2026-12-11: no Xcode on this machine; dispatch that command.
- [ ] T.11 P2: the Mac app compiles. `gh workflow run apple.yml --ref main -f build_only=true`. Result: parked
      2026-12-11: no Xcode on this machine; dispatch `apple.yml -f build_only=true`. A scratch `swiftc` type-check
      passes for macOS and for Mac Catalyst (0 errors).

## P3: the Mac's gaps

- [ ] T.12 P3, mac_pictures: `Msettings`, `Msettings-general`, `Mfound` reviewed against the prototype.
      `gh workflow run apple.yml --ref main -f mac_pictures=true`. Result: parked 2026-12-12: the boards are written
      (`mac_pictures_settings.py`, and `Mfound` in the search board); this session may not dispatch and the Mac
      app is not built here (no Xcode). Dispatch `apple.yml -f mac_pictures=true`, or `e2e/apple/mac-pictures.sh`.
- [ ] T.13 P3, Xcode Cloud: Open in New Window and the Escape order. `MacKeyboardTests.testLiveScreenMenuAndEscape`,
      or M.3 if S3 is disproved. Result: parked 2026-12-12: written in `e2e/apple/Tests/Desk`; waits for S3 and the
      Xcode Cloud workflow, else M.3 by hand. `EscapeTests` pass (`mise run //apps/apple:test`).
- [ ] T.14 P3, e2e/apple iPad: search opens the message. `DeskTests.testSearchOpensTheMessage`, the T.7 command.
      Result: parked 2026-12-12: written; no Xcode on this machine; dispatch
      `apple.yml -f only=AppUITests/DeskTests -f pad=true`. `FoundMessageTests` pass.
- [ ] T.15 P3, e2e/apple iPad: Escape closes the frame, then the pane, then nothing. `DeskTests.testEscapeOrder`, the
      T.7 command. Result: parked 2026-12-12: written; it also depends on S2 (`typeKey` on the iPad simulator);
      dispatch the T.14 command. `EscapeTests` pass.
- [ ] T.16 P3: `-f build_only=true` and `-f lint=true`. Result: parked 2026-12-12: needs Xcode; dispatch
      `apple.yml -f build_only=true` and `apple.yml -f lint=true`. Here: the scratch type-check for macOS and Mac
      Catalyst finds no error in P3's code; `swift format lint --strict`, `mise run //apps/apple:test` (76 tests, P4's
      among them), `docs`, `structure` and `lint` pass on P3's files.

## P4: keyboard and drag

- [ ] T.17 P4, e2e/apple iPad: Command F. `KeyboardTests.testFindInChat`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/KeyboardTests -f pad=true`. Result: parked 2026-12-12:
      written in `e2e/apple/Tests/Keyboard`; no Xcode on this machine, so it waits for that dispatch (which also
      answers S2). The rules pass in `FindTests` (`mise run //apps/apple:test`).
- [ ] T.18 P4, e2e/apple iPad: number keys answer; in the composer they type. `KeyboardTests.testNumberKeysAnswer`,
      same command. Result: parked 2026-12-12: written; waits for the T.17 dispatch. `KeysTests` pass.
- [ ] T.19 P4, e2e/apple iPad: Up edits the last message. `KeyboardTests.testUpEditsTheLastMessage`, same command.
      Result: parked 2026-12-12: written; waits for the T.17 dispatch. `KeysTests` pass.
- [ ] T.20 P4, Xcode Cloud: files in and out. `MacKeyboardTests.testDragInAndOut`, or M.2. Result: parked
      2026-12-12: written as `MacDragTests.testDragInAndOut` (it drives Finder; `MacKeyboardTests` is P3's); waits for
      S3's Xcode Cloud workflow, else M.2. `DropTests` pass.
- [ ] T.21 P4: `-f build_only=true` and `-f lint=true`. Result: parked 2026-12-12: no dispatch from this session;
      dispatch `apple.yml -f build_only=true` and `-f lint=true`. Here: the App type-checks for macOS and for Mac
      Catalyst (0 errors), `swift format lint --strict` passes; SwiftLint needs Xcode's SourceKit.

## P5: sign-ins, workers, Connections and hardware

- [ ] T.22 P5, e2e/apple: a sign-in shows while the page is open.
      `AgentSignInTests.testSignInShowsTheCodeAndSaysWhenItIsDone`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/AgentSignInTests`. Result: parked 2026-12-11: written;
      no Xcode on this machine, so it waits for that dispatch.
- [ ] T.23 P5, e2e/apple: the existing `AgentSignInTests` and the Signed in group and Open Sign In tests, same command.
      Result: parked 2026-12-11: `testAMachinesSignedInGroup` and `testOpenSignInOnAWaitingThread` written; no Xcode on
      this machine; dispatch the T.22 command.
- [ ] T.24 P5, e2e/apple: Add and Edit Connection. `ConnectionTests`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/ConnectionTests`. Result: parked 2026-12-11:
      written (with a scope change that keeps the hosts); no Xcode on this machine. The form's rules pass in
      `ConnectionFormTests` (`mise run //apps/apple:test`). 2026-12-21: `testAddAConnection` and
      `testEditAConnection` since the one test ran past four minutes on GitHub's Macs.
- [ ] T.25 P5, e2e/apple: refused connections save nothing. `ConnectionTests.testABadHostIsRefused` and
      `testABadVariableIsCaughtBeforeItIsSent`, same command. Result: parked 2026-12-11: written; no Xcode on this
      machine; dispatch the T.24 command.
- [ ] T.26 P5, e2e/apple: a machine's Hardware online and offline. `MachineHardwareTests`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/MachineHardwareTests`. Result: parked 2026-12-11:
      `testHardwareOnlineThenOffline` written; no Xcode on this machine. The rows pass in `HardwareTests`.

## P6: VoiceOver

- [ ] T.27 P6: SwiftLint with both accessibility rules on, no finding. `gh workflow run apple.yml --ref main -f lint=true`.
      Result: 2026-12-12, run here with `mise run //apps/apple:lint` (SwiftLint 0.65.1 on the Command Line Tools'
      SourceKit): 4 findings, all in the New Project sheet (`CoordinatorRow` 49, `RepoRow` 23, `NameWell` 12,
      `MochiRow` 27), left to project-host-resilience; every other file passes, and `swift format lint --strict`
      passes. Rerun with the same command, or the dispatch, once those 4 are fixed.
- [ ] T.28 P6, e2e/apple iPhone and iPad: the accessibility audit. `AccessibilityTests`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/AccessibilityTests -f pad=true`. Result: parked
      2026-12-12: `testTheMainScreens` written; no Xcode or XCTest on this Mac, and this session may not dispatch.
      `SpokenTests` pass in `swift test` (81 tests in 14 suites).

## P7: the Mac's pictures

- [ ] T.29 P7, mac_pictures: every board in dark and light, Add a Machine, the menu bar window, reviewed by the
      owner. `gh workflow run apple.yml --ref main -f mac_pictures=true`. Result: parked 2026-12-12: the boards are
      written (every flow in dark, then light; `Maddmachine`, `Mmenubar-quiet`, `Mmenubar`), but the pictures need
      the built Mac app (Xcode; only the Command Line Tools here) and this session may not dispatch. Take them with
      `e2e/apple/mac-pictures.sh <folder>` on a Mac with Xcode whose shell agent-desktop may use, or
      `gh workflow run apple.yml --ref main -f mac_pictures=true` once the runner has Accessibility and Screen
      Recording (ci.md). Here: `TestLaunchTests` pass (`mise run //apps/apple:test`, 86 tests in 15 suites), the App
      type-checks for macOS and Mac Catalyst with and without `-D DEBUG` (0 errors), the scripts parse.
- [ ] T.30 P7, Xcode Cloud: the menu bar icon with and without its dot, the Dock badge. `MacShotsTests`, or M.1. Result:
      parked 2026-12-12: S3 found no Xcode Cloud run of the Mac tests, so it is M.1, by a person on the owner's Mac
      with the app installed (`apps/apple/mac-install.sh`), or `MacShotsTests` once the owner adds a Test action for
      `AppMac` to the Xcode Cloud workflow.

## Manual checks

Used only where S3 is disproved, which it is for now (plan.md, Spikes, 2026-12-12). A person does them on the owner's
Mac with the installed app (`apps/apple/mac-install.sh`), never a run. Open until done; named in gaps.md.

- [ ] M.1 The menu bar icon gains its dot when a question opens and loses it when answered; the Dock badge shows the
      needs-you count. Result:
- [ ] M.2 Files dragged from Finder onto a chat attach; an attachment dragged to Finder arrives as the file. Result:
- [ ] M.3 Open in New Window in a live thread's menu opens the screen's window; Escape closes the live frame, a second
      Escape the pane. Result:
