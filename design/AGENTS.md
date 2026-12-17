# design

`tokens.json` (DTCG, dark first) and `components.json` (frozen names, props, states). `mise run //design:gen` writes
`apps/pwa/packages/tokens/tokens.gen.css`, `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` and both component contracts.
`boards/` is reference, not app code.

`icons.json` is the shared project icon set and palette (contract v1.22): neutral keys on the wire, mapped to an SF
Symbol and a Lucide icon. `mise run //design:gen` writes `apps/pwa/packages/ui/src/project-icons.gen.ts`,
`apps/apple/Shared/Sources/Components/ProjectLook.gen.swift` and the broker's key check
(`project/projects/icons.gen.go`), each with the same id-hash fallback.

The `native` group in `tokens.json` holds the apps' colours, radii and spacing (from `boards/native.css`):
`native.color` is the dark value of each colour, `native.light` the light value of the same name (every name needs
both), and `native.accent` the five accent choices in both modes. `tools/lint/colors.mjs` checks the pairs and their
contrast. `native.motion` holds the lengths of the four motions (Fade, Move, Panel in and out), written as seconds
for Swift and as CSS times for the web. `apps/apple/README.md` and `docs/product/design/design_system/02_colors_and_typography.md` (Color system) say how screens use them.
