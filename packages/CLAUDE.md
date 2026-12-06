# packages

pnpm workspace libraries, private, scope `@app`. Shared versions come from `catalog:` in `pnpm-workspace.yaml`.
`mise run //packages:check` (Oxlint with type-aware rules and the import rules in `docs/engineering/structure.md`, Biome for format and CSS, tsc). `@app/ui` is presentational and never imports `@app/client`.
`ui/src`: one component per file under `components/<group>/`, exported from `components/index.ts`; the board kit is
`styles/*.css`, imported in cascade order by `native.css` (`docs/engineering/structure.md`). `styles/theme.css` is the only
stylesheet that writes a color value; every other rule reads one of its variables (`mise run lint colors`).
`protocol/src/gen`, `tokens/tokens.gen.css` and `ui/src/contract.gen.ts` are generated.
