#!/bin/sh
# Sets OpenBao up for the broker. Safe to run on every start: each step is skipped once done.
#
#   1. Initializes a new server (the static seal unseals it) and saves the recovery key and root token.
#   2. Mounts Transit (the keys that seal credentials, the machine CA's keys) and KV (the broker's own secrets, secret/broker).
#   3. Writes the broker's policy and AppRole, and the role id and secret id the OpenBao Agent signs in with.
#   4. With BAO_DEV_TOKEN set (the dev stack only), makes that fixed token for a broker run from a shell.
#
# Runs in the openbao image as the stack's `openbao-init` service. BAO_ADDR names the server.
set -eu

INIT_FILE="${BAO_INIT_FILE:-/openbao/init/init.json}"
APPROLE_DIR="${BAO_APPROLE_DIR:-/openbao/approle}"
BACKUP_APPROLE_DIR="${BAO_BACKUP_APPROLE_DIR:-/openbao/approle-backup}"

log() { echo "[openbao-init] $*"; }

# `bao status` exits 0 unsealed, 2 sealed or not initialized, 1 when the server does not answer.
state() {
  rc=0
  bao status >/dev/null 2>&1 || rc=$?
  case "$rc" in
    0) echo unsealed ;;
    2) echo sealed ;;
    *) echo down ;;
  esac
}

wait_for() {
  want="$1"
  i=0
  while :; do
    s="$(state)"
    case "$want" in
      up) [ "$s" != down ] && return 0 ;;
      *) [ "$s" = "$want" ] && return 0 ;;
    esac
    i=$((i + 1))
    if [ "$i" -ge 60 ]; then
      log "gave up waiting for the server to be $want (it is $s)"
      exit 1
    fi
    sleep 1
  done
}

wait_for up

if ! bao operator init -status >/dev/null 2>&1; then
  log "initializing"
  umask 077
  bao operator init -recovery-shares=1 -recovery-threshold=1 -format=json >"$INIT_FILE.new"
  mv "$INIT_FILE.new" "$INIT_FILE"
  log "saved the recovery key and root token to $INIT_FILE: move a copy off this computer"
fi
wait_for unsealed

if [ -z "${BAO_TOKEN:-}" ]; then
  if [ ! -s "$INIT_FILE" ]; then
    # The operator took the root token away after setup, as they should. Nothing here can change without it.
    log "no root token ($INIT_FILE is gone): leaving the setup as it is"
    exit 0
  fi
  BAO_TOKEN="$(sed -n 's/.*"root_token": *"\([^"]*\)".*/\1/p' "$INIT_FILE")"
  export BAO_TOKEN
fi

mounted() { bao "$1" list -format=json | grep -q "\"$2/\""; }

mounted secrets transit || { bao secrets enable transit >/dev/null; log "mounted transit"; }
mounted secrets secret || { bao secrets enable -path=secret -version=2 kv >/dev/null; log "mounted kv at secret/"; }
mounted auth approle || { bao auth enable approle >/dev/null; log "enabled approle"; }

# The broker seals and opens with its workspaces' keys (made on first use) and reads its own secrets. It cannot
# read a key, export one, or change a policy.
bao policy write broker - >/dev/null <<'POLICY'
path "transit/encrypt/broker-*" {
  capabilities = ["create", "update"]
}
path "transit/decrypt/broker-*" {
  capabilities = ["update"]
}
# The machine CA's key of each workspace (ca-<workspace>): the broker makes it, or takes in the one a data folder
# held (sealed for the wrapping key), reads its public half and has OpenBao sign with it. No path here exports a
# key, backs one up or deletes one.
path "transit/keys/ca-*" {
  capabilities = ["create", "read", "update"]
}
path "transit/sign/ca-*" {
  capabilities = ["update"]
}
path "transit/wrapping_key" {
  capabilities = ["read"]
}
# Its own settings: read, and patched once, by the GitHub App the owner makes from the app (the id and the key). A
# patch merges keys; the broker never writes the whole secret.
path "secret/data/broker" {
  capabilities = ["read", "patch"]
}
# Each workspace's connector values (workspaces/<workspace>/connectors/<name>) and GitHub token: written whole,
# read, and deleted with every version when you delete a connection.
path "secret/data/workspaces/*" {
  capabilities = ["create", "read", "update"]
}
path "secret/metadata/workspaces/*" {
  capabilities = ["delete"]
}
POLICY

bao write auth/approle/role/broker token_policies=broker token_ttl=1h token_max_ttl=24h >/dev/null

# The broker's env file is made from this secret, so it has to exist: one harmless line until you add yours.
if ! bao kv get secret/broker >/dev/null 2>&1; then
  bao kv put secret/broker BROKER_SECRETS_FROM=openbao >/dev/null
  log "made secret/broker: add the broker's secrets with 'bao kv patch secret/broker KEY=value'"
fi

if [ ! -s "$APPROLE_DIR/role-id" ] || [ ! -s "$APPROLE_DIR/secret-id" ]; then
  umask 077
  bao read -field=role_id auth/approle/role/broker/role-id >"$APPROLE_DIR/role-id"
  bao write -f -field=secret_id auth/approle/role/broker/secret-id >"$APPROLE_DIR/secret-id"
  log "wrote the broker's AppRole to $APPROLE_DIR"
fi

# The stack's backup job takes a raft snapshot and can do nothing else. Only where its folder is mounted (the stack)
# and ours: Docker makes a missing one as root, and a broker must not stop for want of a backup.
if [ -d "$BACKUP_APPROLE_DIR" ] && [ ! -w "$BACKUP_APPROLE_DIR" ]; then
  log "cannot write $BACKUP_APPROLE_DIR: no AppRole for the backup job (run mise run configure)"
elif [ -d "$BACKUP_APPROLE_DIR" ]; then
  bao policy write backup - >/dev/null <<'POLICY'
path "sys/storage/raft/snapshot" {
  capabilities = ["read"]
}
POLICY
  bao write auth/approle/role/backup token_policies=backup token_ttl=15m token_max_ttl=1h >/dev/null
  if [ ! -s "$BACKUP_APPROLE_DIR/role-id" ] || [ ! -s "$BACKUP_APPROLE_DIR/secret-id" ]; then
    umask 077
    bao read -field=role_id auth/approle/role/backup/role-id >"$BACKUP_APPROLE_DIR/role-id"
    bao write -f -field=secret_id auth/approle/role/backup/secret-id >"$BACKUP_APPROLE_DIR/secret-id"
    log "wrote the backup job's AppRole to $BACKUP_APPROLE_DIR"
  fi
fi

if [ -n "${BAO_DEV_TOKEN:-}" ]; then
  if bao token lookup "$BAO_DEV_TOKEN" >/dev/null 2>&1; then
    bao token renew "$BAO_DEV_TOKEN" >/dev/null
  else
    bao token create -id="$BAO_DEV_TOKEN" -policy=broker -orphan -period=768h >/dev/null
    log "made the dev token"
  fi
fi

log "ready"
