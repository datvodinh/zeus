use serde::Serialize;

use protocol::v1 as pb;

/// An artifact as its live version has it: what a worker thread published for people to look at
/// (docs/product/artifacts.md).
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ArtifactVm {
    pub project: String,
    /// Unique in the project, e.g. q4-plan.
    pub name: String,
    /// doc | html
    pub kind: String,
    pub title: String,
    pub version: i32,
    /// What the version changed, one line.
    pub note: String,
    /// The thread that made it, the only one that publishes its versions.
    pub thread: String,
    pub thread_title: String,
    /// The file it opens at, e.g. index.md or index.html.
    pub entry: String,
    pub size: i64,
    pub created_ms: i64,
    pub updated_ms: i64,
    /// A doc's first lines, for its card; empty for a page.
    pub excerpt: String,
    /// When its page's rows last changed: an open page reads them again.
    pub rows_ms: i64,
}

impl From<&pb::Artifact> for ArtifactVm {
    fn from(a: &pb::Artifact) -> Self {
        Self {
            project: a.project.clone(),
            name: a.name.clone(),
            kind: a.kind.clone(),
            title: a.title.clone(),
            version: a.version,
            note: a.note.clone(),
            thread: a.thread.clone(),
            thread_title: a.thread_title.clone(),
            entry: a.entry.clone(),
            size: a.size,
            created_ms: a.created_ms,
            updated_ms: a.updated_ms,
            excerpt: a.excerpt.clone(),
            rows_ms: a.rows_ms,
        }
    }
}

/// An artifact's card under a message, at the version the message reports.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ArtifactRefVm {
    pub name: String,
    pub version: i32,
    pub title: String,
    pub kind: String,
}

impl From<&pb::ArtifactRef> for ArtifactRefVm {
    fn from(a: &pb::ArtifactRef) -> Self {
        Self {
            name: a.name.clone(),
            version: a.version,
            title: a.title.clone(),
            kind: a.kind.clone(),
        }
    }
}

/// An artifact's comments as its viewer shows them: each person's comment with the agent's answers, oldest first,
/// and a pin for each part that holds some.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ArtifactCommentsVm {
    pub comments: Vec<ArtifactCommentVm>,
    pub pins: Vec<CommentPinVm>,
}

/// A person's comment on an artifact.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ArtifactCommentVm {
    pub id: String,
    /// What it was pinned to (slide:, row:, node:, section:, item:), empty for the whole artifact.
    pub anchor: String,
    /// The pin it shows on now: its anchor, or the whole artifact's ("") when the version shown no longer has it.
    pub pin: String,
    /// What the anchor showed when it was made, e.g. "Slide 2 · Revenue".
    pub label: String,
    /// The version it was made on.
    pub version: i32,
    pub text: String,
    pub author_name: String,
    /// Sent to the thread that made the artifact, which answers it.
    pub to_agent: bool,
    pub answered: bool,
    /// The version that addressed it, 0 when the answer came with no newer version.
    pub answered_in: i32,
    pub created_ms: i64,
    pub answers: Vec<CommentAnswerVm>,
}

/// The agent's answer to a comment.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct CommentAnswerVm {
    pub id: String,
    pub text: String,
    /// The thread that answered.
    pub author_name: String,
    /// The live version when it answered.
    pub version: i32,
    pub created_ms: i64,
}

/// A pin on a part: how many comments it holds, and done once every one sent to the agent is answered.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct CommentPinVm {
    pub anchor: String,
    pub count: u32,
    pub done: bool,
}
