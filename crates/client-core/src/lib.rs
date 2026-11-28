//! Shared client core: folds stream events into state and builds the view model of each screen.
//!
//! The core is sans-IO. A platform shell owns the socket (browser WebSocket, URLSession, Tauri) and hands every
//! `event` frame's stream event to [`Core::ingest`]. After a reconnect the shell resubscribes with
//! [`Core::cursors`], so the broker replays only what was missed. Views are plain structs ([`view`]).

#[cfg(feature = "uniffi")]
uniffi::setup_scaffolding!();

pub mod fold;
pub mod view;

use std::collections::{BTreeMap, HashMap};

use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

pub use protocol::v1 as wire;
use view::*;

/// Version of the core, shown in Details and sent in the hello frame.
pub fn version() -> &'static str {
    env!("CARGO_PKG_VERSION")
}

/// Stream names, as the broker spells them.
pub fn chat_stream(project: &str) -> String {
    format!("chat:{project}")
}
pub fn thread_stream(thread: &str) -> String {
    format!("thread:{thread}")
}
pub const INBOX: &str = "inbox";
pub const FLEET: &str = "fleet";

/// Error from [`Core::ingest`].
#[derive(Debug)]
pub struct BadEvent(pub String);

impl std::fmt::Display for BadEvent {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "bad event: {}", self.0)
    }
}
impl std::error::Error for BadEvent {}

/// Folded state of every stream this client has seen.
#[derive(Default)]
pub struct Core {
    streams: BTreeMap<String, fold::Stream>,
    /// Latest record of each thread across chat cards and thread streams.
    threads: HashMap<String, ThreadVm>,
    /// Streams whose replay reached the head at least once.
    loaded: std::collections::HashSet<String>,
}

impl Core {
    pub fn new() -> Self {
        Self::default()
    }

    /// Folds one stream event given as protojson. Returns the stream it changed, or None for a duplicate.
    pub fn ingest_json(&mut self, json: &str) -> Result<Option<String>, BadEvent> {
        let ev: StreamEvent = serde_json::from_str(json).map_err(|e| BadEvent(e.to_string()))?;
        Ok(self.ingest(ev))
    }

    /// Folds one stream event. Returns the stream it changed, or None for a duplicate.
    pub fn ingest(&mut self, ev: StreamEvent) -> Option<String> {
        let stream = ev.stream.clone();
        if let Some(t) = thread_of(&ev) {
            let newer = self
                .threads
                .get(&t.id)
                .is_none_or(|old| t.updated_ms >= old.updated_ms);
            if newer {
                self.threads.insert(t.id.clone(), t);
            }
        }
        let applied = self.streams.entry(stream.clone()).or_default().apply(ev);
        applied.then_some(stream)
    }

    /// Marks a stream as replayed to its head (the subscribe response arrived).
    pub fn mark_loaded(&mut self, stream: &str) {
        self.streams.entry(stream.to_owned()).or_default();
        self.loaded.insert(stream.to_owned());
    }

    /// Where each known stream stands, for resubscribing after a reconnect.
    pub fn cursors(&self) -> Vec<(String, u64)> {
        self.streams
            .iter()
            .map(|(k, s)| (k.clone(), s.seq))
            .collect()
    }

    /// Everything folded so far, as JSON, so a shell can keep it on disk and show it at the next launch before the
    /// socket is up. Each stream keeps its newest `per_stream` events; its cursor stays, so a resubscribe asks only
    /// for what came after.
    pub fn snapshot(&self, per_stream: usize) -> String {
        let streams: Vec<serde_json::Value> = self
            .streams
            .iter()
            .filter(|(name, _)| self.loaded.contains(*name))
            .map(|(name, st)| {
                let evs: Vec<&StreamEvent> = st.events().collect();
                let keep = &evs[evs.len().saturating_sub(per_stream)..];
                serde_json::json!({ "name": name, "seq": st.seq, "events": keep })
            })
            .collect();
        serde_json::json!({ "v": 1, "streams": streams }).to_string()
    }

    /// Loads a [`Core::snapshot`] into an empty core. Restored streams count as loaded. Returns false (and keeps
    /// nothing) when the JSON is not a snapshot this version reads.
    pub fn restore(&mut self, json: &str) -> bool {
        #[derive(serde::Deserialize)]
        struct Snap {
            v: u32,
            streams: Vec<SnapStream>,
        }
        #[derive(serde::Deserialize)]
        struct SnapStream {
            name: String,
            seq: u64,
            events: Vec<StreamEvent>,
        }
        let Ok(snap) = serde_json::from_str::<Snap>(json) else {
            return false;
        };
        if snap.v != 1 {
            return false;
        }
        for s in snap.streams {
            for ev in s.events {
                let mut ev = ev;
                ev.stream = s.name.clone();
                if let Some(t) = thread_of(&ev) {
                    let newer = self
                        .threads
                        .get(&t.id)
                        .is_none_or(|old| t.updated_ms >= old.updated_ms);
                    if newer {
                        self.threads.insert(t.id.clone(), t);
                    }
                }
                let st = self.streams.entry(s.name.clone()).or_default();
                let key = if ev.id.is_empty() {
                    format!("seq:{}", ev.seq)
                } else {
                    ev.id.clone()
                };
                if !st.items.contains_key(&key) {
                    st.order.push(key.clone());
                }
                st.seq = st.seq.max(ev.seq);
                st.items.insert(key, ev);
            }
            let st = self.streams.entry(s.name.clone()).or_default();
            st.seq = st.seq.max(s.seq);
            self.loaded.insert(s.name);
        }
        true
    }

    /// Forgets a stream (unsubscribed and no longer shown).
    pub fn drop_stream(&mut self, stream: &str) {
        self.streams.remove(stream);
        self.loaded.remove(stream);
    }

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
                        .map(|s| s.caption.clone())
                        .unwrap_or_default();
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
                Some(Body::SessionState(ss)) => out.session = ss.state.clone(),
                Some(Body::OutputAdded(o)) => {
                    if let Some(o) = &o.output {
                        out.outputs.push(OutputVm::from(o));
                    }
                }
                _ => {}
            }
            if let Some(it) = self.item(ev, true) {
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
                Some(Body::ApprovalRequested(pb::ApprovalRequested { approval }))
                | Some(Body::ApprovalResolved(pb::ApprovalResolved { approval })) => {
                    let Some(a) = approval else { continue };
                    let vm = ApprovalVm::from(a);
                    if vm.status == "pending" || vm.status.is_empty() {
                        out.pending.push(vm);
                    } else {
                        out.decided.push(vm);
                    }
                }
                Some(Body::LoginRequired(l))
                    if l.expires_ms == 0 || !l.code.is_empty() || l.paste =>
                {
                    out.logins.push(LoginVm {
                        id: ev.id.clone(),
                        harness: l.harness.clone(),
                        machine: l.machine.clone(),
                        machine_name: l.machine_name.clone(),
                        code: l.code.clone(),
                        url: l.url.clone(),
                        expires_ms: l.expires_ms,
                        paste: l.paste,
                        created_ms: ev.ts_ms,
                    })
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
        out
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
                    if let Some(m) = &c.machine {
                        out.machines.push(MachineVm::from(m));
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
        for m in &out.machines {
            for (kind, has, title) in [
                ("sandbox", m.desktops, "Sandbox"),
                ("host", m.host, "Real screen"),
            ] {
                let id = format!("{kind}:{}", m.id);
                if has && !out.desktops.iter().any(|d| d.id == id) {
                    out.desktops.push(DesktopVm {
                        id,
                        machine: m.id.clone(),
                        kind: kind.into(),
                        standing: true,
                        state: "off".into(),
                        driver: "none".into(),
                        title: title.into(),
                        ..Default::default()
                    });
                }
            }
        }
        out.desktops.retain(|d| {
            out.machines.iter().any(|m| {
                m.id == d.machine
                    && (!d.standing || if d.kind == "host" { m.host } else { m.desktops })
            })
        });
        out
    }

    fn item(&self, ev: &StreamEvent, in_thread: bool) -> Option<Item> {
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
            | Body::ThreadState(pb::ThreadState { thread }) => {
                let tid = thread.as_ref()?.id.clone();
                Item::Thread {
                    id,
                    ts_ms,
                    thread: self.threads.get(&tid).cloned()?,
                }
            }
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
                text: format!("Model: {} from now on", m.model),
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
            Body::BriefPosted(b) => Item::Brief {
                id,
                ts_ms,
                text: b.text.clone(),
                items: b
                    .items
                    .iter()
                    .map(|s| StepVm {
                        text: s.text.clone(),
                        state: s.state.clone(),
                        done_ms: 0,
                    })
                    .collect(),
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

fn thread_of(ev: &StreamEvent) -> Option<ThreadVm> {
    let t = match ev.body.as_ref()? {
        Body::ThreadStarted(t) => t.thread.as_ref(),
        Body::ThreadState(t) => t.thread.as_ref(),
        Body::ThreadFinished(t) => t.thread.as_ref(),
        _ => None,
    }?;
    Some(ThreadVm::from(t))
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
        format!("Coordinator on {who}: no login for {}", h.skipped_model)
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
