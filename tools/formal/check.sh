#!/usr/bin/env bash
# TLC over every model of docs/engineering/formal: <Model>.cfg must pass and <Model>.before.cfg must end in a
# violation (TLC exit 12 or 13), so a spec that no longer parses cannot pass as failed. Each needs both files.
# Usage: tools/formal/check.sh [models-folder]   (mise run formal)
set -euo pipefail
# The latest fixed release: 1.8.0 is rolling, its jar replaced in place, so no checksum would hold.
version="1.7.4"
sha256="936a262061c914694dfd669a543be24573c45d5aa0ff20a8b96b23d01e050e88"
root="$(cd "$(dirname "$0")/../.." && pwd)"
dir="$(cd "${1:-$root/docs/engineering/formal}" && pwd)"

command -v java > /dev/null 2>&1 && java -version > /dev/null 2>&1 \
  || { echo 'java is not installed: run `mise run formal`, which installs the pinned one' >&2; exit 1; }

sum() { if command -v sha256sum > /dev/null 2>&1; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }

# TLA2TOOLS_JAR names a jar to use as it is; otherwise the pinned release, fetched once and checked every run.
jar="${TLA2TOOLS_JAR:-}"
if [ -z "$jar" ]; then
  jar="${XDG_CACHE_HOME:-$HOME/.cache}/tla2tools/$version/tla2tools.jar"
  if [ ! -f "$jar" ]; then
    mkdir -p "$(dirname "$jar")"
    curl -fsSL -o "$jar.part" "https://github.com/tlaplus/tlaplus/releases/download/v$version/tla2tools.jar"
    mv "$jar.part" "$jar"
  fi
  got="$(sum "$jar")"
  if [ "$got" != "$sha256" ]; then
    rm -f "$jar"
    echo "tla2tools.jar $version has SHA-256 $got, not the pinned $sha256: removed, nothing was checked" >&2
    exit 1
  fi
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failed=""
bad() { # bad <cfg> <why>
  echo "FAIL $1: $2"
  [ ! -f "$work/$1.log" ] || tail -n 30 "$work/$1.log" | sed 's/^/     /'
  failed="$failed $1"
}

shopt -s nullglob
models=("$dir"/*.tla)
[ "${#models[@]}" -gt 0 ] || { echo "no models (*.tla) in $dir" >&2; exit 1; }
for tla in "${models[@]}"; do
  model="$(basename "$tla" .tla)"
  for cfg in "$model.cfg" "$model.before.cfg"; do
    if [ ! -f "$dir/$cfg" ]; then
      bad "$cfg" "missing: every model has a .cfg that passes and a .before.cfg that fails"
      continue
    fi
    code=0
    (cd "$dir" && java -XX:+UseParallelGC -cp "$jar" tlc2.TLC -deadlock -workers auto \
      -metadir "$work/$cfg.states" -config "$cfg" "$model.tla") > "$work/$cfg.log" 2>&1 || code=$?
    case "$cfg:$code" in
      *.before.cfg:12 | *.before.cfg:13) echo "ok   $cfg fails as it should (exit $code)" ;;
      *.before.cfg:0) bad "$cfg" "passes: the counterexample it keeps is gone" ;;
      *.before.cfg:*) bad "$cfg" "exit $code, not a violation (12 or 13): TLC could not check it" ;;
      *:0) echo "ok   $cfg" ;;
      *) bad "$cfg" "exit $code" ;;
    esac
  done
done

[ -z "$failed" ] || { echo "formal: failed:$failed" >&2; exit 1; }
echo "formal: ok (${#models[@]} models)"
