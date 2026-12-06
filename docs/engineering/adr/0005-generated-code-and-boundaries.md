# 0005. Generated source is committed; boundaries are enforced by tools

Status: accepted, 2026-11-23

## Decision
Generated source (proto, sqlc, tokens, component contracts) is committed so reviewers and agents see it. `mise run gen`
regenerates everything and CI fails on any diff (`mise run gen:verify`). Binaries (XCFramework, wasm) are build
artifacts and never committed.

Import boundaries are checked in CI, not in review:
- Go (depguard in `services/.golangci.yml`): only `internal/broker/lease` imports `vault`; `internal/harness` never
  imports broker or daemon packages; the daemon never imports broker packages; `placement`, `policy` and `cronexpr`
  are pure (no `net`, `os`, `database/sql`, `store`).
- TypeScript (Oxlint `no-restricted-imports` in `.oxlintrc.json`; Biome until 2026-11-30): `@app/ui` never imports
  `@app/client`.
- Rust: client-core has no UI, Tauri or platform crates; `cargo deny` checks licences and duplicates.
