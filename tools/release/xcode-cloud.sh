#!/usr/bin/env bash
# Says whether this runner uploads a commit to TestFlight: prints upload=true, or upload=false when Xcode Cloud has it.
# Usage: xcode-cloud.sh <ref>, with GH_TOKEN and GITHUB_REPOSITORY. FORCE=true uploads without looking; CALLED=true
# (a release) takes Xcode Cloud's build as an answer, where a run by hand fails on it.
set -euo pipefail
ref="${1:?usage: xcode-cloud.sh <ref>}"
context="${XCODE_CLOUD_STATUS:-App | TestFlight}"
# Xcode Cloud reports within a minute of a push; two minutes after the commit with no status, it left it alone.
wait_for="${XCODE_CLOUD_WAIT:-120}"
poll="${XCODE_CLOUD_POLL:-10}"

if [ "${FORCE:-}" = true ]; then echo "upload=true" && exit 0; fi
# The commit's time as seconds, from gh's own jq: date(1) reads a timestamp differently on Linux and on a Mac.
commit="$(gh api "repos/$GITHUB_REPOSITORY/commits/$ref" --jq '.sha + " " + (.commit.committer.date | fromdateiso8601 | tostring)')"
sha="${commit%% *}"
pushed="${commit#* }"

# A status that comes is followed to its end: out of hours Xcode Cloud queues a build and then cancels it.
state=""
for _ in $(seq 1 200); do
  state="$(gh api "repos/$GITHUB_REPOSITORY/commits/$sha/statuses?per_page=100" |
    jq -r --arg c "$context" '[.[] | select(.context == $c)] | first | .state // ""')"
  case "$state" in
    success | failure | error) break ;;
    "") [ $(($(date -u +%s) - pushed)) -lt "$wait_for" ] || break ;;
  esac
  sleep "$poll"
done

case "$state" in
  pending | success)
    echo "upload=false"
    if [ "${CALLED:-}" = true ]; then
      echo "::notice::Xcode Cloud has $sha ($state) and uploads it to TestFlight itself." >&2
    else
      echo "::error::Xcode Cloud has this commit ($state) and uploads it to TestFlight itself. Nothing to do here; run with force only when Xcode Cloud is down." >&2
      exit 1
    fi
    ;;
  *)
    echo "Xcode Cloud status for $sha: ${state:-none}. Uploading from the runner." >&2
    echo "upload=true"
    ;;
esac
