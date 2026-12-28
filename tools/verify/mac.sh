#!/usr/bin/env bash
# On a Mac: builds the Apple apps, lints and runs their unit tests in the background, and tells GitHub that this commit
# passed, which a release then counts (docs/engineering/ci.md, On a Mac of your own). Opens no app, runs no UI test.
set -euo pipefail
export LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8
cd "$(git rev-parse --show-toplevel)"
[ "$(uname -s)" = Darwin ] || { echo "This needs a Mac. GitHub's: mise run verify:github --start" >&2 && exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "Commit or remove what is not committed: the commit is what passes" >&2 && exit 1; }
commit="$(git rev-parse HEAD)"
gh api "repos/{owner}/{repo}/commits/$commit" --silent || { echo "GitHub does not have ${commit:0:8}, or gh is not signed in: push first" >&2 && exit 1; }
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

step() { # <name> <command>...
  local name="$1" from=$SECONDS
  shift
  if nice -n 10 "$@" > "$work/$name.log" 2>&1; then
    echo "mac: $name, ok ($((SECONDS - from)) s)"
  else
    echo "mac: $name, FAILED" >&2
    { grep -E 'error: |✘' "$work/$name.log" | sort -u | head -n 60 || true; tail -n 25 "$work/$name.log"; } >&2
    exit 1
  fi
}
build() { # <scheme> <destination> <signing>...
  local scheme="$1" to="$2"
  shift 2
  xcodebuild build-for-testing -workspace apps/apple/App.xcworkspace -scheme "$scheme" -configuration Debug \
    -destination "$to" -derivedDataPath "$work/dd-$scheme" ARCHS=arm64 ONLY_ACTIVE_ARCH=YES "$@"
}
project() { (cd apps/apple && mise install && mise exec -- tuist install && mise exec -- tuist generate --no-open); }

step lint sh -c 'cd apps/apple && mise install && mise exec -- ./lint.sh'
step wire-types mise run //apps/apple:gen:verify
step core mise run //apps/apple:core
step unit-tests mise run //apps/apple:test
export -f project build
export work
step project bash -c project
step phone-and-pad bash -c 'build App "generic/platform=iOS Simulator" CODE_SIGNING_ALLOWED=NO'
step mac bash -c 'build AppMac "platform=macOS,arch=arm64" CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual \
  DEVELOPMENT_TEAM= PROVISIONING_PROFILE_SPECIFIER='

[ -z "$(git status --porcelain)" ] && [ "$(git rev-parse HEAD)" = "$commit" ] ||
  { echo "The checkout changed meanwhile, so nothing was recorded" >&2 && exit 1; }
gh api "repos/{owner}/{repo}/statuses/$commit" --silent -f state=success -f context=apple-on-a-mac \
  -f description="Builds, lint and unit tests of the Apple apps"
echo "mac: ${commit:0:8} passed, and GitHub knows it"
