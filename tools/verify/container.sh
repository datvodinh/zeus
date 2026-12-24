#!/usr/bin/env bash
# Run a command in the image of linux.Dockerfile with this computer's checkout and pinned tools at their own paths.
# container.sh <command...> runs it as you. container.sh --sandbox <command...> runs it as root in a privileged
# container that can write nothing here: it sees the home folder and the checkout read-only.
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
here="$(cd "$(dirname "$0")" && pwd)"
image="app-verify-linux:$(git hash-object "$here/linux.Dockerfile" | cut -c1-12)"
docker image inspect "$image" > /dev/null 2>&1 || docker build -t "$image" - < "$here/linux.Dockerfile"
if [ "${1:-}" = --sandbox ]; then
  shift
  exec docker run --rm --init --privileged --network host -v "$HOME:$HOME:ro" -v "$root:$root:ro" \
    -v app-verify-go:/var/cache/go -w "$root" -e PATH="$PATH" -e GOCACHE=/var/cache/go -e GOFLAGS=-buildvcs=false \
    -e GOMODCACHE="$(go env GOMODCACHE)" -e E2E_SANDBOX=1 "$image" "$@"
fi
exec docker run --rm --init -u "$(id -u):$(id -g)" -v "$HOME:$HOME" -v "$root:$root" -w "$root" -e HOME="$HOME" \
  -e PATH="$PATH" -e RUSTUP_TOOLCHAIN="${RUSTUP_TOOLCHAIN:-}" "$image" "$@"
