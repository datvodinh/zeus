# packages

pnpm workspace libraries, private, scope `@app`. Shared versions come from `catalog:` in `pnpm-workspace.yaml`.
`mise run //packages:check` (Biome, tsc, Vitest). `@app/ui` is presentational and never imports `@app/client`.
`protocol/src/gen`, `tokens/tokens.css` and `ui/src/contract.gen.ts` are generated.
