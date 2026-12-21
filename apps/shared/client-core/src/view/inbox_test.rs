use protocol::v1 as pb;

use super::{
    AnswerVm, ApprovalVm, InboxView, LoginVm, QuestionItemVm, QuestionMachineVm, QuestionOptionVm,
    QuestionVm,
};

#[test]
fn a_question_with_items_keeps_them_and_takes_text_only_when_it_says_so() {
    for allow_text in [false, true] {
        let q = pb::Question {
            text: "ignored when there are items".to_owned(),
            allow_text,
            items: vec![pb::QuestionItem {
                prompt: "Deploy where?".to_owned(),
                header: "Target".to_owned(),
                options: vec![
                    pb::QuestionOption {
                        label: "Staging".to_owned(),
                        detail: "Safe".to_owned(),
                    },
                    pb::QuestionOption {
                        label: "Production".to_owned(),
                        detail: String::new(),
                    },
                ],
                recommended: 0,
                multi: true,
            }],
            ..Default::default()
        };
        let vm = QuestionVm::from(&q);
        assert_eq!(vm.allow_text, allow_text);
        assert_eq!(
            vm.items,
            [QuestionItemVm {
                prompt: "Deploy where?".to_owned(),
                header: "Target".to_owned(),
                options: vec![
                    QuestionOptionVm {
                        label: "Staging".to_owned(),
                        detail: "Safe".to_owned()
                    },
                    QuestionOptionVm {
                        label: "Production".to_owned(),
                        detail: String::new()
                    },
                ],
                recommended: 0,
                multi: true,
            }]
        );
    }
}

#[test]
fn a_question_view_carries_who_asked_and_what_was_answered() {
    let q = pb::Question {
        id: "q1".to_owned(),
        project: "p1".to_owned(),
        project_name: "App".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        from: "policy".to_owned(),
        action: "shell".to_owned(),
        detail: "git push".to_owned(),
        state: "answered".to_owned(),
        answers: vec![pb::QuestionAnswerItem {
            chosen: vec![1, 2],
            text: "both".to_owned(),
        }],
        answered_from: "inbox".to_owned(),
        answered_by: "you".to_owned(),
        created_ms: 42,
        machines: vec![pb::QuestionMachine {
            id: "m1".to_owned(),
            name: "mac-mini".to_owned(),
            os: "macos".to_owned(),
            used_by: "t9".to_owned(),
        }],
        ..Default::default()
    };
    let want = QuestionVm {
        id: "q1".to_owned(),
        project: "p1".to_owned(),
        project_name: "App".to_owned(),
        thread: "t1".to_owned(),
        thread_title: "Fold fix".to_owned(),
        from: "policy".to_owned(),
        items: vec![],
        allow_text: true,
        action: "shell".to_owned(),
        detail: "git push".to_owned(),
        state: "answered".to_owned(),
        answers: vec![AnswerVm {
            chosen: vec![1, 2],
            text: "both".to_owned(),
        }],
        answered_from: "inbox".to_owned(),
        answered_by: "you".to_owned(),
        created_ms: 42,
        machines: vec![QuestionMachineVm {
            id: "m1".to_owned(),
            name: "mac-mini".to_owned(),
            os: "macos".to_owned(),
            used_by: "t9".to_owned(),
        }],
    };
    assert_eq!(QuestionVm::from(&q), want);
}

#[test]
fn the_inbox_is_written_as_camel_case_json_with_every_list_present() {
    let view = InboxView {
        pending: vec![ApprovalVm {
            thread_title: "T".to_owned(),
            decided_by: "you".to_owned(),
            ..Default::default()
        }],
        logins: vec![LoginVm {
            machine_name: "Mac".to_owned(),
            expires_ms: 9,
            ..Default::default()
        }],
        questions: vec![QuestionVm {
            allow_text: true,
            answered_from: "chat".to_owned(),
            ..Default::default()
        }],
        ..Default::default()
    };
    let v = serde_json::to_value(&view).expect("a view is JSON");
    assert_eq!(v["pending"][0]["threadTitle"], "T");
    assert_eq!(v["pending"][0]["decidedBy"], "you");
    assert_eq!(v["pending"][0]["fromThread"], "");
    assert_eq!(v["logins"][0]["machineName"], "Mac");
    assert_eq!(v["logins"][0]["expiresMs"], 9);
    assert_eq!(v["questions"][0]["allowText"], true);
    assert_eq!(v["questions"][0]["answeredFrom"], "chat");
    assert_eq!(v["decided"], serde_json::json!([]));
    assert_eq!(v["loaded"], false);
}
