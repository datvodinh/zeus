#!/bin/sh
# Lints the hand-written Swift with SwiftLint (.swiftlint.yml). `lint.sh format` rewrites it with swift format
# (.swift-format) and SwiftLint's own fixes; the code is not held to swift format yet (docs/structure.md).
# Generated code (gen/ folders, *.gen.swift) is left alone. macOS: swift format comes with Xcode.
set -eu
cd "$(dirname "$0")"
if [ "${1:-}" = format ]; then
  git ls-files -- 'App/Sources/*.swift' 'Widgets/Sources/*.swift' 'Shared/Sources/*.swift' '../../e2e/apple/Tests/*.swift' |
    grep -v -e '/gen/' -e '\.gen\.swift$' | xargs swift format format --in-place --configuration .swift-format
  swiftlint lint --fix --quiet
  exit 0
fi
swiftlint lint --strict --quiet
