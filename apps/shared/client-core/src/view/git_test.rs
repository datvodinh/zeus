use protocol::v1 as pb;

use super::{ChangesVm, PullVm, QuoteVm};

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
