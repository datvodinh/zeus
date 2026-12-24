#!/usr/bin/env bash
# Print the iPhone UI test classes a change touches, as AppUITests/<Class> lines, from the changed paths on stdin.
# Usage: git diff --name-only origin/main... | apple-tests.sh [--all] [repo root]. --all prints every class.
# Nothing printed means the change cannot move a UI test (docs, unit tests). Rules: docs/engineering/apple-runner.md.
set -euo pipefail
all=""
if [ "${1:-}" = --all ]; then all=1 && shift; fi
root="${1:-$(cd "$(dirname "$0")/../.." && pwd)}"
tests="$root/e2e/apple/Tests"
smoke="SignInTests ProjectsTests ChatTests ThreadTests SettingsTests"
# A feature folder's tests that its name does not find: "<Features folder> <class>...".
also="Chat MessagesTests
Inbox QuestionTests MachineAccessTests"

# "<class> <file under Tests>" for every test class, as apple.yml's parts find them.
index="$(cd "$tests" && grep -rnoE '^[[:space:]]*(final )?class [A-Za-z0-9]+: *(AppCase|ShotCase|WorldCase)' --include='*.swift' . |
  sed -E 's|^\./([^:]+):[0-9]+:[[:space:]]*(final )?class ([A-Za-z0-9]+):.*|\3 \1|' | grep -vE '^(AppCase|ShotCase|WorldCase) ' | sort || true)"

if [ -n "$all" ]; then
  awk '{ print "AppUITests/" $1 }' <<< "$index" | sort
  exit 0
fi
picked=""
pick() { for c in "$@"; do case " $picked " in *" $c "*) ;; *) picked="$picked $c" ;; esac; done; }
in_file() { awk -v f="$1" '$2 == f { print $1 }' <<< "$index"; }
in_folder() { awk -v d="$1/" 'index($2, d) == 1 { print $1 }' <<< "$index"; }
feature() {
  local stem="${1%s}" found
  # shellcheck disable=SC2046 # one word a class
  found="$(awk -v s="$stem" '{ n = split($2, p, "/"); dir = n > 1 ? p[1] : "" }
    index($1, s) > 0 || dir == s || dir == s "s" { print $1 }' <<< "$index")"
  pick $found $(awk -v f="$1" '$1 == f { for (i = 2; i <= NF; i++) print $i }' <<< "$also") $smoke
}

while IFS= read -r f; do
  case "$f" in
    "" | *.md | apps/apple/Shared/Tests/*) ;;
    e2e/apple/Tests/*.swift)
      rel="${f#e2e/apple/Tests/}"
      found="$(in_file "$rel")"
      case "$rel" in */*) [ -n "$found" ] || found="$(in_folder "${rel%%/*}")" ;; esac
      # shellcheck disable=SC2086 # one word a class
      if [ -n "$found" ]; then pick $found; else pick $smoke; fi
      ;;
    apps/apple/App/Sources/Features/*/*) rest="${f#apps/apple/App/Sources/Features/}" && feature "${rest%%/*}" ;;
    # The chat and thread feed draws every message, line and step: the chat's tests and the thread's.
    apps/apple/App/Sources/Feed/*) feature Chat && feature Thread ;;
    # shellcheck disable=SC2086 # one word a class
    *) pick $smoke ;;
  esac
done
for c in $picked; do echo "AppUITests/$c"; done
