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
| `ci.yml` | Lint, type-check, build and the generated-code check for the affected lanes |
| `testflight.yml` | Signed iPhone build on the self-hosted Mac, uploaded to TestFlight. Only the fallback when Xcode Cloud is down or out of hours: it refuses a commit Xcode Cloud is building or has uploaded |
| `apple.yml` | The e2e UI tests on the self-hosted Mac; pass `only` for the test classes a change touches. `-f build_only=true` only compiles the iPhone and Mac apps and their tests: no simulator run, and no app is opened (the Mac app's compile check). `-f mac_shots=true` runs only the Mac window pictures (`MacUITests/MacShotsTests`): the Mac app opens on that Mac and the tests hold its mouse and keyboard for about 10 minutes, so run it only when its owner said so; the pictures are in the `shots` artifact under `mac/` |
| `desktop.yml` | Tauri builds for Windows and Linux; `release.yml` also calls it when a desktop release is cut |

Xcode Cloud is the one other automatic build. It builds the iPhone app on Apple's machines and the team's free compute
hours: on every push to `main` that touches the app or the core it archives the app and hands it to internal
TestFlight. Its workflow lives in App Store Connect, not in this repo; the repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

After a merge that touches the app, do nothing to ship it: the build shows up as the commit status `App | TestFlight`
and reaches TestFlight in about ten minutes. Never dispatch `testflight.yml` for a commit Xcode Cloud has; two uploads
of one merge only produce duplicate builds.

No GitHub-hosted macOS runners. Apple jobs run on `[self-hosted, macOS, ARM64]` only.

## Where runs go

Only what needs a Mac or an iPhone runs on Apple's side (Xcode Cloud, or the self-hosted Mac). Everything that runs
on Linux runs on the Linux server: lint, type checks, builds, `mise run e2e:go`, `mise run e2e:web`, and above all
the long ones (a full suite, a long build). An agent in a cloud session sends those to the server too, in its own
`git worktree` so the checkout there is untouched; the cloud session is the fallback when the server is unreachable.

## Before you push

Run the checks for the lanes you touched (`mise run affected`, then `mise run //<lane>:check`). The pre-push hook
runs the structure check on every push (`mise run structure`, [structure.md](structure.md)). Decide from the change
whether it needs an end-to-end run at all, then run only the affected tests.

| Change | What to run |
| --- | --- |
| Docs, comments, copy, CI config | Nothing |
| `services/`, `e2e/go/` | The Go tests for that feature: `cd e2e/go && go test -count=1 ./inbox ./threads` (one folder per feature), or some of them with `-run 'TestA\|TestB'` |
| `packages/`, `apps/client/` | The specs for those screens: `pnpm --filter e2e-web e2e -- --grep "<title>"`, after `pnpm --filter @app/client wasm` and `pnpm --filter client build` when core or app code changed |
| `apps/apple/`, `crates/client-core`, `crates/ffi` | `gh workflow run apple.yml --ref <branch> -f only=AppUITests/<Class>` for the classes that drive the change |
| `proto/`, `contract/`, the event log, auth, migrations that touch many tables | The full suite: `mise run e2e`, plus the iPhone suite on the Mac |

- The Mac has 18 GB of memory: the iPhone suite runs on one simulator. Add `-f pad=true` or `-f mac=true` only when
  the change touches the iPad or the Mac app.
- After a failure, re-run only the failing tests.
- Say in the pull request which tests ran.
