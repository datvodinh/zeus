#!/bin/sh
# Puts the broker's own secrets into OpenBao (secret/broker) and restarts the broker to read them. Fills only keys
# that have no value yet, like configure does with .env. Usage: secret.sh KEY=value [KEY=value ...]
# The root token comes from $BAO_TOKEN, or from volumes/openbao/init/init.json while it is still on this computer.
set -eu
cd "$(dirname "$0")/../.."

say() { echo "configure: $*"; }
die() { echo "configure: $*" >&2 && exit 1; }

[ $# -gt 0 ] || die "secret.sh KEY=value ..."
token="${BAO_TOKEN:-}"
if [ -z "$token" ] && [ -f volumes/openbao/init/init.json ]; then
  token="$(sed -n 's/.*"root_token" *: *"\([^"]*\)".*/\1/p' volumes/openbao/init/init.json | head -n 1)"
fi
[ -n "$token" ] || die "OpenBao's root token is needed: put volumes/openbao/init/init.json back, or set BAO_TOKEN"

bao() { docker compose exec -T -e BAO_TOKEN="$token" openbao bao "$@"; }
changed=0
for pair in "$@"; do
  key="${pair%%=*}" value="${pair#*=}"
  case "$key" in BROKER_[A-Z0-9_]*) ;; *) die "$key is not a broker setting (BROKER_...)" ;; esac
  if [ -n "$(bao kv get -field="$key" secret/broker 2>/dev/null || true)" ]; then
    say "$key is set already; not changed (change it with bao kv patch secret/broker)"
    continue
  fi
  # The value goes on stdin, so a password is not in the process list.
  printf '%s' "$value" | bao kv patch secret/broker "$key=-" >/dev/null
  say "set $key in OpenBao"
  changed=1
done
if [ $changed = 1 ]; then
  docker compose restart openbao-agent broker >/dev/null
  say "restarted the broker to read it"
fi
