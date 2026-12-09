use serde::Serialize;

use protocol::v1 as pb;

/// A pull request as GitHub last said: the chip's mark and the page's first lines (contract 21).
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct PullVm {
    pub project: String,
    /// owner/name, lower case
    pub repo: String,
    pub number: i32,
    /// open | draft | merged | closed
    pub state: String,
    pub files: i32,
    pub additions: i32,
    pub deletions: i32,
    /// passed | failed | running | none | unknown
    pub checks: String,
    pub title: String,
    pub url: String,
    pub head: String,
    pub base: String,
    pub head_sha: String,
    /// The thread that opened it, if one did.
    pub thread: String,
    pub thread_title: String,
    pub checked_ms: i64,
}

impl PullVm {
    /// How a message names it: `owner/name#142`.
    pub fn key(&self) -> String {
        format!("{}#{}", self.repo, self.number)
    }
}

impl From<&pb::PullRequest> for PullVm {
    fn from(p: &pb::PullRequest) -> Self {
        Self {
            project: p.project.clone(),
            repo: p.repo.clone(),
            number: p.number,
            state: p.state.clone(),
            files: p.files,
            additions: p.additions,
            deletions: p.deletions,
            checks: p.checks.clone(),
            title: p.title.clone(),
            url: p.url.clone(),
            head: p.head.clone(),
            base: p.base.clone(),
            head_sha: p.head_sha.clone(),
            thread: p.thread.clone(),
            thread_title: p.thread_title.clone(),
            checked_ms: p.checked_ms,
        }
    }
}

/// How much a thread's work changes, as of its last saved turn. No files: nothing to show.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ChangesVm {
    pub files: i32,
    pub additions: i32,
    pub deletions: i32,
    pub as_of_ms: i64,
}

impl From<Option<&pb::Changes>> for ChangesVm {
    fn from(c: Option<&pb::Changes>) -> Self {
        c.map_or_else(Self::default, |c| Self {
            files: c.files,
            additions: c.additions,
            deletions: c.deletions,
            as_of_ms: c.as_of_ms,
        })
    }
}

/// The lines of a file your message is about. An empty path means none.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuoteVm {
    pub path: String,
    pub start_line: i32,
    pub end_line: i32,
    /// new | old
    pub side: String,
}

impl From<Option<&pb::Quote>> for QuoteVm {
    fn from(q: Option<&pb::Quote>) -> Self {
        q.map_or_else(Self::default, |q| Self {
            path: q.path.clone(),
            start_line: q.start_line,
            end_line: q.end_line,
            side: q.side.clone(),
        })
    }
}

#[cfg(test)]
#[path = "git_test.rs"]
mod tests;
