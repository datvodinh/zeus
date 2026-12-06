# 0001. Native build tools under mise

Status: accepted, 2026-11-23

## Decision
One repo. Each language keeps its own build tool (Go, Cargo, pnpm, uv, Tuist). mise pins every tool version and gives one
command surface (`mise run check`, `mise run //services:test`) through its monorepo tasks. CI picks lanes from changed paths
(`tools/affected`).

## Why
Go, Cargo, pnpm and Xcode already cache and build well. The repo only needs pinned tools, one way to run tasks and
affected detection. Turborepo and Nx are JavaScript-first; Bazel and Buck2 fight Xcode and Tauri and cost weeks.

## When to revisit
Move to moon v2 (built-in `--affected`, remote cache) when CI wall time passes 15 minutes or the repo has more than about
20 projects. Per-folder mise tasks map one to one onto `moon.yml`.
