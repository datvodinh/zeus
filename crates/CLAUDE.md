# crates

Cargo workspace (root `Cargo.toml`, edition 2024). `client-core` has no UI or platform dependencies; `ffi`, `wasm` and
the Tauri shell stay thin. `mise run //crates:check` (rustfmt, clippy with the pedantic and perf groups as errors). `cargo xtask apple|wasm|gen`.
`protocol/src/gen` is generated.
