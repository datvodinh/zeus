#!/usr/bin/env bash
# The stack's backup job (profile backup): a Postgres dump and an OpenBao raft snapshot, each encrypted with age to
# BACKUP_AGE_RECIPIENT and put in the stack's bucket under stack-backups/; the newest BACKUP_KEEP of each kind stay.
# `daily` runs at BACKUP_HOUR:00 server time, `once` runs now, `next` prints the seconds until the next run.
set -euo pipefail

prefix=stack-backups
kinds="postgres openbao"
keep="${BACKUP_KEEP:-14}"
hour="${BACKUP_HOUR:-3}"
recipient="${BACKUP_AGE_RECIPIENT:-}"
status="${BACKUP_STATUS_DIR:-/status}"
approle="${BACKUP_APPROLE_DIR:-/approle}"

log() { echo "backup: $*" >&2; }
die() { log "$*" && exit 2; }

case "$keep" in '' | *[!0-9]* | 0) die "BACKUP_KEEP is a number of backups to keep, 1 or more, not '$keep'" ;; esac
case "$hour" in [0-9] | 1[0-9] | 2[0-3]) ;; *) die "BACKUP_HOUR is an hour from 0 to 23, not '$hour'" ;; esac

# Seconds from now until the next BACKUP_HOUR:00 by this computer's clock; 0 at the hour itself.
next() {
  IFS=: read -r h m s <<<"$(date +%H:%M:%S)"
  echo $(((hour * 3600 - (10#$h * 3600 + 10#$m * 60 + 10#$s) + 86400) % 86400))
}

# s3 KEY [curl args]: one call to the bucket, path style, signed with the stack's keys (kept off the command line).
s3() {
  local key="$1" && shift
  curl -fsS -K "$work/s3.cfg" --aws-sigv4 "aws:amz:${S3_REGION:-us-east-1}:s3" "$@" "$S3_ENDPOINT/$S3_BUCKET/$key"
}
listed() { s3 "?list-type=2&prefix=$prefix/$1-" | grep -o '<Key>[^<]*</Key>' | sed 's/<[^>]*>//g' | sort; }

dump() {
  case "$1" in
    postgres) pg_dump -Fc ;;
    openbao)
      printf '{"role_id":"%s","secret_id":"%s"}' "$(cat "$approle/role-id")" "$(cat "$approle/secret-id")" >"$work/login.json"
      token="$(curl -fsS -X POST -d @"$work/login.json" "$BAO_ADDR/v1/auth/approle/login" |
        sed -n 's/.*"client_token":"\([^"]*\)".*/\1/p')"
      [ -n "$token" ] || return 1
      printf 'X-Vault-Token: %s\n' "$token" >"$work/bao.header"
      curl -fsS -H @"$work/bao.header" "$BAO_ADDR/v1/sys/storage/raft/snapshot"
      ;;
  esac
}

# backup KIND STAMP: writes, uploads and reads back one encrypted file; prunes that kind only once it is verified.
backup() {
  local kind="$1" key
  key="$prefix/$kind-$2.age"
  dump "$kind" | age -r "$recipient" >"$work/$kind.age" || { log "$kind: the dump failed" && return 1; }
  [ "$(head -c 21 "$work/$kind.age")" = "age-encryption.org/v1" ] || { log "$kind: not encrypted" && return 1; }
  s3 "$key" -T "$work/$kind.age" >/dev/null || { log "$kind: the upload of $key failed" && return 1; }
  s3 "$key" -o "$work/$kind.check" || { log "$kind: $key could not be read back" && return 1; }
  cmp -s "$work/$kind.age" "$work/$kind.check" || { log "$kind: $key reads back different bytes" && return 1; }
  log "$kind: wrote $key ($(wc -c <"$work/$kind.age" | tr -d ' ') bytes)"
  local all old drop
  all="$(listed "$kind")" || { log "$kind: could not list the older backups; none removed" && return 1; }
  grep -qxF "$key" <<<"$all" || { log "$kind: $key is not listed; none removed" && return 1; }
  # Names sort by time. The one just written is never among those removed, whatever the others are named.
  old="$(grep -vxF "$key" <<<"$all" || true)"
  drop=$(($(grep -c . <<<"$old" || true) - (keep - 1)))
  [ "$drop" -gt 0 ] && old="$(head -n "$drop" <<<"$old")" || old=""
  for k in $old; do
    s3 "$k" -X DELETE >/dev/null && log "$kind: removed $k" || log "$kind: could not remove $k"
  done
}

once() {
  [[ "$recipient" == age1* ]] || die "BACKUP_AGE_RECIPIENT is not an age public key (age1...): set it in .env"
  work="$(mktemp -d)"
  trap 'rm -rf "$work"' RETURN
  (umask 077 && printf 'user = "%s:%s"\n' "$S3_ACCESS_KEY" "$S3_SECRET_KEY" >"$work/s3.cfg")
  local stamp failed=""
  stamp="$(date -u +%Y%m%dT%H%M%SZ)"
  for kind in $kinds; do backup "$kind" "$stamp" || failed="$failed $kind"; done
  mkdir -p "$status"
  if [ -z "$failed" ]; then
    echo "ok $stamp" >"$status/last"
    touch "$status/last-ok"
    log "done: $stamp"
  else
    echo "failed $stamp:$failed" >"$status/last"
    log "failed:$failed; every backup before it is kept"
    return 1
  fi
}

case "${1:-daily}" in
  next) next ;;
  once) once ;;
  daily)
    [[ "$recipient" == age1* ]] || die "BACKUP_AGE_RECIPIENT is not an age public key (age1...): set it in .env"
    log "daily at $hour:00 ($(date +%Z)), keeping the newest $keep of each, in $S3_BUCKET/$prefix/"
    while :; do
      sleep "$(next)"
      once || true
      sleep 61
    done
    ;;
  *) die "usage: backup.sh daily | once | next" ;;
esac
