#!/usr/bin/env bash
# Print the CI lanes a change touches, one per line. Usage: affected.sh [base-ref] (default origin/main).
# A page (*.md) touches none, and a workflow only the lanes it runs: docs/engineering/ci.md, Lanes.
set -euo pipefail
base="${1:-origin/main}"
if ! git rev-parse --verify -q "$base" >/dev/null; then base="$(git rev-list --max-parents=0 HEAD | tail -1)"; fi
files="$(git diff --name-only "$base"...HEAD; git diff --name-only; git ls-files --others --exclude-standard)"

all="proto go rust ts python apple desktop e2e"
linux="proto go rust ts python desktop e2e"
lanes=""
add() { for l in "$@"; do case " $lanes " in *" $l "*) ;; *) lanes="$lanes $l" ;; esac; done; }
while IFS= read -r f; do
  [ -z "$f" ] && continue
  case "$f" in
    *.md) ;;
    design/boards/*) ;;
    proto/*|design/*|mise.toml) add $all ;;
    .github/actions/*|tools/affected/tools-key.sh) add $all ;;
    .github/workflows/ci.yml) add $linux ;;
    .github/workflows/apple.yml) add apple ;;
    .github/workflows/desktop.yml) add desktop ;;
    .github/*) ;;
    shared/*|project/*|broker/*|worker/daemon/*) add go e2e ;;
    deploy/*|compose.yaml|.env.example) add go e2e ts ;;
    apps/shared/wasm/*) add rust ts e2e ;;
    apps/shared/ffi/*|apps/shared/uniffi-bindgen/*) add rust apple ;;
    apps/shared/*/*) add rust apple ts e2e ;;
    apps/shared/*) add rust apple desktop ts e2e ;;
    apps/pwa/desktop/*) add desktop ;;
    apps/pwa/*/*) add ts e2e ;;
    apps/pwa/*) add ts desktop e2e ;;
    apps/landing/*) add ts ;;
    apps/apple/*) add apple ;;
    worker/sandbox/*) add python e2e ;;
    e2e/apple/*) add apple ;;
    e2e/go/webstack/*) add e2e apple ;;
    e2e/*) add e2e ;;
    tools/lint/*) add ts go rust ;;
    tools/gen-*|tools/package.json|tools/pnpm-lock.yaml) add ts proto ;;
    tools/affected/apple-tests.sh|tools/affected/apple-again.sh) add ts apple ;;
    tools/affected/integration.sh) add ts go ;;
    tools/*) add ts ;;
  esac
done <<< "$files"
for l in $lanes; do echo "$l"; done
