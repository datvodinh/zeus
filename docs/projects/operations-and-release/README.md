# Operations and release

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; design and questions next;
> nothing built.
> Scope: install scripts, daemon, deploy/, compose.yaml, release.yml, CI; no contract change; no migration.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

A worker is meant to be a place that stays on ([workers](../../product/infrastructure/workers.md)), and the broker
is meant to run on a server from one stack ([run a broker](../../product/infrastructure/run-a-broker.md)). Today a
worker stops at the next reboot, nothing signed or notarized is released, and the stack leaves out live screens on a
server, metrics and backups. These are the [Machines and operations](../../engineering/gaps.md#machines-and-operations)
gaps that are about running the system, not about what it does.

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | The install scripts start `daemon run` with `nohup` or a hidden `Start-Process`; nothing restarts it after a reboot | `broker/pkg/fleet/install.go:55,72` | A worker drops out at its first reboot |
| H2 | The sandbox sidecar is a flag passed by hand (`-sidecar`); the install scripts do not set it up | `broker/pkg/fleet/install.go` | No computer has desktops unless someone knows the flag |
| H3 | The broker image and the Apple release are `echo TODO` steps; the daemon's binaries are unsigned and not notarized | `.github/workflows/release.yml:44,101` | No release a person can install without building it |
| H4 | Sealed project backups are written to `<data>/backups`, never to the bucket | `broker/internal/server/server.go:266` | A broker on S3 still needs its disk kept |
| H5 | The stack has LiveKit only on loopback, no metrics and no backup job; its images are built from the checkout | `compose.yaml`, `deploy/compose/` | A server broker has no live screens without a LiveKit of its own |
| H6 | No self-hosted Linux runner is registered and `RUNNER_STATUS_TOKEN` is not set | [ci.md](../../engineering/ci.md#where-a-linux-job-runs) | Every Linux job uses hosted minutes |
| H7 | `install.ps1` and the Windows download are tested; a real Windows worker is not | [gaps.md](../../engineering/gaps.md#machines-and-operations) | Windows support is a claim |
| H8 | Moves happen only when a computer goes offline, is revoked or loses a credential; never to a better one that frees up | `project/threads/moves.go:16-80` | A thread stays on a slow computer |
| H9 | `INSTALL_DIR` in `install.sh`, `BROKER_APPLE_URL`, `BROKER_APNS_URL` and `DAEMON_UPDATE_TRIAL` are read and named in no doc | `install.go:48`, `broker/cmd/broker/main.go:94,103`, `worker/daemon/update/update.go:66` | Operators cannot find them |

## What stays

One stack whose `.env` decides what it runs; GoReleaser into R2 for the daemon; Xcode Cloud for TestFlight; the
self-update from a signed manifest.

## Design

To write at stage 2: a LaunchAgent, a `systemd --user` unit with linger and a logon task from the install scripts, with
a "Finish setup" list (H1, H2); the broker image with ko, cosign and an SBOM, and a notarized Mac build (H3); backups
through the same blob store as files (H4).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Should the install set up the sidecar wherever Docker or Podman exists (H2) | Yes; ask in Finish setup | Decide with [agent-sandboxes](../agent-sandboxes/README.md) D4 | 60%: that project already designs desktops by default | | |
| D2 | LiveKit on a server (H5): in the stack or the operator's own | In the stack with TURN; the operator's own | Wait for [remote-desktop](../remote-desktop/README.md), which replaces LiveKit for screens | 70%: that project removes the need | | |
| D3 | Moves to a better computer (H8) | Build; drop from the design | Drop until placement has pins ([persistent-agents](../persistent-agents/README.md)) | 55%: a move costs a checkpoint and a restart | | |

## Out of scope

The CI checks themselves ([checks-cover-everything](../checks-cover-everything/README.md)), a project's records and
standby ([project-host-resilience](../project-host-resilience/README.md)).
