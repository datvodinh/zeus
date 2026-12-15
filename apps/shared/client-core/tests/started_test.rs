//! The first row of a thread's page: how it started.

mod support;

use client_core::view::{FileRefVm, Item, StartedFromVm};
use client_core::wire::{self as pb, stream_event::Body};
use support::{core_of, ev};

const T1: &str = "thread:t1";

fn record(goal: &str, state: &str, schedule: &str) -> pb::Thread {
    pb::Thread {
        id: "t1".to_owned(),
        project: "p1".to_owned(),
        goal: goal.to_owned(),
        state: state.to_owned(),
        schedule_label: schedule.to_owned(),
        ..Default::default()
    }
}

fn started(goal: &str) -> Body {
    Body::ThreadStarted(pb::ThreadStarted {
        thread: Some(record(goal, "working", "")),
    })
}

fn origin(by: &str, from: Vec<pb::StartedFrom>) -> Body {
    Body::ThreadOrigin(pb::ThreadOrigin {
        by: by.to_owned(),
        from,
    })
}

fn said(text: &str) -> Body {
    Body::AgentMessage(pb::AgentMessage {
        text: text.to_owned(),
        ..Default::default()
    })
}

struct Start {
    by: String,
    title: String,
    from: Vec<StartedFromVm>,
    brief_label: String,
    brief: String,
    ts_ms: i64,
}

fn first(items: &[Item]) -> Start {
    match items.first() {
        Some(Item::Started {
            by,
            title,
            from,
            brief_label,
            brief,
            ts_ms,
            ..
        }) => Start {
            by: by.clone(),
            title: title.clone(),
            from: from.clone(),
            brief_label: brief_label.clone(),
            brief: brief.clone(),
            ts_ms: *ts_ms,
        },
        other => panic!("the first row is not the start: {other:?}"),
    }
}

#[test]
fn a_thread_opens_on_your_message_and_the_brief_it_was_started_with() {
    let from = pb::StartedFrom {
        id: "m1".to_owned(),
        ts_ms: 90,
        author_name: "Dana".to_owned(),
        text: "Fix the export button".to_owned(),
        files: vec![pb::FileRef {
            path: "uploads/shot.png".to_owned(),
            size: 12,
            mime: "image/png".to_owned(),
        }],
    };
    let core = core_of([
        ev(
            T1,
            1,
            "thread",
            100,
            started("Find why export does nothing"),
        ),
        ev(T1, 2, "origin", 100, origin("coordinator", vec![from])),
        ev(T1, 3, "a1", 110, said("Looking")),
    ]);
    let view = core.thread("t1");
    let s = first(&view.items);
    assert_eq!(s.by, "coordinator");
    assert_eq!(s.title, "Started from the project chat");
    assert_eq!(s.brief_label, "Coordinator's brief");
    assert_eq!(s.brief, "Find why export does nothing");
    assert_eq!(s.ts_ms, 100);
    assert_eq!(
        s.from,
        vec![StartedFromVm {
            id: "m1".to_owned(),
            ts_ms: 90,
            author_name: "Dana".to_owned(),
            text: "Fix the export button".to_owned(),
            files: vec![FileRefVm {
                path: "uploads/shot.png".to_owned(),
                size: 12,
                mime: "image/png".to_owned(),
            }],
        }]
    );
    assert_eq!(
        view.items.len(),
        2,
        "the origin is part of the start, not a row of its own"
    );
}

#[test]
fn the_start_stays_first_and_keeps_its_time_after_the_thread_changes_state() {
    let later = Body::ThreadState(pb::ThreadState {
        thread: Some(record("Tidy the docs", "review_ready", "")),
    });
    let core = core_of([
        ev(T1, 1, "thread", 100, started("Tidy the docs")),
        ev(T1, 2, "origin", 100, origin("you", vec![])),
        ev(T1, 3, "a1", 110, said("Done")),
        ev(T1, 4, "thread", 500, later),
    ]);
    let view = core.thread("t1");
    let s = first(&view.items);
    assert_eq!((s.by.as_str(), s.ts_ms), ("you", 100));
    assert_eq!(s.title, "Started by you");
    assert!(matches!(view.items.get(1), Some(Item::Agent { .. })));
}

#[test]
fn a_thread_you_started_shows_your_words_once_as_yours() {
    let core = core_of([
        ev(T1, 1, "thread", 100, started("Tidy the docs")),
        ev(T1, 2, "origin", 100, origin("you", vec![])),
    ]);
    let s = first(&core.thread("t1").items);
    assert_eq!(s.from.len(), 1);
    assert_eq!(
        (s.from[0].text.as_str(), s.from[0].ts_ms),
        ("Tidy the docs", 100)
    );
    assert_eq!((s.brief.as_str(), s.brief_label.as_str()), ("", ""));

    let forwarded = pb::StartedFrom {
        id: "m1".to_owned(),
        text: "Tidy the docs".to_owned(),
        ..Default::default()
    };
    let core = core_of([
        ev(T1, 1, "thread", 100, started("Tidy the docs")),
        ev(T1, 2, "origin", 100, origin("you", vec![forwarded])),
    ]);
    let s = first(&core.thread("t1").items);
    assert_eq!(
        s.from.len(),
        1,
        "the message you forwarded is the start, not a second copy"
    );
    assert_eq!(s.from[0].id, "m1");
    assert_eq!(s.brief, "");
}

#[test]
fn a_thread_from_before_origins_still_shows_its_brief() {
    let core = core_of([
        ev(T1, 1, "thread", 100, started("Summarise the week")),
        ev(T1, 2, "a1", 110, said("Here it is")),
    ]);
    let s = first(&core.thread("t1").items);
    assert_eq!((s.by.as_str(), s.title.as_str()), ("", "Started"));
    assert_eq!(
        (s.brief_label.as_str(), s.brief.as_str()),
        ("Brief", "Summarise the week")
    );
    assert_eq!(s.from, vec![]);
}

#[test]
fn a_scheduled_thread_is_known_by_its_label_even_without_an_origin() {
    let body = Body::ThreadStarted(pb::ThreadStarted {
        thread: Some(record(
            "Check the backups",
            "working",
            "Scheduled · daily 8 AM",
        )),
    });
    let core = core_of([ev(T1, 1, "thread", 100, body)]);
    let s = first(&core.thread("t1").items);
    assert_eq!(
        (s.by.as_str(), s.title.as_str()),
        ("schedule", "Scheduled · daily 8 AM")
    );
    assert_eq!(
        (s.brief_label.as_str(), s.brief.as_str()),
        ("The schedule's task", "Check the backups")
    );
}

#[test]
fn the_chat_shows_a_thread_as_its_card_not_as_a_start() {
    let core = core_of([ev(
        "chat:p1",
        1,
        "card:t1",
        100,
        started("Find why export does nothing"),
    )]);
    let items = core.chat("p1").items;
    assert!(
        matches!(items.as_slice(), [Item::Thread { .. }]),
        "{items:?}"
    );
}
