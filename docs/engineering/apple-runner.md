# Apple CI runner

The Apple workflows (`apple.yml`, `testflight.yml` and the `apple` job of `release.yml`) run on GitHub's standard
macOS runners with the `xcode-27` image (macOS 27, Xcode 27 and its simulators). They are free because the repository
is public. Only standard runners are used: `xcode-27-xlarge` and the other larger runners are billed. A free account
runs at most five macOS jobs at once. `apple.yml` holds at most four of them, in four lanes shared by every run, so
the fifth is free for a release; a test job waits when its lane is busy ([ci.md](ci.md)).

`apple.yml` runs on every pull request that touches the Apple apps, the core, the wire types, `e2e/apple` or the web
stack the UI tests start (`e2e/go/webstack`): `lint`, `unit` and `build` (with the iPhone UI tests). A pull request runs
`build` in six parts, each with every sixth test class by name, since one runner takes over an hour for the
whole suite; with `lint` and `unit` that is eight jobs, two to a lane. A dispatch runs one `build`, on the lane its
run number ends in. A fork's
pull request runs it once its run is approved, with no secrets: none of its jobs use one. A dispatch runs a single
part (below). `testflight.yml` builds and uploads when a release calls it, or when dispatched.

## What a run does

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `apps/shared/` and `proto/`).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app and the Mac app for testing.
3. Installs Postgres and OpenBao with Homebrew (the runner has no Docker for `e2e/compose.yaml`), starts Postgres on
   a free port and OpenBao in dev mode on 127.0.0.1:8210 with the stack's dev token, and starts the `e2e/go` web stack.
4. Runs the UI tests on one iPhone simulator (each test has its own broker), then, when asked with `pad`,
   `DeskTests`, `WideTests` and `LiveScreenTests` on a 13-inch iPad simulator. The step first boots the simulator
   without a window (`simctl bootstatus -b`) and removes any earlier install of the app.
5. Uploads result bundles and logs as the `xcresults-<part>` artifact for five days (`xcresults-0` for a dispatch).

## Inputs (manual runs)

`gh workflow run apple.yml --ref <branch>` with no input runs the three jobs, with the whole suite in one `build`. Each input below
narrows it. `apple.yml` can also be called from another workflow (`workflow_call`); nothing calls it yet.

| Input | Effect |
| --- | --- |
| `only` | `-only-testing` filter for the iPhone run and, with `pad`, the iPad run, e.g. `AppUITests/InboxTests`. Without it the iPad runs `DeskTests`, `WideTests` and `LiveScreenTests` |
| `shots` | Captures the design-review screenshots instead of running the tests (`shots` artifact); serial, one simulator. A pictures test gets 15 minutes instead of four: it walks a dozen boards, slowly on a hosted runner |
| `pad` | Also runs the iPad tests, or the iPad screenshots with `shots`. Without it only the iPhone suite runs |
| `build_only` | Only compiles the iPhone and Mac apps and their tests. No simulator run, no tests |
| `mac_pictures` | Only the Mac app's pictures, every board in dark and in light, taken with agent-desktop while the app stays in the background (`mac-pictures` artifact). The run installs agent-desktop when the runner lacks it and sets the display to 1920 by 1080 (a hosted runner starts at 1024 by 768, where the window loses its sidebar). It needs Accessibility and Screen Recording for the runner's process and stops before building when either is missing |
| `lint` | Only the `swift format` check and SwiftLint over the hand-written Swift (`mise run //apps/apple:lint`), then the Swift wire types against `proto/` (`mise run //apps/apple:gen:verify`). Nothing is built |
| `unit` | Only the unit tests: `swift test` in the Shared package (`mise run //apps/apple:test`). No simulator and no UI test |

Dispatch a run about ten seconds after pushing, or it can start on the previous commit.

## Signing

`testflight.yml` and the `apple` job of `release.yml` sign with the certificates and keys in the repository's Actions
secrets (`APPLE_DIST_P12_*`, `APPLE_PROFILE_*`, `APPLE_DEVELOPER_ID_P12_*`, `APPLE_TEAM_ID`, `ASC_*`). Each job writes
them to its own temporary folder, imports the certificate into a keychain it makes for the run and deletes both at
the end. GitHub gives no secret to a workflow started by a fork's pull request, and both workflows start only from a
dispatch or a push to `main`.
