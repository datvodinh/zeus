//! The core: every stream folded so far, and what a shell does with it (ingest, cursors, snapshot, restore).

use std::collections::{BTreeMap, HashMap};
use std::sync::Arc;

use protocol::v1::{StreamEvent, stream_event::Body};

use crate::view::{ArtifactVm, PullVm, ThreadVm};
use crate::{BadEvent, fold};

/// Folded state of every stream this client has seen.
#[derive(Default)]
pub struct Core {
    pub(crate) streams: BTreeMap<String, fold::Stream>,
    /// Latest record of each thread across chat cards and thread streams.
    pub(crate) threads: HashMap<String, ThreadVm>,
    /// Latest record of each pull request across chats and threads, by project and key.
    pub(crate) pulls: HashMap<(String, String), PullVm>,
    /// Newest record of each artifact, by project and name, and whether it was retracted.
    pub(crate) artifacts: HashMap<(String, String), (ArtifactVm, bool)>,
    /// Every artifact comment and answer, by id: an answered comment's record replaces it.
    pub(crate) comments: HashMap<String, protocol::v1::ArtifactComment>,
    /// Streams whose replay reached the head at least once.
    pub(crate) loaded: std::collections::HashSet<String>,
    /// Each thread's steps as `thread.steps` paged them, by thread.
    pub(crate) steps: HashMap<String, crate::steps::Pages>,
    /// Projects deleted (`project.removed`), oldest first.
    pub(crate) removed: Vec<String>,
}

impl Core {
    pub fn new() -> Self {
        Self::default()
    }

    /// Folds one stream event given as protojson. Returns the stream it changed, or None for a duplicate.
    pub fn ingest_json(&mut self, json: &str) -> Result<Option<String>, BadEvent> {
        let ev: StreamEvent = serde_json::from_str(json).map_err(|e| BadEvent(e.to_string()))?;
        if ev.stream.is_empty() {
            return Err(BadEvent("it names no stream".to_owned()));
        }
        Ok(self.ingest(ev))
    }

    /// Folds one stream event. Returns the stream it changed, or None for a duplicate.
    pub fn ingest(&mut self, ev: StreamEvent) -> Option<String> {
        let stream = ev.stream.clone();
        if self.of_removed(&stream) {
            return None;
        }
        self.note(&ev);
        self.note_artifact(&ev);
        self.note_removed(&ev);
        let applied = self.streams.entry(stream.clone()).or_default().apply(ev);
        applied.then_some(stream)
    }

    /// Keeps the newest record of the thread or pull request an event carries.
    fn note(&mut self, ev: &StreamEvent) {
        if let Some(t) = thread_of(ev).filter(|t| !self.is_removed(&t.project)) {
            let newer = self
                .threads
                .get(&t.id)
                .is_none_or(|old| t.updated_ms >= old.updated_ms);
            if newer {
                self.threads.insert(t.id.clone(), t);
            }
        }
        if let Some(Body::PullRequestChanged(c)) = &ev.body
            && let Some(p) = &c.pull_request
        {
            let p = PullVm::from(p);
            if self.is_removed(&p.project) {
                return;
            }
            let key = (p.project.clone(), p.key());
            let newer = self
                .pulls
                .get(&key)
                .is_none_or(|old| p.checked_ms >= old.checked_ms);
            if newer {
                self.pulls.insert(key, p);
            }
        }
    }

    /// Marks a stream as replayed to its head (the subscribe response arrived).
    pub fn mark_loaded(&mut self, stream: &str) {
        self.streams.entry(stream.to_owned()).or_default();
        self.loaded.insert(stream.to_owned());
    }

    /// Where each known stream stands, for resubscribing after a reconnect.
    pub fn cursors(&self) -> Vec<(String, u64)> {
        self.streams
            .iter()
            .map(|(k, s)| (k.clone(), s.seq))
            .collect()
    }

    /// Everything folded so far, as JSON, so a shell can keep it on disk and show it at the next launch before the
    /// socket is up. Each stream keeps its newest `per_stream` events; its cursor stays, so a resubscribe asks only
    /// for what came after.
    pub fn snapshot(&self, per_stream: usize) -> String {
        self.keep(per_stream).json()
    }

    /// What a snapshot holds, taken at once: the events are shared, so writing them out does not hold the core.
    pub fn keep(&self, per_stream: usize) -> Kept {
        let streams = self
            .streams
            .iter()
            .filter(|(name, _)| self.loaded.contains(*name))
            .map(|(name, st)| {
                let all = st.shared();
                let cut = all.len().saturating_sub(per_stream);
                // Artifacts and their comments are kept however old: a resubscribe asks only for what came after.
                let old = all[..cut]
                    .iter()
                    .filter(|ev| ev.id.starts_with("art:") || ev.id.starts_with("cm:"));
                (
                    name.clone(),
                    st.seq,
                    old.chain(&all[cut..]).cloned().collect(),
                )
            })
            .collect();
        Kept(streams)
    }

    /// Loads a [`Core::snapshot`] into an empty core. Restored streams count as loaded. Returns false (and keeps
    /// nothing) when the JSON is not a snapshot this version reads.
    pub fn restore(&mut self, json: &str) -> bool {
        #[derive(serde::Deserialize)]
        struct Snap {
            v: u32,
            streams: Vec<SnapStream>,
        }
        #[derive(serde::Deserialize)]
        struct SnapStream {
            name: String,
            seq: u64,
            events: Vec<StreamEvent>,
        }
        let Ok(snap) = serde_json::from_str::<Snap>(json) else {
            return false;
        };
        if snap.v != 1 {
            return false;
        }
        for s in snap.streams {
            for ev in s.events {
                let mut ev = ev;
                ev.stream.clone_from(&s.name);
                self.note(&ev);
                self.note_artifact(&ev);
                self.note_removed(&ev);
                self.streams.entry(s.name.clone()).or_default().put_back(ev);
            }
            let st = self.streams.entry(s.name.clone()).or_default();
            st.seq = st.seq.max(s.seq);
            self.loaded.insert(s.name);
        }
        for p in self.removed.clone() {
            self.forget_project(&p);
        }
        true
    }

    /// Forgets a stream (unsubscribed and no longer shown).
    pub fn drop_stream(&mut self, stream: &str) {
        self.streams.remove(stream);
        self.loaded.remove(stream);
        if let Some(thread) = stream.strip_prefix("thread:") {
            self.steps.remove(thread);
        }
    }
}

/// The loaded streams of a core at one moment: name, cursor and events of each.
pub struct Kept(Vec<(String, u64, Vec<Arc<StreamEvent>>)>);

impl Kept {
    pub fn json(&self) -> String {
        #[derive(serde::Serialize)]
        struct Snap<'a> {
            v: u32,
            streams: Vec<SnapStream<'a>>,
        }
        #[derive(serde::Serialize)]
        struct SnapStream<'a> {
            name: &'a str,
            seq: u64,
            events: Vec<&'a StreamEvent>,
        }
        let streams = self
            .0
            .iter()
            .map(|(name, seq, events)| SnapStream {
                name,
                seq: *seq,
                events: events.iter().map(Arc::as_ref).collect(),
            })
            .collect();
        serde_json::to_string(&Snap { v: 1, streams }).unwrap_or_default()
    }
}

fn thread_of(ev: &StreamEvent) -> Option<ThreadVm> {
    let t = match ev.body.as_ref()? {
        Body::ThreadStarted(t) => t.thread.as_ref(),
        Body::ThreadState(t) => t.thread.as_ref(),
        Body::ThreadFinished(t) => t.thread.as_ref(),
        _ => None,
    }?;
    Some(ThreadVm::from(t))
}

#[cfg(test)]
#[path = "core_test.rs"]
mod tests;
