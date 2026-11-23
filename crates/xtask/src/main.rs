//! `cargo xtask <apple|wasm|gen>`.

use std::path::{Path, PathBuf};
use std::process::{Command, ExitCode};

fn main() -> ExitCode {
    let task = std::env::args().nth(1).unwrap_or_default();
    let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let ok = match task.as_str() {
        "wasm" => wasm(&root),
        "gen" => run(Command::new("buf")
            .arg("generate")
            .current_dir(root.join("proto"))),
        "apple" => {
            eprintln!(
                "xtask apple: build crates/ffi for ios, ios-sim and macOS arm64, then xcodebuild -create-xcframework (macOS only)"
            );
            cfg!(target_os = "macos") && apple(&root)
        }
        _ => {
            eprintln!("usage: cargo xtask <apple|wasm|gen>");
            false
        }
    };
    if ok {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}

/// Builds crates/wasm for the browser and writes the bindings to packages/client/wasm.
fn wasm(root: &Path) -> bool {
    let built = run(Command::new("cargo")
        .args([
            "build",
            "-p",
            "wasm",
            "--target",
            "wasm32-unknown-unknown",
            "--release",
        ])
        .current_dir(root));
    if !built {
        return false;
    }
    let target = std::env::var("CARGO_TARGET_DIR")
        .map(PathBuf::from)
        .unwrap_or_else(|_| root.join("target"));
    let input = target.join("wasm32-unknown-unknown/release/wasm.wasm");
    let out = root.join("packages/client/wasm");
    run(Command::new("wasm-bindgen")
        .arg(&input)
        .args(["--target", "web", "--out-name", "core", "--out-dir"])
        .arg(&out))
}

fn apple(root: &Path) -> bool {
    for t in [
        "aarch64-apple-ios",
        "aarch64-apple-ios-sim",
        "aarch64-apple-darwin",
    ] {
        if !run(Command::new("cargo")
            .args(["build", "-p", "ffi", "--release", "--target", t])
            .current_dir(root))
        {
            return false;
        }
    }
    true
}

fn run(cmd: &mut Command) -> bool {
    match cmd.status() {
        Ok(s) => s.success(),
        Err(e) => {
            eprintln!("{cmd:?}: {e}");
            false
        }
    }
}
