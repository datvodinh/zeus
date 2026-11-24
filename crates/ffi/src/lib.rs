//! UniFFI surface for Swift. `cargo xtask apple` builds the XCFramework and bindings.
//! Swift owns the socket and hands every stream event (protojson) to [`Core`]; views come back as records.

use std::sync::Mutex;

use client_core::view::{ChatView, FleetView, InboxView, ThreadView, ThreadVm};

uniffi::setup_scaffolding!();

/// Version of the shared core.
#[uniffi::export]
pub fn core_version() -> String {
    client_core::version().to_owned()
}

#[derive(Debug, uniffi::Error)]
pub enum CoreError {
    BadEvent { message: String },
}

impl std::fmt::Display for CoreError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            CoreError::BadEvent { message } => f.write_str(message),
        }
    }
}

impl std::error::Error for CoreError {}

/// Where a stream stands, for resubscribing after a reconnect.
#[derive(uniffi::Record)]
pub struct Cursor {
    pub stream: String,
    pub since_seq: u64,
}

/// Folded state for one signed-in client. Safe to call from any thread.
#[derive(uniffi::Object, Default)]
pub struct Core(Mutex<client_core::Core>);

#[uniffi::export]
impl Core {
    #[uniffi::constructor]
    pub fn new() -> Self {
        Self::default()
    }

    /// Folds one stream event (protojson). Returns the changed stream, or nil for a duplicate.
    pub fn ingest(&self, json: String) -> Result<Option<String>, CoreError> {
        self.core()
            .ingest_json(&json)
            .map_err(|e| CoreError::BadEvent {
                message: e.to_string(),
            })
    }

    pub fn mark_loaded(&self, stream: String) {
        self.core().mark_loaded(&stream);
    }

    pub fn drop_stream(&self, stream: String) {
        self.core().drop_stream(&stream);
    }

    pub fn cursors(&self) -> Vec<Cursor> {
        self.core()
            .cursors()
            .into_iter()
            .map(|(stream, since_seq)| Cursor { stream, since_seq })
            .collect()
    }

    pub fn chat(&self, project: String) -> ChatView {
        self.core().chat(&project)
    }

    pub fn thread(&self, id: String) -> ThreadView {
        self.core().thread(&id)
    }

    pub fn threads(&self, project: String) -> Vec<ThreadVm> {
        self.core().threads(&project)
    }

    pub fn inbox(&self) -> InboxView {
        self.core().inbox()
    }

    pub fn fleet(&self) -> FleetView {
        self.core().fleet()
    }
}

impl Core {
    fn core(&self) -> std::sync::MutexGuard<'_, client_core::Core> {
        self.0
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
    }
}
