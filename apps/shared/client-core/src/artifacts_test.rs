use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use crate::Core;
use crate::view::Item;

fn changed(
    stream: &str,
    id: &str,
    seq: u64,
    name: &str,
    version: i32,
    updated_ms: i64,
) -> StreamEvent {
    StreamEvent {
        stream: stream.to_owned(),
        id: id.to_owned(),
        seq,
        body: Some(Body::ArtifactChanged(pb::ArtifactChanged {
            artifact: Some(pb::Artifact {
                project: "p1".into(),
                name: name.into(),
                kind: "doc".into(),
                title: format!("{name} v{version}"),
                version,
                updated_ms,
                ..Default::default()
            }),
        })),
        ..Default::default()
    }
}

#[test]
fn the_core_keeps_each_artifacts_newest_version_newest_first() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(changed("chat:p1", "art:board", 2, "board", 1, 20));
    core.ingest(changed("thread:th_1", "art:plan@2", 1, "plan", 2, 30));
    core.ingest(changed("chat:p1", "art:plan", 3, "plan", 1, 10));
    let all = core.artifacts("p1");
    let names: Vec<(&str, i32)> = all.iter().map(|a| (a.name.as_str(), a.version)).collect();
    assert_eq!(names, vec![("plan", 2), ("board", 1)]);
    assert_eq!(
        core.artifact("p1", "plan").map(|a| a.title),
        Some("plan v2".to_owned())
    );
    assert_eq!(core.artifacts("p2"), vec![]);
    assert_eq!(core.chat("p1").artifacts, all);
}

#[test]
fn a_deleted_projects_artifacts_are_gone() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(StreamEvent {
        stream: "projects".into(),
        seq: 1,
        body: Some(Body::ProjectRemoved(pb::ProjectRemoved { id: "p1".into() })),
        ..Default::default()
    });
    core.ingest(changed("chat:p1", "art:late", 2, "late", 1, 20));
    assert_eq!(core.artifacts("p1"), vec![]);
}

#[test]
fn a_snapshot_keeps_every_artifacts_record_however_old() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    for seq in 2..10 {
        core.ingest(StreamEvent {
            stream: "chat:p1".into(),
            id: format!("m{seq}"),
            seq,
            body: Some(Body::ChatMessage(pb::ChatMessage {
                text: "hi".into(),
                ..Default::default()
            })),
            ..Default::default()
        });
    }
    core.mark_loaded("chat:p1");
    let mut back = Core::new();
    assert!(back.restore(&core.snapshot(3)));
    assert_eq!(back.artifact("p1", "plan").map(|a| a.version), Some(1));
    assert_eq!(back.chat("p1").items.len(), 3);
}

#[test]
fn a_thread_shows_where_it_published_and_a_message_shows_its_cards() {
    let mut core = Core::new();
    core.ingest(changed("thread:th_1", "art:plan@1", 1, "plan", 1, 10));
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(StreamEvent {
        stream: "chat:p1".into(),
        id: "m1".into(),
        seq: 2,
        body: Some(Body::ChatMessage(pb::ChatMessage {
            author: "coordinator".into(),
            text: "The plan is up.".into(),
            artifacts: vec![pb::ArtifactRef {
                name: "plan".into(),
                version: 1,
                title: "Plan".into(),
                kind: "doc".into(),
            }],
            ..Default::default()
        })),
        ..Default::default()
    });
    let thread = core.thread("th_1");
    assert!(
        matches!(&thread.items[..], [Item::Artifact { artifact, .. }] if artifact.name == "plan" && artifact.version == 1),
        "{:?}",
        thread.items
    );
    let chat = core.chat("p1");
    assert!(
        matches!(&chat.items[..], [Item::Message { artifacts, .. }] if artifacts.len() == 1 && artifacts[0].name == "plan"),
        "the record is no row of the chat: {:?}",
        chat.items
    );
}

fn comment(seq: u64, c: pb::ArtifactComment) -> StreamEvent {
    StreamEvent {
        stream: "chat:p1".to_owned(),
        id: format!("cm:{}", c.id),
        seq,
        body: Some(Body::ArtifactComment(pb::ArtifactCommented {
            comment: Some(c),
        })),
        ..Default::default()
    }
}

fn person(id: &str, anchor: &str, to_agent: bool, at: i64) -> pb::ArtifactComment {
    pb::ArtifactComment {
        id: id.to_owned(),
        project: "p1".into(),
        artifact: "plan".into(),
        version: 1,
        anchor: anchor.to_owned(),
        label: "Slide 2 · Revenue".into(),
        text: format!("note {id}"),
        author: "human".into(),
        author_name: "Dana".into(),
        to_agent,
        created_ms: at,
        ..Default::default()
    }
}

fn retracted(seq: u64) -> StreamEvent {
    let mut ev = changed("chat:p1", "art:plan", seq, "plan", 2, 30);
    if let Some(Body::ArtifactChanged(c)) = &mut ev.body
        && let Some(a) = &mut c.artifact
    {
        a.retracted = true;
    }
    ev
}

#[test]
fn a_comment_shows_on_its_pin_with_the_agents_answer() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(comment(2, person("cm_1", "slide:rev", true, 20)));
    core.ingest(comment(3, person("cm_2", "slide:rev", false, 21)));
    core.ingest(comment(4, person("cm_3", "", false, 22)));
    let present = ["slide:rev".to_owned()];
    let before = core.artifact_comments("p1", "plan", &present);
    assert_eq!(before.comments.len(), 3);
    let pin = |v: &crate::view::ArtifactCommentsVm, a: &str| {
        v.pins.iter().find(|p| p.anchor == a).cloned()
    };
    assert_eq!(
        pin(&before, "slide:rev").map(|p| (p.count, p.done)),
        Some((2, false))
    );
    assert_eq!(
        pin(&before, "").map(|p| (p.count, p.done)),
        Some((1, false)),
        "a just-comment pin is never done"
    );

    let mut answered = person("cm_1", "slide:rev", true, 20);
    answered.answered = true;
    answered.answered_in = 2;
    core.ingest(comment(5, answered));
    core.ingest(comment(
        6,
        pb::ArtifactComment {
            id: "cm_9".into(),
            author: "agent".into(),
            author_name: "Q4 plan thread".into(),
            reply_to: "cm_1".into(),
            text: "Moved revenue up.".into(),
            version: 2,
            created_ms: 40,
            ..person("cm_9", "slide:rev", false, 40)
        },
    ));
    let after = core.artifact_comments("p1", "plan", &present);
    assert_eq!(
        after.comments.len(),
        3,
        "an answer is no comment of its own"
    );
    let first = &after.comments[0];
    assert_eq!(
        (first.id.as_str(), first.answered, first.answered_in),
        ("cm_1", true, 2)
    );
    assert_eq!(
        first
            .answers
            .iter()
            .map(|a| a.text.as_str())
            .collect::<Vec<_>>(),
        ["Moved revenue up."]
    );
    assert_eq!(
        pin(&after, "slide:rev").map(|p| (p.count, p.done)),
        Some((2, true))
    );
}

#[test]
fn a_comment_whose_part_is_gone_shows_on_the_whole_artifacts_pin() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(comment(2, person("cm_1", "slide:old", true, 20)));
    let view = core.artifact_comments("p1", "plan", &["slide:new".to_owned()]);
    assert_eq!(
        (
            view.comments[0].anchor.as_str(),
            view.comments[0].pin.as_str()
        ),
        ("slide:old", "")
    );
    assert_eq!(
        view.pins
            .iter()
            .map(|p| p.anchor.as_str())
            .collect::<Vec<_>>(),
        [""]
    );
}

#[test]
fn a_retracted_artifact_leaves_every_list_and_a_new_one_of_its_name_starts_clean() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 2, 30));
    core.ingest(changed("thread:th_1", "art:plan@1", 1, "plan", 1, 10));
    core.ingest(comment(2, person("cm_1", "", true, 25)));
    core.ingest(retracted(3));
    core.ingest(changed("thread:th_1", "art:plan@1", 2, "plan", 1, 10));
    assert_eq!(core.artifacts("p1"), vec![]);
    assert_eq!(core.artifact("p1", "plan"), None);
    assert_eq!(
        core.artifact_comments("p1", "plan", &[]),
        crate::view::ArtifactCommentsVm::default()
    );

    let mut again = changed("chat:p1", "art:plan", 4, "plan", 1, 50);
    if let Some(Body::ArtifactChanged(c)) = &mut again.body
        && let Some(a) = &mut c.artifact
    {
        a.created_ms = 50;
    }
    core.ingest(again);
    core.ingest(retracted(5));
    assert_eq!(
        core.artifact("p1", "plan").map(|a| a.version),
        Some(1),
        "an older retraction does not take it"
    );
    assert_eq!(
        core.artifact_comments("p1", "plan", &[]).comments,
        vec![],
        "the old comments are not its own"
    );
}

#[test]
fn a_snapshot_keeps_every_comment_however_old() {
    let mut core = Core::new();
    core.ingest(changed("chat:p1", "art:plan", 1, "plan", 1, 10));
    core.ingest(comment(2, person("cm_1", "", false, 20)));
    for seq in 3..10 {
        core.ingest(StreamEvent {
            stream: "chat:p1".into(),
            id: format!("m{seq}"),
            seq,
            body: Some(Body::ChatMessage(pb::ChatMessage {
                text: "hi".into(),
                ..Default::default()
            })),
            ..Default::default()
        });
    }
    core.mark_loaded("chat:p1");
    let mut back = Core::new();
    assert!(back.restore(&core.snapshot(2)));
    assert_eq!(back.artifact_comments("p1", "plan", &[]).comments.len(), 1);
}

#[test]
fn a_thread_shows_no_card_for_a_retracted_artifact() {
    let mut core = Core::new();
    let mut ev = retracted(1);
    ev.stream = "thread:th_1".into();
    ev.id = "art:plan@2".into();
    core.ingest(ev);
    assert!(
        core.thread("th_1").items.is_empty(),
        "no card for a retracted artifact"
    );
}
