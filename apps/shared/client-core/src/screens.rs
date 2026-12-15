//! What each screen draws, built from the folded streams.

use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use std::collections::HashMap;

use crate::view::{
    ApprovalVm, ChatView, ContentVm, DesktopVm, FileRefVm, FleetView, InboxView, Item, LoginVm,
    MachineVm, MarksVm, ORIGIN_ROW, OutputVm, PullVm, QuestionVm, QuoteVm, RunVm, ScreenVm,
    SetupCodeVm, StepVm, ThreadView, ThreadVm, UsageVm,
};
use crate::{Core, FLEET, INBOX, chat_stream, thread_stream};

impl Core {
    /// All threads this client knows about, newest first.
    pub fn threads(&self, project: &str) -> Vec<ThreadVm> {
        let mut v: Vec<ThreadVm> = self
            .threads
            .values()
            .filter(|t| project.is_empty() || t.project == project)
            .cloned()
            .collect();
        v.sort_by(|a, b| b.created_ms.cmp(&a.created_ms).then(b.id.cmp(&a.id)));
        v
    }

    /// One thread's latest record.
    pub fn thread_record(&self, id: &str) -> Option<ThreadVm> {
        self.threads.get(id).cloned()
    }

    /// The project's pull requests this client knows, in order.
    pub fn pulls(&self, project: &str) -> Vec<PullVm> {
        let mut v: Vec<PullVm> = self
            .pulls
            .values()
            .filter(|p| p.project == project)
            .cloned()
            .collect();
        v.sort_by(|a, b| a.repo.cmp(&b.repo).then(a.number.cmp(&b.number)));
        v
    }

    /// Project chat.
    pub fn chat(&self, project: &str) -> ChatView {
        let name = chat_stream(project);
        let mut items = Vec::new();
        let (mut working, mut working_since_ms) = (false, 0);
        if let Some(s) = self.streams.get(&name) {
            for ev in s.events() {
                if let Some(Body::SessionState(ss)) = &ev.body {
                    working = ss.state == "running";
                    working_since_ms = if working { ev.ts_ms } else { 0 };
                }
                if let Some(it) = self.item(ev, false) {
                    items.push(it);
                }
            }
        }
        ChatView {
            project: project.to_owned(),
            items,
            working,
            working_since_ms,
            threads: self.threads(project),
            pulls: self.pulls(project),
            loaded: self.loaded.contains(&name),
        }
    }

    /// One thread.
    pub fn thread(&self, id: &str) -> ThreadView {
        let name = thread_stream(id);
        let mut out = ThreadView {
            thread: self.threads.get(id).cloned(),
            loaded: self.loaded.contains(&name),
            ..Default::default()
        };
        if let Some(t) = &out.thread {
            out.pulls = self.pulls(&t.project);
        }
        let Some(s) = self.streams.get(&name) else {
            return out;
        };
        let mut plan_seq = 0;
        let mut done_at: HashMap<String, i64> = HashMap::new();
        let mut runs: Vec<(String, RunVm)> = Vec::new();
        for ev in s.events() {
            match &ev.body {
                Some(Body::Plan(p)) if ev.seq >= plan_seq => {
                    plan_seq = ev.seq;
                    out.plan = p
                        .steps
                        .iter()
                        .map(|s| {
                            let done_ms = if s.state == "done" {
                                *done_at.entry(s.text.clone()).or_insert(ev.ts_ms)
                            } else {
                                done_at.remove(&s.text);
                                0
                            };
                            StepVm {
                                text: s.text.clone(),
                                state: s.state.clone(),
                                done_ms,
                            }
                        })
                        .collect();
                }
                Some(Body::RunPlaced(p)) => {
                    if let Some(r) = &p.run {
                        let vm = RunVm::from(r);
                        match runs.iter_mut().find(|(id, _)| *id == r.id) {
                            Some((_, old)) => *old = vm,
                            None => runs.push((r.id.clone(), vm)),
                        }
                    }
                }
                Some(Body::Screen(sc)) => {
                    let caption = out
                        .screen
                        .as_ref()
                        .map_or_else(String::new, |s| s.caption.clone());
                    out.screen = Some(ScreenVm {
                        run: sc.run.clone(),
                        live: sc.live,
                        driving: sc.driving.clone(),
                        caption,
                    });
                }
                Some(Body::CuStep(c)) => {
                    if let Some(sc) = out.screen.as_mut() {
                        sc.caption = cu_caption(c);
                    }
                }
                Some(Body::SessionState(ss)) => out.session.clone_from(&ss.state),
                Some(Body::OutputAdded(o)) => {
                    if let Some(o) = &o.output {
                        out.outputs.push(OutputVm::from(o));
                    }
                }
                _ => {}
            }
            let start = Item::started(ev, out.thread.as_ref(), s.items.get(ORIGIN_ROW));
            if let Some(it) = start.or_else(|| self.item(ev, true)) {
                out.items.push(it);
            }
        }
        // A screen is live only while its run is the latest and still running.
        if let (Some(sc), Some((_, last))) = (out.screen.as_mut(), runs.last())
            && (sc.run != last.id || matches!(last.state.as_str(), "finished" | "failed"))
        {
            sc.live = false;
        }
        out.runs = runs.into_iter().map(|(_, r)| r).collect();
        out
    }

    /// The Inbox: everything waiting on you, across projects.
    pub fn inbox(&self) -> InboxView {
        let mut out = InboxView {
            loaded: self.loaded.contains(INBOX),
            ..Default::default()
        };
        let Some(s) = self.streams.get(INBOX) else {
            return out;
        };
        for ev in s.events() {
            match &ev.body {
                Some(
                    Body::ApprovalRequested(pb::ApprovalRequested { approval })
                    | Body::ApprovalResolved(pb::ApprovalResolved { approval }),
                ) => {
                    let Some(a) = approval else { continue };
                    let vm = ApprovalVm::from(a);
                    if vm.status == "pending" || vm.status.is_empty() {
                        out.pending.push(vm);
                    } else {
                        out.decided.push(vm);
                    }
                }
                Some(Body::LoginRequired(l)) if l.expires_ms == 0 || !l.code.is_empty() => {
                    out.logins.push(LoginVm {
                        id: ev.id.clone(),
                        harness: l.harness.clone(),
                        machine: l.machine.clone(),
                        machine_name: l.machine_name.clone(),
                        code: l.code.clone(),
                        url: l.url.clone(),
                        expires_ms: l.expires_ms,
                        created_ms: ev.ts_ms,
                    });
                }
                Some(Body::Question(q)) if q.state.is_empty() || q.state == "open" => {
                    out.questions.push(QuestionVm::from(q));
                }
                _ => {}
            }
        }
        out.questions.sort_by_key(|q| q.created_ms);
        out.pending.sort_by_key(|a| std::cmp::Reverse(a.created_ms));
        out.decided.reverse();
        self.without_removed(out)
    }

    /// Machines and usage meters.
    pub fn fleet(&self) -> FleetView {
        let mut out = FleetView {
            loaded: self.loaded.contains(FLEET),
            ..Default::default()
        };
        let Some(s) = self.streams.get(FLEET) else {
            return out;
        };
        for ev in s.events() {
            match &ev.body {
                Some(Body::Computer(c)) => {
                    if let Some(m) = c.machine.as_ref().filter(|m| m.status != "expired") {
                        out.machines.push(MachineVm::from(m));
                    }
                }
                Some(Body::SetupCode(c)) => {
                    if let Some(c) = &c.code {
                        out.setup_codes.push(SetupCodeVm::from(c));
                    }
                }
                Some(Body::Usage(u)) => {
                    if let Some(u) = &u.usage {
                        out.usage.push(UsageVm::from(u));
                    }
                }
                Some(Body::DesktopChanged(c)) => {
                    if let Some(d) = c
                        .desktop
                        .as_ref()
                        .filter(|d| d.standing || d.state != "off")
                    {
                        out.desktops.push(DesktopVm::from(d));
                    }
                }
                _ => {}
            }
        }
        out.machines.sort_by(|a, b| a.name.cmp(&b.name));
        for m in out.machines.iter().filter(|m| m.host) {
            let id = format!("host:{}", m.id);
            if !out.desktops.iter().any(|d| d.id == id) {
                out.desktops.push(DesktopVm {
                    id,
                    machine: m.id.clone(),
                    kind: "host".into(),
                    standing: true,
                    state: "off".into(),
                    driver: "none".into(),
                    title: "Real screen".into(),
                    ..Default::default()
                });
            }
        }
        // An agent's desktop lasts as long as its run; only the real screen stands, and only where it can be shown.
        out.desktops.retain(|d| {
            out.machines.iter().any(|m| {
                m.id == d.machine
                    && if d.standing {
                        d.kind == "host" && m.host
                    } else {
                        true
                    }
            })
        });
        out
    }

    fn item(&self, ev: &StreamEvent, in_thread: bool) -> Option<Item> {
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
                text: "Moved to another computer".to_owned(),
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
                thread: String::new(),
                thread_title: String::new(),
                marks: MarksVm::default(),
            },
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
            "Coordinator on {who}: no worker is signed in for {}",
            h.skipped_model
        )
    } else if h.until_ms > 0 {
        format!("Coordinator on {who} until the limit resets")
    } else {
        format!("Coordinator back on {who}")
    }
}

fn cu_caption(c: &protocol::v1::CuStep) -> String {
    match c.action.as_str() {
        "click" | "double_click" => {
            if c.text.is_empty() {
                "Clicking".to_owned()
            } else {
                format!("Clicking {}", c.text)
            }
        }
        "type" => "Typing".to_owned(),
        "key" => format!("Pressing {}", c.text),
        "scroll" => "Scrolling".to_owned(),
        "screenshot" => "Looking".to_owned(),
        other => other.to_owned(),
    }
}

#[cfg(test)]
#[path = "screens_test.rs"]
mod tests;
