# Apple CI runner

The Apple workflows (`apple.yml`, `testflight.yml` and the `apple` job of `release.yml`) run on GitHub's standard
macOS runners with the `xcode-27` image (macOS 27, Xcode 27 and its simulators). They are free because the repository
is public. Only standard runners are used: `xcode-27-xlarge` and the other larger runners are billed. A free account
runs at most five macOS jobs at once. `apple.yml` holds at most four of them, in four lanes shared by every run, so
the fifth is free for a release; a test job waits when its lane is busy ([ci.md](ci.md)).

The daily run starts `apple.yml` with every UI test ([ci.md](ci.md#the-daily-run)). Otherwise it runs only for a
release whose Apple apps no Mac of ours has built: `mise run verify:github --start`
([ci.md](ci.md#one-run-before-a-release)). It is never started for a change, not for one test, a picture or a film either
([AGENTS.md](../../AGENTS.md)); what follows about other inputs is for when the owner asks for such a run. A release's run is `build_only`: it builds the apps, lints and runs the unit
tests in one macOS job, and it is all a release asks for. With no input a run also takes the UI tests of the change: a
branch against `main`, and on `main` everything since the last release. Its jobs:

- `plan`, on Linux, decides which UI tests run and in how many parts, and gives each macOS job the lane with the
  fewest jobs in it at that moment, so no job waits in one lane while another is empty.
- `build` runs lint and the unit tests (in its first part), compiles the iPhone/iPad app and the Mac app, and runs
  the iPhone UI tests. A change with the smoke set is one macOS job of about half an hour. Lint and the unit
  tests do not stop the build: a failure there fails the job at its last step, after the UI tests ran. The iPad's tests
  are a part of their own, stopped after an hour: its simulator can hang, and held the iPhone's results back for hours.
- `check` runs only with `lint` or `unit`.

None of its jobs use a secret. `testflight.yml` builds and uploads a released version's iPhone
app, only when the owner says so (`mise run testflight`, [development.md](development.md#testflight)).

## Which UI tests a run takes

The whole iPhone suite is about 200 minutes of tests on these runners (a test takes one to three minutes), and the
account has five Macs. So a run started by hand takes the classes the change touches, and the daily run the whole suite,
with `-f full=true`, in six parts.

`tools/affected/apple-tests.sh` reads the changed paths and prints the classes
(`git diff --name-only origin/main... | tools/affected/apple-tests.sh`):

| Changed path | Classes |
| --- | --- |
| A test file under `e2e/apple/Tests/` | The classes in that file |
| A helper under `e2e/apple/Tests/<folder>/` (no class of its own) | Every class in that folder |
| `apps/apple/App/Sources/Features/<Feature>/` | The classes named after the feature (`Chat` finds `ChatGestureTests`, `ChatLinesTests`), the ones in the test folder of that name, the extras the script lists for it (`MessagesTests` for `Chat`), and the smoke set |
| Anything else of the apple lane ([ci.md](ci.md#lanes)): shared Swift, the core, `proto/`, the test base classes, the web stack | The smoke set: `SignInTests`, `ProjectsTests`, `ChatTests`, `ThreadTests`, `SettingsTests`, about ten minutes |
| Docs (`*.md`) and the Shared package's unit tests | None: `build` only compiles |

The classes go six to a part, in at most four parts, and so do the names given with `only`. A change that can reach
any screen (the core's contract, the design system) gets a run with `full` instead. A new feature whose tests carry
another name gets a line in the script's `also` list.

A failed test runs once more in place (`-retry-tests-on-failure`, two iterations): on these runners most failures are
a slow simulator, and the other way to try again is the whole job, with its build and its boot. xcodebuild repeats
only a test that ended.

XCTest stops a test from inside the failing call (at any failure with `continueAfterFailure = false`, and always when
a tap or a query fails inside XCTest) and runs tearDown right there, where an `async` tearDown never starts. The test
then sat until its time (four minutes) was out, the runner started again, and the test got no second try. So the
tests stop themselves (`Stop`, in `e2e/apple/Tests/AppCase.swift`): `continueAfterFailure` stays on, the first
failure is held and told to XCTest in tearDown, the ones after it are dropped, the plain helpers (`see`, `tap`,
`gone`, `type`, `send`) do nothing more, and the throwing ones (`launch`, `eventually`, every broker call) end the
test. A failed check now costs about twenty seconds, and the test runs again in place (run 51111031297; the same
failed tap sat for four minutes in run 51100807096). A raw XCTest call after a failed check still runs, and fails
quietly after a few seconds, so a test waits and acts through the helpers. `StopTests` holds the rule.

A test that hangs for another reason, or whose runner dies, still gets no try in place. So the step reads the log
(`tools/affected/apple-again.sh`) and runs those tests once more by name; the part passes only when each of them
passes then. A test that failed twice, or more than three such tests, fails the part at
once. On a Mac the test brokers wait ten seconds, not two, before they call a silent computer offline
(`e2e/go/webstack`), since a stall of the runner would close a screen under a test. The second try's log and results
are `test-phone-again.log` and `phone-again.xcresult`. A test that takes over three minutes is still worth splitting.
In a helper every test calls, wait with a `guard ... else { break }` inside the loop: `for ... where` goes on asking
to the end of its range, and each query takes half a second there.

## What a run does

1. Builds the Rust core for iOS, the simulator and the Mac (cached by the hash of `apps/shared/` and `proto/`; on a
   miss it compiles through sccache, so crates that did not change come from the Actions cache).
2. Generates the Xcode project with Tuist and builds the iPhone/iPad app for testing, and in the first part the Mac
   app too: no iPhone test reads it, so the other parts leave it out.
3. Installs Postgres and OpenBao with Homebrew (the runner has no Docker for `e2e/compose.yaml`), starts Postgres on
   a free port and OpenBao in dev mode on 127.0.0.1:8210 with the stack's dev token, and starts the `e2e/go` web stack.
4. Runs the UI tests on one iPhone simulator (each test has its own broker), or, in the part that `pad` adds, `DeskTests`, `WideTests` and `LiveScreenTests` on an 11-inch iPad simulator, the size its design is drawn
   for. The step first boots the simulator without a window (`simctl bootstatus -b`) and removes any earlier install of
   the app; when the simulator dies before a test started, it is booted and tried once more. A cold boot takes six to
   seven minutes, and starting it earlier, behind the build or behind the stack's start, saves nothing: on the runner's
   three cores and 7 GB the build took 15 minutes instead of 5 in one try, and the stack's start 9 instead of 3 in the
   other (runs 49956881219 and 49966912564); in a third, behind Postgres, OpenBao and the stack, the Postgres step took
   six minutes instead of half of one (run 51111031297). Keeping the simulator between runs gains nothing either: once
   the Mac is warm, an erased simulator boots in 75 seconds and one unpacked from a saved copy in 74 (run 51100807096),
   so the minutes are the fresh Mac's and not the simulator's data.
5. Uploads result bundles and logs as the `xcresults-<part>` artifact for five days (`xcresults-1` for a run of one part).
   A failed test keeps its broker's log and each computer's, with the harness calls there, as the attachment
   `stack logs` in its result bundle (`AppCase.tearDown`, from the web stack's `GET /broker/{id}/logs`).

## Inputs (manual runs)

`gh workflow run apple.yml --ref <branch>` with no input tests the change, with lint and the unit tests. Only the daily run, a release and the
owner's word start one. Each input below asks for something else, and only `build_only`, `full` and the run with no input count for a release: the run's
title says which it was.

| Input | Effect |
| --- | --- |
| `full` | The whole iPhone suite in six parts |
| `only` | `-only-testing` filter, e.g. `AppUITests/InboxTests`: those tests on the iPhone, or with `pad` on the iPad alone. More than six names go to several Macs, in turn, so put the longest classes side by side in the list. With `mac_pictures`, the boards to take: the files in `e2e/apple/mac/flows/`, e.g. `desk settings` |
| `shots` | Captures the design-review screenshots, and films of what moves on the iPhone and, with `pad`, on the iPad (`e2e/apple/films.py`), instead of running the tests (`shots` artifact, a second part's in `shots-2`); serial, one simulator, with the photos allowed. A pictures test gets 15 minutes instead of four: it walks a dozen boards, slowly on a hosted runner. One that is lost with the simulator is taken a second time. The stack behind them lives 80 minutes, so take the iPhone's walks and films in more than one run (`only`) |
| `pad` | Also runs the iPad's own tests (`DeskTests`, `WideTests` and `LiveScreenTests`) as a part of their own, or its screenshots with `shots`. Without it only the iPhone suite runs |
| `build_only` | Compiles the iPhone and Mac apps and their tests, and runs lint and the unit tests. No simulator run, no UI test. What `mise run verify:github --start` asks for |
| `mac_pictures` | Only the Mac app's pictures, every board in dark and in light, taken with agent-desktop while the app stays in the background (`mac-pictures` artifact). The run installs agent-desktop when the runner lacks it and sets the display to 1920 by 1080 (a hosted runner starts at 1024 by 768, where the window loses its sidebar). It needs Accessibility and Screen Recording for the runner's process and stops before building when either is missing |
| `lint` | Only the `swift format` check and SwiftLint over the hand-written Swift (`mise run //apps/apple:lint`), then the Swift wire types against `proto/` (`mise run //apps/apple:gen:verify`). Nothing is built |
| `unit` | Only the unit tests: `swift test` in the Shared package (`mise run //apps/apple:test`). No simulator and no UI test |

Dispatch a run about ten seconds after pushing, or it can start on the previous commit.

## Signing

`testflight.yml` and the `apple` job of `release.yml` sign with the certificates and keys in the repository's Actions
secrets (`APPLE_DIST_P12_*`, `APPLE_PROFILE_*`, `APPLE_DEVELOPER_ID_P12_*`, `APPLE_TEAM_ID`, `ASC_*`). Each job writes
them to its own temporary folder, imports the certificate into a keychain it makes for the run and deletes both at
the end. Both workflows start only from a dispatch, which takes write access to this repository.
