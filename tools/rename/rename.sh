#!/usr/bin/env bash
# Apply product.json across the repo: Go module path, npm scope, bundle ID prefix and display name.
# Code names (broker, coordinator, daemon, client-core, @app/*) stay neutral; only these values move.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
cur_mod="$(awk '/^module /{print $2}' services/go.mod)"
new_mod="$(jq -r .goModule product.json)"
if [ "$cur_mod" != "$new_mod" ]; then
  grep -rl --exclude-dir=node_modules --exclude-dir=target --exclude-dir=.git "$cur_mod" . \
    | xargs sed -i "s#${cur_mod}#${new_mod}#g"
  echo "go module: $cur_mod -> $new_mod (run mise run gen)"
fi
prefix="$(jq -r .bundleIdPrefix product.json)"
name="$(jq -r .displayName product.json)"
sed -i "s#getString(default: \"io\.[^\"]*\")#getString(default: \"${prefix}\")#; s#displayName.getString(default: \"[^\"]*\")#displayName.getString(default: \"${name}\")#" apps/apple/Project.swift
tmp="$(mktemp)"
jq --arg n "$name" --arg id "${prefix}.desktop" '.productName=$n | .identifier=$id | .app.windows[0].title=$n' \
  apps/pwa/desktop/src-tauri/tauri.conf.json > "$tmp" && mv "$tmp" apps/pwa/desktop/src-tauri/tauri.conf.json
echo "bundle prefix: $prefix, display name: $name"
