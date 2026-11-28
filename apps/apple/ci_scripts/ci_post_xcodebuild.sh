#!/bin/sh
# Xcode Cloud runs this after every xcodebuild command; only the "UI tests" and "Mac UI tests" workflows do anything
# here.
#
# After build-for-testing: the test step gets the test products and the ci_scripts folder, not the repository. So
# the end-to-end stack goes into the test products as e2e-stack/: the broker, daemon, coordinator and fake agents
# built for this Mac, the e2e/go test binary that serves the stack, the sandbox sidecar's source, and the tested
# commit's Apple-Tests / Apple-Shots trailers (docs/xcode-cloud.md).
#
# After test-without-building: stop the stack and Postgres that ci_pre_xcodebuild.sh started and print the end of the
# stack's log into the build log.
set -eu

case "${CI_WORKFLOW:-}" in "UI tests" | "Mac UI tests") ;; *) exit 0 ;; esac

if [ "${CI_XCODEBUILD_ACTION:-}" = "build-for-testing" ]; then
  repo="${CI_PRIMARY_REPOSITORY_PATH:?run by Xcode Cloud}"
  out="${CI_TEST_PRODUCTS_PATH:?no test products}/e2e-stack"
  rm -rf "$out"
  mkdir -p "$out/bin" "$out/web" "$out/sidecars"
  export MISE_YES=1 MISE_TRUSTED_CONFIG_PATHS="$repo" PATH="$HOME/.local/bin:$PATH"
  cd "$repo"
  for i in 1 2 3; do MISE_HTTP_TIMEOUT=300 mise install go && break; [ $i = 3 ] && exit 1; sleep 20; done
  go() { mise exec go -- go "$@"; }
  (cd services && for c in broker daemon coordinator release; do go build -o "$out/bin/$c" "./cmd/$c"; done)
  (cd e2e/go &&
    go build -o "$out/bin/claude" ./fakes/claude &&
    go build -o "$out/bin/codex" ./fakes/codex &&
    for a in opencode gemini grok; do go build -o "$out/bin/$a" ./fakes/acp; done &&
    go test -c -o "$out/e2e.test" .)
  rsync -a --exclude .venv --exclude __pycache__ sidecars/sandbox "$out/sidecars/"
  echo '<!doctype html>' > "$out/web/index.html"
  msg="$(git log -1 --format=%B 2>/dev/null || true)"
  {
    printf 'only=%s\n' "$(printf '%s\n' "$msg" | sed -n 's/^Apple-Tests:[[:space:]]*//p' | tail -1)"
    printf 'shots=%s\n' "$(printf '%s\n' "$msg" | sed -n 's/^Apple-Shots:[[:space:]]*//p' | tail -1)"
  } > "$out/run.env"
  cat "$out/run.env"
  du -sh "$out"
  exit 0
fi

[ "${CI_XCODEBUILD_ACTION:-}" = "test-without-building" ] || exit 0
set +e
work="${TMPDIR:-/tmp}/e2e"
curl -s -X POST http://127.0.0.1:47800/stop >/dev/null
"$(brew --prefix postgresql@17)/bin/pg_ctl" -D "$work/pg" stop -m fast >/dev/null 2>&1
tail -n 2000 "$work/stack.log" 2>/dev/null
exit 0
