//! What every integration test starts from: an event as the broker sends it, and a core that folded some.

use client_core::Core;
use client_core::wire::{StreamEvent, stream_event::Body};

pub fn ev(stream: &str, seq: u64, id: &str, ts_ms: i64, body: Body) -> StreamEvent {
    StreamEvent {
        stream: stream.to_owned(),
        seq,
        id: id.to_owned(),
        ts_ms,
        body: Some(body),
        ..Default::default()
    }
}

pub fn core_of(events: impl IntoIterator<Item = StreamEvent>) -> Core {
    let mut core = Core::new();
    for e in events {
        core.ingest(e);
    }
    core
}
