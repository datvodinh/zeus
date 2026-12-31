# Tests before a push, and what GitHub runs

A change is ready to merge when it builds and its quick checks pass. The quick checks are lint, unit and database
tests, and they run on the computer the change is made on, before the push. The end-to-end tests run once a day, on `main`
([The daily run](#the-daily-run)), and never for a change, not even a single one; no push, merge or release waits for them
(the owner's rule, 2026-12-28, at the top of [AGENTS.md](../../AGENTS.md)). A look at the change by hand
([testing.md](testing.md#try-it-by-hand)) holds up nothing either. GitHub runs nothing for a change. It has
three uses left: the daily run's iPhone, iPad, Mac and Windows tests, what a release needs built on a Mac or Windows
when no computer of ours did it, and the release itself, which carries everything merged since the last one ([development.md](development.md#releases)).

Runs on GitHub are slow, wait for each other and are shared by everything in flight, so a run is never started to see
whether something passes.

## Before a push

```sh
mise run verify            # the builds and quick checks of the lanes your change touches; run it before you push
mise run verify --list     # its lanes, how many of their tasks passed before, and what would run
git push                   # the hook runs whatever has not passed yet, and refuses the push when it fails
```

The git hooks hold it (`mise install` sets them up, `mise run hooks` by hand):

| Hook | Runs | Takes |
| --- | --- | --- |
| `pre-commit` | The formatters and fast linters for the staged files' languages, and the check that no dated audit or finished project changes | A second or two |
| `pre-push` | `mise run verify` for the pushed commit | Seconds when `verify` passed before, else as long as the tests |

`mise run verify` (`tools/verify/verify.mjs`) finds the lanes the change touches ([Lanes](#lanes)) and runs the mise
tasks of each. First come the rules every change is held to: the structure, docs and changelog checks, the check of
the test groups ([below](#what-is-remembered)) and the full linters of the languages the branch touched. When one fails
nothing else runs, because the fix would make the tests run again. Then the checks of each lane, two at a time, then
the database tests. The end-to-end suites are left to the daily run, and `verify` says so. With `--e2e` they come
last, once everything before them passed.

- **It remembers what passed**, group by group ([What is remembered](#what-is-remembered)): the push after `verify`
  tests nothing again, nor does `main` after the merge, and after a failure only what failed or changed runs.
- **It tests what is committed.** A commit that passed whole, in a folder that held it from the start to the end, may
  be pushed at once, also while you edit the next thing. Any other push is refused while a lane it needs has files that
  are not committed, because the tests would read what the push does not carry.
- **Run it before the push, in the background.** It can take longer than a tool call may, and one run with the
  database is on a computer at a time; another waits for it.
- **Fix, then run it again.** Only the groups that failed run, and those your fix touches. While you work on a failure,
  run the one unit or database test that failed. The whole logs are in `.git/verified/logs/` for a month.
- `git push --no-verify` is not used: nothing after the push would catch what it lets through.

| Option | Effect |
| --- | --- |
| `--list` | Runs nothing: the lanes, the tasks that would run, and the lanes only GitHub's Macs and Windows can test. What passed for these files in any worktree is not listed as to run |
| `--since <ref>` | The change since that commit instead of `origin/main` |
| `--all` | Every lane, touched or not, with the checked models |
| `--e2e` | The end-to-end suites of those lanes too. Only the daily run uses it |
| Names of lanes | Those lanes: `mise run verify go e2e-go` |

### What each lane runs

| Lane | Runs |
| --- | --- |
| `proto` | `buf lint` and the format check, `buf breaking` against where the branch left `main`, and the generated-code check (`mise run gen:verify`, [development.md](development.md#generated-code)) |
| `go` | Lint, build and the unit and property tests of the four Go modules (`mise run //<module>:check`), `govulncheck`, and the database tests (`mise run integration`): the packages with Go tests that need Postgres |
| `rust` | Lint and the tests of the client core, `cargo deny`, and the wasm build |
| `ts` | Lint, type-check and the Vitest tests of the web app and its packages; the landing page; the repo's own checks and their tests; the web app's build |
| `python` | ruff and pytest for the sidecar, and its build |
| `desktop` | `tools/verify/desktop.sh`: clippy on the Tauri shell, its tests, and its Linux build packaged as a `.deb` |
| `formal` | `mise run formal`: TLC over every checked model ([formal/README.md](formal/README.md#running-them)) |
| `e2e-go` | `mise run e2e:go`, the Go end-to-end suite, and `tools/verify/sandbox.sh` |
| `e2e-web` | `mise run e2e:web`: the wasm core, the web app, then Playwright at Mac and iPhone widths |

### The suites

The database tests and the two end-to-end suites are lists of groups (`tools/verify/suites.mjs`): a Go package each, or
a part of one that takes minutes (`chat-2of5` is every fifth test of `chat`), and four equal parts of the Playwright
suite. The groups of a suite run side by side:

- **Six at a time, fewer while the computer is busy** (down to two), at a low priority, so other work on the
  computer goes first. A test here mostly waits: more lanes would end sooner and load the computer more.
- **One suite at a time on a computer**, whichever worktree or the daily run starts it (`~/.cache/app-verify-e2e.lock`).
  A run whose groups are all remembered does not wait, in any worktree: each run notes what passed, and for which
  files, in `~/.cache/app-verify-passed`.
- **The database is in memory** (`database` in `e2e/compose.yaml`, on 54330): a day of tests had written hundreds of
  gigabytes to the disk. A run first drops databases older than two hours, which tests that were killed left there.
- **A test's database is a copy** of one with every migration applied, which the first test of a run makes
  (`shared/db/dbtest/ready.go`). A few tests start from an empty one, to have the migrations run by what ships.
- **The programs are built once a run**, and each group links them (`E2E_BIN_DIR`, `e2e/go/stack/programs.go`). So is
  the test program of a package in parts (`tools/verify/group.mjs`).
- **Browser tests run with reduced motion**, because drawing what moves was 40% of the browsers' work. A file whose
  tests look at how something moves, scrolls or is dragged says `test.use(MOVES)` (`apps/pwa/e2e/support/pictures.ts`).
- **A second try**: other work can stall a test, so when at most three groups failed, those run once more, one at a time, and
  pass when they pass then. The run names their tests. In the web suite Playwright tries a test again itself
  (`retries`). One that shows up there again and again is a bug to fix.

When both suites run over a change to the contract, as in the daily run, every operation of the spec must also have
been driven, as in `mise run e2e:openapi` ([openapi.md](openapi.md)).

### What is remembered

Each check and each group is a mise task with a list of `sources` and [mise's task
cache](https://mise.jdx.dev/tasks/caching.html) (experimental, so `mise.toml` asks for the version it was tried with).
A task that passed is skipped, on this computer and in every worktree, until one of its sources, its own `mise.toml`
or the version of a tool changes. What failed is not remembered, nor what ran while one of its sources changed; a
commit of other files meanwhile does not matter. It is the content that counts: what passed before the commit counts
after it.

- **A file that a task reads and its `sources` do not name is a change that goes untested.** So the lists are wide:
  every end-to-end group has the whole broker, daemon, project side and sidecar, because it starts them, and only its
  own tests on top.
- **`tools/verify/groups.mjs` holds the lists to that** on every `verify`: each package with tests has its groups, all parts of
  them, and every file that brings a lane into a push ([Lanes](#lanes)) is a source of one of the lane's tasks.
- **To see what a task really reads**, add `audit = true` to its `cache` and run it with `--force`: mise then names what it
  read and did not list. Set `GOFLAGS=-buildvcs=false`, or `git status` makes every file look read. Do it when a test
  starts to read files of another folder.
- **`!@gitignore` is no exclusion here**: the folder of the worktrees is itself ignored, so it drops every source.
- **To run a task whatever passed**: `mise run --force //e2e/go:group:inbox`. `mise cache task '//e2e/go:group:*'` lists
  what is kept, in `~/.cache/mise/task-artifacts` for 30 days.
- **A release starts from nothing**: `mise run release` keeps its results apart, so the builds and quick checks of
  everything since the last version run once again before it, and a release that is tried again goes on where it stopped.

Two steps use Docker for what the computer lacks, in the image of `tools/verify/linux.Dockerfile`, with the
checkout and the pinned tools of the computer mounted at their own paths (`tools/verify/container.sh`):

- `desktop.sh`, when WebKitGTK is not installed.
- `sandbox.sh`, when bubblewrap may not make a sandbox, as on Ubuntu, whose AppArmor rule refuses user namespaces to
  a program that is not root. There the suite checks only the unsandboxed half of `TestScriptSandbox`,
  `TestASandboxedScriptSeesACheckoutFromThePageOnly` and `TestAgentNetworkOnlyThroughTheProxy`, and `sandbox.sh` runs
  the three again in a privileged container that sees the home folder read-only.

When the owner asks for the numbers of a change made for speed, `mise run perf` before and after gives them, for the
pull request and [performance.md](performance.md). `apps/landing/` has no tests: look at both pages (`/`, `/team`) at phone and desktop
widths (`pnpm --filter landing preview`).

## Lanes

`tools/affected/affected.sh <base>` (`mise run affected` against `origin/main`) prints the lanes a change touches. The
first row a path matches decides:

| Changed path | Lanes |
| --- | --- |
| A page (`*.md` anywhere) | none |
| `docs/engineering/formal/`, `tools/formal/` | formal |
| `proto/`, `mise.toml` | proto, go, rust, ts, python, desktop, e2e-go, e2e-web, apple |
| `design/` | proto, ts, apple (what the generators write from it has the rows of its own paths) |
| `.github/actions/`, `tools/affected/tools-key.sh` | ts, apple |
| `.github/workflows/apple.yml` | apple |
| `.github/workflows/native.yml` | keeper, windows |
| Anything else in `.github/` (`release.yml`, `testflight.yml`, settings) | none: the pre-push hook's actionlint reads it |
| `worker/daemon/keeper/`, `agents/`, `checkpoint/`, `workplace/`, `desktops/`, `doors/`, `runenv/`, `harness/procgroup/`, `editor/`, `settings/`, `update/` there, `shared/common/toolsock/` | go, e2e-go, e2e-web, keeper |
| `shared/`, `project/`, `broker/`, `worker/daemon/` | go, e2e-go, e2e-web |
| A unit test (`*_test.go`) in any of these | The same without e2e-go and e2e-web, which run the programs |
| `deploy/`, `compose.yaml`, `.env.example` | go, ts, e2e-go, e2e-web (the stack scripts' tests are in `tools/stack/`) |
| `apps/shared/wasm/` | proto, rust, ts, e2e-web |
| `apps/shared/ffi/`, `apps/shared/uniffi-bindgen/` | proto, rust, apple |
| The other crates in `apps/shared/` | proto, rust, apple, ts, e2e-web |
| `apps/shared/`'s own files (`Cargo.toml`, `Cargo.lock`, `deny.toml`, `.cargo/`) | proto, rust, apple, desktop, windows, ts, e2e-web |
| `apps/pwa/desktop/` | desktop, windows |
| A stylesheet in `apps/pwa/` (`*.css`) | ts |
| `apps/pwa/app/`, `apps/pwa/packages/`, `apps/pwa/e2e/` | ts, e2e-web (the shell bundles only its Server page, never the web app) |
| `apps/pwa/`'s own files (`package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`) | ts, desktop, windows, e2e-web |
| `apps/landing/` | ts |
| `apps/apple/`, `e2e/apple/` | apple |
| `worker/sandbox/` | python, e2e-go, e2e-web |
| `e2e/go/webstack/` | e2e-go, e2e-web, apple |
| A test file in `e2e/go/` | e2e-go |
| `e2e/` (the rest) | e2e-go, e2e-web |
| `tools/lint/` | ts, go, rust (the Go config and the Rust lane's lint script live there) |
| `tools/gen-*`, `tools/package.json`, `tools/pnpm-lock.yaml` | ts, proto (the generated-code check) |
| `tools/affected/apple-tests.sh`, `tools/affected/apple-again.sh` | ts, apple |
| `tools/verify/group.mjs`, `tools/verify/database.sh` | ts, go, e2e-go, e2e-web |
| `tools/verify/linux.Dockerfile`, `tools/verify/container.sh` | ts, desktop, e2e-go |
| `tools/verify/desktop.sh` | ts, desktop |
| `tools/verify/sandbox.sh` | ts, e2e-go |
| `tools/` (the rest) | ts |
| Anything else (`changes/`, `docs/` outside pages, `product.json`, `LICENSE`) | none |

`apple`, `keeper` and `windows` run on GitHub ([next](#what-github-still-runs)), the others here. The proto lane is
in every row of the core because a change to the core changes the Swift bindings, which the generated-code check
compares. A row that names a lane too few lets a break reach a release; one that names too many costs a run. When a
new folder lands, give it a row here and in `tools/affected/affected.test.mjs`.

## What GitHub still runs

Four workflows, each started by a command (`workflow_dispatch`); no push or pull request starts any, and only the
daily run starts one by itself.

| Workflow | Started by | What it does |
| --- | --- | --- |
| `apple.yml` | The daily run for every UI test, and `mise run verify:github --start` for a release | Lint, the unit tests and the build of the iPhone, iPad and Mac apps (`build_only`). Started by hand with no input, also the iPhone UI tests the change touches: on a branch its change against `main`, on `main` everything since the last release. None of its UI tests or pictures is run for a change. Other inputs ask for the whole suite, some classes, the iPad, screenshots or the Mac app's pictures ([apple-runner.md](apple-runner.md)) |
| `native.yml` | The daily run, and `mise run verify:github --start` for a release | The other code that is different on each system, or meets another file system and git there: the tests of the daemon's keeper, what it stands on, the agents with their folders, saves and desktops, its updates and the editor, on macOS and Windows with Go alone (how a process outlives the one that started it, and ends with all that it started), VS Code's own server on Windows, whose pipes another account tries to open, and the Windows desktop shell with its installers. Its inputs `keeper` and `desktop` leave one out |
| `release.yml` | `mise run release` | Cuts the next version of every part from what was merged since the last one ([development.md](development.md#releases)), one run at a time. `cut` writes the version's lines into `CHANGELOG.md` from the files in `changes/` and the titles of commits that brought none, deletes those files, writes the version into the Apple project, commits that to `main` and tags it `v<version>`; with nothing to release it stops and every other job is skipped. `notes` opens the GitHub release with those lines. Then, at the tag: the broker, web and backup images for `linux/amd64` and `linux/arm64` on GHCR, built side by side and then, one at a time, each signed with cosign keyless and given a signed SPDX SBOM ([run-a-broker.md](../product/infrastructure/run-a-broker.md#released-images)). GoReleaser builds every `daemon-<os>-<arch>` and `checksums.txt` (from a Go build cache that is saved once for each state of the modules, which only a run on `main` can write) into Cloudflare R2 (`daemon/v<version>/`, `daemon/latest/`), onto the GitHub release and into a workflow artifact, the darwin binaries Developer ID signed and notarized when the certificate secrets are set; the release manifest is signed offline, with `mise run release:sign` ([infrastructure/updates.md](../product/infrastructure/updates.md#self-update)). On `xcode-27`, the Mac app archived, signed with the Developer ID in a keychain the job makes and deletes, notarized and stapled, in a DMG signed, notarized and stapled the same way, uploaded to the GitHub release (`apps/apple/mac-release.sh`); nothing opens the app, and the job is skipped while `APPLE_DEVELOPER_ID_P12_BASE64` is not set. It uploads nothing to TestFlight. Its secrets: `APPLE_DEVELOPER_ID_P12_BASE64`, `APPLE_DEVELOPER_ID_P12_PASSWORD`, `APPLE_TEAM_ID` and the `ASC_*` key. What is sent to a registry or a store is tried three times (`tools/release/again.sh`); a job that still fails is run again alone |
| `testflight.yml` | `mise run testflight`, only when the owner says so | The signed iPhone build of a released version, at its tag, uploaded to TestFlight ([development.md](development.md#testflight)) |

### On a Mac of your own

`mise run verify:mac` (`tools/verify/mac.sh`), on a Mac with Xcode and a signed-in `gh`, does what `apple.yml` does for a
release: lint, the unit tests, and the build of the iPhone, iPad and Mac apps with their tests. It stays in the
background at a low priority, opens no app and runs no UI test. Of a step that fails it prints the errors, the names of the
tests that failed and the end of the log. When all of it passed it sets the status
`apple-on-a-mac` on the commit, which must be pushed and checked out without loose files. `mise run release` and
`mise run verify:github` count that status for every later commit with the same Apple files. Use it first; GitHub's Mac
is for when no Mac is at hand, and for the daily run.

A release itself needs no Mac while `APPLE_DEVELOPER_ID_P12_BASE64` is not set: its `apple` job, the only one on a Mac,
is then skipped.

### One run, before a release

`mise run verify:github` lists what the work needs a Mac or Windows for, and the run that already covers it. A run
covers a lane when it passed for the same files, on whatever commit, so a branch's run still counts on `main` when
nothing else changed those files. With `--start` it starts the missing ones, once, for the pushed commit; a run that
is still going is not started again. It holds builds and quick checks, no UI test. Before you start one:

1. A release is next, and everything that goes in it is merged: one run on `main` for all of it, never one for a change.
2. Everything Linux can test passed (`mise run verify`), and for the Apple apps no Mac was at hand for
   `mise run verify:mac`.
3. For a failure, fix it with what the run says, then start the run again.

A run of `apple.yml` with an input that narrows it further (`only`, `lint`, `unit`, `shots`, `mac_pictures`) covers
nothing for a release; its title says what it was.

## The daily run

`mise run daily` (`tools/daily/run.mjs`) runs every end-to-end test on the newest `main`, once a day:

- **Here**: `mise run verify --all --e2e`, so the quick checks of every lane and then both suites with every operation
  of the contract. Groups that passed for the same files are skipped ([What is remembered](#what-is-remembered)).
- **On GitHub**: `apple.yml` with `full` and `pad` (the iPhone suite in six parts and the iPad's tests) and
  `native.yml`, on standard runners. A lane whose files passed there already is not started again.
  A run there has five hours from its first machine on, however late GitHub gives it one, and the whole wait ends ten
  hours after the start. What still goes then is in the report as "not ended".
- **Nothing** on a day when `main` has not changed since a report that is finished, passed or failed (`--force` runs it
  all the same). When a run on GitHub had not ended by then, the next day puts its result in the report, and tests
  the commit again if it still has none or if no run was started.

`tools/daily/install.sh [HH:MM]` sets it up on a computer that stays on: a systemd timer of your user (01:30 when no
time is named, never made up for later when the computer was off), with a checkout of its own in
`~/.local/share/app-daily`, at the lowest priority. `--remove` takes the timer away. One computer does it for everybody.

`mise run daily --report` prints what the last run found: the commit, what failed here with its log, the runs on GitHub
that failed, and the last commit where everything passed. The change that broke a test is between those two commits.
What it finds is fixed the same day, under the rules of any change: whoever fixes it runs the builds and quick checks,
not the end-to-end test that failed. The next daily run shows whether the fix holds.

## Why the release's Linux jobs stay on GitHub

The broker's stacks accept only images signed by this repository's `release.yml` on `main`
([run-a-broker.md](../product/infrastructure/run-a-broker.md#released-images)), an identity that exists only in a
GitHub run, and the daemon's binaries are signed with secrets that live only in the repository's settings.
They run once a release, and none of them is a test.

## Xcode Cloud

Xcode Cloud starts nothing by itself either. Its workflows live in App Store Connect, not in this repo, and each has
only a manual start: until 2026-12-24 one of them archived the iPhone app on every push to `main` that touched it
and uploaded it to TestFlight. App Store Connect's API did not take that condition away when it was cleared, so it
now names a branch that does not exist (`manual-only-no-branch`): never create one. The repo carries only
`apps/apple/ci_scripts/ci_post_clone.sh` (see `apps/apple/README.md`, Xcode Cloud).

## The Mac app's pictures

Taken only when the owner asks for pictures, never to check a change.

`gh workflow run apple.yml --ref <branch> -f mac_pictures=true` builds the Mac app, starts it with `open -g` (in the
background) against brokers from the `e2e/go` stack, and runs `e2e/apple/mac/pictures.py`: every step is an
[agent-desktop](https://github.com/vercel-labs/agent-desktop) accessibility action on a ref (`find`, `click`,
`set-value`), and each picture is `agent-desktop screenshot` of the app's own window, in dark and then in light
(`E2E_APPEARANCE`), at the size the design is drawn in (`E2E_WINDOW=1280x800`). The workspace in the pictures is the one of
the iPhone's and the iPad's (`e2e/apple/Tests/Shots/WorldScripts.swift`, read by both), so the three can be laid side by
side. On a Mac that is somebody's the run may press no key, so what is behind one opens at launch: `E2E_SETTINGS=1` the
Settings window, `E2E_MENU_BAR_WINDOW=1` the menu bar's panel in a plain window. A menu and a browser stand in front of
whatever is on the screen, so only a Mac that GitHub lends opens them, once each (`flows/runner.py`): one checks that a
menu's choices can be picked, the other that the app outlives a browser sign-in that is closed. A message box hears only
real keys, so a message too is typed only there. `flows/runner.py` also notes what
an open chat costs the processor, with Mochi in motion and with Mochi still. Motion is judged from films
(`flows/films.py`, `F<name>.mov`): another project, another place, a thread that opens, a tab, a message you send, and
the way down after a real wheel went up. `flows/bars.py` takes and films the bars, with a tree of each window that says
where every button and title stands, to measure that they are on one line and a chat's title in the middle of its
column. It also clicks each of the buttons with a real mouse, in the window and in full screen, because the bars lie under the
window's title bar, and films a full screen as its menu bar comes in. `flows/folds.py` films a thread's steps as they unfold and fold in the pane. The films are of the whole screen,
so they too are taken only there. After its boards `flows/desk.py` leaves the app in the
last project of the list and looks whether the next start opens that one. `flows/chats.py`
checks where a chat stands: two long ones, opened in turn twelve times, each at its end by the value of its scroll bar,
and after the round button led there from many screens up, past a message that came meanwhile (`Ffar.mov`). It also
reads a chat for the first time after a wheel has moved it, as VoiceOver does when it is turned on late: every message
that shows has to be in the tree.
The boards are in `e2e/apple/mac/flows/`, one file an area, and `-f only="desk settings"` takes only those. The `mac-pictures` artifact
holds the named PNGs (`M<board>.png`, `M<board>-light.png`, `-2` for a second window), the films, the windows'
accessibility trees and the run's notes. agent-desktop needs Accessibility and
Screen Recording for the process that starts it; the run reads both with `agent-desktop permissions` (which never
prompts) and stops before building when one is missing. A hosted runner has neither the tool nor a desktop-sized
display: the run installs agent-desktop (a pinned version) and, with `displayplacer`, moves the display from 1024 by
768 to 1920 by 1080, so the window opens at its own size with the sidebar showing. A hosted runner also has Reduce
Transparency and Reduce Motion turned on; the run turns both off, so the pictures have the glass a person sees and
the app moves as it does for them. `e2e/apple/mac/pictures.sh <folder>` takes the same pictures from a shell on a Mac
that has both. The pictures' build has its own bundle ID
(`<prefix>.e2e`), so it never shares saved state with an installed app.

The Mac app's UI tests (`MacUITests`) are not in `apple.yml`: they run on Xcode Cloud once its workflow has a Test
action for `AppMac` ([gaps.md](gaps.md), Tests on the Mac).

## Where a job runs

Every job runs on one of GitHub's standard runners, which are free because the repository is public: `ubuntu-latest`,
`macos-latest`, `windows-latest`, and `xcode-27` for the Apple workflows. Larger runners (the `-xlarge`, `-large` and
`-cores` labels) are billed, so no workflow uses one. A free account runs at most five macOS jobs at once.

One macOS runner is always left for the release. The tests in `apple.yml` hold at most four: every job there takes
one of four lanes (the concurrency groups `mac-tests-1` to `mac-tests-4`, one job in a lane at a time across every
run and branch), and a lane's later jobs wait their turn in it. A run's first job, on Linux, gives each of its macOS
jobs the lane with the fewest jobs in it. A release uses one macOS runner, for the Mac app, so it starts when the
version is cut, whatever is being tested; a TestFlight upload takes the same free runner. `native.yml`'s macOS job, a
few minutes long, is always in `mac-tests-4`. A new macOS job outside a release takes one of the four lanes, never a
fifth runner.

Every job but the keeper's, which needs Go alone, sets up its tools with `.github/actions/tools`, which runs
`jdx/mise-action` (v5 or later: it unpacks mise on
Windows with PowerShell, where v3 needed `unzip`, which GitHub's Windows image does not have) with a cache key of
its own. The action's key hashes every `mise.toml` whole, so a task's edit emptied the tool cache on every runner:
ten minutes of installs a Mac job. `tools/affected/tools-key.sh` hashes only the `[tools]` and `[settings]` tables, so
the cache lasts until a tool changes or its 30 days are up.

A run reads the caches of its own branch and of `main`. The Go cache of the web stack (`apple-go-`) is saved once for
each state of the Go code, by the first part of a run of `apple.yml`, and the next state starts from it. The daemon's
(`release-daemon-go-`) is saved by a release when a Go module it uses changed. The Rust core for Apple (`coreffi-`) is keyed on
`apps/shared/` and `proto/` as they are checked out, and compiles through sccache when it is not cached. The
repository has 10 GB for all of its caches, past which GitHub drops the ones used longest ago: two daemon caches of
3 GB had pushed out every job's tools.

## Self-hosted runners and forks

A fork's pull request starts no workflow, and only someone who can write to this repository can dispatch one, so no
code from a fork reaches a runner or a secret. The secrets are used only by `release.yml` and `testflight.yml`. Whoever
merges a fork's pull request reads it, then checks it out and runs `mise run verify` first: nothing else has tested
it. Never add a `pull_request_target` trigger. Should a workflow run for pull requests again, GitHub gives a fork's no
secrets and a read-only token, and a run from anyone outside the repository waits until the owner approves it (the
setting for every outside contributor, not only new ones).

No workflow targets a self-hosted runner, and none is registered: the build server's and the owner's Mac's runners
were removed on 2026-12-14. A pull request runs the workflow files of its own head, so on a public repository a
fork's pull request could rewrite a workflow to run on any self-hosted runner that is registered. Register one again
only with its fork guard, a pre-job hook GitHub runs before any step of every job:

- `tools/runner/job-guard.sh` lets a job through on `push`, `workflow_dispatch`, `schedule`, `merge_group` and
  `release`, and on a pull request event only when the pull request's head is a branch of this repository. A fork's
  pull request, one whose fork was deleted, one whose payload cannot be read, and every other event fail at "Set up
  job" with "This self-hosted runner runs only this repository's own branches", before anything is checked out.
- `mise run runner:guard <runner folder>...` (`tools/runner/install-guard.sh`) copies the guard to
  `~/.local/share/actions-runner-guard/` (GitHub wants it outside the runner's folder), sets
  `ACTIONS_RUNNER_HOOK_JOB_STARTED` in each folder's `.env`, and checks that the copy refuses a fork's pull request.
  Install it before the runner's first job, then restart the runner: it reads `.env` only when it starts. A job's
  "Set up runner" log says "A job started hook has been configured" when the guard is on.
