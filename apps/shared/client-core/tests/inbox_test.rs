//! The Inbox, built from the inbox stream through the core's public surface.

mod support;

use client_core::view::InboxView;
use client_core::wire::{self as pb, stream_event::Body};
use client_core::{Core, INBOX};
use support::{core_of, ev};

fn approval(id: &str, status: &str, created_ms: i64) -> pb::Approval {
    pb::Approval {
        id: id.to_owned(),
        status: status.to_owned(),
        created_ms,
        ..Default::default()
    }
}

const fn requested(a: pb::Approval) -> Body {
    Body::ApprovalRequested(pb::ApprovalRequested { approval: Some(a) })
}

const fn resolved(a: pb::Approval) -> Body {
    Body::ApprovalResolved(pb::ApprovalResolved { approval: Some(a) })
}

fn question(id: &str, state: &str, created_ms: i64) -> Body {
    Body::Question(pb::Question {
        id: id.to_owned(),
        state: state.to_owned(),
        created_ms,
        ..Default::default()
    })
}

fn login(code: &str, expires_ms: i64) -> Body {
    Body::LoginRequired(pb::LoginRequired {
        harness: "codex".to_owned(),
        machine: "m1".to_owned(),
        machine_name: "Mac".to_owned(),
        code: code.to_owned(),
        url: "https://example.test/device".to_owned(),
        expires_ms,
        ..Default::default()
    })
}

fn ids<T>(list: &[T], id: impl Fn(&T) -> &str) -> Vec<String> {
    list.iter().map(|x| id(x).to_owned()).collect()
}

#[test]
fn an_inbox_nobody_wrote_to_is_empty_and_not_loaded() {
    assert_eq!(Core::new().inbox(), InboxView::default());
    let mut core = Core::new();
    core.mark_loaded(INBOX);
    assert_eq!(
        core.inbox(),
        InboxView {
            loaded: true,
            ..Default::default()
        }
    );
}

#[test]
fn approvals_wait_while_pending_or_unmarked_and_are_decided_otherwise() {
    let view = core_of([
        ev(INBOX, 1, "a1", 0, requested(approval("a1", "pending", 10))),
        ev(INBOX, 2, "a2", 0, requested(approval("a2", "", 20))),
        ev(INBOX, 3, "a3", 0, resolved(approval("a3", "approved", 30))),
        ev(INBOX, 4, "a4", 0, resolved(approval("a4", "denied", 40))),
        ev(INBOX, 5, "a5", 0, requested(approval("a5", "expired", 50))),
        ev(INBOX, 6, "a6", 0, resolved(approval("a6", "pending", 60))),
    ])
    .inbox();
    assert_eq!(ids(&view.pending, |a| &a.id), ["a6", "a2", "a1"]);
    assert_eq!(ids(&view.decided, |a| &a.id), ["a5", "a4", "a3"]);
}

#[test]
fn pending_approvals_are_newest_first_by_when_they_were_asked() {
    let view = core_of([
        ev(INBOX, 1, "a1", 0, requested(approval("a1", "pending", 200))),
        ev(INBOX, 2, "a2", 0, requested(approval("a2", "pending", 300))),
        ev(INBOX, 3, "a3", 0, requested(approval("a3", "pending", 100))),
    ])
    .inbox();
    assert_eq!(ids(&view.pending, |a| &a.id), ["a2", "a1", "a3"]);
}

#[test]
fn a_resolved_approval_moves_from_waiting_to_decided() {
    let mut core = core_of([
        ev(INBOX, 1, "a1", 0, requested(approval("a1", "pending", 10))),
        ev(INBOX, 2, "a2", 0, requested(approval("a2", "pending", 20))),
    ]);
    let mut done = approval("a1", "approved", 10);
    done.decided_by = "you".to_owned();
    core.ingest(ev(INBOX, 3, "a1", 0, resolved(done)));
    let view = core.inbox();
    assert_eq!(ids(&view.pending, |a| &a.id), ["a2"]);
    assert_eq!(ids(&view.decided, |a| &a.id), ["a1"]);
    assert_eq!(view.decided[0].decided_by, "you");
}

#[test]
fn an_approval_a_question_asks_about_still_waits_in_the_inbox() {
    let mut a = approval("a1", "pending", 10);
    a.question = "q1".to_owned();
    let view = core_of([
        ev(INBOX, 1, "a1", 0, requested(a)),
        ev(INBOX, 2, "q1", 0, question("q1", "open", 10)),
    ])
    .inbox();
    assert_eq!(ids(&view.pending, |a| &a.id), ["a1"]);
    assert_eq!(ids(&view.questions, |q| &q.id), ["q1"]);
}

#[test]
fn only_open_questions_wait_oldest_first() {
    let view = core_of([
        ev(INBOX, 1, "q1", 0, question("q1", "open", 300)),
        ev(INBOX, 2, "q2", 0, question("q2", "", 100)),
        ev(INBOX, 3, "q3", 0, question("q3", "answered", 50)),
        ev(INBOX, 4, "q4", 0, question("q4", "closed", 60)),
        ev(INBOX, 5, "q5", 0, question("q5", "open", 200)),
    ])
    .inbox();
    assert_eq!(ids(&view.questions, |q| &q.id), ["q2", "q5", "q1"]);
    assert!(view.questions.iter().all(|q| q.state == "open"));
}

#[test]
fn an_answered_question_leaves_the_inbox() {
    let mut core = core_of([ev(INBOX, 1, "q1", 0, question("q1", "open", 10))]);
    assert_eq!(core.inbox().questions.len(), 1);
    core.ingest(ev(INBOX, 2, "q1", 0, question("q1", "answered", 10)));
    assert_eq!(core.inbox().questions, vec![]);
}

#[test]
fn a_sign_in_waits_while_it_has_a_code_or_never_expires() {
    let view = core_of([
        ev(INBOX, 1, "l1", 111, login("ABCD-1234", 9000)),
        ev(INBOX, 2, "l2", 222, login("", 0)),
        ev(INBOX, 3, "l3", 333, login("", 9000)),
        ev(INBOX, 4, "l4", 444, login("WXYZ", 0)),
    ])
    .inbox();
    assert_eq!(ids(&view.logins, |l| &l.id), ["l1", "l2", "l4"]);
    let first = &view.logins[0];
    assert_eq!(
        (
            first.harness.as_str(),
            first.machine.as_str(),
            first.machine_name.as_str(),
            first.code.as_str(),
            first.url.as_str(),
            first.expires_ms,
            first.created_ms
        ),
        (
            "codex",
            "m1",
            "Mac",
            "ABCD-1234",
            "https://example.test/device",
            9000,
            111
        )
    );
}

#[test]
fn a_sign_in_whose_code_was_taken_away_leaves_the_inbox() {
    let mut core = core_of([ev(INBOX, 1, "l1", 0, login("ABCD", 9000))]);
    assert_eq!(core.inbox().logins.len(), 1);
    core.ingest(ev(INBOX, 2, "l1", 0, login("", 9000)));
    assert_eq!(core.inbox().logins, vec![]);
}

#[test]
fn events_that_ask_nothing_of_you_are_not_in_the_inbox() {
    let view = core_of([
        ev(
            INBOX,
            1,
            "a",
            0,
            Body::ApprovalRequested(pb::ApprovalRequested::default()),
        ),
        ev(
            INBOX,
            2,
            "b",
            0,
            Body::ApprovalResolved(pb::ApprovalResolved::default()),
        ),
        ev(
            INBOX,
            3,
            "c",
            0,
            Body::QuietLine(pb::QuietLine {
                text: "x".to_owned(),
            }),
        ),
        ev(
            "chat:p1",
            1,
            "d",
            0,
            requested(approval("elsewhere", "pending", 1)),
        ),
    ])
    .inbox();
    assert_eq!(view, InboxView::default());
}
