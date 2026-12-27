//! One row of a chat or a thread's page from its event (`view::Item`).

use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use crate::Core;
use crate::view::{
    ApprovalVm, ArtifactRefVm, ArtifactVm, ContentVm, FileRefVm, Item, MarksVm, OutputVm,
    QuestionVm, QuoteVm,
};

impl Core {
    pub(crate) fn item(&self, ev: &StreamEvent, in_thread: bool) -> Option<Item> {
        // protocol.md: a `details` event (a host first reached, a retired model) is not the conversation.
        if ev.visibility == "details" {
            return None;
        }
        let id = if ev.id.is_empty() {
            format!("seq:{}", ev.seq)
        } else {
            ev.id.clone()
        };
        let ts_ms = ev.ts_ms;
        Some(match ev.body.as_ref()? {
            Body::ChatMessage(m) => Item::Message {
                id,
                ts_ms,
                author: m.author.clone(),
                author_name: m.author_name.clone(),
                text: m.text.clone(),
                thread_refs: m.thread_refs.clone(),
                approval_refs: m.approval_refs.clone(),
                outputs: m.outputs.iter().map(OutputVm::from).collect(),
                files: m.files.iter().map(FileRefVm::from).collect(),
                artifacts: m.artifacts.iter().map(ArtifactRefVm::from).collect(),
                thread: m.thread.clone(),
                thread_title: m.thread_title.clone(),
                marks: MarksVm::from(m.marks.as_ref()),
            },
            Body::UserMessage(m) => Item::You {
                id,
                ts_ms,
                text: m.text.clone(),
                author_name: m.author_name.clone(),
                author: m.author.clone(),
                marks: MarksVm::from(m.marks.as_ref()),
                quote: QuoteVm::from(m.quote.as_ref()),
            },
            Body::Relay(r) => Item::Relay {
                id,
                ts_ms,
                thread: r.thread.clone(),
                thread_title: r.thread_title.clone(),
                text: r.text.clone(),
            },
            Body::AgentMessage(m) => Item::Agent {
                id,
                ts_ms,
                text: m.text.clone(),
                marks: MarksVm::from(m.marks.as_ref()),
            },
            Body::Thought(t) => Item::Thought {
                id,
                ts_ms,
                text: t.text.clone(),
            },
            Body::ToolCall(t) => {
                let info = t.tool.clone().unwrap_or_default();
                Item::Tool {
                    id,
                    ts_ms,
                    status: t.status.clone(),
                    category: info.category,
                    title: info.title,
                    native: info.native,
                    input: info.input_json,
                    output: t.output.clone(),
                    exit_code: t.exit_code,
                    content: t
                        .content
                        .iter()
                        .map(|c| ContentVm {
                            r#type: c.r#type.clone(),
                            text: c.text.clone(),
                            path: c.path.clone(),
                            diff: c.diff.clone(),
                        })
                        .collect(),
                }
            }
            Body::ThreadStarted(_) | Body::ThreadState(_) if in_thread => return None,
            Body::ThreadStarted(pb::ThreadStarted { thread })
            | Body::ThreadState(pb::ThreadState { thread }) => Item::Thread {
                id,
                ts_ms,
                thread: self.threads.get(&thread.as_ref()?.id).cloned()?,
            },
            Body::QuietLine(q) => Item::Quiet {
                id,
                ts_ms,
                text: q.text.clone(),
            },
            Body::HostChanged(h) => Item::Quiet {
                id,
                ts_ms,
                text: host_line(h),
            },
            Body::ModelChanged(m) => Item::Quiet {
                id,
                ts_ms,
                text: model_line(m),
            },
            Body::RunMoved(_) => Item::Quiet {
                id,
                ts_ms,
                text: "Moved to another machine".to_owned(),
            },
            Body::Decision(d) => Item::Decision {
                id,
                ts_ms,
                question: d.question.clone(),
                options: d.options.clone(),
                recommended: d.recommended,
                chosen: d.chosen,
            },
            Body::ApprovalRequested(pb::ApprovalRequested { approval })
            | Body::ApprovalResolved(pb::ApprovalResolved { approval }) => {
                let a = approval.as_ref()?;
                if !a.question.is_empty() {
                    return None;
                }
                Item::Approval {
                    id,
                    ts_ms,
                    approval: ApprovalVm::from(a),
                }
            }
            Body::Question(q) => Item::Question {
                id,
                ts_ms,
                question: QuestionVm::from(q),
            },
            Body::ThreadFinished(f) => Item::Finished {
                id,
                ts_ms,
                summary: f.summary.clone(),
                failed: ev.kind == "thread.failed"
                    || f.thread.as_ref().is_some_and(|t| t.state == "failed"),
                outputs: f.outputs.iter().map(OutputVm::from).collect(),
            },
            Body::OutputAdded(o) => Item::Output {
                id,
                ts_ms,
                output: OutputVm::from(o.output.as_ref()?),
            },
            Body::PeerMessage(p) => Item::Message {
                id,
                ts_ms,
                author: "peer".into(),
                author_name: p.from_title.clone(),
                text: p.text.clone(),
                thread_refs: vec![p.from_thread.clone()],
                approval_refs: vec![],
                outputs: vec![],
                files: vec![],
                artifacts: vec![],
                thread: String::new(),
                thread_title: String::new(),
                marks: MarksVm::default(),
            },
            Body::ArtifactChanged(c)
                if in_thread && c.artifact.as_ref().is_some_and(|a| !a.retracted) =>
            {
                Item::Artifact {
                    id,
                    ts_ms,
                    artifact: ArtifactVm::from(c.artifact.as_ref()?),
                }
            }
            Body::TurnEnd(t) => Item::TurnEnd {
                id,
                ts_ms,
                reason: t.reason.clone(),
            },
            _ => return None,
        })
    }
}

fn model_line(m: &protocol::v1::ModelChanged) -> String {
    let agent = match m.harness.as_str() {
        "" if m.model.is_empty() => return "Model: the default from now on".into(),
        "" => return format!("Model: {} from now on", m.model),
        "claude-code" => "Claude Code",
        "codex" => "Codex",
        "opencode" => "OpenCode",
        "gemini-cli" => "Gemini CLI",
        "grok-build" => "Grok Build",
        other => other,
    };
    if m.model.is_empty() {
        format!("Now on {agent}")
    } else {
        format!("Now on {agent} \u{b7} {}", m.model)
    }
}

fn host_line(h: &protocol::v1::HostChanged) -> String {
    let who = match h.harness.as_str() {
        "claude-code" => "Claude",
        "codex" => "Codex",
        "opencode" => "OpenCode",
        "gemini-cli" => "Gemini",
        "grok" | "grok-build" => "Grok",
        other => other,
    };
    if h.reason == "no_login" {
        format!(
            "Coordinator on {who}: no machine is signed in for {}",
            h.skipped_model
        )
    } else if h.reason == "error" {
        format!("Coordinator on {who} after an error")
    } else if h.until_ms > 0 {
        format!("Coordinator on {who} until the limit resets")
    } else {
        format!("Coordinator back on {who}")
    }
}

#[cfg(test)]
#[path = "items_test.rs"]
mod tests;
