# Apple builds and tests on Xcode Cloud

Everything Apple runs on Xcode Cloud, on Apple's machines and the team's free compute hours. No Mac of ours builds,
tests or uploads anything, and GitHub-hosted macOS runners are never used.

| Xcode Cloud workflow | Starts | Does |
| --- | --- | --- |
| TestFlight | Every push to `main` that touches the app or the core | Archives the iPhone app and hands it to internal TestFlight |
| UI tests | Only when `apple.yml` asks for it | Runs the end-to-end UI tests (`e2e/apple`) and the design-review screenshots on one iPhone simulator |
| Mac UI tests | Only when `apple.yml` asks for it, for a commit with `Apple-Platform: mac` | Builds the Mac app (scheme `AppMac`) and runs its UI tests and window screenshots on the build's own Mac |

The workflows live in App Store Connect (app "Zeus Agents"). The repo carries the scripts they run
(`apps/apple/ci_scripts/`) and the tool that starts and reads them (`tools/xcode-cloud/`).

## Running the UI tests

```sh
gh workflow run apple.yml --ref <branch> -f only="InboxTests AgentSignInTests/testCodex"
gh workflow run apple.yml --ref <branch> -f shots=true                      # every screenshot class
gh workflow run apple.yml --ref <branch> -f shots=true -f only=StatesShotsTests
```

Before `apple.yml` is on `main`, or to pick the tests in the commit itself, push a throwaway branch whose head commit
carries the trailers instead:

```sh
git commit --allow-empty -m "UI tests" -m "Apple-Tests: InboxTests" && git push origin HEAD:refs/heads/xc/inbox && git reset --hard HEAD~1
```

The Mac app runs the same way with one more trailer, which sends the commit to the "Mac UI tests" workflow. It is
a workflow of its own, so setting it up never touches the iPhone's. This is also how a Mac change is compiled before
its pull request:

```sh
git commit --allow-empty -m "Mac UI tests" -m "Apple-Platform: mac
Apple-Tests: MacShotsTests
Apple-Shots: yes" && git push origin HEAD:refs/heads/xc/mac-shots && git reset --hard HEAD~1
```

Mac pictures are of the app's window alone and are named after their board in `mac-spec.md` (`M…`).

`apple.yml` runs on the server's two runners (labels `self-hosted, Linux, zeus`: `zeus-server` in `~/actions-runner/zeus`
and `zeus-server-2` in `~/actions-runner/zeus-2`, user services `actions-runner-zeus.service` and
`actions-runner-zeus-2.service`), so two branches can run at once. It holds no Apple tools; it only talks to the App Store
Connect API with the repository's `ASC_KEY_ID`, `ASC_ISSUER_ID` and `ASC_KEY_P8_BASE64` secrets:

1. Writes an empty commit on top of the branch with the trailers `Apple-Tests: <only or all>` and, for screenshots,
   `Apple-Shots: yes`, and pushes it as `xc/run-<run id>`. Xcode Cloud takes no parameters for a build, so the commit
   carries them.
2. `tools/xcode-cloud/xcode-cloud.mjs setup` creates or updates the "UI tests" workflow (manual start on any branch,
   a Test action on the `App` scheme, iPhone 17 Pro on the newest iOS of the TestFlight workflow's Xcode);
   `setup mac` does the same for "Mac UI tests" (the `AppMac` scheme on the build's Mac) and leaves "UI tests" alone.
3. `xcode-cloud.mjs run` starts that workflow on the branch, waits, prints each test with its result and every issue,
   and saves the result bundle and logs.
4. `tools/xcode-cloud/attachments.mjs` takes the screenshots out of the result bundle without Xcode. Each is named after
   its board (`P…`). They stay on the server in `<runner folder>/_work/zeus/apple-out/<run id>/shots` and are
   also uploaded as the `shots` artifact when GitHub accepts it.
5. Deletes the `xc/` branch.

## What Xcode Cloud runs

- `ci_post_clone.sh` (every workflow): installs Rust and Tuist through mise, builds `Shared/CoreFFI.xcframework` and
  generates the workspace.
- `ci_post_xcodebuild.sh`, after the UI tests workflow's build-for-testing step: builds the e2e stack while the repo is
  still there (the broker, daemon, coordinator and release binaries, the fake harnesses, the sandbox sidecar and the
  `e2e/go` test binary `e2e.test`) and puts it, with the commit's trailers in `run.env`, into the test products under
  `e2e-stack/`. The test step gets only the test products and `ci_scripts`, not the repo, so the stack travels this way.
  Go comes through mise, tried three times with a 5-minute download timeout, since dl.google.com sometimes stalls there.
- `ci_pre_xcodebuild.sh`, before the test step: installs Postgres 17, LiveKit and uv through Homebrew, syncs the
  sandbox sidecar's Python environment (its first `uv run` would otherwise download it inside a test), starts Postgres
  on 54329 and runs `e2e.test -test.run TestWebStack` from `e2e-stack/` on `127.0.0.1:47800` with the trailers.
- The tests reach the stack on `127.0.0.1:47800` (or `E2E_WEB_STACK` when set) and read `/config`: a test whose class or
  `Class/test` is not in `Apple-Tests` skips itself before it starts a broker, and `Apple-Shots: yes` turns on the
  screenshot classes (`ShotsTests`, `OnboardingShotsTests`, `ActivityShotsTests`, `StatesShotsTests`,
  `FilesShotsTests` when no class is named).
- `ci_post_xcodebuild.sh`, after the test step: stops the stack and Postgres and prints the end of the stack's log into
  the build log. The stack runs with `-test.v` and `E2E_LOGS=1`, so that log holds each broker's, daemon's and
  sidecar's own log too.

The suite runs on one simulator in order, each test with its own broker. The longest test passes in under two
minutes, but an async test that fails a check does not stop: it waits until its time allowance runs out. So each test
allows itself 6 minutes, and one build (capped at 120 minutes by Xcode Cloud) should name only the classes a change
touches. Recordings: Xcode Cloud has no simulator recorder, so a test that prints `RECORD:<board>` gets no 4 s clip;
its still screenshots are kept.

## TestFlight

After a merge that touches the app, do nothing: the build shows up as the commit status `App | TestFlight` and reaches
TestFlight in about ten minutes. Build numbers count up from 100, one per build Xcode Cloud starts. There is no
fallback upload path; when Xcode Cloud is down, wait for it.
