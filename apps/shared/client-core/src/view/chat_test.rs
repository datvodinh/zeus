use protocol::v1 as pb;

use super::{ChatView, FileRefVm, Item, MarksVm, OutputVm, ReactionVm};
use crate::view::{ArtifactRefVm, ArtifactVm, ContentVm, QuoteVm};

#[test]
fn a_message_without_marks_has_them_all_empty() {
    let m = MarksVm::from(None);
    assert_eq!(m, MarksVm::default());
    assert!(m.reactions.is_empty() && !m.deleted && m.edited_ms == 0);
}

#[test]
fn marks_flatten_the_reply_and_the_forward() {
    let marks = pb::MessageMarks {
        reactions: vec![pb::Reaction {
            emoji: "+1".to_owned(),
            by: "thread".to_owned(),
            thread: "t1".to_owned(),
            thread_title: "Fold fix".to_owned(),
        }],
        edited_ms: 5,
        deleted: true,
        reply: Some(pb::ReplyRef {
            message: "m0".to_owned(),
            author: "human".to_owned(),
            author_name: "Ada".to_owned(),
            excerpt: "Can you".to_owned(),
        }),
        forwarded_to: Some(pb::ForwardRef {
            thread: "t2".to_owned(),
            thread_title: "Docs".to_owned(),
            message: "m9".to_owned(),
        }),
        forwarded_from: "t3".to_owned(),
        forwarded_from_title: "Research".to_owned(),
    };
    let want = MarksVm {
        reactions: vec![ReactionVm {
            emoji: "+1".to_owned(),
            by: "thread".to_owned(),
            thread: "t1".to_owned(),
            thread_title: "Fold fix".to_owned(),
        }],
        edited_ms: 5,
        deleted: true,
        reply_message: "m0".to_owned(),
        reply_author: "human".to_owned(),
        reply_name: "Ada".to_owned(),
        reply_excerpt: "Can you".to_owned(),
        forwarded_to: "t2".to_owned(),
        forwarded_to_title: "Docs".to_owned(),
        forwarded_from: "t3".to_owned(),
        forwarded_from_title: "Research".to_owned(),
    };
    assert_eq!(MarksVm::from(Some(&marks)), want);
}

#[test]
fn marks_without_a_reply_or_forward_leave_those_fields_empty() {
    let marks = pb::MessageMarks {
        edited_ms: 5,
        ..Default::default()
    };
    let got = MarksVm::from(Some(&marks));
    assert_eq!(
        got,
        MarksVm {
            edited_ms: 5,
            ..Default::default()
        }
    );
}

#[test]
fn a_file_and_an_output_carry_their_fields() {
    let f = pb::FileRef {
        path: "notes/plan.md".to_owned(),
        size: 120,
        mime: "text/markdown".to_owned(),
    };
    assert_eq!(
        FileRefVm::from(&f),
        FileRefVm {
            path: "notes/plan.md".to_owned(),
            size: 120,
            mime: "text/markdown".to_owned()
        }
    );
    let o = pb::Output {
        id: "o1".to_owned(),
        kind: "file".to_owned(),
        name: "report.pdf".to_owned(),
        url: "https://example.test/o1".to_owned(),
        blob: "sha256:abc".to_owned(),
        ..Default::default()
    };
    assert_eq!(
        OutputVm::from(&o),
        OutputVm {
            id: "o1".to_owned(),
            kind: "file".to_owned(),
            name: "report.pdf".to_owned(),
            url: "https://example.test/o1".to_owned(),
            blob: "sha256:abc".to_owned()
        }
    );
}

#[test]
fn every_row_is_tagged_with_its_type_in_camel_case() {
    let id = || "i".to_owned();
    let rows = [
        (
            "message",
            Item::Message {
                id: id(),
                ts_ms: 1,
                author: String::new(),
                author_name: String::new(),
                text: String::new(),
                thread_refs: vec![],
                approval_refs: vec![],
                outputs: vec![],
                files: vec![],
                artifacts: vec![],
                thread: String::new(),
                thread_title: String::new(),
                marks: MarksVm::default(),
            },
        ),
        (
            "you",
            Item::You {
                id: id(),
                ts_ms: 1,
                text: String::new(),
                author_name: String::new(),
                author: String::new(),
                marks: MarksVm::default(),
                quote: QuoteVm::default(),
            },
        ),
        (
            "agent",
            Item::Agent {
                id: id(),
                ts_ms: 1,
                text: String::new(),
                marks: MarksVm::default(),
            },
        ),
        (
            "thought",
            Item::Thought {
                id: id(),
                ts_ms: 1,
                text: String::new(),
            },
        ),
        (
            "quiet",
            Item::Quiet {
                id: id(),
                ts_ms: 1,
                text: String::new(),
            },
        ),
        (
            "turnEnd",
            Item::TurnEnd {
                id: id(),
                ts_ms: 1,
                reason: String::new(),
            },
        ),
        (
            "finished",
            Item::Finished {
                id: id(),
                ts_ms: 1,
                summary: String::new(),
                failed: false,
                outputs: vec![],
            },
        ),
        (
            "relay",
            Item::Relay {
                id: id(),
                ts_ms: 1,
                thread: String::new(),
                thread_title: String::new(),
                text: String::new(),
            },
        ),
        (
            "artifact",
            Item::Artifact {
                id: id(),
                ts_ms: 1,
                artifact: ArtifactVm::default(),
            },
        ),
    ];
    for (tag, row) in rows {
        let v = serde_json::to_value(&row).expect("a row is JSON");
        assert_eq!(v["type"], tag);
        assert_eq!(v["id"], "i", "{tag}");
        assert_eq!(v["tsMs"], 1, "{tag}");
    }
}

#[test]
fn a_row_writes_its_fields_in_camel_case() {
    let message = Item::Message {
        id: "m".to_owned(),
        ts_ms: 1,
        author: "thread".to_owned(),
        author_name: "Fold fix".to_owned(),
        text: "done".to_owned(),
        thread_refs: vec!["t1".to_owned()],
        approval_refs: vec!["a1".to_owned()],
        outputs: vec![],
        files: vec![],
        artifacts: vec![ArtifactRefVm {
            name: "q4-plan".to_owned(),
            version: 2,
            title: "Q4 plan".to_owned(),
            kind: "doc".to_owned(),
        }],
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        marks: MarksVm {
            reply_excerpt: "hi".to_owned(),
            ..Default::default()
        },
    };
    let v = serde_json::to_value(&message).expect("a row is JSON");
    assert_eq!(v["authorName"], "Fold fix");
    assert_eq!(v["threadRefs"], serde_json::json!(["t1"]));
    assert_eq!(v["approvalRefs"], serde_json::json!(["a1"]));
    assert_eq!(v["threadTitle"], "Fold fix");
    assert_eq!(v["marks"]["replyExcerpt"], "hi");
    assert_eq!(v["marks"]["forwardedFromTitle"], "");
    assert_eq!(
        v["artifacts"],
        serde_json::json!([{"name": "q4-plan", "version": 2, "title": "Q4 plan", "kind": "doc"}])
    );

    let tool = Item::Tool {
        id: "t".to_owned(),
        ts_ms: 1,
        status: "done".to_owned(),
        category: "shell".to_owned(),
        title: "Run".to_owned(),
        native: "Bash".to_owned(),
        input: "{}".to_owned(),
        output: "ok".to_owned(),
        exit_code: 2,
        content: vec![ContentVm {
            r#type: "diff".to_owned(),
            path: "a.rs".to_owned(),
            ..Default::default()
        }],
    };
    let v = serde_json::to_value(&tool).expect("a row is JSON");
    assert_eq!(v["type"], "tool");
    assert_eq!(v["exitCode"], 2);
    assert_eq!(v["content"][0]["type"], "diff");
    assert_eq!(v["content"][0]["path"], "a.rs");
}

#[test]
fn the_chat_is_written_as_camel_case_json_with_every_field_present() {
    let v = serde_json::to_value(ChatView {
        project: "p1".to_owned(),
        working: true,
        working_since_ms: 7,
        ..Default::default()
    })
    .expect("a view is JSON");
    assert_eq!(
        v,
        serde_json::json!({
            "project": "p1",
            "items": [],
            "working": true,
            "workingSinceMs": 7,
            "threads": [],
            "pulls": [],
            "artifacts": [],
            "loaded": false
        })
    );
}
