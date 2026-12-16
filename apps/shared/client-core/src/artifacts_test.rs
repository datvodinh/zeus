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
