use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use super::index_of;
use crate::Core;

const T1: &str = "thread:t1";

fn step(index: i32, kind: &str, label: &str) -> pb::Step {
    pb::Step {
        index,
        at_ms: i64::from(index) * 1000,
        kind: kind.to_owned(),
        label: label.to_owned(),
        status: "done".to_owned(),
        screenshot_blob: if kind == "computer" {
            format!("step-t1-{index}")
        } else {
            String::new()
        },
        ..Default::default()
    }
}

fn live(seq: u64, s: pb::Step) -> StreamEvent {
    StreamEvent {
        stream: T1.to_owned(),
        seq,
        id: format!("step:{}", s.index),
        ts_ms: s.at_ms,
        body: Some(Body::Step(s)),
        ..Default::default()
    }
}

fn tool_call(seq: u64, id: &str, status: &str) -> StreamEvent {
    StreamEvent {
        stream: T1.to_owned(),
        seq,
        id: id.to_owned(),
        body: Some(Body::ToolCall(pb::ToolCall {
            status: status.to_owned(),
            ..Default::default()
        })),
        ..Default::default()
    }
}

fn page(steps: Vec<pb::Step>) -> pb::Steps {
    pb::Steps { steps }
}

fn indexes(core: &Core) -> Vec<i32> {
    core.steps("t1").rows.iter().map(|r| r.index).collect()
}

#[test]
fn a_live_step_without_an_index_takes_it_from_its_id() {
    let mut core = Core::new();
    let mut s = step(7, "tool", "Edit b.rs");
    s.index = 0;
    let mut e = live(1, s);
    e.id = "step:7".to_owned();
    core.ingest(e);
    assert_eq!(indexes(&core), [7]);
    assert_eq!(index_of("step:x"), 0);
    assert_eq!(index_of("tool:1"), 0);
}

#[test]
fn a_step_names_the_tool_call_it_came_with() {
    let mut core = Core::new();
    core.ingest(tool_call(1, "tc1", "in_progress"));
    core.ingest(live(2, step(1, "computer", "Click (1, 1)")));
    core.ingest(tool_call(3, "tc1", "completed"));
    core.ingest(tool_call(4, "tc2", "completed"));
    core.ingest(live(5, step(2, "tool", "Run ls")));
    let v = core.steps("t1");
    assert_eq!(v.rows[0].call, "tc1");
    assert_eq!(v.rows[1].call, "tc2");
}

#[test]
fn a_page_arrives_as_protojson() {
    let mut core = Core::new();
    core.add_steps_json(
        "t1",
        r#"{"steps":[{"index":1,"atMs":"5","kind":"computer","label":"Click (1, 2)","why":"open it","status":"done","screenshotBlob":"step-t1-1"}]}"#,
    )
    .expect("a Steps page");
    let v = core.steps("t1");
    assert_eq!(v.rows[0].why, "open it");
    assert_eq!(v.rows[0].at_ms, 5);
    assert!(v.rows[0].has_picture);
    assert!(core.add_steps_json("t1", "not json").is_err());
}

#[test]
fn dropping_the_thread_stream_forgets_its_pages() {
    let mut core = Core::new();
    core.add_steps("t1", &page(vec![step(1, "tool", "x")]));
    core.add_steps("t2", &page(vec![step(1, "tool", "y")]));
    core.drop_stream(T1);
    assert_eq!(core.steps("t1").rows.len(), 0);
    assert!(!core.steps("t1").loaded);
    assert_eq!(core.steps("t2").rows.len(), 1);
}

#[test]
fn a_page_of_another_thread_stays_its_own() {
    let mut core = Core::new();
    core.add_steps("t2", &page(vec![step(1, "tool", "y")]));
    assert_eq!(core.steps("t1").rows.len(), 0);
}
