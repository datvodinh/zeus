# Operations and release: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-10.
- [x] G.2 Prototype `prototype/finish-setup.html` (a computer's Finish setup list, web and Apple) approved by
      the owner. Drawn 2026-12-10; P2's app work waits for the approval. 2026-12-10.
- [x] G.3 Plan and checklists approved; every question answered (D1 to D5). 2026-12-10.

## P1: the daemon as a user service

- [x] P1.1 Spikes S2, S3, S5 run and recorded in the plan; the design corrected where they disprove it. 2026-12-11:
      S2 on Ubuntu 24.04 in Docker, S5 on this Mac from a local terminal with a throwaway label; S3 not run (no
      Windows computer), so the task's action is the restart loop the plan named as its fallback. The other distros
      of S2 and S5 over SSH stay open in the plan.
- [x] P1.2 Service text in a new package beside `broker/pkg/fleet`: LaunchAgent plist, `systemd --user` unit, logon
      task; values checked before they are written. Tests: T.1. 2026-12-11: `broker/pkg/userservice`, sh and
      PowerShell functions the scripts call; the values are only known on the computer, so the script checks them
      there; `tools/rename` sets the label from the bundle prefix.
- [x] P1.3 `install.sh`: stop a running daemon of the same path; write and start the service; `loginctl
      enable-linger`; `INSTALL_SERVICE=none`; `--service` for a paired computer; fall back to today's start. Tests: T.2, T.3.
      2026-12-11: `--service` asks the checked download `daemon paired` (new) before it moves it in; a service is
      stopped only where its file is there.
- [x] P1.4 `install.ps1`: register and start the logon task (restart on failure, no time limit, one instance);
      `INSTALL_SERVICE_ONLY`. Tests: T.2, T.16. 2026-12-11: the action is a loop script, `daemon-service.ps1`; the
      download is `daemon.new.exe` so it can be asked `paired`. Static tests and a PowerShell 7 parse only; T.16 waits
      for a Windows computer.
- [x] P1.5 Daemon: with `DAEMON_SERVICE` set, a healthy trial is stopped and the daemon exits 75. Tests: T.4, T.5.
      2026-12-11: `update.ErrRestart`; the trial gets an interrupt, then a kill after 10 s.
- [x] P1.6 Docs: `workers.md`, `onboarding.md` (`INSTALL_DIR`, `INSTALL_SERVICE`, `--service`, removal),
      `updates.md` (`DAEMON_UPDATE_TRIAL`, exit 75); `gaps.md` "Daemon as a service"; the D3 lines removed from
      `gaps.md` and `interaction-contract.md`. Tests: none, docs; `mise run docs` passes. 2026-12-11.

## P2: Finish setup

- [x] P2.1 `proto/`: `Machine.setup` (`SetupItem`: key, text, command); `mise run gen`. Tests: T.7. 2026-12-11:
      `SetupItem` also has `title`; `Heartbeat.setup` (`MachineSetup`) carries a changed list; `mise run gen` and
      `mise run //apps/apple:gen`; contract v1.72.
- [x] P2.2 Daemon: the list at start and hourly; `daemon setup` prints it; the install scripts call it last. Tests: T.7.
      2026-12-11: `worker/daemon/setup`; in the hello, and in a heartbeat only when it changed; `daemon setup
      -install-url`.
- [x] P2.3 Broker: the last list per computer in memory, on `Machine`. Tests: T.7, T.8. 2026-12-11: on the
      computer's session (`computers.Machine`), bounded; `computer.updated` when a heartbeat changes it; the broker
      writes its own address into the `service` command.
- [x] P2.4 Web: the list on the computer's page, as the prototype. Tests: T.9. 2026-12-11:
      `features/machines/MachineSetup.tsx`, first in the page's left column.
- [x] P2.5 Apple: the same on iPhone and Mac. Tests: T.9. 2026-12-11: `Features/Machines/MachineSetup.swift`, under
      the name on the computer's page and its Details. Written without Xcode: `swift format lint --strict` and a
      `swiftc` type-check of the app pass; the UI test is parked (T.9).
- [x] P2.6 Docs: `interaction-contract.md` line on Finish setup marked built; `apps.md`; `gaps.md`. 2026-12-11:
      also `onboarding.md` (Finish setup) and `workers.md`; the gaps row is now "Running while logged out".

## P3: released images

- [x] P3.1 Spike S6 recorded; release-please config so a web change releases the `server` component. 2026-12-11:
      a `web` component at `apps/pwa` linked to `server` (`linked-versions`), checked against release-please's own
      code, not on GitHub.
- [x] P3.2 `release.yml` `server` job: ko build and push, the web image, cosign keyless sign, SBOM attestation
      (`id-token: write`, `packages: write`). Tests: T.10. 2026-12-11: the job runs `mise run images`
      (`tools/release/images.sh`, `deploy/docker/broker.ko.yaml`); actionlint passes. Not run on GitHub (T.10).
- [x] P3.3 `compose.yaml` and `deploy/compose/web.yaml` on GHCR images; `deploy/compose/build.yaml`; `.env.example`.
      Tests: T.11. 2026-12-11: `IMAGE_REPO` and `BROKER_VERSION` name them; the broker is called as `broker` on
      `PATH` in both images.
- [x] P3.4 `configure.sh` and `doctor.sh` verify signatures; cosign pinned in mise. Tests: T.11. 2026-12-11:
      `deploy/scripts/verify-images.sh`, also before `mise run up`; cosign is pinned on the stack's tasks, not in
      `[tools]`; configure picks the newest `server-v*` tag or builds from the checkout.
- [x] P3.5 Docs: `run-a-broker.md` (the stack), `gaps.md` "Release images and installers", "Production stack".
      2026-12-11: also Released images in `run-a-broker.md`, `ci.md`, `deploy/AGENTS.md`, `tools/AGENTS.md`.

## P4: signed daemon binaries

- [x] P4.1 Spikes S1, S4 recorded. 2026-12-11: S1 in part (no Developer ID here), S4 not run (no Windows computer).
- [x] P4.2 `.goreleaser.yaml`: darwin signing and notarization from secrets; `release.yml` passes them to that step
      only. Tests: T.12. 2026-12-11: `notarize.macos`, on only when `MACOS_SIGN_P12` is set; secrets
      `APPLE_DEVELOPER_ID_P12_BASE64`, `APPLE_DEVELOPER_ID_P12_PASSWORD` (new) and the three `ASC_*` (reused).
      `goreleaser check` and a snapshot pass; the signed run waits for R.1 (T.12).
- [x] P4.3 Docs: `updates.md`, `worker/AGENTS.md`. 2026-12-11: Signed macOS binaries in `updates.md`.

## P5: the Mac app DMG

- [x] P5.1 `release.yml` `apple` job: archive, Developer ID sign in a temporary keychain, notarize, staple, DMG,
      upload; the TestFlight part of the TODO removed. Tests: T.13. 2026-12-11: the steps are
      `apps/apple/mac-release.sh` (`build`, `notarize`, `dmg`, `all`), tested in `tools/release/mac-release.test.mjs`;
      the job makes and deletes the keychain; actionlint passes. Not run (T.13).
- [x] P5.2 Docs: `apps.md` (how to install the Mac app), `ci.md`, `gaps.md`. 2026-12-11: also
      `apps/apple/README.md`.

## P6: backups in the blob store

- [x] P6.1 `broker/internal/worker/backup` on `blob.Store`: put, restore, download, drop. Tests: T.14. 2026-12-11:
      through a `backup.Store` interface `*blob.Store` meets (depguard keeps `project` out of the control side);
      `blob.Store.Size` added so the download keeps ranges; `-backup-max` (4 GiB) refuses a bigger backup and keeps
      the one before.
- [x] P6.2 The move of `<data>/backups/` into the store at first start. Tests: T.14. 2026-12-11: `MoveFrom` reads
      each copy back and removes the file only when the bytes match; a failed move keeps the file for the next start,
      a different backup already in the store keeps the file and is logged. Property test `TestAMoveNeverLosesABackup`.
- [x] P6.3 Docs: `run-a-broker.md` (S3 section, the volume comment in `compose.yaml`), `hosts.md`, `gaps.md` "Object
      storage". 2026-12-11: also `storage.md` (the blobs row) and the flag table (`-backup-max`).

## P7: metrics

- [x] P7.1 `-metrics` and `BROKER_METRICS_ADDR`; the series in the design; `prometheus/client_golang`. Tests: T.15.
      2026-12-11: `broker/internal/metrics` (client_golang v1.24.1); runs going and schedule lag cover the projects
      the broker holds; a `-metrics` port shared with another listener is refused.
- [x] P7.2 The stack: the listener inside the network, `METRICS_PORT`, the `metrics` profile with Prometheus. Tests: T.15.
      2026-12-11: `deploy/compose/metrics.yaml`, `deploy/prometheus/prometheus.yml`, `.env.example`, `configure.sh`
      (the ports it checks, `volumes/prometheus`).
- [x] P7.3 Docs: `run-a-broker.md` (flag table, the stack), `gaps.md`. 2026-12-11: also the series table under Logs,
      health and metrics, and `deploy/AGENTS.md`.

## P8: the stack's backup job

- [x] P8.1 The `backup` profile (daily at 03:00, the last 14 kept, D5), its script and settings in `.env.example`; `doctor` reminds to keep the
      keys apart. Tests: T.17. 2026-12-11: `deploy/compose/backup.yaml`, `deploy/backup/backup.sh`, a third released
      image (`deploy/docker/backup.Dockerfile`, on `postgres:18` with age and curl), an AppRole that may only read
      the raft snapshot (`bootstrap.sh`), `mise run backup`; each new file is read back before any older one goes.
- [x] P8.2 Docs: `run-a-broker.md` (backup and restore), `gaps.md` "Production stack". 2026-12-11: The stack's
      backups, with the restore steps; `deploy/AGENTS.md`.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/infrastructure/workers.md`, `onboarding.md`, `updates.md`,
      `run-a-broker.md`, `hosts.md`, `docs/product/apps.md`, `docs/product/interaction-contract.md`,
      `docs/engineering/ci.md`. 2026-12-11: P3 to P8 wrote `run-a-broker.md`, `updates.md`, `apps.md`, `ci.md` with
      their phases; `development.md`'s release row; `workers.md`, `onboarding.md`, `hosts.md` and the contract
      (P1, P2, P6) had nothing these phases change.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap (running while logged out without automatic
      login; Windows signing if S4 needs it). 2026-12-11: README, Left open; `gaps.md` rows Running while logged
      out, Release images and installers (the unrun releases, `shared/` and `project/`), Production stack, CI on the
      server, Windows worker (S4 and signing).
- [x] F.3 Moved to `finished/`, row added. 2026-12-14.
