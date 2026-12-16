//! Deleted projects (`project.removed` on the `projects` stream): the core keeps which projects went, drops their
//! streams and leaves them out of every view, so an app closes what it showed of one.

use protocol::v1::{StreamEvent, stream_event::Body};

use crate::view::InboxView;
use crate::{Core, chat_stream, thread_stream};

impl Core {
    /// Notes a deleted project and lets go of its chat, files, schedules and threads.
    pub(crate) fn note_removed(&mut self, ev: &StreamEvent) {
        let Some(Body::ProjectRemoved(r)) = &ev.body else {
            return;
        };
        if r.id.is_empty() || self.removed.contains(&r.id) {
            return;
        }
        self.removed.push(r.id.clone());
        self.forget_project(&r.id.clone());
    }

    /// Drops what the core holds of a deleted project: its streams, threads, pull requests and artifacts.
    pub(crate) fn forget_project(&mut self, project: &str) {
        let threads: Vec<String> = self
            .threads
            .values()
            .filter(|t| t.project == project)
            .map(|t| t.id.clone())
            .collect();
        for t in &threads {
            self.drop_stream(&thread_stream(t));
            self.threads.remove(t);
        }
        for s in [
            chat_stream(project),
            format!("files:{project}"),
            format!("schedules:{project}"),
        ] {
            self.drop_stream(&s);
        }
        self.pulls.retain(|(p, _), _| p != project);
        self.artifacts.retain(|(p, _), _| p != project);
        self.comments.retain(|_, c| c.project != project);
    }

    /// Whether a stream belongs to a deleted project, so a late event of it is not taken.
    pub(crate) fn of_removed(&self, stream: &str) -> bool {
        if self.removed.is_empty() {
            return false;
        }
        if let Some(thread) = stream.strip_prefix("thread:") {
            return self
                .threads
                .get(thread)
                .is_some_and(|t| self.is_removed(&t.project));
        }
        ["chat:", "files:", "schedules:"]
            .iter()
            .any(|k| stream.strip_prefix(k).is_some_and(|p| self.is_removed(p)))
    }

    /// The Inbox without the approvals and questions of deleted projects.
    pub(crate) fn without_removed(&self, mut view: InboxView) -> InboxView {
        view.pending.retain(|a| !self.is_removed(&a.project));
        view.decided.retain(|a| !self.is_removed(&a.project));
        view.questions.retain(|q| !self.is_removed(&q.project));
        view
    }

    /// The projects deleted since this core started (or in its snapshot), oldest first.
    pub fn removed_projects(&self) -> Vec<String> {
        self.removed.clone()
    }

    /// Whether a project was deleted.
    pub fn is_removed(&self, project: &str) -> bool {
        !project.is_empty() && self.removed.iter().any(|p| p == project)
    }
}

#[cfg(test)]
#[path = "projects_test.rs"]
mod tests;
