# OpenBot compared at the worker: screens and the browser, 2026-12-07

Part of a set that compares how our worker runs agents with how OpenBot does; the
[overview](openbot_worker_overview_2026-12-07.md) has the scope, the method and the summary. This part covers
computer use, watching and driving a screen from another device, and browser control: our `daemon/desktops`,
`daemon/sidecar` and `sidecars/sandbox`, their `cua-driver` runtime, remote desktop and browser host.

**Result.** Both build computer use on Cua, from opposite ends. We give an agent **its own Linux container desktop**
and lend the real screen only on Linux X11. OpenBot drives **the person's real desktop** on macOS, Windows and Linux
through `cua-driver`, with an overlay that shows where each agent is acting. OpenBot also has a full browser for agents,
a real remote desktop (Sunshine and Moonlight over WebRTC) and person takeover of a browser tab; we have none of the
three.

## How it was gathered

See the [overview](openbot_worker_overview_2026-12-07.md#how-it-was-gathered). Ours at `2011f41d`, theirs at
`4866e0dd` (v0.85.0). Neither side's screens were run for this audit.

## Computer use

| | Ours | OpenBot |
| --- | --- | --- |
| Engine | The Cua Python SDK in our sidecar (`sidecars/sandbox`), one process per desktop, stdio JSON-RPC from the daemon (`daemon/sidecar`) | `cua-driver` 0.69.1, a binary shipped in the app and checked by digest: one long-lived `serve` daemon, and a short-lived `cua-driver mcp --socket` proxy per agent CLI (their `docs/architecture/computer-use.md`) |
| Whose screen | A Cua Linux container per run, or the standing named one that keeps its home between boots (`CuaBackend`). The real screen only with `-host-screen`, Linux X11 only, lent to one run at a time (`HostBackend`, `desktops.Lend`) | The person's real desktop, shared. On their Linux servers and containers, a second Xvfb display for agents, apart from the app's own |
| Platforms | Containers wherever Docker or Podman runs; real screens Linux X11 only (gaps: "Real screens (host)") | macOS, Windows (named pipe), Linux X11 and Wayland, x64 and arm64 |
| How agents get it | `computer_*` tools on our agent MCP server, and our own `computer-use` harness (a Messages API loop) | One MCP server entry added to every agent, Codex, Claude and ACP alike, each with its own socket so a call is known by agent |
| Actions | Screenshot, click, type, key, scroll for agents; move, drag, paste and shell in the sidecar but not offered as tools | Window state with the accessibility tree, click, scroll, type, batched steps; some driver tools hidden |
| Policy | The computer-use harness asks before each action, all as `cu_action` (gaps: "Computer action classes"); other agents' computer tools go straight through | The person grants Screen Recording and Accessibility to OpenBot once; agents at the workspace level cannot turn computer use on for themselves |
| Person and agent together | The person takes over (`take_over`) and the agent's next action waits up to 30 minutes (`runner/tools.go`) | Each agent's cursor and a rim around its target window, up to 8 at once; "Stop" per agent or all from the tray, which refuses later calls without ending the turn; the display kept awake on macOS |

## Watching and driving from another device

| | Ours | OpenBot |
| --- | --- | --- |
| Live view | A LiveKit VP8 screen-share track from the sidecar, 10 fps, at most 1280 wide, when the broker has LiveKit; else JPEG frames over the daemon's socket, about 3 a second (`desktops/screen.go`, `sidecars/sandbox/src/sandbox/live.py`) | Sunshine on the host and Moonlight Web in the viewer, H.264 over WebRTC; on the phone up to 1920 wide at 120 fps and 20 Mbit/s, down to 1280 at 30 fps and 3 Mbit/s. A stall drops the server to the low setting for a day |
| Input from the viewer | Through the daemon's socket after `take_over` | Through Moonlight's own input path; a paste lands on the host's clipboard |
| Who may start it | The broker decides | The owner picks which roles may; the person at the computer may be asked to allow each session (refused after 30 s); the phone asks for Face ID first |
| Signalling | LiveKit, through the broker's token | Their own signalling service, then direct or through TURN |

## The browser

| | Ours | OpenBot |
| --- | --- | --- |
| A browser for agents | None of our own. An agent uses whatever browser its CLI brings, or the desktop's | Electron tabs driven over CDP (`src/backend/browser-host.ts`, `browser-tools.ts`): navigate, snapshot, click, type, fill forms and cards, upload, scripts, recordings, dialogs |
| Profiles | Not applicable | Shared, one per agent, or named (up to 100), each optionally with its own proxy; restored after a restart |
| Safety | Not applicable | A press that lands on another element than the target is cancelled (`browser-press-guard.ts`); http and https only (`browser-policy.ts`); cookie banners only rejected; bot checks get one checkbox click, then a person (`browser-challenge.ts`); secret entry stops recording and remote input |
| Person takeover | Not applicable | While a person holds a tab no agent tool touches it, `close_tab` included (`BrowserHost.#requireToolTab`) |
| Live view of a tab | Not applicable | CDP screencast frames over a WebSocket, pointer and keys back in fractions of the frame |

## Differences that matter to us

1. **Our model is the safer one, theirs reaches more platforms.** An agent of ours never touches the person's windows,
   files or sign-ins unless the real screen is lent. Theirs always does on a desktop. We have no macOS or Windows
   desktops at all; their single permission-holding daemon with a proxy per agent is a known way to get macOS
   permissions right (grants go to the app, not to a helper).
2. **Computer actions are not checked for agents other than computer-use.** Any agent with `computer_*` tools acts
   without a policy question; OpenBot leaves this to the person's grant and the stop buttons.
3. **We show no sign of where an agent acts.** Their per-agent cursor and window rim are what makes a shared screen
   bearable; we would need the same before lending real screens more widely.
4. **No browser for agents.** Most "use the web" work in OpenBot goes through the browser tools, not computer use;
   our agents do it through pixels on a container desktop, or through their CLI's fetch tool.
5. **Our live view is a screen share, not a remote desktop.** 10 fps VP8 suits watching; driving a desktop from a
   phone at that rate is slow. Theirs is built for driving.

## Not checked

- The frame rate and codec of OpenBot's browser tab view (not stated).
- OpenBot's computer use and remote desktop on their server's agent display, which their own docs list as untested.
- Either side's real latency.
