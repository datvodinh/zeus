# apps

One folder per client, each a project of its own: `pwa/` (every web client: the web app, its packages, the Tauri
desktop shell and the Playwright tests, see `pwa/AGENTS.md`), `landing/` (Vite + React, the public landing site, main
page at `/` and business page at `/team`: a static site with its own stylesheet and pnpm lockfile, `docs/product/apps.md`),
`apple/` (Tuist; macOS only). Screens follow `docs/product/interaction-contract.md` and `design/components.json`;
navigation stays native per platform.

New code: one screen or view per file, in the feature's folder (`apple/App/Sources/Features/<Name>/`,
`pwa/app/src/features/<name>/`), not appended to a `*Screens.swift` (`docs/engineering/structure.md`).
