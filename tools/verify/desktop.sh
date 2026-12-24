#!/usr/bin/env bash
# The Linux desktop shell: clippy, its tests and one package, which proves that it builds and bundles. It links
# WebKitGTK, so where the computer has no copy of it the three run in a container.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
if [ "${1:-}" != --here ]; then
  pnpm --dir apps/pwa install --frozen-lockfile
  pkg-config --exists webkit2gtk-4.1 2> /dev/null || exec tools/verify/container.sh tools/verify/desktop.sh --here
fi
(cd apps/shared && cargo clippy -p desktop --all-targets -- -D warnings && cargo test -p desktop)
pnpm --dir apps/pwa --filter desktop build --bundles deb
