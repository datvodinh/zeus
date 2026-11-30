#!/bin/sh
# Lints the hand-written Swift: SwiftLint, then swift format. `lint.sh fix` formats in place instead.
# Generated code (gen/ folders, *.gen.swift) is left alone. macOS only: swift format comes with Xcode.
set -eu
cd "$(dirname "$0")"
files() { git ls-files -- 'App/Sources/*.swift' 'Widgets/Sources/*.swift' 'Shared/Sources/*.swift' '../../e2e/apple/Tests/*.swift' | grep -v -e '/gen/' -e '\.gen\.swift$'; }
if [ "${1:-}" = fix ]; then
  files | xargs swift format format --in-place --configuration .swift-format
  swiftlint lint --fix --quiet
  exit 0
fi
swiftlint lint --strict --quiet
files | xargs swift format lint --strict --configuration .swift-format
