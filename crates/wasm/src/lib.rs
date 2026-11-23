//! Browser surface of client-core. `cargo xtask wasm` writes packages/client/wasm.

use wasm_bindgen::prelude::*;

/// Version of the shared core.
#[wasm_bindgen(js_name = coreVersion)]
pub fn core_version() -> String {
    client_core::version().to_owned()
}
