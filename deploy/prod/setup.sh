#!/bin/sh
# Prepares the production stack on this computer. Safe to run again: it only adds what is missing.
#
#   - .env from .env.example, with the stack's user, a Postgres password and S3 keys for the bundled SeaweedFS
#   - the folders under volumes/, owned by you
#   - OpenBao's seal key (BAO_SEAL_DIR/unseal.key, 32 random bytes)
#
# Then set BROKER_HOST in .env and run ./compose.sh up -d.
set -eu
cd "$(dirname "$0")"

rand() { openssl rand -hex "$1"; }

# set KEY VALUE: fills KEY in .env when it is there with no value.
fill() {
  if grep -q "^$1=\$" .env; then
    tmp="$(mktemp)"
    sed "s|^$1=\$|$1=$2|" .env >"$tmp"
    cat "$tmp" >.env
    rm -f "$tmp"
    echo "setup: set $1"
  fi
}

if [ ! -f .env ]; then
  umask 077
  cp .env.example .env
  echo "setup: wrote .env"
fi
chmod 600 .env

fill STACK_UID "$(id -u)"
fill STACK_GID "$(id -g)"
fill POSTGRES_PASSWORD "$(rand 24)"
fill S3_ACCESS_KEY "$(rand 10)"
fill S3_SECRET_KEY "$(rand 24)"
fill BAO_SEAL_DIR "$(pwd)/volumes/openbao/seal"

mkdir -p volumes/broker/data volumes/broker/downloads volumes/broker/secrets volumes/postgres \
  volumes/openbao/data volumes/openbao/audit volumes/openbao/init volumes/openbao/approle volumes/seaweedfs \
  volumes/caddy/data volumes/caddy/config
chmod 700 volumes/broker/data volumes/broker/secrets volumes/openbao/data volumes/openbao/audit volumes/openbao/init \
  volumes/openbao/approle

seal_dir="$(sed -n 's/^BAO_SEAL_DIR=//p' .env)"
mkdir -p "$seal_dir"
chmod 700 "$seal_dir"
if [ ! -s "$seal_dir/unseal.key" ]; then
  (umask 077 && openssl rand -out "$seal_dir/unseal.key" 32)
  echo "setup: wrote OpenBao's seal key to $seal_dir/unseal.key: keep a copy off this computer"
fi

if grep -q '^BROKER_HOST=$' .env; then
  echo "setup: now set BROKER_HOST in $(pwd)/.env, then run ./compose.sh up -d"
fi
