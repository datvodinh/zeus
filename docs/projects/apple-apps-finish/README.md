# Finish the Apple apps

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; design and questions next;
> nothing built.
> Scope: `apps/apple`, `e2e/apple`; no contract change expected; no migration.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

The iPhone is the most finished app; the Mac and the iPad were built from it and still differ from their designs in
ways [gaps.md](../../engineering/gaps.md#the-mac-app-mac-spec-v11-designed-2026-11-28) lists, and the iPad's layout is
not described anywhere. Accessibility is unchecked and the Apple project has no unit tests. This project closes the
Apple apps' own rows.

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | The iPad sidebar has no Schedules row, uses `ProjectRow` icons, and a project is a Chat, Threads, Schedules, Library segmented page, not the chat with an Overview pane | `apps/apple/App/Sources/App/Root.swift:279-286`, `ProjectTabs.swift:5-12` | The docs give the Mac and the iPad one sidebar (`03_layout_and_elements.md:8`) |
| H2 | Keyboard: Command N is New Project, not a new thread; no Command F, no number keys to answer, no Up to edit, no file drag in or out | `apps/apple/App/Sources/App/App.swift:120-137` | The Mac spec's keyboard is half built |
| H3 | The live screen has no Open in New Window; Escape closes the pane first | `Features/Thread/ThreadMore.swift`, `App/Mac/MacRoot.swift:87` | |
| H4 | A message found by search opens its chat, not scrolled to it | `App/Mac/MacPaletteHits.swift:54` | |
| H5 | Settings on the Mac has no General or Advanced | `Features/Settings/SettingsScreens.swift:186-202` | Settings the iPhone has are out of reach on the Mac |
| H6 | The Mac's pictures are taken in dark only; the menu bar, Dock badge and Add a Machine are not seen in a picture | `e2e/apple/mac_pictures.py` | Light mode and three surfaces are unreviewed |
| H7 | SwiftLint's two accessibility rules are off with 109 findings | `apps/apple/.swiftlint.yml:53-54` | VoiceOver labels unchecked |
| H8 | No unit test target: only the UI test targets | `apps/apple/Project.swift:151,161` | A rule like `Nav.barHidden` cannot get a property test |
| H9 | The sign-in screens were type-checked from a scratch build and never built with Xcode or run in `e2e/apple`; `Client.workers` does not update live | gaps.md, contract 17 | |
| H10 | No place lists archived projects | `Features/Projects/ProjectsScreen.swift:136-175`, `App/Mac/MacSidebar.swift:159-168` | Archive is one way |
| H11 | Connections can be read but not added or edited; a machine's page shows sign-ins but not processor, memory or disk | gaps.md, The web app's navigation | |
| H12 | `mise run //apps/apple:test` runs `tuist test` over every scheme, MacUITests included, which must never run on the self-hosted Mac | `apps/apple/mise.toml`, `Project.swift:159` | A task that takes the owner's mouse and keyboard |

Closed and to be removed from gaps.md: touch control on the iPhone (`Features/Desktops/ControlSurface.swift`,
`KeyBar.swift`, `ControlScreen.swift:86-92`) and the Mac's right-click menu (`Feed/Actions/MessageMenu.swift`).

## What stays

The iPhone app, the Mac window as built (split view, toolbar, inspector), Xcode Cloud for TestFlight, the rule that no
run on the self-hosted Mac takes its screen.

## Design

To write at stage 2.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | The iPad (H1) | Make it the Mac's layout; document it as it is | Make it the Mac's layout | 60%: one wide layout is less to keep; the iPad's tabs work well on touch | | |
| D2 | Command N (H2) | New thread, as designed; New Project, as built | New Project, and update the spec | 55%: a new thread needs a project chosen first | | |
| D3 | Unit tests (H8) | A unit test target in the app; tests only in the `Shared` package | Tests in `Shared`, and move logic there | 65%: `Shared` already has `ClientKitTests` | | |

## Out of scope

What the web lacks ([web-catches-up](../web-catches-up/README.md)), question notification actions
([contract-leftovers](../contract-leftovers/README.md)), the Mac's live screen transport ([remote-desktop](../remote-desktop/README.md)).
