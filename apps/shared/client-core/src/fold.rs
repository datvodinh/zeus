//! Folding: every stream is its events in seq order, merged by id. A later event with the same id updates the
//! earlier one in place; `append` bodies add their text instead of replacing it.

use std::collections::HashMap;
use std::sync::Arc;

use protocol::v1::{StreamEvent, stream_event::Body};

/// One stream folded so far.
#[derive(Default, Clone)]
pub struct Stream {
    /// Highest seq seen. Resubscribing asks for events after it.
    pub seq: u64,
    /// Folded events in order of first appearance, shared with a snapshot that is being written.
    events: Vec<Arc<StreamEvent>>,
    /// Where the event of each merge key stands.
    at: HashMap<String, usize>,
}

impl Stream {
    /// Folds one event. Returns false when it was already applied (seq at or below the head).
    pub fn apply(&mut self, ev: StreamEvent) -> bool {
        if ev.seq != 0 && ev.seq <= self.seq {
            return false;
        }
        if ev.seq > self.seq {
            self.seq = ev.seq;
        }
        match self.slot(&ev) {
            Ok(old) => merge(Arc::make_mut(old), ev),
            Err(key) => self.push(key, ev),
        }
        true
    }

    /// Puts back an event a snapshot kept, as it was folded.
    pub fn put_back(&mut self, ev: StreamEvent) {
        self.seq = self.seq.max(ev.seq);
        match self.slot(&ev) {
            Ok(old) => *old = Arc::new(ev),
            Err(key) => self.push(key, ev),
        }
    }

    /// Events in display order.
    pub fn events(&self) -> impl Iterator<Item = &StreamEvent> {
        self.events.iter().map(Arc::as_ref)
    }

    /// The same events, to read once the core has gone on.
    pub fn shared(&self) -> &[Arc<StreamEvent>] {
        &self.events
    }

    pub fn get(&self, key: &str) -> Option<&StreamEvent> {
        self.at.get(key).map(|i| self.events[*i].as_ref())
    }

    fn slot(&mut self, ev: &StreamEvent) -> Result<&mut Arc<StreamEvent>, String> {
        let key = if ev.id.is_empty() {
            format!("seq:{}", ev.seq)
        } else {
            ev.id.clone()
        };
        match self.at.get(&key) {
            Some(i) => Ok(&mut self.events[*i]),
            None => Err(key),
        }
    }

    fn push(&mut self, key: String, ev: StreamEvent) {
        self.at.insert(key, self.events.len());
        self.events.push(Arc::new(ev));
    }
}

const NEXT_CODE_MS: i64 = 5 * 60 * 1000;

const fn asked_again(old: &StreamEvent, new: &StreamEvent) -> bool {
    match (&old.body, &new.body) {
        (Some(Body::LoginRequired(a)), Some(Body::LoginRequired(_))) => {
            a.expires_ms != 0 && a.expires_ms + NEXT_CODE_MS < new.ts_ms
        }
        _ => false,
    }
}

fn merge(old: &mut StreamEvent, new: StreamEvent) {
    let first_ts = if asked_again(old, &new) { 0 } else { old.ts_ms };
    let mut new = new;
    match (&mut old.body, new.body.take()) {
        (Some(Body::ChatMessage(a)), Some(Body::ChatMessage(b))) if b.append => {
            a.text.push_str(&b.text);
        }
        (Some(Body::AgentMessage(a)), Some(Body::AgentMessage(b))) if b.append => {
            a.text.push_str(&b.text);
        }
        (Some(Body::Thought(a)), Some(Body::Thought(b))) if b.append => a.text.push_str(&b.text),
        (Some(Body::ToolCall(a)), Some(Body::ToolCall(b))) => {
            if !b.status.is_empty() {
                a.status = b.status;
            }
            match (a.tool.as_mut(), b.tool) {
                (Some(at), Some(bt)) => {
                    if !bt.category.is_empty() {
                        at.category = bt.category;
                    }
                    if !bt.title.is_empty() {
                        at.title = bt.title;
                    }
                    if !bt.native.is_empty() {
                        at.native = bt.native;
                    }
                    if !bt.input_json.is_empty() {
                        at.input_json = bt.input_json;
                    }
                }
                (None, Some(bt)) => a.tool = Some(bt),
                _ => {}
            }
            if !b.content.is_empty() {
                a.content = b.content;
            }
            if !b.output.is_empty() {
                a.output = b.output;
            }
            if b.exit_code != 0 {
                a.exit_code = b.exit_code;
            }
        }
        (body, b) => *body = b,
    }
    old.seq = new.seq.max(old.seq);
    old.kind = if new.kind.is_empty() {
        old.kind.clone()
    } else {
        new.kind
    };
    old.turn = if new.turn.is_empty() {
        old.turn.clone()
    } else {
        new.turn
    };
    // Keep the first time so a card stays where it first appeared.
    old.ts_ms = if first_ts == 0 { new.ts_ms } else { first_ts };
}

#[cfg(test)]
#[path = "fold_test.rs"]
mod tests;
