#!/bin/sh
# Lint and format checks for every language, one lane per language (docs/engineering/development.md, Lint and format).
#
#   tools/lint/lint.sh                  every lane
#   tools/lint/lint.sh go ts            the lanes named: go rust ts python proto swift actions colors
#   tools/lint/lint.sh --staged         the lanes of the staged files, fast checks only (the pre-commit hook)
#   tools/lint/lint.sh --changed [ref]  the lanes changed since ref, default origin/main (the pre-push hook)
#   tools/lint/lint.sh --fix [lanes]    rewrite what the tools can fix (formatting, safe lint fixes)
#
# Fast checks are the formatters and the linters that take a second (Oxlint, Biome, Ruff, Buf, gofumpt, rustfmt).
# The full run adds golangci-lint and clippy, which compile the code. A lane whose tool is not installed (or, for
# golangci-lint, built with an older Go than the module asks for) is skipped with a warning, so a machine without
# the Go or Swift toolchain can still commit to the other lanes;
# `mise install` gives a machine every tool, and the manual ci workflow runs every lane.
set -u
root="$(git rev-parse --show-toplevel)"
cd "$root" || exit 1

mode=all fix=0 base=origin/main lanes=""
while [ $# -gt 0 ]; do
  case "$1" in
    --staged) mode=staged ;;
    --changed)
      mode=changed
      if [ $# -gt 1 ] && [ "${2#-}" = "$2" ]; then
        case "$2" in go | rust | ts | python | proto | swift | actions | colors) ;; *) base="$2" && shift ;; esac
      fi
      ;;
    --fix) fix=1 ;;
    go | rust | ts | python | proto | swift | actions | colors) lanes="$lanes $1" ;;
    *) echo "lint: unknown argument $1" >&2 && exit 2 ;;
  esac
  shift
done

# The lanes a list of files touches.
lanes_of() {
  out=""
  add() { case " $out " in *" $1 "*) ;; *) out="$out $1" ;; esac }
  while IFS= read -r f; do
    # Colors: the tokens, and every file that could write a color outside the theme (tools/lint/colors.mjs).
    case "$f" in
      design/tokens.json | tools/lint/colors.mjs | apps/apple/*.swift | packages/ui/src/* | apps/client/src/* | apps/client/index.html) add colors ;;
    esac
    case "$f" in
      *.swift | apps/apple/.swiftlint.yml | apps/apple/.swift-format) add swift ;;
      services/* | e2e/go/*) add go ;;
      crates/* | apps/desktop/src-tauri/* | Cargo.toml | Cargo.lock | rustfmt.toml) add rust ;;
      packages/* | apps/client/* | apps/landing/* | apps/desktop/* | tools/* | e2e/web/* | biome.json | .oxlintrc.json | package.json | tsconfig.base.json) add ts ;;
      sidecars/sandbox/*) add python ;;
      proto/*) add proto ;;
      .github/workflows/*) add actions ;;
    esac
  done
  echo "$out"
}

if [ -z "$lanes" ]; then
  case "$mode" in
    all) lanes="go rust ts python proto swift actions colors" ;;
    staged) lanes="$(git diff --cached --name-only --diff-filter=ACMR | lanes_of)" ;;
    changed)
      git rev-parse --verify -q "$base" >/dev/null || base="$(git rev-list --max-parents=0 HEAD | tail -1)"
      lanes="$({ git diff --name-only "$base"...HEAD; git diff --name-only HEAD; } | lanes_of)"
      ;;
  esac
fi
[ -z "$lanes" ] && exit 0

# Tools come from mise when it is installed (the pinned versions), else from PATH.
if command -v mise >/dev/null 2>&1; then x="mise exec --"; else x=""; fi
has() { $x sh -c "command -v $1" >/dev/null 2>&1; }
failed="" skipped=""
run() { # run <lane> <command...>
  lane="$1" && shift
  echo "lint[$lane]: $*"
  $x "$@" || case " $failed " in *" $lane "*) ;; *) failed="$failed $lane" ;; esac
}
skip() { echo "lint[$1]: skipped, $2 is not installed (mise install)" >&2 && skipped="$skipped $1"; }
fast() { [ "$mode" = staged ]; }
# golangci-lint refuses a module newer than the Go it was built with ("can't load config"), so an older build
# counts as not installed. Compares major.minor of its "built with goX.Y" against the go line of services/go.mod.
go_lint_fits() {
  built="$($x golangci-lint version 2>/dev/null | sed -n 's/.*built with go\([0-9]*\)\.\([0-9]*\).*/\1 \2/p')"
  want="$(sed -n 's/^go \([0-9]*\)\.\([0-9]*\).*/\1 \2/p' services/go.mod)"
  [ -n "$built" ] && [ -n "$want" ] || return 0
  # shellcheck disable=SC2086 # two numbers each, split on purpose
  set -- $built $want
  [ "$1" -gt "$3" ] || { [ "$1" -eq "$3" ] && [ "$2" -ge "$4" ]; }
}

for lane in $lanes; do
  case "$lane" in
    go)
      has golangci-lint || { skip go golangci-lint; continue; }
      go_lint_fits || { skip go "a golangci-lint built with the Go of services/go.mod"; continue; }
      cfg="$root/services/.golangci.yml"
      for dir in services e2e/go; do
        if [ $fix = 1 ]; then
          run go sh -c "cd $dir && golangci-lint fmt -c $cfg ./... && golangci-lint run -c $cfg --fix ./..."
        elif fast; then
          run go sh -c "cd $dir && golangci-lint fmt -c $cfg --diff ./..."
        else
          run go sh -c "cd $dir && golangci-lint run -c $cfg ./..."
        fi
      done
      ;;
    rust)
      has cargo || { skip rust cargo; continue; }
      if [ $fix = 1 ]; then
        run rust cargo fmt --all
        run rust cargo clippy --fix --allow-dirty --allow-staged --all-targets
      else
        run rust cargo fmt --all --check
        fast || run rust cargo clippy --all-targets -- -D warnings
      fi
      ;;
    ts)
      has pnpm && [ -d node_modules ] || { skip ts "pnpm (or pnpm install)"; continue; }
      if [ $fix = 1 ]; then
        run ts pnpm exec oxlint --fix
        run ts pnpm exec biome check --write .
      else
        run ts pnpm exec oxlint
        run ts pnpm exec biome check .
      fi
      ;;
    python)
      if has uv; then ruff="uv run --frozen --only-group dev ruff"; elif has ruff; then ruff="ruff"; else skip python ruff && continue; fi
      if [ $fix = 1 ]; then
        run python sh -c "cd sidecars/sandbox && $ruff check --fix . && $ruff format ."
      else
        run python sh -c "cd sidecars/sandbox && $ruff check . && $ruff format --check ."
      fi
      ;;
    proto)
      has buf || { skip proto buf; continue; }
      if [ $fix = 1 ]; then
        run proto sh -c "cd proto && buf format -w"
      else
        run proto sh -c "cd proto && buf lint && buf format -d --exit-code"
      fi
      ;;
    swift)
      # swift format comes with Xcode, so this lane runs on a Mac only (apps/apple/lint.sh).
      [ "$(uname)" = Darwin ] || { echo "lint[swift]: runs on a Mac only (gh workflow run apple.yml -f lint=true)" >&2; continue; }
      has swiftlint || { skip swift swiftlint; continue; }
      if [ $fix = 1 ]; then run swift apps/apple/lint.sh format; else run swift apps/apple/lint.sh; fi
      ;;
    colors)
      has node || { skip colors node; continue; }
      run colors node tools/lint/colors.mjs
      ;;
    actions)
      has actionlint || { skip actions actionlint; continue; }
      run actions actionlint
      ;;
  esac
done

[ -n "$skipped" ] && echo "lint: skipped:$skipped" >&2
if [ -n "$failed" ]; then
  echo "lint: failed:$failed. Fix what it names, or run: mise run lint:fix" >&2
  exit 1
fi
echo "lint: ok"
