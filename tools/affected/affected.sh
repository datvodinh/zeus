#!/usr/bin/env bash
# Print the CI lanes a change touches, one per line. Usage: affected.sh [base-ref] (default origin/main).
# A change under proto/, design/, contract/, mise.toml or .github/ runs every lane.
set -euo pipefail
base="${1:-origin/main}"
if ! git rev-parse --verify -q "$base" >/dev/null; then base="$(git rev-list --max-parents=0 HEAD | tail -1)"; fi
files="$(git diff --name-only "$base"...HEAD; git diff --name-only; git ls-files --others --exclude-standard)"

all="proto go rust ts python apple desktop e2e"
lanes=""
add() { case " $lanes " in *" $1 "*) ;; *) lanes="$lanes $1" ;; esac; }
while IFS= read -r f; do
  [ -z "$f" ] && continue
  case "$f" in
    proto/*|contract/*|design/*|mise.toml|.github/*) for l in $all; do add "$l"; done ;;
    services/*|deploy/*) add go; add e2e ;;
    crates/*|Cargo.toml|Cargo.lock|.cargo/*) add rust; add apple; add desktop; add ts; add e2e ;;
    packages/*|apps/client/*|tools/*|package.json|pnpm-*|biome.json|.oxlintrc.json|tsconfig.base.json) add ts; add desktop; add e2e ;;
    apps/landing/*) add ts ;;
    apps/desktop/*) add desktop ;;
    apps/apple/*) add apple ;;
    sidecars/*) add python; add e2e ;;
    e2e/*) add e2e ;;
  esac
done <<< "$files"
for l in $lanes; do echo "$l"; done
