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
| [durable-core](durable-core/README.md) | An agent as a mailbox and a journal that belong to the project, so that a restart, an update, a crash, a limit or a switch of harness costs it nothing, and a new agent goes on from what the project has when a computer is gone | In execution, 2026-12-25: built and on for every project (journal, mailbox, keeper, one handoff, the coordinator, scripts, desktops); left: the old core, which is the way back, is deleted after a week in which nobody needed it. The stages after it are dropped, but for apps with a copy of their own, which is not decided; no flow in the apps changes |
| [new-look](new-look/README.md) | One new design for every app: black, gray and white, floating glass, and one mascot, Glass, whose pixel eyes say what an agent does; what needs an answer only in the Inbox | In execution, 2026-12-24: approved by the owner on 2026-12-23; every app, the contract (v1.97) and the docs built on one branch; the last checks and the release next |
| [web-navigation](web-navigation/README.md) | The web app's sidebar as four sections: projects (chat and artifacts), workers, connections, usage and settings | Ready to finish, 2026-12-15: phases 1 to 4 built and on the server, phase 3 run with VS Code's own server; phases 5 and 6 overtaken; left: three Apple items (Xcode) and an editor host name in the server's `.env` |
| [connectors](connectors/README.md) | Secrets an agent uses but never sees: a connection (an outside system, what it is for, its values) in OpenBao, approved once per thread, its values in a file the run sources and redacted from what it prints; P8 the Connections page in every app | Ready to finish, 2026-12-14: P1 to P8 built; the broker, web app and migrations on the server (R.1, R.3); left: the Apple app built with Xcode (P8.5, T15) and the signed daemon (R.2: the server still offers 1.0.0, which the Mac worker runs) |
| [git-source-of-truth](git-source-of-truth/README.md) | Building [its design](git-source-of-truth/design.md): one repository and one S3 folder a project, durable state in `.zeus/`, the coordinator integrating pull requests, connector values in OpenBao | In execution, 2026-12-15: phases 1 to 8 built and 9 but for 9.1, which waits for the owner (the index tables stay); the deployment checklist is not run |
| [remote-desktop](remote-desktop/README.md) | A person sees and drives a worker computer's own screen, without LiveKit, after Thinkmay's vendor machines: Sunshine encodes on the computer, which sends the frames over QUIC to a media process beside the broker that serves the apps over WebRTC, one hop | In execution, 2026-12-21: macOS and Windows only (Linux X11 left, D5); P1 built but its Apple half; P2's wire, media records, capture helper, daemon media link, media process, its place in the stack and most of the broker's sessions built and released (1.15.0 to 1.17.0); no app shows it yet, the web (P2.9) next; P3 and P4 not started |
| [harness-adapters](harness-adapters/README.md) | The adapter layer between the daemon and agent CLIs at the state of the art: a turn supervisor for stalls and loops, native steering, effort, handoff when a resume fails, more ACP agents, a canary against new CLI releases; compared with OpenBot and five other open-source tools | Designing, 2026-12-10: findings, design and research written; all 12 questions answered; nothing built |
| [team-workspaces](team-workspaces/README.md) | A workspace shared by a small team: one chat a project, requests from everyone, rules and approvals from members who approve | Designing, 2026-12-10: why and all 9 questions answered; findings, design and prototype next; nothing built |
| [usage](usage/README.md) | Monitor, never limit: meters per account, a usage record per turn, estimated cost, warnings at 80%, a backup account or harness at a provider's limit, pools of accounts; wakes batched; stop everything, pause a worker or an agent | Designing, 2026-12-10: research on OpenBot and the design written; all 15 questions answered; nothing built |
| [git-host-adapter](git-host-adapter/README.md) | Git is the record, the host is an adapter: one host-neutral interface for tokens, pull requests, checks and links, with GitHub moved behind it and GitLab added; typed errors in place of GitHub's status codes | Designed, 2026-12-10: findings and design written; all 8 questions answered (GitHub and GitLab, an OAuth application on GitLab, "pull request" on every host); a spike on GitLab's tokens and the plan next; nothing built |
| [daemon-grpc](daemon-grpc/README.md) | The daemon ↔ broker socket over gRPC: one bidi stream carrying the same `Frame`, mutual TLS and the signed nonce kept, HTTP/2 flow control, deadlines and keepalive in place of what `wire` builds by hand; the app socket stays a WebSocket | Designing, 2026-12-10: findings and design written; 8 questions wait; nothing built |
| [guided-onboarding](guided-onboarding/README.md) | The broker's and the worker's first run, guided: one setup command, a first-run checklist, pairing that shows its progress and says what failed, from a fresh stack to a paired worker and a first project, with the security design kept | In execution, 2026-12-14: P1 to P5 built on the broker and web and on the server, the owner's claim done (R.1); open: spikes S1 to S3, the Apple parts (written, not built), the real runs T.1, T.2, T.4, the current-state pages (F.1 to F.3) |
| [across-projects](across-projects/README.md) | Projects working together once the concept is mature: the coordinator as the only door, project cards, requests and subscriptions between projects, links where members differ | Designing, 2026-12-10: why, findings and design written; 4 questions answered, 3 wait; nothing built |
| [editor-workspace](editor-workspace/README.md) | Every agent's git tree in a full-width VS Code page: opened from a thread or the project's Files tab, a Trees and a Thread panel, read-only while the agent runs, commit and push to the thread's branch, VS Code without Copilot or the trust banner; outputs in their own tab on the web | Built, 2026-12-15: P1 to P5 on main; deploying to zeus.thinkmay.net |
| [worker-settings](worker-settings/README.md) | A worker is configured from its page in the apps, not by the flags its daemon starts with: the daemon says which tools it found, the page turns them on, the broker keeps the choice and sends it | In execution, 2026-12-23: spec, prototype and plan approved, 16 questions answered; P1 (the road, the editor, the idle time) is released, P2 (the web page), P3 (checkouts, agent desktops) and P4 (Apple) built, P5 waits for the remote desktop's viewer |

Opened 2026-12-10 from an audit of the code against `product/` and `engineering/` at `4c9148ea`, for the gaps no
project above owned; [gaps.md](../engineering/gaps.md) names the projects that close each of its sections.

| Project | What it is | Status |
| --- | --- | --- |
| [security-hardening](security-hardening/README.md) | The trust chain from a new computer to a run's secrets: a checked first download, a fingerprint on the pairing card, step-up to approve a computer or open an editor, keys in the OS keystore and OpenBao, computer actions that ask, the relay's sealing | Ready to finish, 2026-12-14: P1.1 to P1.12 built (fingerprints, step-up, the checked download, the sign-in audit, the broker's keys in OpenBao, the machine key in DPAPI on Windows, computer actions that ask, the desktop shell's CSP); the broker and web app on the server; not released: the signed daemon, the Apple apps, the desktop shell; spikes S1 and S3 half run; the relay waits for team-workspaces |
| [apple-apps-finish](apple-apps-finish/README.md) | The Mac and iPad rows: the iPad's layout, keyboard, live screen window, search, Settings, pictures in light, VoiceOver, unit tests, archived projects | Ready to finish once the Xcode runs are in, 2026-12-14: P1 to P7 and Finish F.1, F.2 done (unit tests in the Shared package, the iPad on the Mac's desk, the Mac's gaps, keyboard and drag, live workers, Connections, Hardware, VoiceOver with all 109 findings fixed, the Mac's pictures in light with Add a Machine and the menu bar window); the builds, unit tests and the iPhone tests a change touches run on GitHub's macOS runners, the iPad's UI tests (passed 2026-12-25) and the Mac's pictures by dispatch, but the Mac's UI tests have not run and Xcode Cloud runs none (S3), so M.1 to M.3 are by hand; F.3 waits for those |

## Dropped

Designed, and not to be built: the owner decided so. The design stays to be read; what the pages of `product/` say holds.

| Project | What it was | Why it is dropped |
| --- | --- | --- |
| [persistent-agents](persistent-agents/README.md) | The agent as a lasting object: a role, permissions, notes of its own and a mailbox, kept as files in the repository; a thread as a request to an agent | The owner, 2026-12-24: agents are ephemeral, none lasts. The coordinator keeps the progress and the memory, and hands them to the agent of each new thread |
| [agent-sandboxes](agent-sandboxes/README.md) | Every agent in a sandbox by default: a container for each thread's commands, the host only as an exception | The owner, 2026-12-24: every thread works in a worktree or a new folder on a branch of its own; a container for each is not needed and makes the code more complicated |

## Stale

[stale/](stale/README.md): projects with no real commit for 14 days or more that are neither shipped nor driven. Not
frozen: a stale project is revived by moving it back here, or finished through stage 6.

## Finished

[finished/](finished/README.md): built, merged, no longer driven. Its index names what each project left open.
