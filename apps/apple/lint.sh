#!/bin/sh
# Checks the hand-written Swift: swift format (.swift-format) for layout, then SwiftLint (.swiftlint.yml).
# `lint.sh format` rewrites the code with swift format and SwiftLint's own fixes (docs/engineering/structure.md).
# Generated code (gen/ folders, *.gen.swift) is left alone. macOS: swift format comes with Xcode.
set -eu
cd "$(dirname "$0")"
# SwiftLint looks for SourceKit in Xcode's toolchain; the Command Line Tools ship it too, at their own root.
case "$(xcode-select -p)" in */CommandLineTools) export TOOLCHAIN_DIR="${TOOLCHAIN_DIR:-$(xcode-select -p)}" ;; esac
files() {
  git ls-files -- 'App/Sources/*.swift' 'Widgets/Sources/*.swift' 'Shared/Sources/*.swift' 'Shared/Tests/*.swift' '../../e2e/apple/Tests/*.swift' |
    grep -v -e '/gen/' -e '\.gen\.swift$'
}
if [ "${1:-}" = format ]; then
  files | xargs swift format format --in-place --configuration .swift-format
  swiftlint lint --fix --quiet
  exit 0
fi
files | xargs swift format lint --strict --configuration .swift-format
swiftlint lint --strict --quiet
