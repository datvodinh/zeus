#!/bin/sh
# Xcode Cloud runs this right after it clones the repo. The Xcode project is generated and the Rust core is not
# committed, so build both here: install Rust and Tuist through mise (pinned in the repo's mise.toml files), build
# Shared/CoreFFI.xcframework with `cargo xtask apple`, then generate App.xcworkspace.
set -eu

repo="${CI_PRIMARY_REPOSITORY_PATH:?run by Xcode Cloud}"
apple="$repo/apps/apple"

# Only Rust and Tuist: the root mise.toml also pins Go, Node and Python, which this build never uses.
export MISE_YES=1
export MISE_TRUSTED_CONFIG_PATHS="$repo"
if ! command -v mise >/dev/null 2>&1; then
  curl -fsSL https://mise.run | MISE_INSTALL_PATH="$HOME/.local/bin/mise" sh
  export PATH="$HOME/.local/bin:$PATH"
fi
cd "$apple"
mise install rust tuist

cd "$repo/apps/shared"
mise exec rust -- cargo xtask apple

# Signing uses the team Xcode Cloud builds for. Bundle IDs and names keep their defaults in Project.swift.
export TUIST_APPLE_TEAM_ID="${TUIST_APPLE_TEAM_ID:-${CI_TEAM_ID:?no team ID}}"
cd "$apple"
mise exec tuist -- tuist install
mise exec tuist -- tuist generate --no-open

# Xcode Cloud never resolves packages itself: the workspace must carry Package.resolved.
resolved="App.xcworkspace/xcshareddata/swiftpm/Package.resolved"
if [ ! -f "$resolved" ]; then
  mkdir -p "$(dirname "$resolved")"
  cp .package.resolved "$resolved"
fi
