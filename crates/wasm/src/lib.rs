//! Browser surface of client-core. `cargo xtask wasm` writes packages/client/wasm.
//! Views cross the boundary as JSON strings; `@app/client` parses them into typed objects.

use wasm_bindgen::prelude::*;

/// Version of the shared core.
#[wasm_bindgen(js_name = coreVersion)]
pub fn core_version() -> String {
    client_core::version().to_owned()
}

/// Folded state for one signed-in client.
#[wasm_bindgen]
pub struct Core(client_core::Core);

impl Default for Core {
    fn default() -> Self {
        Self::new()
    }
}

#[wasm_bindgen]
impl Core {
    #[wasm_bindgen(constructor)]
    pub fn new() -> Self {
        Self(client_core::Core::new())
    }

    /// Folds one stream event (protojson). Returns the changed stream, or undefined for a duplicate.
    pub fn ingest(&mut self, json: &str) -> Result<Option<String>, JsError> {
        self.0
            .ingest_json(json)
            .map_err(|e| JsError::new(&e.to_string()))
    }

    #[wasm_bindgen(js_name = markLoaded)]
    pub fn mark_loaded(&mut self, stream: &str) {
        self.0.mark_loaded(stream);
    }

    #[wasm_bindgen(js_name = dropStream)]
    pub fn drop_stream(&mut self, stream: &str) {
        self.0.drop_stream(stream);
    }

    /// `[{stream, sinceSeq}]` as JSON.
    pub fn cursors(&self) -> String {
        let v: Vec<_> = self
            .0
            .cursors()
            .into_iter()
            .map(|(s, q)| serde_json::json!({"stream": s, "sinceSeq": q.to_string()}))
            .collect();
        serde_json::Value::Array(v).to_string()
    }

    pub fn chat(&self, project: &str) -> String {
        json(&self.0.chat(project))
    }
    pub fn thread(&self, id: &str) -> String {
        json(&self.0.thread(id))
    }
    pub fn threads(&self, project: &str) -> String {
        json(&self.0.threads(project))
    }
    pub fn pulls(&self, project: &str) -> String {
        json(&self.0.pulls(project))
    }
    pub fn inbox(&self) -> String {
        json(&self.0.inbox())
    }
    pub fn fleet(&self) -> String {
        json(&self.0.fleet())
    }
}

fn json<T: serde::Serialize>(v: &T) -> String {
    serde_json::to_string(v).unwrap_or_else(|_| "null".to_owned())
}
