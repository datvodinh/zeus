#!/usr/bin/env bash
# Puts the Mac app in Applications without opening it (apps/apple/README.md, Build and test).
# Builds the Release app from this checkout, signed to run on this Mac only, and copies it to
# /Applications/<name>.app (~/Applications when that is not writable). It replaces only this same app, never while
# it is open, and it never starts the installed app.
# Usage: apps/apple/mac-install.sh [--forget]
#   --forget  first clears what the app saved on this Mac (server, session, cache, settings): a Debug build of the same
#             app starts once in the background with E2E_RESET=1 and quits before a window opens. For a Mac whose
#             saved server is a test broker's (picture runs shared the app's bundle ID until 2026-11-30).
set -euo pipefail
export LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8
cd "$(dirname "$0")/../.."
forget=""
[ "${1:-}" = "--forget" ] && forget=1
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
tool() { if command -v mise >/dev/null; then mise exec -- "$@"; else "$@"; fi; }
field() { python3 -c 'import json, sys; print(json.load(open("product.json"))[sys.argv[1]])' "$1"; }
plist() { /usr/libexec/PlistBuddy -c "Print :$2" "$1/Contents/Info.plist" 2>/dev/null || true; }
name="$(field displayName)"
id="$(field bundleIdPrefix)"
dest="/Applications/$name.app"
[ -w /Applications ] || { mkdir -p "$HOME/Applications"; dest="$HOME/Applications/$name.app"; }

# The Rust core (CoreFFI.xcframework) has one Mac slice, arm64, so the app is built for Apple silicon only.
[ "$(uname -m)" = "arm64" ] || { echo "The Mac app builds for Apple silicon only (the core has no x86_64 slice). Nothing changed."; exit 1; }

# Look before building: only this same app is ever replaced, and never while it is open.
if [ -e "$dest" ] && [ "$(plist "$dest" CFBundleIdentifier)" != "$id" ]; then
  echo "$dest is another app ($(plist "$dest" CFBundleIdentifier)). Nothing changed."
  exit 1
fi
if pgrep -f "$dest/Contents/MacOS/" >/dev/null; then
  echo "$name is open. Quit it, then run this again. Nothing changed."
  exit 1
fi

[ -d apps/apple/Shared/CoreFFI.xcframework ] || mise run //apps/apple:core
# The installed app keeps the product's own bundle ID: the suffix is for the pictures' build only.
unset TUIST_MAC_BUNDLE_SUFFIX
(
  cd apps/apple
  tool tuist install
  tool tuist generate --no-open
)
build() {
  (
    cd apps/apple
    # arm64 only: a Release build is universal by default, and its x86_64 half cannot link the core.
    xcodebuild build -workspace App.xcworkspace -scheme AppMac -configuration "$1" -destination "platform=macOS,arch=arm64" \
      ARCHS=arm64 ONLY_ACTIVE_ARCH=YES \
      -derivedDataPath "$work/dd" CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM= PROVISIONING_PROFILE_SPECIFIER= \
      > "$work/build-$1.log" 2>&1
  ) || { grep -E 'error: ' "$work/build-$1.log" | sort -u | head -n 60; tail -n 15 "$work/build-$1.log"; exit 1; }
}

if [ -n "$forget" ]; then
  build Debug
  app="$work/dd/Build/Products/Debug/App.app"
  mark="$work/started"
  touch "$mark"
  # In the background, never activated. The app clears its own storage and quits before it opens a window.
  open -W -g -n -a "$app" --env E2E_RESET=1 &
  waiter=$!
  for _ in $(seq 1 30); do kill -0 "$waiter" 2>/dev/null || break; sleep 1; done
  if kill -0 "$waiter" 2>/dev/null; then
    pkill -f "$app/Contents/MacOS/" || true
    echo "The app did not quit after clearing its storage. Nothing installed."
    exit 1
  fi
  crash="$(find "$HOME/Library/Logs/DiagnosticReports" -name 'App-*' -newer "$mark" 2>/dev/null | head -n 1 || true)"
  if [ -n "$crash" ]; then
    echo "The app crashed while clearing its storage ($crash). Nothing installed."
    exit 1
  fi
  echo "forgot: what $id saved on this Mac (server, session, cache, settings)"
fi

build Release
app="$work/dd/Build/Products/Release/App.app"
codesign --verify --deep --strict "$app"
[ "$(plist "$app" CFBundleIdentifier)" = "$id" ] || { echo "The build's bundle ID is $(plist "$app" CFBundleIdentifier), not $id. Nothing installed."; exit 1; }

# Copy beside the destination first, then swap, so a failed copy leaves the app that was there.
new="$dest.new.$$"
rm -rf "$new"
ditto "$app" "$new"
if [ -e "$dest" ]; then
  old="$dest.old.$$"
  mv "$dest" "$old"
  mv "$new" "$dest"
  rm -rf "$old"
else
  mv "$new" "$dest"
fi
echo "installed: $dest ($(git rev-parse --short HEAD), version $(plist "$dest" CFBundleShortVersionString)). It was not opened."
