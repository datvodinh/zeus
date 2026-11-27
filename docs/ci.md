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
| `apple.yml` | The iPhone e2e UI tests and screenshots on Xcode Cloud, started from the server's runner; pass `only` for the test classes a change touches ([xcode-cloud.md](xcode-cloud.md)) |
| `desktop.yml` | Tauri builds for Windows and Linux; `release.yml` also calls it when a desktop release is cut |

Xcode Cloud is the one other automatic build. It builds the iPhone app on Apple's machines and the team's free compute
hours: on every push to `main` that touches the app or the core it archives the app and hands it to internal
TestFlight. Its workflow lives in App Store Connect, not in this repo; the repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

After a merge that touches the app, do nothing to ship it: the build shows up as the commit status `App | TestFlight`
and reaches TestFlight in about ten minutes.

No GitHub-hosted macOS runners and no Mac runner. Apple builds, tests and uploads run on Xcode Cloud only.

## Before you push

Run the checks for the lanes you touched (`mise run affected`, then `mise run //<lane>:check`). Decide from the change
whether it needs an end-to-end run at all, then run only the affected tests.

| Change | What to run |
| --- | --- |
| Docs, comments, copy, CI config | Nothing |
| `services/`, `e2e/go/` | The Go tests for that feature: `cd e2e/go && go test -count=1 -run 'TestA\|TestB' .` |
| `packages/`, `apps/client/` | The specs for those screens: `pnpm --filter e2e-web e2e -- --grep "<title>"`, after `pnpm --filter @app/client wasm` and `pnpm --filter client build` when core or app code changed |
| `apps/apple/`, `crates/client-core`, `crates/ffi` | `gh workflow run apple.yml --ref <branch> -f only="<Class> <Class>/<test>"` for the classes that drive the change |
| `proto/`, `contract/`, the event log, auth, migrations that touch many tables | The full suite: `mise run e2e`, plus the iPhone suite on Xcode Cloud |

- The iPhone suite runs on one simulator on Xcode Cloud, which counts against the team's monthly compute hours: name
  the classes. iPad and Mac UI tests are not run (iPhone only).
- After a failure, re-run only the failing tests.
- Say in the pull request which tests ran.
