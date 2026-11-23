//! Shared client core. Scaffold only: folding events into UI state lands in P1.

/// Wire types, re-exported so bindings crates depend on one crate.
pub use protocol::v1 as wire;

/// Version of the core, shown in Details and sent in the hello frame.
pub fn version() -> &'static str {
    env!("CARGO_PKG_VERSION")
}

#[cfg(test)]
mod tests {
    #[test]
    fn has_version() {
        assert!(!super::version().is_empty());
    }
}
