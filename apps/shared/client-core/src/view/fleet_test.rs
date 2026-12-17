use protocol::v1 as pb;

use super::{CommandVm, DesktopVm, FleetView, MachineVm};

#[test]
fn a_machine_view_carries_the_record() {
    let m = pb::Machine {
        id: "m1".to_owned(),
        name: "Mac".to_owned(),
        role: "worker".to_owned(),
        os: "darwin".to_owned(),
        arch: "arm64".to_owned(),
        apps: vec!["xcode".to_owned()],
        harnesses: vec!["codex".to_owned()],
        status: "approved".to_owned(),
        online: true,
        activity: "idle".to_owned(),
        last_seen_ms: 5,
        last_active_ms: 4,
        repos: vec!["acme/app".to_owned()],
        version: "1.2.3".to_owned(),
        sandbox: true,
        host_scripts: true,
        commands: vec![pb::CapabilityCommand {
            name: "ping".to_owned(),
            ..Default::default()
        }],
        can_host: false,
        host_blocker: "no_agent".to_owned(),
        hosted_projects: vec!["p1".to_owned()],
        fingerprint: "K7QF 2MXD 9RTA".to_owned(),
        ..Default::default()
    };
    let want = MachineVm {
        id: "m1".to_owned(),
        name: "Mac".to_owned(),
        role: "worker".to_owned(),
        os: "darwin".to_owned(),
        arch: "arm64".to_owned(),
        apps: vec!["xcode".to_owned()],
        harnesses: vec!["codex".to_owned()],
        status: "approved".to_owned(),
        online: true,
        activity: "idle".to_owned(),
        last_seen_ms: 5,
        last_active_ms: 4,
        repos: vec!["acme/app".to_owned()],
        version: "1.2.3".to_owned(),
        sandbox: true,
        host_scripts: true,
        commands: vec![CommandVm {
            name: "ping".to_owned(),
            signature: "ping()".to_owned(),
            write: false,
        }],
        desktops: false,
        host: false,
        host_on: false,
        agents_on_host: false,
        can_host: false,
        host_blocker: "no_agent".to_owned(),
        hosted_projects: vec!["p1".to_owned()],
        fingerprint: "K7QF 2MXD 9RTA".to_owned(),
    };
    assert_eq!(MachineVm::from(&m), want);
}

#[test]
fn the_fleet_is_written_as_camel_case_json() {
    let view = FleetView {
        machines: vec![MachineVm {
            host_scripts: true,
            last_seen_ms: 3,
            ..Default::default()
        }],
        desktops: vec![DesktopVm {
            driver_harness: "codex".to_owned(),
            ..Default::default()
        }],
        ..Default::default()
    };
    let v = serde_json::to_value(&view).expect("a view is JSON");
    assert_eq!(v["machines"][0]["hostScripts"], true);
    assert_eq!(v["machines"][0]["lastSeenMs"], 3);
    assert_eq!(v["machines"][0]["agentsOnHost"], false);
    assert_eq!(v["machines"][0]["hostedProjects"], serde_json::json!([]));
    assert_eq!(v["desktops"][0]["driverHarness"], "codex");
    assert_eq!(v["usage"], serde_json::json!([]));
    assert_eq!(v["loaded"], false);
}
