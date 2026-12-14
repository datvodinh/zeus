# Remote desktop plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md). Written 2026-12-10 from the spec as answered on 2026-12-09 (D1 to D28), with
the code read at `08510953`. Waiting for the owner's approval of the spec, the prototype and this plan (G.1 to G.3).
The six spikes run after G.1 and G.2 and before any production code; each result is written into the Spikes table,
and a result that disproves a hypothesis changes the spec and this plan in the same commit, before G.3.

## Constraints

- Work on `main`, a pull request a task group. Nothing of a phase reaches users before its "done when" is met.
- A contract change is one pull request: `proto/protocol/v1/desktops.proto`, `mise run gen`, the broker, the project
  side, the daemon, the web app and the Apple apps (root `AGENTS.md`). This plan has two: P1 (agent desktops lose
  LiveKit and control) and P2 (the remote desktop). Each takes the next free contract version when it merges;
  [contract-leftovers](../finished/contract-leftovers/README.md) holds v1.61 to v1.65 in its plan.
- Tests first, in every layer ([testing.md](../../engineering/testing.md)): unit tests beside the code, an integration
  test where packages meet, an end-to-end test where a module boundary is crossed, and a property test for each rule
  the design states ([property-tests.md](../../engineering/property-tests.md)).
- Licences: this repository stays Apache-2.0. No Sunshine source and no Thinkmay source is copied here. The segment
  layout is written anew from the documented contract (H12); the frame
  record and the QUIC framing are written anew (D8). The Sunshine fork lives in its own public GPL-3.0 repository
  (D24), and the daemon release ships its binary beside the daemon, with a notice naming where the source is.
- Import boundaries: the media process is `broker/cmd/media` and imports only `shared/` and its own packages under
  `broker/pkg/media`; it never imports `broker/internal/server`. The frame record lives in `shared/media` so the
  daemon and the media process share one definition. The helper is `worker/daemon/cmd/helper` and imports nothing of
  the daemon but `shared/media`.
- The daemon stays `CGO_ENABLED=0` (`worker/daemon/.goreleaser.yaml`). The helper may not: XTEST, CGEvent and
  `SendInput` are called through `purego` and `golang.org/x/sys/windows` where that works, and S1 to S3 say whether
  the helper needs cgo on any platform. If it does, it is built on that platform's runner, not cross-built.
- Nothing is stored: no frame, video, sound or still is written to disk, the blob store or Postgres (spec, What
  stays). The still of D27 lives in the broker's memory only.
- One driver: who drives a screen is decided only in `project/desktops`. The media process takes input only from
  the viewer the broker named; a mode 4 agent's actions wait while a person drives (D22).
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a
  folder. `project/desktops` has 10 files today, so the remote desktop's broker side is its own package,
  `project/remote`.
- Docs ship with each phase: `docs/product/infrastructure/desktops.md`, `broker.md`, `run-a-broker.md`,
  `updates.md`, `docs/product/apps.md`, `docs/product/interaction-contract.md`, `docs/product/overview.md`,
  `docs/engineering/development.md`, `testing.md`, `apple-runner.md`, and the Real screens and Production stack rows
  of `docs/engineering/gaps.md`.
- Overlap with [agent-sandboxes](../agent-sandboxes/README.md): it builds on the four modes and on D21 and D26 here
  (its H6). This plan removes the standing sandbox and a person's control of agent desktops (P1); agent-sandboxes
  owns when a thread runs in mode 2 or mode 4 and the host-runs switch. P1 lands first, or both plans name the
  order before either starts.
- No database migration.

## Spikes

Run on throwaway branches after G.1 and G.2; the code is not merged. The Sunshine fork's repository is created for
S1 and kept, since it is not this repository's code.

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | Upstream Sunshine's X11 capture ports into Thinkmay's fork and runs under a Go helper that creates the segment and wakes; 1080p at 60 fps with x264 (software) and with VA-API or NVENC; a keyframe is out within 50 ms of the ask; an XTEST event from the helper shows in a frame within 50 ms; the helper calls XTEST through `purego` | Below 45 fps sustained with a hardware encoder, a keyframe takes more than 100 ms, or XTEST needs cgo | A Linux X11 desktop (Ubuntu 24.04, Xorg), one machine with an Intel or AMD GPU and one with NVIDIA, the fork at its first commit, this repo at the plan's commit | | Software-only machines get 30 fps (D14's lowering), or the helper is built with cgo on a Linux runner |
| S2 | On an Apple silicon Mac on macOS 14.2 or later, a helper app bundle signed with the Developer ID holds Screen Recording and Accessibility, starts the fork, injects through CGEvent; the grants survive replacing the daemon binary and survive replacing the helper with a newer build signed by the same identity; 60 fps H.264 and HEVC from VideoToolbox | A grant is asked again after either replacement, or the fork exits when started by the helper (H18) | The owner's Apple silicon Mac, macOS 26, the Apple Developer ID, rcodesign or `codesign`. Run 2026-12-14 on an Apple silicon Mac, macOS 26.4, Go 1.27.3, the fork's macOS build of 2026-12-03, one 1920×1080 display; no Developer ID in the keychain, so the helper ran unsigned from a terminal holding both grants | **Part held (2026-12-14).** A Go helper created the segment (unlinked `shm_open`, stamped), two pipes, started the fork with `--shm-handle`, `--output-wake` and `--control-wake`, and read its rings: H.264 59.9–60.0 fps, 1.65 Mb/s on a still desktop, frame gap p99 24 ms; HEVC 59.9 fps, 0.90 Mb/s, p99 20 ms; first frame 0.5 s after start (3.9 s on a cold first run); system audio as Opus, about 100 packets a second; a keyframe 6–23 ms after the ask once streaming; a CGEvent move posted through `purego` landed (cursor read back) and the next frame came 20–44 ms later. `shm_open` is variadic and needed cgo; CGEvent did not. Not yet run: the signed helper bundle holding its own grants, the fork started from it rather than from a terminal (H18), and the grants across a daemon and a helper replacement; these wait for the Developer ID | | If the helper's update re-asks: the helper is updated only with a new major version, and the app tells the person to grant again. If the fork will not start: macOS leaves P3 |
| S3 | On Windows 11, a helper started by the daemon in the person's own session (not SYSTEM) runs the fork with Desktop Duplication and NVENC or software x264, injects through `SendInput`; at the lock screen and at a UAC prompt the capture shows a still or black picture and recovers when the desktop returns, with no crash | The helper cannot capture without SYSTEM, or a lock or UAC prompt kills the fork and it does not recover on restart | A Windows 11 machine with the daemon installed by `install.ps1`, a real worker for the first time (H10). Run 2026-12-14 on a Windows 11 Pro 26100 cloud PC (a QEMU VM, RTX 3060 Ti passed through, driver 581.29, one Parsec virtual display 1920×1200), the daemon built at `624ce71d`, the fork's production build `ccd5bbb7`, beside Thinkmay's own stream on the same display; UAC off on that PC (`EnableLUA=0`) | **Capture held; the lock screen is out of reach (2026-12-14).** A Go helper with `CGO_ENABLED=0` and `golang.org/x/sys/windows` only created an unnamed inheritable mapping and two auto-reset events and passed them through `AdditionalInheritedHandles`; the fork took them first try. The fork captured through WGC both elevated and under a filtered Medium token built as UAC builds it (owner and default DACL the user's; an earlier token that kept Administrators as owner could not open its own pipes, and its WGC refusal and slower keyframes were withdrawn the same day): every run 60.0 fps with NVENC, H.264 1.4–1.5 Mb/s and HEVC 2.0–2.1 Mb/s, frame gap p99 19–20 ms, no frame index gaps, audio throughout; first frame 2.3–2.5 s elevated, a keyframe 17–37 ms after the ask at either level; `SendInput` moves landed every time, the next frame 16–17 ms later. At the lock, frames stopped in the same second (no still, no black frame) while audio went on; the fork exited cleanly on its 10-second no-video watchdog, and restarted while locked it loops on `DuplicateOutput` access denied without crashing. Thinkmay's stream, run the same way, went blind too, so the person could not unlock the PC through it. Recovery after the unlock and a real UAC prompt were not measured | Windows stays in P4. The helper restarts the fork with a back-off while the desktop is locked; the viewer shows the computer as locked rather than a stale frame; a person cannot unlock a Windows worker through the remote desktop, so `machines.md` tells them to switch off the lock and sleep on a worker (the owner decides whether that stays the answer). To run: recovery after an unlock, and a UAC prompt on a PC with UAC on | If capture needs SYSTEM: Windows leaves P4, and its row in `gaps.md` says why. Lock screen and UAC stay out of scope either way unless this finds a way |
| S4 | quic-go from a daemon to a media process holding the workspace's CA and the daemon listener's certificate, the machine certificate checked as on the daemon port and the fingerprint as server name, carries 1080p60 frame records (about 8 Mb/s) and Opus with a keyframe ask round trip under one RTT plus 10 ms | Certificate checks need a second CA, or the stream stalls under 1% loss for more than 500 ms | A daemon on a Mac or Linux worker, the media process in the stack on a server with a public address, `tc netem` for loss. Run 2026-12-10 on an Apple M5, macOS 26.4, Go 1.27.4, quic-go v0.66.0, both ends in one process on loopback, a Go UDP proxy for delay and loss in place of `tc netem`, synthetic records | **Disproved (2026-12-10).** Certificates pass: one listener holds two workspace CAs chosen by server name (`<CA fingerprint>.ca.invalid`, as `shared/common/servername.go` does, not the machine fingerprint), every wrong certificate is refused, no second CA. Loopback passes (8.91 Mb/s, p99 3.9 ms, keyframe ask at most RTT + 3.2 ms). At 40 ms RTT with no loss the keyframe ask takes RTT + 19 ms. At 1% loss each way with stock quic-go the video falls behind without bound (4.43 Mb/s, p50 17.7 s, max 32 s at 20 ms each way; max 5.2 s at 10 ms each way). The cause is quic-go's congestion control: with loss ignored as a signal the same link holds 8.91 Mb/s, p99 80 ms, longest gap 107 ms. Audio stayed within p99 61 ms | Taken into the design 2026-12-11, after the owner said to go on: the loss-tolerant congestion controller (Thinkmay's patched quic-go) moves into the first version; the keyframe bound becomes RTT + keyframe size ÷ bandwidth + one frame; audio stays on its own stream, no datagrams (spec: What is taken from Thinkmay) |
| S5 | A pion peer with an embedded TURN server on the media process, offer from the server and answer from the app in one round trip on the app socket, H.264 and HEVC offered and the viewer's answer choosing, plays in Chrome, Firefox, Safari, Safari on an iPhone, WebView2 and WebKitGTK; an unreliable data channel for moves and a reliable one for keys | A browser on the list needs a client-side offer, or TURN over UDP fails from a network that blocks only inbound UDP | The media process at its spike commit; the browsers' current stable versions; one viewer behind a carrier NAT (a phone hotspot). Run 2026-12-10 on an Apple M5, pion/webrtc v4.2.29, pion/turn v5.1.3, Playwright 1.65.1, a looped file as the source | **Holds where tested (2026-12-10).** Offer from the server and answer over a WebSocket in one round trip, no trickle. Chrome 158 and WebKit 27.2 chose HEVC; Chromium 159 headless and Firefox 159 chose H.264; all played 1280×720 at about 60 fps. Both data channels pass in all four (moves 190–200 of 200 unordered, keys 200 of 200 in order). Relay-only through TURN with per-session credentials passes in all four; a wrong password never connects. Not yet run: Safari.app, Safari on an iPhone, WebView2, WebKitGTK, a carrier NAT and a network that blocks only inbound UDP | None yet; WebKitGTK, WebView2 and the network cases are still open | D19 holds, the Linux desktop shell opens the remote desktop in the system browser |
| S6 | A prebuilt WebRTC Swift package draws H.264 and HEVC and plays Opus on iPhone, iPad and Mac, with the two data channels, and adds less than 25 MB to the iPhone app's download size | The package does not build with Tuist, or the size is above 40 MB | The Apple apps at the plan's commit, Xcode 26, one iPhone, one iPad, one Mac | | Above 25 MB: the owner decides between the size and dropping HEVC on Apple (a new question, D29) |

Not spiked, because each rests on a library already used here or a documented API: the broker's socket messages,
the passkey step-up, JPEG frames over the socket, Opus in the browsers.

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P0 | The spikes, recorded above (S1 dropped with Linux, 2026-12-14); the Sunshine fork's repository | S2 to S6 recorded; the spec and this plan changed where a result says so; G.3 ticked |
| P1 | Agent desktops without LiveKit and without a person's control; the standing sandbox removed (D1, D2, D26) | `mise run //proto:check`, `mise run //project:check`, `mise run //broker:check`, `mise run //worker/daemon:check`, `mise run //worker/sandbox:test`, `mise run //apps/pwa:check`, `mise run integration` pass; T.1 to T.12 pass |
| P2 | The parts every platform shares (Linux X11 left this scope 2026-12-14): the helper's platform-neutral core, the media link, the media process and its service, the broker's sessions and still, the web and Apple viewers, input with down and up, the one-driver lock with mode 4 (D4, D6 to D20, D22 to D25, D27, D28) | Every P1 check again, plus `mise run e2e`; T.13 to T.38 pass |
| P3 | macOS: the signed helper app, ScreenCaptureKit through the fork, CGEvent input, the helper and fork in the daemon's update | T.39 to T.43 pass |
| P4 | Windows: the helper in the person's session, Desktop Duplication through the fork, `SendInput`; the first verified Windows worker | T.44 to T.47 pass |

D5 was changed on 2026-12-14 to macOS and Windows; Linux X11 waits for a later project, and its tasks (S1, P2.3,
P2.4's XTEST) are kept below, marked as left. P2 has no platform of its own, so it reaches users with P3: until then a
worker shows "not yet on this computer's platform" (spec, How a watch runs, step 8). The remote desktop is announced
after P4, or after the phase a spike drops, with `gaps.md` saying which platform waits and why. Linux keeps today's
real screen (`-host-screen`) until it gets the remote desktop, so P2.10 removes the person's path to `HostBackend` only
on the platforms that have the remote desktop.

## Order

Tasks inside each phase, in the order they are built:

**P1, agent desktops lose LiveKit and control** (one contract pull request, then the stack):

1. **P1.1 Wire.** `ScreenWatch.livekit_url` (4) and `livekit_token` (5) reserved; `ScreenLive` deprecated (its
   fields stay until P2.1 reshapes it); `DesktopOpen` and `DesktopClose` stay for the `host:` screen until P2.10, and
   only the sandbox kind goes; the `forbidden` reason (`agent_desktop`) for control and input on `run:` desktops
   documented. `mise run gen`.
2. **P1.2 Broker.** `project/desktops` refuses `ScreenControl` and `ScreenInput` for agent desktops; the LiveKit
   token code (`live.go`) and the `BROKER_LIVEKIT_*` settings go; `features.go` stops announcing live video;
   `sandbox:<machine>` goes and `desktop.open` opens only `host:`. The `host:` screen keeps its frames and whole-action input until P2.10.
3. **P1.3 Daemon.** `desktops/screen.go` stops calling `publish` and stops turning input into sidecar calls for agent
   desktops; the standing sandbox's start and Machines entry go, and `desktop.open` serves only `host:`.
4. **P1.4 Sidecar.** `live.py`, the `publish` method and the `livekit` dependency go.
5. **P1.5 Web.** `watchScreen` in `@app/client` serves frames only; Take Over, Hand Back and "Waiting for you to hand
   back" go from the thread's screen; `livekit-client` goes.
6. **P1.6 Apple.** `LiveScreens.swift` serves frames only; control leaves `ControlScreen` for agent desktops; the
   LiveKit Swift package goes from `Project.swift`.
7. **P1.7 Stack.** `deploy/compose/livekit.yaml`, the `livekit` profile, the `LIVEKIT_*` lines of `.env.example` and
   `configure.sh`, and the `livekit-server` pin in `mise.toml` go.
8. **P1.8 Docs and gaps.**

**P2, the remote desktop on Linux X11:**

1. **P2.1 Wire** (one pull request with P2.9 to P2.12's stubs so every platform builds): the remote desktop as its
   own object on a computer (state, platform, still, who drives, can't-reach reason); `ScreenWatch` gains the session
   id and the media process's address; `ScreenLive` becomes the offer, the TURN servers and credentials and the
   session id; the app's answer; the input events (move, button down and up, key down and up, wheel, text, paste) as
   data channel messages; `you` as driver of a mode 4 screen means the agent is paused. `mise run gen`.
2. **P2.2 Frame record** in `shared/media`: index, duration at 90 kHz, flags with a keyframe bit, payload, with a
   4-byte length in front on a stream; the control records (keyframe ask, bitrate) and the input record.
3. **P2.3 Sunshine fork** in its repository: S1's Linux X11 capture finished; its release built for
   linux-amd64 and linux-arm64 with a signed checksum.
4. **P2.4 Helper, Linux:** creates the segment and wakes, starts and supervises the fork, restarts it on exit, reads
   the rings into frame records on a pipe, reads control and input from a pipe, injects through XTEST, takes the
   30-second still with `XGetImage` while the remote desktop is on.
5. **P2.5 Daemon's media link:** starts the helper when the remote desktop is turned on, dials the media process
   over QUIC on `ScreenWatch`, one stream for video, one for sound, one back; closes on the broker's word; sends the
   still as a `ScreenFrame`.
6. **P2.6 Media process** `broker/cmd/media` and `broker/pkg/media`: the QUIC listener with the daemon listener's
   certificate checks; a session per watched computer; one video and one audio track fanned to every viewer, pion
   packetisers; the first frame a new viewer gets is a keyframe it asked for, one ask a second at most; the embedded
   TURN server; the internal API the broker drives (open, close, offer, answer, driver), on the stack's network only.
7. **P2.7 Stack:** `deploy/compose/media.yaml` from the broker's image; `configure` publishes its three UDP ports on
   a domain and leaves the service off behind a tunnel; `doctor` checks each port from outside; the media process
   reads each workspace's CA and its certificate read-only.
8. **P2.8 Broker:** `project/remote` opens and closes sessions, passes the offer and answer, mints TURN credentials a
   watch, names the driver to the media process, keeps the newest still in memory, answers "can't reach" with its
   reason (no media service, the computer's version, its platform, no QUIC from the computer); the one-driver lock
   with mode 4 in `project/desktops` (D22); Let Agents Use This Screen independent of the remote desktop (D28).
9. **P2.9 Web viewer:** a peer connection in `@app/client`; the computer page's remote desktop entry and the control
   view per the prototype, with held keys and a mute button; the can't-reach state after 10 seconds.
10. **P2.10 Old real screen out:** the `host:` desktop's person path (`HostBackend` driven by a person, the switch
    Show Real Screen as a desktop in the Screen grid) goes; the agents' half stays as mode 4.
11. **P2.11 Apple viewer:** the WebRTC package from S6; the computer page's remote desktop entry on iPhone (iPad and
    Mac in their layout); the control view with held keys and mute.
12. **P2.12 Tauri shell:** the remote desktop where its web view has WebRTC (D19, per S5).
13. **P2.13 Release files:** the daemon's release carries `helper-linux-<arch>` and `sunshine-linux-<arch>` beside
    the daemon, with the GPL notice; the self-update offer names all three and replaces them together.
14. **P2.14 Docs and gaps.**

**P3, macOS:** P3.1 the helper as an app bundle signed and notarised with the Developer ID (per S2); P3.2 the fork's
macOS build in its repository; P3.3 CGEvent input and the still with the platform's screenshot call; P3.4 the
release and the update carry the bundle; the grant prompts on first turn-on; P3.5 docs.

**P4, Windows:** P4.1 the helper in the person's session (per S3); P4.2 the fork's Windows build; P4.3 `SendInput`
and the still; P4.4 the release and `install.ps1`; P4.5 docs, and the Windows row of `gaps.md`.

## Test design

One row a behavior, refusals included. Names are fixed here and each test is written before its code. The end-to-end
tests use a fake helper (`e2e/go/fakes`) that plays a recorded H.264 and Opus file and records the input it gets, so
the suite runs on every Linux runner; T.37 runs the real fork under Xvfb.

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1.1 | The LiveKit fields are reserved; `DesktopOpen` stays for `host:`; every platform builds | `buf breaking` against `main` (the reservations are the intended break), `mise run gen:verify` | lint, gen | `mise run //proto:breaking`, `mise run gen:verify` |
| P1.2 | Taking control of a `run:` or `sandbox:` desktop is refused with `forbidden`, and its input never reaches the computer | `TestAgentDesktopRefusesControl` in `e2e/go/desktops`; `TestControlRefusedForAgentDesktops` in `project/desktops` | e2e:go, unit | `cd e2e/go && go test ./desktops -run TestAgentDesktopRefusesControl` |
| P1.2 | No caller can drive an agent desktop by any order of control and input messages | property `TestNoPersonDrivesAnAgentDesktop` in `project/desktops` | property | `mise run //project:test` |
| P1.2 | A person watching an agent desktop gets JPEG frames, and the broker has no LiveKit settings | `TestWatchingAnAgentIsFrames` in `e2e/go/desktops` (replaces `TestLiveScreenOverLiveKit`, `TestLiveScreenFallsBackWhenLiveKitIsDown`, `TestLiveScreenAndTakeOver`) | e2e:go | `cd e2e/go && go test ./desktops -run TestWatchingAnAgentIsFrames` |
| P1.2 | Covers and thumbnails still arrive | `TestThreadCover` in `e2e/go/desktops`, unchanged | e2e:go | `cd e2e/go && go test ./desktops -run TestThreadCover` |
| P1.3 | There is no standing sandbox: `desktop.open` for any kind but `host` is refused, the Machines list has no `sandbox:<machine>` | `TestNoStandingSandbox` in `e2e/go/desktops` (replaces `TestStandingDesktop`) | e2e:go | `cd e2e/go && go test ./desktops -run TestNoStandingSandbox` |
| P1.3 | An agent's sandbox still boots at its first computer call and is gone with its run | `TestAgentDesktopBootsAtFirstCall`, unchanged | e2e:go | `cd e2e/go && go test ./desktops -run TestAgentDesktopBootsAtFirstCall` |
| P1.4 | The sidecar has no `publish` method and no `livekit` import | `tests/test_methods.py` | unit | `mise run //worker/sandbox:test` |
| P1.5 | The thread's screen shows frames with no Take Over, open big, and no "Waiting for you to hand back" | `screen.spec.ts` (the three LiveKit and take-over cases replaced by one); `ThreadScreen.test.tsx` | e2e:web, unit | `pnpm --filter e2e-web e2e screen.spec.ts` |
| P1.6 | The same on iPhone, and an agent desktop has no Control | `LiveScreenTests.testTheLiveScreenIsFramesAndOnlyWatched` (replaces the two LiveKit cases); `DesktopTests.testOpenTheRealScreenControlItAndHandBack` (replaces `testOpenTheSandboxControlItAndHandBack`) | e2e:apple | `gh workflow run apple.yml --ref main -f only=AppUITests/DesktopTests` |
| P1.7 | The stack starts with no LiveKit, and `configure` writes no `LIVEKIT_*` | `TestStackHasNoLiveKit` in `e2e/go/stack` | e2e:go | `cd e2e/go && go test ./stack -run TestStackHasNoLiveKit` |
| P1.8 | Docs links and diagrams hold | docs check | docs | `mise run docs` |
| P2.2 | A frame record written and read gives the same record; a short read is an error, never a frame | `TestFrameRecordRoundTrip`, property `TestFrameRecordsSurviveAnySplit` in `shared/media` | unit, property | `mise run //shared:test` |
| P2.4 | The helper restarts the fork when it exits and the stream continues with a keyframe | `TestHelperRestartsTheEncoder` in `worker/daemon/cmd/helper` (fake fork) | unit | `mise run //worker/daemon:test` |
| P2.4 | Input records become XTEST calls with down and up kept in order | `TestInputOrderIsKept` in the helper's `inject` package, property `TestEveryDownHasItsUp` (a hand-back releases every held key and button) | unit, property | `mise run //worker/daemon:test` |
| P2.5 | A daemon dials the media process only while watched, with its machine certificate; one from another workspace is refused | `TestMediaLinkUsesTheMachineCertificate` in `e2e/go/desktops`; `TestMediaRefusesAStrangerComputer` in `broker/pkg/media` | e2e:go, unit | `cd e2e/go && go test ./desktops -run TestMediaLink` |
| P2.6 | A viewer gets video whose first frame is a keyframe; a second viewer joins without a second encoder | `TestRemoteDesktopVideo`, `TestSecondViewerSharesTheStream` in `e2e/go/desktops` (a pion client as viewer) | e2e:go | `cd e2e/go && go test ./desktops -run TestRemoteDesktop` |
| P2.6 | Keyframe asks are at most one a second whatever the viewers do | property `TestKeyframeAsksAreLimited` in `broker/pkg/media` | property | `mise run //broker:test` |
| P2.6 | Sound arrives as Opus on its own track | `TestRemoteDesktopSound` in `e2e/go/desktops` | e2e:go | same |
| P2.6 | The media process takes input only from the named driver; a watcher's data channel input is dropped | `TestOnlyTheDriverSendsInput` in `e2e/go/desktops`; property `TestInputComesOnlyFromTheDriver` in `broker/pkg/media` | e2e:go, property | same |
| P2.6 | A late pointer move is dropped, a key is never dropped | `TestMovesAreUnreliableKeysAreNot` in `broker/pkg/media` | unit | `mise run //broker:test` |
| P2.6 | A viewer behind a NAT that blocks inbound UDP connects through TURN with the watch's credentials; another watch's credentials are refused | `TestViewerConnectsOverTURN` in `e2e/go/desktops`; `TestTURNCredentialsAreOneWatch` in `broker/pkg/media` | e2e:go, unit | same |
| P2.7 | On a domain `configure` publishes the three UDP ports and `doctor` checks them; behind a tunnel the service is off and `doctor` says so | `TestMediaPortsOnADomain`, `TestNoMediaBehindATunnel` in `e2e/go/stack` | e2e:go | `cd e2e/go && go test ./stack -run TestMedia` |
| P2.8 | The remote desktop is off until turned on with the passkey; watching and taking control need it; the hand-back after 2 minutes away holds | `TestRemoteDesktopNeedsThePasskey`, `TestDriverIsHandedBackAfterTwoMinutes` in `e2e/go/desktops` | e2e:go | `cd e2e/go && go test ./desktops -run TestRemoteDesktopNeeds` |
| P2.8 | When the last viewer leaves the session closes, the fork stops and the QUIC connection closes; turning it off stops the helper | `TestLastViewerClosesTheSession` in `e2e/go/desktops` | e2e:go | same |
| P2.8 | While on, a still arrives every 30 seconds with nobody watching, kept in memory; nothing is written to disk, blobs or Postgres | `TestStillEveryThirtySeconds` in `e2e/go/desktops` (clock moved by the test); property `TestNoScreenIsStored` in `project/remote` | e2e:go, property | same |
| P2.8 | Can't reach: no media service, an old daemon, a Mac or Windows worker before P3 and P4, no QUIC from the computer, each gives its reason | `TestRemoteDesktopCannotBeReached` in `e2e/go/desktops` (one case a reason) | e2e:go | same |
| P2.8 | A mode 4 agent's actions wait while a person drives and resume on hand-back; a person watching does not pause it | `TestDrivingPausesTheAgent` in `e2e/go/desktops`; property `TestOneDriverAtATime` in `project/desktops` | e2e:go, property | `cd e2e/go && go test ./desktops -run TestDrivingPausesTheAgent` |
| P2.8 | Let Agents Use This Screen works with the remote desktop off, and needs its own passkey step | `TestAgentsUseTheScreenWithoutTheRemoteDesktop` (replaces `TestRealScreen`) | e2e:go | same |
| P2.9 | The computer page shows the remote desktop entry, its still, opening it plays video, driving sends input, held keys and mute work | `remote-desktop.spec.ts` in `apps/pwa/e2e/tests/machines` (Chromium, fake helper) | e2e:web | `pnpm --filter e2e-web e2e remote-desktop.spec.ts` |
| P2.9 | No video in 10 seconds shows the can't-reach state with its reason | `remote-desktop.spec.ts`, the can't-reach case | e2e:web | same |
| P2.9 | The phone layout of the web app | `remote-desktop.phone.spec.ts` | e2e:web | `pnpm --filter e2e-web e2e remote-desktop.phone.spec.ts` |
| P2.10 | No person's path reaches `HostBackend`; the Screen grid has no real screen tile | `TestNoPersonInputThroughTheSidecar` in `worker/daemon/desktops`; `remote-desktop.spec.ts` | unit, e2e:web | `mise run //worker/daemon:test` |
| P2.11 | iPhone: the computer page's entry, video, take control with Face ID, hand back, mute | `RemoteDesktopTests` in `e2e/apple` (replaces `testTurnOnTheRealScreenThenLetAgentsUseIt`) | e2e:apple | `gh workflow run apple.yml --ref main -f only=AppUITests/RemoteDesktopTests` |
| P2.12 | The Tauri shell plays the remote desktop where S5 said its web view can | `desktop.test.ts` and S5's steps on the built shell | unit, by hand | `mise run //apps/pwa:test` |
| P2.13 | A daemon update replaces the daemon, the helper and the fork together, or none; a failed trial rolls all three back | `TestUpdateCarriesTheHelper` in `worker/daemon/update`; property `TestUpdateIsAllOrNothing` | unit, property | `mise run //worker/daemon:test` |
| P2.3, P2.4 | The real fork under Xvfb with x264: 1080p frames at 50 fps or more over 60 seconds, a keyframe within 100 ms of the ask, an XTEST click visible in a frame | `TestRealEncoderOnX11` in `e2e/go/onhost` | e2e:go (Linux runner with Xvfb) | `cd e2e/go && go test ./onhost -run TestRealEncoderOnX11` |
| P2.14 | Docs and diagrams hold | docs and diagrams check | docs | `mise run docs`, `mise run docs:diagrams` |
| P3.1 | The helper bundle is signed and notarised; `spctl` accepts it | `release-verify` step in `release.yml` | CI | `spctl -a -vv` in the step |
| P3.3 | macOS: video, sound, CGEvent input, the still; the grants hold after an update | S2's steps on the released build, recorded in T.40 | by hand | the steps in T.40 |
| P3.4 | First turn-on on a Mac asks for both grants and says why | `RemoteDesktopTests.testMacAsksForGrants` | e2e:apple (Mac) | `gh workflow run apple.yml --ref main -f only=AppUITests/RemoteDesktopTests` |
| P3 | A Mac worker no longer gives the platform reason; an Intel Mac or macOS before 14.2 does | `TestRemoteDesktopCannotBeReached`, the macOS cases | e2e:go | `cd e2e/go && go test ./desktops -run TestRemoteDesktopCannotBeReached` |
| P3 | Each P2 e2e:go case runs against a Mac worker | `mise run e2e:go` with `E2E_WORKER=mac` on the Apple runner ([apple-runner.md](../../engineering/apple-runner.md)) | e2e:go | `E2E_WORKER=mac mise run e2e:go` |
| P4.1 | The helper runs in the person's session with no admin rights | S3's steps on the released build, recorded in T.44 | by hand | the steps in T.44 |
| P4.3 | Windows: video, sound, `SendInput`, the still; lock screen and UAC give a still picture, not a crash | S3's steps on the released build, recorded in T.45 | by hand | the steps in T.45 |
| P4.4 | `install.ps1` installs the helper and the fork beside the daemon | `TestWindowsInstallCarriesTheHelper` in `e2e/go/fleet` (Windows runner) | e2e:go | `cd e2e/go && go test ./fleet -run TestWindowsInstallCarriesTheHelper` |
| P4 | A Windows worker no longer gives the platform reason | `TestRemoteDesktopCannotBeReached`, the Windows case | e2e:go | same as above |

## Release plan

P1 is one release; P2, P3 and P4 are one release each. Every release starts with the broker's data folder backed up.

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1.a Daemon release | No `publish`, no person's input to agent desktops, no standing sandbox | Against the old broker: watching an agent gives frames (the broker's LiveKit token is ignored); a take-over request is refused by the daemon | One worker updates; an agent's thread shows frames | Previous release files in the downloads folder |
| P1.b Broker and stack | Refuses control of agent desktops; no LiveKit tokens; `livekit` service removed by `configure` | Old daemons: frames as today's no-LiveKit path; a person's input to an agent desktop is refused at the broker. Old apps: Take Over answers `forbidden` and the app shows its error; video falls back to frames after 10 seconds as today | Health and `doctor` clean; machines reconnect; agents' screens show frames | Previous broker image; `configure` with the previous `.env` brings LiveKit back |
| P1.c Web app, then Apple apps | No Take Over, frames only | Against the old broker: no Take Over offered; frames, which the old broker also sends | Watch an agent on web and iPhone | Previous web build; previous TestFlight build |
| P2.a Sunshine fork release | Its binaries, built and checksummed in its own repository | Not used by anything yet | Checksums match | None needed |
| P2.b Broker and media service | `project/remote`, the media process, three UDP ports on a domain | Old daemons: can't reach, reason "update the computer". Old apps: no remote desktop entry, the old real screen tile is gone and they show the Screen grid without it | `doctor` checks the three ports from outside; health clean; machines reconnect | Previous broker image; `configure` removes the media service and its ports |
| P2.c Daemon release with helper and fork | The remote desktop on Linux X11 | Against the old broker (before P2.b): never asked to watch; nothing starts | One Linux worker updates all three files; turn on, watch, drive, hand back from the web | Previous release files; a failed trial rolls all three back (T.36) |
| P2.d Web app | The computer page's remote desktop | Against a broker before P2.b: the entry shows "this broker has no remote desktop" from `features.go` | T.30 to T.32's steps on the released web app | Previous web build |
| P2.e Apple apps | The same, WebRTC package linked | Same as the web | TestFlight build watches and drives a Linux worker | Previous TestFlight build |
| P2.f Watch 7 days | Sessions opened and closed, media process memory, keyframe asks a minute, viewers over TURN, stills a minute | | No session left open after its last viewer; media memory flat; no crash loop of the fork | P2.e back to P2.b in reverse |
| P3 | Daemon release with the signed macOS helper and fork, then nothing else: the broker and apps already carry it | Older Macs give the platform reason | On a Mac: grants asked once, then video, input, update keeps the grants | Previous release files |
| P4 | Daemon release and `install.ps1` with the Windows helper and fork | | On a Windows 11 worker: as P3 | Previous release files and script |
