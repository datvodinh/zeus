#!/bin/sh
# Lint and format checks for every language, one lane per language (docs/engineering/development.md, Lint and format).
# lint.sh [lanes] | --staged (pre-commit, fast checks) | --changed [ref] (pre-push) | --fix [lanes]
# Lanes: go rust ts python proto swift actions colors comments. A lane whose tool is missing is skipped with a warning.
set -u
root="$(git rev-parse --show-toplevel)"
cd "$root" || exit 1
# A hook sets GIT_DIR; in a worktree the tools then take the folder they run in for the repository's top, and
# golangci-lint's path exclusions stop matching.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE

mode=all fix=0 base=origin/main lanes=""
while [ $# -gt 0 ]; do
  case "$1" in
    --staged) mode=staged ;;
    --changed)
      mode=changed
      if [ $# -gt 1 ] && [ "${2#-}" = "$2" ]; then
        case "$2" in go | rust | ts | python | proto | swift | actions | colors | comments) ;; *) base="$2" && shift ;; esac
      fi
      ;;
    --fix) fix=1 ;;
    go | rust | ts | python | proto | swift | actions | colors | comments) lanes="$lanes $1" ;;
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
      design/tokens.json | tools/lint/colors.mjs | apps/apple/*.swift | apps/pwa/packages/ui/src/* | apps/pwa/app/src/* | apps/pwa/app/index.html) add colors ;;
    esac
    case "$f" in
      *.go | *.rs | *.ts | *.tsx | *.js | *.jsx | *.mjs | *.cjs | *.swift | *.kt | *.proto | *.py | *.sh | *.toml | *.yml | *.yaml | *.sql | *.css | *.md) add comments ;;
    esac
    case "$f" in
      *.swift | apps/apple/.swiftlint.yml | apps/apple/.swift-format) add swift ;;
      shared/* | project/* | broker/* | worker/daemon/* | e2e/go/*) add go ;;
      apps/shared/* | apps/pwa/desktop/src-tauri/*) add rust ;;
      apps/pwa/* | apps/landing/* | tools/*) add ts ;;
      worker/sandbox/*) add python ;;
      proto/*) add proto ;;
      .github/workflows/*) add actions ;;
    esac
  done
  echo "$out"
}

if [ -z "$lanes" ]; then
  case "$mode" in
    all) lanes="go rust ts python proto swift actions colors comments" ;;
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
# counts as not installed. Compares major.minor of its "built with goX.Y" against the go line of shared/go.mod.
go_lint_fits() {
  built="$($x golangci-lint version 2>/dev/null | sed -n 's/.*built with go\([0-9]*\)\.\([0-9]*\).*/\1 \2/p')"
  want="$(sed -n 's/^go \([0-9]*\)\.\([0-9]*\).*/\1 \2/p' shared/go.mod)"
  [ -n "$built" ] && [ -n "$want" ] || return 0
  # shellcheck disable=SC2086 # two numbers each, split on purpose
  set -- $built $want
  [ "$1" -gt "$3" ] || { [ "$1" -eq "$3" ] && [ "$2" -ge "$4" ]; }
}

for lane in $lanes; do
  case "$lane" in
    go)
      has golangci-lint || { skip go golangci-lint; continue; }
      go_lint_fits || { skip go "a golangci-lint built with the Go of shared/go.mod"; continue; }
      cfg="$root/tools/lint/golangci.yml"
      for dir in shared project broker worker/daemon e2e/go; do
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
        run rust sh -c "cd apps/shared && cargo fmt --all"
        run rust sh -c "cd apps/shared && cargo clippy --fix --allow-dirty --allow-staged --all-targets"
      else
        run rust sh -c "cd apps/shared && cargo fmt --all --check"
        fast || run rust sh -c "cd apps/shared && cargo clippy --all-targets -- -D warnings"
      fi
      ;;
    ts)
      has pnpm || { skip ts pnpm; continue; }
      # Each pnpm project lints itself with its own config: the web app's workspace, the landing site, the repo tools.
      for dir in apps/pwa apps/landing tools; do
        [ -d "$dir/node_modules" ] || { skip ts "pnpm install in $dir"; continue; }
        if [ $fix = 1 ]; then
          run ts sh -c "cd $dir && pnpm exec oxlint --fix && pnpm exec biome check --write ."
        else
          run ts sh -c "cd $dir && pnpm exec oxlint && pnpm exec biome check ."
        fi
      done
      ;;
    python)
      if has uv; then ruff="uv run --frozen --only-group dev ruff"; elif has ruff; then ruff="ruff"; else skip python ruff && continue; fi
      if [ $fix = 1 ]; then
        run python sh -c "cd worker/sandbox && $ruff check --fix . && $ruff format ."
      else
        run python sh -c "cd worker/sandbox && $ruff check . && $ruff format --check ."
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
    comments)
      has node || { skip comments node; continue; }
      # Only lines a change adds are judged: the commit's at pre-commit, the branch's against $base otherwise.
      if [ $fix = 1 ]; then :; elif fast; then run comments node tools/lint/comments.mjs --staged; else run comments node tools/lint/comments.mjs "$base"; fi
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
