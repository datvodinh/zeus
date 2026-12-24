# CI and tests

Every test layer ([testing.md](testing.md)) runs on GitHub for the lanes a change touches, on a pull request and on a
push to `main`, and nothing heavy runs for a change that touches none: pages (`*.md` anywhere), `changes/`, the
release workflows and the repo's settings only get the quick checks of `changes` ([Lanes](#lanes)). It all runs on
GitHub's own runners: Linux for the services, the web app and the end-to-end suites,
macOS for the Apple apps, Windows for the desktop shell, and both for the keeper of the daemon. The repository is public, so GitHub's standard runners cost
nothing. Larger runners (the `-xlarge`, `-large` and `-cores` labels) are billed, so no workflow uses one. A free
account runs at most 20 jobs at once, five of them on macOS; past that a job waits in the queue.

One macOS runner is always left for the release. The tests in `apple.yml` hold at most four: every job there takes
one of four lanes (the concurrency groups `mac-tests-1` to `mac-tests-4`, one job in a lane at a time across every
run and branch), and a lane's later jobs wait their turn in it. A run's first job, on Linux, gives each of its macOS
jobs the lane with the fewest jobs in it. A release uses one macOS runner at a time, so the
iPhone build of a version starts when it is cut, whatever the pull requests are testing. `keeper.yml`'s macOS job, a
few minutes long, is always in `mac-tests-4`. A new macOS job outside a release takes one of the four lanes, never a
fifth runner.

## What runs on GitHub

| Workflow | When | What it does |
| --- | --- | --- |
| `ci.yml` | A pull request and a push to `main`: the lanes the change touches. Weekly on `main` and on dispatch: every lane (`-f affected=true` on a dispatch for only the branch's lanes) | The table below |
| `apple.yml` | A pull request that touches `apps/apple/`, `apps/shared/` (not its `wasm/`), `proto/`, `e2e/apple/`, `e2e/go/webstack/`, the picker (`tools/affected/apple-tests.sh`) or `apple.yml`, other than a page; weekly on `main`; and on dispatch. GitHub skips the whole workflow for any other change, so it is not a check to require | On a pull request: `build`, with lint, the unit tests and the iPhone UI tests the change touches, in one to four parts (one macOS job for most changes). Weekly and with `-f full=true`: the whole iPhone suite in six parts. At most four macOS jobs at once across every run, on `xcode-27` ([apple-runner.md](apple-runner.md)) |
| `desktop.yml` | A pull request or a push to `main` that touches `apps/pwa/desktop/` or `desktop.yml`: Windows only. Weekly and on dispatch: Windows and Linux | Clippy and the Tauri build with every package. The Linux build of a change runs in `ci.yml` (`desktop`) on every change that can break it, so a pull request does not build it twice |
| `keeper.yml` | A pull request or a push to `main` that touches `worker/daemon/keeper/`, `worker/daemon/doors/`, `worker/daemon/runenv/`, `worker/daemon/harness/procgroup/`, `worker/daemon/editor/`, `worker/daemon/settings/`, `shared/common/toolsock/` or `keeper.yml`; weekly and on dispatch | On macOS and Windows, with Go alone: the tests of the keeper and of what it stands on, and of the editor. `editor-windows` runs VS Code's own server there and tries its pipes as another account. How a process outlives the one that started it, and ends with all that it started, is other code on each system. `ci.yml`'s `go` job runs the same tests on Linux |
| `release.yml` | Push to `main`, one run at a time (and on dispatch, to try again) | Cuts the next version of every part when the push changes one ([development.md](development.md#releases)). `cut` writes the version's lines into `CHANGELOG.md` from the files in `changes/` and the titles of commits that brought none, deletes those files, writes the version into the Apple project, commits that to `main` and tags it `v<version>`; with nothing to release it stops and every other job is skipped. `notes` opens the GitHub release with those lines. Then, at the tag: the broker, web and backup images for `linux/amd64` and `linux/arm64` on GHCR, built side by side and then, one at a time, each signed with cosign keyless and given a signed SPDX SBOM ([run-a-broker.md](../product/infrastructure/run-a-broker.md#released-images)). GoReleaser builds every `daemon-<os>-<arch>` and `checksums.txt` (from a Go build cache each version saves and the next starts from, which only a run on `main` can write) into Cloudflare R2 (`daemon/v<version>/`, `daemon/latest/`), onto the GitHub release and into a workflow artifact, the darwin binaries Developer ID signed and notarized when the certificate secrets are set; the release manifest is signed offline ([infrastructure/updates.md](../product/infrastructure/updates.md#signed-macos-binaries)). On `xcode-27`, the Mac app archived, signed with the Developer ID in a keychain the job makes and deletes, notarized and stapled, in a DMG signed, notarized and stapled the same way, uploaded to the GitHub release (`apps/apple/mac-release.sh`); nothing opens the app, and the job is skipped while `APPLE_DEVELOPER_ID_P12_BASE64` is not set. Its secrets: `APPLE_DEVELOPER_ID_P12_BASE64`, `APPLE_DEVELOPER_ID_P12_PASSWORD`, `APPLE_TEAM_ID` and the `ASC_*` key. The sidecar is built too and publishes nothing yet. A failed job is run again alone |
| `cache-cleanup.yml` | A pull request closes | Deletes that pull request's caches, which nothing can read any more |

`ci.yml`'s jobs. `changes` always runs, in under a minute: the structure check, the docs check, the changelog check,
actionlint over every workflow (from its pinned image, without shellcheck, as the pre-push hook runs it), and the
lanes ([Lanes](#lanes)). Every other job runs only when its lane is touched (`formal` only on the weekly run and a
dispatch), and `summary` is the one check to require: it fails when any job failed and passes over the skipped ones,
so a pull request of pages alone passes with `changes` and `summary` and nothing else. The repository's ruleset
requires no check today, so a pages-only pull request is merged without waiting for either.

| Job | Lane | Runs |
| --- | --- | --- |
| `proto` | proto, rust | `buf lint`, `buf breaking` against a pull request's base, and the generated-code check (`mise run gen:verify`, [development.md](development.md#generated-code)). The rust lane runs it too, because a change to the core changes the Swift bindings |
| `go` | go | Lint, build and the unit and property tests of the four Go modules (`mise run //<module>:check`, with the daemon's GoReleaser config check), then `govulncheck` |
| `go-integration` | go | `mise run integration`: the packages with Go tests that need Postgres, side by side; `go` runs the rest. It caches the daemon's pinned Postgres as `e2e-go` does |
| `go-cache` | go, on `main` only | Compiles what the Go jobs and the end-to-end suites compile and saves it as the Go cache they start from ([Where a job runs](#where-a-job-runs)). Nothing waits for it, and `summary` does not count it |
| `rust` | rust | Lint and the tests of the client core, `cargo deny`, and the wasm build |
| `desktop` | desktop (the shell, the Cargo workspace's own files, the web workspace's lockfile) | Clippy on the Tauri shell, the wasm core, then the shell's Linux build packaged as a `.deb` (`pnpm --filter desktop build --bundles deb`), with WebKitGTK installed on GitHub's runner. The AppImage, rpm and Windows packages stay in `desktop.yml` |
| `ts` | ts | Lint, type-check and the Vitest tests of the web app and its packages; the landing page; the repo's own checks and their tests; the web app's build |
| `python` | python | ruff and pytest for the sidecar |
| `e2e-go` | e2e, unless only the web side changed | The Go end-to-end suite in six parts on six runners at once, where one runner took 26 minutes. `tools/affected/parts.sh <part> 6` deals the packages by the seconds in `e2e/go/parts.txt`, longest first, each to the part with the least so far; a package the file does not name counts as 60 seconds, so a new one always runs. Each part runs `go test -p 1` over its packages against its own Postgres. On GitHub's runner each part deletes the image's Android, .NET, Haskell and CodeQL behind its other steps: a cold mise cache (a tool's change in a `mise.toml`) installs every tool from scratch, and with the suite's Go builds that filled the disk. It caches the daemon's pinned Postgres (`~/.cache/app-daemon`, keyed on `worker/daemon/records/binaries.go`), so the fleet test that runs it fetches it from Maven Central once a pin, not every run |
| `e2e-web` | e2e | `mise run e2e:web` in two halves on two runners (`E2E_WEB_SHARD`, read by the Playwright config). A failed half keeps `e2e-web-results-<half>`: each failed test's page and `stack-logs.txt` (the broker's log, each computer's, and the harness calls there) |
| `e2e-full` | The weekly run only, in place of the two above | `mise run e2e:openapi`: both suites under the OpenAPI check, then every operation of the spec must have been driven ([openapi.md](openapi.md)); it frees disk as `e2e-go` does |
| `formal` | The weekly run and a dispatch, whatever the lanes | `mise run formal`, the one job that installs Java (pinned on the task, not in `[tools]`): TLC over every checked model; each `.cfg` must pass and each `.before.cfg` must fail with a violation ([formal/README.md](formal/README.md#running-them)) |

A run on `main` is never cancelled by the next push: each push is compared with the push before it, so a cancelled
run would leave its lanes unchecked. A new push to a pull request replaces that pull request's run.

Manual only (`workflow_dispatch`):

| Workflow | What it does |
| --- | --- |
| `testflight.yml` | Signed iPhone build on `xcode-27`, uploaded to TestFlight. `release.yml` calls it at the tag of every version that changes the app, so by hand it is only the way around a failed upload: it refuses a commit Xcode Cloud has uploaded |
| `apple.yml` | `only` for some test classes, `full` for the whole iPhone suite, `pad` for the iPad tests, `shots` for the design-review screenshots, `mac_pictures` for the Mac app's pictures, `build_only`, `lint`, `unit` ([apple-runner.md](apple-runner.md#inputs-manual-runs)) |

Xcode Cloud is the one other automatic build. It builds the iPhone app on Apple's machines and the team's free compute
hours: on a push to `main` that touches the app or the core it archives the app and hands it to internal
TestFlight, at the version `main` carried before that push's release. It is not relied on: out of hours it queues a build and
cancels it, and it left the first release's own commit alone. The build that carries a version comes from the
release's `testflight` job. It starts on a Mac as soon as the version is cut, and reads Xcode Cloud's status on the
tag's commit only when the build is set up (`tools/release/xcode-cloud.sh`), so the two minutes a status may take
to come pass while it works: no status by then means Xcode Cloud left the commit alone, a queued build is followed
to its end, and the job uploads unless Xcode Cloud's build succeeded. Its workflow lives in App Store Connect, not in this repo; the repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

After a merge that touches the app, do nothing to ship it: the release that follows uploads the build, as the
`testflight` job of its `release.yml` run. Never dispatch `testflight.yml` after a merge: two uploads of one commit
only produce duplicate builds.

## Lanes

`tools/affected/affected.sh <base>` (`mise run affected` against `origin/main`) prints the lanes a change touches,
and `ci.yml`'s jobs run by them. The first row a path matches decides:

| Changed path | Lanes |
| --- | --- |
| A page (`*.md` anywhere) | none |
| `proto/`, `design/`, `mise.toml` | all |
| `.github/actions/`, `tools/affected/tools-key.sh` | all (every job sets up its tools with them) |
| `.github/workflows/ci.yml` | all but apple |
| `.github/workflows/apple.yml` | apple |
| `.github/workflows/desktop.yml` | desktop |
| Anything else in `.github/` (`keeper.yml`, `release.yml`, `testflight.yml`, settings) | none: the `changes` job's actionlint reads it |
| `shared/`, `project/`, `broker/`, `worker/daemon/` | go, e2e |
| `deploy/`, `compose.yaml`, `.env.example` | go, e2e, ts (the stack scripts' tests are in `tools/stack/`) |
| `apps/shared/wasm/` | rust, ts, e2e |
| `apps/shared/ffi/`, `apps/shared/uniffi-bindgen/` | rust, apple |
| The other crates in `apps/shared/` | rust, apple, ts, e2e |
| `apps/shared/`'s own files (`Cargo.toml`, `Cargo.lock`, `deny.toml`, `.cargo/`) | rust, apple, desktop, ts, e2e |
| `apps/pwa/desktop/` | desktop |
| `apps/pwa/app/`, `apps/pwa/packages/`, `apps/pwa/e2e/` | ts, e2e (the shell bundles only its Server page, never the web app) |
| `apps/pwa/`'s own files (`package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`) | ts, desktop, e2e |
| `apps/landing/` | ts |
| `apps/apple/`, `e2e/apple/` | apple |
| `worker/sandbox/` | python, e2e |
| `e2e/go/webstack/` | e2e, apple |
| `e2e/` (the rest) | e2e |
| `tools/lint/` | ts, go, rust (the Go config and the Rust lane's lint script live there) |
| `tools/gen-*`, `tools/package.json`, `tools/pnpm-lock.yaml` | ts, proto (the generated-code check) |
| `tools/affected/apple-tests.sh`, `tools/affected/apple-again.sh` | ts, apple |
| `tools/affected/integration.sh` | ts, go |
| `tools/` (the rest) | ts |
| Anything else (`changes/`, `docs/` outside pages, `product.json`, `LICENSE`) | none |

No `ci.yml` job reads apple: `apple.yml` has its own path filter, which follows the same rows. The e2e lane runs
`e2e-web`, and `e2e-go` too unless the change reaches only the web side (ts without go or python). A row that names a
lane too few lets a break reach `main`; one that names too many costs a run. When a new folder lands, give it a row
here and in `tools/affected/affected.test.mjs`.

## The Mac app's pictures

`gh workflow run apple.yml --ref <branch> -f mac_pictures=true` builds the Mac app, starts it with `open -g` (in the
background) against brokers from the `e2e/go` stack, and runs `e2e/apple/mac/pictures.py`: every step is an
[agent-desktop](https://github.com/vercel-labs/agent-desktop) accessibility action on a ref (`find`, `click`,
`set-value`), and each picture is `agent-desktop screenshot` of the app's own window, in dark and then in light
(`E2E_APPEARANCE`), at the size the design is drawn in (`E2E_WINDOW=1280x800`). The workspace in the pictures is the one of
the iPhone's and the iPad's (`e2e/apple/Tests/Shots/WorldScripts.swift`, read by both), so the three can be laid side by
side. The run may press no key and open no menu, so what is behind one opens at launch: `E2E_SETTINGS=1` the Settings
window, `E2E_MENU_BAR_WINDOW=1` the menu bar's panel in a plain window, `E2E_THREAD_DETAILS=1` and
`E2E_MACHINE_DETAILS=1` the Details of the thread or the machine that is opened. The boards are in
`e2e/apple/mac/flows/`, one file an area, and `-f only="desk settings"` takes only those. The `mac-pictures` artifact holds only the named PNGs (`M<board>.png`, `M<board>-light.png`,
`-2` for a second window), the windows' accessibility trees and the run's notes. agent-desktop needs Accessibility and
Screen Recording for the process that starts it; the run reads both with `agent-desktop permissions` (which never
prompts) and stops before building when one is missing. A hosted runner has neither the tool nor a desktop-sized
display: the run installs agent-desktop (a pinned version) and, with `displayplacer`, moves the display from 1024 by
768 to 1920 by 1080, so the window opens at its own size with the sidebar showing. `e2e/apple/mac/pictures.sh <folder>`
takes the same pictures from a shell on a Mac that has both. The pictures' build has its own bundle ID
(`<prefix>.e2e`), so it never shares saved state with an installed app.

The Mac app's UI tests (`MacUITests`) are not in `apple.yml`: they run on Xcode Cloud once its workflow has a Test
action for `AppMac` ([gaps.md](gaps.md), The Apple apps' unrun tests).

## Where a job runs

Every job runs on a GitHub-hosted runner: `ubuntu-latest` for `ci.yml` and `release.yml`, `ubuntu-24.04` and
`windows-latest` for `desktop.yml`, `macos-latest` and `windows-latest` for `keeper.yml`, `xcode-27` for the Apple
workflows. GitHub's Linux image lacks a few things the suites need, so the jobs install them: the WebKitGTK libraries
for the desktop shell, Playwright's Chromium, and the AppArmor switch that lets bubblewrap make user namespaces. `e2e-go` and `e2e-full` delete the image's Android,
.NET, Haskell and CodeQL to make room on the disk. Go modules, cargo (sccache, also for the Rust core on the Macs
when its framework is not cached) and the daemon's pinned Postgres are kept in the Actions cache. Every job but
`keeper.yml`'s, which needs Go alone, sets up its tools with `.github/actions/tools`, which runs `jdx/mise-action` (v5 or later: it unpacks mise on
Windows with PowerShell, where v3 needed `unzip`, which GitHub's Windows image does not have) with a cache key of
its own. The action's key hashes every `mise.toml` whole, so a task's edit emptied the tool cache on every runner:
four minutes of installs a Linux job and ten a Mac job, on every pull request until a run on `main` saved it again.
`tools/affected/tools-key.sh` hashes only the `[tools]` and `[settings]` tables, so the cache lasts until a tool
changes or its 30 days are up. No push to `main` runs a Mac job, so after a tool's change the Mac cache on `main` is
saved by the next release that builds an Apple app, the weekly run, or `gh workflow run apple.yml -f lint=true`.

A key in the Actions cache is written once and never again, so a Go cache keyed on `go.sum` alone keeps the code of the
day it was made. The Linux jobs share one cache, `go-linux-<go.sum>-<commit>`: `go-cache` saves it on each push to
`main` that changes Go code, without the entries that build did not use, and deletes all but the newest of it, of
`apple-go-` (saved by `apple.yml`'s weekly run) and of `release-daemon-go-`. The repository has 10 GB for all of its
caches, past which GitHub drops the ones used longest ago; a pull request reads the Go caches and saves none.

## Self-hosted runners and forks

A fork's pull request runs on GitHub's hosted runners like any other, with what GitHub gives every fork: no
secrets and a read-only token, since every workflow here uses `pull_request`, never `pull_request_target`. The
secrets live only in `release.yml` and `testflight.yml`, which run on `main` and on dispatch. A run from anyone
outside the repository waits until the owner approves it (the setting for every outside contributor, not only new
ones).

No workflow targets a self-hosted runner, and none is registered: the build server's and the owner's Mac's runners
were removed on 2026-12-14. A pull request runs the workflow files of its own head, so on a public repository a
fork's pull request could rewrite a workflow to run on any self-hosted runner that is registered. Register one again
only with its fork guard, a pre-job hook GitHub runs before any step of every job:

- `tools/runner/job-guard.sh` lets a job through on `push`, `workflow_dispatch`, `schedule`, `merge_group` and
  `release`, and on a pull request event only when the pull request's head is a branch of this repository. A fork's
  pull request, one whose fork was deleted, one whose payload cannot be read, and every other event fail at "Set up
  job" with "This self-hosted runner runs only this repository's own branches", before anything is checked out.
- `mise run runner:guard <runner folder>...` (`tools/runner/install-guard.sh`) copies the guard to
  `~/.local/share/actions-runner-guard/` (GitHub wants it outside the runner's folder), sets
  `ACTIONS_RUNNER_HOOK_JOB_STARTED` in each folder's `.env`, and checks that the copy refuses a fork's pull request.
  Install it before the runner's first job, then restart the runner: it reads `.env` only when it starts. A job's
  "Set up runner" log says "A job started hook has been configured" when the guard is on.

## Before you push

GitHub checks the change, but a red run costs a round trip, so run the fast layers first: `mise run affected`, then
`mise run //<lane>:check` for each lane touched (lint, build and unit tests). The git hooks do part of it: pre-commit
runs the formatters and fast linters for the staged files' languages, and pre-push runs the structure check
(`mise run structure`, [structure.md](structure.md)), the docs check, the changelog check and the full linters for
the languages the branch touched ([development.md](development.md), Lint and format). The end-to-end suites are slow: run the tests of
the feature you changed and leave the rest to GitHub.

| Change | What to run |
| --- | --- |
| Docs, comments, copy, CI config | Nothing |
| A file in `changes/` | `mise run changelog`, and `mise run changelog:next` to read what the release will say |
| `shared/`, `project/`, `broker/`, `worker/daemon/` | `mise run //<module>:check`; `mise run //<module>:integration` when the change touches the database; the end-to-end tests of that feature: `cd e2e/go && go test -count=1 ./inbox ./threads` (one folder per feature), or some of them with `-run 'TestA\|TestB'` |
| A change made for speed | The same, plus `mise run perf` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| A change made for how smoothly the iPhone app scrolls | `gh workflow run apple.yml --ref <branch> -f only=AppUITests/ScrollSpeedTests` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| `apps/shared/` | `mise run //apps/shared:check` |
| `apps/pwa/packages/`, `apps/pwa/app/` | `mise run //apps/pwa:check`; the specs for those screens: `pnpm --filter e2e-web e2e -- --grep "<title>"`, after `pnpm --filter @app/client wasm` and `pnpm --filter client build` when core or app code changed |
| `worker/sandbox/`, `tools/` | `mise run //worker/sandbox:check`, `mise run //tools:check` |
| `apps/landing/` | `pnpm --filter landing build`, then look at both pages (`/`, `/team`) at phone and desktop widths (`pnpm --filter landing preview`). It has no tests: it is a static site with no flows |
| `apps/apple/`, `apps/shared/client-core`, `apps/shared/ffi` | `mise run //apps/apple:test` on a Mac when you have one; the pull request runs `apple.yml`: lint, unit tests, the build and the iPhone UI tests the change touches (`git diff --name-only origin/main... \| tools/affected/apple-tests.sh` prints them). `gh workflow run apple.yml --ref <branch> -f only=AppUITests/<Class>` runs other classes the change needs, and `-f full=true` the whole suite, for a change that reaches every screen |
| `proto/`, `design/`, the event log, auth, migrations that touch many tables | Nothing more by hand on Linux: GitHub runs every lane. The Apple run takes the smoke set, so dispatch `apple.yml -f full=true` when the change can reach any screen of the iPhone app |

- The iPhone suite runs on one simulator. Add `-f pad=true` when the change touches the iPad; the iPad tests run on
  a 13-inch iPad, the width the three-column layout needs. The pull request's `build` job compiles the Mac app; its
  pictures come from `-f mac_pictures=true` and its UI tests from Xcode Cloud.
- GitHub's Mac unmounts the simulator runtimes nobody uses a while after the first `simctl` call. When that lands as
  the tests install or launch, the simulator dies and no test starts: the iPhone step boots it again and runs once
  more, with a warning on the run. A run where any test started is never run again.
- After a failure, re-run only the failing tests.
- Say in the pull request which tests you ran by hand; the run on GitHub shows the rest.
