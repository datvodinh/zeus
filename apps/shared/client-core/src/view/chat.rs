use serde::Serialize;

use protocol::v1 as pb;

use super::{
    ApprovalVm, ArtifactRefVm, ArtifactVm, ContentVm, PullVm, QuestionVm, QuoteVm, StartedFromVm,
    ThreadVm,
};

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct OutputVm {
    pub id: String,
    pub kind: String,
    pub name: String,
    pub url: String,
    pub blob: String,
}

/// What happened to a message after it was posted: reactions, edit, delete, the message it replies to and where it
/// was forwarded (contract 19). Empty fields mean none.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct MarksVm {
    pub reactions: Vec<ReactionVm>,
    pub edited_ms: i64,
    pub deleted: bool,
    pub reply_message: String,
    pub reply_author: String,
    pub reply_name: String,
    pub reply_excerpt: String,
    pub forwarded_to: String,
    pub forwarded_to_title: String,
    pub forwarded_from: String,
    pub forwarded_from_title: String,
}

/// One reaction: the emoji and who gave it (human | coordinator | thread).
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ReactionVm {
    pub emoji: String,
    pub by: String,
    pub thread: String,
    pub thread_title: String,
}

impl From<Option<&pb::MessageMarks>> for MarksVm {
    fn from(m: Option<&pb::MessageMarks>) -> Self {
        let Some(m) = m else {
            return Self::default();
        };
        let reply = m.reply.clone().unwrap_or_default();
        let fwd = m.forwarded_to.clone().unwrap_or_default();
        Self {
            reactions: m
                .reactions
                .iter()
                .map(|r| ReactionVm {
                    emoji: r.emoji.clone(),
                    by: r.by.clone(),
                    thread: r.thread.clone(),
                    thread_title: r.thread_title.clone(),
                })
                .collect(),
            edited_ms: m.edited_ms,
            deleted: m.deleted,
            reply_message: reply.message,
            reply_author: reply.author,
            reply_name: reply.author_name,
            reply_excerpt: reply.excerpt,
            forwarded_to: fwd.thread,
            forwarded_to_title: fwd.thread_title,
            forwarded_from: m.forwarded_from.clone(),
            forwarded_from_title: m.forwarded_from_title.clone(),
        }
    }
}

/// A file a message carries: your attachments, or one the coordinator points at.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct FileRefVm {
    pub path: String,
    pub size: i64,
    pub mime: String,
}

impl From<&pb::FileRef> for FileRefVm {
    fn from(f: &pb::FileRef) -> Self {
        Self {
            path: f.path.clone(),
            size: f.size,
            mime: f.mime.clone(),
        }
    }
}

impl From<&pb::Output> for OutputVm {
    fn from(o: &pb::Output) -> Self {
        Self {
            id: o.id.clone(),
            kind: o.kind.clone(),
            name: o.name.clone(),
            url: o.url.clone(),
            blob: o.blob.clone(),
        }
    }
}

/// One row in a chat or thread, tagged by `type`.
#[derive(Serialize, Clone, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Enum))]
#[serde(
    tag = "type",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum Item {
    /// A message from you, the coordinator, a thread or the system.
    Message {
        id: String,
        ts_ms: i64,
        author: String,
        author_name: String,
        text: String,
        thread_refs: Vec<String>,
        approval_refs: Vec<String>,
        outputs: Vec<OutputVm>,
        files: Vec<FileRefVm>,
        /// The artifacts the message shows, as cards.
        artifacts: Vec<ArtifactRefVm>,
        /// A post from a thread: its id and title.
        thread: String,
        thread_title: String,
        marks: MarksVm,
    },
    /// Your message inside a thread, or the coordinator's note to it (author coordinator).
    You {
        id: String,
        ts_ms: i64,
        text: String,
        author_name: String,
        author: String,
        marks: MarksVm,
        /// The lines of a diff you asked about.
        quote: QuoteVm,
    },
    /// Agent text (markdown).
    Agent {
        id: String,
        ts_ms: i64,
        text: String,
        marks: MarksVm,
    },
    Thought {
        id: String,
        ts_ms: i64,
        text: String,
    },
    Tool {
        id: String,
        ts_ms: i64,
        status: String,
        category: String,
        title: String,
        native: String,
        input: String,
        output: String,
        exit_code: i32,
        content: Vec<ContentVm>,
    },
    /// How a thread started, the first row of its own page: who started it, your messages it was started for, and
    /// the brief its agent got.
    Started {
        id: String,
        ts_ms: i64,
        /// coordinator | you | schedule; empty when another thread started it, or the broker did not say.
        by: String,
        /// The line above it: "Started from the project chat", or a schedule's "Scheduled · daily 8 AM".
        title: String,
        /// Your own words, oldest first: the messages it was started for, or what you typed to start it.
        from: Vec<StartedFromVm>,
        /// What names the brief ("Coordinator's brief"), and the brief; both empty when your words are all of it.
        brief_label: String,
        brief: String,
    },
    /// A thread card.
    Thread {
        id: String,
        ts_ms: i64,
        thread: ThreadVm,
    },
    Quiet {
        id: String,
        ts_ms: i64,
        text: String,
    },
    Decision {
        id: String,
        ts_ms: i64,
        question: String,
        options: Vec<String>,
        recommended: i32,
        chosen: i32,
    },
    /// Read-only pointer to an Inbox item.
    Approval {
        id: String,
        ts_ms: i64,
        approval: ApprovalVm,
    },
    Question {
        id: String,
        ts_ms: i64,
        question: QuestionVm,
    },
    Finished {
        id: String,
        ts_ms: i64,
        summary: String,
        failed: bool,
        outputs: Vec<OutputVm>,
    },
    Output {
        id: String,
        ts_ms: i64,
        output: OutputVm,
    },
    TurnEnd {
        id: String,
        ts_ms: i64,
        reason: String,
    },
    /// Where a thread published a version of an artifact, on the thread's page.
    Artifact {
        id: String,
        ts_ms: i64,
        artifact: ArtifactVm,
    },
    /// A message between the coordinator and a thread, on the sender's side (contract 19, v1.48). In a chat: what
    /// the coordinator sent to `thread`. In a thread: what the thread sent the coordinator (`thread` is empty).
    Relay {
        id: String,
        ts_ms: i64,
        thread: String,
        thread_title: String,
        text: String,
    },
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ChatView {
    pub project: String,
    pub items: Vec<Item>,
    /// The coordinator is answering (a wake is running): its thinking, tools and reply stream in.
    pub working: bool,
    /// When the running wake started.
    pub working_since_ms: i64,
    /// The project's threads, newest first, for the inspector.
    pub threads: Vec<ThreadVm>,
    /// The project's pull requests this client knows, for the chips.
    pub pulls: Vec<PullVm>,
    /// The project's artifacts, newest first, for the Overview and the threads' chips.
    pub artifacts: Vec<ArtifactVm>,
    pub loaded: bool,
}

#[cfg(test)]
#[path = "chat_test.rs"]
mod tests;
