//! Runs on the host: only the paths that hand back plain values. An error crosses as a `JsError`, which exists
//! only inside a browser, so the refusals are pinned in client-core and by the web app's end-to-end tests.

use super::{Core, backup_opens, core_version, json, phrase_ok, phrase_suggest};

const LINE: &str =
    r#"{"stream":"chat:p1","seq":"7","id":"m1","tsMs":"1000","agentMessage":{"text":"hello"}}"#;

fn parsed(text: &str) -> serde_json::Value {
    serde_json::from_str(text).expect("the browser surface hands back JSON")
}

fn folded() -> Core {
    let mut core = Core::new();
    assert!(matches!(core.ingest(LINE), Ok(Some(s)) if s == "chat:p1"));
    core
}

#[test]
fn ingest_names_the_changed_stream_and_nothing_for_a_duplicate() {
    let mut core = folded();
    assert!(matches!(core.ingest(LINE), Ok(None)));
}

#[test]
fn cursors_are_a_json_list_with_the_seq_as_text() {
    let mut core = folded();
    core.mark_loaded("inbox");
    assert_eq!(
        parsed(&core.cursors()),
        serde_json::json!([
            {"stream": "chat:p1", "sinceSeq": "7"},
            {"stream": "inbox", "sinceSeq": "0"}
        ])
    );
    assert_eq!(parsed(&Core::default().cursors()), serde_json::json!([]));
}

#[test]
fn a_seq_past_what_a_js_number_holds_is_still_exact() {
    let mut core = Core::new();
    let line = r#"{"stream":"fleet","seq":"18446744073709551615","id":"a"}"#;
    assert!(matches!(core.ingest(line), Ok(Some(_))));
    assert_eq!(
        parsed(&core.cursors())[0]["sinceSeq"],
        "18446744073709551615"
    );
}

#[test]
fn every_screen_crosses_as_camel_case_json() {
    let mut core = folded();
    core.mark_loaded("chat:p1");
    let chat = parsed(&core.chat("p1"));
    assert_eq!(chat["project"], "p1");
    assert_eq!(chat["loaded"], true);
    assert_eq!(chat["workingSinceMs"], 0);
    assert_eq!(chat["items"][0]["type"], "agent");
    assert_eq!(chat["items"][0]["tsMs"], 1000);
    assert_eq!(chat["items"][0]["text"], "hello");

    let thread = parsed(&core.thread("t1"));
    assert!(thread["thread"].is_null());
    assert_eq!(thread["items"], serde_json::json!([]));
    assert_eq!(parsed(&core.threads("p1")), serde_json::json!([]));
    assert_eq!(parsed(&core.pulls("p1")), serde_json::json!([]));
    assert_eq!(parsed(&core.artifacts("p1")), serde_json::json!([]));
    assert!(parsed(&core.artifact("p1", "plan")).is_null());
    assert_eq!(parsed(&core.inbox())["pending"], serde_json::json!([]));
    assert_eq!(parsed(&core.fleet())["machines"], serde_json::json!([]));
}

#[test]
fn a_dropped_stream_is_gone_from_the_cursors() {
    let mut core = folded();
    core.drop_stream("chat:p1");
    assert_eq!(parsed(&core.cursors()), serde_json::json!([]));
    assert_eq!(parsed(&core.chat("p1"))["items"], serde_json::json!([]));
}

#[test]
fn a_value_that_cannot_be_written_as_json_crosses_as_null() {
    let mut keyed = std::collections::HashMap::new();
    keyed.insert((1, 2), "a map keyed by a pair is not JSON");
    assert_eq!(json(&keyed), "null");
    assert_eq!(json(&vec![1, 2]), "[1,2]");
}

#[test]
fn the_phrase_helpers_answer_as_the_core_does() {
    let words = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about";
    assert!(phrase_ok(words));
    assert!(!phrase_ok("abandon"));
    assert_eq!(phrase_suggest("zoo"), ["zoo"]);
    assert!(!backup_opens(words, "p1", &[0; 64]));
    assert_eq!(core_version(), client_core::version());
}

#[test]
fn the_steps_view_is_json_in_camel_case() {
    let mut core = Core::new();
    assert!(
        core.add_steps(
            "t1",
            r#"{"steps":[{"index":2,"atMs":"9","kind":"tool","label":"Run ls","status":"failed"}]}"#
        )
        .is_ok()
    );
    let v = parsed(&core.steps("t1"));
    assert_eq!(v["after"], 2);
    assert_eq!(v["more"], false);
    assert_eq!(v["rows"][0]["atMs"], 9);
    assert_eq!(v["rows"][0]["hasPicture"], false);
    assert_eq!(v["rows"][0]["status"], "failed");
}

#[test]
fn a_removed_project_is_named_and_its_chat_goes() {
    let mut core = folded();
    let line = r#"{"stream":"projects","seq":"1","id":"p:p1","projectRemoved":{"id":"p1"}}"#;
    assert!(matches!(core.ingest(line), Ok(Some(s)) if s == "projects"));
    assert_eq!(parsed(&core.removed_projects()), serde_json::json!(["p1"]));
    assert_eq!(parsed(&core.chat("p1"))["items"], serde_json::json!([]));
}
