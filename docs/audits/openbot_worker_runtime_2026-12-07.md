# OpenBot compared at the worker: the process that hosts agents, 2026-12-07

Part of a set that compares how our worker runs agents with how OpenBot does; the
[overview](openbot_worker_overview_2026-12-07.md) has the scope, the method and the summary. This part covers the
host process itself: what it is, how it connects, how it survives a crash, updates itself, stores state, reports the
machine, and moves work between machines. Our daemon (`services/cmd/daemon`, `services/internal/daemon`) against
OpenBot's Electron main process and its server modes.

**Result.** Ours is a small headless daemon that a broker drives, one of many, with work that moves between machines
at each turn end. Theirs is the whole product in one Electron process per machine, the source of truth for its own
agents, with clients that connect to it; work moves between machines only by copying. Theirs recovers from crashes
far more carefully, because it has to: nothing upstream holds its state.

## How it was gathered

See the [overview](openbot_worker_overview_2026-12-07.md#how-it-was-gathered). Ours at `2011f41d`, theirs at
`4866e0dd` (v0.85.0). Their hosted service (the VPS machines they run) was not read.

## The process

| | Ours | OpenBot |
| --- | --- | --- |
| What runs | One Go binary, `daemon run`, headless | The Electron app; the backend (agent runtime, SQLite, browser host) in the main process. Every server mode is the same app under Xvfb; no headless backend was found |
| Separate processes | One per agent run, one sidecar per desktop, the editor server, the records Postgres on a coordinator machine | Agent CLIs, a utility process for agent databases, voice hosts, the `cua-driver` daemon, Sunshine |
| Several on one machine | One daemon per machine | Up to 5 child servers of the same binary, each its own database; several Docker instances with their own limits; one macOS user per tenant |
| Several machines | Many workers per broker; the broker places each thread on one (`project/threads/place.go`) | Each machine is its own server with its own agents; a client joins several and switches between them |
| Platforms | macOS, Linux, Windows binaries; a real Windows worker not yet verified (gaps: "Windows worker") | macOS, Windows, Linux AppImage; servers on Ubuntu with systemd, Docker (amd64 and arm64), Umbrel, Nix |

## Connecting

| | Ours | OpenBot |
| --- | --- | --- |
| Joining | A setup code with the CA fingerprint, TLS 1.3 pinned, approved in the Inbox (`daemon/pair.go`) | Sign in to their account service; clients get an ES256 ticket |
| Link | One websocket to the broker, `/v1/daemon`, mTLS with the machine certificate, a signed hello, heartbeats, backoff 1 to 30 s (`daemon/daemon.go`) | Clients reach the host over WebRTC data channels (`rpc`, `events`, `files`); their signalling service relays offers and candidates only, with TURN as the fallback; a "private" setting keeps it on the local network |
| Calls from apps | Relayed by the broker with one-time tokens signed by the CA (`daemon/relay.go`) | Straight to the host over the data channel |

## Surviving a crash

| | Ours | OpenBot |
| --- | --- | --- |
| Events not yet delivered | Numbered and held until the broker acknowledges them, **in memory**: a daemon restart loses what was not acknowledged (`daemon/spool`; the package comment says disk, gaps: "Daemon spool") | Written to SQLite as they happen; the database is the record |
| Turns in flight | The harness dies with the daemon; the broker sees the machine go and the thread is placed again from its last checkpoint | `boot-recovery.ts` reads each CLI's own history to find how an interrupted turn really ended, else marks it interrupted and queues it again |
| Restart | Nothing restarts the daemon after a reboot: started with `nohup` or a hidden process (gaps: "Daemon as a service") | systemd on servers, with a watchdog that kills a main process whose heartbeat file is 10 minutes old; child servers restart after 5 s, 3 times in 10 minutes |
| Stalled turns | No watchdog ([harnesses](openbot_worker_harnesses_2026-12-07.md#turns)) | Stall limits per CLI |

## Updating

| | Ours | OpenBot |
| --- | --- | --- |
| How | A signed release offered by the broker: the key pinned at install, newer only, checksum checked, swapped in when idle, rolled back if no healthy hello arrives within a minute, and that version never tried again (`daemon/update`) | electron-updater from GitHub releases, staged to 10% of installs by default and pausable; Windows signatures checked. Servers check every 6 hours and install at the next boot or when idle; Docker instances ask a root unit to pull and re-create the container |
| Rollback | Automatic | Not found |

## State on the machine

| | Ours | OpenBot |
| --- | --- | --- |
| Source of truth | The broker, or the coordinator machine's records Postgres (ADR 0007). A worker keeps only working folders, CLI homes, the machine key | The machine's own `openbot.db` (SQLite), migrations frozen once released, no automatic backups by policy; one user's file is 17 GB |
| Working folders | One per run, a checkout or a plain folder (`runner/start.go`) | One per agent, `~/OpenBot/Agents/<id>/`, and a shared `~/OpenBot/Shared/` |

## Moving work between machines

| | Ours | OpenBot |
| --- | --- | --- |
| How | At each turn end the work folder is saved (a git bundle against the base, or a tar), uploaded, and restored on the next machine; a failed restore starts from the base branch with a note (`daemon/checkpoint`, `runner/checkpoints.go`) | Instance transfer: agents, memories, workspace files and settings in a zip, history optional, up to 2 GB in 8 MiB parts; or copy agents to another server without history |
| Live | Yes, between turns, by the broker's placement | No: a copy, not a move of running work |

## Reporting the machine

| | Ours | OpenBot |
| --- | --- | --- |
| What | OS, architecture, harnesses found, repositories, sandbox, screens, hardware (processor, memory, disk, Mac or NVIDIA graphics), load every 10 s, editor, commands (`daemon/daemon.go` `Facts`, `daemon/hardware`); no processor load on Windows | Disk, memory and processor (cgroup-aware) with alert thresholds, to owners and admins; memory and processor per process group and per CLI every 60 s; crashes of renderers and children; main-loop stalls profiled (`src/main/resource-monitor.ts`) |
| Used for | The broker's placement and the Workers page | Alerts and diagnostics |

## Tests

Ours: `e2e/go` fleet tests for pairing, relay, update, egress, homes, sign-ins, records and the Windows install script,
with property tests for the spool and checkpoints. Theirs: Bun e2e scripts per feature, migration fixtures for every
released schema, and a 1.5 GB (weekly) and 17 GB (CI) large-database run for migrations that touch big tables.

## Differences that matter to us

1. **Our spool is in memory and nothing restarts the daemon.** A crash between a turn's events and the broker's
   acknowledgement loses them; a reboot leaves the worker offline. Theirs survives both, with systemd and a watchdog
   on servers.
2. **We do not reconcile interrupted turns** with the CLI's own history. A run that died mid-turn is redone from the
   last checkpoint; OpenBot first looks at whether the turn in fact finished.
3. **Our updates are safer** (signed by our own key, automatic rollback); theirs are staged across installs, which we
   do not do.
4. **Live movement of work is ours alone.** It is the main thing a broker with many workers gives over one host per
   machine.
5. **Per-process resource reporting.** We report the machine; they report each CLI's memory and processor, which is
   what finds one runaway agent.

## Not checked

- Their hosted VPS moves between machines, run by the vendor.
- Whether their `requeueAfterRestart` covers ordinary chats or only routine runs.
- Their direct HTTP client path.
