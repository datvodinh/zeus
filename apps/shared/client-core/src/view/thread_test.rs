use protocol::v1 as pb;

use super::{RunVm, ScreenVm, StepVm, ThreadView, ThreadVm, UsageVm};
use crate::view::ChangesVm;

fn wire_thread() -> pb::Thread {
    pb::Thread {
        id: "t1".to_owned(),
        project: "p1".to_owned(),
        title: "Fix the fold".to_owned(),
        goal: "No duplicates".to_owned(),
        state: "needs_you".to_owned(),
        reason: "approval".to_owned(),
        fix: "Approve it".to_owned(),
        latest: "Waiting".to_owned(),
        harness: "codex".to_owned(),
        provider: "openai".to_owned(),
        model: "gpt-5".to_owned(),
        schedule_label: "Daily".to_owned(),
        created_ms: 10,
        updated_ms: 20,
        inbound: "ask".to_owned(),
        active: true,
        sign_in: "codex".to_owned(),
        plan_now: 2,
        plan_total: 5,
        plan_step: "Write tests".to_owned(),
        ..Default::default()
    }
}

#[test]
fn a_thread_view_carries_the_record_and_flattens_what_it_needs() {
    let mut t = wire_thread();
    t.needs = Some(pb::Needs {
        kind: "computer".to_owned(),
        ..Default::default()
    });
    t.changes = Some(pb::Changes {
        files: 1,
        additions: 2,
        deletions: 3,
        as_of_ms: 4,
    });
    let want = ThreadVm {
        id: "t1".to_owned(),
        project: "p1".to_owned(),
        title: "Fix the fold".to_owned(),
        goal: "No duplicates".to_owned(),
        state: "needs_you".to_owned(),
        reason: "approval".to_owned(),
        fix: "Approve it".to_owned(),
        latest: "Waiting".to_owned(),
        harness: "codex".to_owned(),
        provider: "openai".to_owned(),
        model: "gpt-5".to_owned(),
        schedule_label: "Daily".to_owned(),
        created_ms: 10,
        updated_ms: 20,
        needs_kind: "computer".to_owned(),
        inbound: "ask".to_owned(),
        active: true,
        rested: false,
        sign_in: "codex".to_owned(),
        plan_now: 2,
        plan_total: 5,
        plan_step: "Write tests".to_owned(),
        changes: ChangesVm {
            files: 1,
            additions: 2,
            deletions: 3,
            as_of_ms: 4,
        },
    };
    assert_eq!(ThreadVm::from(&t), want);
}

#[test]
fn a_thread_without_needs_or_changes_has_them_empty() {
    let vm = ThreadVm::from(&wire_thread());
    assert_eq!(vm.needs_kind, "");
    assert_eq!(vm.changes, ChangesVm::default());
}

#[test]
fn a_usage_meter_and_a_run_carry_every_field() {
    let u = pb::Usage {
        login: "l1".to_owned(),
        provider: "anthropic".to_owned(),
        utilization: 0.5,
        window: "5h".to_owned(),
        resets_ms: 100,
        status: "ok".to_owned(),
        running: 2,
        max_parallel: 4,
        spend_today_usd: 1.25,
        spend_cap_usd: 10.0,
    };
    let want = UsageVm {
        login: "l1".to_owned(),
        provider: "anthropic".to_owned(),
        utilization: 0.5,
        window: "5h".to_owned(),
        resets_ms: 100,
        status: "ok".to_owned(),
        running: 2,
        max_parallel: 4,
        spend_today_usd: 1.25,
        spend_cap_usd: 10.0,
    };
    assert_eq!(UsageVm::from(&u), want);

    let r = pb::Run {
        id: "r1".to_owned(),
        thread: "t1".to_owned(),
        machine: "m1".to_owned(),
        machine_name: "Mac".to_owned(),
        state: "running".to_owned(),
        harness: "codex".to_owned(),
        model: "gpt-5".to_owned(),
        started_ms: 5,
        ended_ms: 0,
    };
    let want = RunVm {
        id: "r1".to_owned(),
        machine: "m1".to_owned(),
        machine_name: "Mac".to_owned(),
        state: "running".to_owned(),
        harness: "codex".to_owned(),
        model: "gpt-5".to_owned(),
        started_ms: 5,
        ended_ms: 0,
    };
    assert_eq!(RunVm::from(&r), want);
}

#[test]
fn a_thread_screen_is_written_with_every_field_present_and_camel_case_names() {
    let view = ThreadView {
        thread: Some(ThreadVm {
            plan_now: 1,
            needs_kind: "computer".to_owned(),
            ..Default::default()
        }),
        plan: vec![StepVm {
            text: "one".to_owned(),
            state: "done".to_owned(),
            done_ms: 9,
        }],
        screen: Some(ScreenVm::default()),
        ..Default::default()
    };
    let v = serde_json::to_value(&view).expect("a view is JSON");
    assert_eq!(v["thread"]["planNow"], 1);
    assert_eq!(v["thread"]["needsKind"], "computer");
    assert_eq!(v["thread"]["scheduleLabel"], "");
    assert_eq!(v["plan"][0]["doneMs"], 9);
    assert_eq!(v["screen"]["live"], false);
    for key in ["items", "runs", "outputs", "pulls"] {
        assert_eq!(v[key], serde_json::json!([]), "{key} is an empty list");
    }
    assert_eq!(v["session"], "");
    assert_eq!(v["loaded"], false);

    let empty = serde_json::to_value(ThreadView::default()).expect("a view is JSON");
    assert!(empty["thread"].is_null());
    assert!(empty["screen"].is_null());
}

#[test]
fn a_thread_is_at_rest_once_resolved_or_once_its_turn_ended() {
    let cases = [
        ("working", true, "Ran the tests", false),
        ("working", false, "Ran the tests", true),
        ("working", false, "", false),
        ("review_ready", false, "", true),
        ("review_ready", true, "Ran the tests", true),
        ("done", false, "", true),
        ("needs_you", false, "Ran the tests", false),
        ("paused", false, "Ran the tests", false),
        ("failed", false, "Ran the tests", false),
        ("", false, "", false),
    ];
    for (state, active, latest, want) in cases {
        let t = pb::Thread {
            state: state.to_owned(),
            active,
            latest: latest.to_owned(),
            plan_now: 1,
            plan_total: 5,
            ..Default::default()
        };
        assert_eq!(
            ThreadVm::from(&t).rested,
            want,
            "state {state:?}, in a turn: {active}, latest {latest:?}"
        );
    }
}
