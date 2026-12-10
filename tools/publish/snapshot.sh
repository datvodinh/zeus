#!/usr/bin/env bash
# Build the public snapshot: the tree of a commit as ONE new commit in a new folder, with nothing from this
# repository's history. It never pushes and never talks to GitHub (docs/engineering/public-release.md).
#
#   PUBLIC_AUTHOR_NAME="Your Name" PUBLIC_AUTHOR_EMAIL="ID+login@users.noreply.github.com" \
#     tools/publish/snapshot.sh <new-folder> [commit]
set -euo pipefail
out="${1:?usage: snapshot.sh <new-folder> [commit]}"
ref="${2:-HEAD}"
: "${PUBLIC_AUTHOR_NAME:?set PUBLIC_AUTHOR_NAME}"
: "${PUBLIC_AUTHOR_EMAIL:?set PUBLIC_AUTHOR_EMAIL (use your GitHub noreply address)}"
case "$PUBLIC_AUTHOR_EMAIL" in
  *@users.noreply.github.com) ;;
  *) echo "PUBLIC_AUTHOR_EMAIL must be a GitHub noreply address, so no personal address is published" >&2; exit 1 ;;
esac
root="$(git rev-parse --show-toplevel)"
[ ! -e "$out" ] || { echo "$out already exists" >&2; exit 1; }
mkdir -p "$out"
out="$(cd "$out" && pwd)"
git -C "$root" archive "$ref" | tar -x -C "$out"
cd "$out"

# 1. Owner-only values leave the tree. Builds for a real broker set TUIST_BROKER_HOSTS.
sed -i.bak -E 's#(Environment\.brokerHosts\.getString\(default: ")[^"]*("\))#\1\2#' apps/apple/Project.swift
# The contract records who decided what; the public copy says "the owner".
for f in docs/product/interaction-contract.md; do
  perl -pi.bak -e "s/\\bDat's\\b/the owner's/g; s/\\bDat\\b/the owner/g" "$f"
done
find . -name '*.bak' -delete

# 2. Refuse to go on if anything personal is left. Patterns are generic on purpose: this file is public too.
fail=0
check() { # check <label> <extended regex> [extended regex of matches that are fine]
  hits="$(grep -rIoHnE --exclude-dir=node_modules --exclude=snapshot.sh --exclude=pnpm-lock.yaml -e "$2" . \
    | { grep -vE -e "${3:-^$}" || true; } | head -20 || true)"
  if [ -n "$hits" ]; then
    echo "== $1" >&2; echo "$hits" >&2; fail=1
  fi
}
check "tailnet or private host" '[a-z0-9-]+\.ts\.net'
check "home folder of a real user" '/(Users|home)/[a-z][a-z0-9_-]+/' '/(Users|home)/(user|me|you|runner|example)/'
check "personal mail address" '[A-Za-z0-9._%+-]+@(gmail|icloud|outlook|yahoo|proton)\.'
check "private session link" 'claude\.ai/code/(session|project)'
check "private key" 'BEGIN [A-Z ]*PRIVATE KEY'
[ -f LICENSE ] || { echo "== no LICENSE file" >&2; fail=1; }
if command -v gitleaks > /dev/null 2>&1; then
  gitleaks dir --no-banner --redact --config tools/publish/gitleaks.toml . >&2 || fail=1
else
  echo 'gitleaks is not installed: run `mise install`, which pins it, and run again' >&2; fail=1
fi
[ "$fail" = 0 ] || { echo "Snapshot refused. Fix the lines above on main, or allow them in the check, and run again." >&2; exit 1; }

# 3. One commit, written by the public identity only.
git init -q -b main
git add -A
GIT_AUTHOR_NAME="$PUBLIC_AUTHOR_NAME" GIT_AUTHOR_EMAIL="$PUBLIC_AUTHOR_EMAIL" \
GIT_COMMITTER_NAME="$PUBLIC_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$PUBLIC_AUTHOR_EMAIL" \
  git -c commit.gpgsign=false commit -q -m "Initial public release"
echo "Snapshot of $(git -C "$root" rev-parse --short "$ref") is ready in $out: $(git ls-files | wc -l | tr -d ' ') files, one commit."
echo "Nothing was pushed. Next steps: docs/engineering/public-release.md."
