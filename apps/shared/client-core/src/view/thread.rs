use serde::Serialize;

use protocol::v1 as pb;

use super::{ChangesVm, Item, OutputVm, PullVm};

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ThreadVm {
    pub id: String,
    pub project: String,
    pub title: String,
    pub goal: String,
    /// working | `needs_you` | `review_ready` | done | failed | paused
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
    /// Messages from threads: accept | ask | refuse, or empty for the workspace's setting.
    pub inbound: String,
    /// A turn is running (the live dot); false between turns.
    pub active: bool,
    /// At rest: resolved, or its turn ended with nothing waiting on anyone. Every place that names it then reads
    /// "Done" and the time, whatever its plan says. A thread still waiting for its first turn has done nothing yet
    /// (`latest` is empty) and is not at rest.
    pub rested: bool,
    pub sign_in: String,
    /// The plan: the step it is on, how many steps, and the current step's text (contract 19). 0, 0, "" before one.
    pub plan_now: i32,
    pub plan_total: i32,
    pub plan_step: String,
    pub changes: ChangesVm,
}

impl From<&pb::Thread> for ThreadVm {
    fn from(t: &pb::Thread) -> Self {
        let n = t.needs.clone().unwrap_or_default();
        Self {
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
            inbound: t.inbound.clone(),
            active: t.active,
            rested: matches!(t.state.as_str(), "done" | "review_ready")
                || (t.state == "working" && !t.active && !t.latest.is_empty()),
            sign_in: t.sign_in.clone(),
            plan_now: t.plan_now,
            plan_total: t.plan_total,
            plan_step: t.plan_step.clone(),
            changes: ChangesVm::from(t.changes.as_ref()),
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
    pub windows: Vec<UsageWindowVm>,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct UsageWindowVm {
    pub name: String,
    pub utilization: f64,
    pub resets_ms: i64,
}

impl From<&pb::UsageWindow> for UsageWindowVm {
    fn from(w: &pb::UsageWindow) -> Self {
        Self {
            name: w.name.clone(),
            utilization: w.utilization,
            resets_ms: w.resets_ms,
        }
    }
}

impl From<&pb::Usage> for UsageVm {
    fn from(u: &pb::Usage) -> Self {
        Self {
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
            windows: u.windows.iter().map(UsageWindowVm::from).collect(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct StepVm {
    pub text: String,
    /// done | now | todo
    pub state: String,
    /// When the step first showed as done, from the plan event that said so; 0 while it isn't.
    pub done_ms: i64,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ContentVm {
    pub r#type: String,
    pub text: String,
    pub path: String,
    pub diff: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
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
        Self {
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

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ScreenVm {
    pub run: String,
    pub live: bool,
    /// agent | you
    pub driving: String,
    pub caption: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ThreadView {
    pub thread: Option<ThreadVm>,
    pub plan: Vec<StepVm>,
    pub items: Vec<Item>,
    pub runs: Vec<RunVm>,
    pub screen: Option<ScreenVm>,
    pub outputs: Vec<OutputVm>,
    /// The project's pull requests this client knows, for the chips.
    pub pulls: Vec<PullVm>,
    /// starting | running | idle | blocked | ended
    pub session: String,
    pub loaded: bool,
}

#[cfg(test)]
#[path = "thread_test.rs"]
mod tests;
