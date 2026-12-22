#!/usr/bin/env bash
# From an iPhone UI test log on stdin, print the tests that never got the second try the run promises, one
# AppUITests/<Class>/<test> a line. xcodebuild repeats a failed test in place, but not one that hung or whose runner died.
# Prints nothing when a test failed twice, or when more than three are left: that is a break, not a slow simulator.
# With --passed <test>..., succeeds only when each named test passed in the log. Rules: docs/engineering/apple-runner.md.
set -euo pipefail
if [ "${1:-}" = --passed ]; then
  shift
  log="$(cat)"
  if [ $# -eq 0 ]; then echo "no test named" >&2 && exit 2; fi
  for t in "$@"; do
    IFS=/ read -r target class name <<< "$t"
    if ! grep -qF -- "-[$target.$class $name]' passed (" <<< "$log"; then echo "$t did not pass" >&2 && exit 1; fi
  done
  exit 0
fi
awk '
  !match($0, /^.*Test Case .-\[[A-Za-z0-9_]+\.[A-Za-z0-9_]+ [A-Za-z0-9_]+\]. /) { next }
  {
    name = $0; sub(/^.*Test Case .-\[/, "", name); rest = name
    sub(/\].*$/, "", name); sub(/^[^]]*\]. /, "", rest); gsub(/[. ]/, "/", name)
    if (!(name in state)) order[++n] = name
    if (rest ~ /^started/) { state[name] = "open"; if (rest ~ /Iteration 2 of/) second[name] = 1 }
    else if (rest ~ /^(passed|skipped)/) state[name] = "done"
    else if (rest ~ /^(failed|exceeded)/ && state[name] != "done") state[name] = "open"
  }
  END {
    for (i = 1; i <= n; i++) if (state[order[i]] != "done") { if (second[order[i]]) exit; out[++m] = order[i] }
    if (m <= 3) for (i = 1; i <= m; i++) print out[i]
  }'
