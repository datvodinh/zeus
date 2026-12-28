# Colors and typography

The source is the `native` group of `design/tokens.json`. `mise run gen` writes it to
`apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` and `apps/pwa/packages/tokens/tokens.gen.css`. The values below
are copied from it; when they differ, the token file is right.

## Color system

Every color is a token with a dark and a light value, and no screen writes a color.

```mermaid
flowchart LR
  T["design/tokens.json<br/>native.color (dark), native.light, native.accent,<br/>native.picture, native.project"] -->|mise run gen| S["Tokens.gen.swift"]
  T -->|mise run gen| C["tokens.gen.css"]
  S --> P["Tokens/Palette.swift<br/>Color(light:dark:), AccentChoice, AppearanceStore"]
  P --> TH["DesignSystem/Theme<br/>Theme.bg, Theme.accent, Theme.hover"]
  P --> W["Widgets and the Live Activity"]
  TH --> SC["iPhone, iPad and Mac screens"]
  C --> TC["apps/pwa/packages/ui/src/styles/theme.css<br/>data-theme and data-accent on html"]
  TC --> WS["web and desktop screens"]
  L["tools/lint/colors.mjs and SwiftLint theme_colors_only"] -.->|refuse a color written anywhere else| SC
  L -.-> WS
```

`native.color` holds the dark values, `native.light` the light value of the same name, `native.accent` the five accent
choices in both modes, `native.picture` what lies on a picture in either and `native.project` the colors of glass.
Swift pairs them in `Theme`, so a view reads `Theme.bg` and the mode on screen picks. The web maps them to short
variables under `[data-theme="dark"]` and `[data-theme="light"]`.

### Grounds and text

| Token | Swift | Web | Dark | Light | Use |
| --- | --- | --- | --- | --- | --- |
| `bg` | `Theme.bg` | `--page` | `#000000` | `#f3f3f5` | The page |
| `bg-2` | `Theme.bg2` | `--card` | `#1a1a1c` | `#ffffff` | Cards and groups on the page |
| `bg-3` | `Theme.bg3` | `--raised` | `#2a2a2d` | `#ececef` | A button on the page; the box of the chosen tab on the pointer desk |
| `bg-4` | `Theme.bg4` | `--high` | `#3b3b3f` | `#dedee3` | The highest step: a bar of a chart, a drop |
| `sheet` | `Theme.sheet` | `--sheet` | `#1f1f22` | `#f3f3f5` | A sheet, a dialog, a popover |
| `panel-top`, `panel-bottom` | `Theme.panel` | `--panel` | `#212124` to `#1a1a1c` | `#fdfdfe` to `#fafafb` | The sidebar: the strip of icons and the list beside it, over the whole height of the window, and in dark the pane that floats in the Agenda and in Machines (`--float` on the web; in light it is `bg`). A project's pane stands on the page's own color |
| `bubble` | `Theme.bubble` | `--bubble` | `#2a2a2d` | `#e2e2e7` | What a thread is told |
| `well` | `Theme.well` | `--well` | black at 34% | black at 5% | A sunken line: a command, a track of segments |
| `text` | `Theme.text` | `--t1` | `#f5f5f7` | `#111113` | Words |
| `text-2` | `Theme.text2` | `--t2` | `#ebebf5` at 70% | `#3c3c43` at 88% | Second lines |
| `text-3` | `Theme.text3` | `--t3` | `#ebebf5` at 53% (56% on the desk) | `#3c3c43` at 76% | Quiet words: labels, times, placeholders |
| `sep` | `Theme.sep` | `--faint` | white at 9% | `#3c3c43` at 13% | The hairline between rows |
| `line` | `Theme.seam` (`Seam`) | `--line` | `#343337` | `#dbdbde` | The one line between the parts of a window: along its edges and under the header. Solid, so it is the same on the sidebar's gray and on the page |
| `fill`, `fill-card`, `fill-pane` | the same names | the same names | white at 13%, 7%, 7% | black at 7%, white, `#f1f1f4` | A button on a card or sheet; a field and a group on a sheet; a field in the sidebar, and in dark a card and a field in a pane that floats |
| `hover`, `down`, `lens` | the same names | the same names | white at 7%, 12%, 16% | black at 4%, 8%, 7% | Under the pointer; pressed; the chosen part of a segment and a marked row |
| `picked` | `Theme.picked` | `--picked` | `#434346` | `#eaeaeb` | A marked row on the page's own color, in the pane: what `lens` looks like on the sidebar's gray |
| `dim`, `veil` | the same names | the same names | black at 50% | black at 22%, 14% | What lies under a sheet; under a plan or a held row |

- **A surface knows its ground.** The same button is `raised` on the page and in the pane, and `fill` on a card, on a
  sheet, in the sidebar and, in dark, in a pane that floats. In Swift the environment value `ground` (`.page`, `.pane`, `.float`,
  `.card`, `.sheet`, `.side`) decides it; on the web the class of the surface around it does. The pane is the page with
  less room at its sides: its cards are the page's cards (`Ground.open`). One that floats has the sidebar's gray
  in dark (`Ground.gray`) and is as the page in light: gray with white cards.
- **Light in light, no light in dark.** A card has a hair of light along its top in dark and a soft shadow in light
  (`.card()`, `--lit`).
- **Glass** is the system's Liquid Glass on Apple. On the web it is a pale gradient (`--glass`), a 22 px blur of what
  is behind and a rim that is bright at the top left and the bottom right (`--rim`). Three strengths: `glass` for bars
  and round buttons, `glass-ask` under a question so its words stay readable, `glass-menu` for menus and the Undo
  capsule. In Swift the last two are drawn over the system's glass, and so is `glass-solid` where bright content passes
  behind a bar: at 70%, and at 86% under small words ([Glass](03_layout_and_elements.md#glass)).

### The accent

The accent (`Theme.accent` with `Theme.onAccent` on it; `--you` with `--on-you`) is what is yours: your message, a
chosen row or pill, a switch that is on, the count that waits for you, and the one main button of a page. It never
marks a state, a link or anything destructive.

| Accent | Dark | Light |
| --- | --- | --- |
| Default | `#fafafa` | `#151517` |
| Mint | `#9ae1cc` | `#17735e` |
| Sage | `#b7d99a` | `#3f7330` |
| Rose | `#f3a9bb` | `#b03058` |
| Sand | `#e4d3ac` | `#766443` |
| Words on it | `#0b0b0c` | `#ffffff` |

### Color that means something

| Token | Dark | Light | Only for |
| --- | --- | --- | --- |
| `danger` | `#ff5b50` | `#d70015` | What failed, and what removes or stops something |
| A project's color (`native.project`) | Six, one a name | the same, but honey is `#ffa200` | Its Glass, and nothing beside it ([mascot.md](../mascot.md)) |

There is no green for good and no color for a pull request or a diff. A changed line says itself with its sign and
its ground, a pull request with its word. Charts are six grays (`chart-1` to `chart-6`).

### Appearance

- **System, Light or Dark**, and one of the five accents: on the iPhone the look card on top of Settings, on the iPad
  and the web the General tab of Settings, on the Mac the same tab of the Settings window and View in the menu bar. The modes are three small pictures of the app drawn in that mode.
- A new mode opens as a circle from the picture you pressed, on iPhone, iPad and the web (`App/Ripple.swift`,
  `lib/window/ripple.ts`). On the Mac it changes at once, because there the picture stands in a window of its own.
- **Kept on the device.** The Apple apps keep `appearance` and `accent` in `UserDefaults` (the App Group on iPhone
  and iPad, so the widgets read them). The web keeps them in `localStorage`, and a script in `index.html` puts them on
  `<html>` before the first paint. Nothing is sent to the broker.
- **Content keeps its own colors.** A live screen and a picture stand on black in both modes with their words in
  `Theme.onPicture`; a preview of a paper file is always light.

### Checks

`tools/lint/colors.mjs` (lane `colors` of `mise run lint`) keeps the contrast of the token table in both modes: text
12 to 1 and `text-2` 4.5 to 1 on `bg`, `bg-2` and `bg-3`, in light `text-3` 4.5 to 1 as well, every accent 5 to 1 on
the page and its words 5.65 to 1 on it. It refuses a hex value, `rgb(...)`, `.white`, `.black` or `Color(red:)`
outside `Theme`, `Palette.swift`, `theme.css` and generated files. SwiftLint's `theme_colors_only` says the same on the
Mac. `e2e/apple/Tests/Appearance` and `apps/pwa/e2e/tests/appearance.spec.ts` check that a change is kept and moves
nothing.

## Typography

| Face | Where | Apple | Web |
| --- | --- | --- | --- |
| Words | Everything a person reads | SF Pro, the system font | SF Pro on Apple devices, Inter elsewhere |
| Round | Only the question that waits for your answer | SF Pro Rounded, bold | The same, Open Runde elsewhere |
| Code | Commands, code, addresses, file names in code | JetBrains Mono, in the app | JetBrains Mono |

- The Apple apps ship `JetBrainsMonoNL-Medium` and `-Bold` in `App/Resources/Fonts` (no ligatures); the web ships its
  three faces as `woff2` in `apps/pwa/app/src/assets/fonts`. All are under the OFL.
- **Weights.** Reading text is medium (500) on iPhone and iPad and regular (400) on the pointer desk, where sizes of
  12 and under are medium. Names are 600, titles 700, a found word in a search result 700.
- **Letter spacing** follows the face: SF Pro keeps its own, Inter is set about 2% closer (`--k`), code 2% closer.
- Numbers that count or line up use tabular digits. They are set in the words' face, never in mono.

### Type scale

Sizes are points on Apple and the same in pixels on the web, as size/line. Swift: `.words(.body)`, which sets the
font, its line height and half the leading above and below. Web: the class.

| Role | Web | iPhone, web under 700 px | iPad's desk | Mac, web at 700 px and wider | Use |
| --- | --- | --- | --- | --- | --- |
| `title` | `.t-title` | 28/34 | 28/34 | 22/28 | A page that opens with its own name; the first run |
| `name` | `.t-name` | 19/24 | 17/23 | 15/20 | A project's name, the words of an empty page |
| `strong`, `body` | `.t-strong`, `.t-body` | 17/23 | 15/20 | 13/18 | Rows, fields, buttons |
| `sub` | `.t-sub` | 15/20 | 13/17 | 12/16 | Second lines |
| `small` | `.t-small` | 13/17 | 13/17 | 11/14 | Times, captions |
| `label` | `.sec` | 15/20 | 13/17 | 11/14 | The word over a group |
| `chat` | `.voice` | 18/25 | 17/25 | 15/22 | Every word of a conversation and the message box |
| `code` | `.mono` | 15/21 | 13/20 | 12/18 | Commands and code |
| `ask` | `.q` | 21/27 | 19/25 | 16/22 | The question |

Code inside a sentence is 0.9 of the words around it on a faint chip.

### Text size

Settings has five steps, 0.89, 1, 1.1, 1.21 and 1.47 times the sizes above; a fresh install is on the second. The
step is kept on the device and grows the whole app at once, sizes, rows and gaps together; the system's own setting
does not move it. An iPad keeps one step for its desk and one for its compact width.

- Swift: `DesignSystem/Theme/TextScale.swift`. A size is a role, or `Font.drawn(size, weight)`; a height that must
  grow is `.grown`. Never a fixed font.
- Web: the step is the `zoom` of `<html>` (`lib/window/textSize.ts`), set before the first paint. What is placed at
  the pointer divides by it.

### Times

A time of day is written the way the device writes it: 24 hours without a leading zero ("8:05"), or the device's
12-hour words ("8:05 AM"). Swift: `Fmt.clock` in `AppRules`; web: `clock` and `plainTime` in `lib/format.ts`, and
`data-halves` on `<html>` where 12-hour times need a wider column. Words that come from the broker ("Every day at
08:00") stay as they were written.
