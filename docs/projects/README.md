# Projects

Cross-cutting work that is **still being driven forward**. How a project is started, designed, planned, built and
closed, with templates, is in [framework.md](framework.md). Each folder has a `README.md` (the spec) to start from, a
`plan.md`, and checklists that are authoritative for state.

A project folder is a playground: drafts, measurements and plans stay inside it. A UI prototype is HTML in the
project's `prototype/` folder. A project whose code has shipped moves to [finished/](finished/README.md), and what it
left open is named in that index. Research that builds nothing is not a project; it goes in
[research/](../research/README.md). A small change needs no project: a pull request and the page it updates are
enough.

Status below is a pointer, dated from each project's own header. When they disagree, the project's checklist wins.

## Active

| Project | What it is | Status |
| --- | --- | --- |
| [web-navigation](web-navigation/README.md) | The web app's sidebar as four sections: projects (chat and artifacts), workers, connections, usage and settings | In execution, 2026-12-06: phases 1 to 4 of 6 built (the web shell; what a worker says of itself; VS Code on a worker, not yet run with a real server; sign-ins on each worker and connections) |
| [connectors](connectors/README.md) | Secrets an agent uses but never sees: stand-ins in the run, swapped for values at the run's egress proxy for the connector's hosts; one kind; values in OpenBao | In execution, 2026-12-07: P1 built (stand-ins and the swapping proxy); P2 to P4 not started |
| [git-source-of-truth](git-source-of-truth/README.md) | Building [its design](git-source-of-truth/design.md): one repository and one S3 folder a project, durable state in `.zeus/`, the coordinator integrating pull requests, connector values in OpenBao | Planned, 2026-12-06: spec and plan of 9 phases approved, every question answered, checklists written; the prototype waits for approval; nothing built |
| [remote-desktop](remote-desktop/README.md) | A person sees and drives a worker computer's own screen, without LiveKit, after Thinkmay's vendor machines: Sunshine encodes on the computer, which sends the frames over QUIC to a media process beside the broker that serves the apps over WebRTC, one hop | In execution, 2026-12-11: spec, prototype and plan approved; P1 (agent desktops lose LiveKit and control) started, the spikes run beside it; P2 to P4 (the remote desktop on Linux X11, macOS, Windows) wait for the spikes; nothing built |
| [harness-adapters](harness-adapters/README.md) | The adapter layer between the daemon and agent CLIs at the state of the art: a turn supervisor for stalls and loops, native steering, effort, handoff when a resume fails, more ACP agents, a canary against new CLI releases; compared with OpenBot and five other open-source tools | Designing, 2026-12-10: findings, design and research written; all 12 questions answered; nothing built |
| [persistent-agents](persistent-agents/README.md) | The agent as a lasting object: a role, needs of a worker, permissions, its own notes and a mailbox, kept as files in the repository; a thread becomes a request with a deliverable addressed to an agent; the coordinator becomes an agent with extra permissions | Designing, 2026-12-10: findings, research and the design written; 25 questions answered, among them running infrastructure as the first project that is not code; the prototype waits for review; nothing built |
| [team-workspaces](team-workspaces/README.md) | A workspace shared by a small team: one chat a project, requests from everyone, rules and approvals from members who approve | Designing, 2026-12-10: why and all 9 questions answered; findings, design and prototype next; nothing built |
| [usage](usage/README.md) | Monitor, never limit: meters per account, a usage record per turn, estimated cost, warnings at 80%, a backup account or harness at a provider's limit, pools of accounts; wakes batched; stop everything, pause a worker or an agent | Designing, 2026-12-10: research on OpenBot and the design written; all 15 questions answered; nothing built |
| [git-host-adapter](git-host-adapter/README.md) | Git is the record, the host is an adapter: one host-neutral interface for tokens, pull requests, checks and links, with GitHub moved behind it and GitLab added; typed errors in place of GitHub's status codes | Designed, 2026-12-10: findings and design written; all 8 questions answered (GitHub and GitLab, an OAuth application on GitLab, "pull request" on every host); a spike on GitLab's tokens and the plan next; nothing built |
| [agent-sandboxes](agent-sandboxes/README.md) | Every agent in a sandbox by default: a container per thread for commands, a Cua sandbox for computer use unless the work needs the person's sign-ins, the host only as a stated exception on computers the person allows | Designing, 2026-12-10: findings and design written; D1 to D7 answered, D8 and D9 open; nothing built |
| [daemon-grpc](daemon-grpc/README.md) | The daemon ↔ broker socket over gRPC: one bidi stream carrying the same `Frame`, mutual TLS and the signed nonce kept, HTTP/2 flow control, deadlines and keepalive in place of what `wire` builds by hand; the app socket stays a WebSocket | Designing, 2026-12-10: findings and design written; 8 questions wait; nothing built |
| [guided-onboarding](guided-onboarding/README.md) | The broker's and the worker's first run, guided: one setup command, a first-run checklist, pairing that shows its progress and says what failed, from a fresh stack to a paired worker and a first project, with the security design kept | Planned, 2026-12-10: five phases; spec, prototypes and plan approved; in execution next; nothing built |
| [across-projects](across-projects/README.md) | Projects working together once the concept is mature: the coordinator as the only door, project cards, requests and subscriptions between projects, links where members differ | Designing, 2026-12-10: why, findings and design written; 4 questions answered, 3 wait; nothing built |

Opened 2026-12-10 from an audit of the code against `product/` and `engineering/` at `4c9148ea`, for the gaps no
project above owned; [gaps.md](../engineering/gaps.md) names the projects that close each of its sections.

| Project | What it is | Status |
| --- | --- | --- |
| [security-hardening](security-hardening/README.md) | The trust chain from a new computer to a run's secrets: a checked first download, a fingerprint on the pairing card, step-up to approve a computer or open an editor, keys in the OS keystore and OpenBao, computer actions that ask, the relay's sealing | Built (not released), 2026-12-11: P1.1 to P1.12 (fingerprints, step-up, the checked download, the sign-in audit, the broker's keys in OpenBao, the machine key in DPAPI on Windows, computer actions that ask, the desktop shell's CSP); spikes S1 and S3 half run; the relay waits for team-workspaces |
| [operations-and-release](operations-and-release/README.md) | Workers that survive a reboot, the sidecar at install, signed and notarized releases, backups in the bucket, the stack's missing parts, a real Windows worker | Built (not released), 2026-12-11: the daemon as a user service, Finish setup (contract v1.72), signed images on GHCR checked by the stack, a signed and notarized macOS daemon and Mac DMG in `release.yml`, backups in the blob store, metrics, the stack's age-encrypted backup job; the signed runs and the Windows worker wait for the owner |
| [project-host-resilience](project-host-resilience/README.md) | The edges of records on a project's computer: work after the last copy, state that survives a broker restart, the `moving` state, the broker's project tables, several brokers | In execution, 2026-12-11: P1 (schema versions), P2 (restart-safe broker state), P3 (held and peer messages in the records), P4 (`moving`, `coord_hello`), P5 (the late records), P6 (cleanup and removed computers) and P7 (workspace removal) built; the checklists hold each phase's state |
| [contract-leftovers](contract-leftovers/README.md) | Contract features half built or never built, each built or taken out: `Thread.desktop`, the steps list in the apps, project delete, question notifications, limit switches, the Network screen, wire fields nothing reads | Built (not released), 2026-12-11: P1 (contract v1.67: `idem`, `Subscribe.detail`, the failover switches and "Ask each time" removed); P2 (v1.68: the steps list in every app); P3 (v1.69: Settings > Network in every app); P5 (v1.70: onboarding shows the GitHub App and stores no token, sign-in wording); P4 (v1.71: `project.delete` behind a step-up and the Archived list in every app). The Apple UI tests wait for a dispatch of `apple.yml`; F.3 left |
| [web-catches-up](web-catches-up/README.md) | The web app copies the Mac: new threads from a thread or the Overview, screens, files, the phone tab bar, the desktop's broker (message actions and hold menus landed in PR 216) | Built (not released), 2026-12-11: P1 to P5 built (new threads, screens, files, the phone tab bar, picture in picture, Text size, the palette's messages and files, Project Settings, no Always Allow, the desktop's Server page); open: the CI runs (GitHub starts no job until billing is fixed), the desktop on Windows and Linux (spike S1), F.3 |
| [apple-apps-finish](apple-apps-finish/README.md) | The Mac and iPad rows: the iPad's layout, keyboard, live screen window, search, Settings, pictures in light, VoiceOver, unit tests, archived projects | In execution, 2026-12-11: P1 built (unit tests in the Shared package, `swift test`); its Mac runner runs wait for a dispatch; P2 to P7 not started |
| [checks-cover-everything](checks-cover-everything/README.md) | The checks keep their promises: every generated file in `gen:verify`, the desktop lane in CI, unit tests where missing, the two Linux e2e failures and the skipped race, TLC | Built (not released), 2026-12-11: every phase built, P1 to P7; P3 with a daemon fix for the base branch fetch that spike S2 found; pushed; the CI runs of P1 to P3 and P7 wait for GitHub to start jobs again (account billing); T.20 parked (no Xcode); then finished |

## Stale

[stale/](stale/README.md): projects with no real commit for 14 days or more that are neither shipped nor driven. Not
frozen: a stale project is revived by moving it back here, or finished through stage 6.

## Finished

[finished/](finished/README.md): built, merged, no longer driven. Its index names what each project left open.
