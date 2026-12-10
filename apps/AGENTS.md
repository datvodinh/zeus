# apps

One folder per client, each a project of its own: `pwa/` (every web client: the web app, its packages, the Tauri
desktop shell and the Playwright tests, see `pwa/AGENTS.md`), `landing/` (Vite + React, the public landing site, main
page at `/` and business page at `/team`: a static site with its own stylesheet and pnpm lockfile, `docs/product/apps.md`),
`apple/` (Tuist; macOS only). Screens follow `docs/product/interaction-contract.md` and `design/components.json`;
navigation stays native per platform.

New code: one screen or view per file, in the feature's folder (`apple/App/Sources/Features/<Name>/`,
`pwa/app/src/features/<name>/`), not appended to a `*Screens.swift` (`docs/engineering/structure.md`).

```sh
mise run //apps/landing:install   # pnpm install
mise run //apps/landing:check     # lint and type-check
mise run //apps/landing:dev       # the site's dev server
mise run //apps/landing:build     # build the site
mise run //apps/landing:deploy    # build and put it on Cloudflare (wrangler login or CLOUDFLARE_API_TOKEN)
mise run //apps/apple:gen         # Swift wire types from proto/ into Shared/Sources/Wire/gen
mise run //apps/apple:core        # CoreFFI.xcframework and Swift bindings from apps/shared/ffi
mise run //apps/apple:open        # build the core, generate the Xcode project and open it
mise run //apps/apple:test        # tuist test App: iPhone UI tests (-- --device "iPad Pro 13-inch (M4)"); never AppMac
mise run //apps/apple:lint        # swift format check and SwiftLint over the hand-written Swift
mise run //apps/apple:format      # rewrite the hand-written Swift with swift format and SwiftLint's fixes
```
