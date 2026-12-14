#!/usr/bin/env bash
# Usage: install-guard.sh <runner folder>... (docs/engineering/ci.md, Self-hosted runners and forks). GitHub wants the hook outside the
# runner's folder, so it is copied to one place every runner on the machine shares. Restart each runner afterwards.
set -euo pipefail
[ "$#" -gt 0 ] || { echo "usage: install-guard.sh <runner folder> [<runner folder> ...]" >&2; exit 1; }
here="$(cd "$(dirname "$0")" && pwd)"
dest="${RUNNER_GUARD_DIR:-$HOME/.local/share/actions-runner-guard}"
command -v python3 > /dev/null || { echo "python3 is missing: the guard reads the event payload with it" >&2; exit 1; }

mkdir -p "$dest"
install -m 0755 "$here/job-guard.sh" "$dest/job-guard.sh"
for dir in "$@"; do
  [ -f "$dir/.runner" ] || { echo "$dir is not a configured runner folder (no .runner file)" >&2; exit 1; }
  env_file="$dir/.env"
  touch "$env_file"
  grep -v '^ACTIONS_RUNNER_HOOK_JOB_STARTED=' "$env_file" > "$env_file.new" || true
  echo "ACTIONS_RUNNER_HOOK_JOB_STARTED=$dest/job-guard.sh" >> "$env_file.new"
  mv "$env_file.new" "$env_file"
  echo "$dir: hook set to $dest/job-guard.sh"
done

fork="$(mktemp)"
trap 'rm -f "$fork"' EXIT
echo '{"pull_request":{"head":{"repo":{"full_name":"someone/fork"}}}}' > "$fork"
if GITHUB_REPOSITORY=owner/repo GITHUB_EVENT_NAME=pull_request GITHUB_EVENT_PATH="$fork" "$dest/job-guard.sh" > /dev/null; then
  echo "The installed guard let a fork's pull request through: do not restart the runners, fix it first" >&2
  exit 1
fi
echo "The guard refuses a fork's pull request. Restart each runner now (Linux user service: systemctl --user restart <unit>; macOS: ./svc.sh stop && ./svc.sh start in its folder)."
