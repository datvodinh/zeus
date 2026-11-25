# design

`tokens.json` (DTCG, dark first) and `components.json` (frozen names, props, states). `mise run //design:gen` writes
`packages/tokens/tokens.css`, `apps/apple/Shared/Sources/Tokens/Tokens.swift` and both component contracts.
`fixtures/<Component>/<state>.json` feed Storybook and SwiftUI Previews. `prototype/` is reference, not app code.

The `native` group in `tokens.json` holds the native apps' colours, radii and spacing (from `boards/native.css`);
`apps/apple/README.md` says how screens use them.
