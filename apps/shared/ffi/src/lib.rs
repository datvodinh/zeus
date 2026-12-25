//! `UniFFI` surface for Swift. `cargo xtask apple` builds the `XCFramework` and bindings.
//! Swift owns the socket and hands every stream event (protojson) to [`Core`]; views come back as records.
// Exported functions take owned values: that is the shape UniFFI generates the Swift bindings from.
#![allow(clippy::needless_pass_by_value)]

use std::sync::Mutex;

use client_core::view::{
    ArtifactBodyVm, ArtifactCommentsVm, ArtifactVm, ChatView, FleetView, InboxView, PullVm,
    StepsView, ThreadView, ThreadVm,
};

uniffi::setup_scaffolding!();

/// How many steps one `thread.steps` asks for.
#[uniffi::export]
pub const fn steps_page() -> i32 {
    client_core::view::STEPS_PAGE
}

/// Version of the shared core.
#[uniffi::export]
pub fn core_version() -> String {
    client_core::version().to_owned()
}

/// What an app draws for a version's entry (deck, table, chart, diagram, media, or a doc's sections), read once
/// here so every app draws the same.
#[uniffi::export]
pub fn artifact_body(kind: String, entry: String, text: String) -> ArtifactBodyVm {
    client_core::artifact_body(&kind, &entry, &text)
}

#[derive(Debug, uniffi::Error)]
pub enum CoreError {
    BadEvent { message: String },
    Backup { message: String },
}

impl std::fmt::Display for CoreError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::BadEvent { message } | Self::Backup { message } => f.write_str(message),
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

    /// The folded state as JSON for the disk cache; each stream keeps its newest `per_stream` events.
    pub fn snapshot(&self, per_stream: u32) -> String {
        let kept = self.core().keep(per_stream as usize);
        kept.json()
    }

    /// Loads a snapshot from the disk cache into this (empty) core. False when it can't be read.
    pub fn restore(&self, json: String) -> bool {
        self.core().restore(&json)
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

    /// A thread's steps list: what `thread.steps` paged, with the live steps of its stream.
    pub fn steps(&self, thread: String) -> StepsView {
        self.core().steps(&thread)
    }

    /// Folds one `thread.steps` page (the `Steps` result as protojson).
    pub fn add_steps(&self, thread: String, json: String) -> Result<(), CoreError> {
        self.core()
            .add_steps_json(&thread, &json)
            .map_err(|e| CoreError::BadEvent {
                message: e.to_string(),
            })
    }

    pub fn threads(&self, project: String) -> Vec<ThreadVm> {
        self.core().threads(&project)
    }

    pub fn pulls(&self, project: String) -> Vec<PullVm> {
        self.core().pulls(&project)
    }

    /// The project's artifacts, newest first.
    pub fn artifacts(&self, project: String) -> Vec<ArtifactVm> {
        self.core().artifacts(&project)
    }

    /// One artifact's newest record, if this client has it.
    pub fn artifact(&self, project: String, name: String) -> Option<ArtifactVm> {
        self.core().artifact(&project, &name)
    }

    /// An artifact's comments and pins; `present` names the anchors the version on screen has.
    pub fn artifact_comments(
        &self,
        project: String,
        name: String,
        present: Vec<String>,
    ) -> ArtifactCommentsVm {
        self.core().artifact_comments(&project, &name, &present)
    }

    pub fn inbox(&self) -> InboxView {
        self.core().inbox()
    }

    pub fn fleet(&self) -> FleetView {
        self.core().fleet()
    }

    /// The projects deleted so far (`project.removed`), oldest first.
    pub fn removed_projects(&self) -> Vec<String> {
        self.core().removed_projects()
    }
}

impl Core {
    fn core(&self) -> std::sync::MutexGuard<'_, client_core::Core> {
        self.0
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
    }
}

fn backup_error(e: client_core::backup::BackupError) -> CoreError {
    CoreError::Backup {
        message: e.to_string(),
    }
}

/// A new recovery phrase from sixteen random bytes (`SecRandomCopyBytes`).
#[uniffi::export]
pub fn phrase_new(random: Vec<u8>) -> Result<String, CoreError> {
    client_core::backup::phrase_new(&random).map_err(backup_error)
}

/// Whether the words are a whole recovery phrase.
#[uniffi::export]
pub fn phrase_ok(words: String) -> bool {
    client_core::backup::phrase_ok(&words)
}

/// Up to three words of the list that start with the letters typed.
#[uniffi::export]
pub fn phrase_suggest(prefix: String) -> Vec<String> {
    client_core::backup::phrase_suggest(&prefix)
}

/// The public half of the key a phrase makes, base64.
#[uniffi::export]
pub fn backup_public_key(words: String) -> Result<String, CoreError> {
    client_core::backup::public_key(&words).map_err(backup_error)
}

/// Whether the phrase opens a backup's data key.
#[uniffi::export]
pub fn backup_opens(words: String, project: String, sealed_key: Vec<u8>) -> bool {
    client_core::backup::opens(&words, &project, &sealed_key)
}

/// A backup's data key, opened with the phrase and sealed for the computer that restores.
#[uniffi::export]
pub fn backup_restore_key(
    words: String,
    project: String,
    machine: String,
    sealed_key: Vec<u8>,
    box_key: Vec<u8>,
    random: Vec<u8>,
) -> Result<Vec<u8>, CoreError> {
    client_core::backup::restore_key(&words, &project, &machine, &sealed_key, &box_key, &random)
        .map_err(backup_error)
}

#[cfg(test)]
#[path = "lib_test.rs"]
mod tests;
