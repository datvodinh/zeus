#!/usr/bin/env bash
# The Mac app's pictures, from a shell on the Mac that agent-desktop may use (docs/engineering/ci.md, The Mac app's pictures).
# Builds the Mac app, starts Postgres and the e2e/go web stack, runs mac_pictures.py against them, and stops what it
# started. Nothing takes the screen: the app opens in the background and only its own window is captured.
# Usage: e2e/apple/mac-pictures.sh [folder for the pictures]
set -euo pipefail
# Postgres refuses to start in a shell without a UTF-8 locale.
export LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8
cd "$(dirname "$0")/../.."
out="${1:-$PWD/mac-pictures}"
work="$(mktemp -d)"
tool() { if command -v mise >/dev/null; then mise exec -- "$@"; else "$@"; fi; }

# Stops here, with nothing opened, when Accessibility or Screen Recording is missing. It never asks for them.
python3 e2e/apple/mac_pictures.py --check

[ -d apps/apple/Shared/CoreFFI.xcframework ] || mise run //apps/apple:core
# The pictures' build has its own bundle ID, so its container is its own: a run never reads or writes the server,
# session or cache of the app in Applications (apps/apple/mac-install.sh), and that app can stay open during a run.
export TUIST_MAC_BUNDLE_SUFFIX=.e2e
(
  cd apps/apple
  tool tuist install
  tool tuist generate --no-open
  xcodebuild build -workspace App.xcworkspace -scheme AppMac -configuration Debug -destination "platform=macOS" \
    -derivedDataPath "$work/dd" CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM= PROVISIONING_PROFILE_SPECIFIER= \
    > "$work/build.log" 2>&1
) || { grep -E 'error: ' "$work/build.log" | sort -u | head -n 60; tail -n 15 "$work/build.log"; exit 1; }

pg="$(brew --prefix postgresql@17)/bin"
stack=""
stop() {
  [ -n "$stack" ] && curl -s -X POST "$stack/stop" >/dev/null || true
  "$pg/pg_ctl" -D "$work/pg" stop -m fast >/dev/null 2>&1 || true
}
trap stop EXIT
"$pg/initdb" -D "$work/pg" -U app --auth=trust --no-locale -E UTF8 >/dev/null
port=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')
"$pg/pg_ctl" -D "$work/pg" -o "-p $port -k $work" -l "$work/pg.log" -w start >/dev/null
"$pg/psql" -q -h 127.0.0.1 -p "$port" -U app -d postgres -c "ALTER USER app PASSWORD 'app-dev'" -c "CREATE DATABASE app"
export E2E_DATABASE_URL="postgres://app:app-dev@127.0.0.1:$port/app?sslmode=disable"
[ -d ~/.local/livekit/bin ] && PATH="$HOME/.local/livekit/bin:$PATH"

mkdir -p "$work/web" && echo '<!doctype html>' > "$work/web/index.html"
(
  cd e2e/go
  E2E_WEB_STACK="$work/stack-addr" E2E_WEB_DIR="$work/web" \
    nohup $(command -v mise >/dev/null && echo "mise exec --") go test -count=1 -run '^TestWebStack$' -timeout 80m ./webstack \
    > "$work/stack.log" 2>&1 &
)
for _ in $(seq 1 600); do [ -s "$work/stack-addr" ] && break; sleep 1; done
[ -s "$work/stack-addr" ] || { tail -n 50 "$work/stack.log"; exit 1; }
stack="$(cat "$work/stack-addr")"

# caffeinate -i: the Mac does not fall asleep in the middle of the run (it does not wake the display or touch the screen).
E2E_WEB_STACK="$stack" MAC_APP="$work/dd/Build/Products/Debug/App.app" MAC_PICTURES_OUT="$out" \
  caffeinate -i python3 e2e/apple/mac_pictures.py
echo "pictures: $out"
