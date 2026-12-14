#!/usr/bin/env bash
# The runner's pre-job hook (ACTIONS_RUNNER_HOOK_JOB_STARTED, docs/engineering/ci.md, Self-hosted runners and forks). A non-zero exit fails the
# job before any step runs. It lets through only code from this repository's own branches: a fork's pull request can
# rewrite the workflow to target these labels, and approving its run must not be enough to run it here.
set -uo pipefail

refuse() {
  echo "::error::This self-hosted runner runs only this repository's own branches: $1. The job was refused before any step ran (docs/engineering/ci.md, Self-hosted runners and forks)."
  exit 1
}

repo="${GITHUB_REPOSITORY:-}"
event="${GITHUB_EVENT_NAME:-}"
[ -n "$repo" ] || refuse "GITHUB_REPOSITORY is not set"
[ -n "$event" ] || refuse "GITHUB_EVENT_NAME is not set"

case "$event" in
  push | workflow_dispatch | schedule | merge_group | release)
    exit 0
    ;;
  pull_request | pull_request_target | pull_request_review | pull_request_review_comment)
    payload="${GITHUB_EVENT_PATH:-}"
    [ -n "$payload" ] && [ -r "$payload" ] || refuse "the $event payload cannot be read"
    head="$(python3 -c 'import json, sys
pr = json.load(open(sys.argv[1])).get("pull_request") or {}
print(((pr.get("head") or {}).get("repo") or {}).get("full_name") or "")' "$payload" 2> /dev/null)" \
      || refuse "the $event payload is not valid JSON"
    [ "$head" = "$repo" ] || refuse "a pull request from ${head:-an unknown or deleted repository}"
    exit 0
    ;;
  *)
    refuse "the $event event is not one this runner takes"
    ;;
esac
