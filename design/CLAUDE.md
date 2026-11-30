# design

`tokens.json` (DTCG, dark first) and `components.json` (frozen names, props, states). `mise run //design:gen` writes
`packages/tokens/tokens.gen.css`, `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` and both component contracts.
`fixtures/<Component>/<state>.json` is the place for per-state sample data (empty today). `prototype/` is reference, not app code.

`icons.json` is the shared project icon set and palette (contract v1.22): neutral keys on the wire, mapped to an SF
Symbol and a Lucide icon. `mise run //design:gen` writes `packages/ui/src/project-icons.gen.ts`,
`apps/apple/Shared/Sources/Components/ProjectLook.gen.swift` and the broker's key check
(`services/internal/project/projects/icons.gen.go`), each with the same id-hash fallback.

The `native` group in `tokens.json` holds the native apps' colours, radii and spacing (from `boards/native.css`);
`apps/apple/README.md` says how screens use them.
