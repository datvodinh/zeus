//! Shared client core: folds stream events into state and builds the view model of each screen.
//!
//! The core is sans-IO. A platform shell owns the socket (browser WebSocket, `URLSession`, Tauri) and hands every
//! `event` frame's stream event to [`Core::ingest`]. After a reconnect the shell resubscribes with
//! [`Core::cursors`], so the broker replays only what was missed. Views are plain structs ([`view`]).

#[cfg(feature = "uniffi")]
uniffi::setup_scaffolding!();

pub mod backup;
mod core;
mod error;
pub mod fold;
mod screens;
mod streams;
pub mod view;

pub use protocol::v1 as wire;

pub use crate::core::Core;
pub use error::BadEvent;
pub use streams::{FLEET, INBOX, chat_stream, thread_stream};

/// Version of the core, shown in Details and sent in the hello frame.
pub const fn version() -> &'static str {
    env!("CARGO_PKG_VERSION")
}
