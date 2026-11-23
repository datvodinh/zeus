//! `cargo xtask <apple|wasm|gen>`. Scaffold only: each task names what it will do.

use std::process::ExitCode;

fn main() -> ExitCode {
    let task = std::env::args().nth(1).unwrap_or_default();
    let plan = match task.as_str() {
        "apple" => {
            "build crates/ffi for ios, ios-sim and macOS arm64, then xcodebuild -create-xcframework"
        }
        "wasm" => {
            "build crates/wasm for wasm32, run wasm-bindgen + wasm-opt into packages/client/wasm"
        }
        "gen" => "run buf generate from proto/ (same as `mise run //proto:gen`)",
        _ => {
            eprintln!("usage: cargo xtask <apple|wasm|gen>");
            return ExitCode::FAILURE;
        }
    };
    println!("xtask {task}: not implemented yet ({plan})");
    ExitCode::SUCCESS
}
