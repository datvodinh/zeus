# Operations and release: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md#test-design).

- [x] T.1 P1, unit: service text for each OS, and the refusal of a value that breaks the file. Service package tests,
      `mise run //broker:test`. Result: 2026-12-11, pass on macOS (`go test ./pkg/userservice ./pkg/fleet` in
      `broker`; the plist passes `plutil -lint`). The PowerShell parse test skips here; the served script was parsed
      with PowerShell 7 in Docker.
- [x] T.2 P1, e2e:go: the install script as printed with `INSTALL_SERVICE=none`; run twice leaves one daemon.
      `TestInstallScriptPairsAComputer`, `TestInstallScriptTwiceLeavesOneDaemon`, `TestWindowsInstallScript` in
      `e2e/go/fleet`. Result: 2026-12-11, pass on macOS (`mise exec -- go test -count=1 -p 1 ./fleet -run ...` in
      `e2e/go`); the Windows run subtest skips (no PowerShell on Windows here).
- [x] T.3 P1, e2e:go: `--service` needs a paired computer. `TestServiceOnlyNeedsAPairedComputer`. Result:
      2026-12-11, pass on macOS.
- [x] T.4 P1, unit: a healthy trial under a service exits 75; a failed one rolls back. `worker/daemon/update`,
      `mise run //worker/daemon:test`. Result: 2026-12-11, pass (`mise run //worker/daemon:check`).
- [x] T.5 P1, e2e:go: a supervised daemon updates to one process on the new version. `TestSupervisedDaemonUpdates`.
      Result: 2026-12-11, pass on macOS (a shell loop stands in for the manager).
- [ ] T.6 P1, manual: on a Mac (logged in) and an Ubuntu server, pair with the printed command; reboot; the computer
      is back online without a login on Linux and after the login on the Mac; `kill` the daemon and it is back within
      10 s; one self-update later it is still one process. Result: open. 2026-12-11, part of it with stand-ins: on
      this Mac a throwaway LaunchAgent came back 6 s after a kill and after exit 75 (S5); in an Ubuntu 24.04 container
      with systemd the unit came back after a kill, after exit 75 and after a container restart with no login (S2).
      A real pairing on a Mac and an Ubuntu server, rebooted, waits for the owner.
- [x] T.7 P2, unit: the daemon's list for each case; `Machine.setup` decodes in Go, Rust and TypeScript.
      `mise run //worker/daemon:test`, `mise run //apps/shared:test`, `mise run //apps/pwa:test`. Result: 2026-12-11,
      pass: `TestSetupListsWhatIsMissing` and the rest of `worker/daemon/setup`, `daemon setup` in `cmd/daemon`, the
      hello's list in `session_test.go`; Rust `a_machine_carries_its_finish_setup_list_and_an_old_one_has_none`;
      TypeScript in `@app/client` (`client.requests.test.ts`).
- [x] T.8 P2, integration and e2e:go: the broker carries the list and clears it. `TestMachineViewCarriesItsSetupList`,
      `TestFinishSetupReachesTheApps`. Result: 2026-12-11, pass. `TestMachineViewCarriesItsSetupList` is a unit test
      in `broker/pkg/fleet` (the view is built there), with `TestASetupListIsBoundedAndKeyed` in the gateway; the
      e2e test on macOS. A heartbeat that changes the list is covered by unit tests only: in e2e it changes hourly.
- [ ] T.9 P2, e2e:web and e2e:apple: the computer's page shows the list. `machines/finish-setup.spec.ts`; `apple.yml`
      with `only=MachinesTests`. Result: e2e:web 2026-12-11, pass (`CI=1`, Mac width), with `MachineSetup.test.tsx`.
      e2e:apple parked: no Xcode on this machine, so no case was written; the Apple view is type-checked only.
- [ ] T.10 P3, release: a test tag publishes both images; `cosign verify` and the SBOM attestation pass. Result:
      parked: no release may be pushed from here and GitHub runs no job (billing). What ran, 2026-12-11:
      `images.test.mjs` (`mise run //tools:test`: local build, push signs and attests each digest and never a tag,
      refusals); `VERSION=0.0.0-t IMAGE_REPO=local.test/app mise run images` built both into Docker (broker 42.5 MB
      with ko, `broker -version` answers, `/ko-app` on `PATH`; web 98.6 MB, `/index.html` 200); syft 1.57.2 made SPDX
      2.3 SBOMs of both (53 and 71 packages); cosign 3.1.6 verified ko's own release image with the same keyless
      flags the stack uses, and refused it for another repository's identity. Waits for the owner: the first server
      release on GitHub, then `cosign verify` and `cosign verify-attestation --type spdxjson` on both.
- [ ] T.11 P3, the stack: `mise run configure` on a scratch server pulls and verifies the images; an unsigned tag is
      refused; `build.yaml` in `COMPOSE_FILE` builds from the checkout. Result: in part, 2026-12-11.
      `verify-images.test.mjs`, `configure.test.mjs`, `doctor.test.mjs` (stand-ins for Docker and cosign): the
      newest release is picked and checked before anything starts, an unsigned image starts nothing, no release
      builds from the checkout, an older `.env` keeps its secrets. `docker compose config` renders both ways, and
      `docker compose -p scratchbuild -f compose.yaml -f deploy/compose/build.yaml build broker web` built both. Not
      run: `mise run configure` on a scratch server (it rewrites `.env` and restarts the stack on this Mac, the
      owner's) and an unsigned tag pulled from GHCR (none is published).
- [ ] T.12 P4, release: darwin binaries signed and notarized (`codesign -dv`, `spctl`); a Mac self-updates to them and
      keeps its Screen Recording grant; `go test ./fleet -run Update` in `e2e/go`. Result: in part, 2026-12-11.
      `cd e2e/go && mise exec -- go test -count=1 -p 1 ./fleet -run Update` passes (`TestDaemonSelfUpdate`,
      `TestSupervisedDaemonUpdates`; the plan's `TestUpdateTakesTheSignedRelease` is the first of these).
      `mise run //worker/daemon:release:check` and a GoReleaser snapshot pass with the signing step skipped; with a
      self-signed certificate the step runs and fails the release (S1). Parked until R.1 (the Developer ID
      certificate in repository secrets) and a daemon release on GitHub: `codesign -dv` showing the team, `spctl -a
      -t exec` on a downloaded binary, and one self-update on a Mac with Screen Recording granted.
- [ ] T.13 P5, manual: the DMG opens with no warning on a Mac that never had the app. Result: in part,
      2026-12-11. `mac-release.test.mjs` (`mise run //tools:test`): on this Mac `hdiutil` made the DMG from a stand-in
      app, and attached read-only it held `<name>.app` beside an `Applications` link; signing with the release's
      keychain, notarizing (zipped app, `--wait`, staple only on Accepted) and the refusals ran with stand-ins.
      Parked: no Xcode on this Mac (the archive), no Developer ID certificate or notarization here, and Apple jobs
      are dispatched only through a release. Waits for R.1, an `apple` release on GitHub, then
      `spctl -a -t open --context context:primary-signature -v` and a first open on a Mac that never had the app.
- [x] T.14 P6, unit, integration and e2e:go: backups through the store; the limit; the move to the bucket.
      `mise run //broker:test`, `mise run //broker:integration`, `TestBackupsMoveToTheBucket`. Result: 2026-12-11
      pass. Unit: `backup` package on an in-memory store with refusals, the property `TestAMoveNeverLosesABackup`
      (checked to fail when the move skips its read-back), `TestABackupOverTheLimitKeepsTheOldOne`, and
      `TestBackupsLiveInTheBlobStoreOnDiskAndInABucket` in `internal/server` on a disk store and a fake bucket
      (`project/blob/blobtest`). Integration: `mise run //broker:integration` and `mise run //project:integration`
      pass (`TestAppServesAProjectsBackupAnd404WhenThereIsNone` now starts from an older broker's file). e2e:
      `cd e2e/go && mise exec -- go test -run 'TestBackupsMoveToTheBucket|TestTheBrokerKeepsASealedBackup|TestAProjectIsRestoredFromItsBackup|TestBlobsInABucket' ./chat ./files`
      pass; `TestBackupsMoveToTheBucket` is in `e2e/go/chat` (its helpers live there), not `onhost`.
- [x] T.15 P7, unit and integration: metrics on their own listener, off by default, no id in a label; Prometheus in
      the `metrics` profile scrapes it. Result: 2026-12-11 pass. Unit: `TestMetricsServeOnTheirOwnListener`,
      `TestNoMetricLabelHoldsAnID`, `TestHTTPCountsByListenerGroupAndStatusClass`, `TestCallsCountResultsAndTime`
      (`internal/metrics`), `TestMetricsAreOffByDefault` (`workspaces`), `TestMetricsNeedAListenerOfTheirOwn`
      (`cmd/broker`), `mise run //broker:check`. Integration:
      `TestMetricsServeOnTheirOwnListenerAndNotOnThePublicOne` (the real listeners; the app's `/metrics` is 404) and
      `TestTickTellsHowLateADueScheduleFired` (`project/schedules`). The profile: `docker compose config` with
      `COMPOSE_PROFILES=metrics` renders it; `prom/prometheus:v3.17.0` run with `deploy/prometheus/prometheus.yml`
      against a broker built from this commit (`-metrics 127.0.0.1:9100`, `broker` mapped to the host) gave
      `up{job="broker"} = 1` and the broker's series. The whole stack was not started with `mise run configure`.
- [ ] T.16 P1, manual: a real Windows 11 worker. Pair with the printed command as a standard user; approve; run a
      thread; reboot and log in, the computer is back; end the daemon in Task Manager, it is back; one self-update.
      Record S3 and S4 here too. Result: still owed (no real worker paired and rebooted). S3, 2026-12-12, run on
      Windows 11 24H2 at 9b44478c by the cloudpc session; UAC off: passed but for the standard-user half, which UAC
      off could not show (plan.md, S3). S4 not run.
- [ ] T.17 P8, manual: one night's stack backup is in the bucket, encrypted; restored on a scratch computer it gives a
      broker that starts and lists the projects. Result: in part, 2026-12-11, on this Mac in a throwaway compose
      project (`t17scratch`, its own volumes in the scratch folder): Postgres 18, OpenBao 2.6.6 with the repo's
      `server.hcl` and `bootstrap.sh` (which wrote the backup AppRole), SeaweedFS 4.56 and the backup image built
      from `deploy/docker/backup.Dockerfile`. `backup.sh once` four times with `BACKUP_KEEP=3` left three of each
      kind in `stack-backups/`, every file starting `age-encryption.org/v1` and holding no plaintext; decrypted with
      the offline key the dump is `PGDMP` and the snapshot gzip. Restored: `pg_restore` into a new Postgres gave the
      same 44 tables of a broker's migrated schema, and the released broker image (`local.test/app/broker`) started
      on it healthy; the snapshot restored into a new OpenBao on the same seal key gave back the old root token,
      `transit/`, `secret/broker` and the `backup` AppRole. `backup.test.mjs` (`mise run //tools:test`): retention,
      nothing removed when a file reads back different or a kind fails, refusals, the hour; `doctor.test.mjs` the
      backups section. Not run: a night on the owner's server (the 03:00 wait), the AppRole rewrite step of the
      restore, and projects listed through the app (they were counted in the database).
- [ ] T.18 `mise run check`, `mise run lint`, `mise run structure`, `mise run docs` at the last phase's commit. Result:
      2026-12-11, at the Finish commit: `mise run lint` (the Swift lane skipped: no SwiftLint here), `mise run
      structure`, `mise run docs`, `mise run //tools:check`, `mise run //worker/daemon:release:check` and actionlint
      pass. The whole `mise run check` was not run: P3 to P8 changed no Go, Rust or app code (P1, P2, P6, P7 ran
      their lanes' checks).
