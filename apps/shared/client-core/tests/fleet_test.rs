//! Machines, their desktops and the usage meters, built from the fleet stream through the core's public surface.

mod support;

use client_core::view::{DesktopVm, FleetView};
use client_core::wire::{self as pb, stream_event::Body};
use client_core::{Core, FLEET};
use support::{core_of, ev};

fn machine(id: &str, name: &str, sandbox: bool, host: bool) -> Body {
    Body::Computer(pb::ComputerChanged {
        machine: Some(pb::Machine {
            id: id.to_owned(),
            name: name.to_owned(),
            screen: Some(pb::MachineScreen {
                sandbox,
                host,
                ..Default::default()
            }),
            ..Default::default()
        }),
    })
}

fn desktop(id: &str, machine: &str, kind: &str, standing: bool, state: &str) -> Body {
    Body::DesktopChanged(pb::DesktopChanged {
        desktop: Some(pb::Desktop {
            id: id.to_owned(),
            machine: machine.to_owned(),
            kind: kind.to_owned(),
            standing,
            state: state.to_owned(),
            ..Default::default()
        }),
        ..Default::default()
    })
}

fn usage(login: &str) -> Body {
    Body::Usage(pb::UsageUpdated {
        usage: Some(pb::Usage {
            login: login.to_owned(),
            ..Default::default()
        }),
    })
}

fn desktop_ids(view: &FleetView) -> Vec<&str> {
    view.desktops.iter().map(|d| d.id.as_str()).collect()
}

#[test]
fn a_fleet_nobody_reported_is_empty_and_not_loaded() {
    assert_eq!(Core::new().fleet(), FleetView::default());
    let mut core = Core::new();
    core.mark_loaded(FLEET);
    assert!(core.fleet().loaded);
    assert_eq!(core.fleet().machines, vec![]);
}

#[test]
fn machines_are_listed_by_name_and_meters_in_the_order_reported() {
    let view = core_of([
        ev(FLEET, 1, "m2", 0, machine("m2", "Zed", false, false)),
        ev(FLEET, 2, "u2", 0, usage("l2")),
        ev(FLEET, 3, "m1", 0, machine("m1", "Ada", false, false)),
        ev(FLEET, 4, "u1", 0, usage("l1")),
        ev(
            FLEET,
            5,
            "x",
            0,
            Body::Computer(pb::ComputerChanged::default()),
        ),
        ev(FLEET, 6, "y", 0, Body::Usage(pb::UsageUpdated::default())),
    ])
    .fleet();
    let names: Vec<&str> = view.machines.iter().map(|m| m.name.as_str()).collect();
    assert_eq!(names, ["Ada", "Zed"]);
    let logins: Vec<&str> = view.usage.iter().map(|u| u.login.as_str()).collect();
    assert_eq!(logins, ["l2", "l1"]);
    assert_eq!(view.desktops, vec![]);
}

#[test]
fn a_machine_reported_again_under_its_id_is_listed_once_with_its_latest_record() {
    let view = core_of([
        ev(FLEET, 1, "m1", 0, machine("m1", "Old name", false, false)),
        ev(FLEET, 2, "m1", 0, machine("m1", "New name", true, false)),
    ])
    .fleet();
    assert_eq!(view.machines.len(), 1);
    assert_eq!(view.machines[0].name, "New name");
    assert!(view.machines[0].desktops);
}

#[test]
fn a_machine_gets_a_standing_desktop_for_each_screen_it_can_show() {
    let view = core_of([
        ev(FLEET, 1, "m1", 0, machine("m1", "Ada", true, true)),
        ev(FLEET, 2, "m2", 0, machine("m2", "Bob", true, false)),
        ev(FLEET, 3, "m3", 0, machine("m3", "Cy", false, true)),
        ev(FLEET, 4, "m4", 0, machine("m4", "Di", false, false)),
    ])
    .fleet();
    assert_eq!(
        desktop_ids(&view),
        ["sandbox:m1", "host:m1", "sandbox:m2", "host:m3"]
    );
    assert_eq!(
        view.desktops[0],
        DesktopVm {
            id: "sandbox:m1".to_owned(),
            machine: "m1".to_owned(),
            kind: "sandbox".to_owned(),
            standing: true,
            state: "off".to_owned(),
            driver: "none".to_owned(),
            title: "Sandbox".to_owned(),
            ..Default::default()
        }
    );
    assert_eq!(view.desktops[1].kind, "host");
    assert_eq!(view.desktops[1].title, "Real screen");
}

#[test]
fn a_reported_standing_desktop_takes_the_place_of_the_one_made_up() {
    let view = core_of([
        ev(FLEET, 1, "m1", 0, machine("m1", "Ada", true, false)),
        ev(
            FLEET,
            2,
            "sandbox:m1",
            0,
            desktop("sandbox:m1", "m1", "sandbox", true, "ready"),
        ),
    ])
    .fleet();
    assert_eq!(desktop_ids(&view), ["sandbox:m1"]);
    assert_eq!(view.desktops[0].state, "ready");
}

#[test]
fn an_agents_desktop_shows_while_it_is_on_and_goes_when_it_is_off() {
    let mut core = core_of([
        ev(FLEET, 1, "m1", 0, machine("m1", "Ada", false, false)),
        ev(
            FLEET,
            2,
            "d1",
            0,
            desktop("d1", "m1", "sandbox", false, "booting"),
        ),
    ]);
    assert_eq!(desktop_ids(&core.fleet()), ["d1"]);
    core.ingest(ev(
        FLEET,
        3,
        "d1",
        0,
        desktop("d1", "m1", "sandbox", false, "off"),
    ));
    assert_eq!(core.fleet().desktops, vec![]);
}

#[test]
fn a_standing_desktop_that_is_off_is_still_listed() {
    let view = core_of([
        ev(FLEET, 1, "m1", 0, machine("m1", "Ada", true, true)),
        ev(
            FLEET,
            2,
            "host:m1",
            0,
            desktop("host:m1", "m1", "host", true, "off"),
        ),
    ])
    .fleet();
    assert_eq!(desktop_ids(&view), ["host:m1", "sandbox:m1"]);
}

#[test]
fn a_desktop_is_dropped_when_its_machine_is_unknown_or_cannot_show_that_screen() {
    let cases: [(&str, Body, bool); 6] = [
        (
            "an agent's desktop on a known machine",
            desktop("d", "m1", "sandbox", false, "ready"),
            true,
        ),
        (
            "an agent's desktop on an unknown machine",
            desktop("d", "gone", "sandbox", false, "ready"),
            false,
        ),
        (
            "a standing sandbox where there are sandboxes",
            desktop("d", "m-sandbox", "sandbox", true, "ready"),
            true,
        ),
        (
            "a standing sandbox where there are none",
            desktop("d", "m1", "sandbox", true, "ready"),
            false,
        ),
        (
            "a standing real screen where it can be shown",
            desktop("d", "m-host", "host", true, "ready"),
            true,
        ),
        (
            "a standing real screen where it cannot",
            desktop("d", "m-sandbox", "host", true, "ready"),
            false,
        ),
    ];
    for (name, body, want) in cases {
        let view = core_of([
            ev(FLEET, 1, "m1", 0, machine("m1", "Plain", false, false)),
            ev(
                FLEET,
                2,
                "m-sandbox",
                0,
                machine("m-sandbox", "Sandboxes", true, false),
            ),
            ev(
                FLEET,
                3,
                "m-host",
                0,
                machine("m-host", "Host", false, true),
            ),
            ev(FLEET, 4, "d", 0, body),
        ])
        .fleet();
        assert_eq!(desktop_ids(&view).contains(&"d"), want, "{name}");
    }
}

#[test]
fn events_on_other_streams_are_not_in_the_fleet() {
    let view = core_of([
        ev("chat:p1", 1, "m1", 0, machine("m1", "Ada", true, true)),
        ev(
            FLEET,
            1,
            "q",
            0,
            Body::DesktopChanged(pb::DesktopChanged::default()),
        ),
        ev(
            FLEET,
            2,
            "r",
            0,
            Body::QuietLine(pb::QuietLine {
                text: "x".to_owned(),
            }),
        ),
    ])
    .fleet();
    assert_eq!(view, FleetView::default());
}
