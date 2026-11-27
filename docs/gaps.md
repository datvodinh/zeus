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

## Threads from threads, desktops and delegation (contract 14, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| New Thread from a thread | New Thread in a thread's menu: a goal sheet that sends `thread.spawn` and opens the new thread | Built on iPhone; the web app has no menu item or sheet yet (iPhone first, Dat 2026-11-25) | `apps/client` |
| Machines > Screen in the apps | The Screen list under each computer (live thumbnails, who drives), opening the standing desktop, the control view | Built on iPhone (computer page, Screen grid, watch, Control view); the web app still has only Take Over on a thread | `apps/client` |
| Real screens (host) | Off until you turn it on (passkey); macOS ScreenCaptureKit + CGEvent, Linux X11 or the Wayland portal, Windows Desktop Duplication; agents only with a second switch | Built for Linux X11 (`-host-screen`, the two switches with the passkey, control with the passkey, agents on it, iPhone Real screen group); not on macOS, Windows or Wayland, and the web app has no switches | `daemon`, `apps/client` |
| Desktops by default | The sandbox sidecar is set up at install wherever Docker or Podman exists; Finish setup says what is missing otherwise | Any agent on a computer with the sidecar gets `computer_*`, booting its desktop at the first call; the sidecar is still a flag you pass by hand (`-sidecar`), the install scripts do not set it up | install scripts (`broker/install.go`), Finish setup |
| Touch control on iPhone | Tap, drag, two-finger scroll, trackpad mode, key bar, paste; hand back after 2 minutes in the background | Take over sends click, type, key and scroll | `ThreadScreens.swift` `TakeoverScreen` |

## Live thread cards and steps (contract 15, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Live thread cards | Cards show the checklist step ("2 of 5") from `Thread.plan_now` and `plan_total`, and a live thumbnail from `Thread.desktop` | Broker built: `plan_now` and `plan_total` on `Thread`, sent with `thread.state` on the chat stream when they change; the apps don't draw them yet | apps |
| Steps list | `step` events merged from `cu_step` and `tool_call`, with label, why and a screenshot per computer step; `thread.steps`; `ScreenInfo.step_label` | Daemon and broker built ([threads.md](threads.md#steps)): steps with label, why and screenshot, `thread.steps`, `GET /v1/threads/{id}/steps/{index}`, the caption on `ScreenInfo`; the apps don't show them yet | apps |

## Agents on their own, questions only (contract 16, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Allow by default | Policy's default is allow in every environment; only the short list confirms (production changes, publishing, pushing to a default branch); the always-blocked list refuses without a card | The default is ask: `dev` and `staging` allow only inside the thread's folder, `prod` asks for every step, unknown tools ask, and each ask blocks the run on an Inbox card | `broker/policy`, `broker/approvals.go` |
| Open network | Any host except cloud metadata and link-local; a quiet Details line per new host; a block list and an optional "only listed hosts" switch | Hosts outside `defaultEgress` hold the connection up to 2 minutes on an Inbox card ("Connect to api.datadoghq.com") | `daemon/run.go` `decideHost`, `broker/approvals.go` |
| Secrets, peers, schedules without cards | Secrets of the thread's own environment lease without asking; peer messages are delivered labeled; coordinator schedules start active; blocked steps of scheduled runs go to the run log | "Ask each time" secrets, held peer messages, coordinator-made schedules and out-of-grant steps of scheduled runs all raise Inbox cards | `broker/screens.go`, `broker/sessions.go`, `broker/scheduler.go` |
| Questions | `ask_user` for every harness (1 to 4 questions, options, recommended, own words), native ask tools mapped or turned off; one `Question` item on chat, thread and Inbox; `question.answer` from any of them; waits 2 minutes, then the agent goes on | `message_coordinator {question: true}` sends free text that the coordinator relays; `request_decision` is a chat-only card; Claude Code's AskUserQuestion reaches the hook as an unknown tool and becomes an approval card | `daemon/mcp/tools.go`, `daemon/hook`, `broker/coord.go`, adapters |
| Threads tagged inline | `[title](thread:<id>)` links in the coordinator's text, drawn as live tags; `ChatMessage.thread` and `thread_title` on posts from a thread | `thread_refs` only puts cards under a message | `broker/coord.go`, `coordinator/service.go`, apps |

## One sign-in for every computer, real model lists (contract 17, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Sign in from the app | Settings > Agents > a harness > Sign In runs that CLI's own sign-in on one computer and shows its page and code; every method the CLI has | Claude's `setup-token` starts by itself on the first machine with Claude Code; Codex, OpenCode and Grok Build start a device sign-in on each machine when a run needs it | `daemon/login.go`, `daemon/claudesetup.go`, `broker/logins.go` |
| The broker holds the sign-in | The daemon sends what the CLI produced to the broker, which seals it as one `Login` per harness and account; computers paired later need nothing | Only Claude's token is stored. The other sign-ins stay in `<state>/homes/<harness>` on each machine | `broker/lease`, `broker/vault` |
| One refresher | Only the broker's copy renews, on one keeper computer at a time with the CLI's own code | Each machine's CLI renews its own copy | new |
| Short-lived token to runs | Codex by `chatgptAuthTokens` over its app-server, Grok Build by the auth provider command, OpenCode without the refresh part or in file mode | Each run uses the machine's own login file | `adapters/codex`, `adapters/acp`, `daemon/run.go` |
| One item per harness | `login.required` with id `login:<harness>`, on the Inbox, the chat and waiting threads | One Inbox row per harness and machine | `broker/logins.go` |
| Real model lists | A catalog per harness and sign-in, read from the CLI itself by a probe (`models.list`, `models.updated`), fetched again daily and on change | Lists are typed into the apps (`modelsByProvider` in `apps/client/src/lib.tsx`, `modelsFor` in `AgentScreens.swift`), the broker defaults to `opus` and `sonnet`, and `sameProvider` matches names | apps, `broker/app.go`, `broker/convert.go` |
| Harness defaults and retired models | An empty model means the CLI's default; a saved model that left the catalog falls back with a quiet line | A retired model fails the run | `broker/threads.go` |

## Projects as a chat list (contract 18, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Chat rows | `Project` carries `avatar`, `last_message`, `unread`, `open_questions`, `pinned`, `muted`, `archived`; `project.read` and `project.flags` | `Project` has `icon`, `color`, `needs_you`, `open_threads` and `active_threads` only | `proto/`, `broker/app.go` |
| Live list | `project.changed` and `project.removed` on a `projects` stream | The list is fetched; nothing pushes a row | `broker/eventlog` |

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

