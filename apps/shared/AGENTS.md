# shared

The Rust code every client app links: one Cargo workspace (`Cargo.toml` here, edition 2024; the Tauri shell in
`../pwa/desktop/src-tauri` is a member). Run cargo from this folder. `client-core` has no UI or platform dependencies; `ffi`, `wasm` and
the Tauri shell stay thin. `mise run //apps/shared:check` (rustfmt, clippy with the pedantic and perf groups as errors). `cargo xtask apple|wasm|gen`.
`protocol/src/gen` is generated.

```sh
mise run //apps/shared:check   # rustfmt, clippy, then the tests
mise run //apps/shared:test    # unit tests and the core's integration tests (cargo nextest)
```


