//! View models: what each screen draws, built from folded streams. Every field is always present so UIs never
//! guess defaults. Serialized as camelCase JSON for the web and Tauri; Swift gets the same structs over UniFFI.

use serde::Serialize;

use protocol::v1 as pb;

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ThreadVm {
    pub id: String,
    pub project: String,
    pub title: String,
    pub goal: String,
    /// working | needs_you | review_ready | done | failed | paused
    pub state: String,
    pub reason: String,
    pub fix: String,
    pub latest: String,
    pub harness: String,
    pub provider: String,
    pub model: String,
    pub schedule_label: String,
    pub created_ms: i64,
    pub updated_ms: i64,
    pub needs_kind: String,
    pub needs_env: String,
    /// Messages from threads: accept | ask | refuse, or empty for the environment's setting.
    pub inbound: String,
    /// A turn is running (the live dot); false between turns.
    pub active: bool,
    pub sign_in: String,
    /// The plan: the step it is on, how many steps, and the current step's text (contract 19). 0, 0, "" before one.
    pub plan_now: i32,
    pub plan_total: i32,
    pub plan_step: String,
}

impl From<&pb::Thread> for ThreadVm {
    fn from(t: &pb::Thread) -> Self {
        let n = t.needs.clone().unwrap_or_default();
        ThreadVm {
            id: t.id.clone(),
            project: t.project.clone(),
            title: t.title.clone(),
            goal: t.goal.clone(),
            state: t.state.clone(),
            reason: t.reason.clone(),
            fix: t.fix.clone(),
            latest: t.latest.clone(),
            harness: t.harness.clone(),
            provider: t.provider.clone(),
            model: t.model.clone(),
            schedule_label: t.schedule_label.clone(),
            created_ms: t.created_ms,
            updated_ms: t.updated_ms,
            needs_kind: n.kind,
            needs_env: n.env,
            inbound: t.inbound.clone(),
            active: t.active,
            sign_in: t.sign_in.clone(),
            plan_now: t.plan_now,
            plan_total: t.plan_total,
            plan_step: t.plan_step.clone(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ApprovalVm {
    pub id: String,
    pub project: String,
    pub project_name: String,
    pub thread: String,
    pub thread_title: String,
    pub machine: String,
    pub env: String,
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
}

impl From<&pb::Approval> for ApprovalVm {
    fn from(a: &pb::Approval) -> Self {
        ApprovalVm {
            id: a.id.clone(),
            project: a.project.clone(),
            project_name: a.project_name.clone(),
            thread: a.thread.clone(),
            thread_title: a.thread_title.clone(),
            machine: a.machine.clone(),
            env: a.env.clone(),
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
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct QuestionOptionVm {
    pub label: String,
    pub detail: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct AnswerVm {
    pub chosen: Vec<i32>,
    pub text: String,
}

/// A question for you (contract 16): from an agent, the coordinator or policy (a confirmation with Allow and Don't
/// allow). The same item shows in the chat, its thread and the Inbox.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
    pub env: String,
    /// open, answered or closed.
    pub state: String,
    pub answers: Vec<AnswerVm>,
    pub answered_from: String,
    pub answered_by: String,
    pub created_ms: i64,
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
        QuestionVm {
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
            env: q.env.clone(),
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
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
        let Some(m) = m else { return MarksVm::default() };
        let reply = m.reply.clone().unwrap_or_default();
        let fwd = m.forwarded_to.clone().unwrap_or_default();
        MarksVm {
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
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct FileRefVm {
    pub path: String,
    pub size: i64,
    pub mime: String,
}

impl From<&pb::FileRef> for FileRefVm {
    fn from(f: &pb::FileRef) -> Self {
        FileRefVm {
            path: f.path.clone(),
            size: f.size,
            mime: f.mime.clone(),
        }
    }
}

impl From<&pb::Output> for OutputVm {
    fn from(o: &pb::Output) -> Self {
        OutputVm {
            id: o.id.clone(),
            kind: o.kind.clone(),
            name: o.name.clone(),
            url: o.url.clone(),
            blob: o.blob.clone(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct MachineVm {
    pub id: String,
    pub name: String,
    pub role: String,
    pub env: String,
    pub os: String,
    pub arch: String,
    pub apps: Vec<String>,
    pub harnesses: Vec<String>,
    pub status: String,
    pub online: bool,
    pub activity: String,
    pub last_seen_ms: i64,
    /// When its last run started or ended; 0 if it never ran one.
    pub last_active_ms: i64,
    pub repos: Vec<String>,
    pub version: String,
    pub sandbox: bool,
    pub host_scripts: bool,
    pub commands: Vec<CommandVm>,
    /// It runs sandbox desktops: a standing one you can open, and one per agent.
    pub desktops: bool,
    /// It can show its real screen; host_on once you turned that on with your passkey, and agents_on_host once you
    /// let computer threads drive it.
    pub host: bool,
    pub host_on: bool,
    pub agents_on_host: bool,
}

/// A desktop on a computer: its standing sandbox, or an agent's while its run lasts.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DesktopVm {
    pub id: String,
    pub machine: String,
    /// sandbox | host
    pub kind: String,
    pub standing: bool,
    /// off | booting | ready
    pub state: String,
    /// none | agent | you
    pub driver: String,
    pub thread: String,
    pub thread_title: String,
    pub title: String,
    pub driver_harness: String,
    pub run: String,
    pub width: i32,
    pub height: i32,
}

impl From<&pb::Desktop> for DesktopVm {
    fn from(d: &pb::Desktop) -> Self {
        DesktopVm {
            id: d.id.clone(),
            machine: d.machine.clone(),
            kind: d.kind.clone(),
            standing: d.standing,
            state: d.state.clone(),
            driver: d.driver.clone(),
            thread: d.thread.clone(),
            thread_title: d.thread_title.clone(),
            title: d.title.clone(),
            driver_harness: d.driver_harness.clone(),
            run: d.run.clone(),
            width: d.width,
            height: d.height,
        }
    }
}

/// One command a capability node answers, as its detail lists it.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct CommandVm {
    pub name: String,
    pub signature: String,
    pub write: bool,
}

impl From<&pb::CapabilityCommand> for CommandVm {
    fn from(c: &pb::CapabilityCommand) -> Self {
        let names: Vec<&str> = c.args.iter().map(|a| a.name.as_str()).collect();
        CommandVm {
            name: c.name.clone(),
            signature: format!("{}({})", c.name, names.join(", ")),
            write: c.write,
        }
    }
}

impl From<&pb::Machine> for MachineVm {
    fn from(m: &pb::Machine) -> Self {
        MachineVm {
            id: m.id.clone(),
            name: m.name.clone(),
            role: m.role.clone(),
            env: m.env.clone(),
            os: m.os.clone(),
            arch: m.arch.clone(),
            apps: m.apps.clone(),
            harnesses: m.harnesses.clone(),
            status: m.status.clone(),
            online: m.online,
            activity: m.activity.clone(),
            last_seen_ms: m.last_seen_ms,
            last_active_ms: m.last_active_ms,
            repos: m.repos.clone(),
            version: m.version.clone(),
            sandbox: m.sandbox,
            host_scripts: m.host_scripts,
            commands: m.commands.iter().map(CommandVm::from).collect(),
            desktops: m.screen.as_ref().is_some_and(|s| s.sandbox),
            host: m.screen.as_ref().is_some_and(|s| s.host),
            host_on: m.screen.as_ref().is_some_and(|s| s.host_on),
            agents_on_host: m.screen.as_ref().is_some_and(|s| s.agents_on_host),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct UsageVm {
    pub login: String,
    pub provider: String,
    pub utilization: f64,
    pub window: String,
    pub resets_ms: i64,
    pub status: String,
    pub running: i32,
    pub max_parallel: i32,
    pub spend_today_usd: f64,
    pub spend_cap_usd: f64,
}

impl From<&pb::Usage> for UsageVm {
    fn from(u: &pb::Usage) -> Self {
        UsageVm {
            login: u.login.clone(),
            provider: u.provider.clone(),
            utilization: u.utilization,
            window: u.window.clone(),
            resets_ms: u.resets_ms,
            status: u.status.clone(),
            running: u.running,
            max_parallel: u.max_parallel,
            spend_today_usd: u.spend_today_usd,
            spend_cap_usd: u.spend_cap_usd,
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct StepVm {
    pub text: String,
    /// done | now | todo
    pub state: String,
    /// When the step first showed as done, from the plan event that said so; 0 while it isn't.
    pub done_ms: i64,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ContentVm {
    pub r#type: String,
    pub text: String,
    pub path: String,
    pub diff: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct RunVm {
    pub id: String,
    pub machine: String,
    pub machine_name: String,
    pub state: String,
    pub harness: String,
    pub model: String,
    pub started_ms: i64,
    pub ended_ms: i64,
}

impl From<&pb::Run> for RunVm {
    fn from(r: &pb::Run) -> Self {
        RunVm {
            id: r.id.clone(),
            machine: r.machine.clone(),
            machine_name: r.machine_name.clone(),
            state: r.state.clone(),
            harness: r.harness.clone(),
            model: r.model.clone(),
            started_ms: r.started_ms,
            ended_ms: r.ended_ms,
        }
    }
}

/// One row in a chat or thread, tagged by `type`.
#[derive(Serialize, Clone, Debug, PartialEq)]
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
    Brief {
        id: String,
        ts_ms: i64,
        text: String,
        items: Vec<StepVm>,
    },
    TurnEnd {
        id: String,
        ts_ms: i64,
        reason: String,
    },
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
    pub loaded: bool,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ScreenVm {
    pub run: String,
    pub live: bool,
    /// agent | you
    pub driving: String,
    pub caption: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ThreadView {
    pub thread: Option<ThreadVm>,
    pub plan: Vec<StepVm>,
    pub items: Vec<Item>,
    pub runs: Vec<RunVm>,
    pub screen: Option<ScreenVm>,
    pub outputs: Vec<OutputVm>,
    /// starting | running | idle | blocked | ended
    pub session: String,
    pub loaded: bool,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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
    /// The page shows a code to paste back here (`LoginCode`) instead of one to type there.
    pub paste: bool,
    /// When the sign-in started waiting on you.
    pub created_ms: i64,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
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

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct FleetView {
    pub machines: Vec<MachineVm>,
    /// Every computer's desktops: its standing sandbox (off until you open it), its real screen where it can show
    /// it, and agents' open ones.
    pub desktops: Vec<DesktopVm>,
    pub usage: Vec<UsageVm>,
    pub loaded: bool,
}
