# pwa

Every web client in one pnpm workspace (`pnpm-workspace.yaml` here; shared versions come from its `catalog:`):
`app/` (Vite + React, the web app and PWA), `packages/` (libraries, private, scope `@app`),
`desktop/src-tauri/` (Tauri 2 shell, needs WebKitGTK on Linux: its own Server page in `server/`, then the chosen broker's web build; `cargo test -p desktop` in `apps/shared`) and `e2e/` (Playwright on real brokers, `mise run e2e:web`).
`mise run //apps/pwa:check` (Oxlint with type-aware rules and the import rules in `docs/engineering/structure.md`, Biome for format and CSS, tsc).
In `app/`, a feature never imports another feature: what two share goes in `components/`, `hooks/` or `lib/`, and
`src/app/` uses a feature only through its `index.ts` (Oxlint enforces it). `@app/ui` is presentational and never imports `@app/client`.
`packages/ui/src`: one component per file under `components/<group>/`, exported from `components/index.ts`; the board kit is
`styles/*.css`, imported in cascade order by `native.css` (`docs/engineering/structure.md`). `styles/theme.css` is the only
stylesheet that writes a color value; every other rule reads one of its variables (`mise run lint colors`).
`packages/protocol/src/gen`, `packages/tokens/tokens.gen.css` and `packages/ui/src/contract.gen.ts` are generated.

```sh
mise run //apps/pwa:install         # pnpm install
mise run //apps/pwa:check           # wasm core, Oxlint, Biome, tsc, Vitest
mise run //apps/pwa:test            # Vitest over the web app and its packages
mise run //apps/pwa/app:dev         # the web app's dev server
mise run //apps/pwa/app:build       # build the web app
mise run //apps/pwa/desktop:build   # build the Tauri shell (needs WebKitGTK on Linux)
```
