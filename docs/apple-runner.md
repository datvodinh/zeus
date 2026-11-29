# Apple CI runner

Apple workflows (`apple.yml`, `testflight.yml`) run only on a self-hosted Mac registered with the labels
`self-hosted, macOS, ARM64`. GitHub-hosted macOS runners are never used. `apple.yml` runs only when dispatched, with
`only` set to the test classes a change touches (`docs/ci.md`); `testflight.yml` builds and uploads only when
dispatched (Xcode Cloud uploads merges to `main`).

## The Mac

- Apple silicon with the current Xcode and at least one iOS Simulator runtime (the workflow picks the newest iPhone and
  iPad). Without a simulator runtime only the Mac app builds.
- Homebrew (the workflow installs `postgresql@17`) and mise (installed by `jdx/mise-action`).
- The GitHub Actions runner installed as a service from the repository's Settings, Actions, Runners page. The service
  starts without a locale, so the workflow sets `LANG` and `LC_ALL` and creates Postgres with `--no-locale`.

### Two runners on one Mac

A second runner on the same Mac lets the iPhone and the desktop runs go side by side. It is a second copy of the runner
in its own folder (`~/actions-runner-2`), with the same labels and a name ending in `-2`. Each runner has its own work
folder and `RUNNER_TEMP`, Postgres takes a free port, and the `-2` runner takes the next simulator. Runs with `mac` still
take the mouse and keyboard, so only one of those at a time. The Mac has 18 GB of memory: if it starts swapping, stop
the second runner.

## What a run does

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `crates/`, `Cargo.lock`, `proto/`).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app and the Mac app for testing.
3. Starts Postgres on a free port, a LiveKit server (built from its tag, cached) and the `e2e/go` web stack.
4. Runs the UI tests on one iPhone simulator (each test has its own broker; the Mac's 18 GB of memory doesn't fit parallel clones), then, when
   asked with `pad`, `WideTests` and `LiveScreenTests` on the iPad simulator.
5. Uploads result bundles and logs as the `xcresults` artifact for five days.

## Inputs (manual runs)

| Input | Effect |
| --- | --- |
| `only` | `-only-testing` filter for the iPhone run, e.g. `AppUITests/InboxTests` |
| `shots` | Captures the design-review screenshots instead of running the tests (`shots` artifact); serial, one simulator |
| `pad` | Also runs the iPad tests, or the iPad screenshots with `shots`. Without it only the iPhone suite runs |
| `mac` | Also runs the Mac app's UI tests. They take over the Mac's mouse and keyboard, so leave it off on a Mac someone is using |

Simulator runs are headless and leave the Mac's screen alone. Dispatch a run about ten seconds after pushing, or it
can start on the previous commit.
