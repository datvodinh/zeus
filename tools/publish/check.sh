#!/usr/bin/env bash
# Checks what making this repository public would publish (docs/engineering/public-release.md): the tree, every
# commit GitHub holds (branches and pull requests, from a fresh mirror) and who wrote them. It changes nothing.
set -euo pipefail
history=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --history) history="${2:?--history needs a git folder}"; shift 2 ;;
    *) echo "usage: check.sh [--history <git folder>]" >&2; exit 1 ;;
  esac
done
root="$(git rev-parse --show-toplevel)"
cd "$root"
config="$root/tools/publish/gitleaks.toml"
fail=0

check() {
  local hits
  hits="$({ git grep -nIoE -e "$2" -- . ':!**/pnpm-lock.yaml' ':!pnpm-lock.yaml' ':!tools/publish/check.sh' || true; } \
    | { grep -vE -e "${3:-^$}" || true; } | head -20)"
  if [ -n "$hits" ]; then
    echo "== $1" >&2; echo "$hits" >&2; fail=1
  fi
}
check "tailnet or private host" '[a-z0-9-]+\.ts\.net'
check "home folder of a real user" '/(Users|home)/[a-z][a-z0-9_-]+/' '/(Users|home)/(user|me|you|runner|example|ubuntu)/'
check "personal mail address" '[A-Za-z0-9._%+-]+@(gmail|icloud|outlook|yahoo|proton)\.'
check "private session link" 'claude\.ai/code/(session|project)'
[ -f LICENSE ] || { echo "== no LICENSE file" >&2; fail=1; }

command -v gitleaks > /dev/null 2>&1 \
  || { echo 'gitleaks is not installed: run `mise install`, which pins it, and run again' >&2; exit 1; }
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
mkdir "$scratch/tree"
git ls-files -z | xargs -0 tar -cf - --no-recursion 2> /dev/null | tar -xf - -C "$scratch/tree"
(cd "$scratch/tree" && gitleaks dir --no-banner --redact --config "$config" . >&2) || fail=1

if [ -z "$history" ]; then
  history="$scratch/mirror.git"
  git clone --quiet --mirror "$(git remote get-url origin)" "$history"
fi
commits="$(git -C "$history" rev-list --all | wc -l | tr -d ' ')"
echo "History: $commits commits on $(git -C "$history" for-each-ref | wc -l | tr -d ' ') refs." >&2
(cd "$history" && gitleaks git --no-banner --redact --config "$config" --log-opts="--all" . >&2) || fail=1

echo "Author and committer addresses that become public with the history:" >&2
git -C "$history" log --all --format='%ae%n%ce' | sort | uniq -c | sort -rn \
  | { grep -vE '@users\.noreply\.github\.com$|^ *[0-9]+ noreply@github\.com$' || true; } | sed 's/^/  /' >&2

[ "$fail" = 0 ] || { echo "Not ready to publish: fix the lines above, or allow them in the check, and run again." >&2; exit 1; }
echo "Nothing to fix in the tree or the history. Read the addresses above before publishing."
