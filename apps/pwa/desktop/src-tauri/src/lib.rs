//! Desktop shell for Windows and Linux. The window opens the broker the person chose and runs the web build that
//! broker serves, on its own origin; only the local Server page, which chooses it, can call these commands.

mod broker;
#[cfg(test)]
#[path = "csp_test.rs"]
mod csp_test;

use std::path::PathBuf;
use std::sync::Mutex;

use serde::Serialize;
use tauri::menu::{Menu, MenuItem, Submenu};
use tauri::{AppHandle, Manager, Url};

/// The local Server page's own address, kept to come back to from a broker.
struct ServerPage(Mutex<Option<Url>>);

#[derive(Serialize)]
struct Started {
    url: String,
    error: String,
}

fn config_dir(app: &AppHandle) -> Result<PathBuf, String> {
    app.path().app_config_dir().map_err(|e| e.to_string())
}

fn open(app: &AppHandle, url: &str) -> Result<(), String> {
    let w = app
        .get_webview_window("main")
        .ok_or("The window is gone.")?;
    let u = Url::parse(url).map_err(|e| e.to_string())?;
    w.navigate(u).map_err(|e| e.to_string())
}

/// The broker checks block on the network, so they run off the window's thread.
async fn blocking<T: Send + 'static>(f: impl FnOnce() -> T + Send + 'static) -> Result<T, String> {
    tauri::async_runtime::spawn_blocking(f)
        .await
        .map_err(|e| e.to_string())
}

/// The Server page asks on load: the stored broker opens if it answers; otherwise the page stays, with why.
#[tauri::command]
async fn start(app: AppHandle) -> Result<Started, String> {
    let dir = config_dir(&app)?;
    match blocking(move || broker::start(&dir, broker::check)).await? {
        Ok(None) => Ok(Started {
            url: String::new(),
            error: String::new(),
        }),
        Ok(Some(url)) => {
            open(&app, &url)?;
            Ok(Started {
                url,
                error: String::new(),
            })
        }
        Err((url, error)) => Ok(Started { url, error }),
    }
}

/// Continue: `GET /v1/health` on the address, then it is stored in broker.json and opened.
#[tauri::command]
async fn use_broker(app: AppHandle, url: String) -> Result<(), String> {
    let dir = config_dir(&app)?;
    let kept = blocking(move || broker::choose(&dir, &url, broker::check)).await??;
    open(&app, &kept)
}

fn use_another_broker(app: &AppHandle) {
    if let Ok(dir) = config_dir(app) {
        let _ = broker::forget(&dir);
    }
    let page = app
        .state::<ServerPage>()
        .0
        .lock()
        .ok()
        .and_then(|p| p.clone());
    if let (Some(w), Some(page)) = (app.get_webview_window("main"), page) {
        let _ = w.navigate(page);
    }
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .manage(ServerPage(Mutex::new(None)))
        .setup(|app| {
            if let Some(w) = app.get_webview_window("main") {
                *app.state::<ServerPage>()
                    .0
                    .lock()
                    .map_err(|e| e.to_string())? = w.url().ok();
            }
            let item = MenuItem::with_id(
                app,
                "use-another-broker",
                "Use Another Broker",
                true,
                None::<&str>,
            )?;
            let menu = Menu::default(app.handle())?;
            menu.append(&Submenu::with_items(app, "Broker", true, &[&item])?)?;
            app.set_menu(menu)?;
            app.on_menu_event(|app, e| {
                if e.id() == "use-another-broker" {
                    use_another_broker(app);
                }
            });
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![start, use_broker])
        .run(tauri::generate_context!())
        .expect("error while running the desktop shell");
}
