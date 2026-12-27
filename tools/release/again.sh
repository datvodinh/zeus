#!/bin/sh
# Runs a command that talks to a registry or a store, up to three times: one refused upload must not end a release.
# again.sh <command...>
set -u
for wait in 15 60 stop; do
  "$@" && exit 0
  code=$?
  [ "$wait" = stop ] && exit "$code"
  echo "again: failed ($code), once more in $wait s: $1" >&2
  sleep "${AGAIN_WAIT:-$wait}"
done
