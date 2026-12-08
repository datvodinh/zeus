#!/bin/sh
# Sets up the broker stack on this computer and starts it: .env, volumes/, OpenBao's seal key, then up and doctor.
# Safe to run again: it only fills what is missing. Flags: --host <name>, --no-up, --yes (no questions).
set -eu
cd "$(dirname "$0")/../.."

host="" up=1 ask=1
while [ $# -gt 0 ]; do
  case "$1" in
    --host) host="$2" && shift ;;
    --no-up) up=0 ;;
    --yes) ask=0 ;;
    *) echo "configure: unknown flag $1 (--host <name>, --no-up, --yes)" >&2 && exit 2 ;;
  esac
  shift
done
[ -t 0 ] || ask=0

say() { echo "configure: $*"; }
die() { echo "configure: $*" >&2 && exit 1; }

command -v docker >/dev/null || die "Docker is missing: install Docker Engine or Docker Desktop"
docker compose version >/dev/null 2>&1 || die "docker compose is missing: install the Compose plugin (2.24 or newer)"
docker info >/dev/null 2>&1 || die "Docker is not running"
command -v openssl >/dev/null || die "openssl is missing"

get() { sed -n "s/^$1=//p" .env | head -n 1; }
# fill KEY VALUE: sets KEY when its line in .env has no value.
fill() {
  if grep -q "^$1=\$" .env; then
    tmp="$(mktemp)"
    sed "s|^$1=\$|$1=$2|" .env >"$tmp" && cat "$tmp" >.env && rm -f "$tmp"
    say "set $1"
  fi
}
rand() { openssl rand -hex "$1"; }

if [ ! -f .env ]; then
  (umask 077 && cp .env.example .env)
  say "wrote .env"
fi
chmod 600 .env

if [ -z "$(get BROKER_HOST)" ]; then
  if [ -z "$host" ] && [ $ask = 1 ]; then
    printf 'Host name people open (localhost on a laptop, agents.example.com on a server) [localhost]: '
    read -r host
  fi
  fill BROKER_HOST "${host:-localhost}"
fi
host="$(get BROKER_HOST)"

http_port="$(get BROKER_HTTP_PORT)" && http_port="${http_port:-8080}"
daemon_port="$(get DAEMON_PORT)" && daemon_port="${daemon_port:-8443}"
case "$host" in
  localhost | 127.0.0.1) profiles=livekit ports="BROKER_HTTP_PORT=$http_port DAEMON_PORT=$daemon_port livekit=7880" ;;
  *) profiles=edge ports="BROKER_HTTP_PORT=$http_port DAEMON_PORT=$daemon_port HTTP_PORT=$(get HTTP_PORT | grep . || echo 80) HTTPS_PORT=$(get HTTPS_PORT | grep . || echo 443)" ;;
esac
[ -n "$(get S3_ENDPOINT)" ] || profiles="$profiles,seaweedfs"

# A port another program holds stops the stack half way, so find it now. Ports this stack publishes are fine.
if [ $up = 1 ]; then
  ours="$(docker compose ps --format json 2>/dev/null | tr -d ' ' || true)"
  for p in $ports; do
    port="${p#*=}"
    case "$ours" in *"\"PublishedPort\":$port,"* | *"\"PublishedPort\":$port}"*) continue ;; esac
    if nc -z 127.0.0.1 "$port" 2>/dev/null; then
      die "port $port ($p) is in use on this computer: set another in .env (uncomment ${p%=*}), then run configure again"
    fi
  done
fi

if [ "$profiles" = "${profiles#edge}" ]; then
  fill BROKER_PUBLIC_URL "http://localhost:$http_port"
  fill BROKER_DAEMON_URL "https://localhost:$daemon_port"
  fill LIVEKIT_URL ws://localhost:7880
  fill LIVEKIT_API_KEY devkey
  fill LIVEKIT_API_SECRET secret
else
  fill BROKER_PUBLIC_URL "https://$host"
  fill BROKER_DAEMON_URL "via+https://$host"
fi
fill COMPOSE_PROFILES "$profiles"

fill STACK_UID "$(id -u)"
fill STACK_GID "$(id -g)"
fill POSTGRES_PASSWORD "$(rand 24)"
fill S3_ACCESS_KEY "$(rand 10)"
fill S3_SECRET_KEY "$(rand 24)"

mkdir -p volumes/broker/data volumes/broker/downloads volumes/broker/secrets volumes/postgres volumes/seaweedfs \
  volumes/openbao/data volumes/openbao/audit volumes/openbao/init volumes/openbao/approle volumes/openbao/seal \
  volumes/caddy/data volumes/caddy/config
chmod 700 volumes/broker/data volumes/broker/secrets volumes/openbao/data volumes/openbao/audit \
  volumes/openbao/init volumes/openbao/approle volumes/openbao/seal
if [ ! -s volumes/openbao/seal/unseal.key ]; then
  (umask 077 && openssl rand -out volumes/openbao/seal/unseal.key 32)
  say "wrote OpenBao's seal key to volumes/openbao/seal/unseal.key: keep a copy off this computer"
fi

if [ $up = 0 ]; then
  say "ready: mise run up starts the stack"
  exit 0
fi

say "building and starting the stack (the first build takes a few minutes)"
docker compose up -d --build --wait
deploy/scripts/doctor.sh

link="$(docker compose logs broker 2>/dev/null | sed -n 's/.*no owner yet.*url="*\([^" ]*\).*/\1/p' | tail -n 1)"
if [ -n "$link" ]; then
  say "claim the workspace: open $link"
else
  say "the broker is up at $(get BROKER_PUBLIC_URL)"
fi
