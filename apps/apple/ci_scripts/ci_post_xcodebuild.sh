#!/bin/sh
# Xcode Cloud runs this after every xcodebuild command. After the "UI tests" workflow's test step it stops the web
# stack and Postgres that ci_pre_xcodebuild.sh started, and prints the end of the stack's log into the build log.
set -u

[ "${CI_WORKFLOW:-}" = "UI tests" ] || exit 0
if [ "${CI_XCODEBUILD_ACTION:-}" = "build-for-testing" ]; then
  echo "test products: ${CI_TEST_PRODUCTS_PATH:-unset}"
  [ -n "${CI_TEST_PRODUCTS_PATH:-}" ] && mkdir -p "$CI_TEST_PRODUCTS_PATH/e2e-stack" && echo hi > "$CI_TEST_PRODUCTS_PATH/e2e-stack/marker"
  echo hi > "$(dirname "$0")/marker"
  ls -la "$(dirname "$0")" "${CI_TEST_PRODUCTS_PATH:-/nonexistent}"
  exit 0
fi
[ "${CI_XCODEBUILD_ACTION:-}" = "test-without-building" ] || exit 0

work="${TMPDIR:-/tmp}/e2e"
curl -s -X POST http://127.0.0.1:47800/stop >/dev/null || true
"$(brew --prefix postgresql@17)/bin/pg_ctl" -D "$work/pg" stop -m fast >/dev/null 2>&1 || true
tail -n 120 "$work/stack.log" 2>/dev/null || true
exit 0
