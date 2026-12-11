use protocol::v1 as pb;

use super::{CommandVm, DesktopVm, FleetView, MachineVm};

fn arg(name: &str) -> pb::CapabilityArg {
    pb::CapabilityArg {
        name: name.to_owned(),
        ..Default::default()
    }
}

#[test]
fn a_command_signature_lists_its_argument_names() {
    let cases: [(&[&str], &str); 3] = [
        (&[], "restart()"),
        (&["service"], "restart(service)"),
        (&["service", "delay"], "restart(service, delay)"),
    ];
    for (args, want) in cases {
        let c = pb::CapabilityCommand {
            name: "restart".to_owned(),
            args: args.iter().map(|a| arg(a)).collect(),
            write: true,
            ..Default::default()
        };
        assert_eq!(
            CommandVm::from(&c),
            CommandVm {
                name: "restart".to_owned(),
                signature: (*want).to_owned(),
                write: true
            }
        );
    }
}

#[test]
fn a_machine_without_screen_abilities_has_no_desktops_or_host_screen() {
    let vm = MachineVm::from(&pb::Machine::default());
    assert!(!vm.desktops && !vm.host && !vm.host_on && !vm.agents_on_host);
}

#[test]
fn a_machine_takes_each_screen_ability_from_its_own_flag() {
    let flags = [
        (true, false, false, false),
        (false, true, false, false),
        (false, false, true, false),
        (false, false, false, true),
    ];
    for (sandbox, host, host_on, agents_on_host) in flags {
        let m = pb::Machine {
            screen: Some(pb::MachineScreen {
                sandbox,
                host,
                host_on,
                agents_on_host,
            }),
            ..Default::default()
        };
        let vm = MachineVm::from(&m);
        assert_eq!(
            (vm.desktops, vm.host, vm.host_on, vm.agents_on_host),
            (sandbox, host, host_on, agents_on_host)
        );
    }
}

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
fn a_desktop_view_carries_the_record() {
    let d = pb::Desktop {
        id: "d1".to_owned(),
        machine: "m1".to_owned(),
        kind: "sandbox".to_owned(),
        standing: false,
        state: "ready".to_owned(),
        driver: "agent".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        title: "Agent desktop".to_owned(),
        driver_harness: "codex".to_owned(),
        run: "r1".to_owned(),
        width: 1280,
        height: 800,
    };
    let want = DesktopVm {
        id: "d1".to_owned(),
        machine: "m1".to_owned(),
        kind: "sandbox".to_owned(),
        standing: false,
        state: "ready".to_owned(),
        driver: "agent".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        title: "Agent desktop".to_owned(),
        driver_harness: "codex".to_owned(),
        run: "r1".to_owned(),
        width: 1280,
        height: 800,
    };
    assert_eq!(DesktopVm::from(&d), want);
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
