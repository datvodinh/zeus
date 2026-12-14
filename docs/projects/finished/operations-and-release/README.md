# Operations and release

> Status, 2026-12-14: Finished. P1 to P8 built; the signed and published runs, the stack's move to released images
> and its backup job on the server, and the Windows worker wait for the owner ([Left open](#left-open)). See
> [Changed in the build](#changed-in-the-build).
> Scope: install scripts (`broker/pkg/fleet`), `worker/daemon` (supervised self-update, Finish setup), the broker
> (backups in the blob store, metrics), `proto/` (`Machine.setup`), the web and Apple apps (a computer's Finish setup
> list), `deploy/`, `compose.yaml`, `release.yml`; contract change yes (`Machine.setup`); migration none.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design and the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/finish-setup.html](prototype/finish-setup.html) | A computer's Finish setup list and the install script's end, waiting for the owner's approval |

## Why

A worker is meant to be a place that stays on ([workers](../../../product/infrastructure/workers.md)), and the broker
runs on a server from one stack ([run a broker](../../../product/infrastructure/run-a-broker.md)). Today a worker stops
at its next reboot, nothing signed or notarized is released, and the stack has no metrics and no backup job. These
are the [Machines and operations](../../../engineering/gaps.md#machines-and-operations) gaps that are about running the
system, not about what it does.

## Findings

Evidence at `35f28ca9` unless a row says otherwise. H1 to H9 were first written at `4c9148ea` and re-checked here.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | The install scripts start `daemon run` with `nohup` or a hidden `Start-Process`; nothing restarts it after a reboot, a logout or a crash | `broker/pkg/fleet/install.go:55,72` | A worker drops out at its first reboot |
| H2 | The sandbox sidecar is a flag or variable passed by hand (`-sidecar`, `DAEMON_SIDECAR`); the install scripts never set it | `worker/daemon/cmd/daemon/main.go:82`, `broker/pkg/fleet/install.go:54-55` | No computer has desktops unless someone knows the flag |
| H3 | The broker image and the Apple release are `echo TODO` steps; GoReleaser builds the daemon unsigned and not notarized | `.github/workflows/release.yml:44,101`, `worker/daemon/.goreleaser.yaml:3` | No release a person can install without building it |
| H4 | Sealed project backups are written to `<data>/backups` with plain file calls, never through the blob store | `broker/internal/server/server.go:266`, `broker/internal/worker/backup/backup.go:241-274`, `restore.go:33,85` | A broker on S3 still needs its disk kept |
| H5 | The stack's LiveKit is the `livekit` profile in dev mode on loopback; there is no metrics listener and no backup service; the broker and web images are built from the checkout | `deploy/compose/livekit.yaml:1-10`, `compose.yaml:18-23`, `deploy/compose/web.yaml:6-9` | A server broker cannot be watched or restored without work of its own |
| H6 | No self-hosted Linux runner is registered and `RUNNER_STATUS_TOKEN` is not set; `ci.yml` falls back to hosted runners | `.github/workflows/ci.yml:79-90`, [ci.md](../../../engineering/ci.md#where-a-job-runs) | Every Linux job uses hosted minutes |
| H7 | `install.ps1` and the Windows download are tested; a real Windows worker is not | `e2e/go/fleet/windows_install_test.go:21-24`, [gaps.md](../../../engineering/gaps.md#machines-and-operations) | Windows support is a claim |
| H8 | Runs move only when a computer has been away for `-move-after`, is revoked, or loses a credential; never to a better one that frees up. (Corrected: the old evidence, `project/threads/moves.go:16-80`, is `Restart`, not the trigger) | `broker/internal/gateway/daemon.go:157-163` | Dropped from the design (D3) |
| H9 | `INSTALL_DIR` is in no doc. `DAEMON_UPDATE_TRIAL` is in no doc but is not a setting: the updater sets it on the trial process and the trial reads it. (Corrected: `BROKER_APPLE_URL` and `BROKER_APNS_URL` are documented) | `broker/pkg/fleet/install.go:48`, `worker/daemon/update/update.go:275,315`, `docs/product/infrastructure/run-a-broker.md:93-94` | Operators cannot find `INSTALL_DIR`; someone may set the trial variable by hand |
| H10 | Self-update starts the new binary as a child in its own process group and the old process exits once it is healthy | `worker/daemon/update/update.go:263-301`, `worker/daemon/harness/procgroup/procgroup_unix.go:11-13`, `worker/daemon/cmd/daemon/main.go:134` | Under a service manager the healthy child is either killed with the old one (systemd stops the whole cgroup) or lives beside a second copy the manager starts (launchd, a guess). A service needs its own update path |
| H11 | `install.sh` replaces the binary and starts another `daemon run` without stopping one that runs; `install.ps1` stops it by path first | `broker/pkg/fleet/install.go:51-55` and `:66` | Running the script again on Linux or macOS leaves two daemons |
| H12 | The started daemon inherits the shell's `PATH`; a LaunchAgent or a `systemd --user` unit gets a short system `PATH` (a guess for both, checked in S2 and S5) | `broker/pkg/fleet/install.go:55`; the harness binaries are found with `exec.LookPath` in `worker/daemon/daemon.go:161` | Under a service a computer would lose its harness CLIs (`claude` in `~/.local/bin` or Homebrew) |
| H13 | A computer reports what it has (harnesses, screens, sandbox) but no list of what is missing; the contract already promises a Finish setup list in Machines | `proto/protocol/v1/common.proto:161-191`, `worker/daemon/daemon.go:145-173`, `docs/product/interaction-contract.md:152` | Nothing can show what to finish |
| H14 | The blob store already moves files from disk to a bucket at first start and names blobs with `^[A-Za-z0-9_.-]{1,128}$` | `project/blob/s3.go:96-114`, `project/blob/blob.go:27` | Backups can reuse it, with the same move |
| H15 | The Go code serves no metrics: no Prometheus handler, no `expvar` | a search of `broker`, `project`, `shared`, `worker` for `prometheus`, `/metrics` and `expvar` finds none | The operator sees only the health check (`compose.yaml:70-75`) |
| H16 | App Store Connect API keys are already repository secrets for the TestFlight fallback | `.github/workflows/testflight.yml:32-33,68-79` | Notarization can use the same key; only a Developer ID certificate is new |

## What stays

- One stack whose `.env` decides what it runs; nothing here is split by environment.
- The install needs no root and no admin. The daemon runs as the person who ran the command.
- GoReleaser builds the daemon into R2 and the GitHub release; the release key signs the manifest offline; the daemon
  pins that key at install and checks every update against it.
- Xcode Cloud uploads the iPhone app to TestFlight. `testflight.yml` stays the fallback.
- The backup key and how a sealed project backup is made and restored (`broker/internal/worker/backup`).
- Moves: only when a computer is away, revoked or loses a credential (D3).
- LiveKit in the stack as it is (D2); the sidecar's install (D1).

## Design

### 1. The daemon as a user service (H1, H10, H11, H12; D4)

The install scripts write a user service and start it. Nothing needs root or admin.

| OS | What the script writes | How it starts | Runs while nobody is logged in |
| --- | --- | --- | --- |
| macOS | `~/Library/LaunchAgents/<label>.plist`: `daemon run`, `KeepAlive` true, `RunAtLoad` true, log in `~/Library/Logs/daemon.log` | `launchctl bootout` the old one, then `launchctl bootstrap gui/$UID` | No: a LaunchAgent needs a login. Finish setup asks for automatic login (admin, once) |
| Linux | `~/.config/systemd/user/daemon.service`: `Restart=always`, `RestartSec=5`, log in the journal | `systemctl --user daemon-reload`, `enable --now`; then `loginctl enable-linger "$USER"` | Yes, with linger. If `enable-linger` is refused, Finish setup gives the one `sudo` command |
| Windows | A scheduled task for the current user: at logon, restart on failure, no time limit (the default stops a task after 3 days), one instance | `Register-ScheduledTask`, then `Start-ScheduledTask` | No: a logon task needs a logon. Finish setup asks for automatic logon (admin, once) |

- **Names.** The files and the task use the neutral names the scripts already use (`daemon`); the launchd label is a
  neutral reverse-DNS name that `tools/rename` rewrites with the rest.
- **Environment.** The unit carries the `PATH` of the shell that ran the script, so the harness CLIs it found are
  found again, and `DAEMON_SERVICE` (`launchd`, `systemd` or `task`). Variables the agent-sandboxes project decides
  for the sidecar (D1) go in the same place when it ships.
- **One daemon.** Before it starts the service, `install.sh` stops a `daemon run` of the same binary path, as
  `install.ps1` already does, and stops the service if one was there.
- **No service manager.** Where none is reachable (a container, Linux with no user systemd, `INSTALL_SERVICE=none`),
  the script starts the daemon as today and Finish setup says it will not come back after a reboot.
- **Already paired.** `sh -s -- --service` (and `$env:INSTALL_SERVICE_ONLY=1` on Windows) writes and starts the
  service on a computer that is already paired, with no setup code. Finish setup shows that command to a computer
  installed before this change.
- **Self-update under a service.** With `DAEMON_SERVICE` set, the trial runs as today. When the new version is
  healthy, the old process stops the trial and exits with code 75; the manager starts the binary at the same path,
  which is now the new one. The manager owns the only daemon process at every moment; the price is one reconnect.
  Without `DAEMON_SERVICE` the update works as today. The update still waits for no runs to be going.
- **Removal.** Unpairing does not remove the service; `workers.md` names the files and commands to remove it by hand.

```mermaid
sequenceDiagram
  participant M as Service manager
  participant O as daemon (old)
  participant N as daemon (trial)
  O->>N: start trial (DAEMON_UPDATE_TRIAL)
  N-->>O: healthy (update-healthy file)
  O->>N: stop
  O->>M: exit 75
  M->>M: start the binary at the same path (the new version)
```

### 2. Finish setup (H13; D4)

The daemon works out what is missing at start and again each hour, and sends it with its facts. The list is
`Machine.setup`: each item a key, a sentence, and the command that fixes it when there is one. The broker keeps the
last list in memory beside the load and passes it on; no migration. The install script prints the same list at the
end (`daemon setup`).

| Key | When | What it says |
| --- | --- | --- |
| `service` | `DAEMON_SERVICE` is unset | It will not come back after a reboot; the `--service` command |
| `linger` | Linux, linger off | It stops when you log out; `sudo loginctl enable-linger <user>` |
| `autologin` | macOS or Windows, automatic login off | It waits for a login after a reboot; how to turn on automatic login |
| `harness` | No host harness CLI on the unit's `PATH` | Which CLI to install for a coordinator |
| `sidecar` | Decided by agent-sandboxes (D1) | Not built here |

The web and Apple apps show the list on the computer's page, under its name, until it is empty. The screen is drawn
first in [prototype/finish-setup.html](prototype/finish-setup.html) (G.2). An Inbox row for it, which the contract names, is not in this
project.

### 3. Released images (H3, H5)

- The broker release (`server` component) builds the broker with ko on `gcr.io/distroless/static-debian12:nonroot`
  (the base the Dockerfile uses) for `linux/amd64` and `linux/arm64`, pushes it to GHCR as `broker:<version>`, signs it
  with cosign keyless (GitHub OIDC) and attaches an SPDX SBOM as a signed attestation. The web image is built from
  `deploy/docker/web.Dockerfile`, pushed as `web:<version>`, signed the same way. One version for both, as
  `deploy/compose/web.yaml:6` already assumes.
- `compose.yaml` names the GHCR images at `BROKER_VERSION`. The `build:` sections move to
  `deploy/compose/build.yaml`, which `.env` adds through `COMPOSE_FILE` to build from the checkout instead.
  `mise run configure` writes the newest release into `BROKER_VERSION` and checks each image's signature with cosign
  before it starts the stack; `doctor` checks it again.

### 4. Signed daemon binaries (H3)

- **macOS: signed with a Developer ID and notarized.** GoReleaser signs and notarizes the two darwin binaries from
  Linux (its quill support) before `checksums.txt`, so the offline `release sign` covers the signed bytes. A bare
  binary cannot be stapled; Gatekeeper fetches the ticket online. Why: a stable signing identity keeps the Screen
  Recording and Accessibility grants across self-updates, which an ad hoc signature changes every build (a guess,
  checked in S1). The certificate and the App Store Connect key come from repository secrets only.
- **Windows: not signed in this project.** `Invoke-WebRequest` saves the file without the mark of the web, so
  SmartScreen should not ask (a guess, S4); an Authenticode certificate costs money each year. If S4 shows Defender
  or SmartScreen blocking the daemon, signing becomes a question for the owner.
- **Linux:** unchanged. The signed manifest covers it.

### 5. The Mac app as a notarized DMG (H3, H16)

The `apple` job of `release.yml` on the self-hosted Mac: `tuist generate`, archive the Mac app signed with the
Developer ID Application certificate (imported into a temporary keychain that the job deletes), notarize with
`notarytool` and the App Store Connect key already in secrets, staple, wrap in a DMG, sign, notarize and staple the
DMG, and upload it to the `apple` GitHub release. Nothing takes the Mac's screen. Xcode Cloud keeps TestFlight; the
TODO's fastlane step goes.

### 6. Sealed backups in the blob store (H4, H14)

`backup.Service` takes the broker's `blob.Store` in place of a folder. A project's backup is put as `backup-<project>`
under that project, so it lands on disk or in the bucket as every other blob does, sealed by `blob.key` over the
backup key's own seal. Restore, the download route and turning backups off read and delete through the store. On the
first start, each file in `<data>/backups/` is put into the store and then removed, as blobs move to a bucket today.

Changed in the build (2026-12-11):

- `backup` may not import `project` (depguard `control-no-project`), so it takes a `backup.Store` interface that
  `*blob.Store` meets; the server passes the workspace's store. `blob.Store` gained `Size`, the plain size worked
  out from the sealed one, so the download still answers ranges (206) and sends a length.
- The move reads each copy back from the store and removes the file only when the bytes are the same. When the store
  already holds a backup of that project it is compared, not overwritten: the same bytes end a move that stopped
  before it removed the file; other bytes are a newer backup, so the file stays and the log names it. A failed move
  keeps the file and the next start tries again; `.make-*` files an older broker left half-written are removed.
- A size limit: `-backup-max` (`BROKER_BACKUP_MAX_BYTES`, 4 GiB). A bigger backup is refused and the one before stays.
- The sealed data key the apps list is kept in memory from each backup's start, so a list reads nothing from the
  bucket.
- `TestBackupsMoveToTheBucket` is in `e2e/go/chat`, beside the backup and restore tests whose helpers it uses, not in
  `e2e/go/onhost`.

### 7. Metrics (H15)

The broker serves Prometheus metrics on a listener of its own, `-metrics` (`BROKER_METRICS_ADDR`), off unless set,
never on the public address. The stack sets it inside its network and publishes it on `127.0.0.1:${METRICS_PORT}`;
the `metrics` profile adds one Prometheus on loopback that scrapes it.

- What: Go runtime and process; computers online; runs going; app sockets open; HTTP requests by route group and
  status; daemon hellos refused; OpenBao and bucket calls by result and their time; scheduler lag; the age of the
  newest sealed backup and backups that failed.
- No label holds a workspace, project, computer or person, so nothing private leaves and the series stay few.
- Choice and confidence: Prometheus text through `prometheus/client_golang`, 75%. Every common collector reads it
  (Prometheus, Grafana Alloy, Datadog, an OpenTelemetry collector), and it needs no push target. It changes if the
  owner wants OpenTelemetry push for traces too.

Changed in the build (2026-12-11):

- The series are in `broker/internal/metrics` with names under `broker_` (listed in
  [run-a-broker.md](../../../product/infrastructure/run-a-broker.md#logs-health-and-metrics)). Labels are fixed sets:
  the route group is the first segment under `/v1` from a list of the broker's own (`other` otherwise, `web` outside
  `/v1`), and the status is its class (`2xx`), so a made-up path never becomes a series.
- OpenBao and bucket calls are counted by wrapping their HTTP transport: the Transit clients' and a new
  `blob.S3.Transport`.
- `broker_runs_going` and `broker_schedule_lag_seconds` cover the projects the broker holds itself. A project on its
  computer runs and schedules there, and daemon metrics are out of scope.
- The broker refuses a `-metrics` address on the port of another of its listeners.
- In the stack the listener is `0.0.0.0:9100` inside the network, published on `127.0.0.1:${METRICS_PORT:-9100}`;
  Prometheus (`prom/prometheus:v3.17.0`) keeps 15 days in `volumes/prometheus`, its page on
  `127.0.0.1:${PROMETHEUS_PORT:-9090}`.

### 8. The stack's backup job (H5; D5)

A `backup` profile adds a service that, on a schedule, writes a Postgres dump and an OpenBao raft snapshot, encrypts
both to an age public key from `.env` (the private key stays offline, like the release key), and puts them in the
stack's bucket under `stack-backups/`. It keeps the data folder's keys (`blob.key`, `ca.pem`) out: a backup holding
the key beside what it opens protects nothing, so `doctor` reminds the operator to keep one copy of those apart. It runs
daily at 03:00 server time and keeps the last 14 of each; the hour, the count and the age key are settings in `.env`
(D5).

### 9. The owner's steps and docs (H6, H7, H9)

- Register the self-hosted Linux runner and set `RUNNER_STATUS_TOKEN` (deployment checklist R.9).
- Pair a real Windows computer, see it survive a reboot, run a thread, update (test checklist T.16).
- Document `INSTALL_DIR`, `INSTALL_SERVICE` and `--service` in onboarding; `DAEMON_UPDATE_TRIAL` in updates.md as set
  by the updater only; `BROKER_METRICS_ADDR` in run-a-broker.md.
- Remove the "Moves to a better machine" row from `gaps.md` and "moving when a better one frees up is not built" from
  `interaction-contract.md` (D3).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Should the install set up the sidecar wherever Docker or Podman exists (H2) | Yes; ask in Finish setup | Decide with [agent-sandboxes](../../agent-sandboxes/README.md) D4 | 60%: that project already designs desktops by default | Defer to agent-sandboxes; this project installs whatever it decides, nothing more now | The owner, 2026-12-10 |
| D2 | LiveKit on a server (H5): in the stack or the operator's own | In the stack with TURN; the operator's own | Wait for [remote-desktop](../../remote-desktop/README.md), which replaces LiveKit for screens | 70%: that project removes the need | Wait for remote-desktop; not built here | The owner, 2026-12-10 |
| D3 | Moves to a better computer (H8) | Build; drop from the design | Drop until placement has pins ([persistent-agents](../../persistent-agents/README.md)) | 55%: a move costs a checkpoint and a restart | Dropped; revisit with pins in persistent-agents. The design line and the gaps row go when this ships | The owner, 2026-12-10 |
| D4 | How does the daemon survive reboots (H1) | User services; system services with admin; leave it | User services written by the install scripts: LaunchAgent, `systemd --user` with linger, a logon scheduled task; no root or admin; a Finish setup list of what is missing | 80%: the contract's install without admin (`interaction-contract.md:152`) | User services as recommended, plus Finish setup | The owner, 2026-12-10 |
| D5 | What the stack's backup job keeps, where, and for how long (design 8) | Postgres and OpenBao, encrypted with age, to the bucket; the same on disk in `volumes/backups` only; no job, a documented command | To the bucket, encrypted with age, daily at 03:00 server time, the last 14 kept, all three settable in `.env` | 65%: the bucket is what survives losing the server; 14 days is a common default, not measured | As recommended: to the bucket, encrypted with age, daily at 03:00 server time, the last 14 kept, all three settable in `.env` | The owner, 2026-12-10 |

## Changed in the build

| Phase | What changed | Why |
| --- | --- | --- |
| P1 | The Windows task's action is a loop script, `daemon-service.ps1`, that starts `daemon run` again 5 s after any exit; the task keeps restart on failure, no time limit and one instance | S3 could not be run here. Task Scheduler restarts a task whose action fails to start, not one whose program exits, so exit 75 needs the loop the plan named as S3's fallback |
| P1 | `daemon paired` is a new subcommand; `--service` and `INSTALL_SERVICE_ONLY` ask the checked download before it is moved in, and `install.ps1` downloads to `daemon.new.exe` | A computer that never paired is refused before anything changes, by the daemon itself rather than the script reading its files; Windows runs only a file named `.exe` |
| P1 | The scripts stop a service only where its file is there, and the service also carries `XDG_CONFIG_HOME` and `DAEMON_STATE_DIR` when the shell had them | A run in another home (a test's) never reaches the person's launchd or systemd; the daemon's state folder follows those two |
| P1 | The trial is asked to stop with an interrupt and killed after 10 s | It closes its socket and records like any stopped daemon |
| P1 | The label is `io.app.daemon` in code; `tools/rename` sets it to the bundle prefix plus `.daemon` | The product's name lives only in `product.json` |
| P2 | `SetupItem` is `key`, `title`, `text`, `command`, and one pair of sentences serves the apps and the script: "Run this once on this computer; it needs sudo:" where the prototype's script said "Run once, with sudo:", and "this computer" where its page named the computer | The daemon owns the words, so a later key needs no app change; the daemon does not know the name you gave the computer |
| P2 | The broker writes its own address into the `service` command; the script passes it to `daemon setup -install-url` | The daemon knows only the daemon address, not the public one |
| P2 | The hello carries the list and `Heartbeat.setup` (`MachineSetup`, a list of its own) carries it only when it changed; the contract is v1.72 | No new request, and "nothing left" differs from "not sent" |
| P2 | `linger` is read from `/var/lib/systemd/linger/<user>` on a computer booted with systemd; `harness` counts any agent CLI the account has | `loginctl show-user` fails for a user with no session; the daemon does not know which harnesses the broker lets host a coordinator |
| P2 | On the iPhone the list is on the computer's page and its Details, not under Settings > Machines; the Apple apps ask again when the computer comes back online | Machines is a tab since v1.57; the Apple pages read `machine.list`, which no event updates |
| P3 | The web app is a release-please component of its own (`web`, at `apps/pwa`, without its `e2e` and `desktop`), linked to `server` with `linked-versions`: a change to either releases both at one version | S6: no release-please option adds a path to a package |
| P3 | The images are built by `tools/release/images.sh` (`mise run images`); `release.yml` runs it with `PUSH=1`. The web image's build stages run on the builder's own platform | One script for the release and a local build; the web build is the same on both platforms, so it runs once with no emulation |
| P3 | The broker is on `PATH` as `broker` in both images (ko puts it at `/ko-app/broker`; the Dockerfile at `/usr/local/bin/broker`), and the stack, its scripts and tasks call it so | ko chooses the path; one name works in both. A running image built before this answers `broker health` only once `mise run up` rebuilds it |
| P3 | `.env` names the images with `IMAGE_REPO` (from the checkout's GitHub origin) and `BROKER_VERSION` (the newest `server-v*` tag, read with `git ls-remote`). No origin on GitHub or no release: `dev` with `build.yaml`, and `IMAGE_REPO=local` | No GitHub API call, so a private repository works with the server's own git credentials |
| P3 | The signature is checked by `deploy/scripts/verify-images.sh`, for the identity `release.yml@refs/heads/main` of that repository, before `configure` and `mise run up` start the stack, and in `doctor`. `IMAGE_SIGNER` or `IMAGE_KEY` for images signed elsewhere. The check is by tag; compose then pulls the tag | `up` is the upgrade path, so it checks too. Pinning digests in `.env` was left out to keep one value a release; a tag changed between the check and the pull needs write access to the registry |
| P3 | cosign is pinned on the stack's tasks (`configure`, `up`, `doctor`, `images`), not in `[tools]` | Every CI job installs `[tools]`; only the stack needs cosign |
| P4 | Signing is on only when `MACOS_SIGN_P12` is set, so a desk build and a release without the secrets still build (ad hoc, as before). The secrets are `APPLE_DEVELOPER_ID_P12_BASE64` and `APPLE_DEVELOPER_ID_P12_PASSWORD`, beside the `ASC_*` key already there | No secret on a desk; the release should not stop before the owner adds the certificate (R.1) |
| P5 | The job's steps are a script, `apps/apple/mac-release.sh` (`build`, `notarize`, `dmg`, `all`), beside `mac-install.sh`; the job only writes the signing files, makes the keychain, runs `all`, uploads, and always deletes the keychain. The app is exported with `developer-id` for Apple silicon only, with the hardened runtime | The steps can be tested off GitHub; the Rust core has one Mac slice (as `mac-install.sh`) |
| P8 | The job is a third released image (`backup`, from `postgres:18` with age and curl) running `deploy/backup/backup.sh`; it talks to the bucket with `curl --aws-sigv4`, keys in a config file, not an S3 CLI | The `pg_dump` must match the server's major version; curl is already in the image |
| P8 | OpenBao's snapshot comes through an AppRole of its own, `backup`, whose policy only reads `sys/storage/raft/snapshot`; `bootstrap.sh` writes it to `volumes/openbao/approle-backup` where that folder is the stack's user's, and a stack whose `init.json` is gone gets it only after the owner puts the file back once | The root token is taken off the server after setup; a folder Docker made as root must not stop `openbao-init` and with it the broker |
| P8 | A new file is read back from the bucket and compared before anything is removed, and each kind is pruned on its own: a failed snapshot still writes and prunes the dump. Retention is by name, which carries the UTC time | "Never delete a backup before the new one is written and verified" |
| P8 | The run's result is in `volumes/backup/last` (and `last-ok`); `doctor` checks the age key, the AppRole, a good run within two days, reminds to keep the keys apart, and no longer asks for a local OpenBao snapshot while the profile runs. `mise run backup` runs one now | The operator sees a missed night without reading logs |
| P8 | The hour follows the server's `/etc/localtime`, mounted read-only | "03:00 server time" |

## Left open

What the build could not finish here, 2026-12-11. Each waits for the owner; the gaps are in
[gaps.md](../../../engineering/gaps.md#machines-and-operations).

| What | Why it is open | The owner's step |
| --- | --- | --- |
| Signed and published runs: the first server, daemon and apple releases (T.10, T.12, T.13) | No certificate or registry token on the build machine, and GitHub runs no job (account billing) | Add `APPLE_DEVELOPER_ID_P12_BASE64` and `APPLE_DEVELOPER_ID_P12_PASSWORD` (R.1; `APPLE_TEAM_ID` and the `ASC_*` key are there); merge a release PR of each component; then the checks in T.10, T.12, T.13. A private repository: make the GHCR packages public or `docker login ghcr.io` on the server |
| The stack on released images and its backup job on the server (T.11, T.17, R.3, R.13) | `mise run configure` rewrites `.env` and restarts the owner's stack; not run from here | `mise run configure` once after pulling (it adds `deploy/compose/build.yaml` while `BROKER_VERSION=dev`, and the backup AppRole needs `init.json` back for one `openbao-init` run); an age key pair made offline, its public line as `BACKUP_AGE_RECIPIENT`, `backup` in `COMPOSE_PROFILES`; one night's backup restored on a scratch computer |
| Spike S1's grant across an update; S4 on Windows; S2 on Debian, Fedora and Arch; S5 over SSH | No Developer ID, no Windows computer, no such machines here | With the first signed daemon release, one self-update on a Mac with Screen Recording granted; T.16 on a Windows 11 worker |
| The self-hosted Linux runner (R.9) | The owner's server | Register it and set `RUNNER_STATUS_TOKEN` |
| A change under `shared/` or `project/` releases nothing | release-please counts each component's own folder only | A question for a later project: link the server and daemon to them as `web` is linked |

## Out of scope

- The CI checks themselves ([checks-cover-everything](../checks-cover-everything/README.md)); a project's records and
  standby ([project-host-resilience](../../project-host-resilience/README.md)).
- The sidecar at install (D1, agent-sandboxes); live screens on a server (D2, remote-desktop); moves to a better
  computer (D3).
- Authenticode for Windows unless S4 shows it is needed; signed Linux packages.
- Running while logged out on macOS or Windows without automatic login; an uninstall command; an Inbox row for
  Finish setup.
- Daemon metrics, dashboards and alerts; a second broker.
