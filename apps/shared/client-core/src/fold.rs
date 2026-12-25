//! Folding: every stream is its events in seq order, merged by id. A later event with the same id updates the
//! earlier one in place; `append` bodies add their text instead of replacing it.

use std::collections::HashMap;

use protocol::v1::{StreamEvent, stream_event::Body};

/// One stream folded so far.
#[derive(Default, Clone)]
pub struct Stream {
    /// Highest seq seen. Resubscribing asks for events after it.
    pub seq: u64,
    /// Merge keys in order of first appearance.
    pub order: Vec<String>,
    /// Latest folded event per key.
    pub items: HashMap<String, StreamEvent>,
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
        let key = if ev.id.is_empty() {
            format!("seq:{}", ev.seq)
        } else {
            ev.id.clone()
        };
        if let Some(old) = self.items.get_mut(&key) {
            merge(old, ev);
        } else {
            self.order.push(key.clone());
            self.items.insert(key, ev);
        }
        true
    }

    /// Events in display order.
    pub fn events(&self) -> impl Iterator<Item = &StreamEvent> {
        self.order.iter().filter_map(|k| self.items.get(k))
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
