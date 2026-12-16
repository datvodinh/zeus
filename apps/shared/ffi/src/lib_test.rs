use std::sync::Arc;

use super::{
    Core, CoreError, backup_opens, backup_public_key, backup_restore_key, core_version, phrase_new,
    phrase_ok, phrase_suggest, steps_page,
};

const LINE: &str =
    r#"{"stream":"chat:p1","seq":"7","id":"m1","tsMs":"1000","agentMessage":{"text":"hello"}}"#;
const WORDS: &str =
    "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about";

fn folded() -> Core {
    let core = Core::new();
    let changed = core.ingest(LINE.to_owned()).expect("a well-formed event");
    assert_eq!(changed, Some("chat:p1".to_owned()));
    core
}

fn message(e: &CoreError) -> (&'static str, String) {
    match e {
        CoreError::BadEvent { message } => ("bad event", message.clone()),
        CoreError::Backup { message } => ("backup", message.clone()),
    }
}

#[test]
fn ingest_names_the_changed_stream_and_nothing_for_a_duplicate() {
    let core = folded();
    assert_eq!(core.ingest(LINE.to_owned()).expect("well-formed"), None);
}

#[test]
fn a_malformed_event_is_a_bad_event_error_that_says_why_and_keeps_nothing() {
    let core = Core::new();
    for input in ["", "null", "{\"seq\":\"x\"}", &LINE[..LINE.len() - 1]] {
        let err = core
            .ingest(input.to_owned())
            .expect_err("a malformed event is refused");
        let (kind, text) = message(&err);
        assert_eq!(kind, "bad event", "{input}");
        assert!(text.starts_with("bad event: "), "{input}: {text}");
        assert_eq!(err.to_string(), text);
    }
    assert!(core.cursors().is_empty());
}

#[test]
fn cursors_name_each_stream_and_where_it_stands() {
    let core = folded();
    core.mark_loaded("inbox".to_owned());
    let got: Vec<(String, u64)> = core
        .cursors()
        .into_iter()
        .map(|c| (c.stream, c.since_seq))
        .collect();
    assert_eq!(got, [("chat:p1".to_owned(), 7), ("inbox".to_owned(), 0)]);
    core.drop_stream("chat:p1".to_owned());
    assert_eq!(core.cursors().len(), 1);
}

#[test]
fn the_screens_come_back_as_records() {
    let core = folded();
    core.mark_loaded("chat:p1".to_owned());
    let chat = core.chat("p1".to_owned());
    assert!(chat.loaded);
    assert_eq!(chat.items.len(), 1);
    assert!(core.thread("t1".to_owned()).thread.is_none());
    assert_eq!(core.threads("p1".to_owned()), vec![]);
    assert_eq!(core.pulls("p1".to_owned()), vec![]);
    assert_eq!(core.artifacts("p1".to_owned()), vec![]);
    assert_eq!(core.artifact("p1".to_owned(), "plan".to_owned()), None);
    assert_eq!(core.inbox().pending, vec![]);
    assert_eq!(core.fleet().machines, vec![]);
}

#[test]
fn a_snapshot_restores_into_another_core_and_a_broken_one_does_not() {
    let core = folded();
    core.mark_loaded("chat:p1".to_owned());
    let snap = core.snapshot(10);

    let back = Core::new();
    assert!(back.restore(snap.clone()));
    assert_eq!(back.chat("p1".to_owned()), core.chat("p1".to_owned()));

    let cut = Core::new();
    assert!(!cut.restore(snap[..snap.len() / 2].to_owned()));
    assert!(cut.cursors().is_empty());

    let none = Core::new();
    assert!(none.restore(core.snapshot(0)));
    assert_eq!(none.chat("p1".to_owned()).items, vec![]);
    assert_eq!(none.cursors()[0].since_seq, 7);
}

#[test]
fn a_core_keeps_working_after_a_thread_panicked_while_holding_it() {
    let core = Arc::new(folded());
    let held = Arc::clone(&core);
    let joined = std::thread::spawn(move || {
        let _guard = held.core();
        panic!("a panic while the core is locked");
    })
    .join();
    assert!(joined.is_err());
    assert_eq!(core.cursors().len(), 1);
    assert_eq!(core.ingest(LINE.to_owned()).expect("well-formed"), None);
}

#[test]
fn a_core_can_be_fed_from_many_threads() {
    let core = Arc::new(Core::new());
    let workers: Vec<_> = (0..8_u64)
        .map(|n| {
            let core = Arc::clone(&core);
            std::thread::spawn(move || {
                for seq in 1..=50_u64 {
                    let line = format!(
                        r#"{{"stream":"thread:t{n}","seq":"{seq}","id":"e{seq}","quietLine":{{"text":"x"}}}}"#
                    );
                    assert!(core.ingest(line).is_ok());
                }
            })
        })
        .collect();
    for w in workers {
        assert!(w.join().is_ok());
    }
    let cursors = core.cursors();
    assert_eq!(cursors.len(), 8);
    assert!(cursors.iter().all(|c| c.since_seq == 50));
}

#[test]
fn a_backup_refusal_is_a_backup_error_with_the_cores_message() {
    let cases = [
        (phrase_new(vec![0; 15]).err(), "too few random bytes"),
        (
            backup_public_key("not a phrase".to_owned()).err(),
            "the recovery phrase is not twelve words of the list",
        ),
        (
            backup_restore_key(
                WORDS.to_owned(),
                "p1".to_owned(),
                "m1".to_owned(),
                vec![0; 8],
                vec![0; 32],
                vec![0; 32],
            )
            .err(),
            "a key does not parse",
        ),
        (
            backup_restore_key(
                WORDS.to_owned(),
                "p1".to_owned(),
                "m1".to_owned(),
                vec![9; 64],
                vec![0; 32],
                vec![0; 32],
            )
            .err(),
            "these words do not open the backup",
        ),
    ];
    for (err, want) in cases {
        let err = err.unwrap_or_else(|| panic!("refused: {want}"));
        assert_eq!(message(&err), ("backup", want.to_owned()));
        assert_eq!(err.to_string(), want);
    }
}

#[test]
fn the_phrase_helpers_answer_as_the_core_does() {
    assert_eq!(phrase_new(vec![0; 16]).expect("sixteen bytes"), WORDS);
    assert!(phrase_ok(WORDS.to_owned()));
    assert!(!phrase_ok("abandon".to_owned()));
    assert_eq!(phrase_suggest("zoo".to_owned()), ["zoo"]);
    assert_eq!(
        backup_public_key(WORDS.to_owned()).ok(),
        client_core::backup::public_key(WORDS).ok()
    );
    assert!(!backup_opens(
        WORDS.to_owned(),
        "p1".to_owned(),
        vec![0; 64]
    ));
    assert_eq!(core_version(), client_core::version());
}

#[test]
fn a_steps_page_folds_into_the_steps_view_and_a_bad_page_says_why() {
    let core = Core::new();
    assert!(core.steps("t1".to_owned()).more);
    assert_eq!(steps_page(), 200);
    core.add_steps(
        "t1".to_owned(),
        r#"{"steps":[{"index":1,"kind":"computer","label":"Click (1, 2)","status":"done","screenshotBlob":"b"}]}"#
            .to_owned(),
    )
    .expect("a Steps page");
    let v = core.steps("t1".to_owned());
    assert_eq!(v.rows.len(), 1);
    assert!(v.rows[0].has_picture);
    assert!(!v.more);
    let err = core
        .add_steps("t1".to_owned(), "{".to_owned())
        .expect_err("not a page");
    assert_eq!(message(&err).0, "bad event");
}

#[test]
fn a_removed_project_is_named() {
    let core = folded();
    let line = r#"{"stream":"projects","seq":"1","id":"p:p1","projectRemoved":{"id":"p1"}}"#;
    assert_eq!(
        core.ingest(line.to_owned()).expect("it folds"),
        Some("projects".to_owned())
    );
    assert_eq!(core.removed_projects(), vec!["p1".to_owned()]);
    assert_eq!(core.chat("p1".to_owned()).items.len(), 0);
}
