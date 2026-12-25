//! The thread screen, built from a thread's stream through the core's public surface.

mod support;

use client_core::view::{Item, StepVm, ThreadView};
use client_core::wire::{self as pb, stream_event::Body};
use support::{core_of, ev};

const T1: &str = "thread:t1";

fn plan(steps: &[(&str, &str)]) -> Body {
    Body::Plan(pb::PlanUpdate {
        steps: steps
            .iter()
            .map(|(text, state)| pb::ChecklistStep {
                text: (*text).to_owned(),
                state: (*state).to_owned(),
            })
            .collect(),
    })
}

fn step(text: &str, state: &str, done_ms: i64) -> StepVm {
    StepVm {
        text: text.to_owned(),
        state: state.to_owned(),
        done_ms,
    }
}

fn run(id: &str, state: &str) -> Body {
    Body::RunPlaced(pb::RunPlaced {
        run: Some(pb::Run {
            id: id.to_owned(),
            state: state.to_owned(),
            ..Default::default()
        }),
        ..Default::default()
    })
}

fn screen(run: &str, live: bool) -> Body {
    Body::Screen(pb::ScreenInfo {
        run: run.to_owned(),
        live,
        driving: "agent".to_owned(),
        ..Default::default()
    })
}

fn cu(action: &str, text: &str) -> Body {
    Body::CuStep(pb::CuStep {
        action: action.to_owned(),
        text: text.to_owned(),
        ..Default::default()
    })
}

fn session(s: &str) -> Body {
    Body::SessionState(pb::SessionState {
        state: s.to_owned(),
    })
}

fn thread_state(project: &str, state: &str, updated_ms: i64) -> Body {
    Body::ThreadState(pb::ThreadState {
        thread: Some(pb::Thread {
            id: "t1".to_owned(),
            project: project.to_owned(),
            state: state.to_owned(),
            updated_ms,
            ..Default::default()
        }),
    })
}

#[test]
fn a_thread_nobody_heard_of_is_an_empty_screen() {
    let core = core_of([ev("thread:t2", 1, "a", 0, session("running"))]);
    assert_eq!(core.thread("t1"), ThreadView::default());
}

#[test]
fn a_thread_known_only_from_its_chat_card_has_a_record_and_no_rows() {
    let core = core_of([ev(
        "chat:p1",
        1,
        "card",
        0,
        thread_state("p1", "working", 5),
    )]);
    let view = core.thread("t1");
    assert_eq!(view.thread.map(|t| t.state), Some("working".to_owned()));
    assert_eq!(view.items, vec![]);
    assert!(!view.loaded);
}

#[test]
fn the_plan_is_the_latest_one_and_a_step_keeps_the_time_it_was_first_done() {
    let core = core_of([
        ev(
            T1,
            1,
            "p1",
            100,
            plan(&[("read", "now"), ("write", "todo")]),
        ),
        ev(
            T1,
            2,
            "p2",
            200,
            plan(&[("read", "done"), ("write", "now")]),
        ),
        ev(
            T1,
            3,
            "p3",
            300,
            plan(&[("read", "done"), ("write", "done"), ("ship", "now")]),
        ),
    ]);
    assert_eq!(
        core.thread("t1").plan,
        [
            step("read", "done", 200),
            step("write", "done", 300),
            step("ship", "now", 0)
        ]
    );
}

#[test]
fn a_step_that_is_reopened_and_done_again_takes_the_later_time() {
    let core = core_of([
        ev(T1, 1, "p1", 100, plan(&[("read", "done")])),
        ev(T1, 2, "p2", 200, plan(&[("read", "now")])),
        ev(T1, 3, "p3", 300, plan(&[("read", "done")])),
    ]);
    assert_eq!(core.thread("t1").plan, [step("read", "done", 300)]);
}

#[test]
fn an_empty_plan_clears_the_steps() {
    let core = core_of([
        ev(T1, 1, "p1", 100, plan(&[("read", "now")])),
        ev(T1, 2, "p2", 200, plan(&[])),
    ]);
    assert_eq!(core.thread("t1").plan, vec![]);
}

#[test]
fn runs_are_listed_once_each_in_the_order_placed_with_their_latest_state() {
    let core = core_of([
        ev(T1, 1, "a", 0, run("r1", "running")),
        ev(T1, 2, "b", 0, run("r2", "running")),
        ev(T1, 3, "c", 0, run("r1", "finished")),
        ev(T1, 4, "d", 0, Body::RunPlaced(pb::RunPlaced::default())),
    ]);
    let runs: Vec<(String, String)> = core
        .thread("t1")
        .runs
        .into_iter()
        .map(|r| (r.id, r.state))
        .collect();
    assert_eq!(
        runs,
        [
            ("r1".to_owned(), "finished".to_owned()),
            ("r2".to_owned(), "running".to_owned())
        ]
    );
}

#[test]
fn the_screen_caption_follows_the_computer_steps_after_it_appeared() {
    let mut core = core_of([
        ev(T1, 1, "c0", 0, cu("click", "Too early")),
        ev(T1, 2, "r", 0, run("r1", "running")),
    ]);
    assert_eq!(
        core.thread("t1").screen,
        None,
        "a step alone opens no screen"
    );

    core.ingest(ev(T1, 3, "s1", 0, screen("r1", true)));
    let sc = core.thread("t1").screen.expect("a screen");
    assert_eq!(
        (sc.run.as_str(), sc.live, sc.driving.as_str()),
        ("r1", true, "agent")
    );
    assert_eq!(sc.caption, "");

    core.ingest(ev(T1, 4, "c1", 0, cu("click", "Save")));
    core.ingest(ev(T1, 5, "c2", 0, cu("key", "Enter")));
    assert_eq!(
        core.thread("t1").screen.map(|s| s.caption),
        Some("Pressing Enter".to_owned())
    );

    core.ingest(ev(T1, 6, "s2", 0, screen("r1", true)));
    assert_eq!(
        core.thread("t1").screen.map(|s| s.caption),
        Some("Pressing Enter".to_owned()),
        "a new screen event keeps the caption"
    );
}

#[test]
fn a_screen_is_live_only_while_its_run_is_the_latest_and_still_going() {
    let cases: [(&str, Vec<Body>, bool); 7] = [
        (
            "its run is running",
            vec![run("r1", "running"), screen("r1", true)],
            true,
        ),
        (
            "its run finished",
            vec![
                run("r1", "running"),
                screen("r1", true),
                run("r1", "finished"),
            ],
            false,
        ),
        (
            "its run failed",
            vec![
                run("r1", "running"),
                screen("r1", true),
                run("r1", "failed"),
            ],
            false,
        ),
        (
            "a later run was placed",
            vec![
                run("r1", "running"),
                screen("r1", true),
                run("r2", "running"),
            ],
            false,
        ),
        (
            "it belongs to the latest of two runs",
            vec![
                run("r1", "finished"),
                run("r2", "running"),
                screen("r2", true),
            ],
            true,
        ),
        (
            "the stream says it is not live",
            vec![run("r1", "running"), screen("r1", false)],
            false,
        ),
        ("no run was placed", vec![screen("r1", true)], true),
    ];
    for (name, bodies, want) in cases {
        let events = bodies
            .into_iter()
            .zip(1_u64..)
            .map(|(b, seq)| ev(T1, seq, &format!("e{seq}"), 0, b));
        let live = core_of(events).thread("t1").screen.map(|s| s.live);
        assert_eq!(live, Some(want), "{name}");
    }
}

#[test]
fn the_session_is_the_last_state_reported() {
    let mut core = core_of([ev(T1, 1, "a", 0, session("starting"))]);
    assert_eq!(core.thread("t1").session, "starting");
    core.ingest(ev(T1, 2, "b", 0, session("running")));
    core.ingest(ev(T1, 3, "c", 0, session("blocked")));
    assert_eq!(core.thread("t1").session, "blocked");
}

#[test]
fn outputs_are_collected_and_each_also_draws_a_row() {
    let out = |id: &str| {
        Body::OutputAdded(pb::OutputAdded {
            output: Some(pb::Output {
                id: id.to_owned(),
                name: format!("{id}.pdf"),
                ..Default::default()
            }),
        })
    };
    let view = core_of([
        ev(T1, 1, "a", 0, out("o1")),
        ev(T1, 2, "b", 0, Body::OutputAdded(pb::OutputAdded::default())),
        ev(T1, 3, "c", 0, out("o2")),
    ])
    .thread("t1");
    let names: Vec<&str> = view.outputs.iter().map(|o| o.name.as_str()).collect();
    assert_eq!(names, ["o1.pdf", "o2.pdf"]);
    assert_eq!(view.items.len(), 2);
    assert!(matches!(&view.items[1], Item::Output { output, .. } if output.id == "o2"));
}

#[test]
fn inside_a_thread_a_change_of_its_record_is_not_a_row_but_its_finish_is() {
    let t = pb::Thread {
        id: "t1".to_owned(),
        project: "p1".to_owned(),
        updated_ms: 1,
        ..Default::default()
    };
    let view = core_of([
        ev(
            T1,
            1,
            "a",
            0,
            Body::ThreadStarted(pb::ThreadStarted {
                thread: Some(t.clone()),
            }),
        ),
        ev(T1, 2, "b", 0, thread_state("p1", "working", 2)),
        ev(
            T1,
            3,
            "c",
            0,
            Body::AgentMessage(pb::AgentMessage {
                text: "Done".to_owned(),
                ..Default::default()
            }),
        ),
        ev(
            T1,
            4,
            "d",
            0,
            Body::ThreadFinished(pb::ThreadFinished {
                thread: Some(t),
                summary: "Shipped".to_owned(),
                ..Default::default()
            }),
        ),
    ])
    .thread("t1");
    assert_eq!(view.items.len(), 2);
    assert!(matches!(&view.items[0], Item::Agent { text, .. } if text == "Done"));
    assert!(
        matches!(&view.items[1], Item::Finished { summary, failed: false, .. } if summary == "Shipped")
    );
}

#[test]
fn a_failure_that_repeats_the_agents_last_words_does_not_say_them_twice() {
    let says = |text: &str| {
        Body::AgentMessage(pb::AgentMessage {
            text: text.to_owned(),
            ..Default::default()
        })
    };
    let fails = |summary: &str| {
        let mut end = ev(
            T1,
            3,
            "c",
            0,
            Body::ThreadFinished(pb::ThreadFinished {
                summary: summary.to_owned(),
                ..Default::default()
            }),
        );
        end.kind = "thread.failed".to_owned();
        end
    };
    let summary = |end: pb::StreamEvent| {
        let view = core_of([
            ev(T1, 1, "a", 0, says("The file has 412 lines.")),
            ev(T1, 2, "b", 0, says("API Error: overloaded\n")),
            end,
        ])
        .thread("t1");
        match view.items.last() {
            Some(Item::Finished {
                summary,
                failed: true,
                ..
            }) => summary.clone(),
            other => panic!("{other:?}"),
        }
    };
    assert_eq!(summary(fails("API Error: overloaded")), "");
    assert_eq!(
        summary(fails("The computer restarted")),
        "The computer restarted"
    );
}

#[test]
fn a_thread_shows_the_pull_requests_of_its_project_only() {
    let pull = |project: &str, number: i32| {
        Body::PullRequestChanged(pb::PullRequestChanged {
            pull_request: Some(pb::PullRequest {
                project: project.to_owned(),
                repo: "acme/app".to_owned(),
                number,
                ..Default::default()
            }),
        })
    };
    let mut core = core_of([
        ev(T1, 1, "a", 0, pull("p1", 7)),
        ev("chat:p2", 1, "b", 0, pull("p2", 8)),
    ]);
    assert!(
        core.thread("t1").pulls.is_empty(),
        "without a record the thread's project is not known"
    );
    core.ingest(ev(T1, 2, "c", 0, thread_state("p1", "working", 1)));
    let numbers: Vec<i32> = core.thread("t1").pulls.iter().map(|p| p.number).collect();
    assert_eq!(numbers, [7]);
}

#[test]
fn a_thread_is_loaded_only_once_its_replay_reached_the_head() {
    let mut core = core_of([ev(T1, 1, "a", 0, session("running"))]);
    assert!(!core.thread("t1").loaded);
    core.mark_loaded(T1);
    assert!(core.thread("t1").loaded);
    assert!(!core.thread("t2").loaded);
}

#[test]
fn an_event_for_details_stays_out_of_the_conversation() {
    // protocol.md: `details` events (placement, moves, sessions) are not the conversation; the broker sends a
    // thread's first reach of a host and a retired model that way.
    let quiet = |text: &str| {
        Body::QuietLine(pb::QuietLine {
            text: text.to_owned(),
        })
    };
    let mut reached = ev(
        T1,
        1,
        "host:t1:example.com",
        100,
        quiet("Reached example.com"),
    );
    reached.visibility = "details".to_owned();
    let core = core_of([reached, ev(T1, 2, "q2", 200, quiet("Refused: not allowed"))]);
    let texts: Vec<String> = core
        .thread("t1")
        .items
        .into_iter()
        .filter_map(|i| match i {
            Item::Quiet { text, .. } => Some(text),
            _ => None,
        })
        .collect();
    assert_eq!(texts, ["Refused: not allowed"]);
}
