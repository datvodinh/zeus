# Remote desktop

> Status, 2026-12-24: In execution. The owner approved the spec, the prototype and the plan on 2026-12-11. P1 (agent
> desktops without LiveKit and control) is built but its Apple half (P1.6). In P2, the wire (P2.1), the media records
> (P2.2), the capture helper for macOS and Windows (P2.4), the daemon's media link (P2.5), the media process (P2.6),
> its place in the stack (P2.7) and the broker's sessions (P2.8, but the hand back, the lock with an agent and Let
> Agents Use This Screen) are built and released (1.15.0 to 1.17.0); the web app's view (P2.9) is built.
> Next: a daemon release with the capture helper, which P3 needs a Developer ID for.
> Spikes S4 and S5 recorded; S2, S3 and S6 open.
> Scope changed 2026-12-14 (owner): macOS and Windows only; Linux X11 leaves this project (D5), with S1 and the
> fork's Linux capture (D23).
> Scope: `proto/`, `shared/`, `project/`, `broker/` (with a new media process), `worker/daemon`, `worker/sandbox`
> (LiveKit and a person's input removed), `apps/pwa`, `apps/apple`, `deploy/`, `e2e/`, and a new public GPL repository
> for the Sunshine fork (D24); contract change yes (`desktops.proto`, one pull request across every platform);
> migration none.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, the spikes, five phases (spikes, agent desktops without LiveKit, then the remote desktop on Linux, macOS and Windows), the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/index.html](prototype/index.html) | Every screen the project changes: the computer page, agent desktops and the remote desktop on iPhone, and the web app's worker page and remote desktop; dark and light |
| `prototype/*.js`, `prototype/*.css` | Its screens, one file per area, and its styles. Colors are read from `apps/pwa/packages/tokens` and `apps/pwa/packages/ui/src/styles/theme.css` |

To see the prototype, serve the repository root and open the page:

```sh
python3 -m http.server 8765 --bind 127.0.0.1
# http://127.0.0.1:8765/docs/projects/remote-desktop/prototype/index.html
```

## Terms

An agent runs in one of four ways (owner, 2026-12-09). A person's remote desktop is none of them:

| # | Where | What the agent does | Built on | A person |
| --- | --- | --- | --- | --- |
| 1 | In a sandbox (a container, a VM) | Runs commands | The run's sandbox | Reads the output |
| 2 | In a sandbox | Computer use | Cua (spaces, sandboxes) | Watches the agent's progress, never touches it |
| 3 | On the worker computer | Runs commands | The daemon's harness | Reads the output |
| 4 | On the worker computer | Computer use on the computer's own screen | A Cua driver on the host | Watches; taking control through the remote desktop pauses it (D22) |

| Term | What it is | Built on |
| --- | --- | --- |
| **Remote desktop** | A person sees, hears and drives a worker computer's own screen from the apps. Nothing to do with agents or harnesses | This project: Sunshine captures, the daemon carries, a media process beside the broker serves the apps over WebRTC |
| **Agent desktop** | The screen an agent's computer use works on: a Cua sandbox (mode 2) or the computer's own screen through a Cua driver (mode 4) | Cua, through the sidecar |

What follows from it:

- A person never interacts with a Cua sandbox: taking over an agent desktop, which is built today, is removed. The
  person still watches it, as JPEG frames (D2).
- Mode 4 and the remote desktop use the same physical screen but share no code: the agent's Cua driver and the
  remote desktop's helper are separate processes on separate paths. The broker's one-driver lock is their only link
  (D22).
- Today's "real screen" (`host:<machine>`) mixes the two: it is what a person drives, and the screen agents use
  behind Let Agents Use It, both through the sidecar's `HostBackend`. The person's half becomes the remote desktop;
  the agents' half stays an agent desktop (D3).
- When this ships, `interaction-contract.md`, `infrastructure/desktops.md` and `apps.md` use these terms.

## Why

Watching a screen goes through LiveKit today, and the owner wants the remote desktop stack of Thinkmay's vendor
machines instead: Sunshine captures on the computer, the computer dials out over QUIC, and the apps get WebRTC from
the broker's side. Thinkmay relays through a chain of nodes; here there is one hop, and on a real deployment the
broker has a public address (owner, 2026-12-09).

What LiveKit costs this product, as read in the repo:

- **A second server to run.** The stack starts LiveKit only in dev mode on a laptop; a server "needs its own"
  (`docs/engineering/gaps.md`, Production stack). A broker with no LiveKit shows screens as JPEG frames at about
  3 a second.
- **A second address to open.** Apps and computers must both reach LiveKit by themselves; a tunnel does not carry
  its media (`docs/product/run-a-broker.md`, Cloudflare Tunnel).
- **Three SDKs.** `livekit` in the Python sidecar, `livekit-client` in the web app, the LiveKit Swift SDK in the
  Apple apps, and a pinned `livekit-server` for the end-to-end tests.
- **A picture that is not a remote desktop.** The sidecar takes a screenshot, decodes it with Pillow and hands RGBA
  to LiveKit's VP8 encoder, 10 times a second at 1280 wide (H2). Input does not use it at all.

And the remote desktop itself is thin: Linux X11 only, run through the agents' sidecar, and switched on beside the
agents' use of the same screen (H3).

## Findings

This repo read at `4dc4501e`. Thinkmay read on 2026-12-09 in the working tree at `~/thinkmay` (commit not recorded);
its facts come from one pass over the code and its engineering docs, and "not run" marks what nobody executed.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | The broker mints LiveKit room tokens: publish-only for the computer, subscribe-only for an app. It carries no media itself | `roomToken` in `project/desktops/live.go`; `Watch` and `UpdateWatch` in `project/desktops/screen.go` | The token code and the three `BROKER_LIVEKIT_*` settings go; a media process carries the video (D18) |
| H2 | Every live picture, of an agent desktop or the real screen, is screenshots: the sidecar's `_pump` calls the backend's `screenshot()`, resizes with Pillow and feeds RGBA frames to LiveKit, 10 fps, 2.5 Mb/s VP8 | `worker/sandbox/src/sandbox/live.py`; `publish` call in `worker/daemon/desktops/screen.go` | Replacing only the transport keeps 10 fps. The remote desktop gets a real capture and encoder (D6) |
| H3 | The real screen is one more kind of desktop beside the sandboxes, run by the same sidecar: a daemon started with `-host-screen` launches `python -m sandbox host`, whose `HostBackend` reads the X display with `XGetImage` and injects with XTEST. Built for Linux X11 only. Two switches guard it, Show Real Screen and Let Agents Use It, and a run can be lent the screen | `docs/product/agents.md`, The real screen (Linux); `HostBackend` in `worker/sandbox/src/sandbox/backends.py`; `gaps.md`, Real screens | The person's half leaves the sidecar for the remote desktop; the agents' half stays as mode 4 (D3) |
| H4 | Input goes over the broker socket as whole actions (`click`, `drag`, `type`, `key`, `scroll`), which the daemon turns into sidecar calls. There is no button-down or key-down | `ScreenInput` in `proto/protocol/v1/desktops.proto`; `Input` in `worker/daemon/desktops/screen.go` | Coarse for driving a computer by hand. The remote desktop gets down and up events (D12); agent desktops lose this path |
| H5 | A person's input to the real screen takes three hops: a JSON-RPC call to the sidecar's stdin, Python, then XTEST. To an agent desktop it takes four: the Cua SDK sends each action over HTTP to a server inside the container | `Input` in `worker/daemon/desktops/screen.go`; `CuaBackend`, `HostBackend` in `backends.py`; `cua_sandbox/transport/` in the sidecar's environment | Too slow for a stream of pointer moves. The remote desktop injects from its own helper (D25) |
| H6 | A computer reaches the broker over TLS 1.3 with its machine certificate, on the daemon port (TCP 8443) or, by default in the stack, inside a WebSocket on the public address (`via+https://`) | `shared/common/reach`; `BROKER_DAEMON_URL` in `compose.yaml` | The certificates a QUIC listener needs exist. The remote desktop needs UDP, so a computer that reaches the broker only through a tunnel gets none (D9) |
| H7 | The stack publishes no UDP port. On a domain the broker serves 80 and 443 itself; behind a Cloudflare Tunnel nothing is open at all | `compose.yaml`, `deploy/compose/https.yaml`, `run-a-broker.md` | A domain install opens the media ports (D10, D11); a tunnel install has no remote desktop |
| H8 | JPEG frames over the socket already serve thumbnails, thread covers and the fallback when video fails | `frames` in `worker/daemon/desktops/screen.go`; `apps.md`, Live screens and Covers | They stay, and are what a person sees of an agent desktop (D2) |
| H9 | The web app and the Apple apps each wrap the LiveKit SDK in one small file, with a 10-second fallback to frames | `watchScreen` in `apps/pwa/packages/client/src/client.ts`; `apps/apple/App/Sources/Services/LiveScreens.swift` | The change on each client is contained. The web needs no library for WebRTC; the Apple apps link one (D15) |
| H10 | The daemon runs on macOS, Linux and Windows as the signed-in person, with no admin rights: a `nohup` process on macOS and Linux, a hidden process on Windows. It replaces its own binary on update. A real Windows worker is not yet verified | `docs/product/machines.md`, install and updates | Capture and input run in the person's own session with no service. Without SYSTEM rights, the Windows lock screen and UAC prompts are out of reach (S6) |
| H11 | Thinkmay's encoder is a C++ fork of Sunshine 0.23.1 under GPL-3.0, with no network code. It captures on Windows (Desktop Duplication; NVENC and other hardware encoders) and macOS (ScreenCaptureKit, VideoToolbox H.264 and HEVC, AV1 fails; macOS 14.2 or later on Apple silicon), and desktop audio as Opus on both. It has no Linux capture; upstream Sunshine has X11, KMS and wlroots capture. It does not inject input | `worker/sunshine/LICENSE`, `src/platform/`, `docs/engineering/sunshine/architecture.md` in Thinkmay | It is the encoder (D6). Linux capture is ported back from upstream (D23), the source lives in its own GPL repository (D24), and input is ours (D25). Intel Macs and macOS before 14.2 get no remote desktop |
| H12 | Thinkmay's Sunshine is driven through a shared segment its parent creates: a fixed `MediaMemory` layout (3 display rings of 8 frame slots of 5 MiB, an audio ring, a control ring back), each frame a 17-byte header (index, duration at 90 kHz, flags with a keyframe bit) and the bitstream. The parent passes the segment and wake handles by inheritance (`--shm-handle`, `--output-wake`, `--control-wake`; auto-reset events on Windows, pipes on macOS), writes codec and audio settings, supervises the process and restarts it on exit | `docs/engineering/sunshine/architecture.md`, segment contract; `contract/ivshmem/smemory.h` in Thinkmay's proxy | The helper (D20, D25) is that parent: it creates the segment, reads the rings, and hands frame records to the daemon. The layout header must be written anew under Apache-2.0 or taken from the GPL repo's own copy (D26) |
| H13 | Thinkmay's hop carries those frame records, never RTP, on a QUIC stream with a 4-byte length in front. Keyframe and bitrate requests travel back on a second stream. The edge that holds the viewer packetises into RTP with pion (H.264, HEVC, AV1, Opus) | `forwarder/quic/util.go`, `forwarder/webrtc/forwarder.go` (`readLoopRTP`) in Thinkmay | The shape this project copies, written anew (D8) |
| H14 | Thinkmay's vendor machine dials the edge (the "reverse hop") and the edge then asks it for lanes, one new QUIC connection a lane, each admitted by a signed grant that names machine, session and edge | `forwarder/quic/hop.go`, `hop_vendor.go` in Thinkmay | Here the computer already dials a server that knows it by certificate. One connection with a stream a lane is enough; grants, lane dial-backs and relays fall away |
| H15 | Thinkmay's `forwarder/quic` and `forwarder/webrtc` pull in Vault PKI (and with it gRPC), vendor grants, a patched quic-go that an importing module does not get, and the `thinkmay-*` protocol names. The Thinkmay repo has no licence file | Import sets and cross-builds from the read of 2026-12-09 | Written anew here (D8) |
| H16 | Thinkmay's edge embeds a pion TURN server on UDP 3478 with per-session credentials sent to the client when it connects | `util/turn/turn.go` in Thinkmay; `clients/website/core/core/webrtc/signaling.ts` | The media process does the same (D17), with credentials minted by the broker for each watch |
| H17 | Thinkmay injects input from 16-byte HID records (move, button and key down and up, wheel, gamepad) in a helper beside the display, through `SendInput` on Windows and uinput on Linux; macOS is a stub | `worker/daemon/utils/hid` in Thinkmay; `docs/engineering/proxy/hid-input-protocol.md` | The event shape is what to copy. macOS injection (CGEvent) is new work (D25) |
| H18 | Thinkmay found that its macOS Sunshine must be started by an app that holds the Screen Recording grant; started as its own launchd job it exits. Guess, not checked: macOS ties the grant (and Accessibility, for injecting input) to the code signature, so a self-replacing daemon not signed by an Apple identity would be asked again after each update | `docs/engineering/sunshine/architecture.md` in Thinkmay; nothing read or run here | The helper is a signed app bundle that holds both grants and starts Sunshine (D20) |

## What stays

- The apps talk to one address, the broker's. No app ever connects to a computer.
- A computer only dials out, with its machine certificate from the workspace's CA.
- The remote desktop is off until the person turns it on with their passkey (today's Show Real Screen), and taking
  control of it needs the passkey too. Who drives, and the hand-back after 2 minutes away, are decided by
  `project/desktops` as today.
- JPEG frames over the socket: thumbnails, covers, and agent desktops.
- Agent desktops: Cua through the sidecar, and the agent's own actions. The sidecar holds no keys and speaks
  JSON-RPC over stdio to the daemon.
- Frames, video and sound are never stored.

## Design

The engineering shape is a proposal until the spikes at the end of this section have run.

```mermaid
flowchart LR
  subgraph computer [A worker's computer, the person's own session]
    sun[Sunshine fork:<br/>capture, encode video and sound] -- "shared segment, wakes" --> h[helper app:<br/>holds the grants, injects input]
    h -- "frame records, pipe" --> d[daemon]
    d -- "keyframe asks and input, pipe" --> h
  end
  d -- "QUIC, dialled by the daemon:<br/>video and sound up, keyframe asks and input down" --> m
  subgraph server [Broker's server, public address]
    m[media process:<br/>QUIC in, WebRTC and TURN out]
    b[broker]
    b -- "open and close sessions,<br/>who drives" --> m
  end
  m -- "WebRTC: H.264 or HEVC, Opus,<br/>data channels for input" --> web[Web app]
  m -- WebRTC --> apple[iPhone, iPad, Mac]
  web -. "offer and answer on the app socket" .- b
  d -. "watch and control on the daemon socket" .- b
```

The sidecar and Cua are not in this picture: they are the agent desktop's.

### Parts

| Part | Where | What it does |
| --- | --- | --- |
| Sunshine fork | Its own public GPL-3.0 repository, forked from Thinkmay's fork (D24); its signed binary ships with each daemon release | Captures the main display and the desktop's sound, encodes H.264 or HEVC and Opus, writes them to the segment's rings, makes a keyframe and follows the bitrate when asked. Linux X11 capture ported back from upstream (D23) |
| Helper | `worker/daemon` (Apache-2.0), one binary a platform; on macOS a small app bundle signed with the Apple Developer ID (D20) | Holds the platform's grants. Creates the segment and wakes, starts and supervises Sunshine, reads its rings and writes frame records to the daemon; reads keyframe asks and input events and injects input: XTEST on Linux X11, CGEvent on macOS, `SendInput` on Windows (D25) |
| Frame record | `shared/` (one package, every Go end imports it) | Thinkmay's shape (H12): frame index, duration, flags, payload, with a length in front on a stream |
| Media link, computer side | `worker/daemon` | While the computer is watched, holds one QUIC connection to the media process: streams for video and sound up, one stream back for keyframe and bitrate asks and input. No UDP, no remote desktop (D9) |
| Media process | A Go binary in the `broker` module (`cmd/media`), its own container in the stack (D18) | QUIC listener for computers with the daemon listener's certificate checks; one video and one audio track a watched computer, fanned out to every viewer's peer connection, packetised with pion; TURN on its own port (D17); input from the driver's data channels sent down to the computer. Holds no state that outlives a watch |
| Broker | `broker/`, `project/desktops` | Decides who may watch and who drives, as today. Asks the media process to open and close a session, passes the app's offer and answer, mints the TURN credentials, and tells the media process who the driver is |
| Viewers | `apps/pwa/packages/client`, `apps/apple` | A peer connection in place of a LiveKit room; the computer page's remote desktop entry (D4) |

### How a watch runs

1. A person opens a computer's remote desktop in an app; the app asks the broker to watch it.
2. The broker checks the switch, asks the media process to open a session for that computer, and tells the
   computer on the daemon socket, with the session id and the media process's address.
3. The daemon starts the helper, which starts Sunshine; the daemon dials the media process over QUIC with its
   machine certificate and opens the session's streams.
4. The broker answers the app with the media process's SDP offer and TURN credentials. The app sends its answer;
   ICE connects to the media process's UDP port, over TURN when the app's network needs it.
5. The first video frame a new viewer gets is a keyframe the media process asked for. HEVC is sent when every viewer
   picked it and the encoder has it, H.264 otherwise (D13).
6. While the remote desktop is on, whether or not anyone watches, the helper stays running and takes a still of the
   screen every 30 seconds with the platform's screenshot call, with no Sunshine and no QUIC. The daemon sends it over
   the daemon socket (a `ScreenFrame` like a thread's cover); the broker keeps the newest in memory only and the
   computer page draws it (D27). It is never written to disk or the blob store.
7. When the last viewer leaves, the broker closes the session; the helper stops Sunshine and the daemon closes the
   QUIC connection. Turning the remote desktop off stops the helper too.
8. If no video arrives within 10 seconds, the app says the remote desktop cannot be reached and why (the ports, the
   computer's version, its platform); there is no frames fallback for the remote desktop.

### Input

Taking control and handing back stay on the app socket, with the passkey check. Input events go on the viewer's
peer connection: a reliable data channel for buttons, keys, wheel, text and paste, and an unreliable one for pointer
moves, so a late move is dropped, not queued. The media process takes events only from the driver the broker named
and sends them down the QUIC connection; the daemon writes them to the helper, which injects them. Events have
button and key down and up, so a held key and a live drag work (D12).

While a mode 4 agent is using the screen, a person may watch it through the remote desktop; taking control pauses
the agent's computer use until they hand back, through the broker's one-driver lock (D22).

### Agent desktops

The agent desktop is not redesigned here. What changes for it:

- The sidecar's `publish` and `live.py` are removed. A person watching an agent sees JPEG frames (D2).
- Taking over is removed. The broker refuses control and input for `run:` and `sandbox:` desktops, the daemon no
  longer turns a person's input into sidecar calls, the thread state "Waiting for you to hand back" goes, and the
  control view serves the remote desktop only. An agent's actions in a sandbox never wait for a person.
- Agents keep using the computer's own screen (mode 4), through a Cua driver on the host started by the sidecar,
  separate from the remote desktop's helper. Whether `HostBackend` is that driver or is replaced by Cua's own host
  driver is left to the plan. Its actions wait while a person drives (D22).
- Work that needs a person's sign-ins runs in mode 4 on the computer where the person signed in (D21). The
  standing sandbox is removed (D26): `sandbox:<machine>`, its Machines entry and `desktop.open` go, and an agent's
  sandboxes are per run.

### What is taken from Thinkmay, and what is not

| Thinkmay | Here |
| --- | --- |
| Sunshine and its segment contract, started by a parent that holds the grants (H11, H12, H18) | The same, forked into its own GPL repository, Linux capture added |
| Frame records on a QUIC stream, RTP only at the viewer's edge (H13) | The same, written anew (D8) |
| The machine dials out (H14) | The same; it already does |
| Keyframe on viewer loss, one keyframe a second at most | The same; a keyframe is due within RTT + its size ÷ the link's bandwidth + one frame (S4) |
| A patched quic-go whose congestion control does not read loss as congestion | Stock quic-go until Thinkmay's live runs pass and the patch is released (owner, 2026-12-14), though stock fell behind without bound at 1% loss (S4); the link is on v0.59.1, the patch's base, so it comes in as a `replace` and one `SetRateControlled` call |
| pion on the edge, a static RTP track fed by a packetiser, an embedded TURN server (H16) | The same, in the media process |
| Down and up input events, injected beside the display, an unreliable channel for motion (H17) | The same shapes, as protobuf messages, injected by the helper |
| Desktop audio as Opus on its own lane | The same, a stream on the one QUIC connection |
| A chain of relays, routing, lane dial-backs, session grants | None: one hop, and the machine certificate is the authority |
| A SYSTEM service reaching into the console session | The helper in the person's own session |
| A WebSocket and a peer connection a lane, viewer tokens | One peer connection, signalled on the app socket |
| Vault PKI, pacer, FEC, reference-frame invalidation, microphone, gamepads | Not in the first version (Out of scope) |

### What changes in the contract

`proto/protocol/v1/desktops.proto`, in one pull request with every platform:

- `ScreenWatch`: `livekit_url` and `livekit_token` are reserved; a session id and the media process's address are
  added for the broker-to-daemon direction.
- `ScreenLive` (`url`, `token`, `room`) becomes the media process's SDP offer, the TURN servers and credentials, and
  the session id.
- New: the app's SDP answer; the input events (pointer move, button, key, wheel, text, paste) as data channel
  messages.
- `ScreenControl` and `ScreenInput` apply to the remote desktop only; for an agent desktop the broker answers
  `forbidden`. The `you` driver goes for agent desktops; for a mode 4 screen it means the person paused the agent.
- The remote desktop is its own object on a computer, not a `Desktop` in the Screen grid (D4).
- The broker-to-media API is internal to the stack and not part of the contract; it is written into
  `docs/engineering/` with the code.
- `docs/product/interaction-contract.md`, `infrastructure/desktops.md`, `apps.md` and `infrastructure/run-a-broker.md`
  are rewritten with it.

### Screens

The remote desktop gets its own entry on a computer's page, apart from the Screen grid of agent desktops (D4). The
HTML prototype in `prototype/` draws the iPhone and the web; the iPad and Mac apps take the iPhone's groups in their
own layout. It is reviewed before app code. It also shows the state when the remote desktop cannot be reached (step 8), and the agent desktop with no
Control. The control view keeps its design, gains held keys, and gets a mute button for sound.

### What changes in the stack

- `deploy/compose/livekit.yaml`, the `livekit` profile, the `LIVEKIT_*` lines of `.env.example` and
  `configure.sh`, and the `livekit-server` pin in `mise.toml` are removed.
- A `media` service is added (`deploy/compose/media.yaml`), from the broker's image. On a domain, `configure`
  publishes its three UDP ports: QUIC for computers, WebRTC for apps, TURN (D10, D11, D17). `doctor` checks that
  each answers from outside. With no domain (a tunnel), the service does not run and apps say so.
- The media process reads each workspace's CA and its own certificate from the broker's data folder, read-only.
- Go gains quic-go and pion (webrtc, turn); the Apple apps gain a prebuilt WebRTC framework (D15). Lost: the
  `livekit` Python package, `livekit-client` and the LiveKit Swift SDK.
- The daemon's release ships the helper and the Sunshine binary for each platform beside it; the macOS helper is
  signed and notarised with the Apple Developer ID.

### Spikes, before the plan gate

| # | Spike | Settles |
| --- | --- | --- |
| S1 | Linux X11: upstream Sunshine's X11 capture ported into the fork, started by a helper that creates the segment; 60 fps at 1080p with a software encoder and with VA-API or NVENC; time to a keyframe on request; input from the helper through XTEST, time from event to frame | D23, D25, D12 |
| S2 | macOS: the fork started by a signed helper app holding Screen Recording and Accessibility; CGEvent input; whether the grants survive a daemon update; 60 fps H.264 and HEVC on Apple silicon | H18, D20, D25, D13 |
| S3 | Windows: the fork started by a helper in the person's session (not SYSTEM); Desktop Duplication, `SendInput`, what happens at the lock screen and a UAC prompt | H10, D5 |
| S4 | quic-go from a daemon to a media process holding the workspace's certificates, the fingerprint as server name, video and Opus streams at 60 fps | D9, D18 |
| S5 | A pion peer with TURN on the media process, offer and answer in one round trip, H.264 and HEVC negotiation, watched from Chrome, Firefox, Safari, Safari on an iPhone, and the Tauri web views | D13, D17, D19 |
| S6 | A prebuilt WebRTC framework in the Apple apps drawing H.264 and HEVC and playing Opus, with its size in the build | D15 |

## Questions

Every recommendation is the agent's; every answer is the owner's.

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Does LiveKit go completely, or stay as a choice beside the new stack? | Remove it; keep both behind a setting | Remove it | 85%: two media paths double the tests | Remove it completely | Owner, 2026-12-09 |
| D2 | With LiveKit gone, what does a person see when watching an agent desktop? | JPEG frames; the same video stack fed by encoding Cua screenshots; keep LiveKit for agent desktops only | JPEG frames | 60%: a person only watches an agent desktop | JPEG frames | Owner, 2026-12-09 |
| D3 | May an agent still use a computer's own screen (today's Let Agents Use It, H3)? | No; yes, as an agent desktop through the sidecar, separate from the remote desktop | No | 55%: followed the first reading of the terms | Yes: computer use on the worker computer is mode 4, through a Cua driver, kept separate from the person's remote control | Owner, 2026-12-09 |
| D4 | Where is the remote desktop in the apps? | Its own entry on a computer's page; a tile in the Screen grid | Its own entry, with a prototype first | 60%: the same split as the terms | Its own entry on the computer page | Owner, 2026-12-09 |
| D5 | Which platforms does the first version cover? | Linux X11 only; Linux X11 and macOS; all three; macOS first | Linux X11 and macOS | 50%: a real Windows worker is not yet verified | All three; changed to macOS and Windows, Linux X11 later, on 2026-12-14 | Owner, 2026-12-09; 2026-12-14 |
| D6 | What captures and encodes? | Our own helper per platform; ffmpeg as a child; Thinkmay's Sunshine | Our own helper | 55%: no GPL code | Thinkmay's Sunshine | Owner, 2026-12-09 |
| D7 | Is Sunshine used, as a GPL-3.0 binary beside the Apache-2.0 daemon? | Never; as a separate binary with its source offered | Never | 65% | Yes: follows D6; how is D24 | Owner, 2026-12-09 |
| D8 | How does Thinkmay's Go networking code get here (H15)? | Import the module; copy its packages; write the core anew following its wire shapes | Write it anew | 75%: one hop needs a small part, and the module is unlicensed | Write it anew | Owner, 2026-12-09 |
| D9 | A computer that reaches the broker only through the public address cannot use UDP. How does its video travel? | Frame records over the TLS road; JPEG frames only; require UDP | Over the TLS road | 60% | Require UDP: no remote desktop without the QUIC port | Owner, 2026-12-09 |
| D10 | Does the default stack open UDP? | Yes on a domain, `doctor` checking; the operator opts in | Yes on a domain | 70% | Yes on a domain. A real deployment has a public address | Owner, 2026-12-09 |
| D11 | One UDP port or two? | Two; one shared | Two | 65% | Two (plus TURN's, D17) | Owner, 2026-12-09 |
| D12 | Do down and up input events ship with the first version (H4)? | Yes; video first with whole actions | Yes | 70% | Yes, with 60 fps video (D14) | Owner, 2026-12-09 |
| D13 | Which codec? | H.264; H.264 and HEVC when the viewer can; H.264 and AV1 when the viewer can | H.264 | 80%: decoded everywhere | H.264, and HEVC when the viewer can and picks it | Owner, 2026-12-09; H.264 the default, 2026-12-27 |
| D14 | What picture does a viewer get by default? | 30 fps up to 1920 wide at about 4 Mb/s; 60 fps | 30 fps | 50% | 60 fps, lowered when the viewer reports loss | Owner, 2026-12-09 |
| D15 | Which WebRTC library do the Apple apps link? | A prebuilt WebRTC framework; the LiveKit SDK's WebRTC only | A prebuilt framework | 60% | A prebuilt WebRTC package | Owner, 2026-12-09 |
| D16 | Is sound carried? | No; the desktop's audio as Opus | Not in the first version | 65% | Yes, from the start | Owner, 2026-12-09 |
| D17 | Does the server run TURN? | No, ICE over TCP; yes | No | 70%: the server has a public address | Run TURN, in the media process | Owner, 2026-12-09 |
| D18 | Where does the media hub live? | Inside the broker; a separate process | Inside the broker | 70% | A separate process beside the broker | Owner, 2026-12-09 |
| D19 | Does the Tauri desktop shell show the remote desktop as video? | Where its web view has WebRTC; not in the first version | Where it works | 55% | Where it works | Owner, 2026-12-09 |
| D20 | On a Mac, which program holds Screen Recording and Accessibility (H18)? | The daemon; a signed helper app; the Mac app | A signed helper app | 50% | A signed helper app, which also starts Sunshine | Owner, 2026-12-09 |
| D21 | The standing sandbox exists so a person signs in once and agents keep the sign-ins. With no person's input in a sandbox, what becomes of it? | Keep it, sign-ins another way; remove it; run work that needs sign-ins in mode 4 | Keep it, sign-ins another way | 45% | Work that needs a person's sign-ins runs in mode 4 on the worker computer | Owner, 2026-12-09 |
| D22 | When a mode 4 agent is using the screen and a person opens the remote desktop, what happens? | Watch, and taking control pauses the agent; watch only; opening it stops the agent | Watch, control pauses the agent | 60% | Watch; taking control pauses the agent until hand back | Owner, 2026-12-09 |
| D23 | Thinkmay's Sunshine has no Linux capture. What captures on Linux? | Port upstream's Linux capture into the fork; our own Linux helper; stock upstream Sunshine on Linux | Port upstream's | 60%: one encoder binary for every platform | Port upstream's Linux capture into the fork | Owner, 2026-12-09 |
| D24 | Where does Sunshine's GPL source live, given this repo is Apache-2.0 and published? | Its own public repository, binary shipped with the daemon; a folder in this repo; ask a lawyer first | Its own repository | 60%: keeps this tree one licence; whether shipping the two together needs more than the source offered was not checked by anyone qualified | Its own public repository; the daemon release ships its built binary | Owner, 2026-12-09 |
| D25 | Sunshine does not inject input. What does? | Our own helper; input added to the Sunshine fork | Our own helper | 65%: Apache code, and the helper already holds the grants | Our own helper | Owner, 2026-12-09 |
| D26 | With work that needs sign-ins in mode 4 (D21) and no person's input in a sandbox, is the standing sandbox removed? | Remove it, with `sandbox:<machine>`, its Machines entry and `desktop.open`; keep it as a sandbox agents may share between runs | Remove it | 60%: reading D21, it has no other use a person asked for; an agent that wants a home that survives between runs would lose it | Remove it | Owner, 2026-12-09 |
| D27 | The computer page shows a still of the remote desktop when it is on (prototype, Remote desktop ready). Does the computer send a still of its own screen every 30 seconds while nobody watches, as an agent's thread sends its cover? | Yes, while the remote desktop is on, kept in memory only; no, the tile shows the state and the picture appears only when you open it; only the last frame of your own last session | No still: the state only | 60%: it is a picture of a person's own screen sent with nobody looking, which a thread's cover is not; the page loses a glance at what the agent in mode 4 is doing. Product shape, so the owner's call | Yes: a still every 30 seconds while the remote desktop is on, kept in the broker's memory only | Owner, 2026-12-09 |
| D28 | Today agents may use the real screen only while it is on (Let Agents Use It needs Show Real Screen). Under the new terms, is Let Agents Use This Screen independent of the remote desktop? | Independent (the prototype); still needs the remote desktop on | Independent | 70%: mode 4 and the remote desktop share no code, and an agent's computer use should not need a person's video on; the switch keeps its own passkey step | Independent | Owner, 2026-12-09 |

## Out of scope

- Agent desktops beyond losing LiveKit and a person's control: Cua, the sidecar, agents' actions.
- Relays, regions, routing between brokers, and any second hop.
- A remote desktop for a computer that reaches the broker only through a tunnel (D9).
- Session grants, vendor identity, TPM attestation and everything else in Thinkmay's project that is about
  renting someone else's machine.
- Wayland, KMS capture on Linux, Intel Macs and macOS before 14.2 (H11), the Windows lock screen and UAC prompts
  unless S3 finds a way in the person's session.
- Microphone, gamepads, clipboard sync beyond paste.
- More than one display on a computer: Sunshine shows the main one.
- A direct connection between an app and a computer.
- Recording a screen.
