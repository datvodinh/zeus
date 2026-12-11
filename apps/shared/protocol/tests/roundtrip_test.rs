//! The wire types on both encodings the apps use: binary protobuf on the socket and protojson into the core.

use prost::Message as _;
use protocol::v1::{self as pb, StreamEvent, stream_event::Body};

fn sample() -> StreamEvent {
    StreamEvent {
        stream: "thread:t1".to_owned(),
        seq: u64::MAX,
        id: "tool1".to_owned(),
        ts_ms: 1_700_000_000_000,
        turn: "turn-1".to_owned(),
        kind: "tool_call".to_owned(),
        visibility: "chat".to_owned(),
        body: Some(Body::ToolCall(pb::ToolCall {
            status: "done".to_owned(),
            tool: Some(pb::ToolInfo {
                category: "shell".to_owned(),
                title: "Run \u{2713} tests".to_owned(),
                native: "Bash".to_owned(),
                input_json: "{\"command\":\"cargo test\"}".to_owned(),
            }),
            content: vec![pb::Content {
                r#type: "diff".to_owned(),
                path: "src/fold.rs".to_owned(),
                diff: "-a\n+b\n".to_owned(),
                ..Default::default()
            }],
            exit_code: -1,
            output: "ok".to_owned(),
        })),
    }
}

fn subscribe() -> pb::Frame {
    pb::Frame {
        kind: Some(pb::frame::Kind::Req(pb::Request {
            id: "1".to_owned(),
            method: "subscribe".to_owned(),
            params: Some(pb::request::Params::Subscribe(pb::Subscribe {
                streams: vec![pb::StreamCursor {
                    stream: "chat:p1".to_owned(),
                    since_seq: 42,
                }],
            })),
        })),
    }
}

#[test]
fn a_stream_event_survives_the_binary_encoding() {
    let ev = sample();
    let bytes = ev.encode_to_vec();
    assert_eq!(StreamEvent::decode(bytes.as_slice()).expect("decodes"), ev);
}

#[test]
fn a_frame_with_a_request_survives_the_binary_encoding() {
    let frame = subscribe();
    let bytes = frame.encode_to_vec();
    assert_eq!(pb::Frame::decode(bytes.as_slice()).expect("decodes"), frame);
}

#[test]
fn an_empty_message_is_no_bytes_and_no_bytes_are_an_empty_message() {
    assert_eq!(StreamEvent::default().encode_to_vec(), Vec::<u8>::new());
    assert_eq!(
        StreamEvent::decode(&[][..]).expect("decodes"),
        StreamEvent::default()
    );
}

#[test]
fn truncated_binary_never_decodes_to_the_whole_event_and_never_panics() {
    let ev = sample();
    let bytes = ev.encode_to_vec();
    let mut refused = 0;
    for cut in 0..bytes.len() {
        match StreamEvent::decode(&bytes[..cut]) {
            Ok(got) => assert_ne!(got, ev, "{cut} of {} bytes", bytes.len()),
            Err(_) => refused += 1,
        }
    }
    assert!(
        refused > bytes.len() / 2,
        "most cuts fall inside a field: {refused}"
    );
}

#[test]
fn malformed_binary_is_an_error() {
    let cases: [(&str, &[u8]); 5] = [
        (
            "an endless varint",
            &[
                0x10, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
            ],
        ),
        ("a length past the end", &[0x0a, 0x7f, b'x']),
        ("a wire type that does not exist", &[0x0f]),
        ("field number zero", &[0x00, 0x00]),
        ("text that is not UTF-8", &[0x0a, 0x02, 0xff, 0xfe]),
    ];
    for (name, bytes) in cases {
        assert!(StreamEvent::decode(bytes).is_err(), "{name}");
    }
}

#[test]
fn an_oversized_length_is_refused_without_allocating_it() {
    let bytes = [0x0a, 0xff, 0xff, 0xff, 0xff, 0x0f, b'x'];
    assert!(StreamEvent::decode(&bytes[..]).is_err());
}

#[test]
fn binary_fields_this_build_does_not_know_are_skipped() {
    let mut bytes = sample().encode_to_vec();
    bytes.extend_from_slice(&[0xc0, 0x3e, 0x07]);
    assert_eq!(
        StreamEvent::decode(bytes.as_slice()).expect("decodes"),
        sample()
    );
}

#[test]
fn a_stream_event_survives_protojson() {
    let ev = sample();
    let json = serde_json::to_string(&ev).expect("serializes");
    let back: StreamEvent = serde_json::from_str(&json).expect("parses");
    assert_eq!(back, ev);
}

#[test]
fn protojson_uses_camel_case_names_and_writes_64_bit_numbers_as_text() {
    let v = serde_json::to_value(sample()).expect("serializes");
    assert_eq!(v["seq"], "18446744073709551615");
    assert_eq!(v["tsMs"], "1700000000000");
    assert_eq!(v["toolCall"]["exitCode"], -1);
    assert_eq!(
        v["toolCall"]["tool"]["inputJson"],
        "{\"command\":\"cargo test\"}"
    );
    assert!(v.get("ts_ms").is_none());
    assert!(
        v.get("body").is_none(),
        "the body is written under its own name"
    );

    let v = serde_json::to_value(subscribe()).expect("serializes");
    assert_eq!(v["req"]["subscribe"]["streams"][0]["sinceSeq"], "42");
}

#[test]
fn protojson_leaves_out_fields_at_their_default() {
    let v = serde_json::to_value(StreamEvent::default()).expect("serializes");
    assert_eq!(v, serde_json::json!({}));
}

#[test]
fn protojson_reads_both_spellings_of_a_name_and_numbers_as_text_or_digits() {
    let want = StreamEvent {
        seq: 7,
        ts_ms: 9,
        body: Some(Body::ToolCall(pb::ToolCall {
            exit_code: 2,
            ..Default::default()
        })),
        ..Default::default()
    };
    for json in [
        r#"{"seq":"7","tsMs":"9","toolCall":{"exitCode":2}}"#,
        r#"{"seq":7,"ts_ms":9,"tool_call":{"exit_code":2}}"#,
        r#"{"seq":7,"tsMs":"9","toolCall":{"exitCode":"2"}}"#,
    ] {
        let got: StreamEvent = serde_json::from_str(json).expect(json);
        assert_eq!(got, want, "{json}");
    }
}

#[test]
fn malformed_and_truncated_protojson_is_an_error() {
    let whole = serde_json::to_string(&sample()).expect("serializes");
    let mut cases: Vec<String> = [
        "",
        "null",
        "[]",
        "7",
        r#"{"seq":"-1"}"#,
        r#"{"seq":"18446744073709551616"}"#,
        r#"{"seq":1.5}"#,
        r#"{"tsMs":"soon"}"#,
        r#"{"stream":["chat:p1"]}"#,
        r#"{"toolCall":{"exitCode":"two"}}"#,
        r#"{"toolCall":{"exitCode":4294967296}}"#,
        r#"{"toolCall":{"content":{}}}"#,
        r#"{"toolCall":{},"thought":{}}"#,
        r#"{"seq":"1","seq":"2"}"#,
    ]
    .iter()
    .map(|s| (*s).to_owned())
    .collect();
    cases.extend(
        (1..whole.len())
            .filter(|c| whole.is_char_boundary(*c))
            .map(|c| whole[..c].to_owned()),
    );
    for json in cases {
        assert!(
            serde_json::from_str::<StreamEvent>(&json).is_err(),
            "{json}"
        );
    }
}

#[test]
fn a_megabyte_of_text_survives_both_encodings() {
    let ev = StreamEvent {
        body: Some(Body::AgentMessage(pb::AgentMessage {
            text: "\u{e9}x".repeat(1 << 19),
            ..Default::default()
        })),
        ..Default::default()
    };
    let bytes = ev.encode_to_vec();
    assert_eq!(StreamEvent::decode(bytes.as_slice()).expect("decodes"), ev);
    let json = serde_json::to_string(&ev).expect("serializes");
    assert_eq!(
        serde_json::from_str::<StreamEvent>(&json).expect("parses"),
        ev
    );
}

#[test]
fn a_machine_carries_its_finish_setup_list_and_an_old_one_has_none() {
    let m = pb::Machine {
        id: "m_1".to_owned(),
        setup: vec![pb::SetupItem {
            key: "linger".to_owned(),
            title: "It stops when you log out".to_owned(),
            text: "Run this once on this computer; it needs sudo:".to_owned(),
            command: "sudo loginctl enable-linger deploy".to_owned(),
        }],
        ..Default::default()
    };
    let back = pb::Machine::decode(m.encode_to_vec().as_slice()).expect("binary");
    assert_eq!(back, m);
    let json: pb::Machine = serde_json::from_str(
        r#"{"id":"m_1","setup":[{"key":"service","title":"It won't come back after a reboot","command":"curl -fsSL https://b.example.com/v1/install.sh | sh -s -- --service"}]}"#,
    )
    .expect("protojson");
    assert_eq!(json.setup.len(), 1);
    assert_eq!(json.setup[0].key, "service");
    assert_eq!(json.setup[0].text, "");
    let old: pb::Machine =
        serde_json::from_str(r#"{"id":"m_1","name":"box"}"#).expect("an old machine");
    assert_eq!(old.setup, vec![]);
}
