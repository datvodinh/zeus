#!/usr/bin/env bash
# The end-to-end tests that need bubblewrap to make a sandbox. Ubuntu refuses that to a program that is not root, and
# the suite then checks the unsandboxed half only, so there they run once more in a container that allows it.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
if bwrap --ro-bind / / --unshare-user --unshare-net true 2> /dev/null; then
  echo "This computer makes sandboxes: the suite has run them."
  exit 0
fi
exec tools/verify/container.sh --sandbox sh -c 'cd e2e/go && go test -count=1 -p 1 -timeout 10m \
  -run "^(TestScriptSandbox|TestASandboxedScriptSeesACheckoutFromThePageOnly|TestAgentNetworkOnlyThroughTheProxy)$" \
  ./desktops ./fleet'
