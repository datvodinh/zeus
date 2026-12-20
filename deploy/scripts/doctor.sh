#!/bin/sh
# Checks the broker stack without changing it: tools, .env, volumes/, each service's health and the broker's.
# Exits 1 when anything fails; every line says what to do about it.
set -u
cd "$(dirname "$0")/../.."

failed=0
ok() { echo "  ok    $*"; }
bad() { echo "  FAIL  $*" && failed=1; }
warn() { echo "  WARN  $*"; }
note() { echo "  note  $*"; }
get() { sed -n "s/^$1=//p" .env 2>/dev/null | head -n 1; }
# The IPv4 address a host name points at, or nothing.
resolve4() {
  { getent ahostsv4 "$1" 2>/dev/null | awk '{ print $1; exit }'; } | grep . ||
    { dig +short A "$1" 2>/dev/null | grep -E '^[0-9]+(\.[0-9]+){3}$' | tail -n 1; } | grep . ||
    true
}

echo "doctor: tools"
if docker info >/dev/null 2>&1; then ok "Docker is running"; else bad "Docker is not running"; fi
if docker compose version >/dev/null 2>&1; then ok "$(docker compose version)"; else bad "docker compose is missing"; fi

echo "doctor: settings"
if [ -f .env ]; then
  for key in BROKER_HOST BROKER_PUBLIC_URL BROKER_DAEMON_URL STACK_UID STACK_GID POSTGRES_PASSWORD \
    S3_ACCESS_KEY S3_SECRET_KEY; do
    if [ -n "$(get "$key")" ]; then ok "$key"; else bad "$key is empty in .env: run mise run configure"; fi
  done
  case "$(get BROKER_PUBLIC_URL)" in
    *"$(get BROKER_HOST)"*) ;;
    *) bad "BROKER_PUBLIC_URL does not name BROKER_HOST: clear the derived lines in .env and run mise run configure" ;;
  esac
else
  bad "no .env: run mise run configure"
fi
key=volumes/openbao/seal/unseal.key
if [ "$(wc -c <"$key" 2>/dev/null | tr -d ' ')" = 32 ]; then ok "$key"; else bad "$key is missing: run mise run configure"; fi
# With -bao the broker's keys live only in OpenBao's data, so a lost volume loses every credential and blob.
snaps=volumes/openbao/backups
backups=0
case ",$(get COMPOSE_PROFILES)," in *,backup,*) backups=1 ;; esac
if [ $backups = 1 ]; then
  : # the backup job puts a snapshot in the bucket each day; its section below says how the last one went
elif [ -n "$(find "$snaps" -type f -mtime -7 2>/dev/null | head -n 1)" ]; then
  ok "$snaps has a snapshot from this week"
else
  warn "$snaps has no snapshot from the last 7 days: the broker's keys are only in OpenBao's data. Make one with docker compose exec -e BAO_TOKEN=<root token from init.json> openbao bao operator raft snapshot save /openbao/backups/\$(date +%F).snap and copy it off this computer"
fi

if [ $backups = 1 ]; then
  echo "doctor: backups"
  case "$(get BACKUP_AGE_RECIPIENT)" in
    age1*) ok "BACKUP_AGE_RECIPIENT is an age public key (its private key belongs off this computer)" ;;
    *) bad "BACKUP_AGE_RECIPIENT is not an age public key: make a key pair offline with age-keygen and set the age1... line in .env" ;;
  esac
  if [ -s volumes/openbao/approle-backup/role-id ]; then
    ok "the backup job has its OpenBao AppRole"
  else
    warn "the backup job has no OpenBao AppRole, so no snapshot: put init.json back in volumes/openbao/init, run docker compose up -d openbao-init, then move it away again"
  fi
  last="$(cat volumes/backup/last 2>/dev/null || echo none)"
  if [ -n "$(find volumes/backup/last-ok -mtime -2 2>/dev/null)" ]; then
    ok "a stack backup in the last 2 days (last run: $last)"
  else
    warn "no stack backup in the last 2 days (last run: $last): mise run logs backup, or mise run backup for one now"
  fi
  note "the backups hold no key: keep volumes/openbao/seal/unseal.key and volumes/broker/data (blob.key, ca.pem) apart from them"
fi

echo "doctor: images"
deploy/scripts/verify-images.sh || failed=1

echo "doctor: services"
running="$(docker compose ps --format '{{.Service}} {{.State}} {{.Health}}' 2>/dev/null)"
for svc in $(docker compose config --services 2>/dev/null); do
  [ "$svc" = openbao-init ] && continue
  line="$(echo "$running" | grep "^$svc " || true)"
  case "$line" in
    *" running healthy" | *" running ") ok "$svc" ;;
    "") bad "$svc is not running: mise run up" ;;
    *) bad "$svc is ${line#"$svc" }: mise run logs $svc" ;;
  esac
done
if docker compose exec -T broker broker health >/dev/null 2>&1; then
  ok "the broker answers /v1/health"
else
  bad "the broker does not answer: mise run logs broker"
fi

# A domain: the way people come in, from here. A router that cannot loop back to itself fails this alone.
public="$(get BROKER_PUBLIC_URL)"
case "$public" in
  https://*)
    if curl -fsS --max-time 15 "$public/v1/health" >/dev/null 2>&1; then
      ok "$public answers with a valid certificate"
    else
      warn "$public does not answer from here: check that $(get BROKER_HOST) points at this computer, that ports 80 and 443 reach it, and mise run logs broker for the certificate"
    fi
    ;;
esac

echo "doctor: remote desktop"
case ",$(get COMPOSE_PROFILES)," in
  *,media,*)
    # From this computer to its own public address: a router that cannot loop back fails this alone, as above.
    if probe="$(docker compose exec -T media broker media probe 2>&1)"; then
      echo "$probe" | sed -n 's/^ok /  ok    /p'
    else
      printf '%s\n' "$probe" | grep '^ok \|^FAIL ' | sed 's/^ok /  ok    /; s/^FAIL /  WARN  /' | grep . ||
        warn "the media process did not answer: mise run logs media"
      ports="$(get MEDIA_COMPUTERS_PORT | grep . || echo 4443), $(get MEDIA_WEBRTC_PORT | grep . || echo 4444) and $(get MEDIA_TURN_PORT | grep . || echo 3478)"
      name="$(get MEDIA_PUBLIC_HOST | grep . || get BROKER_HOST)"
      named="$(resolve4 "$name")"
      fixed="$(get MEDIA_PUBLIC_IP)"
      if [ -n "$fixed" ] && [ -n "$named" ] && [ "$fixed" != "$named" ]; then
        warn "MEDIA_PUBLIC_IP fixes the address at $fixed, but $name points at $named: empty it in .env to follow the name, then mise run configure"
      fi
      warn "open UDP $ports to ${fixed:-$named} in the firewall, and check that it is this computer's public address"
    fi
    ;;
  *)
    case "$(get REMOTE_DESKTOP)" in
      on) warn "the remote desktop is on but has no public address: point $(get BROKER_HOST) at this computer, then mise run configure" ;;
      *) note "the remote desktop is off: it needs a domain with UDP straight to this computer, which a tunnel does not carry (REMOTE_DESKTOP in .env)" ;;
    esac
    ;;
esac

# What a first run still needs (downloads, mail, the GitHub App, the owner's steps): the broker knows, so ask it.
if report="$(docker compose exec -T broker broker -cmd firstrun 2>&1)"; then
  echo
  echo "$report" | sed 's/^/  /'
  echo
else
  case "$report" in
    *"flag provided but not defined"*) warn "the broker's image is older than this checkout: mise run up, then doctor again" ;;
    *) warn "the broker could not report the first run: $(echo "$report" | tail -n 1)" ;;
  esac
fi

if [ $failed = 0 ]; then echo "doctor: all good, the apps open $(get BROKER_PUBLIC_URL)"; else echo "doctor: see FAIL above"; fi
exit $failed
