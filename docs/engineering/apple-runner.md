# Apple CI runner

Apple workflows (`apple.yml`, `testflight.yml`) run only on a self-hosted Mac registered with the labels
`self-hosted, macOS, ARM64`. GitHub-hosted macOS runners are never used. `apple.yml` runs only when dispatched, with
`only` set to the test classes a change touches (`docs/engineering/ci.md`); `testflight.yml` builds and uploads only when
dispatched (Xcode Cloud uploads merges to `main`).

**Every runner on the Mac has the fork guard as its pre-job hook** ([ci.md](ci.md#self-hosted-runners-and-forks)).
A pull request from a fork can add its own workflow with these labels; the guard fails such a job before any step
runs, so nothing from outside this repository's branches runs on the Mac. Install it before a new runner takes a job.

## The Mac

- Apple silicon with the current Xcode and at least one iOS Simulator runtime (the workflow picks the newest iPhone and
  iPad). Without a simulator runtime only the Mac app builds.
- Homebrew (the workflow installs `postgresql@17`) and mise (installed by `jdx/mise-action`).
- The GitHub Actions runner installed as a service from the repository's Settings, Actions, Runners page. The service
  starts without a locale, so the workflow sets `LANG` and `LC_ALL` and creates Postgres with `--no-locale`.

### Two runners on one Mac

A second runner on the same Mac lets the iPhone and the desktop runs go side by side. It is a second copy of the runner
in its own folder (`~/actions-runner-2`), with the same labels and a name ending in `-2`. Each runner has its own work
folder and `RUNNER_TEMP`, Postgres takes a free port, and the `-2` runner takes the next simulator. No run takes the
mouse, the keyboard or the screen ([ci.md](ci.md), The Mac app's pictures). The Mac has 18 GB of memory: if it starts swapping, stop
the second runner.

## What a run does

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `apps/shared/` and `proto/`).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app and the Mac app for testing.
3. Starts Postgres on a free port and the `e2e/go` web stack.
4. Runs the UI tests on one iPhone simulator (each test has its own broker; the Mac's 18 GB of memory doesn't fit parallel clones), then, when
   asked with `pad`, `DeskTests`, `WideTests` and `LiveScreenTests` on the iPad simulator. The simulator outlives runs, so the step first boots it
   without a window (`simctl bootstatus -b`), then removes the last run's app and its data. A run warns when the app
   could not be removed or its data is still there: the first test would then start on the last run's chat.
5. Uploads result bundles and logs as the `xcresults` artifact for five days.

## Inputs (manual runs)

`apple.yml` can also be called from another workflow (`workflow_call`), with none of these inputs; nothing calls it yet.

| Input | Effect |
| --- | --- |
| `only` | `-only-testing` filter for the iPhone run and, with `pad`, the iPad run, e.g. `AppUITests/InboxTests`. Without it the iPad runs `DeskTests`, `WideTests` and `LiveScreenTests` |
| `shots` | Captures the design-review screenshots instead of running the tests (`shots` artifact); serial, one simulator |
| `pad` | Also runs the iPad tests, or the iPad screenshots with `shots`. Without it only the iPhone suite runs |
| `build_only` | Only compiles the iPhone and Mac apps and their tests. No simulator run, no tests, nothing opens |
| `mac_pictures` | Only the Mac app's pictures, every board in dark and in light, taken with agent-desktop while the app stays in the background (`mac-pictures` artifact). The Mac app's UI tests never run here: they would take the mouse and keyboard |
| `lint` | Only the `swift format` check and SwiftLint over the hand-written Swift (`mise run //apps/apple:lint`). Nothing is built and no app opens |
| `unit` | Only the unit tests: `swift test` in the Shared package (`mise run //apps/apple:test`). No simulator, no UI test, and no app opens |

Simulator runs are headless and leave the Mac's screen alone. Dispatch a run about ten seconds after pushing, or it
can start on the previous commit.
