#!/usr/bin/env bash
# Apply product.json across the repo: Go module path, bundle ID prefix (also the daemon's LaunchAgent label), display
# name, and the state folder and integration branch named after the product.
# Code names (broker, coordinator, daemon, client-core, @app/*) stay neutral; only these values move.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
state="$(jq -er .name product.json | tr '[:upper:]' '[:lower:]')"
# goModule is the prefix every Go module path starts with (example.com/app/shared, .../broker, ...).
cur_mod="$(awk '/^module /{sub("/shared$", "", $2); print $2}' shared/go.mod)"
new_mod="$(jq -r .goModule product.json)"
if [ "$cur_mod" != "$new_mod" ]; then
  grep -rl --exclude-dir=node_modules --exclude-dir=target --exclude-dir=.git "$cur_mod/" . \
    | xargs sed -i "s#${cur_mod}/#${new_mod}/#g"
  echo "go module: $cur_mod -> $new_mod (run mise run gen)"
fi
prefix="$(jq -r .bundleIdPrefix product.json)"
name="$(jq -r .displayName product.json)"
sed -i "s#getString(default: \"io\.[^\"]*\")#getString(default: \"${prefix}\")#; s#displayName.getString(default: \"[^\"]*\")#displayName.getString(default: \"${name}\")#" apps/apple/Project.swift
tmp="$(mktemp)"
jq --arg n "$name" --arg id "${prefix}.desktop" '.productName=$n | .identifier=$id | .app.windows[0].title=$n' \
  apps/pwa/desktop/src-tauri/tauri.conf.json > "$tmp" && mv "$tmp" apps/pwa/desktop/src-tauri/tauri.conf.json
# Briefs, tool descriptions and docs name the folder and the branch too; audits and finished projects stay as written.
cur_state="$(sed -n 's/^const Folder = "\.\(.*\)"$/\1/p' shared/common/stategit/stategit.go)"
if [ -n "$cur_state" ] && [ "$cur_state" != "$state" ]; then
  grep -rlE --exclude-dir=node_modules --exclude-dir=target --exclude-dir=.git --exclude-dir=audits --exclude-dir=finished \
    "\.${cur_state}/|\b${cur_state}/integration" . \
    | xargs -r sed -i "s#\.${cur_state}/#.${state}/#g; s#\b${cur_state}/integration#${state}/integration#g"
fi
sed -i "s#^const Folder = \"[^\"]*\"#const Folder = \".${state}\"#; s#^const IntegrationBranch = \"[^\"]*\"#const IntegrationBranch = \"${state}/integration\"#" \
  shared/common/stategit/stategit.go
sed -i "s#^const Label = \"[^\"]*\"#const Label = \"${prefix}.daemon\"#" broker/pkg/userservice/sh.go
echo "bundle prefix: $prefix, display name: $name, state: .$state on $state/integration"
