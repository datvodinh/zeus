//! A thread's steps list: the pages `thread.steps` answered, with the live `step` events of the thread's stream
//! folded in by index, so a replay and a page never double a row.

use std::collections::BTreeMap;

use protocol::v1::{self as pb, stream_event::Body};

use crate::view::{STEPS_PAGE, StepRowVm, StepsView};
use crate::{BadEvent, Core, thread_stream};

/// What the pages of one thread brought so far.
#[derive(Default)]
pub struct Pages {
    rows: BTreeMap<i32, pb::Step>,
    after: i32,
    full: bool,
    loaded: bool,
}

impl Core {
    /// Folds one page of `thread.steps` (the `Steps` result) asked with [`StepsView::after`].
    pub fn add_steps(&mut self, thread: &str, page: &pb::Steps) {
        let p = self.steps.entry(thread.to_owned()).or_default();
        for s in &page.steps {
            if s.index > 0 {
                p.after = p.after.max(s.index);
                p.rows.insert(s.index, s.clone());
            }
        }
        p.full = i32::try_from(page.steps.len()).unwrap_or(i32::MAX) >= STEPS_PAGE;
        p.loaded = true;
    }

    /// [`Core::add_steps`] with the page as protojson.
    pub fn add_steps_json(&mut self, thread: &str, json: &str) -> Result<(), BadEvent> {
        let page: pb::Steps = serde_json::from_str(json).map_err(|e| BadEvent(e.to_string()))?;
        self.add_steps(thread, &page);
        Ok(())
    }

    /// The thread's steps, oldest first: every paged step and every `step` event its stream holds.
    pub fn steps(&self, thread: &str) -> StepsView {
        let p = self.steps.get(thread);
        let mut rows: BTreeMap<i32, StepRowVm> = p.map_or_else(BTreeMap::new, |p| {
            p.rows
                .iter()
                .map(|(i, s)| (*i, StepRowVm::from(s)))
                .collect()
        });
        if let Some(s) = self.streams.get(&thread_stream(thread)) {
            let mut call = String::new();
            for ev in s.events() {
                match &ev.body {
                    Some(Body::ToolCall(_)) => call.clone_from(&ev.id),
                    Some(Body::Step(st)) => {
                        let index = if st.index > 0 {
                            st.index
                        } else {
                            index_of(&ev.id)
                        };
                        if index > 0 {
                            let mut row = StepRowVm::from(st);
                            row.index = index;
                            row.call.clone_from(&call);
                            rows.insert(index, row);
                        }
                    }
                    _ => {}
                }
            }
        }
        StepsView {
            thread: thread.to_owned(),
            rows: rows.into_values().collect(),
            after: p.map_or(0, |p| p.after),
            more: p.is_none_or(|p| p.full),
            loaded: p.is_some_and(|p| p.loaded),
        }
    }
}

/// The index in a step event's id, `step:<index>`; 0 when it has none.
fn index_of(id: &str) -> i32 {
    id.strip_prefix("step:")
        .and_then(|n| n.parse().ok())
        .unwrap_or(0)
}

#[cfg(test)]
#[path = "steps_test.rs"]
mod tests;
