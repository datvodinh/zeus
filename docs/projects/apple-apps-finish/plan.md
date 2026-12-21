# Finish the Apple apps plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

- Work on `main` (the owner's rule); no worktree.
- The Apple tests are dispatched by hand: `gh workflow run apple.yml --ref main -f ...`, about ten seconds after the
  push. GitHub runs no Apple test on its own ([ci.md](../../engineering/ci.md)).
- Nothing on the self-hosted Mac takes its screen. `MacUITests` (with `MacShotsTests`) run on Xcode Cloud only; the
  Mac app is checked here with `-f build_only=true` (it compiles, nothing opens) and `-f mac_pictures=true` (pictures
  with agent-desktop, the app in the background). No task, input or script added here may start `MacUITests`.
- The Mac has 18 GB of memory: one simulator at a time. `-f pad=true` only for the phases that change the iPad.
- New code in new files and new folders: `App/Sources/App/Mac` and `e2e/apple/Tests` are at 15 files (README H13).
  New desk views go in `App/Sources/App/Desk/`, new tests in `e2e/apple/Tests/Desk/`, `Keyboard/`, `Access/`,
  `Machines/`. No file on `tools/structure/baseline.json` grows; 500 lines a file.
- No wire change, no broker change. If a phase finds it needs one, it stops and the spec changes first.
- App code for a screen in `prototype/` waits for that screen's approval (G.2).
- `mise run //apps/apple:lint` passes before every push (`-f lint=true` runs it on the Mac runner).

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | `swift test --filter AppRulesTests` in `apps/apple/Shared` runs without `CoreFFI.xcframework` built | SwiftPM refuses the package while the binary target's folder is missing | The owner's Mac with the Command Line Tools only (Swift 6.3.3, no Xcode), `b8f496e6` | Disproved as written, 2026-12-11: SwiftPM refuses the whole package ("local binary target 'CoreFFIBinary' ... does not contain a binary artifact"). Building the core first needs Xcode. The Command Line Tools have no XCTest; Swift Testing is there but outside the default search paths (`Library/Developer/Frameworks`, and `lib_TestingInterop.dylib` in `Library/Developer/usr/lib`). With `Package.swift` leaving out the core's targets while the xcframework is missing, and `-F` and two `-rpath`s, the 14 tests run in about 4 s | `Package.swift` keeps `CoreFFIBinary`, `CoreFFI`, `ClientKit` and the `Shared` product only when the xcframework is there; the test task adds the flags when `xcode-select -p` is the Command Line Tools; no `core` step (README, Changed in the build) |
| S2 | XCUITest's `typeKey` with modifiers and `performAccessibilityAudit` work on the iPad simulator in `apple.yml` | Either is unavailable or flakes on the headless simulator | Self-hosted Mac runner, iOS 26 simulator | Not run, 2026-12-12: the owner's Mac has the Command Line Tools only (no Xcode, no simulator, no XCTest) and this session may not dispatch `apple.yml`. Nothing of it runs without Xcode. The first dispatch of `KeyboardTests` (T.17 to T.19) answers the `typeKey` half; `performAccessibilityAudit` waits for P6's `AccessibilityTests` (T.28) | The fallback is built in: `KeyboardTests` is in `e2e/apple/Tests/Keyboard`, compiled by both `AppUITests` and `MacUITests`, so if the iPad disproves S2 the same tests run on the Mac on Xcode Cloud (S3), else they become manual checks |
| S3 | Xcode Cloud's workflow runs `MacUITests` and keeps their screenshots | App Store Connect's workflow has no test action for `AppMac` | App Store Connect, read only | Not confirmed, 2026-12-12; read from GitHub, treated as disproved. App Store Connect itself was not read: it needs the owner's sign-in or the App Store Connect key, which only CI's secrets hold. What Xcode Cloud reports back was read (`gh api .../commits/<sha>/statuses` and `check-runs` on the last 40 commits and every tenth of the last 400): one context only, `App \| TestFlight` (archive and TestFlight), on no commit anything that names a test or the Mac app. Whether a Test action would report under a name of its own is not certain, so the owner confirms it in App Store Connect (Xcode Cloud, the workflow's actions) | The fallback is followed: the menu bar icon and the Dock badge (M.1), file drag (M.2) and Open in New Window with Escape (M.3) are manual checks on the owner's Mac, named in gaps.md, until the owner adds a Test action for `AppMac` (`MacUITests`) to the workflow |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | Unit tests and the test task: the `AppRules` target (`Fmt`, `Route`, `Stacks`), `AppRulesTests` with the `barHidden` property test, `//apps/apple:test` as `swift test`, `apple.yml` `unit` input and the iPad step honoring `only` | S1 run; T.1 to T.6 pass |
| P2 | The iPad takes the Mac's layout: `App/Desk/`, `Nav.desk` variable, the Mac sidebar and pane on the iPad, `ProjectTabs` and the iPad sidebar removed, the Go menu remapped | T.7 to T.11 pass |
| P3 | The Mac's gaps: Open in New Window, Escape closes the frame first, a found message opened at the message, General and Advanced in Settings | G.2 for "A found message" and "Mac Settings"; T.12 to T.16 pass |
| P4 | Keyboard and drag: Command F, number keys, Up to edit, files in and out | S2 run; G.2 for "Find in chat", "Answer with a number", "Drop files on the chat"; T.17 to T.21 pass |
| P5 | Sign-ins, workers, Connections and hardware: `Client.workers` live, `AgentSignInTests` run, Add and Edit Connection, the Hardware group | G.2 for "Add Connection", "Edit Connection", "Machine hardware"; T.22 to T.26 pass |
| P6 | VoiceOver: the two SwiftLint rules on, every finding fixed, the accessibility audit test | T.27 and T.28 pass |
| P7 | The Mac's pictures: light mode, Add a Machine, the menu bar window; the Dock and the menu bar icon by S3 or by hand | S3 run; T.29 and T.30 pass |
| Docs | Each phase's pull request updates the pages it makes wrong (below) | The docs check passes in each phase |

Docs each phase owes:

- P1: [property-tests.md](../../engineering/property-tests.md) (the `Nav.barHidden` row moves to the tests),
  [testing.md](../../engineering/testing.md) and `apps/apple/README.md`, Build and test (unit tests in Shared),
  [ci.md](../../engineering/ci.md) and [apple-runner.md](../../engineering/apple-runner.md) (`unit`, the iPad `only`),
  `apps/AGENTS.md` (`//apps/apple:test`), gaps.md (Apple unit tests closed).
- P2: [03_layout_and_elements.md](../../product/design/design_system/03_layout_and_elements.md) (one row for the Mac
  and the iPad), [apps.md](../../product/apps.md) (The Mac window names the iPad).
- P3: apps.md (The Mac window: Settings, the live screen, search), gaps.md (The Mac app: Live screen, Search,
  Settings).
- P4: the Mac spec's keyboard: Command N is New Project and Command Shift N a new message (D2), written into apps.md's
  Mac section and gaps.md, The Mac app, Keyboard and drag (closed); the spec outside the repo is the design thread's
  to update, asked of the owner in the pull request.
- P5: gaps.md (The Apple apps under contract 17, What a worker says of itself, Connections), apps.md.
- P6: gaps.md (Apple apps: VoiceOver labels closed), the `.swiftlint.yml` comment.
- P7: ci.md (The Mac app's pictures: light, the menu bar window), gaps.md (Appearance, Menu bar and Dock, Add a
  Machine).

## Order

P1 first: it moves `Nav`'s rules into `AppRules` before P2 changes `Nav.desk`, so P2's change is tested, and it
fixes the iPad `only` that P2's tests need. P2 before P3 and P4, since the desk layout they touch becomes shared.
P3 needs only two small prototypes; P4 and P5 wait for theirs. P6 comes after the screens are in their final shape,
so labels are written once. P7 last: its pictures review everything before it, in both modes.

## Test design

Unit tests run with `swift test` in the Shared package; UI behavior runs in `e2e/apple` against real brokers from the
`e2e/go` web stack. The Mac is checked by compiling and by pictures; its UI tests are Xcode Cloud's.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | `Fmt` formats times, ages, sizes and initials as today | `FmtTests` in `apps/apple/Shared/Tests/AppRulesTests` | swift test | `mise run //apps/apple:test` |
| P1 | Pushes, selects, back and `returnToChat` leave the stacks as `Nav` did | `StacksTests` in the same target | swift test | same |
| P1 | Property: on any tab, after any sequence of steps, the bar is hidden exactly while a screen-owning page is on the stack, shows on the step that pops the last one, and depends on the stack alone | `BarHiddenPropertyTests` (seeded random sequences, 1,000 runs) | swift test | same |
| P1 | `//apps/apple:test` starts no app and no UI test; the `unit` input runs it on the Mac runner | the workflow run's log | apple.yml | `gh workflow run apple.yml --ref main -f unit=true` |
| P1 | The iPhone's bars still settle as before | `TransitionTests` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/TransitionTests` |
| P2 | The iPad shows the Mac's sidebar (Inbox, Schedules, Machines, the projects as chat rows); a project opens to its chat with the Overview pane; a thread opens in the pane | `DeskTests.testSidebarChatAndPane` in `e2e/apple/Tests/Desk` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/DeskTests -f pad=true` |
| P2 | No segmented project tabs anywhere on the iPad; Schedules and Machines open in the main column; Settings opens the Account sheet | `DeskTests.testNoProjectTabsAndThePlaces` | e2e/apple | same |
| P2 | Under 1100 wide with the pane open the sidebar hides behind its button | `DeskTests.testNarrowHidesTheSidebar` (portrait) | e2e/apple | same |
| P2 | The old iPad tests pass on the new layout (rewritten) | `WideTests`, `LiveScreenTests` | e2e/apple | `gh workflow run apple.yml --ref main -f only="AppUITests/WideTests AppUITests/LiveScreenTests" -f pad=true` |
| P2 | The Mac app still compiles | build | apple.yml | `gh workflow run apple.yml --ref main -f build_only=true` |
| P3 | General and Advanced in the Mac's Settings; a found message opens scrolled to it (palette filled with `set-value`, the hit pressed by ref) | the Mac pictures `Msettings`, `Msettings-general`, `Mfound` | mac_pictures | `gh workflow run apple.yml --ref main -f mac_pictures=true` |
| P3 | Open in New Window in the live thread's menu opens the screen's window; Escape closes the frame before the pane (the picture run opens no menu and sends no key) | `MacKeyboardTests.testLiveScreenMenuAndEscape` on Xcode Cloud, else the manual check M.3 | Xcode Cloud | Xcode Cloud workflow (S3) |
| P3 | Search on the iPad: a message hit opens the chat at that message | `DeskTests.testSearchOpensTheMessage` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/DeskTests -f pad=true` |
| P3 | Refused: Escape with no frame and no pane open does nothing | `DeskTests.testEscapeOrder` (iPad keyboard) | e2e/apple | same |
| P4 | Command F finds in the chat, steps through matches, Escape closes and the chat stays | `KeyboardTests.testFindInChat` in `e2e/apple/Tests/Keyboard` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/KeyboardTests -f pad=true` |
| P4 | A number key answers an open question; in the composer it types the digit instead | `KeyboardTests.testNumberKeysAnswer` | e2e/apple | same |
| P4 | Up in an empty composer edits your last message; in a non-empty one it moves the caret | `KeyboardTests.testUpEditsTheLastMessage` | e2e/apple | same |
| P4 | Files dropped on the chat become attachments; a feed attachment drags out as the file | `MacKeyboardTests.testDragInAndOut` on Xcode Cloud, else the manual check M.2 | Xcode Cloud | Xcode Cloud workflow (S3) |
| P5 | A sign-in made on a worker while the Agents page is open shows without leaving it | `AgentSignInTests.testASignInShowsWhileThePageIsOpen` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/AgentSignInTests` |
| P5 | Agents say where they are signed in; a machine's Signed in group; Open Sign In on a waiting thread | `AgentSignInTests` (existing and two new) | e2e/apple | same |
| P5 | Add Connection saves name, purpose, values and hosts; Edit changes them and an empty value keeps the stored one | `ConnectionTests` in `e2e/apple/Tests/Machines` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/ConnectionTests` |
| P5 | Refused: a connection with no host that is not plain, or a bad host name, shows the broker's words and saves nothing | `ConnectionTests.testABadHostIsRefused`, `testABadVariableIsCaughtBeforeItIsSent` | e2e/apple | same |
| P5 | A machine's page shows Processor, Memory and Disk, meters while online, plain values offline | `MachineHardwareTests` in `e2e/apple/Tests/Machines` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/MachineHardwareTests` |
| P6 | SwiftLint's two accessibility rules pass with no finding | lint | apple.yml | `gh workflow run apple.yml --ref main -f lint=true` |
| P6 | The accessibility audit finds no unlabeled element on Projects, a chat, a thread, Inbox, Machines and Settings | `AccessibilityTests` in `e2e/apple/Tests/Access` | e2e/apple | `gh workflow run apple.yml --ref main -f only=AppUITests/AccessibilityTests -f pad=true` |
| P7 | Every board in light as well as dark; Add a Machine; the menu bar window | `mac_pictures.py`, the `mac-pictures` artifact | mac_pictures | `gh workflow run apple.yml --ref main -f mac_pictures=true` |
| P7 | The menu bar icon with and without its dot, and the Dock badge | `MacShotsTests` on Xcode Cloud (S3), else the manual check M.1 | Xcode Cloud | Xcode Cloud workflow |

## Release plan

Only the Apple apps change. They need nothing new from the broker, so an app from this project works against the
broker that runs now, and an older app is unaffected.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| Each phase merged to `main` | The iPhone and iPad app | No broker or daemon change; older apps keep working | Xcode Cloud builds it on the merge and uploads it to TestFlight; the commit status `App \| TestFlight` turns green in about ten minutes. Never dispatch `testflight.yml` after a merge | Expire the TestFlight build in App Store Connect; revert the commit and let Xcode Cloud build again |
| The Mac app | Same sources | | Installed on the owner's Mac with `apps/apple/mac-install.sh`; pictures already reviewed | Reinstall from the commit before |
