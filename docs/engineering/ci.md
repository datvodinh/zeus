# CI and tests

Every test layer ([testing.md](testing.md)) runs on GitHub for the lanes a change touches, on a pull request and on a
push to `main`. Releases run on a push to `main`; everything that needs the Mac is dispatched by hand.

Until 2026-12-09 nothing but the release ran on its own, to save Actions minutes, and the checks were left to
whoever pushed. A check that depends on being remembered is skipped sooner or later, so the checks moved back to
GitHub; the minutes are kept down by running only the touched lanes and by the self-hosted Linux runner (below).

## What runs on GitHub

| Workflow | When | What it does |
| --- | --- | --- |
| `ci.yml` | A pull request and a push to `main`: the lanes the change touches. Weekly on `main` and on dispatch: every lane (`-f affected=true` on a dispatch for only the branch's lanes) | The table below |
| `desktop.yml` | A pull request or a push to `main` that touches `apps/pwa/desktop/`, weekly, on dispatch, and from `release.yml` | Clippy and the Tauri build for Windows and Linux. The Linux half also runs in `ci.yml` (`desktop`) on every change that can break it |
| `release.yml` | Push to `main` | release-please opens the release PRs; merging one builds and publishes that component. The server's (with the web app, linked to it at one version): the broker and web images for `linux/amd64` and `linux/arm64` on GHCR, each signed with cosign keyless and given a signed SPDX SBOM ([run-a-broker.md](../product/infrastructure/run-a-broker.md#released-images)). The daemon's: GoReleaser builds every `daemon-<os>-<arch>` and `checksums.txt` into Cloudflare R2 (`daemon/v<version>/`, `daemon/latest/`), onto its GitHub release and into a workflow artifact, the darwin binaries Developer ID signed and notarized when the certificate secrets are set; the release manifest is signed offline ([infrastructure/updates.md](../product/infrastructure/updates.md#signed-macos-binaries)). The Apple one: on the self-hosted Mac, the Mac app archived, signed with the Developer ID in a keychain the job makes and deletes, notarized and stapled, in a DMG signed, notarized and stapled the same way, uploaded to the `apple` release (`apps/apple/mac-release.sh`); nothing opens the app. Its secrets: `APPLE_DEVELOPER_ID_P12_BASE64`, `APPLE_DEVELOPER_ID_P12_PASSWORD`, `APPLE_TEAM_ID` and the `ASC_*` key |
| `cache-cleanup.yml` | A pull request closes | Deletes that pull request's caches, which nothing can read any more |

`ci.yml`'s jobs. `changes` always runs: the structure check, the docs check, the lanes
(`tools/affected/affected.sh`, [development.md](development.md#ci)) and the runner. Every other job runs only when
its lane is touched (`formal` only on the weekly run and a dispatch), and `summary` is the one check to require: it fails when any job failed and passes over the
skipped ones.

| Job | Lane | Runs |
| --- | --- | --- |
| `proto` | proto, rust | `buf lint`, `buf breaking` against a pull request's base, and the generated-code check (`mise run gen:verify`, [development.md](development.md#generated-code)). The rust lane runs it too, because a change to the core changes the Swift bindings |
| `go` | go | Lint, build and the unit and property tests of the four Go modules (`mise run //<module>:check`, with the daemon's GoReleaser config check), then `govulncheck` |
| `go-integration` | go | `mise run integration`: the Go tests that need Postgres |
| `rust` | rust | Lint and the tests of the client core, `cargo deny`, and the wasm build |
| `desktop` | desktop (the core, the web app, the shell, `tools/`) | Clippy on the Tauri shell, the wasm core, then the shell's Linux build packaged as a `.deb` (`pnpm --filter desktop build --bundles deb`), with WebKitGTK installed on GitHub's runner. The AppImage, rpm and Windows packages stay in `desktop.yml` |
| `ts` | ts | Lint, type-check and the Vitest tests of the web app and its packages; the landing page; the repo's own checks and their tests; the web app's build |
| `python` | python | ruff and pytest for the sidecar |
| `e2e-go` | e2e, unless only the web side changed | `mise run e2e:go`. On GitHub's runner it first deletes the image's Android, .NET, Haskell and CodeQL: a cold mise cache (any change to `mise.toml`) installs every tool from scratch, and with the suite's Go builds that filled the disk. It caches the daemon's pinned Postgres (`~/.cache/app-daemon`, keyed on `worker/daemon/records/binaries.go`), so the fleet test that runs it fetches it from Maven Central once a pin, not every run |
| `e2e-web` | e2e | `mise run e2e:web` |
| `e2e-full` | The weekly run only, in place of the two above | `mise run e2e:openapi`: both suites under the OpenAPI check, then every operation of the spec must have been driven ([openapi.md](openapi.md)); it frees disk as `e2e-go` does |
| `formal` | The weekly run and a dispatch, whatever the lanes | `mise run formal`, the one job that installs Java (pinned on the task, not in `[tools]`): TLC over every checked model; each `.cfg` must pass and each `.before.cfg` must fail with a violation ([formal/README.md](formal/README.md#running-them)) |

A run on `main` is never cancelled by the next push: each push is compared with the push before it, so a cancelled
run would leave its lanes unchecked. A new push to a pull request replaces that pull request's run.

Manual only (`workflow_dispatch`), because they need the Mac:

| Workflow | What it does |
| --- | --- |
| `testflight.yml` | Signed iPhone build on the self-hosted Mac, uploaded to TestFlight. Only the fallback when Xcode Cloud is down or out of hours: it refuses a commit Xcode Cloud is building or has uploaded |
| `apple.yml` | The e2e UI tests on the self-hosted Mac; pass `only` for the test classes a change touches. `-f build_only=true` only compiles the iPhone and Mac apps and their tests: no simulator run, and no app is opened (the Mac app's compile check). `-f mac_pictures=true` takes only the Mac app's pictures, with agent-desktop in the background (see below); they are in the `mac-pictures` artifact. `-f lint=true` only runs the `swift format` check and SwiftLint over the hand-written Swift (`mise run //apps/apple:lint`), then regenerates the Swift wire types and fails if they differ from what is committed (`mise run //apps/apple:gen:verify`): nothing is built. `-f unit=true` only runs the unit tests (`mise run //apps/apple:test`, `swift test` in the Shared package): no simulator and no app. With `-f pad=true`, `only` filters the iPad run too |

Xcode Cloud is the one other automatic build. It builds the iPhone app on Apple's machines and the team's free compute
hours: on every push to `main` that touches the app or the core it archives the app and hands it to internal
TestFlight. Its workflow lives in App Store Connect, not in this repo; the repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

After a merge that touches the app, do nothing to ship it: the build shows up as the commit status `App | TestFlight`
and reaches TestFlight in about ten minutes. Never dispatch `testflight.yml` for a commit Xcode Cloud has; two uploads
of one merge only produce duplicate builds.

Apple jobs run on `[self-hosted, macOS, ARM64]` only.

## The Mac app's pictures

The self-hosted Mac is its owner's own computer, so nothing may take its screen: no run there brings an app forward,
moves the pointer, sends keys or records the screen.

- Never run the Mac app's XCUITests (`MacUITests`, which includes `MacShotsTests`) on the self-hosted Mac. XCUITest
  on macOS holds the real mouse and keyboard for the whole run and saves a recording of the whole screen in its
  result bundle. They are for Xcode Cloud only. `apple.yml` has no input that starts them. Xcode Cloud's workflow
  has no Test action for `AppMac` today (it reports only `App | TestFlight`), so they wait for one, and what they
  check is checked by hand on the owner's Mac meanwhile ([gaps.md](gaps.md), The Apple apps' unrun tests).
- Pictures of the Mac app come from `gh workflow run apple.yml --ref <branch> -f mac_pictures=true`. It builds the
  Mac app, starts it with `open -g` (in the background, never activated) against brokers from the `e2e/go` stack, and
  runs `e2e/apple/mac_pictures.py`: every step is an [agent-desktop](https://github.com/vercel-labs/agent-desktop)
  accessibility action on a ref (`find`, `click`, `set-value`), and each picture is `agent-desktop screenshot` of the
  app's own window. The script refuses `--headed`, `--activate`, `press` and anything else that would take focus or
  input, opens no menus, and quits the app when it is done. Every board is taken twice, in dark and then in light
  (the app started with `E2E_APPEARANCE=dark` or `light`). For the Settings window it starts the app with
  `E2E_SETTINGS=1`, and for the menu bar's panel with `E2E_MENU_BAR_WINDOW=1`, which a Debug build reads to open that
  window at launch (the panel's content in a plain window of the app's own: the run never clicks the status item).
  The menu bar icon and the Dock badge are drawn by the system outside the app's windows, so no picture takes them.
- agent-desktop needs Accessibility and Screen Recording for the process that starts it. The run reads both with
  `agent-desktop permissions` (which never prompts) before it builds, and stops without opening anything when one is
  missing. Never ask for them from a run (`permissions --request` and `--guide` put a dialog on the owner's screen).
  The Actions runner does not have them (2026-11-29), so today the pictures are taken from a shell on the Mac that
  does: `e2e/apple/mac-pictures.sh <folder>` builds the Mac app, starts Postgres and the stack, runs the same script
  and stops what it started.
- The `mac-pictures` artifact holds only the named PNGs of the app's windows (`M<board>.png` in dark,
  `M<board>-light.png` in light, a sheet or second window with `-2`), the accessibility trees of those windows, and
  the run's notes. Never upload a recording or a capture of the whole screen from this Mac.
- The pictures' build has its own bundle ID (`<prefix>.e2e`, from `TUIST_MAC_BUNDLE_SUFFIX` in `mac-pictures.sh` and
  the `mac_pictures` mode), so it runs in its own sandbox container: a run never reads or writes the server, session
  or cache of the app in Applications, and that app can stay open during a run. Runs before 2026-11-30 used the
  app's own ID and left a test broker as its saved server; `apps/apple/mac-install.sh --forget` clears that.
- A window is only offered through accessibility while the Mac is awake. `mac-pictures.sh` runs the script under
  `caffeinate -i` so the Mac does not fall asleep halfway (it does not wake the display), and `notes.txt` times every
  line and says whether the display slept or the screen was locked at the start and at each skipped board. When the
  window does not answer within 20 s of the app starting, the notes say so and a two-second `sample` of the app's
  process (text, `slow-<seconds>.txt`) is kept beside the pictures; the step then waits up to 160 s more.

## Where a Linux job runs

Every Linux job of `ci.yml` runs on a self-hosted Linux runner when one is online and on a GitHub-hosted runner
otherwise, so it has to work on both. The `changes` job lists the repository's runners with `RUNNER_STATUS_TOKEN`, a
token with the repository permission Administration: read (`GITHUB_TOKEN` cannot list runners). Without the secret,
or when the call fails, the answer is GitHub's runners and the run goes on. A fork's pull request gets no secrets, so
it never runs code on the server.

- A step that only GitHub's image needs (apt packages, the AppArmor switch for bubblewrap, Playwright's Chromium,
  the Actions cache for Go) is guarded by `runner.environment == 'github-hosted'`. The server keeps its own Go and
  cargo caches, bubblewrap and a Chromium for Playwright.
- The server needs Docker with compose, `mise`, bubblewrap and unprivileged user namespaces allowed, and the
  libraries the desktop shell links: `libwebkit2gtk-4.1-dev`, `libappindicator3-dev`, `librsvg2-dev`, `patchelf`.
  Runs use fresh ports and a database each, so two runs, or a run beside an agent's own tests, do not collide.
- Two runners are registered on the server (`zeus-server`, `zeus-server-2`, labels `self-hosted, Linux, X64, zeus`),
  but the secret is not set yet: until it is, every Linux job uses hosted minutes ([gaps.md](gaps.md)).

Only what needs a Mac or an iPhone runs on Apple's side (Xcode Cloud, or the self-hosted Mac). No GitHub-hosted macOS
runners.

## Self-hosted runners and forks

A pull request runs the workflow files of its own head, so a pull request from a fork can rewrite a workflow to run
on `[self-hosted, macOS, ARM64]` or `zeus` and run anything there, as the account the runner runs as. Picking GitHub's
runners for forks in the workflow does not help: the fork controls that line too. So every self-hosted runner of this
repository, on the Mac and on the server, has a pre-job hook that GitHub runs before any step of every job:

- `tools/runner/job-guard.sh` lets a job through on `push`, `workflow_dispatch`, `schedule`, `merge_group` and
  `release`, and on a pull request event only when the pull request's head is a branch of this repository. A fork's
  pull request, one whose fork was deleted, one whose payload cannot be read, and every other event fail at "Set up
  job" with "This self-hosted runner runs only this repository's own branches", before anything is checked out. It
  reads the event payload with `python3`.
- `mise run runner:guard <runner folder>...` (`tools/runner/install-guard.sh`) copies the guard to
  `~/.local/share/actions-runner-guard/` (GitHub wants it outside the runner's folder), sets
  `ACTIONS_RUNNER_HOOK_JOB_STARTED` in each folder's `.env`, and checks that the copy refuses a fork's pull request.
  Restart the runner afterwards: it reads `.env` only when it starts. On the server:
  `mise run runner:guard ~/actions-runner/zeus ~/actions-runner/zeus-2`, then
  `systemctl --user restart actions-runner-zeus actions-runner-zeus-2`. On the Mac, from a checkout:
  `mise run runner:guard ~/actions-runner ~/actions-runner-2`, then `./svc.sh stop && ./svc.sh start` in each folder.
- A new runner gets the guard before it takes its first job. All four runners have it since 2026-12-14 (the server's
  two and the Mac's two); a job's "Set up runner" log says "A job started hook has been configured".

A collaborator's branch passes the guard: anyone who can push to this repository can already run code on its
runners. GitHub's own runners are untouched by the guard, and a fork's pull request still runs there when its run is
approved ([public-release.md](public-release.md#settings)).

## Before you push

GitHub checks the change, but a red run costs a round trip, so run the fast layers first: `mise run affected`, then
`mise run //<lane>:check` for each lane touched (lint, build and unit tests). The git hooks do part of it: pre-commit
runs the formatters and fast linters for the staged files' languages, and pre-push runs the structure check
(`mise run structure`, [structure.md](structure.md)), the docs check and the full linters for the languages the
branch touched ([development.md](development.md), Lint and format). The end-to-end suites are slow: run the tests of
the feature you changed and leave the rest to GitHub.

| Change | What to run |
| --- | --- |
| Docs, comments, copy, CI config | Nothing |
| `shared/`, `project/`, `broker/`, `worker/daemon/` | `mise run //<module>:check`; `mise run //<module>:integration` when the change touches the database; the end-to-end tests of that feature: `cd e2e/go && go test -count=1 ./inbox ./threads` (one folder per feature), or some of them with `-run 'TestA\|TestB'` |
| A change made for speed | The same, plus `mise run perf` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| A change made for how smoothly the iPhone app scrolls | `gh workflow run apple.yml --ref <branch> -f only=AppUITests/ScrollSpeedTests` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| `apps/shared/` | `mise run //apps/shared:check` |
| `apps/pwa/packages/`, `apps/pwa/app/` | `mise run //apps/pwa:check`; the specs for those screens: `pnpm --filter e2e-web e2e -- --grep "<title>"`, after `pnpm --filter @app/client wasm` and `pnpm --filter client build` when core or app code changed |
| `worker/sandbox/`, `tools/` | `mise run //worker/sandbox:check`, `mise run //tools:check` |
| `apps/landing/` | `pnpm --filter landing build`, then look at both pages (`/`, `/team`) at phone and desktop widths (`pnpm --filter landing preview`). It has no tests: it is a static site with no flows |
| `apps/apple/`, `apps/shared/client-core`, `apps/shared/ffi` | `mise run //apps/apple:test` (the unit tests; also `-f unit=true` on the Mac runner), then `gh workflow run apple.yml --ref <branch> -f only=AppUITests/<Class>` for the classes that drive the change: GitHub does not run the Apple tests on its own |
| `proto/`, the interaction contract, the event log, auth, migrations that touch many tables | Nothing more by hand on Linux: GitHub runs every lane. The iPhone suite on the Mac |

- The Mac has 18 GB of memory: the iPhone suite runs on one simulator. Add `-f pad=true` only when the change
  touches the iPad; the iPad tests run on a 13-inch iPad, the width the three-column layout needs. A change to the
  Mac app is checked with `-f build_only=true` (it compiles, nothing opens) and
  `-f mac_pictures=true`; its UI tests run on Xcode Cloud.
- After a failure, re-run only the failing tests.
- Say in the pull request which tests you ran by hand; the run on GitHub shows the rest.
