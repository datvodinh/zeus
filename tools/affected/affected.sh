#!/usr/bin/env bash
# Print the lanes a change touches, one per line (docs/engineering/ci.md, Lanes). Usage: affected.sh [base-ref]
# (default origin/main), or affected.sh --files, which reads paths and prints "<lane> <path>" for each lane of each.
set -euo pipefail
here="proto go rust ts python desktop e2e-go e2e-web"
all="$here apple"

# Sets $row to the lanes of one path. The first row that matches decides.
lanes_of() {
  row=""
  case "$1" in
    docs/engineering/formal/*.md) ;;
    docs/engineering/formal/*|tools/formal/*) row="formal" ;;
    *.md) ;;
    proto/*|mise.toml) row="$all" ;;
    # What the generators write from it has rows of its own below.
    design/*) row="proto ts apple" ;;
    .github/actions/*|tools/affected/tools-key.sh) row="ts apple" ;;
    .github/workflows/apple.yml) row="apple" ;;
    .github/workflows/native.yml) row="keeper windows" ;;
    .github/*) ;;
    worker/daemon/keeper/*|worker/daemon/agents/*|worker/daemon/checkpoint/*|worker/daemon/workplace/*|worker/daemon/desktops/*|worker/daemon/doors/*|worker/daemon/runenv/*|worker/daemon/harness/procgroup/*|worker/daemon/editor/*|worker/daemon/settings/*|worker/daemon/update/*|shared/common/toolsock/*)
      row="go e2e-go e2e-web keeper" ;;
    shared/*|project/*|broker/*|worker/daemon/*) row="go e2e-go e2e-web" ;;
    deploy/*|compose.yaml|.env.example) row="go ts e2e-go e2e-web" ;;
    apps/shared/wasm/*) row="proto rust ts e2e-web" ;;
    apps/shared/ffi/*|apps/shared/uniffi-bindgen/*) row="proto rust apple" ;;
    apps/shared/*/*) row="proto rust apple ts e2e-web" ;;
    apps/shared/*) row="proto rust apple desktop windows ts e2e-web" ;;
    apps/pwa/desktop/*) row="desktop windows" ;;
    apps/pwa/*.css) row="ts" ;;
    apps/pwa/*/*) row="ts e2e-web" ;;
    apps/pwa/*) row="ts desktop windows e2e-web" ;;
    apps/landing/*) row="ts" ;;
    apps/apple/*|e2e/apple/*) row="apple" ;;
    worker/sandbox/*) row="python e2e-go e2e-web" ;;
    e2e/go/webstack/*) row="e2e-go e2e-web apple" ;;
    e2e/go/*_test.go) row="e2e-go" ;;
    e2e/*) row="e2e-go e2e-web" ;;
    tools/lint/*) row="ts go rust" ;;
    tools/gen-*|tools/package.json|tools/pnpm-lock.yaml) row="ts proto" ;;
    tools/affected/apple-tests.sh|tools/affected/apple-again.sh) row="ts apple" ;;
    tools/verify/group.mjs|tools/verify/database.sh) row="ts go e2e-go e2e-web" ;;
    tools/verify/linux.Dockerfile|tools/verify/container.sh) row="ts desktop e2e-go" ;;
    tools/verify/desktop.sh) row="ts desktop" ;;
    tools/verify/sandbox.sh) row="ts e2e-go" ;;
    tools/*) row="ts" ;;
  esac
  # No unit test is a part of the programs that the end-to-end suites run.
  case "$1" in e2e/*) ;; *_test.go) row="${row/ e2e-go e2e-web/}" ;; esac
}

if [ "${1:-}" = --files ]; then
  while IFS= read -r f; do
    lanes_of "$f"
    for l in $row; do printf '%s %s\n' "$l" "$f"; done
  done
  exit 0
fi

base="${1:-origin/main}"
if ! git rev-parse --verify -q "$base" >/dev/null; then base="$(git rev-list --max-parents=0 HEAD | tail -1)"; fi
files="$(git diff --name-only "$base"...HEAD; git diff --name-only; git ls-files --others --exclude-standard)"
lanes=""
while IFS= read -r f; do
  [ -z "$f" ] && continue
  lanes_of "$f"
  for l in $row; do case " $lanes " in *" $l "*) ;; *) lanes="$lanes $l" ;; esac; done
done <<< "$files"
for l in $lanes; do echo "$l"; done
