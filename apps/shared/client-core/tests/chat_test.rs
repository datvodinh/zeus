//! The chat screen, built from a project's chat stream through the core's public surface.

mod support;

use client_core::view::{Item, ThreadVm};
use client_core::wire::{self as pb, stream_event::Body};
use support::{core_of, ev};

const CHAT: &str = "chat:p1";

fn thread(id: &str, project: &str, state: &str, created_ms: i64, updated_ms: i64) -> pb::Thread {
    pb::Thread {
        id: id.to_owned(),
        project: project.to_owned(),
        state: state.to_owned(),
        created_ms,
        updated_ms,
        ..Default::default()
    }
}

const fn started(t: pb::Thread) -> Body {
    Body::ThreadStarted(pb::ThreadStarted { thread: Some(t) })
}

const fn state(t: pb::Thread) -> Body {
    Body::ThreadState(pb::ThreadState { thread: Some(t) })
}

fn session(s: &str) -> Body {
    Body::SessionState(pb::SessionState {
        state: s.to_owned(),
    })
}

fn approval(id: &str, question: &str) -> pb::Approval {
    pb::Approval {
        id: id.to_owned(),
        status: "pending".to_owned(),
        question: question.to_owned(),
        ..Default::default()
    }
}

fn pull(repo: &str, number: i32) -> Body {
    Body::PullRequestChanged(pb::PullRequestChanged {
        pull_request: Some(pb::PullRequest {
            project: "p1".to_owned(),
            repo: repo.to_owned(),
            number,
            ..Default::default()
        }),
    })
}

fn types(items: &[Item]) -> Vec<String> {
    items
        .iter()
        .map(|i| {
            let v = serde_json::to_value(i).expect("a row is JSON");
            v["type"].as_str().unwrap_or_default().to_owned()
        })
        .collect()
}

#[test]
fn every_kind_of_chat_event_draws_its_row_in_stream_order() {
    let bodies = vec![
        Body::ChatMessage(pb::ChatMessage {
            author: "coordinator".to_owned(),
            text: "On it".to_owned(),
            ..Default::default()
        }),
        Body::UserMessage(pb::UserMessage {
            text: "Fix it".to_owned(),
            ..Default::default()
        }),
        Body::Relay(pb::Relay {
            thread: "t1".to_owned(),
            text: "Use main".to_owned(),
            ..Default::default()
        }),
        Body::AgentMessage(pb::AgentMessage {
            text: "Done".to_owned(),
            ..Default::default()
        }),
        Body::Thought(pb::Thought {
            text: "Hm".to_owned(),
            ..Default::default()
        }),
        Body::ToolCall(pb::ToolCall::default()),
        Body::QuietLine(pb::QuietLine {
            text: "Saved".to_owned(),
        }),
        Body::HostChanged(pb::HostChanged {
            harness: "codex".to_owned(),
            ..Default::default()
        }),
        Body::ModelChanged(pb::ModelChanged {
            model: "opus".to_owned(),
            ..Default::default()
        }),
        Body::RunMoved(pb::RunMoved::default()),
        Body::Decision(pb::Decision {
            question: "Which?".to_owned(),
            options: vec!["a".to_owned(), "b".to_owned()],
            recommended: 1,
            chosen: -1,
        }),
        Body::ApprovalRequested(pb::ApprovalRequested {
            approval: Some(approval("a1", "")),
        }),
        Body::Question(pb::Question {
            id: "q1".to_owned(),
            ..Default::default()
        }),
        Body::ThreadFinished(pb::ThreadFinished {
            summary: "All green".to_owned(),
            ..Default::default()
        }),
        Body::OutputAdded(pb::OutputAdded {
            output: Some(pb::Output {
                id: "o1".to_owned(),
                ..Default::default()
            }),
        }),
        Body::PeerMessage(pb::PeerMessage {
            from_thread: "t2".to_owned(),
            from_title: "Docs".to_owned(),
            text: "FYI".to_owned(),
            ..Default::default()
        }),
        Body::TurnEnd(pb::TurnEnd {
            reason: "end_turn".to_owned(),
            ..Default::default()
        }),
    ];
    let events = bodies.into_iter().zip(1_u64..).map(|(b, seq)| {
        let ts = i64::try_from(seq).expect("a small seq") * 10;
        ev(CHAT, seq, &format!("e{seq}"), ts, b)
    });
    let view = core_of(events).chat("p1");
    assert_eq!(
        types(&view.items),
        [
            "message", "you", "relay", "agent", "thought", "tool", "quiet", "quiet", "quiet",
            "quiet", "decision", "approval", "question", "finished", "output", "message",
            "turnEnd"
        ]
    );
    let quiet: Vec<&str> = view
        .items
        .iter()
        .filter_map(|i| match i {
            Item::Quiet { text, .. } => Some(text.as_str()),
            _ => None,
        })
        .collect();
    assert_eq!(
        quiet,
        [
            "Saved",
            "Coordinator back on Codex",
            "Model: opus from now on",
            "Moved to another computer"
        ]
    );
    let Some(Item::Message {
        id,
        ts_ms,
        author,
        author_name,
        text,
        thread_refs,
        ..
    }) = view.items.get(15)
    else {
        panic!("a peer message draws as a message");
    };
    assert_eq!(
        (
            id.as_str(),
            *ts_ms,
            author.as_str(),
            author_name.as_str(),
            text.as_str()
        ),
        ("e16", 160, "peer", "Docs", "FYI")
    );
    assert_eq!(thread_refs, &["t2"]);
}

#[test]
fn events_that_are_not_rows_draw_nothing() {
    let mut bare = ev(CHAT, 9, "bare", 0, session("idle"));
    bare.body = None;
    let events = vec![
        ev(CHAT, 1, "a", 0, session("idle")),
        ev(CHAT, 2, "b", 0, Body::Plan(pb::PlanUpdate::default())),
        ev(
            CHAT,
            3,
            "c",
            0,
            Body::Computer(pb::ComputerChanged::default()),
        ),
        ev(CHAT, 4, "d", 0, Body::Other(pb::Other::default())),
        ev(
            CHAT,
            5,
            "e",
            0,
            Body::OutputAdded(pb::OutputAdded::default()),
        ),
        ev(
            CHAT,
            6,
            "f",
            0,
            Body::ApprovalRequested(pb::ApprovalRequested::default()),
        ),
        ev(
            CHAT,
            7,
            "g",
            0,
            Body::ThreadStarted(pb::ThreadStarted::default()),
        ),
        ev(CHAT, 8, "h", 0, pull("acme/app", 1)),
        bare,
    ];
    assert_eq!(core_of(events).chat("p1").items, vec![]);
}

#[test]
fn an_approval_that_a_question_asks_about_is_not_drawn_twice() {
    let events = vec![
        ev(
            CHAT,
            1,
            "a1",
            0,
            Body::ApprovalRequested(pb::ApprovalRequested {
                approval: Some(approval("a1", "q1")),
            }),
        ),
        ev(
            CHAT,
            2,
            "a2",
            0,
            Body::ApprovalResolved(pb::ApprovalResolved {
                approval: Some(approval("a2", "")),
            }),
        ),
    ];
    let view = core_of(events).chat("p1");
    assert_eq!(view.items.len(), 1);
    assert!(matches!(&view.items[0], Item::Approval { approval, .. } if approval.id == "a2"));
}

#[test]
fn a_streamed_message_is_one_row_with_the_whole_text_at_its_first_time() {
    let chunk = |text: &str, append: bool| {
        Body::ChatMessage(pb::ChatMessage {
            author: "coordinator".to_owned(),
            text: text.to_owned(),
            append,
            ..Default::default()
        })
    };
    let view = core_of([
        ev(CHAT, 1, "m1", 100, chunk("Hel", false)),
        ev(CHAT, 2, "m1", 200, chunk("lo", true)),
        ev(CHAT, 2, "m1", 300, chunk("lo", true)),
    ])
    .chat("p1");
    let [
        Item::Message {
            id, ts_ms, text, ..
        },
    ] = view.items.as_slice()
    else {
        panic!("one message row, got {:?}", view.items);
    };
    assert_eq!((id.as_str(), *ts_ms, text.as_str()), ("m1", 100, "Hello"));
}

#[test]
fn a_thread_card_shows_the_newest_record_of_its_thread_from_any_stream() {
    let mut core = core_of([
        ev(
            CHAT,
            1,
            "card",
            50,
            started(thread("t1", "p1", "working", 10, 10)),
        ),
        ev(CHAT, 2, "m", 60, session("idle")),
    ]);
    core.ingest(ev(
        "thread:t1",
        1,
        "s",
        70,
        state(thread("t1", "p1", "needs_you", 10, 30)),
    ));
    let view = core.chat("p1");
    let [Item::Thread { id, ts_ms, thread }] = view.items.as_slice() else {
        panic!("one thread card, got {:?}", view.items);
    };
    assert_eq!((id.as_str(), *ts_ms), ("card", 50));
    assert_eq!(thread.state, "needs_you");
    assert_eq!(view.threads.len(), 1);
    assert_eq!(view.threads[0].state, "needs_you");
}

#[test]
fn the_chat_is_working_from_a_running_session_until_the_next_state() {
    let mut core = core_of([ev(CHAT, 1, "s1", 500, session("running"))]);
    let view = core.chat("p1");
    assert!(view.working);
    assert_eq!(view.working_since_ms, 500);

    core.ingest(ev(CHAT, 2, "s2", 900, session("idle")));
    let view = core.chat("p1");
    assert!(!view.working);
    assert_eq!(view.working_since_ms, 0);

    core.ingest(ev(CHAT, 3, "s3", 950, session("running")));
    assert_eq!(core.chat("p1").working_since_ms, 950);
}

#[test]
fn a_finish_is_failed_when_its_kind_or_its_thread_says_so() {
    let finished = |kind: &str, state: &str, seq: u64| {
        let mut e = ev(
            CHAT,
            seq,
            &format!("f{seq}"),
            0,
            Body::ThreadFinished(pb::ThreadFinished {
                thread: Some(thread("t1", "p1", state, 1, 1)),
                ..Default::default()
            }),
        );
        e.kind = kind.to_owned();
        e
    };
    let view = core_of([
        finished("thread.finished", "done", 1),
        finished("thread.failed", "done", 2),
        finished("thread.finished", "failed", 3),
    ])
    .chat("p1");
    let failed: Vec<bool> = view
        .items
        .iter()
        .filter_map(|i| match i {
            Item::Finished { failed, .. } => Some(*failed),
            _ => None,
        })
        .collect();
    assert_eq!(failed, [false, true, true]);
}

#[test]
fn a_row_without_an_id_is_named_by_its_seq() {
    let view = core_of([ev(
        CHAT,
        12,
        "",
        0,
        Body::QuietLine(pb::QuietLine {
            text: "x".to_owned(),
        }),
    )])
    .chat("p1");
    assert!(matches!(&view.items[0], Item::Quiet { id, .. } if id == "seq:12"));
}

#[test]
fn threads_are_listed_newest_first_and_only_for_the_project_asked() {
    let core = core_of([
        ev(
            CHAT,
            1,
            "a",
            0,
            started(thread("t-old", "p1", "done", 100, 100)),
        ),
        ev(
            CHAT,
            2,
            "b",
            0,
            started(thread("t-new", "p1", "working", 300, 300)),
        ),
        ev(
            CHAT,
            3,
            "c",
            0,
            started(thread("t-b", "p1", "working", 200, 200)),
        ),
        ev(
            CHAT,
            4,
            "d",
            0,
            started(thread("t-a", "p1", "working", 200, 200)),
        ),
        ev(
            "chat:p2",
            1,
            "e",
            0,
            started(thread("t-other", "p2", "working", 400, 400)),
        ),
    ]);
    let ids = |v: Vec<ThreadVm>| v.into_iter().map(|t| t.id).collect::<Vec<_>>();
    assert_eq!(ids(core.threads("p1")), ["t-new", "t-b", "t-a", "t-old"]);
    assert_eq!(ids(core.threads("p2")), ["t-other"]);
    assert_eq!(
        ids(core.threads("")),
        ["t-other", "t-new", "t-b", "t-a", "t-old"],
        "no project means every project"
    );
    assert_eq!(
        ids(core.chat("p1").threads),
        ["t-new", "t-b", "t-a", "t-old"]
    );
    assert_eq!(core.threads("p3"), vec![]);
}

#[test]
fn pull_requests_are_listed_by_repo_then_number() {
    let core = core_of([
        ev(CHAT, 1, "a", 0, pull("zeta/web", 2)),
        ev(CHAT, 2, "b", 0, pull("acme/app", 10)),
        ev(CHAT, 3, "c", 0, pull("acme/app", 9)),
    ]);
    let keys: Vec<String> = core
        .chat("p1")
        .pulls
        .iter()
        .map(client_core::view::PullVm::key)
        .collect();
    assert_eq!(keys, ["acme/app#9", "acme/app#10", "zeta/web#2"]);
}

#[test]
fn a_chat_is_loaded_only_once_its_replay_reached_the_head() {
    let mut core = core_of([ev(CHAT, 1, "s", 0, session("idle"))]);
    assert!(!core.chat("p1").loaded);
    core.mark_loaded(CHAT);
    assert!(core.chat("p1").loaded);
    assert!(!core.chat("p2").loaded);
}

#[test]
fn a_project_nobody_wrote_in_has_an_empty_chat_under_its_own_name() {
    let core = core_of([ev(
        CHAT,
        1,
        "m",
        0,
        Body::QuietLine(pb::QuietLine {
            text: "x".to_owned(),
        }),
    )]);
    let view = core.chat("p2");
    assert_eq!(view.project, "p2");
    assert!(view.items.is_empty() && view.threads.is_empty() && view.pulls.is_empty());
    assert!(!view.working);
}
