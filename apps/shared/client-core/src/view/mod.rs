//! View models: what each screen draws, built from folded streams. Every field is always present so UIs never
//! guess defaults. Serialized as camelCase JSON for the web and Tauri; Swift gets the same structs over `UniFFI`.

mod artifacts;
mod chat;
mod fleet;
mod git;
mod inbox;
mod kinds;
mod started;
mod steps;
mod thread;

pub use artifacts::*;
pub use chat::*;
pub use fleet::*;
pub use git::*;
pub use inbox::*;
pub use kinds::*;
pub use started::*;
pub use steps::*;
pub use thread::*;
