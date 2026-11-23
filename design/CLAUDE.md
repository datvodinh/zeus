# design

`tokens.json` (DTCG, dark first) and `components.json` (frozen names, props, states). `mise run //design:gen` writes
`packages/tokens/tokens.css`, `apps/apple/Shared/Sources/Tokens/Tokens.swift` and both component contracts.
`fixtures/<Component>/<state>.json` feed Storybook and SwiftUI Previews. `prototype/` is reference, not app code.
