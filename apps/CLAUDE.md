# apps

`client/` (Vite + React, web and desktop frontend), `landing/` (Vite + React, the public landing site, main page at `/` and business page at `/team`: a static
site with its own stylesheet, `docs/product/apps.md`), `desktop/src-tauri/` (Tauri 2, needs WebKitGTK on Linux),
`apple/` (Tuist; macOS only). Screens follow `contract/interaction-contract.md` and `design/components.json`;
navigation stays native per platform.

New code: one screen or view per file, in the feature's folder (`apple/App/Sources/Features/<Name>/`,
`client/src/features/<name>/`), not appended to a `*Screens.swift` (`docs/engineering/structure.md`). In `client`, a feature never
imports another feature: what two share goes in `components/`, `hooks/` or `lib/`, and `app/` uses a feature only
through its `index.ts` (Oxlint enforces it).
