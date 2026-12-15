# Foundations

## The look

Flat gray, monochrome, no borders. Hierarchy comes from contrast between a few grays, not from lines, color or
shadow. Glass appears only on chrome. One accent marks where your next tap goes. It is the same system in dark and
in light, on every platform.

## Principles

1. **Flat gray.** Grounds are grays, never pure black, and in dark never pure white. No gradients.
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
| iPhone | `apps/apple` | Four tabs in the floating glass tab bar, one stack each |
| iPad, Mac | `apps/apple` | Sidebar, list and detail, or chat with an inspector. The Mac, and an iPad in a regular width, draw the iPhone sizes at 0.9. An iPad in a compact width is the iPhone |
| Web app, desktop shell | `apps/pwa/app`, `apps/pwa/packages/ui`, `apps/pwa/desktop` | The Mac layout at 700 px and wider, the iPhone layout below |
| Widgets, Live Activity | `apps/apple/Widgets` | Take the accent; follow the system's mode |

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
