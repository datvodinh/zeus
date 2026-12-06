# 0004. One Rust client core for every app

Status: accepted, 2026-11-23

## Decision
`crates/client-core` owns the socket, reconnect, replay since a seq, folding events into state (by seq, merged by id),
the offline store, the approvals queue and view models. It is exposed three ways: UniFFI for SwiftUI (`crates/ffi`),
wasm-bindgen for the browser (`crates/wasm`) and Tauri commands on Windows and Linux (`apps/desktop/src-tauri`).
`@app/client` gives React one API over the wasm and Tauri backends.

## Why
The iPhone, Mac, web and desktop apps show the same state from the same code. Golden streams in `proto/testdata` test
the fold once. Navigation, sheets and toolbars stay native per platform.

## Update (2026-11-25)
Built: UniFFI for Swift and wasm for the browser. The Tauri shell exposes only `core_version` and runs the wasm
build like the web app. See `docs/product/apps.md` and `docs/engineering/gaps.md`.
