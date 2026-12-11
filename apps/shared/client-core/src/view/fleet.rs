use serde::Serialize;

use protocol::v1 as pb;

use super::UsageVm;

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct MachineVm {
    pub id: String,
    pub name: String,
    pub role: String,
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
    /// It runs sandbox desktops, one per agent, which a person only watches.
    pub desktops: bool,
    /// It can show its real screen; `host_on` once you turned that on with your passkey, and `agents_on_host` once you
    /// let computer threads drive it.
    pub host: bool,
    pub host_on: bool,
    pub agents_on_host: bool,
    /// It can run a project's coordinator; when it can't, `host_blocker` says why (`capability` | `no_agent`).
    pub can_host: bool,
    pub host_blocker: String,
    /// The projects whose coordinator runs here.
    pub hosted_projects: Vec<String>,
    /// From its public key, as its daemon printed it while it paired (`K7QF 2MXD 9RTA`).
    pub fingerprint: String,
}

/// A desktop on a computer: its real screen, or an agent's while its run lasts.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DesktopVm {
    pub id: String,
    pub machine: String,
    /// sandbox (an agent's) | host (the real screen)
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
        Self {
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
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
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
        Self {
            name: c.name.clone(),
            signature: format!("{}({})", c.name, names.join(", ")),
            write: c.write,
        }
    }
}

impl From<&pb::Machine> for MachineVm {
    fn from(m: &pb::Machine) -> Self {
        Self {
            id: m.id.clone(),
            name: m.name.clone(),
            role: m.role.clone(),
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
            can_host: m.can_host,
            host_blocker: m.host_blocker.clone(),
            hosted_projects: m.hosted_projects.clone(),
            fingerprint: m.fingerprint.clone(),
        }
    }
}

/// How far the pairing a setup code started has got (contract v1.62), by the code's id: the Add a Machine card
/// follows the code it made. Never holds the code itself.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct SetupCodeVm {
    pub id: String,
    /// `waiting`, `joining`, `awaiting_approval`, `approved`, `online` or `failed`
    pub state: String,
    /// `code_used`, `code_expired`, `signature`, `denied`, `approval_timeout` or `stopped`
    pub failure: String,
    pub expires_ms: i64,
    pub machine: String,
    pub machine_name: String,
    pub os: String,
    pub arch: String,
}

impl From<&pb::SetupCode> for SetupCodeVm {
    fn from(c: &pb::SetupCode) -> Self {
        Self {
            id: c.id.clone(),
            state: c.state.clone(),
            failure: c.failure.clone(),
            expires_ms: c.expires_ms,
            machine: c.machine.clone(),
            machine_name: c.machine_name.clone(),
            os: c.os.clone(),
            arch: c.arch.clone(),
        }
    }
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct FleetView {
    /// Every computer but one whose pairing ended before you approved it (`expired`): that one is never offered.
    pub machines: Vec<MachineVm>,
    /// Every computer's desktops: its real screen where it can show it (off until you open it), and agents' open
    /// ones.
    pub desktops: Vec<DesktopVm>,
    pub usage: Vec<UsageVm>,
    pub setup_codes: Vec<SetupCodeVm>,
    pub loaded: bool,
}

#[cfg(test)]
#[path = "fleet_test.rs"]
mod tests;
