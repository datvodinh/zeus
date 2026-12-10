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

fn thread(id: &str, state: &str, updated_ms: i64) -> pb::Thread {
    pb::Thread {
        id: id.to_owned(),
        project: "p1".to_owned(),
        state: state.to_owned(),
        updated_ms,
        ..Default::default()
    }
}

fn pull(project: &str, repo: &str, number: i32, state: &str, checked_ms: i64) -> Body {
    Body::PullRequestChanged(pb::PullRequestChanged {
        pull_request: Some(pb::PullRequest {
            project: project.to_owned(),
            repo: repo.to_owned(),
            number,
            state: state.to_owned(),
            checked_ms,
            ..Default::default()
        }),
    })
}

fn snapshot_of(core: &Core, per_stream: usize) -> serde_json::Value {
    serde_json::from_str(&core.snapshot(per_stream)).expect("a snapshot is JSON")
}

#[test]
fn ingest_names_the_stream_it_changed_and_nothing_for_a_duplicate() {
    let mut core = Core::new();
    assert_eq!(
        core.ingest(ev("chat:p1", 1, "a", agent("hi"))),
        Some("chat:p1".to_owned())
    );
    assert_eq!(core.ingest(ev("chat:p1", 1, "a", agent("hi"))), None);
    assert_eq!(
        core.ingest(ev("thread:t1", 1, "a", agent("hi"))),
        Some("thread:t1".to_owned()),
        "each stream has its own head"
    );
}

#[test]
fn ingest_json_reads_protojson_as_the_broker_writes_it() {
    let mut core = Core::new();
    let line = r#"{"stream":"chat:p1","seq":"7","id":"m1","tsMs":"1700000000000","kind":"agent_message","agentMessage":{"text":"hello"}}"#;
    let changed = core.ingest_json(line).expect("a well-formed event");
    assert_eq!(changed, Some("chat:p1".to_owned()));
    assert_eq!(core.cursors(), [("chat:p1".to_owned(), 7)]);
    assert_eq!(
        core.ingest_json(line).expect("a well-formed event"),
        None,
        "the same line again is a duplicate"
    );
}

#[test]
fn ingest_json_refuses_malformed_truncated_and_oversized_input_and_keeps_nothing() {
    let line = r#"{"stream":"chat:p1","seq":"7","id":"m1","agentMessage":{"text":"hello"}}"#;
    let huge = format!("{{\"stream\":\"{}", "x".repeat(1 << 20));
    let deep = "[".repeat(10_000);
    let mut cases: Vec<(String, String)> = vec![
        ("empty".to_owned(), String::new()),
        ("spaces".to_owned(), "   ".to_owned()),
        ("null".to_owned(), "null".to_owned()),
        ("an array".to_owned(), "[]".to_owned()),
        ("a string".to_owned(), "\"chat:p1\"".to_owned()),
        ("not JSON".to_owned(), "\u{0}\u{1}\u{2}".to_owned()),
        ("a negative seq".to_owned(), r#"{"seq":"-1"}"#.to_owned()),
        (
            "a seq past 64 bits".to_owned(),
            r#"{"seq":"18446744073709551616"}"#.to_owned(),
        ),
        (
            "a seq that is not a number".to_owned(),
            r#"{"seq":"seven"}"#.to_owned(),
        ),
        (
            "a stream that is not a string".to_owned(),
            r#"{"stream":7}"#.to_owned(),
        ),
        (
            "a body that is not an object".to_owned(),
            r#"{"agentMessage":"hello"}"#.to_owned(),
        ),
        (
            "a field twice".to_owned(),
            r#"{"seq":"1","seq":"2"}"#.to_owned(),
        ),
        ("text after the event".to_owned(), format!("{line}{line}")),
        ("an unclosed megabyte".to_owned(), huge),
        ("ten thousand open brackets".to_owned(), deep),
    ];
    for cut in 1..line.len() {
        if line.is_char_boundary(cut) {
            cases.push((format!("cut at byte {cut}"), line[..cut].to_owned()));
        }
    }
    let mut core = Core::new();
    for (name, input) in cases {
        let err = core
            .ingest_json(&input)
            .expect_err(&format!("{name} is refused"));
        assert!(err.to_string().starts_with("bad event: "), "{name}: {err}");
    }
    assert!(
        core.cursors().is_empty(),
        "a refused event leaves no stream"
    );
}

#[test]
fn cursors_give_every_known_stream_with_its_head_in_name_order() {
    let mut core = Core::new();
    core.ingest(ev("thread:t1", 4, "a", agent("a")));
    core.ingest(ev("chat:p1", 2, "a", agent("a")));
    core.ingest(ev("chat:p1", 9, "b", agent("b")));
    core.mark_loaded("inbox");
    assert_eq!(
        core.cursors(),
        [
            ("chat:p1".to_owned(), 9),
            ("inbox".to_owned(), 0),
            ("thread:t1".to_owned(), 4)
        ]
    );
}

#[test]
fn a_dropped_stream_is_forgotten_with_its_cursor_and_loaded_mark() {
    let mut core = Core::new();
    core.ingest(ev("chat:p1", 3, "a", agent("a")));
    core.ingest(ev("fleet", 5, "b", agent("b")));
    core.mark_loaded("chat:p1");
    core.mark_loaded("fleet");
    core.drop_stream("chat:p1");
    core.drop_stream("never-seen");
    assert_eq!(core.cursors(), [("fleet".to_owned(), 5)]);
    assert!(!core.chat("p1").loaded);
    assert_eq!(core.chat("p1").items, vec![]);
    assert!(core.fleet().loaded);
    assert_eq!(
        core.ingest(ev("chat:p1", 1, "a", agent("a"))),
        Some("chat:p1".to_owned()),
        "a dropped stream starts again from nothing"
    );
}

#[test]
fn a_thread_record_comes_from_started_state_and_finished_events_on_any_stream() {
    let cases: [(&str, Body); 3] = [
        (
            "started",
            Body::ThreadStarted(pb::ThreadStarted {
                thread: Some(thread("t1", "working", 10)),
            }),
        ),
        (
            "state",
            Body::ThreadState(pb::ThreadState {
                thread: Some(thread("t1", "needs_you", 10)),
            }),
        ),
        (
            "finished",
            Body::ThreadFinished(pb::ThreadFinished {
                thread: Some(thread("t1", "done", 10)),
                ..Default::default()
            }),
        ),
    ];
    for (name, body) in cases {
        for stream in ["chat:p1", "thread:t1"] {
            let mut core = Core::new();
            core.ingest(ev(stream, 1, "e", body.clone()));
            let rec = core
                .thread_record("t1")
                .unwrap_or_else(|| panic!("{name} on {stream} leaves a record"));
            assert_eq!(rec.project, "p1");
        }
    }
    assert_eq!(Core::new().thread_record("t1"), None);
}

#[test]
fn a_thread_record_is_replaced_only_by_one_that_is_not_older() {
    let state = |state: &str, updated_ms: i64| {
        Body::ThreadState(pb::ThreadState {
            thread: Some(thread("t1", state, updated_ms)),
        })
    };
    let mut core = Core::new();
    core.ingest(ev("chat:p1", 1, "a", state("working", 200)));
    core.ingest(ev("thread:t1", 1, "b", state("paused", 100)));
    assert_eq!(
        core.thread_record("t1").map(|t| t.state),
        Some("working".to_owned()),
        "an older record on another stream does not win"
    );
    core.ingest(ev("thread:t1", 2, "c", state("done", 300)));
    assert_eq!(
        core.thread_record("t1").map(|t| t.state),
        Some("done".to_owned())
    );
}

#[test]
fn a_pull_request_is_kept_by_project_and_key_and_replaced_only_by_a_newer_check() {
    let mut core = Core::new();
    core.ingest(ev(
        "chat:p1",
        1,
        "a",
        pull("p1", "acme/app", 7, "open", 200),
    ));
    core.ingest(ev(
        "chat:p1",
        2,
        "b",
        pull("p1", "acme/app", 7, "draft", 100),
    ));
    core.ingest(ev("chat:p1", 3, "c", pull("p1", "acme/app", 8, "open", 50)));
    core.ingest(ev(
        "chat:p2",
        1,
        "d",
        pull("p2", "acme/app", 7, "closed", 999),
    ));
    let p1: Vec<(i32, String)> = core
        .pulls("p1")
        .into_iter()
        .map(|p| (p.number, p.state))
        .collect();
    assert_eq!(p1, [(7, "open".to_owned()), (8, "open".to_owned())]);
    core.ingest(ev(
        "thread:t1",
        1,
        "e",
        pull("p1", "acme/app", 7, "merged", 300),
    ));
    assert_eq!(core.pulls("p1")[0].state, "merged");
    assert_eq!(core.pulls("p2").len(), 1);
    assert_eq!(core.pulls("p3"), vec![]);
}

#[test]
fn a_snapshot_holds_only_loaded_streams() {
    let mut core = Core::new();
    core.ingest(ev("chat:p1", 1, "a", agent("a")));
    core.ingest(ev("thread:t1", 1, "a", agent("a")));
    core.mark_loaded("thread:t1");
    let snap = snapshot_of(&core, 10);
    assert_eq!(snap["v"], 1);
    let names: Vec<&str> = snap["streams"]
        .as_array()
        .expect("streams is a list")
        .iter()
        .filter_map(|s| s["name"].as_str())
        .collect();
    assert_eq!(names, ["thread:t1"]);
}

#[test]
fn a_snapshot_keeps_the_newest_events_of_a_stream_and_its_whole_cursor() {
    let mut core = Core::new();
    for seq in 1..=5 {
        core.ingest(ev("chat:p1", seq, &format!("m{seq}"), agent("x")));
    }
    core.mark_loaded("chat:p1");
    for (per_stream, want) in [
        (0, vec![]),
        (2, vec!["m4", "m5"]),
        (5, vec!["m1", "m2", "m3", "m4", "m5"]),
        (usize::MAX, vec!["m1", "m2", "m3", "m4", "m5"]),
    ] {
        let snap = snapshot_of(&core, per_stream);
        let stream = &snap["streams"][0];
        assert_eq!(stream["seq"], 5, "keeping {per_stream}");
        let ids: Vec<&str> = stream["events"]
            .as_array()
            .expect("events is a list")
            .iter()
            .filter_map(|e| e["id"].as_str())
            .collect();
        assert_eq!(ids, want, "keeping {per_stream}");
    }
}

#[test]
fn a_restored_core_shows_what_the_snapshot_held_and_resubscribes_after_it() {
    let mut core = Core::new();
    core.ingest(ev(
        "chat:p1",
        1,
        "s",
        Body::ThreadStarted(pb::ThreadStarted {
            thread: Some(thread("t1", "working", 10)),
        }),
    ));
    core.ingest(ev("chat:p1", 2, "m", agent("hello")));
    core.ingest(ev("chat:p1", 3, "p", pull("p1", "acme/app", 7, "open", 5)));
    core.ingest(ev("inbox", 8, "q", agent("x")));
    core.mark_loaded("chat:p1");
    core.mark_loaded("inbox");

    let mut back = Core::new();
    assert!(back.restore(&core.snapshot(100)));
    assert_eq!(back.cursors(), core.cursors());
    assert_eq!(back.chat("p1"), core.chat("p1"));
    assert!(back.chat("p1").loaded);
    assert!(back.inbox().loaded);
    assert_eq!(back.thread_record("t1"), core.thread_record("t1"));
    assert_eq!(back.pulls("p1"), core.pulls("p1"));
    assert_eq!(back.snapshot(100), core.snapshot(100));
    assert_eq!(
        back.ingest(ev("chat:p1", 3, "p", agent("again"))),
        None,
        "what the snapshot held is a duplicate after a restore"
    );
}

#[test]
fn a_restore_keeps_the_cursor_of_a_stream_whose_events_were_cut() {
    let mut core = Core::new();
    for seq in 1..=5 {
        core.ingest(ev("chat:p1", seq, &format!("m{seq}"), agent("x")));
    }
    core.mark_loaded("chat:p1");
    let mut back = Core::new();
    assert!(back.restore(&core.snapshot(0)));
    assert_eq!(back.cursors(), [("chat:p1".to_owned(), 5)]);
    assert_eq!(back.chat("p1").items, vec![]);
    assert!(back.chat("p1").loaded);
}

#[test]
fn a_restore_files_each_event_under_the_stream_the_snapshot_names() {
    let snap = r#"{"v":1,"streams":[{"name":"chat:p1","seq":2,"events":[
        {"stream":"thread:other","seq":"4","id":"m","agentMessage":{"text":"hi"}}]}]}"#;
    let mut core = Core::new();
    assert!(core.restore(snap));
    assert_eq!(
        core.cursors(),
        [("chat:p1".to_owned(), 4)],
        "the cursor is the highest seq the snapshot shows"
    );
    assert_eq!(core.chat("p1").items.len(), 1);
}

#[test]
fn a_restore_refuses_what_is_not_a_snapshot_of_this_version_and_keeps_nothing() {
    let mut good = Core::new();
    good.ingest(ev("chat:p1", 1, "m", agent("hello")));
    good.mark_loaded("chat:p1");
    let good = good.snapshot(10);
    let mut cases: Vec<(String, String)> = vec![
        ("empty".to_owned(), String::new()),
        ("null".to_owned(), "null".to_owned()),
        ("an array".to_owned(), "[]".to_owned()),
        ("no version".to_owned(), r#"{"streams":[]}"#.to_owned()),
        ("no streams".to_owned(), r#"{"v":1}"#.to_owned()),
        (
            "version 0".to_owned(),
            good.replacen("\"v\":1", "\"v\":0", 1),
        ),
        (
            "version 2".to_owned(),
            good.replacen("\"v\":1", "\"v\":2", 1),
        ),
        (
            "a version that is text".to_owned(),
            good.replacen("\"v\":1", "\"v\":\"1\"", 1),
        ),
        (
            "a stream without a name".to_owned(),
            r#"{"v":1,"streams":[{"seq":1,"events":[]}]}"#.to_owned(),
        ),
        (
            "a negative cursor".to_owned(),
            r#"{"v":1,"streams":[{"name":"chat:p1","seq":-1,"events":[]}]}"#.to_owned(),
        ),
        (
            "an event that is not one".to_owned(),
            r#"{"v":1,"streams":[{"name":"chat:p1","seq":1,"events":[{"seq":"x"}]}]}"#.to_owned(),
        ),
        (
            "an unclosed megabyte".to_owned(),
            format!("{{\"v\":1,\"x\":\"{}", "y".repeat(1 << 20)),
        ),
    ];
    for cut in 0..good.len() {
        if good.is_char_boundary(cut) {
            cases.push((format!("cut at byte {cut}"), good[..cut].to_owned()));
        }
    }
    for (name, input) in cases {
        let mut core = Core::new();
        assert!(!core.restore(&input), "{name}");
        assert!(core.cursors().is_empty(), "{name}: nothing is kept");
        assert!(!core.chat("p1").loaded, "{name}: nothing is loaded");
    }
    assert!(Core::new().restore(&good), "the snapshot itself restores");
}

fn computer(id: &str, status: &str) -> Body {
    Body::Computer(pb::ComputerChanged {
        machine: Some(pb::Machine {
            id: id.to_owned(),
            name: id.to_owned(),
            status: status.to_owned(),
            ..Default::default()
        }),
    })
}

fn setup_code(id: &str, state: &str, failure: &str, machine: &str) -> Body {
    Body::SetupCode(pb::SetupCodeChanged {
        code: Some(pb::SetupCode {
            id: id.to_owned(),
            state: state.to_owned(),
            failure: failure.to_owned(),
            machine: machine.to_owned(),
            ..Default::default()
        }),
    })
}

#[test]
fn a_setup_code_folds_to_its_latest_state() {
    let mut core = Core::new();
    let steps = [
        ("sc1", "waiting", "", ""),
        ("sc1", "joining", "", "m1"),
        ("sc2", "failed", "code_expired", ""),
        ("sc1", "awaiting_approval", "", "m1"),
    ];
    for (seq, (id, state, failure, machine)) in (1..).zip(steps) {
        let key = format!("setup:{id}");
        core.ingest(ev(
            "fleet",
            seq,
            &key,
            setup_code(id, state, failure, machine),
        ));
    }
    let codes = core.fleet().setup_codes;
    assert_eq!(codes.len(), 2);
    let sc1 = codes.iter().find(|c| c.id == "sc1").expect("sc1");
    assert_eq!(
        (sc1.state.as_str(), sc1.machine.as_str()),
        ("awaiting_approval", "m1")
    );
    let sc2 = codes.iter().find(|c| c.id == "sc2").expect("sc2");
    assert_eq!(
        (sc2.state.as_str(), sc2.failure.as_str()),
        ("failed", "code_expired")
    );
}

#[test]
fn a_computer_whose_pairing_ended_is_not_in_the_fleet() {
    let mut core = Core::new();
    core.ingest(ev("fleet", 1, "machine:m1", computer("m1", "pending")));
    core.ingest(ev("fleet", 2, "machine:m2", computer("m2", "approved")));
    assert_eq!(core.fleet().machines.len(), 2);
    core.ingest(ev("fleet", 3, "machine:m1", computer("m1", "expired")));
    let ids: Vec<String> = core.fleet().machines.into_iter().map(|m| m.id).collect();
    assert_eq!(ids, ["m2"]);
    core.ingest(ev("fleet", 4, "machine:m1", computer("m1", "pending")));
    assert_eq!(
        core.fleet().machines.len(),
        2,
        "pairing again brings it back"
    );
}
