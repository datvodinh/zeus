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
