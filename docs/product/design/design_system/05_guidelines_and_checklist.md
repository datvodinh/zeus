# Guidelines and checklist

## Building a screen

### Apple apps

- Build from the design system's parts (`apps/apple/Shared/Sources/DesignSystem`; the list is in
  `apps/apple/README.md`, Look): `Group2`, `Header`, `Cell`, `PickCell`, `ToggleCell` and `.boardForm()` for lists
  and forms, `PillButtonStyle` for actions, `Chip`, `Badge` and `ScreenTag` for small parts, `Page`, `.screen()` and
  `.sheetStyle()` for pages and sheets.
- Colors are `Theme.*`, radii `Theme.R`, spacing `Theme.S`, type `Theme.F` or `Font.scaled(size:)`.
- Never write `.white`, `.black`, `Color(red:)` or `Color(hex:)` outside `Theme.swift`. SwiftLint
  (`theme_colors_only`) and `mise run lint colors` refuse it.

### Web app and desktop shell

- Components come from `@app/ui`; styles are the classes in `apps/pwa/packages/ui/src/styles`.
- Colors are the CSS variables of `styles/theme.css` (`--accent`, `--on-accent`, the overlay
  `rgb(var(--ov) / calc(N% * var(--ovk)))`). Never a hex value or `rgb(...)` in a component.
- At 700 px and wider copy the Mac board; below, the iPhone board. Copy, don't adapt (owner, 2026-12-07): the
  sidebar, the pane with the Overview, the Settings window and the page names are the Mac's, and a page inside the
  pane draws its iPhone layout as the Mac's pane does. The wide window's styles are `apps/pwa/app/src/app/mac/*.css`.

### Both

- Start from the board for the screen (`design/boards`). A screen with no board gets an HTML
  prototype first, reviewed before app code.
- A change to a token or a component contract is one pull request: edit `design/`, run `mise run gen`, update every
  platform.
- A change to what a screen holds or to its states is a change to `docs/product/interaction-contract.md` first.

## Do and don't

| Do | Don't |
| --- | --- |
| Separate surfaces by their gray | Draw a border or a divider box |
| Use the accent for what waits for you and for the one main button | Use the accent for Allow, a toggle, a state, a small or second button, or anything destructive |
| Show progress as the three dots | Use a spinner, `ProgressView`, or the word "Thinking" |
| Keep red for failed and destructive | Color a state, a tag or a chart |
| Use glass on bars, menus and floating panels | Put content on glass |
| Use a card for something recognized by sight, a list for uniform rows | Wrap uniform rows in cards |
| Let the control speak | Add helper or description text |
| Draw an icon plain, in the color of its words | Put an icon on a tile, a disc or a circle, or inside a bordered shape |
| Reserve the space live data will fill | Let a row, a bubble or a bar move when data arrives |
| Use the platform's navigation, sheets and window chrome | Draw your own tab bar, traffic lights or menu bar |
| Put machine and harness names in Details and Settings | Name a machine or a harness in a chat or a list |

## Checklist before review

- [ ] The screen matches its board in dark and in light.
- [ ] No color, radius or font is written in the screen; `mise run lint colors` passes.
- [ ] One main button at most, and it is the accent.
- [ ] No helper text, no borders, no icon beside a label, no icon on a tile or inside a shape.
- [ ] Loading, empty, offline and error states exist ([states](06_interaction_and_states.md#screen-states)).
- [ ] Nothing moves when live data arrives, when a row opens, or when the appearance changes.
- [ ] It holds at the largest text size: nothing clipped, Deny and Approve stack.
- [ ] Motion holds still under Reduce Motion.
- [ ] On the web it works at both sides of 700 px.
- [ ] Components and names match `design/components.json`.
- [ ] The e2e test that drives the screen ships with it.
