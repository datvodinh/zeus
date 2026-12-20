use serde::Serialize;

use protocol::v1 as pb;

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ApprovalVm {
    pub id: String,
    pub project: String,
    pub project_name: String,
    pub thread: String,
    pub thread_title: String,
    pub machine: String,
    pub harness: String,
    pub action: String,
    pub detail: String,
    pub cwd: String,
    pub risk: String,
    pub why: String,
    pub created_ms: i64,
    pub expires_ms: i64,
    pub status: String,
    pub decided_by: String,
    pub count: i32,
    pub facts: Vec<String>,
    pub from_thread: String,
    pub from_title: String,
    pub node_name: String,
    pub write: bool,
    /// The question that asks you about this step; the apps show that instead of the approval.
    pub question: String,
    /// pair: the computer's fingerprint, to compare with what its daemon printed.
    pub fingerprint: String,
}

impl From<&pb::Approval> for ApprovalVm {
    fn from(a: &pb::Approval) -> Self {
        Self {
            id: a.id.clone(),
            project: a.project.clone(),
            project_name: a.project_name.clone(),
            thread: a.thread.clone(),
            thread_title: a.thread_title.clone(),
            machine: a.machine.clone(),
            harness: a.harness.clone(),
            action: a.action.clone(),
            detail: a.detail.clone(),
            cwd: a.cwd.clone(),
            risk: a.risk.clone(),
            why: a.why.clone(),
            created_ms: a.created_ms,
            expires_ms: a.expires_ms,
            status: a.status.clone(),
            decided_by: a.decided_by.clone(),
            count: a.count,
            facts: a.facts.clone(),
            from_thread: a.from_thread.clone(),
            from_title: a.from_title.clone(),
            node_name: a.node_name.clone(),
            write: a.write,
            question: a.question.clone(),
            fingerprint: a.fingerprint.clone(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuestionOptionVm {
    pub label: String,
    pub detail: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuestionItemVm {
    pub prompt: String,
    pub header: String,
    pub options: Vec<QuestionOptionVm>,
    /// Index of the recommended option, -1 for none.
    pub recommended: i32,
    pub multi: bool,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct AnswerVm {
    pub chosen: Vec<i32>,
    pub text: String,
}

/// A machine a project asks to use: one for each item of a question whose action is "machine".
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuestionMachineVm {
    pub id: String,
    pub name: String,
    /// macos, linux or windows.
    pub os: String,
    /// The thread that took an Allow Once given before any thread was named; empty until one does.
    pub used_by: String,
}

/// A question for you (contract 16): from an agent, the coordinator or policy (a confirmation with Allow and Don't
/// allow). The same item shows in the chat, its thread and the Inbox.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuestionVm {
    pub id: String,
    pub project: String,
    pub project_name: String,
    pub thread: String,
    pub thread_title: String,
    /// agent, coordinator or policy.
    pub from: String,
    pub items: Vec<QuestionItemVm>,
    pub allow_text: bool,
    /// For a confirmation: what runs and the exact command or target.
    pub action: String,
    pub detail: String,
    /// open, answered or closed.
    pub state: String,
    pub answers: Vec<AnswerVm>,
    pub answered_from: String,
    pub answered_by: String,
    pub created_ms: i64,
    /// For action "machine": the machines asked for, in the order of the items. Each item's options are Allow Once,
    /// Always Allow and Don't Allow, in that order.
    pub machines: Vec<QuestionMachineVm>,
}

impl From<&pb::Question> for QuestionVm {
    fn from(q: &pb::Question) -> Self {
        let mut items: Vec<QuestionItemVm> = q
            .items
            .iter()
            .map(|i| QuestionItemVm {
                prompt: i.prompt.clone(),
                header: i.header.clone(),
                options: i
                    .options
                    .iter()
                    .map(|o| QuestionOptionVm {
                        label: o.label.clone(),
                        detail: o.detail.clone(),
                    })
                    .collect(),
                recommended: i.recommended,
                multi: i.multi,
            })
            .collect();
        if items.is_empty() && !q.text.is_empty() {
            items.push(QuestionItemVm {
                prompt: q.text.clone(),
                recommended: -1,
                ..Default::default()
            });
        }
        Self {
            id: q.id.clone(),
            project: q.project.clone(),
            project_name: q.project_name.clone(),
            thread: q.thread.clone(),
            thread_title: q.thread_title.clone(),
            from: q.from.clone(),
            allow_text: q.allow_text || q.items.is_empty(),
            items,
            action: q.action.clone(),
            detail: q.detail.clone(),
            state: if q.state.is_empty() {
                "open".to_owned()
            } else {
                q.state.clone()
            },
            answers: q
                .answers
                .iter()
                .map(|a| AnswerVm {
                    chosen: a.chosen.clone(),
                    text: a.text.clone(),
                })
                .collect(),
            answered_from: q.answered_from.clone(),
            answered_by: q.answered_by.clone(),
            created_ms: q.created_ms,
            machines: q
                .machines
                .iter()
                .map(|m| QuestionMachineVm {
                    id: m.id.clone(),
                    name: m.name.clone(),
                    os: m.os.clone(),
                    used_by: m.used_by.clone(),
                })
                .collect(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct LoginVm {
    pub id: String,
    pub harness: String,
    pub machine: String,
    pub machine_name: String,
    pub code: String,
    pub url: String,
    pub expires_ms: i64,
    /// When the sign-in started waiting on you.
    pub created_ms: i64,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct InboxView {
    /// Pending approvals, newest first.
    pub pending: Vec<ApprovalVm>,
    /// Device-code sign-ins waiting on you.
    pub logins: Vec<LoginVm>,
    /// Open questions, oldest first. A confirmation (`from: policy`) is also its approval in `pending`.
    pub questions: Vec<QuestionVm>,
    /// Recently decided, newest first (for Undo and history).
    pub decided: Vec<ApprovalVm>,
    pub loaded: bool,
}

#[cfg(test)]
#[path = "inbox_test.rs"]
mod tests;
