# 0003. The product name lives only in product.json

Status: accepted, 2026-11-23

## Decision
No module, crate, package, target or binary carries the product name. Binaries are `broker`, `coordinator`, `daemon`;
crates `protocol`, `client-core`, `ffi`, `wasm`, `xtask`; npm packages `@app/*` (private); Swift targets `App`, `Widgets`
and package `Shared`. `product.json` holds the display name, Go module path, bundle ID prefix and registry path, and
`mise run rename` applies them.

## Why
A rename touches one file, and code reads the same whatever the product is called.
