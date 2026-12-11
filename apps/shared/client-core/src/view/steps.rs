use serde::Serialize;

use protocol::v1 as pb;

/// One row of a thread's steps list (contract 15): everything its agents did, numbered across runs.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct StepRowVm {
    /// 1-based across the thread's runs; `GET /v1/threads/{thread}/steps/{index}` serves its picture.
    pub index: i32,
    /// computer | tool
    pub kind: String,
    pub label: String,
    pub why: String,
    /// done | failed
    pub status: String,
    pub at_ms: i64,
    /// A computer step that kept the screen after its action.
    pub has_picture: bool,
    /// The feed's tool call the step came with, when the thread's stream holds both; empty for a paged step.
    pub call: String,
}

impl From<&pb::Step> for StepRowVm {
    fn from(s: &pb::Step) -> Self {
        Self {
            index: s.index,
            kind: s.kind.clone(),
            label: s.label.clone(),
            why: s.why.clone(),
            status: s.status.clone(),
            at_ms: s.at_ms,
            has_picture: s.kind == "computer" && !s.screenshot_blob.is_empty(),
            call: String::new(),
        }
    }
}

/// A thread's steps, oldest first, each index once.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct StepsView {
    pub thread: String,
    pub rows: Vec<StepRowVm>,
    /// What the next `thread.steps` asks for: the steps after this index, [`STEPS_PAGE`] at a time.
    pub after: i32,
    /// No page arrived yet, or the last one was full: there may be older steps to page.
    pub more: bool,
    /// A page arrived.
    pub loaded: bool,
}

/// How many steps one `thread.steps` asks for.
pub const STEPS_PAGE: i32 = 200;
