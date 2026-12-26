//! Replay: a session as the broker sends it (protojson, four streams) folds to the same screens however it
//! arrives: whole, twice, resumed from a snapshot, or after a reconnect. Broken frames are refused.

mod support;

use std::path::Path;

use client_core::view::{ChatView, FleetView, InboxView, Item, ThreadView};
use client_core::wire::StreamEvent;
use client_core::{Core, FLEET, INBOX};
use support::{core_of, ev};

/// One session in arrival order: a request in the chat, a thread that works on it, an approval and the fleet.
const SESSION: &[&str] = &[
    r#"{"stream":"fleet","seq":"1","id":"m1","tsMs":"900","kind":"computer","computer":{"machine":{"id":"m1","name":"Mac","online":false,"screen":{"sandbox":true}}}}"#,
    r#"{"stream":"chat:p1","seq":"1","id":"u1","tsMs":"1000","kind":"user_message","userMessage":{"text":"Fix the fold","authorName":"Ada","author":"human"}}"#,
    r#"{"stream":"chat:p1","seq":"2","id":"s1","tsMs":"1100","kind":"session_state","sessionState":{"state":"running"}}"#,
    r#"{"stream":"chat:p1","seq":"3","id":"th1","tsMs":"1110","kind":"thought","thought":{"text":"Let me"}}"#,
    r#"{"stream":"chat:p1","seq":"4","id":"th1","tsMs":"1120","thought":{"text":" think","append":true}}"#,
    r#"{"stream":"chat:p1","seq":"5","id":"c1","tsMs":"1130","kind":"chat_message","chatMessage":{"author":"coordinator","text":"On it"}}"#,
    r#"{"stream":"chat:p1","seq":"6","id":"c1","tsMs":"1140","chatMessage":{"text":".","append":true}}"#,
    r#"{"stream":"chat:p1","seq":"7","id":"card:t1","tsMs":"1200","kind":"thread.started","threadStarted":{"thread":{"id":"t1","project":"p1","title":"Fold fix","state":"working","createdMs":"1200","updatedMs":"1200"}}}"#,
    r#"{"stream":"thread:t1","seq":"1","id":"run:r1","tsMs":"1210","kind":"run.placed","runPlaced":{"run":{"id":"r1","thread":"t1","machine":"m1","machineName":"Mac","state":"running","startedMs":"1210"}}}"#,
    r#"{"stream":"fleet","seq":"2","id":"m1","tsMs":"1215","computer":{"machine":{"id":"m1","name":"Mac","online":true,"screen":{"sandbox":true}}}}"#,
    r#"{"stream":"fleet","seq":"3","id":"u:l1","tsMs":"1216","kind":"usage","usage":{"usage":{"login":"l1","provider":"openai","utilization":0.25,"running":1,"maxParallel":4,"windows":[{"name":"week","utilization":0.1,"resetsMs":"9000"}]}}}"#,
    r#"{"stream":"thread:t1","seq":"2","id":"plan","tsMs":"1220","kind":"plan","plan":{"steps":[{"text":"Read","state":"now"},{"text":"Write","state":"todo"}]}}"#,
    r#"{"stream":"thread:t1","seq":"3","id":"tool1","tsMs":"1230","kind":"tool_call","toolCall":{"status":"running","tool":{"category":"shell","title":"Run tests","native":"Bash","inputJson":"{\"command\":\"cargo test\"}"}}}"#,
    r#"{"stream":"fleet","seq":"4","id":"agent:r1","tsMs":"1235","kind":"desktop","desktopChanged":{"desktop":{"id":"agent:r1","machine":"m1","kind":"sandbox","state":"ready","driver":"agent","thread":"t1","run":"r1"}}}"#,
    r#"{"stream":"thread:t1","seq":"4","id":"scr","tsMs":"1240","kind":"screen","screen":{"run":"r1","live":true,"driving":"agent"}}"#,
    r#"{"stream":"thread:t1","seq":"5","id":"cu1","tsMs":"1250","kind":"cu_step","cuStep":{"action":"click","text":"Save"}}"#,
    r#"{"stream":"thread:t1","seq":"6","id":"ap1","tsMs":"1300","kind":"approval.requested","approvalRequested":{"approval":{"id":"ap1","project":"p1","thread":"t1","action":"shell","detail":"git push","status":"pending","createdMs":"1300"}}}"#,
    r#"{"stream":"inbox","seq":"1","id":"ap1","tsMs":"1300","kind":"approval.requested","approvalRequested":{"approval":{"id":"ap1","project":"p1","thread":"t1","action":"shell","detail":"git push","status":"pending","createdMs":"1300"}}}"#,
    r#"{"stream":"inbox","seq":"2","id":"q1","tsMs":"1310","kind":"question","question":{"id":"q1","project":"p1","thread":"t1","text":"Which branch?","from":"agent","createdMs":"1310"}}"#,
    r#"{"stream":"chat:p1","seq":"8","id":"card:t1","tsMs":"1320","kind":"thread.state","threadState":{"thread":{"id":"t1","project":"p1","title":"Fold fix","state":"needs_you","createdMs":"1200","updatedMs":"1320"}}}"#,
    r#"{"stream":"inbox","seq":"3","id":"ap1","tsMs":"1400","kind":"approval.resolved","approvalResolved":{"approval":{"id":"ap1","project":"p1","thread":"t1","action":"shell","detail":"git push","status":"approved","decidedBy":"you","createdMs":"1300"}}}"#,
    r#"{"stream":"thread:t1","seq":"7","id":"ap1","tsMs":"1400","kind":"approval.resolved","approvalResolved":{"approval":{"id":"ap1","project":"p1","thread":"t1","action":"shell","detail":"git push","status":"approved","decidedBy":"you","createdMs":"1300"}}}"#,
    r#"{"stream":"thread:t1","seq":"8","id":"tool1","tsMs":"1410","toolCall":{"status":"done","output":"ok"}}"#,
    r#"{"stream":"thread:t1","seq":"9","id":"plan","tsMs":"1420","plan":{"steps":[{"text":"Read","state":"done"},{"text":"Write","state":"now"}]}}"#,
    r#"{"stream":"thread:t1","seq":"10","id":"a1","tsMs":"1430","kind":"agent_message","agentMessage":{"text":"Done"}}"#,
    r#"{"stream":"thread:t1","seq":"11","id":"a1","tsMs":"1440","agentMessage":{"text":"!","append":true}}"#,
    r#"{"stream":"chat:p1","seq":"9","id":"pr:acme/app#7","tsMs":"1450","kind":"pull_request","pullRequestChanged":{"pullRequest":{"project":"p1","repo":"acme/app","number":7,"state":"open","thread":"t1","checkedMs":"1450"}}}"#,
    r#"{"stream":"thread:t1","seq":"12","id":"te1","tsMs":"1460","kind":"turn_end","turnEnd":{"reason":"end_turn","inputTokens":"120","outputTokens":"30"}}"#,
    r#"{"stream":"thread:t1","seq":"13","id":"run:r1","tsMs":"1470","runPlaced":{"run":{"id":"r1","thread":"t1","machine":"m1","machineName":"Mac","state":"finished","startedMs":"1210","endedMs":"1470"}}}"#,
    r#"{"stream":"inbox","seq":"4","id":"login1","tsMs":"1480","kind":"login.required","loginRequired":{"harness":"codex","machine":"m1","machineName":"Mac","code":"ABCD-1234","url":"https://example.test/device","expiresMs":"9000"}}"#,
    r#"{"stream":"chat:p1","seq":"10","id":"fin:t1","tsMs":"1500","kind":"thread.finished","threadFinished":{"thread":{"id":"t1","project":"p1","title":"Fold fix","state":"done","createdMs":"1200","updatedMs":"1500"},"summary":"Fold fixed"}}"#,
    r#"{"stream":"chat:p1","seq":"11","id":"s2","tsMs":"1510","kind":"session_state","sessionState":{"state":"idle"}}"#,
];

const STREAMS: [&str; 4] = ["chat:p1", "thread:t1", INBOX, FLEET];

/// Every screen and where each stream stands.
#[derive(Debug, PartialEq)]
struct Screens {
    chat: ChatView,
    thread: ThreadView,
    inbox: InboxView,
    fleet: FleetView,
    cursors: Vec<(String, u64)>,
}

fn screens(core: &Core) -> Screens {
    Screens {
        chat: core.chat("p1"),
        thread: core.thread("t1"),
        inbox: core.inbox(),
        fleet: core.fleet(),
        cursors: core.cursors(),
    }
}

fn session() -> Vec<StreamEvent> {
    SESSION
        .iter()
        .map(|line| serde_json::from_str(line).expect("the session is well-formed protojson"))
        .collect()
}

/// A core that folded the first `n` lines, every stream replayed to its head.
fn folded(n: usize) -> Core {
    let mut core = Core::new();
    for line in &SESSION[..n] {
        core.ingest_json(line).expect("a well-formed line");
    }
    for s in STREAMS {
        core.mark_loaded(s);
    }
    core
}

#[test]
fn the_whole_session_folds_to_the_screens_a_user_expects() {
    let got = screens(&folded(SESSION.len()));

    let rows: Vec<String> = got
        .chat
        .items
        .iter()
        .map(|i| match i {
            Item::You { text, .. } => format!("you: {text}"),
            Item::Thought { text, .. } => format!("thought: {text}"),
            Item::Message { author, text, .. } => format!("{author}: {text}"),
            Item::Thread { thread, .. } => format!("card: {} {}", thread.id, thread.state),
            Item::Finished {
                summary, failed, ..
            } => format!("finished: {summary} {failed}"),
            other => format!("unexpected: {other:?}"),
        })
        .collect();
    assert_eq!(
        rows,
        [
            "you: Fix the fold",
            "thought: Let me think",
            "coordinator: On it.",
            "card: t1 done",
            "finished: Fold fixed false"
        ]
    );
    assert!(!got.chat.working);
    assert_eq!(got.chat.pulls.len(), 1);
    assert_eq!(got.chat.threads.len(), 1);

    let thread = &got.thread;
    assert_eq!(
        thread.thread.as_ref().map(|t| t.state.as_str()),
        Some("done")
    );
    let plan: Vec<(&str, &str, i64)> = thread
        .plan
        .iter()
        .map(|s| (s.text.as_str(), s.state.as_str(), s.done_ms))
        .collect();
    assert_eq!(plan, [("Read", "done", 1220), ("Write", "now", 0)]);
    assert_eq!(thread.runs.len(), 1);
    assert_eq!(thread.runs[0].state, "finished");
    let screen = thread.screen.as_ref().expect("the thread showed a screen");
    assert!(!screen.live, "its run finished");
    assert_eq!(screen.caption, "Clicking Save");
    let tool = thread
        .items
        .iter()
        .find_map(|i| match i {
            Item::Tool {
                status,
                title,
                output,
                ..
            } => Some((status.as_str(), title.as_str(), output.as_str())),
            _ => None,
        })
        .expect("a tool row");
    assert_eq!(tool, ("done", "Run tests", "ok"));
    assert!(
        thread
            .items
            .iter()
            .any(|i| matches!(i, Item::Agent { text, .. } if text == "Done!"))
    );

    assert_eq!(got.inbox.pending, vec![]);
    assert_eq!(got.inbox.decided.len(), 1);
    assert_eq!(got.inbox.decided[0].decided_by, "you");
    assert_eq!(got.inbox.questions.len(), 1);
    assert_eq!(got.inbox.logins.len(), 1);

    assert_eq!(got.fleet.machines.len(), 1);
    assert!(got.fleet.machines[0].online);
    let desktops: Vec<&str> = got.fleet.desktops.iter().map(|d| d.id.as_str()).collect();
    assert_eq!(desktops, ["agent:r1"]);
    assert_eq!(got.fleet.usage.len(), 1);
    let week = &got.fleet.usage[0].windows[0];
    assert_eq!(
        (week.name.as_str(), week.utilization, week.resets_ms),
        ("week", 0.1, 9000)
    );

    assert_eq!(
        got.cursors,
        [
            ("chat:p1".to_owned(), 11),
            ("fleet".to_owned(), 4),
            ("inbox".to_owned(), 4),
            ("thread:t1".to_owned(), 13)
        ]
    );
}

#[test]
fn folding_the_session_again_gives_the_same_screens_and_the_same_json() {
    let (a, b) = (folded(SESSION.len()), folded(SESSION.len()));
    assert_eq!(screens(&a), screens(&b));
    for (x, y) in [
        (
            serde_json::to_string(&a.chat("p1")),
            serde_json::to_string(&b.chat("p1")),
        ),
        (
            serde_json::to_string(&a.thread("t1")),
            serde_json::to_string(&b.thread("t1")),
        ),
        (
            serde_json::to_string(&a.inbox()),
            serde_json::to_string(&b.inbox()),
        ),
        (
            serde_json::to_string(&a.fleet()),
            serde_json::to_string(&b.fleet()),
        ),
    ] {
        assert_eq!(x.expect("a view is JSON"), y.expect("a view is JSON"));
    }
    assert_eq!(a.snapshot(usize::MAX), b.snapshot(usize::MAX));
}

#[test]
fn events_folded_from_structs_and_from_protojson_give_the_same_screens() {
    let mut from_structs = core_of(session());
    for s in STREAMS {
        from_structs.mark_loaded(s);
    }
    assert_eq!(screens(&from_structs), screens(&folded(SESSION.len())));
}

#[test]
fn a_session_delivered_again_changes_nothing() {
    let mut core = folded(SESSION.len());
    let before = screens(&core);
    for line in SESSION {
        assert_eq!(
            core.ingest_json(line).expect("a well-formed line"),
            None,
            "a line at or below the head is a duplicate: {line}"
        );
    }
    assert_eq!(screens(&core), before);
}

#[test]
fn streams_delivered_one_after_another_fold_like_the_interleaved_session() {
    let mut by_stream = session();
    by_stream.sort_by(|a, b| a.stream.cmp(&b.stream));
    let mut core = core_of(by_stream);
    for s in STREAMS {
        core.mark_loaded(s);
    }
    assert_eq!(screens(&core), screens(&folded(SESSION.len())));
}

#[test]
fn resuming_from_a_snapshot_at_any_point_and_replaying_from_its_cursors_equals_the_full_fold() {
    let want = screens(&folded(SESSION.len()));
    for cut in 0..=SESSION.len() {
        let mut core = Core::new();
        assert!(core.restore(&folded(cut).snapshot(usize::MAX)), "cut {cut}");
        assert_eq!(
            screens(&core),
            screens(&folded(cut)),
            "restored at cut {cut}"
        );

        let cursors = core.cursors();
        let since = |stream: &str| {
            cursors
                .iter()
                .find(|(name, _)| name == stream)
                .map_or(0, |(_, seq)| *seq)
        };
        let replay: Vec<StreamEvent> = session()
            .into_iter()
            .filter(|e| e.seq > since(&e.stream))
            .collect();
        assert_eq!(
            replay.len(),
            SESSION.len() - cut,
            "cut {cut}: only what came after"
        );
        for e in replay {
            assert!(
                core.ingest(e).is_some(),
                "cut {cut}: a replayed event is new"
            );
        }
        assert_eq!(screens(&core), want, "cut {cut}");
    }
}

#[test]
fn a_reconnect_that_replays_more_than_was_missed_equals_the_full_fold() {
    let want = screens(&folded(SESSION.len()));
    for cut in 0..=SESSION.len() {
        let mut core = folded(cut);
        for line in SESSION {
            core.ingest_json(line).expect("a well-formed line");
        }
        assert_eq!(screens(&core), want, "cut {cut}");
    }
}

#[test]
fn a_truncated_frame_is_refused_and_leaves_the_fold_as_it_was() {
    let mut core = folded(SESSION.len() / 2);
    let before = screens(&core);
    let mut tried = 0;
    for line in SESSION {
        for cut in (0..line.len()).filter(|c| line.is_char_boundary(*c)) {
            assert!(
                core.ingest_json(&line[..cut]).is_err(),
                "{cut} bytes of {line}"
            );
            tried += 1;
        }
    }
    assert!(tried > 1000, "every prefix of every line was tried");
    assert_eq!(screens(&core), before);
}

#[test]
fn a_frame_with_a_broken_byte_never_panics_and_a_refused_one_changes_nothing() {
    for line in SESSION {
        for at in 0..line.len() {
            for with in *b"\"{}\\0 " {
                let mut bytes = line.as_bytes().to_vec();
                bytes[at] = with;
                let Ok(bent) = String::from_utf8(bytes) else {
                    continue;
                };
                let mut core = Core::new();
                if core.ingest_json(&bent).is_err() {
                    assert!(core.cursors().is_empty(), "byte {at} of {line}");
                }
            }
        }
    }
}

#[test]
fn a_harness_recording_is_not_a_stream_event_and_every_line_of_it_is_refused() {
    let testdata = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../../proto/testdata");
    let mut core = Core::new();
    let mut lines = 0;
    for case in [
        "claudecode/basic",
        "claudecode/deny_multiturn",
        "codex/approvals",
    ] {
        let path = testdata.join(case).join("stream.jsonl");
        let text =
            std::fs::read_to_string(&path).unwrap_or_else(|e| panic!("{}: {e}", path.display()));
        for line in text.lines().filter(|l| !l.trim().is_empty()) {
            assert!(core.ingest_json(line).is_err(), "{case}: {line}");
            let half = (0..=line.len() / 2)
                .rev()
                .find(|c| line.is_char_boundary(*c))
                .unwrap_or(0);
            assert!(
                core.ingest_json(&line[..half]).is_err(),
                "{case}, cut: {line}"
            );
            lines += 1;
        }
    }
    assert!(lines > 200, "the recordings were read: {lines} lines");
    assert_eq!(core.cursors(), vec![]);
}

#[test]
fn an_event_built_by_hand_folds_like_the_same_event_off_the_wire() {
    use client_core::wire::{self as pb, stream_event::Body};
    let built = ev(
        "chat:p1",
        1,
        "u1",
        1000,
        Body::UserMessage(pb::UserMessage {
            text: "Fix the fold".to_owned(),
            author_name: "Ada".to_owned(),
            author: "human".to_owned(),
            ..Default::default()
        }),
    );
    let mut wired: StreamEvent = serde_json::from_str(SESSION[1]).expect("well-formed");
    wired.kind.clear();
    assert_eq!(wired, built);
    assert_eq!(
        core_of([built]).chat("p1").items,
        core_of([wired]).chat("p1").items
    );
}
