#!/usr/bin/env bash
# Run a Go module's packages that have integration tests; `go test ./...` already runs every other one.
# Usage, in the module's folder: integration.sh [--list]. Each test has a database of its own (shared/db/dbtest),
# so packages run side by side.
set -euo pipefail
packages="$(grep -rlE --include='*_test.go' '^//go:build .*\bintegration\b' . | sed -E 's|/[^/]*$||' | sort -u || true)"
if [ -z "$packages" ]; then echo "no integration tests under $PWD" >&2 && exit 1; fi
if [ "${1:-}" = --list ]; then echo "$packages" && exit 0; fi
# The Postgres of e2e/compose.yaml, unless one already answers on its port (as in e2e/go/stack).
root="$(git rev-parse --show-toplevel)"
if [ -z "${E2E_DATABASE_URL:-}" ] && ! (exec 3<> /dev/tcp/127.0.0.1/54329) 2> /dev/null; then
  docker compose -f "$root/e2e/compose.yaml" up -d --wait postgres
fi
# shellcheck disable=SC2086 # one word a package
exec go test -count=1 -tags integration $packages
