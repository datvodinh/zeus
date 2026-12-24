use std::sync::atomic::{AtomicUsize, Ordering};

use tauri::webview::{NewWindowFeatures, NewWindowResponse};
use tauri::{AppHandle, Manager, Url, WebviewUrl, WebviewWindow, WebviewWindowBuilder, Wry};

const MAIN: &str = "main";
const SIZE: (f64, f64) = (1040.0, 760.0);

static OPENED: AtomicUsize = AtomicUsize::new(0);

#[derive(Debug, PartialEq, Eq)]
enum Goes {
    Window,
    Browser,
    Nowhere,
}

fn goes(page: &Url, to: &Url) -> Goes {
    if to.origin().is_tuple() && to.origin() == page.origin() {
        Goes::Window
    } else if matches!(to.scheme(), "http" | "https" | "mailto") {
        Goes::Browser
    } else {
        Goes::Nowhere
    }
}

pub fn main(app: &AppHandle) -> Option<WebviewWindow> {
    app.get_webview_window(MAIN)
}

pub fn open_main(app: &AppHandle) -> tauri::Result<WebviewWindow> {
    let handle = app.clone();
    WebviewWindowBuilder::from_config(app, &app.config().app.windows[0])?
        .on_new_window(move |to, features| answer(&handle, MAIN, &to, features))
        .build()
}

pub fn close_others(app: &AppHandle) {
    for (label, window) in app.webview_windows() {
        if label != MAIN {
            let _ = window.close();
        }
    }
}

fn answer(
    app: &AppHandle,
    from: &str,
    to: &Url,
    features: NewWindowFeatures,
) -> NewWindowResponse<Wry> {
    let page = app.get_webview_window(from).and_then(|w| w.url().ok());
    match page.map_or(Goes::Nowhere, |page| goes(&page, to)) {
        Goes::Window => open_page(app, features).map_or(NewWindowResponse::Deny, |window| {
            NewWindowResponse::Create { window }
        }),
        Goes::Browser => {
            let _ = open::that_detached(to.as_str());
            NewWindowResponse::Deny
        }
        Goes::Nowhere => NewWindowResponse::Deny,
    }
}

fn open_page(app: &AppHandle, features: NewWindowFeatures) -> Option<WebviewWindow> {
    let label = format!("page-{}", OPENED.fetch_add(1, Ordering::Relaxed));
    let (handle, from) = (app.clone(), label.clone());
    let blank = Url::parse("about:blank").ok()?;
    WebviewWindowBuilder::new(app, label, WebviewUrl::External(blank))
        .title(&app.config().app.windows[0].title)
        .inner_size(SIZE.0, SIZE.1)
        .window_features(features)
        .on_document_title_changed(|window, title| {
            let _ = window.set_title(&title);
        })
        .on_new_window(move |to, features| answer(&handle, &from, &to, features))
        .build()
        .ok()
}

#[cfg(test)]
#[path = "pages_test.rs"]
mod tests;
