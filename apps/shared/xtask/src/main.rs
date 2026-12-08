//! `cargo xtask <apple|swift|wasm|gen>`.

use std::fmt::Write as _;
use std::path::{Path, PathBuf};
use std::process::{Command, ExitCode};

fn main() -> ExitCode {
    let task = std::env::args().nth(1).unwrap_or_default();
    let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../..");
    let ok = match task.as_str() {
        "wasm" => wasm(&root),
        "gen" => run(Command::new("buf")
            .arg("generate")
            .current_dir(root.join("proto"))),
        "swift" => swift(&root).is_some(),
        "apple" => {
            if cfg!(target_os = "macos") {
                apple(&root)
            } else {
                eprintln!("xtask apple builds the XCFramework with xcodebuild: macOS only");
                false
            }
        }
        _ => {
            eprintln!("usage: cargo xtask <apple|swift|wasm|gen>");
            false
        }
    };
    if ok {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}

/// Builds the wasm crate for the browser and writes the bindings to apps/pwa/packages/client/wasm.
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
        .current_dir(workspace(root)));
    if !built {
        return false;
    }
    let input = target_dir(root).join("wasm32-unknown-unknown/release/wasm.wasm");
    let out = root.join("apps/pwa/packages/client/wasm");
    run(Command::new("wasm-bindgen")
        .arg(&input)
        .args(["--target", "web", "--out-name", "core", "--out-dir"])
        .arg(&out))
}

fn workspace(root: &Path) -> PathBuf {
    root.join("apps/shared")
}

fn target_dir(root: &Path) -> PathBuf {
    std::env::var("CARGO_TARGET_DIR").map_or_else(|_| workspace(root).join("target"), PathBuf::from)
}

/// Writes the Swift bindings of the ffi crate to apps/apple/Shared/Sources/CoreFFI/gen and returns the folder holding the
/// C header and module map. Runs on any host: the bindings do not depend on the target.
fn swift(root: &Path) -> Option<PathBuf> {
    if !run(Command::new("cargo")
        .args(["build", "-p", "ffi"])
        .current_dir(workspace(root)))
    {
        return None;
    }
    let lib = target_dir(root)
        .join("debug")
        .join(if cfg!(target_os = "macos") {
            "libffi.dylib"
        } else {
            "libffi.so"
        });
    let out = target_dir(root).join("swift-bindings");
    let _ = std::fs::remove_dir_all(&out);
    if !run(Command::new("cargo")
        .args([
            "run",
            "-q",
            "-p",
            "uniffi-bindgen",
            "--",
            "generate",
            "--no-format",
            "--language",
            "swift",
            "--library",
        ])
        .arg(&lib)
        .arg("--out-dir")
        .arg(&out)
        .current_dir(workspace(root)))
    {
        return None;
    }
    let sources = root.join("apps/apple/Shared/Sources/CoreFFI/gen");
    let headers = out.join("headers");
    let mut modulemap = String::from("module CoreFFIC {\n");
    let made = std::fs::create_dir_all(&headers)
        .and_then(|()| std::fs::create_dir_all(&sources))
        .and_then(|()| {
            for name in ["client_core", "ffi"] {
                std::fs::copy(
                    out.join(format!("{name}.swift")),
                    sources.join(format!("{name}.swift")),
                )?;
                std::fs::copy(
                    out.join(format!("{name}FFI.h")),
                    headers.join(format!("{name}FFI.h")),
                )?;
                let _ = writeln!(modulemap, "    header \"{name}FFI.h\"");
            }
            modulemap.push_str("    export *\n}\n");
            std::fs::write(headers.join("module.modulemap"), &modulemap)
        });
    if let Err(e) = made {
        eprintln!("bindings: {e}");
        return None;
    }
    Some(headers)
}

/// Builds the ffi crate for iPhone, the iPhone simulator and the Mac (arm64) and packs them with the bindings' header
/// into apps/apple/Shared/CoreFFI.xcframework.
fn apple(root: &Path) -> bool {
    let Some(headers) = swift(root) else {
        return false;
    };
    let targets = [
        "aarch64-apple-ios",
        "aarch64-apple-ios-sim",
        "aarch64-apple-darwin",
    ];
    let out = root.join("apps/apple/Shared/CoreFFI.xcframework");
    let _ = std::fs::remove_dir_all(&out);
    let mut xc = Command::new("xcodebuild");
    xc.arg("-create-xcframework");
    for t in targets {
        if !run(Command::new("cargo")
            .args(["build", "-p", "ffi", "--release", "--target", t])
            .current_dir(workspace(root)))
        {
            return false;
        }
        xc.arg("-library")
            .arg(target_dir(root).join(t).join("release/libffi.a"))
            .arg("-headers")
            .arg(&headers);
    }
    run(xc.arg("-output").arg(&out))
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
