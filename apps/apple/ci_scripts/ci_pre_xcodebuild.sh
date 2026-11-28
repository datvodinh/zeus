#!/bin/sh
# Xcode Cloud runs this before every xcodebuild command. Only the test step of the "UI tests" workflow (iPhone) and
# the "Mac UI tests" workflow does anything: it
# starts what the end-to-end UI tests talk to on this machine (Postgres, a LiveKit server and the e2e/go web stack on
# 127.0.0.1:47800) from the e2e-stack/ folder ci_post_xcodebuild.sh put into the test products. The tests read which
# classes to run, and whether to capture the design-review screenshots, from the stack's /config, which takes them
# from the tested commit's trailers:
#
#   Apple-Tests: AgentSignInTests/testCodex OnboardingShotsTests   (no trailer, or "all": every test)
#   Apple-Shots: yes
#
# apple.yml writes that commit on a throwaway xc/* branch (docs/xcode-cloud.md).
set -eu

echo "Xcode Cloud: workflow '${CI_WORKFLOW:-}', action '${CI_XCODEBUILD_ACTION:-}'"
case "${CI_WORKFLOW:-}" in "UI tests" | "Mac UI tests") ;; *) exit 0 ;; esac
[ "${CI_XCODEBUILD_ACTION:-}" = "test-without-building" ] || exit 0

stack="${CI_TEST_PRODUCTS_PATH:?no test products}/e2e-stack"
[ -x "$stack/e2e.test" ] || { echo "no e2e stack in the test products"; exit 1; }
work="${TMPDIR:-/tmp}/e2e"
mkdir -p "$work"
only="$(sed -n 's/^only=//p' "$stack/run.env")"
shots="$(sed -n 's/^shots=//p' "$stack/run.env")"
echo "Tests: ${only:-all}; shots: ${shots:-no}"

export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_INSTALL_CLEANUP=1
brew install postgresql@17 livekit uv >/dev/null
brew_bin="$(brew --prefix)/bin"
# The sandbox sidecar's first `uv run` downloads Python and its packages; do it now, not inside a test's wait.
"$brew_bin/uv" sync --quiet --project "$stack/sidecars/sandbox" || echo "sidecar sync failed"
pg="$(brew --prefix postgresql@17)/bin"
rm -rf "$work/pg"
"$pg/initdb" -D "$work/pg" -U app --auth=trust --no-locale -E UTF8 >/dev/null
"$pg/pg_ctl" -D "$work/pg" -o "-p 54329 -k $work" -l "$work/pg.log" -w start || { cat "$work/pg.log"; exit 1; }
"$pg/psql" -h 127.0.0.1 -p 54329 -U app -d postgres -c "ALTER USER app PASSWORD 'app-dev'" -c "CREATE DATABASE app" >/dev/null

rm -f "$work/stack-addr"
cd "$work"
E2E_ROOT="$stack" E2E_BIN_DIR="$stack/bin" E2E_WEB_DIR="$stack/web" E2E_WEB_STACK="$work/stack-addr" \
  E2E_WEB_STACK_ADDR=127.0.0.1:47800 E2E_APPLE_ONLY="$only" E2E_APPLE_SHOTS="$shots" E2E_LOGS=1 PATH="$stack/bin:$brew_bin:$PATH" \
  nohup "$stack/e2e.test" -test.run '^TestWebStack$' -test.v -test.count 1 -test.timeout 170m > "$work/stack.log" 2>&1 &
i=0
while [ ! -s "$work/stack-addr" ]; do
  i=$((i + 1))
  if [ $i -gt 300 ]; then
    tail -n 80 "$work/stack.log"
    exit 1
  fi
  sleep 1
done
echo "Web stack at $(cat "$work/stack-addr")"
