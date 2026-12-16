//! The artifacts worker threads publish (docs/product/artifacts.md): the core keeps each one's newest record from
//! `artifact.changed`, whichever stream it came on, for the Overview, the chips and the viewer.

use protocol::v1::{StreamEvent, stream_event::Body};

use crate::Core;
use crate::view::ArtifactVm;

impl Core {
    /// Keeps the newest record of the artifact an event carries.
    pub(crate) fn note_artifact(&mut self, ev: &StreamEvent) {
        let Some(Body::ArtifactChanged(c)) = &ev.body else {
            return;
        };
        let Some(a) = c.artifact.as_ref().map(ArtifactVm::from) else {
            return;
        };
        if a.project.is_empty() || a.name.is_empty() || self.is_removed(&a.project) {
            return;
        }
        let key = (a.project.clone(), a.name.clone());
        let newer = self
            .artifacts
            .get(&key)
            .is_none_or(|old| (a.version, a.updated_ms) >= (old.version, old.updated_ms));
        if newer {
            self.artifacts.insert(key, a);
        }
    }

    /// The project's artifacts, newest first.
    pub fn artifacts(&self, project: &str) -> Vec<ArtifactVm> {
        let mut v: Vec<ArtifactVm> = self
            .artifacts
            .values()
            .filter(|a| a.project == project)
            .cloned()
            .collect();
        v.sort_by(|a, b| {
            b.updated_ms
                .cmp(&a.updated_ms)
                .then_with(|| a.name.cmp(&b.name))
        });
        v
    }

    /// One artifact's newest record.
    pub fn artifact(&self, project: &str, name: &str) -> Option<ArtifactVm> {
        self.artifacts
            .get(&(project.to_owned(), name.to_owned()))
            .cloned()
    }
}

#[cfg(test)]
#[path = "artifacts_test.rs"]
mod tests;
