#!/bin/sh
# Xcode Cloud runs this before every xcodebuild command. Only the "UI tests" workflow's test step does anything: it
# starts what the end-to-end UI tests talk to on this machine (Postgres, a LiveKit server and the e2e/go web stack on
# 127.0.0.1:47800), then hands over to xcodebuild. The tests read which classes to run, and whether to capture the
# design-review screenshots, from the stack's /config, which takes them from the tested commit's trailers:
#
#   Apple-Tests: AgentSignInTests/testCodex OnboardingShotsTests   (no trailer, or "all": every test)
#   Apple-Shots: yes
#
# apple.yml writes that commit on a throwaway xc/* branch (docs/xcode-cloud.md).
set -eu

echo "Xcode Cloud: workflow '${CI_WORKFLOW:-}', action '${CI_XCODEBUILD_ACTION:-}'"
[ "${CI_WORKFLOW:-}" = "UI tests" ] || exit 0
[ "${CI_XCODEBUILD_ACTION:-}" = "test-without-building" ] || exit 0

env | grep '^CI_' | sort
here="$(cd "$(dirname "$0")" && pwd)"
echo "script dir $here"
ls -la "$here/.." | head -40
ls -la /Volumes/workspace 2>/dev/null | head -20
ls "${CI_TEST_PRODUCTS_PATH:-/nonexistent}" 2>/dev/null | head -20
repo="${CI_PRIMARY_REPOSITORY_PATH:?run by Xcode Cloud}"
work="${TMPDIR:-/tmp}/e2e"
mkdir -p "$work/web"
echo '<!doctype html>' > "$work/web/index.html"

msg="$(git -C "$repo" log -1 --format=%B 2>/dev/null || true)"
only="$(printf '%s\n' "$msg" | sed -n 's/^Apple-Tests:[[:space:]]*//p' | tail -1)"
shots="$(printf '%s\n' "$msg" | sed -n 's/^Apple-Shots:[[:space:]]*//p' | tail -1)"
echo "Tests: ${only:-all}; shots: ${shots:-no}"

export MISE_YES=1
export MISE_TRUSTED_CONFIG_PATHS="$repo"
if ! command -v mise >/dev/null 2>&1; then
  curl -fsSL https://mise.run | MISE_INSTALL_PATH="$HOME/.local/bin/mise" sh
fi
export PATH="$HOME/.local/bin:$PATH"
cd "$repo"
mise install go

brew install postgresql@17 livekit >/dev/null
pg="$(brew --prefix postgresql@17)/bin"
rm -rf "$work/pg"
"$pg/initdb" -D "$work/pg" -U app --auth=trust --no-locale -E UTF8 >/dev/null
"$pg/pg_ctl" -D "$work/pg" -o "-p 54329 -k $work" -l "$work/pg.log" -w start || { cat "$work/pg.log"; exit 1; }
"$pg/psql" -h 127.0.0.1 -p 54329 -U app -d postgres -c "ALTER USER app PASSWORD 'app-dev'" -c "CREATE DATABASE app" >/dev/null

rm -f "$work/stack-addr"
cd "$repo/e2e/go"
E2E_WEB_STACK="$work/stack-addr" E2E_WEB_STACK_ADDR=127.0.0.1:47800 E2E_WEB_DIR="$work/web" \
  E2E_APPLE_ONLY="$only" E2E_APPLE_SHOTS="$shots" PATH="$(brew --prefix)/bin:$PATH" \
  nohup mise exec go -- go test -count=1 -run '^TestWebStack$' -timeout 170m . > "$work/stack.log" 2>&1 &
i=0
while [ ! -s "$work/stack-addr" ]; do
  i=$((i + 1))
  if [ $i -gt 900 ]; then
    tail -n 80 "$work/stack.log"
    exit 1
  fi
  sleep 1
done
echo "Web stack at $(cat "$work/stack-addr")"
