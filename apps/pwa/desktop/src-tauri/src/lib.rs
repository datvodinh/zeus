//! Desktop shell. The frontend is apps/pwa/app; commands call into client-core.

#[tauri::command]
fn core_version() -> String {
    client_core::version().to_owned()
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![core_version])
        .run(tauri::generate_context!())
        .expect("error while running the desktop shell");
}
