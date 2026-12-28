# Foundations

## The look

Content on a quiet page. On an iPhone and an iPad the controls float over it as glass. In a window for a pointer, the
Mac's and the web's, they stand in a header on the page itself, over one thin line. The page is black in dark and a soft
gray in light, and everything on it is a gray or white surface. Color belongs to Glass, the cat that stands for each project, and to
nothing else but red for what failed or goes away. It is the same system in dark and in light, on every platform.

## Principles

1. **Content first.** A page is its content. Where a finger is used, bars, tabs, the message box and buttons float over
   it as glass, and the content fades under them. In a window for a pointer the header is a part of the page and the
   content ends at its line; only the message box floats there.
2. **Grays carry the order.** A surface is told from the one under it by its gray, never by a border. There are two
   lines: the hairline between rows (`sep`), and in a window with columns one quiet line between its parts (`line`).
3. **Color is Glass.** A project's color shows on its Glass alone. Nothing else is colored: not a state, a tag, a pull
   request or a line of a diff. Red (`danger`) is for what failed and for what removes something.
4. **The accent is yours.** It marks what you said, what you chose, a switch that is on, the count that waits for you
   and the one main button of a page ([The accent](02_colors_and_typography.md#the-accent)).
5. **Words, not icons.** A row, a menu and a button are words. Icons stand on the tabs, the strip at a window's edge and the
   buttons of a bar, and are drawn plain ([Icons](04_components_and_assets.md#icons)).
6. **Glass says what is happening.** Work is a mood of Glass with a tool in its hand and a few words, and Glass is there
   only while the work goes on. Nothing spins and no dots blink.
7. **A decision stands in two places.** What waits for you is in the Inbox, and in the chat or the thread that asked.
   No other page of the app repeats it. A count shows on the Inbox.
8. **What you pressed tells you.** A button changes its own words ("Copied", "Merged"). What can be taken back leaves
   one Undo capsule at the bottom for five seconds.
9. **Nothing explains itself.** A page has no helper lines. One quiet note under a group is right only for a
   consequence you cannot see from the control.
10. **Nothing shifts.** Live data never moves what you are reading. What opens, opens in place.
11. **You can put away what the app suggests.** A card that asks for something you did not ask for has a close button. Once
    closed it stays closed on every device, and what it offered stays in the settings.
12. **Chrome is the platform's.** On Apple the tab bar, sheets, menus, windows and their buttons are the system's own, and
    glass is the system's Liquid Glass. The columns of a window and the header over them are the app's
    ([The desk](03_layout_and_elements.md#the-desk)). Never draw traffic lights or a menu bar.

## Surfaces

| Surface | Code | Layout |
| --- | --- | --- |
| iPhone | `apps/apple` | Four tabs and a search button in a floating tab bar, one stack each |
| iPad, Mac | `apps/apple` | The desk: a strip of icons at the edge, a list beside it, the page, and a pane at the other side. The Mac draws it for a pointer, an iPad in a regular width for a finger. An iPad in a compact width is the iPhone |
| Web app, desktop shell | `apps/pwa/app`, `apps/pwa/packages/ui`, `apps/pwa/desktop` | The Mac's desk at 700 px and wider, the iPhone's pages below |
| Widgets, Lock Screen, Dynamic Island | `apps/apple/Widgets` | Glass and the system's own surfaces; they follow the system's mode |

## Scale

There are three size sets, and a window draws one of them: `Kit.phone`, `Kit.pad` and `Kit.mac` in Swift
(`Kit.now` is the one in use), `:root` and `[data-desk]` on the web. The numbers are the groups `native.phone`,
`native.pad` and `native.mac` in `design/tokens.json`.

| Set | Who draws it | Reading text | Row | Press | Main button |
| --- | --- | --- | --- | --- | --- |
| Phone | iPhone, the web under 700 px, an iPad in a compact width | 17/23, chat 18/25 | 54 | 44 | 50 |
| Touch desk | An iPad in a regular width | 15/20, chat 17/25 | 48 | 44 | 44 |
| Pointer desk | The Mac's window, the web at 700 px and wider | 13/18, chat 15/22 | 32 to 34 | 28 | 28 |

- A part that differs between the sets picks its size in one place: `Kit.pick(phone, pad:, mac:)` in Swift, the
  `[data-desk]` scope in the web's styles.
- `Kit.wide` is true on both desks, `Kit.pointer` on the Mac only.
- The Text size setting grows a whole set ([Text size](02_colors_and_typography.md#text-size)).

## Where the truth lives

A value lives in one place and everything else is generated from it or checked against it.

| Fact | Source | What keeps it true |
| --- | --- | --- |
| A color, size, corner or motion | `design/tokens.json`, group `native` | `mise run gen`; `tools/lint/colors.mjs` |
| A shared part and its two names | [Components](04_components_and_assets.md#the-component-set) | Review: a new shared part adds its row |
| A hat, a color, an item | `design/avatars.json` | `mise run gen` writes the broker's, the web's and Swift's lists |
| The icon of a file, an artifact or a link | `design/kinds.json` | `mise run gen` writes the web's and Swift's drawings |
| What a screen holds and what its states are | `docs/product/interaction-contract.md` | Changed only when UI and architecture agree |
| What a screen looks like | These pages and the code of the web app, which the Apple apps follow screen by screen | Review; the picture runs on iPhone, iPad and Mac |

A screen never writes a hex value, `.white`, `.black` or a fixed font. It reads `Theme` and `Kit` (Swift) or the CSS
variables (web).
