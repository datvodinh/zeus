#!/bin/sh
# Sets up the broker stack on this computer and starts it: .env, volumes/, OpenBao's seal key, then up and doctor.
# Safe to run again: it only fills what is missing. Its flags are in docs/product/infrastructure/run-a-broker.md;
# --smtp also reads $SMTP_URL.
set -eu
cd "$(dirname "$0")/../.."

mode="" host="" email="" up=1 ask=1 smtp=0 mail_from="" github_app=0 org="" app_name="" github_sign_in=0 github_login=""
while [ $# -gt 0 ]; do
  case "$1" in
    --mode) mode="$2" && shift ;;
    --host) host="$2" && shift ;;
    --email) email="$2" && shift ;;
    --no-up) up=0 ;;
    --yes) ask=0 ;;
    --smtp) smtp=1 ;;
    --mail-from) mail_from="$2" && shift ;;
    --github-app) github_app=1 ;;
    --github-sign-in) github_sign_in=1 ;;
    --github-login) github_login="$2" && shift ;;
    --org) org="$2" && shift ;;
    --app-name) app_name="$2" && shift ;;
    *) echo "configure: unknown flag $1 (--mode local|domain, --host, --email, --no-up, --yes, --smtp, --mail-from, --github-app, --org, --app-name, --github-sign-in, --github-login)" >&2 && exit 2 ;;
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
# ensure KEY: adds an empty KEY line to a .env written before the key existed, so fill can set it.
ensure() { grep -q "^$1=" .env || echo "$1=" >>.env; }

# The registry the releases are pushed to: ghcr.io/<owner>/<repo> of this checkout's GitHub origin.
image_repo() {
  path="$(git config --get remote.origin.url 2>/dev/null | sed -n 's#^.*github\.com[:/]\([^/]*/[^/]*\)$#\1#p')"
  [ -z "$path" ] || echo "ghcr.io/${path%.git}" | tr '[:upper:]' '[:lower:]'
}
# The newest release tagged on the origin (v1.2.0), without asking for a password.
newest_release() {
  GIT_TERMINAL_PROMPT=0 git ls-remote --tags --refs origin 'v*' 2>/dev/null |
    sed -n 's#.*refs/tags/v\([0-9]*\.[0-9]*\.[0-9]*\)$#\1#p' | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1
}

# The IPv4 address a host name points at, or nothing.
resolve4() {
  case "$1" in *[!0-9.]*) ;; *) echo "$1" && return ;; esac
  { getent ahostsv4 "$1" 2>/dev/null | awk '{ print $1; exit }'; } | grep . ||
    { dig +short A "$1" 2>/dev/null | grep -E '^[0-9]+(\.[0-9]+){3}$' | tail -n 1; } | grep . ||
    true
}
# profile NAME on|off: adds NAME to COMPOSE_PROFILES or takes it out.
profile() {
  now="$(get COMPOSE_PROFILES)"
  rest="$(echo ",$now," | sed "s/,$1,/,/g; s/^,//; s/,\$//")"
  if [ "$2" = on ]; then want="${rest:+$rest,}$1"; else want="$rest"; fi
  [ "$want" != "$now" ] || return 0
  tmp="$(mktemp)"
  sed "s|^COMPOSE_PROFILES=.*\$|COMPOSE_PROFILES=$want|" .env >"$tmp" && cat "$tmp" >.env && rm -f "$tmp"
  say "$1 is $2 in COMPOSE_PROFILES"
}

if [ ! -f .env ]; then
  (umask 077 && cp .env.example .env)
  say "wrote .env"
fi
chmod 600 .env

# LiveKit left the stack: a .env written before keeps its keys and profile, which nothing reads now.
if grep -q '^LIVEKIT_\|^COMPOSE_PROFILES=.*livekit' .env; then
  tmp="$(mktemp)"
  sed -e '/^# Live screens on a laptop/d' -e '/^LIVEKIT_/d' \
    -e '/^COMPOSE_PROFILES=/s/livekit,\{0,1\}//' -e '/^COMPOSE_PROFILES=/s/,$//' .env >"$tmp" && cat "$tmp" >.env && rm -f "$tmp"
  say "removed LiveKit from .env"
fi

# How people reach the broker decides the rest; a .env that names a host already answered it.
if [ -z "$(get BROKER_HOST)" ]; then
  [ -n "$host" ] && [ -z "$mode" ] && mode=domain
  if [ -z "$mode" ] && [ $ask = 1 ]; then
    echo "How will people reach this broker?"
    echo "  1) Only this computer, at http://localhost. Phones, other computers and the native apps cannot reach it."
    echo "  2) A domain with HTTPS. The broker gets a certificate from Let's Encrypt by itself: the name must point"
    echo "     at this computer, and ports 80 and 443 must reach it from the internet."
    printf 'Choose [1]: '
    read -r answer
    [ "$answer" != 2 ] || mode=domain
  fi
  case "${mode:-local}" in
    local) host=localhost ;;
    domain)
      if [ -z "$host" ] && [ $ask = 1 ]; then
        printf 'Domain name (e.g. agents.example.com): '
        read -r host
      fi
      [ -n "$host" ] && [ "$host" != localhost ] || die "a domain needs its name: --host agents.example.com"
      if [ -z "$email" ] && [ $ask = 1 ]; then
        printf "Email for Let's Encrypt's expiry notices (optional): "
        read -r email
      fi
      ;;
    *) die "--mode is local or domain" ;;
  esac
  fill BROKER_HOST "$host"
  [ -z "$email" ] || fill ACME_EMAIL "$email"
fi
host="$(get BROKER_HOST)"

http_port="$(get BROKER_HTTP_PORT)" && http_port="${http_port:-8080}"
daemon_port="$(get DAEMON_PORT)" && daemon_port="${daemon_port:-8443}"
metrics_port="$(get METRICS_PORT)" && metrics_port="${metrics_port:-9100}"
https_port="$(get HTTPS_PORT)" && https_port="${https_port:-443}"
if [ "$host" = localhost ]; then
  profiles=""
  ports="BROKER_HTTP_PORT=$http_port DAEMON_PORT=$daemon_port METRICS_PORT=$metrics_port"
else
  profiles=""
  ports="BROKER_HTTP_PORT=$http_port DAEMON_PORT=$daemon_port METRICS_PORT=$metrics_port HTTP_PORT=$(get HTTP_PORT | grep . || echo 80) HTTPS_PORT=$https_port"
fi
[ -n "$(get S3_ENDPOINT)" ] || profiles="${profiles:+$profiles,}seaweedfs"
case ",$(get COMPOSE_PROFILES)," in
  *,metrics,*) ports="$ports PROMETHEUS_PORT=$(get PROMETHEUS_PORT | grep . || echo 9090)" ;;
esac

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

if [ "$host" = localhost ]; then
  fill BROKER_PUBLIC_URL "http://localhost:$http_port"
  fill BROKER_DAEMON_URL "https://localhost:$daemon_port"
  fill COMPOSE_FILE compose.yaml
else
  origin="https://$host" && [ "$https_port" = 443 ] || origin="https://$host:$https_port"
  fill BROKER_PUBLIC_URL "$origin"
  fill BROKER_DAEMON_URL "via+$origin"
  fill COMPOSE_FILE compose.yaml:deploy/compose/https.yaml
fi
fill COMPOSE_PROFILES "$profiles"
# SeaweedFS in the stack is on its network only: workers get the broker's own address for the projects' assets,
# and the broker relays their requests to it.
ensure S3_PUBLIC_ENDPOINT
[ -n "$(get S3_ENDPOINT)" ] || fill S3_PUBLIC_ENDPOINT "$(get BROKER_PUBLIC_URL)"

# The remote desktop needs UDP straight to this computer: on for a domain, off for this computer alone or a tunnel.
ensure REMOTE_DESKTOP
ensure MEDIA_PUBLIC_IP
ensure MEDIA_API_TOKEN
if [ "$host" = localhost ]; then fill REMOTE_DESKTOP off; else fill REMOTE_DESKTOP on; fi
fill MEDIA_API_TOKEN "$(rand 24)"
media=off
if [ "$(get REMOTE_DESKTOP)" = on ]; then
  # The media process looks the name up itself, so a new address needs nothing. A MEDIA_PUBLIC_IP the name still
  # gives was written by an older configure: empty it. One the name does not give was set by hand, and stays.
  named="$(resolve4 "$(get MEDIA_PUBLIC_HOST | grep . || echo "$host")")"
  if [ -n "$named" ] && [ "$(get MEDIA_PUBLIC_IP)" = "$named" ]; then
    tmp="$(mktemp)"
    sed "s|^MEDIA_PUBLIC_IP=.*\$|MEDIA_PUBLIC_IP=|" .env >"$tmp" && cat "$tmp" >.env && rm -f "$tmp"
    say "emptied MEDIA_PUBLIC_IP: the media process follows $host's address"
  fi
  if [ -n "$named" ] || [ -n "$(get MEDIA_PUBLIC_IP)" ]; then
    media=on
  else
    say "$host has no IPv4 address to find: the remote desktop stays off until $host has an IPv4 address, or MEDIA_PUBLIC_IP is set in .env"
  fi
fi
profile media $media

# The images: the newest release, whose signatures are checked before the stack starts; with no release to be
# found, or no registry, they are built from this checkout (deploy/compose/build.yaml).
ensure IMAGE_REPO
ensure BROKER_VERSION
repo="$(image_repo)"
fill IMAGE_REPO "${repo:-local}"
if [ -z "$(get BROKER_VERSION)" ]; then
  version=""
  [ "$(get IMAGE_REPO)" = local ] || version="$(newest_release)"
  if [ -n "$version" ]; then fill BROKER_VERSION "$version"; else fill BROKER_VERSION dev; fi
fi
if [ "$(get BROKER_VERSION)" = dev ]; then
  case ":$(get COMPOSE_FILE):" in
    *:deploy/compose/build.yaml:*) ;;
    *)
      tmp="$(mktemp)"
      sed "s|^COMPOSE_FILE=\(.*\)\$|COMPOSE_FILE=\1:deploy/compose/build.yaml|" .env >"$tmp" && cat "$tmp" >.env && rm -f "$tmp"
      say "no release to run (BROKER_VERSION=dev): the stack builds its images from this checkout (deploy/compose/build.yaml in COMPOSE_FILE)"
      ;;
  esac
fi

fill STACK_UID "$(id -u)"
fill STACK_GID "$(id -g)"
fill POSTGRES_PASSWORD "$(rand 24)"
fill S3_ACCESS_KEY "$(rand 10)"
fill S3_SECRET_KEY "$(rand 24)"

mkdir -p volumes/broker/data volumes/broker/downloads volumes/broker/secrets volumes/postgres volumes/seaweedfs \
  volumes/openbao/data volumes/openbao/audit volumes/openbao/init volumes/openbao/approle volumes/openbao/seal \
  volumes/openbao/backups volumes/prometheus volumes/openbao/approle-backup volumes/backup
chmod 700 volumes/broker/data volumes/broker/secrets volumes/openbao/data volumes/openbao/audit \
  volumes/openbao/init volumes/openbao/approle volumes/openbao/seal volumes/openbao/backups \
  volumes/openbao/approle-backup
if [ ! -s volumes/openbao/seal/unseal.key ]; then
  (umask 077 && openssl rand -out volumes/openbao/seal/unseal.key 32)
  say "wrote OpenBao's seal key to volumes/openbao/seal/unseal.key: keep a copy off this computer"
fi

if [ $up = 0 ]; then
  say "ready: mise run up starts the stack"
  exit 0
fi

deploy/scripts/verify-images.sh || die "the images above are not the signed release: nothing was started. Check IMAGE_REPO and BROKER_VERSION in .env"

# A computer cannot install the daemon until its builds are in the downloads folder, so make them now.
if ! ls volumes/broker/downloads/daemon-* >/dev/null 2>&1; then
  version="$(get BROKER_VERSION)" && [ -n "$version" ] && [ "$version" != dev ] || version=0.0.0-dev
  say "building the daemon for each computer's system (v$version; a few minutes the first time)"
  RELEASE_KEY="${RELEASE_KEY:-$(get RELEASE_KEY)}" VERSION="$version" mise run downloads >/dev/null 2>&1 ||
    say "could not build the daemon downloads; computers cannot pair until: VERSION=$version mise run downloads"
  if [ ! -e volumes/broker/downloads/release.json.sig ]; then
    grep -q '^BROKER_UNSIGNED_DOWNLOADS=' .env || echo 'BROKER_UNSIGNED_DOWNLOADS=' >>.env
    fill BROKER_UNSIGNED_DOWNLOADS 1
    say "the daemon downloads are not signed: installs check them against this broker only (sign them: docs/product/infrastructure/updates.md)"
  fi
fi

say "building and starting the stack (the first build takes a few minutes)"
docker compose up -d --build --wait --remove-orphans

if [ $smtp = 1 ]; then
  url="${SMTP_URL:-}"
  if [ -z "$url" ] && [ $ask = 1 ]; then
    printf 'SMTP URL (smtp://user:password@host:587; not shown): '
    stty -echo 2>/dev/null || true
    read -r url
    stty echo 2>/dev/null || true
    echo
  fi
  [ -n "$url" ] || die "--smtp needs the URL: answer the question, or set SMTP_URL"
  [ -n "$mail_from" ] || mail_from="noreply@$host"
  deploy/scripts/secret.sh "BROKER_SMTP_URL=$url" "BROKER_MAIL_FROM=$mail_from"
fi

if [ $github_app = 1 ]; then
  key=volumes/broker/secrets/github-app.pem
  [ ! -e "$key" ] || die "$key is there already: the broker has a GitHub App (delete the file and the App on GitHub to make another)"
  if [ -z "$app_name" ]; then
    product="$(sed -n 's/^ *"name": *"\([^"]*\)".*/\1/p' product.json | head -n 1)"
    app_name="$(printf '%s %s' "${product:-broker}" "$host" | tr '.' '-' | cut -c 1-34)"
  fi
  echo "Projects keep their work in GitHub repositories, through a GitHub App you own."
  set -- -cmd github-app -github-app-name "$app_name"
  [ -z "$org" ] || set -- "$@" -github-org "$org"
  # The broker prints the link and what happens on stderr, the App's id on stdout; its key goes to its data folder.
  out="$(docker compose exec -T broker broker "$@")" || die "the GitHub App was not set up"
  id="$(printf '%s\n' "$out" | sed -n 's/^id=//p')"
  [ -n "$id" ] && [ -f volumes/broker/data/github-app.pem ] || die "the broker gave no App id or key"
  mv volumes/broker/data/github-app.pem "$key"
  deploy/scripts/secret.sh "BROKER_GITHUB_APP_ID=$id" "BROKER_GITHUB_APP_KEY_FILE=/secrets/github-app.pem"
fi

if [ $github_sign_in = 1 ]; then
  secret=volumes/broker/data/github-sign-in.secret
  set -- -cmd github-sign-in
  [ -z "$github_login" ] || set -- "$@" -github-login "$github_login"
  # The broker prints the link and what happens on stderr, the App's client id on stdout; its secret goes to a file.
  out="$(docker compose exec -T broker broker "$@")" || die "GitHub sign-in was not set up"
  id="$(printf '%s\n' "$out" | sed -n 's/^client_id=//p')"
  [ -n "$id" ] && [ -s "$secret" ] || die "the broker gave no client id or secret"
  deploy/scripts/secret.sh "BROKER_GITHUB_CLIENT_ID=$id" "BROKER_GITHUB_CLIENT_SECRET=$(cat "$secret")"
  rm -f "$secret"
fi

deploy/scripts/doctor.sh || true
if [ "$host" != localhost ]; then
  echo
  echo "On a server, before you leave it:"
  echo "  - Copy volumes/openbao/seal/unseal.key somewhere off this computer."
  echo "  - Move volumes/openbao/init/init.json off this computer (put it back to change the broker's secrets)."
fi
echo
echo "The same list, any time: mise run doctor"
