//! The shell's content security policy (security-hardening H11). It covers the pages the shell serves itself, the
//! Server page, which alone can call the shell's commands; a broker's pages carry the policy their server sends.

const CONF: &str = include_str!("../tauri.conf.json");
const SERVER_PAGE: &str = include_str!("../server/index.html");

fn csp() -> String {
    let conf: serde_json::Value = serde_json::from_str(CONF).expect("tauri.conf.json");
    conf["app"]["security"]["csp"]
        .as_str()
        .expect("a CSP, not null")
        .to_owned()
}

fn directive(csp: &str, name: &str) -> Vec<String> {
    csp.split(';')
        .map(str::trim)
        .find_map(|d| d.strip_prefix(&format!("{name} ")))
        .unwrap_or_default()
        .split_whitespace()
        .map(str::to_owned)
        .collect()
}

#[test]
fn the_shell_sets_a_csp_that_runs_only_its_own_scripts() {
    let csp = csp();
    assert!(!csp.contains("unsafe-eval"), "{csp}");
    assert_eq!(directive(&csp, "default-src"), ["'self'"]);
    assert_eq!(directive(&csp, "script-src"), ["'self'"]);
    assert_eq!(directive(&csp, "object-src"), ["'none'"]);
    assert_eq!(directive(&csp, "base-uri"), ["'none'"]);
    assert_eq!(directive(&csp, "form-action"), ["'none'"]);
    let connect = directive(&csp, "connect-src");
    for source in ["ipc:", "http://ipc.localhost"] {
        assert!(
            connect.iter().any(|s| s == source),
            "connect-src lacks {source}"
        );
    }
}

// Tauri adds the hashes of the page's script and style elements, and a hash makes a browser ignore 'unsafe-inline':
// an inline handler or style attribute on the Server page would be blocked.
#[test]
fn the_server_page_has_no_inline_handlers_or_style_attributes() {
    let lower = SERVER_PAGE.to_lowercase();
    for attr in [
        " style=",
        " onclick=",
        " onload=",
        " onsubmit=",
        " oninput=",
        "javascript:",
    ] {
        assert!(!lower.contains(attr), "the Server page has {attr}");
    }
    assert!(
        !lower.contains("<script src=\"http"),
        "the Server page loads a script from elsewhere"
    );
}
