//! The artifacts worker threads publish (docs/product/artifacts.md): the core keeps each one's newest record from
//! `artifact.changed`, whichever stream it came on, for the Overview, the chips and the viewer, and every comment
//! from `artifact.comment`, for the viewer's pins.

use std::collections::BTreeMap;

use protocol::v1::{StreamEvent, stream_event::Body};

use crate::Core;
use crate::view::{
    ArtifactCommentVm, ArtifactCommentsVm, ArtifactVm, CommentAnswerVm, CommentPinVm,
};

impl Core {
    /// Keeps the newest record of the artifact an event carries, or the comment.
    pub(crate) fn note_artifact(&mut self, ev: &StreamEvent) {
        match &ev.body {
            Some(Body::ArtifactChanged(c)) => {
                let Some(raw) = c.artifact.as_ref() else {
                    return;
                };
                let a = ArtifactVm::from(raw);
                if a.project.is_empty() || a.name.is_empty() || self.is_removed(&a.project) {
                    return;
                }
                let key = (a.project.clone(), a.name.clone());
                let order = |a: &ArtifactVm| (a.created_ms, a.version, a.updated_ms, a.rows_ms);
                let newer = self
                    .artifacts
                    .get(&key)
                    .is_none_or(|(old, _)| order(&a) >= order(old));
                if newer {
                    self.artifacts.insert(key, (a, raw.retracted));
                }
            }
            Some(Body::ArtifactComment(c)) => {
                let Some(c) = c.comment.as_ref() else { return };
                if !c.id.is_empty() && !self.is_removed(&c.project) {
                    self.comments.insert(c.id.clone(), c.clone());
                }
            }
            _ => {}
        }
    }

    /// The project's artifacts, newest first.
    pub fn artifacts(&self, project: &str) -> Vec<ArtifactVm> {
        let mut v: Vec<ArtifactVm> = self
            .artifacts
            .values()
            .filter(|(a, retracted)| a.project == project && !retracted)
            .map(|(a, _)| a.clone())
            .collect();
        v.sort_by(|a, b| {
            b.updated_ms
                .cmp(&a.updated_ms)
                .then_with(|| a.name.cmp(&b.name))
        });
        v
    }

    /// One artifact's newest record; none once it is retracted.
    pub fn artifact(&self, project: &str, name: &str) -> Option<ArtifactVm> {
        self.artifacts
            .get(&(project.to_owned(), name.to_owned()))
            .filter(|(_, retracted)| !retracted)
            .map(|(a, _)| a.clone())
    }

    /// An artifact's comments, oldest first, each with its answers, and a pin for each part that holds some.
    /// `present` names the anchors the version on screen has: a comment whose anchor it lacks shows on the whole
    /// artifact's pin. Comments made before the artifact was retracted and made again are not its own.
    pub fn artifact_comments(
        &self,
        project: &str,
        name: &str,
        present: &[String],
    ) -> ArtifactCommentsVm {
        let Some(artifact) = self.artifact(project, name) else {
            return ArtifactCommentsVm::default();
        };
        let mine: Vec<&protocol::v1::ArtifactComment> = self
            .comments
            .values()
            .filter(|c| {
                c.project == project && c.artifact == name && c.created_ms >= artifact.created_ms
            })
            .collect();
        let mut comments: Vec<ArtifactCommentVm> = mine
            .iter()
            .filter(|c| c.author != "agent")
            .map(|c| {
                let pin = if c.anchor.is_empty() || present.contains(&c.anchor) {
                    c.anchor.clone()
                } else {
                    String::new()
                };
                let mut answers: Vec<CommentAnswerVm> = mine
                    .iter()
                    .filter(|a| a.author == "agent" && a.reply_to == c.id)
                    .map(|a| CommentAnswerVm {
                        id: a.id.clone(),
                        text: a.text.clone(),
                        author_name: a.author_name.clone(),
                        version: a.version,
                        created_ms: a.created_ms,
                    })
                    .collect();
                answers.sort_by(|a, b| (a.created_ms, &a.id).cmp(&(b.created_ms, &b.id)));
                ArtifactCommentVm {
                    id: c.id.clone(),
                    anchor: c.anchor.clone(),
                    pin,
                    label: c.label.clone(),
                    version: c.version,
                    text: c.text.clone(),
                    author_name: c.author_name.clone(),
                    to_agent: c.to_agent,
                    answered: c.answered,
                    answered_in: c.answered_in,
                    created_ms: c.created_ms,
                    answers,
                }
            })
            .collect();
        comments.sort_by(|a, b| (a.created_ms, &a.id).cmp(&(b.created_ms, &b.id)));
        let mut pins: BTreeMap<&str, (u32, bool, bool)> = BTreeMap::new();
        for c in &comments {
            let (count, sent, waiting) = pins.entry(&c.pin).or_default();
            *count += 1;
            *sent |= c.to_agent;
            *waiting |= c.to_agent && !c.answered;
        }
        let pins = pins
            .into_iter()
            .map(|(anchor, (count, sent, waiting))| CommentPinVm {
                anchor: anchor.to_owned(),
                count,
                done: sent && !waiting,
            })
            .collect();
        ArtifactCommentsVm { comments, pins }
    }
}

#[cfg(test)]
#[path = "artifacts_test.rs"]
mod tests;
