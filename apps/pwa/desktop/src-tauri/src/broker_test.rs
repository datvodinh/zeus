use super::*;
use std::io::{Read, Write};
use std::net::TcpListener;
use std::thread;

fn dir() -> tempfile::TempDir {
    tempfile::tempdir().expect("temp dir")
}

/// One HTTP answer with this status line on a local port; returns the broker's address.
fn serve(status: &'static str) -> String {
    let l = TcpListener::bind("127.0.0.1:0").expect("bind");
    let addr = l.local_addr().expect("addr");
    thread::spawn(move || {
        if let Ok((mut s, _)) = l.accept() {
            let mut buf = [0u8; 1024];
            let _ = s.read(&mut buf);
            let _ = write!(
                s,
                "HTTP/1.1 {status}\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok"
            );
        }
    });
    format!("http://{addr}")
}

#[test]
fn an_address_becomes_its_origin() {
    for (input, want) in [
        ("zeus.example.com", "https://zeus.example.com"),
        (
            "  https://zeus.example.com/inbox?x=1 ",
            "https://zeus.example.com",
        ),
        ("http://127.0.0.1:8080/", "http://127.0.0.1:8080"),
        ("https://b.example:8443", "https://b.example:8443"),
    ] {
        assert_eq!(normalize(input).as_deref(), Ok(want), "{input}");
    }
    for bad in [
        "",
        "   ",
        "ftp://x.example",
        "https://",
        "http:// spaces .example",
    ] {
        assert!(normalize(bad).is_err(), "{bad:?} should be refused");
    }
}

#[test]
fn no_file_shows_server() {
    let d = dir();
    assert_eq!(read(d.path()), None);
    assert_eq!(start(d.path(), |_| panic!("nothing to check")), Ok(None));
}

#[test]
fn a_broker_that_answers_is_stored_and_opened_next_time() {
    let d = dir();
    let url = serve("200 OK");
    assert_eq!(choose(d.path(), &url, check), Ok(url.clone()));
    assert_eq!(read(d.path()), Some(url.clone()));
    assert_eq!(start(d.path(), |_| Ok(())), Ok(Some(url)));
}

#[test]
fn one_that_does_not_answer_keeps_server_with_the_error_and_stores_nothing() {
    let d = dir();
    let gone = {
        let l = TcpListener::bind("127.0.0.1:0").expect("bind");
        format!("http://{}", l.local_addr().expect("addr"))
    };
    let e = choose(d.path(), &gone, check).expect_err("refused");
    assert_eq!(e, format!("{gone} did not answer."));
    assert_eq!(read(d.path()), None);

    let other = serve("404 Not Found");
    let e = choose(d.path(), &other, check).expect_err("not a broker");
    assert!(e.contains("answered 404"), "{e}");
    assert_eq!(read(d.path()), None);
}

#[test]
fn a_stored_broker_that_no_longer_answers_opens_server_with_why() {
    let d = dir();
    write(d.path(), "https://old.example").expect("write");
    let got = start(d.path(), |u| Err(format!("{u} did not answer.")));
    assert_eq!(
        got,
        Err((
            "https://old.example".into(),
            "https://old.example did not answer.".into()
        ))
    );
}

#[test]
fn use_another_broker_forgets_it() {
    let d = dir();
    write(d.path(), "https://a.example").expect("write");
    forget(d.path()).expect("forget");
    assert_eq!(read(d.path()), None);
    forget(d.path()).expect("forgetting twice is fine");
}

#[test]
fn a_damaged_file_reads_as_none() {
    let d = dir();
    fs::write(d.path().join("broker.json"), "{not json").expect("write");
    assert_eq!(read(d.path()), None);
    fs::write(d.path().join("broker.json"), r#"{"url":"ftp://x"}"#).expect("write");
    assert_eq!(read(d.path()), None);
}
