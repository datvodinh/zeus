# Apple CI runner

Apple workflows (`apple.yml`, `testflight.yml`) run only on a self-hosted Mac registered with the labels
`self-hosted, macOS, ARM64`. GitHub-hosted macOS runners are never used. `apple.yml` runs only when dispatched, with
`only` set to the test classes a change touches (`docs/ci.md`); `testflight.yml` builds and uploads only when
dispatched (Xcode Cloud uploads merges to `main`).

**Never register this runner on a public repository.** On a public repository anyone can open a pull request from a
fork that adds its own workflow with these labels, and GitHub would run it on the Mac as the signed-in user. The
runner belongs to the private repository only ([public-release.md](public-release.md)).

## Which runner a job picks

Every Apple job (`apple.yml`, `testflight.yml`, the `apple` job of `release.yml`) picks its runner from the
repository's visibility:

| Repository | Runner | Why |
| --- | --- | --- |
| Private | `[self-hosted, macOS, ARM64]` | Hosted macOS minutes are billed on private repositories and are never used |
| Public | `macos-latest` (GitHub's own) | Free on public repositories, a fresh machine for every job, and no outside code on a personal Mac |

The rule is one expression on `runs-on`. Anything but a clear "public" picks the self-hosted Mac, so a missing value
can never start a billed hosted job. The hosted path has **not run yet**: it cannot be tried while the repository is
private. Expect a first run to need fixes, most likely the Xcode version on GitHub's image and the simulator it
picks. `mac_pictures` needs Accessibility, which hosted runners do not grant, so the Mac app's pictures stay on the
owner's Mac.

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

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `crates/`, `Cargo.lock`, `proto/`).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app and the Mac app for testing.
3. Starts Postgres on a free port, a LiveKit server (built from its tag, cached) and the `e2e/go` web stack.
4. Runs the UI tests on one iPhone simulator (each test has its own broker; the Mac's 18 GB of memory doesn't fit parallel clones), then, when
   asked with `pad`, `WideTests` and `LiveScreenTests` on the iPad simulator. The simulator outlives runs, so the step first boots it
   without a window (`simctl bootstatus -b`), then removes the last run's app and its data. A run warns when the app
   could not be removed or its data is still there: the first test would then start on the last run's chat.
5. Uploads result bundles and logs as the `xcresults` artifact for five days.

## Inputs (manual runs)

| Input | Effect |
| --- | --- |
| `only` | `-only-testing` filter for the iPhone run, e.g. `AppUITests/InboxTests` |
| `shots` | Captures the design-review screenshots instead of running the tests (`shots` artifact); serial, one simulator |
| `pad` | Also runs the iPad tests, or the iPad screenshots with `shots`. Without it only the iPhone suite runs |
| `build_only` | Only compiles the iPhone and Mac apps and their tests. No simulator run, no tests, nothing opens |
| `mac_pictures` | Only the Mac app's pictures, taken with agent-desktop while the app stays in the background (`mac-pictures` artifact). The Mac app's UI tests never run here: they would take the mouse and keyboard |

Simulator runs are headless and leave the Mac's screen alone. Dispatch a run about ten seconds after pushing, or it
can start on the previous commit.
