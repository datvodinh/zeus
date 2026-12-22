#!/usr/bin/env bash
# Print the key of the tools a runner installs: a hash of the [tools] and [settings] tables of every mise.toml.
# The runners' tool cache is saved under it (.github/actions/tools), so a task's edit keeps the cache and a tool's
# change does not: docs/engineering/ci.md, Where a job runs.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
git ls-files -- mise.toml '*/mise.toml' | while IFS= read -r f; do
  awk -v f="$f" '
    { sub(/\r$/, "") }
    /^\[/ { on = ($0 ~ /^\[(tools|settings)(\]|\.)/) }
    on && !/^[[:space:]]*(#.*)?$/ { print f ": " $0 }
  ' "$f"
done | git hash-object --stdin
