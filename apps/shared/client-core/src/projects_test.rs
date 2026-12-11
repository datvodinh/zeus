use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use super::Core;

fn ev(stream: &str, seq: u64, id: &str, body: Body) -> StreamEvent {
    StreamEvent {
        stream: stream.to_owned(),
        seq,
        id: id.to_owned(),
        body: Some(body),
        ..Default::default()
    }
}

fn agent(text: &str) -> Body {
    Body::AgentMessage(pb::AgentMessage {
        text: text.to_owned(),
        ..Default::default()
    })
}

fn started(id: &str, project: &str) -> Body {
    Body::ThreadStarted(pb::ThreadStarted {
        thread: Some(pb::Thread {
            id: id.to_owned(),
            project: project.to_owned(),
            state: "running".to_owned(),
            ..Default::default()
        }),
    })
}

fn approval(id: &str, project: &str) -> Body {
    Body::ApprovalRequested(pb::ApprovalRequested {
        approval: Some(pb::Approval {
            id: id.to_owned(),
            project: project.to_owned(),
            status: "pending".to_owned(),
            ..Default::default()
        }),
    })
}

fn question(id: &str, project: &str) -> Body {
    Body::Question(pb::Question {
        id: id.to_owned(),
        project: project.to_owned(),
        text: "Which one?".to_owned(),
        ..Default::default()
    })
}

fn removed(project: &str) -> Body {
    Body::ProjectRemoved(pb::ProjectRemoved {
        id: project.to_owned(),
    })
}

/// Two projects with a chat, a thread and an Inbox item each.
fn two_projects() -> Core {
    let mut core = Core::new();
    for (n, p) in ["p1", "p2"].iter().enumerate() {
        let seq = n as u64 + 1;
        core.ingest(ev(&format!("chat:{p}"), 1, "m1", agent("hello")));
        core.ingest(ev(
            &format!("chat:{p}"),
            2,
            &format!("t_{p}"),
            started(&format!("t_{p}"), p),
        ));
        core.ingest(ev(&format!("thread:t_{p}"), 1, "a1", agent("working")));
        core.ingest(ev(
            "inbox",
            seq * 2 - 1,
            &format!("ap:a_{p}"),
            approval(&format!("a_{p}"), p),
        ));
        core.ingest(ev(
            "inbox",
            seq * 2,
            &format!("q:q_{p}"),
            question(&format!("q_{p}"), p),
        ));
        core.mark_loaded(&format!("chat:{p}"));
    }
    core.mark_loaded("inbox");
    core
}

#[test]
fn a_removed_project_leaves_every_view_and_another_stays() {
    let mut core = two_projects();
    assert_eq!(
        core.ingest(ev("projects", 1, "p:p1", removed("p1"))),
        Some("projects".to_owned())
    );
    assert_eq!(core.removed_projects(), vec!["p1".to_owned()]);
    assert!(core.is_removed("p1") && !core.is_removed("p2") && !core.is_removed(""));
    assert!(
        core.chat("p1").items.is_empty(),
        "the chat of a deleted project is gone"
    );
    assert!(core.threads("p1").is_empty() && core.thread_record("t_p1").is_none());
    assert!(core.thread("t_p1").items.is_empty(), "its thread is gone");
    let inbox = core.inbox();
    assert_eq!(
        inbox
            .pending
            .iter()
            .map(|a| a.project.as_str())
            .collect::<Vec<_>>(),
        vec!["p2"]
    );
    assert_eq!(
        inbox
            .questions
            .iter()
            .map(|q| q.project.as_str())
            .collect::<Vec<_>>(),
        vec!["p2"]
    );
    assert_eq!(
        core.chat("p2").items.len(),
        2,
        "the other project keeps its chat"
    );
    assert_eq!(core.threads("p2").len(), 1);
    assert!(
        !core
            .cursors()
            .iter()
            .any(|(s, _)| s.ends_with("p1") || s == "thread:t_p1")
    );
}

#[test]
fn a_late_event_of_a_removed_project_is_not_taken() {
    let mut core = two_projects();
    core.ingest(ev("projects", 1, "p:p1", removed("p1")));
    assert_eq!(core.ingest(ev("chat:p1", 3, "m3", agent("late"))), None);
    assert_eq!(
        core.ingest(ev("inbox", 9, "ap:a_late", approval("a_late", "p1"))),
        Some("inbox".to_owned())
    );
    assert!(core.inbox().pending.iter().all(|a| a.project != "p1"));
    assert_eq!(core.chat("p1").items.len(), 0);
    assert!(
        core.ingest(ev("projects", 1, "p:p1", removed("p1")))
            .is_none(),
        "a replay is a duplicate"
    );
    assert_eq!(core.removed_projects().len(), 1);
}

#[test]
fn a_snapshot_keeps_what_was_removed() {
    let mut core = two_projects();
    core.ingest(ev("projects", 1, "p:p1", removed("p1")));
    core.mark_loaded("projects");
    let mut again = Core::new();
    assert!(again.restore(&core.snapshot(100)));
    assert!(again.is_removed("p1"));
    assert!(again.chat("p1").items.is_empty() && again.threads("p1").is_empty());
    assert_eq!(again.inbox().pending.len(), 1);
}
