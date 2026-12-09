use protocol::v1 as pb;

use super::{ChangesVm, PullVm, QuoteVm};

#[test]
fn a_pull_request_is_named_by_its_repo_and_number() {
    let p = PullVm {
        repo: "acme/app".to_owned(),
        number: 142,
        ..Default::default()
    };
    assert_eq!(p.key(), "acme/app#142");
    assert_eq!(PullVm::default().key(), "#0");
}

#[test]
fn a_pull_request_view_carries_every_field_of_the_record() {
    let p = pb::PullRequest {
        project: "p1".to_owned(),
        repo: "acme/app".to_owned(),
        number: 7,
        state: "open".to_owned(),
        files: 3,
        additions: 40,
        deletions: 2,
        checks: "passed".to_owned(),
        title: "Fix the fold".to_owned(),
        url: "https://example.test/acme/app/pull/7".to_owned(),
        head: "fix".to_owned(),
        base: "main".to_owned(),
        head_sha: "abc123".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        checked_ms: 99,
    };
    let want = PullVm {
        project: "p1".to_owned(),
        repo: "acme/app".to_owned(),
        number: 7,
        state: "open".to_owned(),
        files: 3,
        additions: 40,
        deletions: 2,
        checks: "passed".to_owned(),
        title: "Fix the fold".to_owned(),
        url: "https://example.test/acme/app/pull/7".to_owned(),
        head: "fix".to_owned(),
        base: "main".to_owned(),
        head_sha: "abc123".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        checked_ms: 99,
    };
    assert_eq!(PullVm::from(&p), want);
}

#[test]
fn missing_changes_and_a_missing_quote_are_all_zero_and_empty() {
    assert_eq!(ChangesVm::from(None), ChangesVm::default());
    assert_eq!(QuoteVm::from(None), QuoteVm::default());
    assert_eq!(QuoteVm::default().path, "", "an empty path means no quote");
}

#[test]
fn changes_and_a_quote_carry_their_numbers() {
    let c = pb::Changes {
        files: 2,
        additions: 10,
        deletions: 4,
        as_of_ms: 77,
    };
    assert_eq!(
        ChangesVm::from(Some(&c)),
        ChangesVm {
            files: 2,
            additions: 10,
            deletions: 4,
            as_of_ms: 77
        }
    );
    let q = pb::Quote {
        path: "src/fold.rs".to_owned(),
        start_line: 3,
        end_line: 9,
        side: "new".to_owned(),
        text: "let x = 1;".to_owned(),
    };
    assert_eq!(
        QuoteVm::from(Some(&q)),
        QuoteVm {
            path: "src/fold.rs".to_owned(),
            start_line: 3,
            end_line: 9,
            side: "new".to_owned()
        }
    );
}

#[test]
fn a_pull_request_is_written_as_camel_case_json() {
    let p = PullVm {
        head_sha: "abc".to_owned(),
        thread_title: "T".to_owned(),
        checked_ms: 5,
        ..Default::default()
    };
    let v = serde_json::to_value(&p).expect("a view is JSON");
    assert_eq!(v["headSha"], "abc");
    assert_eq!(v["threadTitle"], "T");
    assert_eq!(v["checkedMs"], 5);
    assert!(v.get("head_sha").is_none());
}
