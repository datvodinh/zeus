# Colors and typography

The source is the `native` group of `design/tokens.json`. `mise run gen` writes it to
`apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` and `apps/pwa/packages/tokens/tokens.gen.css`. The values below are copied
from it on 2026-12-06; when they differ, the token file is right.

## Color system

Every color is a token with a dark and a light value, and no screen writes a color.

```mermaid
flowchart LR
  T["design/tokens.json<br/>native.color (dark), native.light, native.accent"] -->|mise run gen| S["Tokens.gen.swift"]
  T -->|mise run gen| C["tokens.gen.css"]
  S --> P["Tokens/Palette.swift<br/>Color(light:dark:), AccentChoice, AppearanceStore"]
  P --> TH["DesignSystem/Theme.swift<br/>Theme.bg, Theme.accent, Theme.overlay(n)"]
  P --> W["Widgets and the Live Activity"]
  TH --> SC["iPhone, iPad and Mac screens"]
  C --> TC["apps/pwa/packages/ui/src/styles/theme.css<br/>data-theme and data-accent on html"]
  TC --> WS["web and desktop screens"]
  L["tools/lint/colors.mjs and SwiftLint theme_colors_only"] -.->|refuse a color written anywhere else| SC
  L -.-> WS
```

- **Tokens.** `native.color` holds the dark values, `native.light` the light value of the same name and
  `native.accent` the five accent choices in both modes. Swift pairs them in `Theme` with `Color(light:dark:)`, so a
  view reads `Theme.bg` and the mode on screen picks. The web maps them to variables in `styles/theme.css` under
  `[data-theme="dark"]` and `[data-theme="light"]`. A faint fill is `Theme.overlay(n)` or
  `rgb(var(--ov) / calc(N% * var(--ovk)))`: white at N in dark, black at half of N in light.
- **Light is bright.** In light the page (`bg`) is white, raised surfaces step down in pale grays (`bg-2` to
  `bg-4`), and text keeps WCAG AA on all of them: `text-2` and even the quiet `text-3` are at least 4.5 to 1 on
  `bg`, `bg-2` and `bg-3`. `tools/lint/colors.mjs` checks it, and `AppearanceTests` checks on the iPhone that
  Projects and a chat are bright in light.
- **The phone's grounds.** The iPhone and the iPad draw `Theme.bg` to `Theme.bg4` from `phone-bg` to `phone-bg-4`
  (Dat, 2026-12-21: the dark background "should be black", and light needs "better contrast"): a pure black page in
  dark under cards in the system's grays, and in light a soft gray page under white cards. The Mac and the web keep
  `bg` to `bg-4` until they take the same look. The lint holds the phone's grounds to the same contrast.
- **Glass, fades and shadows in light.** Bars, menus and floating panels use `Theme.glass`: the system's Liquid
  Glass, with 5% gray in light so it has an edge on the white page (nothing in dark). Scroll-edge fades are made
  from `Theme.bg`, so they fade to white. `Theme.shadow` is a third as strong in light. On the web the glass is the
  page's white at 72% and shadows are halved (`--glass`, `--shk`).

### Grounds and text

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `bg` | `#161618` | `#ffffff` | The page |
| `bg-2` | `#232326` | `#f5f5f7` | Raised surface: groups, cards |
| `bg-3` | `#2f2f33` | `#eeeef2` | Surface on a raised surface |
| `bg-4` | `#3a3a40` | `#e4e4e9` | The highest step |
| `phone-bg` | `#000000` | `#f5f5f7` | The page on iPhone and iPad |
| `phone-bg-2` | `#1c1c1e` | `#ffffff` | Cards and groups on iPhone and iPad |
| `phone-bg-3` | `#2c2c2e` | `#ececf0` | Chips and wells on a card, on iPhone and iPad |
| `phone-bg-4` | `#3a3a3c` | `#e4e4e9` | The highest step on iPhone and iPad |
| `text` | `#f5f5f7` | `#111113` | Words |
| `text-2` | `#ebebf5` at 62% | `#3c3c43` at 90% | Second line, meta |
| `text-3` | `#ebebf5` at 34% | `#3c3c43` at 80% | Quiet text |
| `text-4` | `#ebebf5` at 18% | `#3c3c43` at 36% | Placeholders, disabled |
| `sep` | `#545458` at 55% | `#3c3c43` at 22% | The hairline between rows |
| `code` | `#1e1e21` | `#f5f5f7` | Code block ground |
| `terminal` | `#0c0c0d` | `#f5f5f7` | Terminal ground |
| `always-bg`, `always-text` | `#161618`, `#f5f5f7` | the same | Full Screen and Control, which stay dark |

In dark never pure white for a ground, and pure black only for the phone's page (`phone-bg`). The Mac adds `mac-inspector`, `mac-group`, `mac-row-on`
and `mac-line`; cover art uses the five `art-*` grays; fills (`fill`, `fill-3`, `fill-4`), switches, `tint`, `dim`,
`overlay` and `shadow` are in the token file.

### The accent

- **The accent** (`Theme.accent` with `Theme.onAccent` on it; `--accent` and `--on-accent`) colors what waits for you
  (the needs-you tag, counts, the jump capsule, the agenda block) and the one main action: the main button of a
  screen or sheet (`.pillPrimaryLarge`, `.btnl.pri`, `.mbtn.pri`), Send when there is something to send, and the
  recommended row of a question until it is answered. It is never a confirmation's Allow, a state, a toggle, a small
  or second button, or anything destructive. Default is white in dark and near-black in light; Mint, Sage, Rose and
  Sand are the only other choices.

| Accent | Dark | Light |
| --- | --- | --- |
| Default | `#fafafa` | `#18181b` |
| Mint | `#9be3cc` | `#17735e` |
| Sage | `#b9dc9c` | `#3f7330` |
| Rose | `#f4a9bc` | `#b03058` |
| Sand | `#e5d5b3` | `#766443` |
| Ink on the accent | `#0a0a0b` | `#ffffff` |

- **Your message is the accent.** Your bubble is the accent with its ink words (white with dark words in dark,
  near-black with white words in light, or the accent you picked), on iPhone, Mac and web; a quoted reply in it is
  the ink at 85%.

### Color that means something

The interface is monochrome. These are the only colors with a meaning, and nothing else may use them:

| Token | Dark | Light | Only for |
| --- | --- | --- | --- |
| `danger` | `#ff453a` | `#d70015` | The failed mark, destructive text, deny and errors |
| `git-open` | `#3fb950` | `#1a7f37` | An open pull request |
| `git-merged` | `#a371f7` | `#8250df` | A merged pull request |
| `git-closed` | `#ff453a` | `#d70015` | A closed pull request |
| `diff-added`, `diff-removed` | green and red at 16% | green at 14%, red at 12% | Lines in a diff |

A project may carry an icon in one of seven colors (`design/icons.json`: amber, blue, green, violet, rose, teal,
gray). They mark which project, never a state.

### Appearance

- **Appearance** is a group under Text size in the Mac's Settings window (`Features/Settings/AppearanceRows.swift`)
  and in the web's Settings, under Text size (`features/settings/Appearance.tsx`): System, Dark or Light in a segmented control (System by default), then five
  swatches. On the iPhone and the iPad it is the Account sheet's Look card (`Features/Settings/AccountLook.swift`):
  System, Light and Dark as three small phones drawn in that mode, the chosen one ringed, then the swatches and Text
  size. A choice applies at once with a 0.2 s cross-fade and moves nothing.
- **Kept on the device, like Text size.** The Apple apps keep `appearance` and `accent` in `UserDefaults` (the App
  Group on iPhone and iPad, so the widgets and the Live Activity read the accent; they follow the system's mode). The
  web keeps them in `localStorage`, and a script in `index.html` puts them on `<html>` before the first paint.
  Nothing is sent to the broker, nothing is in the contract, and nothing is shared between people, workspaces or
  devices.
- **Always dark:** Full Screen and Control on its side, and the Mac's screen window (`.alwaysDark()`), because a
  desktop picture is content. What sits on a picture keeps its colors in light too: a screen tag (`ScreenTag`) and the
  picture in picture tile's glyphs use the on-picture ink (`Theme.onPicture`), never `Theme.text`.

### Checks

- **Checks.** `tools/lint/colors.mjs` (lane `colors` of `mise run lint`) keeps the token table's contrast in both
  modes (text 12 to 1 and text-2 4.5 to 1 on the three grounds; every accent 5 to 1 on the page and its label 5.7 to
  1 on it) and refuses a hex value, `rgb(...)`, `.white`, `.black` or `Color(red:)` outside `Theme.swift`,
  `Palette.swift`, `theme.css` and generated files. SwiftLint's `theme_colors_only` says the same on the Mac.
  `e2e/apple/Tests/Appearance` and `apps/pwa/e2e/tests/appearance.spec.ts` check that a change moves no frame and is kept,
  and take the review pictures in dark and light; the Mac's picture run (`e2e/apple/mac/pictures.py`) takes every board
  in both.

## Typography

- **Words** are the system font: SF Pro on Apple platforms, the system UI font with an Inter fallback on the web
  (`--font`).
- **Geist Mono** (`apps/apple/App/Resources/Fonts`, OFL; `--mono` on the web) is only for numbers that change,
  commands and code.
- **SF Pro Rounded** in medium is the coordinator's voice: its answers to you and its notes in a thread, and nothing
  else (design system 73, [Coordinator voice](04_components_and_assets.md#chat-and-thread-parts)). It is the
  system's own rounded design, so the app ships no font for it. iPhone and iPad first; the Mac and the web follow
  once Dat has tried it.
- There are no large titles in the apps: a title sits centered in the nav row.

### Type scale

Sizes are in points on the iPhone (`Theme.F` in `apps/apple/Shared/Sources/DesignSystem/Theme.swift`) and the
same in pixels on the phone web layout (`apps/pwa/packages/ui/src/styles/type.css`). An iPad in a regular width draws the iPhone sizes at 0.9
(`DesignSystem/TextScale.swift`), in the Mac's window layout (Dat, 2026-12-15: "It should have the same layout as
desktop"). The Mac and the wide web draw the pointer desk's sizes, where body text is 13 and the chat's is 15
([Scale](01_foundations.md#scale)). An iPad in a compact width is the iPhone, at its sizes.

| Style | Size | Weight | Web class | Use |
| --- | --- | --- | --- | --- |
| Large title | 34 | Bold | `.t-lt` | Welcome and first-run boards only |
| Title 1 | 28 | Bold | `.t-t1` | |
| Title 2 | 22 | Bold | `.t-t2` | |
| Title 3 | 20 | Semibold | `.t-t3` | Section titles |
| Chat | 18 on iPhone (21 on an iPad's desk), 3 between lines | Medium (the coordinator's: Rounded semibold) | | Every word in a chat: the coordinator, an agent, you, the composer |
| Headline, name | 17 | Semibold | `.t-hl` | Row and card names |
| Body | 17 | Regular | `.t-body` | |
| Callout | 16 | Regular | `.t-cal` | Buttons are 16 semibold |
| Subhead, status | 14 | Regular | `.t-sub` (15 on the web) | Status lines, Inbox meta |
| Footnote | 13 | Regular | `.t-fn` | Card meta |
| Header | 13 | Semibold | | Group headers, section labels |
| Caption | 12 | Regular | `.t-c1` | |
| Caption 2 | 11 | Semibold | `.t-c2` | |
| Mono | 15 | Regular | | Commands in a row |
| Code | 13.5 | Regular | | Code blocks |
| Amount | 48 mono | Semibold | | The number in an approval's hero |

- **Chat text sits close.** A message is read like a message, not a page: chat text is one size, 18 on iPhone
  with 3 between lines, about 1.33 (`Theme.chatSize`; Dat, 2026-12-21: the 21 it was "is very big, make it smaller",
  then 17 beside the new bubbles read small; it draws at 19 at the default Text size step), 21 on an iPad's desk, which draws it at 19 like the Mac, and the desktop web
  layout is 17/23: the coordinator's and an agent's words, your message and the composer. Code in a line is Geist
  Mono three points under the words around it (two on the Mac), so it stands no taller than them, and a thread's or
  a pull request's pill in a line is four under them (`Theme.pillSize`: 14 on iPhone, 17 elsewhere; the pill 22
  tall on iPhone, 26 elsewhere). On iPhone and iPad the weights are a step up (2026-12-22): chat text in SF is medium,
  the coordinator's words in SF Pro Rounded are semibold, and bold is one step heavier than the text it sits in; the
  Mac and the web keep regular. Small secondary text, the notes under a line and the captions, is never under 14
  and never lighter than medium on iPhone and iPad (`Font.small`, `Theme.F.footnote` and its neighbours). A message
  sent on is quoted, not said: on the Mac and the web 13 in its opened bubble (design system 68). The Text size setting still scales all of it from these defaults; a step you chose
  is kept.

### Text size

Account > Text size has five steps mapped to Dynamic Type (`.large`, `.xLarge` by default, `.xxLarge`, `.xxxLarge`,
`.accessibility1`). It is stored on the device and applied at the root, so the whole app follows at once and the
system setting does not move it. An iPad keeps one step for its desk and one for its compact width, so each layout
opens on its own default. Row heights, cover heights and columns grow with it. From `.xxxLarge` up, covers are
one column and Deny and Approve stack. Code: `DesignSystem/TextScale.swift`; write a size with `Font.scaled(size:)`
or `Theme.mono`, never a fixed font.

The web has the same row above Appearance (`features/settings/TextSize.tsx`): a small A, five steps, a large A, with
the second step by default. A step is the iPhone's size over its default (0.89, 1, 1.1, 1.21, 1.47), set as `zoom` on
`<html>` (`lib/textSize.ts`), so every size, row and gap grows together; it is kept in `localStorage` and
`index.html` applies it before the first paint, like Appearance. Clicks keep their targets in Chrome, Safari and
Firefox at every step; what is placed at the pointer (the glass menu) divides by the zoom (spike S2 of the
web-catches-up project).
