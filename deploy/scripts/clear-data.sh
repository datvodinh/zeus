#!/bin/sh
# Stops the stack and moves everything it keeps to volumes/_backups/<time>/, so the next start is a new broker.
# Nothing is deleted: the old folders, seal key included, stay there until you remove them. --yes skips the question.
set -eu
cd "$(dirname "$0")/../.."

if [ "${1:-}" != --yes ]; then
  printf 'This stops the broker stack and starts it over with no data (moved to volumes/_backups/). Type yes: '
  read -r answer
  [ "$answer" = yes ] || { echo "clear-data: nothing changed" && exit 1; }
fi

[ ! -f .env ] || docker compose down
stamp="$(date +%Y%m%d-%H%M%S)"
# Postgres and others own their folders as other users, so the move runs as root in a container.
docker run --rm -v "$PWD/volumes:/v" postgres:18 sh -c \
  "mkdir -p /v/_backups/$stamp && for d in /v/*; do [ \"\$d\" = /v/_backups ] || mv \"\$d\" /v/_backups/$stamp/; done"
echo "clear-data: moved volumes/ to volumes/_backups/$stamp; mise run configure starts a new broker"
