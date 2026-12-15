//! How a thread started: the row at the top of its page.

use protocol::v1::{self as pb, StreamEvent, stream_event::Body};
use serde::Serialize;

use super::{FileRefVm, Item, ThreadVm};

/// The id of a thread's own record in its stream: its first event, rewritten as the thread changes state.
pub const THREAD_ROW: &str = "thread";
/// The id of the event that says who started a thread and what for, sent once.
pub const ORIGIN_ROW: &str = "origin";

/// One of your chat messages a thread was started for, as it read then.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct StartedFromVm {
    pub id: String,
    pub ts_ms: i64,
    pub author_name: String,
    pub text: String,
    pub files: Vec<FileRefVm>,
}

impl From<&pb::StartedFrom> for StartedFromVm {
    fn from(m: &pb::StartedFrom) -> Self {
        Self {
            id: m.id.clone(),
            ts_ms: m.ts_ms,
            author_name: m.author_name.clone(),
            text: m.text.clone(),
            files: m.files.iter().map(FileRefVm::from).collect(),
        }
    }
}

impl Item {
    /// The start of a thread, drawn where its record first appeared; `None` for any other event. A thread from
    /// before the broker said who started it has no origin and still shows its brief; one a schedule started is
    /// known by its label. A thread you started has your words as its brief, so they show once, as yours.
    #[must_use]
    pub fn started(
        ev: &StreamEvent,
        thread: Option<&ThreadVm>,
        origin: Option<&StreamEvent>,
    ) -> Option<Self> {
        if ev.id != THREAD_ROW {
            return None;
        }
        let origin = match origin.and_then(|o| o.body.as_ref()) {
            Some(Body::ThreadOrigin(o)) => Some(o),
            _ => None,
        };
        let label = thread.map_or("", |t| t.schedule_label.as_str());
        let by = match origin {
            Some(o) if !o.by.is_empty() => o.by.as_str(),
            _ if !label.is_empty() => "schedule",
            _ => "",
        };
        let mut from: Vec<StartedFromVm> = origin.map_or_else(Vec::new, |o| {
            o.from.iter().map(StartedFromVm::from).collect()
        });
        let mut brief = thread.map_or_else(String::new, |t| t.goal.clone());
        if by == "you" {
            if from.is_empty() && !brief.is_empty() {
                from.push(StartedFromVm {
                    ts_ms: ev.ts_ms,
                    text: std::mem::take(&mut brief),
                    ..Default::default()
                });
            }
            brief.clear();
        }
        let (title, brief_label) = match by {
            "coordinator" => ("Started from the project chat", "Coordinator's brief"),
            "you" => ("Started by you", ""),
            "schedule" if label.is_empty() => ("Scheduled", "The schedule's task"),
            "schedule" => (label, "The schedule's task"),
            _ => ("Started", "Brief"),
        };
        Some(Self::Started {
            id: "started".to_owned(),
            ts_ms: ev.ts_ms,
            by: by.to_owned(),
            title: title.to_owned(),
            from,
            brief_label: if brief.is_empty() {
                String::new()
            } else {
                brief_label.to_owned()
            },
            brief,
        })
    }
}
