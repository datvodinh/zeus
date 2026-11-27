# Design vs built

Every known place where the design (the interaction contract, the architecture page, the ADRs, project rules) says
more than, or something different from, the code on `main`. Checked against the code on 2026-11-25. Remove an entry
in the pull request that closes it.

## Security

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Prod machine approval from Machines skips step-up | Pairing a production computer is a production approval and needs the passkey (contract 12) | Enforced only on the Inbox card. `machine.decide approve` from Machines, and `machine.decide update` moving a machine to `prod`, do not check step-up | `broker/app.go` `decideMachine`, `broker/screens.go` `scopeMachine` |
| Machine key in the OS keystore | macOS login Keychain, Windows DPAPI | `machine.key` file (0600) on every OS | `daemon/keystore` |
| Agent sandboxes beyond Linux | Lume macOS VMs, Cua Driver or Windows Sandbox, rootless Podman or QEMU fallbacks; agents root only inside sandboxes; a separate task user | Terminal agents run as the daemon's user on the host; Linux gets a network namespace only (bubblewrap); computer desktops are Linux Cua containers only | `daemon/sandbox.go`, `sidecars/sandbox` |
| Egress enforcement off Linux | Every connection through the proxy | On macOS and Windows the proxy is only set via `HTTP(S)_PROXY` | `daemon/run.go` |
| Grok Build sandbox-only | Grok runs only where its network is enforced, because its hook fails open | Placement does not restrict it | `broker/threads.go` `harnessesWithRoom` |
| Computer action classes | `cu_action:send`, `buy`, `delete` always ask | The daemon reports every computer action as plain `cu_action`, so in `dev` all are allowed | `daemon/hook/hook.go`, `policy` |
| Task tokens | Each run gets a scoped task token | `RunAssigned.task_token` exists on the wire and is never set; runs are identified by the daemon's mTLS identity and `ownRun` | `api.proto`, `broker/threads.go` |
| Lease expiry | Short-lived credentials | Lease expiry is recorded; a value already in a process env lives until the process ends (revocation ends the run) | `broker/lease`, `broker/screens.go` |
| Vault key | "A KMS-wrapped data key replaces the file key in production" | File key `vault.key` | `broker/vault` |
| Sign-in audit | Every sign-in audited | Sign-ins are not written to `audit` | `broker/auth` |
| Desktop CSP | | `tauri.conf.json` sets `csp: null` | `apps/desktop/src-tauri` |

## Machines and operations

| Gap | Design | Built |
| --- | --- | --- |
| Daemon as a service | LaunchAgent (macOS), `systemd --user` with linger (Linux), logon scheduled task (Windows); "Finish setup" list | The install scripts start `daemon run` with `nohup` / a hidden process; nothing restarts it after a reboot |
| Moves to a better machine | A thread can move when a better computer frees up | Moves happen only when a machine goes offline past `-move-after`, is revoked, or a held credential is revoked |
| Object storage | Blobs in object storage (MinIO in compose) | Local disk under `<data>/blobs`; MinIO is started but unused |
| Compose broker | `deploy/compose.yaml` runs the broker | The `app` profile's broker binds loopback inside the container and only the daemon port is published; use the binaries |
| Release images and installers | ko + distroless images to GHCR with cosign and SBOM; GoReleaser installers; notarized DMG | TODO steps in `release.yml` |
| Windows worker | Verified | install.ps1 and the Windows download are tested; a real Windows worker is not |
| Several brokers | Replicas (the scheduler claims with `SKIP LOCKED`) | Socket routing and approval waiters are in memory: one broker per database |

## Sub-threads, desktops and delegation (contract 14, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Coordinator delegates | Short answers only; 5 read calls and 3 minutes per wake from your message, 5 minutes for others; `files_write` up to 4 KB | The brief asks for threads "for real work"; no read budget, one 20-minute timeout for every wake, `files_write` takes any text file | `coordinator/service.go` (brief, `WakeTimeout`), `broker/coord.go` |
| Sub-threads from the apps | `thread.spawn` from a thread; `start_thread` takes `parent`; at most 8 open per parent and 24 per tree; stopping a parent asks about its children | Only agents spawn (`sessions_spawn`, depth 3); no app request, no coordinator `parent`, no per-parent limit, children keep running when the parent stops | `broker/sessions.go`, `coordinator/tools.go` |
| Thread tree in the apps | Sub-threads section in the parent, "Part of" link in the child, children nested in Threads, `Thread.subthreads` counts | `subthread.started` is folded by client-core but no app shows it; Threads lists every thread flat | `crates/client-core/src/lib.rs`, `apps/apple`, `apps/client` |
| Desktops belong to computers | `Desktop` objects (`desktop.list/open/close`, `desktop.changed`), a standing sandbox desktop per computer you can open from Machines, screens addressed by `desktop` | One ephemeral desktop per computer run; the live screen and take over exist only inside a running computer thread | `daemon` (sidecar per run), `broker/screens.go` |
| Real screens (host) | Off until you turn it on (passkey); macOS ScreenCaptureKit + CGEvent, Linux X11 or the Wayland portal, Windows Desktop Duplication; agents only with a second switch | Not built ("driving the host's own apps" in agents.md) | `daemon` |
| Desktops by default | The sandbox sidecar is set up at install wherever Docker or Podman exists; any agent there gets `computer_*`, booting the desktop at the first call | `-sidecar` is a flag you pass by hand; `computer_*` only for `needs.kind: computer` threads | `cmd/daemon`, install scripts, `daemon/mcp/tools.go` |
| Touch control on iPhone | Tap, drag, two-finger scroll, trackpad mode, key bar, paste; hand back after 2 minutes in the background | Take over sends click, type, key and scroll | `ThreadScreens.swift` `TakeoverScreen` |

## Memory and project files

| Gap | Design | Built |
| --- | --- | --- |
| Files panel in the apps | The iPhone's Files panel (approved design) and the web app's Library list the folder | The iPhone is built (Files panel, viewer, search, composer uploads, file cards); the web app's Library still lists thread outputs, not the folder. Memory shows Rules, Commitments and Knowledge as the three files the broker renders, without "Recently changed" (memory has no per-entry files) |
| Thumbnails for documents | PDFs and videos get a first-page or first-frame thumbnail | Images only (PNG, GIF, JPEG) |

## Protocol and clients

| Gap | Design | Built |
| --- | --- | --- |
| Idempotency keys | Requests with side effects carry `idem` | The broker never reads `Request.idem` |
| `Subscribe.detail` | `full` or `summary` | Not read; every subscription gets full detail |
| Swift wire types | ADR 0002: "Swift gets no protobuf types; it reads view models from client-core" | The Apple client encodes frames with SwiftProtobuf types (`Shared/Sources/Wire/gen`) and passes events to the core as JSON |
| Tauri commands | ADR 0004: client-core over Tauri commands on Windows and Linux | Only `core_version`; the desktop runs the wasm build, which connects to its own origin, so it has no way to pick a broker yet |
| Daemon spool | The package doc says events are buffered on disk | In memory (the type's comment is right: a daemon restart ends the harness anyway) |
| SuperGrok login for OpenCode | Subscription login | Not built; Grok models use the xAI key |
| Coordinator host sign-in rows | Device sign-in for coordinator hosts | Only OpenCode's ChatGPT sign-in for the coordinator |
| `shared_get` / `shared_put` agent tools | Shared key-value between sessions (architecture page) | Not built |
| iPhone design system: ETAs | Running covers and the itinerary show when work lands ("2 running · 10:11"), with ETAs in the itinerary's time column | The broker has no estimate; covers show the running count and the time column shows only when each step was done |
| iPhone design system: machine frame | Machine tiles show the last frame | Machines carry no last frame; idle tiles show the name's mark and "Idle · 2h" |

