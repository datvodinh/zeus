use protocol::v1 as pb;

use super::{cu_caption, host_line, model_line};

#[test]
fn a_model_change_reads_as_a_line_for_each_harness_and_model() {
    let cases = [
        ("", "", "Model: the default from now on"),
        ("", "opus", "Model: opus from now on"),
        ("claude-code", "", "Now on Claude Code"),
        ("claude-code", "opus", "Now on Claude Code \u{b7} opus"),
        ("codex", "gpt-5", "Now on Codex \u{b7} gpt-5"),
        ("opencode", "", "Now on OpenCode"),
        ("gemini-cli", "", "Now on Gemini CLI"),
        ("grok-build", "", "Now on Grok Build"),
        ("some-new-agent", "m1", "Now on some-new-agent \u{b7} m1"),
    ];
    for (harness, model, want) in cases {
        let m = pb::ModelChanged {
            harness: harness.to_owned(),
            model: model.to_owned(),
            ..Default::default()
        };
        assert_eq!(model_line(&m), want, "harness {harness:?}, model {model:?}");
    }
}

#[test]
fn a_host_change_says_who_the_coordinator_runs_on_and_why() {
    let cases = [
        ("claude-code", "", 0, "", "Coordinator back on Claude"),
        (
            "codex",
            "",
            1_700_000_000_000,
            "",
            "Coordinator on Codex until the limit resets",
        ),
        ("opencode", "", 0, "", "Coordinator back on OpenCode"),
        ("gemini-cli", "", 0, "", "Coordinator back on Gemini"),
        ("grok", "", 0, "", "Coordinator back on Grok"),
        ("grok-build", "", 0, "", "Coordinator back on Grok"),
        ("other", "", 0, "", "Coordinator back on other"),
        (
            "codex",
            "no_login",
            0,
            "opus",
            "Coordinator on Codex: no worker is signed in for opus",
        ),
        (
            "codex",
            "no_login",
            1_700_000_000_000,
            "opus",
            "Coordinator on Codex: no worker is signed in for opus",
        ),
        ("", "", 0, "", "Coordinator back on "),
    ];
    for (harness, reason, until_ms, skipped, want) in cases {
        let h = pb::HostChanged {
            harness: harness.to_owned(),
            reason: reason.to_owned(),
            until_ms,
            skipped_model: skipped.to_owned(),
            ..Default::default()
        };
        assert_eq!(
            host_line(&h),
            want,
            "harness {harness:?}, reason {reason:?}"
        );
    }
}

#[test]
fn a_computer_use_step_reads_as_a_caption() {
    let cases = [
        ("click", "", "Clicking"),
        ("click", "Save", "Clicking Save"),
        ("double_click", "", "Clicking"),
        ("double_click", "report.pdf", "Clicking report.pdf"),
        ("type", "my secret text", "Typing"),
        ("key", "Enter", "Pressing Enter"),
        ("scroll", "down", "Scrolling"),
        ("screenshot", "", "Looking"),
        ("drag", "x", "drag"),
        ("", "", ""),
    ];
    for (action, text, want) in cases {
        let c = pb::CuStep {
            action: action.to_owned(),
            text: text.to_owned(),
            ..Default::default()
        };
        assert_eq!(cu_caption(&c), want, "action {action:?}, text {text:?}");
    }
}
