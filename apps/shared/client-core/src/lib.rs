//! Shared client core: folds stream events into state and builds the view model of each screen. Sans-IO: each app
//! owns its socket, hands events to [`Core::ingest`] and resubscribes with [`Core::cursors`] after a reconnect
//! (docs/product/infrastructure/README.md, One client core for every app).

#[cfg(feature = "uniffi")]
uniffi::setup_scaffolding!();

mod artifacts;
pub mod backup;
mod core;
mod error;
pub mod fold;
mod items;
mod kinds;
mod projects;
mod screens;
mod steps;
mod streams;
pub mod view;

pub use protocol::v1 as wire;

pub use crate::core::Core;
pub use error::BadEvent;
pub use kinds::artifact_body;
pub use streams::{FLEET, INBOX, chat_stream, thread_stream};

/// Version of the core, shown in Details and sent in the hello frame.
pub const fn version() -> &'static str {
    env!("CARGO_PKG_VERSION")
}
