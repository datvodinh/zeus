#!/bin/sh
# docker compose for the production stack, with SeaweedFS in it unless .env names your own S3 endpoint.
#   ./compose.sh up -d      ./compose.sh ps      ./compose.sh logs -f broker      ./compose.sh down
set -eu
cd "$(dirname "$0")"
[ -f .env ] || { echo "no .env here: run ./setup.sh first" >&2; exit 1; }
if [ -z "$(sed -n 's/^S3_ENDPOINT=//p' .env)" ]; then
  COMPOSE_PROFILES="${COMPOSE_PROFILES:+$COMPOSE_PROFILES,}seaweedfs"
  export COMPOSE_PROFILES
fi
exec docker compose "$@"
