#!/usr/bin/env bash
# List, and only with --delete remove, everything GitHub Actions keeps for this repository: workflow runs (with
# their logs), artifacts and caches. Making a repository public publishes all of it (docs/public-release.md).
#
#   tools/publish/clean-actions.sh [owner/repo]            # list only, changes nothing
#   tools/publish/clean-actions.sh [owner/repo] --delete   # delete; cannot be undone
#
# Needs the gh CLI signed in as someone who can administer the repository.
set -euo pipefail
repo=""; delete=0
for a in "$@"; do
  case "$a" in
    --delete) delete=1 ;;
    */*) repo="$a" ;;
    *) echo "usage: clean-actions.sh [owner/repo] [--delete]" >&2; exit 1 ;;
  esac
done
[ -n "$repo" ] || repo="$(gh repo view --json nameWithOwner --jq .nameWithOwner)"
api="repos/$repo/actions"

list() { gh api --paginate "$api/$1?per_page=100" --jq "$2"; }
runs="$(list runs '.workflow_runs[] | [.id, .status, .name] | @tsv')"
artifacts="$(list artifacts '.artifacts[] | [.id, .size_in_bytes, .name] | @tsv')"
caches_read=1
caches="$(list caches '.actions_caches[] | [.id, .size_in_bytes, .key] | @tsv' 2> /dev/null)" || { caches=""; caches_read=0; }
count() { [ -z "$1" ] && echo 0 || printf '%s\n' "$1" | wc -l | tr -d ' '; }
size() { printf '%s\n' "$1" | awk -F'\t' '{s += $2} END {printf "%.1f GB", s / 1e9}'; }

echo "$repo"
echo "  workflow runs: $(count "$runs")"
[ -z "$runs" ] || printf '%s\n' "$runs" | cut -f3 | sort | uniq -c | sed 's/^/    /'
echo "  artifacts:     $(count "$artifacts") ($(size "$artifacts"))"
[ -z "$artifacts" ] || printf '%s\n' "$artifacts" | cut -f3 | sort | uniq -c | sed 's/^/    /'
if [ "$caches_read" = 1 ]; then
  echo "  caches:        $(count "$caches") ($(size "$caches"))"
else
  echo "  caches:        could not be read with this sign-in; check Settings, Actions, Caches by hand"
fi

if [ "$delete" = 0 ]; then
  echo "Nothing was deleted. Run again with --delete to remove all of the above."
  exit 0
fi

busy="$(printf '%s\n' "$runs" | awk -F'\t' '$2 != "completed"' | wc -l | tr -d ' ')"
[ "$busy" = 0 ] || { echo "$busy run(s) are still going: wait for them or cancel them, then run again." >&2; exit 1; }

failed=0
del() { gh api -X DELETE "$1" > /dev/null 2>&1 || { failed=$((failed + 1)); echo "could not delete $1" >&2; }; }
# Artifacts first: deleting a run removes its artifacts too, but one stuck run must not leave a recording behind.
[ -z "$artifacts" ] || while IFS=$'\t' read -r id _; do del "$api/artifacts/$id"; done <<< "$artifacts"
[ -z "$caches" ] || while IFS=$'\t' read -r id _; do del "$api/caches/$id"; done <<< "$caches"
[ -z "$runs" ] || while IFS=$'\t' read -r id _; do del "$api/runs/$id"; done <<< "$runs"

left_runs="$(list runs '.workflow_runs[].id' | wc -l | tr -d ' ')"
left_artifacts="$(list artifacts '.artifacts[].id' | wc -l | tr -d ' ')"
echo "Left after deleting: $left_runs runs, $left_artifacts artifacts ($failed delete calls failed)."
[ "$left_runs" = 0 ] && [ "$left_artifacts" = 0 ] && [ "$failed" = 0 ] || exit 1
