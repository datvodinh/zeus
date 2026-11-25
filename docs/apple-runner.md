# Apple CI runner

Apple workflows (`apple.yml`, `testflight.yml`) run only on a self-hosted Mac registered with the labels
`self-hosted, macOS, ARM64`. GitHub-hosted macOS runners are never used.

Policy (see `docs/development.md`): the Mac's time is limited. Run only the Apple tests a change affects (`only`),
and run the iPhone suite on one simulator. The workflow still uses three clones and still runs on pull requests;
both are listed in `docs/gaps.md`.

## The Mac

- Apple silicon with the current Xcode and at least one iOS Simulator runtime (the workflow picks the newest iPhone and
  iPad). Without a simulator runtime only the Mac app builds.
- Homebrew (the workflow installs `postgresql@17`) and mise (installed by `jdx/mise-action`).
- The GitHub Actions runner installed as a service from the repository's Settings, Actions, Runners page. The service
  starts without a locale, so the workflow sets `LANG` and `LC_ALL` and creates Postgres with `--no-locale`.

## What a run does

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `crates/`, `Cargo.lock`, `proto/`).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app and the Mac app for testing.
3. Starts Postgres on port 54329, a LiveKit server (built from its tag, cached) and the `e2e/go` web stack.
4. Runs the UI tests on three clones of the iPhone simulator at once (each test has its own broker), then, when
   asked with `pad`, `WideTests` and `LiveScreenTests` on the iPad simulator.
5. Uploads result bundles and logs as the `xcresults` artifact for five days.

## Inputs (manual runs)

| Input | Effect |
| --- | --- |
| `only` | `-only-testing` filter for the iPhone run, e.g. `AppUITests/InboxTests` |
| `shots` | Captures the design-review screenshots instead of running the tests (`shots` artifact); serial, one simulator |
| `pad` | Also runs the iPad tests, or the iPad screenshots with `shots`. Pull requests run the iPhone suite only |
| `mac` | Also runs the Mac app's UI tests. They take over the Mac's mouse and keyboard, so leave it off on a Mac someone is using |

Simulator runs are headless and leave the Mac's screen alone. Dispatch a run about ten seconds after pushing, or it
can start on the previous commit.
