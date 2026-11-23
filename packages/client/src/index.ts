// Scaffold only. P1 picks the backend at runtime: the wasm build of client-core
// (packages/client/wasm, from `cargo xtask wasm`) or Tauri commands on desktop.

export type Backend = "wasm" | "tauri";

export function detectBackend(): Backend {
  return typeof globalThis !== "undefined" && "__TAURI_INTERNALS__" in globalThis ? "tauri" : "wasm";
}
