use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

use super::Stream;

fn ev(seq: u64, id: &str, body: Body) -> StreamEvent {
    StreamEvent {
        seq,
        id: id.to_owned(),
        body: Some(body),
        ..Default::default()
    }
}

fn agent(text: &str, append: bool) -> Body {
    Body::AgentMessage(pb::AgentMessage {
        text: text.to_owned(),
        append,
        ..Default::default()
    })
}

fn thought(text: &str, append: bool) -> Body {
    Body::Thought(pb::Thought {
        text: text.to_owned(),
        append,
    })
}

fn tool(status: &str, info: Option<pb::ToolInfo>, output: &str, exit_code: i32) -> Body {
    Body::ToolCall(pb::ToolCall {
        status: status.to_owned(),
        tool: info,
        output: output.to_owned(),
        exit_code,
        ..Default::default()
    })
}

fn text_of(ev: &StreamEvent) -> String {
    match ev.body.as_ref() {
        Some(Body::AgentMessage(m)) => m.text.clone(),
        Some(Body::ChatMessage(m)) => m.text.clone(),
        Some(Body::Thought(m)) => m.text.clone(),
        _ => String::new(),
    }
}

fn only(s: &Stream) -> StreamEvent {
    let all: Vec<&StreamEvent> = s.events().collect();
    assert_eq!(all.len(), 1, "the stream holds one folded event");
    all[0].clone()
}

#[test]
fn an_event_at_or_below_the_head_is_refused_as_a_duplicate() {
    let mut s = Stream::default();
    assert!(s.apply(ev(5, "a", agent("first", false))));
    for seq in [1, 4, 5] {
        assert!(
            !s.apply(ev(seq, "a", agent("again", false))),
            "seq {seq} is not newer than the head 5"
        );
    }
    assert_eq!(s.seq, 5);
    assert_eq!(text_of(&only(&s)), "first");
}

#[test]
fn an_append_chunk_onto_another_kind_of_body_replaces_it() {
    let mut s = Stream::default();
    s.apply(ev(1, "m", thought("thinking", false)));
    s.apply(ev(2, "m", agent("answer", true)));
    let got = only(&s);
    assert!(matches!(got.body, Some(Body::AgentMessage(_))));
    assert_eq!(text_of(&got), "answer");
}

#[test]
fn a_tool_call_update_changes_only_the_fields_it_carries() {
    let mut s = Stream::default();
    let first = pb::ToolInfo {
        category: "shell".to_owned(),
        title: "Run tests".to_owned(),
        native: "Bash".to_owned(),
        input_json: "{\"command\":\"cargo test\"}".to_owned(),
    };
    s.apply(ev(1, "t", tool("running", Some(first.clone()), "", 0)));
    s.apply(ev(
        2,
        "t",
        tool("", Some(pb::ToolInfo::default()), "partial", 0),
    ));
    let Some(Body::ToolCall(mid)) = only(&s).body else {
        panic!("the body stays a tool call");
    };
    assert_eq!(mid.status, "running");
    assert_eq!(mid.tool, Some(first));
    assert_eq!(mid.output, "partial");

    let retitled = pb::ToolInfo {
        title: "Ran tests".to_owned(),
        ..Default::default()
    };
    let mut done = pb::ToolCall {
        status: "failed".to_owned(),
        tool: Some(retitled),
        output: "1 failed".to_owned(),
        exit_code: 101,
        ..Default::default()
    };
    done.content.push(pb::Content {
        r#type: "text".to_owned(),
        text: "boom".to_owned(),
        ..Default::default()
    });
    s.apply(ev(3, "t", Body::ToolCall(done)));
    s.apply(ev(4, "t", tool("", None, "", 0)));
    let Some(Body::ToolCall(end)) = only(&s).body else {
        panic!("the body stays a tool call");
    };
    assert_eq!(end.status, "failed");
    assert_eq!(end.output, "1 failed");
    assert_eq!(end.exit_code, 101);
    assert_eq!(end.content.len(), 1);
    let info = end.tool.expect("the tool survives an update without one");
    assert_eq!(info.title, "Ran tests");
    assert_eq!(info.category, "shell");
    assert_eq!(info.native, "Bash");
    assert_eq!(info.input_json, "{\"command\":\"cargo test\"}");
}

#[test]
fn a_tool_call_takes_the_tool_from_the_first_update_that_has_one() {
    let mut s = Stream::default();
    s.apply(ev(1, "t", tool("running", None, "", 0)));
    let info = pb::ToolInfo {
        title: "Read file".to_owned(),
        ..Default::default()
    };
    s.apply(ev(2, "t", tool("", Some(info.clone()), "", 0)));
    let Some(Body::ToolCall(got)) = only(&s).body else {
        panic!("the body stays a tool call");
    };
    assert_eq!(got.tool, Some(info));
}

#[test]
fn a_later_event_keeps_the_first_time_and_fills_in_kind_and_turn() {
    let mut s = Stream::default();
    let mut first = ev(1, "m", agent("a", false));
    first.ts_ms = 1000;
    first.kind = "agent_message".to_owned();
    first.turn = "turn-1".to_owned();
    s.apply(first);

    let mut bare = ev(2, "m", agent("b", true));
    bare.ts_ms = 2000;
    s.apply(bare);
    let got = only(&s);
    assert_eq!(got.ts_ms, 1000, "a card stays where it first appeared");
    assert_eq!(got.kind, "agent_message");
    assert_eq!(got.turn, "turn-1");
    assert_eq!(got.seq, 2);

    let mut named = ev(3, "m", agent("c", true));
    named.kind = "agent_message.done".to_owned();
    named.turn = "turn-2".to_owned();
    s.apply(named);
    let got = only(&s);
    assert_eq!(got.kind, "agent_message.done");
    assert_eq!(got.turn, "turn-2");
    assert_eq!(got.seq, 3);
}

fn login(seq: u64, ts_ms: i64, code: &str, expires_ms: i64) -> StreamEvent {
    StreamEvent {
        ts_ms,
        ..ev(
            seq,
            "login:codex:m1",
            Body::LoginRequired(pb::LoginRequired {
                code: code.to_owned(),
                expires_ms,
                ..Default::default()
            }),
        )
    }
}

#[test]
fn a_sign_in_asked_for_again_counts_from_then() {
    const MIN: i64 = 60_000;
    const DAY: i64 = 24 * 60 * MIN;
    let start = 1_795_000_000_000;
    for (name, over, again, want) in [
        ("it was done a month ago", 1, 29 * DAY, start + 29 * DAY),
        ("it was done just before", 1, 2 * MIN, start + 2 * MIN),
        ("nobody used the code", 0, 29 * DAY, start + 29 * DAY),
        ("its code just ran out", 0, 15 * MIN + 30_000, start),
        ("the same code for a run", 0, 5_000, start),
    ] {
        let mut s = Stream::default();
        s.apply(login(1, start, "AAAA-AAAA", start + 15 * MIN));
        if over != 0 {
            s.apply(login(2, start + MIN, "", over));
        }
        let at = start + again;
        s.apply(login(3, at, "BBBB-BBBB", at + 15 * MIN));
        let got = only(&s);
        assert_eq!(got.ts_ms, want, "{name}");
        let Some(Body::LoginRequired(l)) = got.body else {
            panic!("{name}: the body stays a sign-in");
        };
        assert_eq!(l.code, "BBBB-BBBB", "{name}");
    }
}

#[test]
fn a_sign_in_that_waits_through_many_codes_keeps_its_first_time() {
    let start = 1_795_000_000_000;
    let mut s = Stream::default();
    let mut at = start;
    for n in 0..40_u32 {
        s.apply(login(
            u64::from(n) + 1,
            at,
            &format!("CODE-{n:04}"),
            at + 900_000,
        ));
        at += 900_000 + 1_000 * i64::from(n);
    }
    assert_eq!(only(&s).ts_ms, start);
}
