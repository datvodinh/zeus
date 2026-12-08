# CI and tests

Pull requests and merges run only release and deploy. Checks and end-to-end tests run on the agent's own machine
before it pushes, and only the ones the change touches.

## What runs on GitHub

Only release and deploy run on their own:

| Workflow | When |
| --- | --- |
| `release.yml` | Push to `main`: release-please opens the release PRs; merging one builds and publishes that component |

Everything else is manual only (`workflow_dispatch`) and never runs on a pull request or a merge:

| Workflow | What it does |
| --- | --- |
| `ci.yml` | Lint, type-check, build and the generated-code check for every Linux lane (`-f affected=true` for only the lanes the branch touched) |
| `testflight.yml` | Signed iPhone build on the self-hosted Mac, uploaded to TestFlight. Only the fallback when Xcode Cloud is down or out of hours: it refuses a commit Xcode Cloud is building or has uploaded |
| `apple.yml` | The e2e UI tests on the self-hosted Mac; pass `only` for the test classes a change touches. `-f build_only=true` only compiles the iPhone and Mac apps and their tests: no simulator run, and no app is opened (the Mac app's compile check). `-f mac_pictures=true` takes only the Mac app's pictures, with agent-desktop in the background (see below); they are in the `mac-pictures` artifact. `-f lint=true` only runs the `swift format` check and SwiftLint over the hand-written Swift (`mise run //apps/apple:lint`): nothing is built |
| `desktop.yml` | Tauri builds for Windows and Linux; `release.yml` also calls it when a desktop release is cut |

Xcode Cloud is the one other automatic build. It builds the iPhone app on Apple's machines and the team's free compute
hours: on every push to `main` that touches the app or the core it archives the app and hands it to internal
TestFlight. Its workflow lives in App Store Connect, not in this repo; the repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

After a merge that touches the app, do nothing to ship it: the build shows up as the commit status `App | TestFlight`
and reaches TestFlight in about ten minutes. Never dispatch `testflight.yml` for a commit Xcode Cloud has; two uploads
of one merge only produce duplicate builds.

No GitHub-hosted macOS runners. Apple jobs run on `[self-hosted, macOS, ARM64]` only.

## The Mac app's pictures

The self-hosted Mac is its owner's own computer, so nothing may take its screen: no run there brings an app forward,
moves the pointer, sends keys or records the screen.

- Never run the Mac app's XCUITests (`MacUITests`, which includes `MacShotsTests`) on the self-hosted Mac. XCUITest
  on macOS holds the real mouse and keyboard for the whole run and saves a recording of the whole screen in its
  result bundle. They run on Xcode Cloud only. `apple.yml` has no input that starts them.
- Pictures of the Mac app come from `gh workflow run apple.yml --ref <branch> -f mac_pictures=true`. It builds the
  Mac app, starts it with `open -g` (in the background, never activated) against brokers from the `e2e/go` stack, and
  runs `e2e/apple/mac_pictures.py`: every step is an [agent-desktop](https://github.com/vercel-labs/agent-desktop)
  accessibility action on a ref (`find`, `click`, `set-value`), and each picture is `agent-desktop screenshot` of the
  app's own window. The script refuses `--headed`, `--activate`, `press` and anything else that would take focus or
  input, opens no menus, and quits the app when it is done.
- agent-desktop needs Accessibility and Screen Recording for the process that starts it. The run reads both with
  `agent-desktop permissions` (which never prompts) before it builds, and stops without opening anything when one is
  missing. Never ask for them from a run (`permissions --request` and `--guide` put a dialog on the owner's screen).
  The Actions runner does not have them (2026-11-29), so today the pictures are taken from a shell on the Mac that
  does: `e2e/apple/mac-pictures.sh <folder>` builds the Mac app, starts Postgres and the stack, runs the same script
  and stops what it started.
- The `mac-pictures` artifact holds only the named PNGs of the app's window (`M<board>.png`), the accessibility
  trees of that window, and the run's notes. Never upload a recording or a capture of the whole screen from this Mac.
- The pictures' build has its own bundle ID (`<prefix>.e2e`, from `TUIST_MAC_BUNDLE_SUFFIX` in `mac-pictures.sh` and
  the `mac_pictures` mode), so it runs in its own sandbox container: a run never reads or writes the server, session
  or cache of the app in Applications, and that app can stay open during a run. Runs before 2026-11-30 used the
  app's own ID and left a test broker as its saved server; `apps/apple/mac-install.sh --forget` clears that.
- A window is only offered through accessibility while the Mac is awake. `mac-pictures.sh` runs the script under
  `caffeinate -i` so the Mac does not fall asleep halfway (it does not wake the display), and `notes.txt` times every
  line and says whether the display slept or the screen was locked at the start and at each skipped board. When the
  window does not answer within 20 s of the app starting, the notes say so and a two-second `sample` of the app's
  process (text, `slow-<seconds>.txt`) is kept beside the pictures; the step then waits up to 160 s more.

## Where runs go

Only what needs a Mac or an iPhone runs on Apple's side (Xcode Cloud, or the self-hosted Mac). Everything that runs
on Linux runs on the Linux server: lint, type checks, builds, `mise run e2e:go`, `mise run e2e:web`, and above all
the long ones (a full suite, a long build). An agent in a cloud session sends those to the server too, in its own
`git worktree` so the checkout there is untouched; the cloud session is the fallback when the server is unreachable.

## Before you push

Run the checks for the lanes you touched (`mise run affected`, then `mise run //<lane>:check`). The git hooks do part of
it for you: pre-commit runs the formatters and fast linters for the staged files' languages, and pre-push runs the
structure check (`mise run structure`, [structure.md](structure.md)), the docs check and the full linters for the
languages the branch touched ([development.md](development.md), Lint and format). Decide from the change
whether it needs an end-to-end run at all, then run only the affected tests.

| Change | What to run |
| --- | --- |
| Docs, comments, copy, CI config | Nothing |
| `shared/`, `project/`, `broker/`, `worker/daemon/`, `e2e/go/` | The Go tests for that feature: `cd e2e/go && go test -count=1 ./inbox ./threads` (one folder per feature), or some of them with `-run 'TestA\|TestB'`. For a bug fix, also its property test: `mise run //<module>:props` ([property-tests.md](property-tests.md)) |
| A change made for speed | The same, plus `mise run perf` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| A change made for how smoothly the iPhone app scrolls | `gh workflow run apple.yml --ref <branch> -f only=AppUITests/ScrollSpeedTests` before and after, with the numbers in the pull request and in [performance.md](performance.md) |
| `apps/pwa/packages/`, `apps/pwa/app/` | The specs for those screens: `pnpm --filter e2e-web e2e -- --grep "<title>"`, after `pnpm --filter @app/client wasm` and `pnpm --filter client build` when core or app code changed |
| `apps/landing/` | `pnpm --filter landing build`, then look at both pages (`/`, `/team`) at phone and desktop widths (`pnpm --filter landing preview`). It has no end-to-end test: it is a static site with no flows |
| `apps/apple/`, `apps/shared/client-core`, `apps/shared/ffi` | `gh workflow run apple.yml --ref <branch> -f only=AppUITests/<Class>` for the classes that drive the change |
| `proto/`, the interaction contract, the event log, auth, migrations that touch many tables | The full suite: `mise run e2e`, plus the iPhone suite on the Mac |

- The Mac has 18 GB of memory: the iPhone suite runs on one simulator. Add `-f pad=true` only when the change
  touches the iPad; the iPad tests run on a 13-inch iPad, the width the three-column layout needs. A change to the
  Mac app is checked with `-f build_only=true` (it compiles, nothing opens) and
  `-f mac_pictures=true`; its UI tests run on Xcode Cloud.
- After a failure, re-run only the failing tests.
- Say in the pull request which tests ran.
