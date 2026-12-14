# Operations and release plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-10; approved by the owner; D1 to D5 answered.

## Constraints

- Work on `main` (the owner's rule); no worktree.
- Tests first, in every layer ([testing.md](../../../engineering/testing.md)): unit tests beside the code in each module
  touched, an integration test where packages meet, an end-to-end test where a module boundary is crossed.
- No root and no admin at install. A step that needs either is a Finish setup item the person runs.
- No secret in the repo: the Developer ID certificate, its password and the App Store Connect key come from
  repository secrets, passed to the one step that signs. The release key stays offline.
- Nothing runs on the self-hosted Mac that takes its screen ([ci.md](../../../engineering/ci.md)).
- Product name only in `product.json`: service files, labels and image names are neutral.
- One stack: what runs is decided by `.env` (`COMPOSE_PROFILES`, `COMPOSE_FILE`), never by a second stack.
- A wire change is one pull request: `proto/`, `mise run gen`, broker, daemon, web and Apple.
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a
  folder (`broker/pkg/fleet` has 15: the service templates go in a new package beside it).
- An install that cannot set up a service still pairs and runs the daemon as today, and says so.

## Spikes

Run on throwaway machines or a throwaway branch before the phase that rests on them.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | GoReleaser signs and notarizes a darwin daemon from Linux, the signed binary runs after a download with curl, and a Screen Recording grant survives a self-update between two signed versions | Notarization is refused, `codesign -dv` shows no Developer ID, or the grant is asked for again after the update | A Linux CI runner, GoReleaser v2, the owner's Developer ID; a Mac on macOS 26 | In part, 2026-12-11, on the owner's Mac (GoReleaser 2.20.5, `--snapshot --skip=publish,sign`, the config at P4): without the secrets the notarize pipe is skipped and `codesign -dv` shows today's binaries as `Signature=adhoc`, `flags=0x20002(adhoc,linker-signed)`, `Identifier=a.out`, no team: nothing stable for a grant to hold on to. With a throwaway self-signed code-signing `.p12` the pipe ran and the release failed ("unable to find remaining chain certificates"), so a certificate outside Apple's chain stops the release instead of shipping it. Parked: notarization, `codesign -dv` on a Developer ID binary, the curl download and the grant across an update need the owner's Developer ID certificate and a release on GitHub (R.1, T.12) | None yet |
| S2 | `loginctl enable-linger "$USER"` succeeds without `sudo` from an SSH session, and `systemctl --user` is reachable there, on Ubuntu 24.04, Debian 12, Fedora 41 and Arch | Any distro refuses it (then Finish setup carries the `sudo` command there) or has no user manager over SSH | Four fresh servers or VMs, a non-admin user | 2026-12-11, Ubuntu 24.04 only, in Docker on the owner's Mac (systemd as PID 1, user `deploy` outside `sudo`, reached with `ssh deploy@localhost` inside the container), the unit from `userservice` at `main` with a stand-in daemon. With `polkitd`: `systemctl --user` answers over SSH and `enable-linger` succeeds without sudo; the unit restarts 5 s after a kill and after exit 75, the old process's children go with it, and after `docker restart` (a reboot) it runs with no session. Without `polkitd`: `enable-linger` is "Access denied". Debian 12, Fedora 41 and Arch not run: no such machines here | None: where linger is refused, Finish setup shows the `sudo` command (P2) |
| S3 | A non-admin Windows user registers an at-logon task for themself with restart on failure and no time limit, and the task restarts the daemon after exit code 75 | Registration needs admin, or exit 75 is not restarted (then the task's action becomes a small restart loop in PowerShell) | Windows 11 24H2 and Windows Server 2022, standard user | Not run: no Windows computer here (T.16). The served `install.ps1` and the task's loop parse in PowerShell 7 (Docker, 2026-12-11). Run 2026-12-12, run on Windows 11 24H2 at 9b44478c by the cloudpc session; UAC off: passed: with `run` and `DAEMON_SERVICE=task` the loop starts the daemon again about 6 s after exit 75; the task has ExecutionTimeLimit PT0S, MultipleInstances IgnoreNew, RestartCount 999, RunLevel Limited, LogonType Interactive; a second `Start-ScheduledTask` leaves one instance. Owed: that a user who is not elevated can register it (UAC was off, so it could not be shown) | Built with the fallback at once: Task Scheduler's restart on failure is for an action that fails to start, not for a program's exit code, so the task's action is the loop (README, Changed in the build) |
| S4 | The unsigned `daemon.exe` downloaded by `install.ps1` runs with Defender and SmartScreen at their defaults | Either blocks it or quarantines it (then Authenticode becomes a question) | Windows 11 24H2, fresh install | Not run: no Windows computer here. Parked with T.16, the owner's Windows worker | None; Windows stays unsigned until it is run (gaps.md) |
| S5 | `launchctl bootstrap gui/$UID` works from SSH while the user is logged in at the console; `KeepAlive` restarts after exit 75; the unit's `PATH` is the short system one; no harness process outlives the daemon's exit | Any of these fails (then the design is corrected before P1) | A Mac on macOS 26, logged in, reached over SSH | 2026-12-11 on the owner's Mac (macOS 26.4, arm64), from a local terminal, with a throwaway label and a scratch home so the owner's LaunchAgents were never touched, the plist from `userservice` and a stand-in daemon. `bootstrap gui/$UID` loads it; `KeepAlive` starts it again 6 s after a kill and after exit 75 (`ThrottleInterval` 5); the job sees the `PATH` the plist sets; a child in its process group ends with it and at `bootout`. From SSH not run: this Mac takes no SSH session | None. The daemon's own harness processes are in groups of their own; an update waits for none to run |
| S6 | release-please can make the `server` component also release on a change under `apps/pwa/app` and `apps/pwa/packages` | No option does it (then the web image gets a component of its own) | A throwaway repository | 2026-12-11, not on a throwaway repository (none may be made from here): release-please 17.3.0 (the range the pinned action bundles) and 17.12.0 from npm, their own commit split, `exclude-paths` and `linked-versions` plugin driven by a script with stand-in commits, on the owner's Mac. No option adds a path to a package (17.12 has `exclude-paths` only). `linked-versions` does it: a package `apps/pwa` (component `web`, excluding `apps/pwa/e2e` and `apps/pwa/desktop`) linked to `server` gave both `0.2.0` for a commit under `apps/pwa/app`, under `apps/pwa/packages` and under `broker`; none for `apps/pwa/e2e` alone; `desktop` alone for `apps/pwa/desktop`; `daemon` alone for `worker/daemon`. A real release PR on GitHub not seen | The web app is a component of its own (`web`, at `apps/pwa`) linked to `server`: one release PR, one version for both, and the server job builds both images (README, Changed in the build) |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | The daemon as a user service: service files from the install scripts, stop a running daemon first, `PATH` and `DAEMON_SERVICE` in the unit, `INSTALL_SERVICE`, `--service` for a paired computer, self-update by exit 75 under a manager; docs | `mise run //broker:check`, `mise run //worker/daemon:check`; T.1 to T.6 pass; S2, S3, S5 recorded |
| P2 | Finish setup: the daemon's list, `daemon setup`, `Machine.setup` on the wire, the broker passes it on, the computer's page on web and Apple | Prototype approved (G.2); `mise run check`; T.7 to T.9 pass |
| P3 | Released images: ko for the broker, the web image, GHCR, cosign, SBOM; `compose.yaml` on GHCR images and `deploy/compose/build.yaml`; `configure` and `doctor` check signatures | T.10, T.11 pass; S6 recorded |
| P4 | Signed and notarized macOS daemon binaries in GoReleaser | T.12 passes; S1 and S4 recorded |
| P5 | The Mac app as a notarized DMG in `release.yml` | T.13 passes |
| P6 | Sealed backups through the blob store, with the move from disk | `mise run //broker:check`, `mise run integration`; T.14 passes |
| P7 | Metrics: `-metrics` listener, the `metrics` profile | `mise run //broker:check`; T.15 passes |
| P8 | The stack's backup job: daily at 03:00, the last 14 kept, to the bucket, age-encrypted (D5) | T.17 passes |

## Order

P1 first: it is the point of the project and P2 reads its `DAEMON_SERVICE`. P2 waits for its prototype. P4 ships
before many Macs pair, since a change of signing identity asks for macOS permissions again. P3, P5, P6 and P7 are
independent of each other and of P1. P8 needs P3 (the stack on released images). The owner's
steps (runner, Windows worker) can run at any time.

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | The unit, plist and task text: the binary path, `run`, the captured `PATH`, `DAEMON_SERVICE`, restart settings, no time limit on Windows, names neutral | `TestLaunchAgentRunsTheDaemonWithItsPath`, `TestUserUnitRestartsAlways`, `TestLogonTaskHasNoTimeLimit` in the new service package | unit | `mise run //broker:test` |
| P1 | Refused: a `PATH` or home with a newline or quote is refused rather than written into a unit | `TestServiceTextRefusesAValueThatBreaksTheFile` | unit | `mise run //broker:test` |
| P1 | The install script, run as printed with `INSTALL_SERVICE=none` in a temporary home: pairs, writes no service, starts the daemon, prints the `service` item | `TestInstallScriptPairsAComputer` extended | e2e:go | `cd e2e/go && go test ./fleet -run TestInstallScriptPairsAComputer` |
| P1 | Running the script a second time leaves one daemon, not two | `TestInstallScriptTwiceLeavesOneDaemon` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestInstallScriptTwiceLeavesOneDaemon` |
| P1 | `--service` on a paired computer needs no code; on an unpaired one it is refused with a sentence | `TestServiceOnlyNeedsAPairedComputer` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestServiceOnlyNeedsAPairedComputer` |
| P1 | Under a manager, a healthy trial ends with the trial stopped and exit 75; a trial that fails rolls back and keeps running; without a manager, as today | `TestUnderAServiceAHealthyTrialExits75`, `TestUnderAServiceAFailedTrialRollsBack` in `worker/daemon/update` | unit | `mise run //worker/daemon:test` |
| P1 | A supervised daemon updates: the test restarts it on exit 75 as a manager would, and the broker sees the new version from one process | `TestSupervisedDaemonUpdates` in `e2e/go/fleet` (beside `update_test.go`) | e2e:go | `cd e2e/go && go test ./fleet -run TestSupervisedDaemonUpdates` |
| P1 | On a real Mac, Linux server and Windows computer: the daemon is back after a reboot and after it is killed | manual, T.6 and T.16 | manual | the steps in T.6 |
| P2 | The daemon's list for each case: no service, linger off, no automatic login, no harness; empty when all is set | `TestSetupListsWhatIsMissing` in `worker/daemon` | unit | `mise run //worker/daemon:test` |
| P2 | The broker keeps the last list per computer in memory, sends it on `Machine`, and clears it when the computer goes | `TestMachineViewCarriesItsSetupList` in `broker/internal/gateway` | unit, integration | `mise run //broker:test`, `mise run //broker:integration` |
| P2 | A computer started outside a service shows the `service` item in Machines; it goes once the service runs | `TestFinishSetupReachesTheApps` in `e2e/go/fleet` | e2e:go | `cd e2e/go && go test ./fleet -run TestFinishSetupReachesTheApps` |
| P2 | The computer's page shows the list with its commands and hides it when empty | `machines/finish-setup.spec.ts` in `apps/pwa/e2e`; the page's unit test beside it | e2e:web, unit | `pnpm --filter e2e-web e2e machines/finish-setup.spec.ts`, `mise run //apps/pwa:test` |
| P2 | The same on iPhone and Mac | a case in `e2e/apple` machines tests | e2e:apple | `gh workflow run apple.yml -f only=MachinesTests` |
| P2 | Rust and TypeScript decode `Machine.setup`, and an old broker's `Machine` with none | decode tests in `apps/shared/protocol` and `@app/protocol` | unit | `mise run //apps/shared:test`, `mise run //apps/pwa:test` |
| P3 | A release builds both images for two platforms, pushes them, and `cosign verify` and the SBOM attestation pass | the `server` job on a test tag | release | `cosign verify ghcr.io/OWNER/broker:VERSION` with the workflow identity |
| P3 | `configure` refuses an image whose signature does not verify; `doctor` reports it | `doctor.test` cases in `tools` style for the scripts, and a run against an unsigned tag | unit, manual | `mise run //tools:test` |
| P4 | The darwin binaries are Developer ID signed and notarized; `release sign` hashes the signed bytes; a self-update to them passes | `codesign -dv` and `spctl` on the artifact; `TestUpdateTakesTheSignedRelease` unchanged in `e2e/go/fleet` | release, e2e:go | `cd e2e/go && go test ./fleet -run Update` |
| P5 | The DMG opens on a Mac that never saw the app with no Gatekeeper warning | manual on a second Mac | manual | `spctl -a -t open --context context:primary-signature -v App.dmg` |
| P6 | A backup is put in the store as `backup-PROJECT`; restore, download and turning backups off read and delete through it; a missing one is 404 | `backup` package tests with a disk store and a fake bucket; `TestAppServesAProjectsBackupAnd404WhenThereIsNone` changed | unit, integration | `mise run //broker:test`, `mise run //broker:integration` |
| P6 | Refused: a backup bigger than the limit is not stored and the old one stays | `TestABackupOverTheLimitKeepsTheOldOne` | unit | `mise run //broker:test` |
| P6 | First start with a bucket moves `<data>/backups/*` into it and leaves the folder empty; a restore after the move works | `TestBackupsMoveToTheBucket` in `e2e/go/onhost` | e2e:go | `cd e2e/go && go test ./onhost -run TestBackupsMoveToTheBucket` |
| P7 | `/metrics` on the metrics listener answers in Prometheus text with the named series; the public listener has no `/metrics`; no label holds an id | `TestMetricsServeOnTheirOwnListener`, `TestNoMetricLabelHoldsAnID` | unit, integration | `mise run //broker:test` |
| P7 | Off unless set: no listener opens without `-metrics` | `TestMetricsAreOffByDefault` | unit | `mise run //broker:test` |
| P8 | The job writes an encrypted dump and snapshot to the bucket, keeps the number set, and a restore from them gives a working broker | a run of the `backup` profile on the owner's server and a restore on a scratch computer | manual | T.17 |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P3 broker and web images | The stack pulls signed images from GHCR | Unchanged | `cosign verify`; `mise run doctor` clean on the owner's server | `BROKER_VERSION` back, or `build.yaml` in `COMPOSE_FILE` |
| P1 broker | New install scripts | A daemon already running is untouched; its Finish setup item comes with P2 | A fresh pair on each OS writes the service | Previous broker version |
| P1 daemon | Supervised self-update | An old daemon updates the way it always has; the new one acts on exit 75 only when `DAEMON_SERVICE` is set, which only the new scripts write | A worker under a service updates once and reports the new version | `daemon.old` on the computer; withdraw the release from the downloads folder |
| P1 existing workers | `--service` run on each worker paired before | | It is back after a reboot | `launchctl bootout`, `systemctl --user disable --now daemon`, `Unregister-ScheduledTask`; then start it by hand |
| P2 broker, daemon, apps | `Machine.setup` | Old apps ignore the field; an old daemon sends none, so its computer shows no list | The list shows for a computer without a service | Previous versions; the field is additive |
| P4 daemon | Signed darwin binaries | Self-update takes them as any release | `codesign -dv` on an updated Mac; permissions still granted | Previous release in the downloads folder |
| P5 Mac app | The DMG on the GitHub release | | Opens with no warning on a fresh Mac | Delete the release asset |
| P6 broker | Backups move into the store at first start | | Backups listed and one restored after the move | None for the move: restore `<data>/backups` from the server's own backup and run the previous broker |
| P7 broker | `-metrics` | | Prometheus scrapes it | Unset `BROKER_METRICS_ADDR` |
| P8 stack | `backup` profile | | One night's backup restored on a scratch computer | Remove `backup` from `COMPOSE_PROFILES` |

Docs ship with each phase: `workers.md` and `onboarding.md` (P1: services, `INSTALL_DIR`, `INSTALL_SERVICE`,
`--service`, removal), `updates.md` (P1: `DAEMON_UPDATE_TRIAL` set by the updater only, exit 75; P4: signing),
`apps.md` and the contract (P2), `run-a-broker.md` (P3 images, P6 backups in the bucket, P7 metrics, P8 the job),
`ci.md` (runner), and `gaps.md` for every row these close. With P1 also go the D3 lines: the "Moves to a better
machine" row in `gaps.md` and "moving when a better one frees up is not built" in `interaction-contract.md`.
