#!/usr/bin/env bash
# Starts the tests' Postgres (e2e/compose.yaml) unless E2E_DATABASE_URL names another or it is up already.
# With --sweep it drops what tests that were killed left there, because that database is kept in memory.
set -euo pipefail
[ -z "${E2E_DATABASE_URL:-}" ] || exit 0
compose=(docker compose -f "$(dirname "$0")/../../e2e/compose.yaml")
up() { (exec 3<> /dev/tcp/127.0.0.1/54330) 2> /dev/null; }
# No `up` for one that runs: another worktree's compose.yaml may differ, and Docker would replace it under its tests.
if ! up; then
  (flock 9 && { up || "${compose[@]}" up -d --wait database; }) 9> "${TMPDIR:-/tmp}/e2e-database.lock"
fi
[ "${1:-}" = --sweep ] || exit 0
"${compose[@]}" exec -T database psql -qAt -U app -d app << 'SQL'
SELECT format('DROP DATABASE IF EXISTS %I WITH (FORCE)', datname) FROM pg_database
WHERE datname ~ '^(t|e2e)_' AND (pg_stat_file('base/' || oid || '/PG_VERSION')).modification < now() - interval '2 hours'
\gexec
SQL
