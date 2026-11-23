//! UniFFI surface for Swift. `cargo xtask apple` builds the XCFramework and bindings.

uniffi::setup_scaffolding!();

/// Version of the shared core.
#[uniffi::export]
pub fn core_version() -> String {
    client_core::version().to_owned()
}
