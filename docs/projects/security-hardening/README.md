# Security hardening

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; design and questions next;
> nothing built.
> Scope: broker, daemon, project side, install scripts, Tauri shell; contract change likely (pairing fingerprint, step-up);
> migration none expected.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

The trust chain from a new computer to a run's secrets has holes that the design closes and the code does not:
a computer is approved without proof it is the one you ran the command on, the first daemon download is trusted on
web TLS alone, a stolen session cookie can approve its own computer, and some keys the broker holds sit in its data
folder. Each is a row in [gaps.md](../../engineering/gaps.md#security); together they decide whether the first small
team can trust a worker with production credentials ([product target user](../../product/model.md#who-it-is-for)).

Sandboxing and egress are not here: [agent-sandboxes](../agent-sandboxes/README.md) owns them, and secret values out
of the agent's context belong to [connectors](../connectors/README.md).

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | The first daemon download is run with no checksum or signature check; the signed manifest is used only for later updates | `broker/pkg/fleet/install.go:51,68`, `:142-147` | The CA pin and release key compiled into the daemon are only as good as the first download |
| H2 | Pairing shows name, OS and role, no fingerprint of the machine key | `project/inbox/approvals.go:407` | Someone with a leaked setup code gets a card that looks like yours |
| H3 | Approving a computer asks for no step-up: `SteppedUp` is called only for the real screen | `broker/internal/server/desktops_host.go:36`, `project/desktops/screen.go:135` | A stolen session cookie can make a setup code and approve its own computer |
| H4 | Opening VS Code on a worker asks for no passkey either | [gaps.md, VS Code on a worker](../../engineering/gaps.md#the-web-apps-navigation-2026-12-06) | A stolen session reaches a terminal |
| H5 | The machine key is a `machine.key` file on every OS; the package comment says "OS keystore" | `worker/daemon/utils/keystore/keystore.go:19`, `doc.go:1` | The key is readable by any process of the user |
| H6 | `blob.key` and the owner setup token are files in the data folder; a `ca.key` taken into OpenBao stays on disk | `project/blob/blob.go:67`, `broker/internal/gateway/workspaces/host.go:88` | A copy of the data folder is enough to read project files |
| H7 | `RunAssigned.task_token` is on the wire and never set | `proto/protocol/v1/runs.proto:20` | Runs are told apart only by the daemon's mTLS identity |
| H8 | Every computer action is reported as plain `cu_action`; policy would ask for `cu_action:send`, `buy`, `delete`, but nothing sends them | `worker/daemon/hook/hook.go:60`, `project/policy/policy.go:342` | A computer-use agent sends, buys and deletes without asking ([approvals](../../product/agents/approvals.md#approvals-and-policy)) |
| H9 | The relay call is not sealed and the CA key signs the relay tokens; the relay now carries whole app requests (`RelayCall.request`), not only `host_info` | `proto/protocol/v1/machines.proto:184`, `broker/internal/gateway/relay/relay.go:85`, `broker/pkg/pairing/ca.go:196` | The broker reads every relayed request; one key signs both certificates and tokens |
| H10 | Sign-ins are not written to `audit` | `broker/pkg/auth` | No record of who signed in from where |
| H11 | The Tauri desktop sets `csp: null` | `apps/pwa/desktop/src-tauri/tauri.conf.json:13` | Any injected script runs with the shell's rights |

## What stays

Mutual TLS between daemon and broker, the CA and its 24-hour certificates, passkeys and step-up as they are, the
policy order (deny, short list, allow), and the egress proxy.

## Design

To write at stage 2. Starting points: a checksum and signature check in `install.sh` and `install.ps1` against the
manifest the broker already signs (H1); a short fingerprint printed by `daemon pair` and shown on the card (H2);
step-up on `machine.decide approve`, the Inbox pair card and the editor's open (H3, H4); the OS keystore behind the
existing keystore package (H5); every key into OpenBao when `-bao` is set (H6).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Which of H1 to H11 come first | All in one pass; the trust chain first (H1, H2, H3, H4), keys after | The trust chain first | 75%: those are reachable from outside; the keys need a stolen disk | | |
| D2 | Should the relay be sealed end to end (H9) | Seal now; keep it readable until team workspaces | Decide with [team-workspaces](../team-workspaces/README.md) | 50%: sealing changes what the broker can route | | |
| D3 | Task tokens (H7): build them or drop the field | Build; drop | Drop, keep mTLS plus `ownRun` | 60%: nothing needs a token a daemon could not already prove | | |

## Out of scope

Sandboxes and egress ([agent-sandboxes](../agent-sandboxes/README.md)), secret values in a run
([connectors](../connectors/README.md)), team roles ([team-workspaces](../team-workspaces/README.md)).
