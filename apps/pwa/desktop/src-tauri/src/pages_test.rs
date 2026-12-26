use super::*;

fn url(s: &str) -> Url {
    Url::parse(s).expect(s)
}

#[test]
fn the_brokers_pages_open_in_the_app_and_other_addresses_in_the_browser() {
    let page = url("https://broker.example.com/p/p1/threads");
    for (to, want) in [
        (
            "https://broker.example.com/p/p1/file/a.md/full",
            Goes::Window,
        ),
        ("blob:https://broker.example.com/0b1c", Goes::Window),
        ("https://editor.example.com/token/", Goes::Browser),
        ("http://broker.example.com/", Goes::Browser),
        ("https://broker.example.com:8443/", Goes::Browser),
        ("https://github.com/acme/web/pull/12", Goes::Browser),
        ("mailto:dana@example.com", Goes::Browser),
        ("file:///etc/passwd", Goes::Nowhere),
        ("about:blank", Goes::Nowhere),
        ("data:text/html,hello", Goes::Nowhere),
        ("ms-settings:privacy", Goes::Nowhere),
    ] {
        assert_eq!(goes(&page, &url(to)), want, "{to}");
    }
    assert_eq!(
        goes(&url("about:blank"), &url("about:blank")),
        Goes::Nowhere
    );
}

#[test]
fn the_main_window_is_left_to_the_code() {
    let conf: serde_json::Value =
        serde_json::from_str(include_str!("../tauri.conf.json")).expect("tauri.conf.json");
    let windows = conf["app"]["windows"].as_array().expect("windows");
    assert_eq!(windows.len(), 1);
    assert_eq!(windows[0]["create"], false);
    assert!(windows[0]["label"].is_null(), "the label is {MAIN}");
}
