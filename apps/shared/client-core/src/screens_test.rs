use protocol::v1 as pb;

use super::cu_caption;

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
