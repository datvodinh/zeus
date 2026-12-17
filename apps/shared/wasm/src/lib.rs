//! Browser surface of client-core. `cargo xtask wasm` writes apps/pwa/packages/client/wasm.
//! Views cross the boundary as JSON strings; `@app/client` parses them into typed objects.

use wasm_bindgen::prelude::*;

/// Version of the shared core.
#[wasm_bindgen(js_name = coreVersion)]
pub fn core_version() -> String {
    client_core::version().to_owned()
}

/// What an app draws for a version's entry, as JSON: read once here so every app draws the same.
#[wasm_bindgen(js_name = artifactBody)]
pub fn artifact_body(kind: &str, entry: &str, text: &str) -> String {
    json(&client_core::artifact_body(kind, entry, text))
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
    /// A thread's steps list: what `thread.steps` paged, with the live steps of its stream.
    pub fn steps(&self, thread: &str) -> String {
        json(&self.0.steps(thread))
    }
    /// Folds one `thread.steps` page (the `Steps` result as protojson).
    #[wasm_bindgen(js_name = addSteps)]
    pub fn add_steps(&mut self, thread: &str, page: &str) -> Result<(), JsError> {
        self.0
            .add_steps_json(thread, page)
            .map_err(|e| JsError::new(&e.to_string()))
    }
    pub fn threads(&self, project: &str) -> String {
        json(&self.0.threads(project))
    }
    pub fn pulls(&self, project: &str) -> String {
        json(&self.0.pulls(project))
    }
    /// The project's artifacts, newest first.
    pub fn artifacts(&self, project: &str) -> String {
        json(&self.0.artifacts(project))
    }
    /// One artifact's newest record; null when this client does not have it.
    pub fn artifact(&self, project: &str, name: &str) -> String {
        json(&self.0.artifact(project, name))
    }
    /// An artifact's comments and pins; `present` is the JSON list of anchors the version on screen has.
    #[wasm_bindgen(js_name = artifactComments)]
    pub fn artifact_comments(&self, project: &str, name: &str, present: &str) -> String {
        let present: Vec<String> = serde_json::from_str(present).unwrap_or_default();
        json(&self.0.artifact_comments(project, name, &present))
    }
    pub fn inbox(&self) -> String {
        json(&self.0.inbox())
    }
    pub fn fleet(&self) -> String {
        json(&self.0.fleet())
    }
    /// The projects deleted so far, as a JSON list of ids.
    #[wasm_bindgen(js_name = removedProjects)]
    pub fn removed_projects(&self) -> String {
        json(&self.0.removed_projects())
    }
}

fn json<T: serde::Serialize>(v: &T) -> String {
    serde_json::to_string(v).unwrap_or_else(|_| "null".to_owned())
}

/// A new recovery phrase from sixteen random bytes (`crypto.getRandomValues`).
#[wasm_bindgen(js_name = phraseNew)]
pub fn phrase_new(random: &[u8]) -> Result<String, JsError> {
    client_core::backup::phrase_new(random).map_err(|e| JsError::new(&e.to_string()))
}

/// Whether the words are a whole recovery phrase.
#[wasm_bindgen(js_name = phraseOk)]
pub fn phrase_ok(words: &str) -> bool {
    client_core::backup::phrase_ok(words)
}

/// Up to three words of the list that start with the letters typed.
#[wasm_bindgen(js_name = phraseSuggest)]
pub fn phrase_suggest(prefix: &str) -> Vec<String> {
    client_core::backup::phrase_suggest(prefix)
}

/// The public half of the key a phrase makes, base64.
#[wasm_bindgen(js_name = backupPublicKey)]
pub fn backup_public_key(words: &str) -> Result<String, JsError> {
    client_core::backup::public_key(words).map_err(|e| JsError::new(&e.to_string()))
}

/// Whether the phrase opens a backup's data key.
#[wasm_bindgen(js_name = backupOpens)]
pub fn backup_opens(words: &str, project: &str, sealed_key: &[u8]) -> bool {
    client_core::backup::opens(words, project, sealed_key)
}

/// A backup's data key, opened with the phrase and sealed for the computer that restores.
#[wasm_bindgen(js_name = backupRestoreKey)]
pub fn backup_restore_key(
    words: &str,
    project: &str,
    machine: &str,
    sealed_key: &[u8],
    box_key: &[u8],
    random: &[u8],
) -> Result<Vec<u8>, JsError> {
    client_core::backup::restore_key(words, project, machine, sealed_key, box_key, random)
        .map_err(|e| JsError::new(&e.to_string()))
}

#[cfg(test)]
#[path = "lib_test.rs"]
mod tests;
