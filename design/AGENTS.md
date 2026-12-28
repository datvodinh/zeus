# design

What every app shares of the design, as data. The design itself is written in `docs/product/design`.

| File | What | Written from it |
| --- | --- | --- |
| `tokens.json` | Colors, sizes, corners, motion (DTCG) | `apps/pwa/packages/tokens/tokens.gen.css`, `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` |
| `avatars.json` | Mochi's hats, colors and items, where each one sits on the head, and what an older look becomes | `looks.gen.ts`, `places.gen.ts`, `Look.gen.swift`, `Places.gen.swift`, `project/projects/icons.gen.go` |
| `kinds.json` | The icons of files, artifacts, pull requests and links, each in two parts | `apps/pwa/packages/ui/src/kinds.gen.ts`, `apps/apple/Shared/Sources/AppRules/Files/KindIcon.gen.swift` |
| `icons.json` | The icon names and colors the broker still takes from apps older than the hats | `project/projects/icons.gen.go` |

`mise run //design:gen` writes all of it (`mise run gen` does too). The written files are committed, and CI fails when
they are out of date.

`tokens.json` has one group, `native`:

- `native.color` is the dark value of each color and `native.light` the light value of the same name: every name needs
  both. `native.accent` holds the five accent choices in both modes, `native.picture` what lies on a picture in
  either, `native.project` the six colors of glass. `tools/lint/colors.mjs` checks the pairs and their contrast.
- `native.phone`, `native.pad` and `native.mac` hold the same sizes for a finger, for an iPad's window and for a
  pointer. The web takes `phone` under 700 px and `mac` from there on.
- `native.motion` holds three springs, Travel, Settle and Snap, and a Fade, as lengths and bounces.

How screens use them: `docs/product/design/design_system/02_colors_and_typography.md` and `03_layout_and_elements.md`.
