# Foundations

## The look

Flat gray, monochrome, no borders. Hierarchy comes from contrast between a few grays, not from lines, color or
shadow. Glass appears only on chrome. One accent marks where your next tap goes. It is the same system in dark and
in light, on every platform.

## Principles

1. **Flat gray.** Grounds are grays, and in dark never pure white. On the iPhone and the iPad the dark page is pure
   black, with cards lifted off it in grays (Dat, 2026-12-21); the Mac and the web keep a gray page for now. No
   gradients.
2. **Monochrome.** Color is not decoration. Red means failed or destructive, the Git marks mean a pull request's
   state, and a project's icon may carry one of seven colors. Nothing else is colored
   ([colors](02_colors_and_typography.md#color-that-means-something)).
3. **No borders.** Surfaces are separated by their gray. The one line is the hairline between rows.
4. **Glass only on chrome.** Toolbars, the tab bar, the floating sidebar, menus and floating panels. Content is
   never glass, except the two controls over a live screen.
5. **The accent is where your next tap goes.** What waits for you, and the one main button of a screen or sheet.
6. **No helper text.** A screen has no description or explainer lines. If a control needs explaining, the control is
   wrong.
7. **Layout is stable.** Nothing shifts as live data arrives, when a row opens, or when the appearance changes.
8. **Nothing spins.** Progress is three dots; no spinner and never the word "Thinking".
9. **Chrome is the platform's.** Navigation, sheets, the tab bar, the sidebar, toolbars and window chrome are the
   system's own, never drawn.

## Surfaces

| Surface | Code | Layout |
| --- | --- | --- |
| iPhone | `apps/apple` | Four tabs in the floating glass tab bar, drawn as icons alone, one stack each |
| iPad, Mac | `apps/apple` | The desk: sidebar, main column and a pane beside the chat. The Mac draws it at the pointer's sizes, an iPad in a regular width at touch sizes ([Scale](#scale)). An iPad in a compact width is the iPhone |
| Web app, desktop shell | `apps/pwa/app`, `apps/pwa/packages/ui`, `apps/pwa/desktop` | The Mac's desk at 700 px and wider, the iPhone layout below |
| Widgets, Live Activity | `apps/apple/Widgets` | Take the accent; follow the system's mode |

## Scale

There are three size sets, and a window draws one of them (`Sizes` in `AppRules`; Dat, 2026-12-20: the desktop
app "feels quite mobile-ish, not truly a desktop app").

| Set | Who draws it | Sizes |
| --- | --- | --- |
| Phone | iPhone, the web under 700 px, an iPad in a compact width | The sizes in these pages as written: body text 17, rows 56, buttons 50 |
| Touch desk | An iPad in a regular width | The phone's at 0.9. It is still used with a finger, so rows and buttons stay touch size |
| Pointer desk | The Mac's window, the web at 700 px and wider | The Mac's own: text 13, small text 11, chat text 15, rows 32, controls 28, dialog buttons 30 |

The pointer desk's sizes are the `native.desk` tokens in `design/tokens.json` (`--native-desk-*` on the web,
`DeskLook` in Swift):

| Token | Value | Use |
| --- | --- | --- |
| `text`, `small` | 13, 11 | Labels and row text; second lines, group labels, status words |
| `chat`, `title` | 15, 15 | The words of a conversation; a page's or a dialog's title, semibold |
| `row`, `row-two`, `list-row` | 32, 44, 28 | A sidebar or menu row; a row with a second line (a project, a thread); a dense list row (a file) |
| `control`, `button` | 28, 30 | A field, a segmented control or a round button; a dialog's button |
| `toolbar` | 52 | The toolbar line |
| `sidebar`, `sidebar-min`, `sidebar-max` | 240, 200, 320 | The sidebar and how far its edge drags |
| `pane`, `pane-min` | 400, 320 | The pane beside the chat |
| `list` | 340 | The list of a list beside its item (Inbox) |
| `radius-row`, `radius-group`, `radius-dialog`, `radius-bubble`, `radius-palette` | 8, 10, 14, 16, 16 | A row's fill; grouped rows; a dialog; a message bubble and the message box; the search panel |

- Text that is not one of these follows the set's factor. On the Mac that is the phone's size at 0.8 and never
  under 10 points (`Sizes.macFont`), which lands an iPhone's 17 on a Mac's 13 as Apple's own pair of scales does.
- The Text size setting has five steps and a fresh install is on the second, where the sizes above hold. Every step
  grows the whole set, on the Mac from the menu bar too (View, Bigger and Smaller).
- A part of the desk that differs between the two desks picks its size in one place: `DeskLook.pointer` in Swift
  (true on the Mac only), the `[data-desk]` scope in the web's styles. A phone's layout reads neither.

## Where the truth lives

A value lives in one place and everything else is generated from it or checked against it.

| Fact | Source | What keeps it true |
| --- | --- | --- |
| A color, radius or spacing | `design/tokens.json`, group `native` | `mise run gen`; `tools/lint/colors.mjs` |
| A component's name, props and states | `design/components.json` | `mise run gen` writes the React and Swift contracts |
| What a screen holds and what its states are | `docs/product/interaction-contract.md` | Changed only when UI and architecture agree |
| What a screen looks like | The boards in `design/boards` and the spec outside the repo | Review against the board; the e2e picture tests |

A screen never writes a hex value, `.white`, `.black` or a fixed font. It reads `Theme` (Swift) or the CSS variables
(web).
