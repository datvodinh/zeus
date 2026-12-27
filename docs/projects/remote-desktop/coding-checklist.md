# Remote desktop: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner (D1 to D28 answered 2026-12-09). Approved 2026-12-11.
- [x] G.2 Prototype `prototype/index.html` approved by the owner: the computer page's remote desktop entry, the
      control view with held keys and mute, the can't-reach state, an agent desktop with no Control; iPhone and web,
      dark and light. Approved 2026-12-11.
- [ ] G.3 Plan and checklists approved; S1 to S6 recorded and the spec changed where they said so; every question
      answered. The owner approved the plan on 2026-12-11, before the spikes ran, and started P1 at once, because P1
      rests on no spike. P2 to P4 wait for S1 to S6 to be recorded; a result that disproves a hypothesis goes back to
      the owner before the phase it changes starts. S4's change (the patched quic-go in the first version) was put to
      the owner, who said to go on on 2026-12-11; it is in the spec.

## P0: spikes

- [ ] S.1 The fork's public GPL-3.0 repository created. Spike S1 (Linux X11 capture, XTEST) left this scope with
      Linux on 2026-12-14.
- [ ] S.2 Spike S2 (macOS signed helper, grants across updates, VideoToolbox) recorded.
- [ ] S.3 Spike S3 (Windows in the person's session, lock screen, UAC) recorded. 2026-12-14: capture, keyframes and
      `SendInput` held without cgo or SYSTEM; the lock blinds the fork; recovery after an unlock and UAC not yet run.
- [x] S.4 Spike S4 (quic-go with the workspace's certificates, loss) recorded. 2026-12-11: disproved at 1% loss with
      stock quic-go; the design changes in the plan's Spikes table go to the owner before P2.
- [x] S.5 Spike S5 (pion and TURN across the browsers and web views) recorded. 2026-12-11: holds in Chrome, Chromium,
      Firefox and WebKit, relay-only included; Safari.app, iPhone, WebView2, WebKitGTK and the network cases not yet run.
- [ ] S.6 Spike S6 (WebRTC package in the Apple apps, its size) recorded.

## P1: agent desktops without LiveKit and control

Pull request: one for the contract (P1.1 to P1.6), one for the stack (P1.7), each on `main`.

- [x] P1.1 Wire: `ScreenWatch` fields 4 and 5 reserved; `ScreenLive` marked for P2; `DesktopOpen` and `DesktopClose`
      reserved; the `forbidden` reason for agent desktops written in the proto comments; `mise run gen`; every
      platform builds. Tests: T.1. 2026-12-11: `DesktopOpen` and `DesktopClose` stay for the `host:` screen until
      P2.10 instead of being reserved; the reason is `agent_desktop`.
- [x] P1.2 Broker: `project/desktops` refuses control and input for `run:` and `sandbox:`; `live.go` and the
      `BROKER_LIVEKIT_*` settings removed from `broker/cmd/broker/main.go` and `broker/internal/server`;
      `features.go` stops announcing live video; `sandbox:<machine>` and `desktop.open` go. Tests: T.2 to T.5.
      2026-12-11: done; `desktop.open` stays for `host:` only; taking over from an agent lent the real screen asks
      for the passkey.
- [x] P1.3 Daemon: no `publish` and no person's input for agent desktops in `worker/daemon/desktops/screen.go`; the
      standing sandbox's start and Machines entry go. Tests: T.6, T.7. 2026-12-11: done; input to a non-`host`
      desktop is dropped with a warning.
- [x] P1.4 Sidecar: `live.py`, `publish` and the `livekit` dependency removed. Tests: T.8. 2026-12-11: done; the
      sidecar's backend is ephemeral only (no named, resumed sandbox).
- [x] P1.5 Web: `watchScreen` frames only; Take Over, Hand Back and "Waiting for you to hand back" removed from
      `features/thread`; `livekit-client` removed. Tests: T.9. 2026-12-11: done; the take-over route is gone too, and
      `LiveScreen` keeps its `video` and `onInput` props for P2.
- [ ] P1.6 Apple: `LiveScreens.swift` frames only; `ControlScreen` and `DesktopScreen` lose control of agent desktops;
      the LiveKit package removed from `Project.swift`. Tests: T.10. 2026-12-11: written (`LiveScreens.swift` deleted,
      the take-over route and buttons gone, Control and Open only on the real screen, LiveKit gone from
      `Project.swift`, `.package.resolved` and `apple.yml`); not built here (no Xcode), waits for the Apple CI run.
- [x] P1.7 Stack: `deploy/compose/livekit.yaml`, the `livekit` profile, `LIVEKIT_*` in `.env.example` and
      `configure.sh`, the `livekit-server` pin in `mise.toml` removed; `deploy/AGENTS.md` updated. Tests: T.11.
      2026-12-11: done; `configure` removes old `LIVEKIT_*` lines and the profile from an existing `.env`.
- [x] P1.8 Docs: `infrastructure/desktops.md`, `broker.md`, `run-a-broker.md`, `apps.md`, `interaction-contract.md`,
      `overview.md`, `development.md`, `testing.md`, `apple-runner.md`; `gaps.md` Production stack row (no LiveKit).
      Tests: T.12. 2026-12-11: done, with `users.md`, `infrastructure/README.md`, `interaction-contract.md` and the
      design system's glass and button pages; the plan's spikes S4 and S5 recorded.

## P2: the parts every platform shares

Linux X11 left this scope on 2026-12-14 (D5): P2.3, and XTEST in P2.4, wait for a later project; the rest is built
with no platform, and reaches users with P3.

Pull requests: the contract with every platform's stub (P2.1), then one per task group.

- [x] P2.1 Wire: the remote desktop object on a computer; `ScreenWatch` session id and media address; `ScreenLive`
      as offer, TURN servers and credentials, session id; the answer; the input events; `you` on a mode 4 screen;
      `mise run gen`; every platform builds with stubs. Tests: T.1 again at this commit.
      2026-12-20: done (contract v1.87). `RemoteDesktop` on `MachineScreen.remote`; `remote.watch`, `remote.answer`,
      `remote.report`, the `RemoteSwitch` event, `RemoteInput` for the data channels (`moves`, `input`; buttons by
      name, keys as HID usages, as `shared/media`'s input record), `machine.decide {remote_desktop}`. `ScreenLive`'s
      LiveKit fields are deprecated, not reserved, so `buf breaking` passes. Stubs: the broker refuses the remote
      desktop's requests `unavailable`, reason `version` (`TestNoRemoteDesktopBeforeItsSessions`), the daemon skips
      `RemoteSwitch`; every app builds unchanged, the Swift bindings did not change.
- [x] P2.2 `shared/media`: frame, control and input records with a length in front. Tests: T.13. 2026-12-14: frame
      (video and audio, the fork's 17-byte header) and control (keyframe, bitrate) records; the input record waits for
      P2.1, which fixes the input events' shape.
- [ ] P2.3 (Left with Linux, 2026-12-14.) Sunshine fork: Linux X11 capture finished from S1; release for linux-amd64 and linux-arm64 with signed
      checksums; the notice naming the source. Tests: T.37.
- [ ] P2.4 Helper `worker/daemon/cmd/helper` (2026-12-14: the core is built in `worker/daemon/capture` for macOS
      and Windows, no cgo on either: segment, wakes, the fork supervised and started again with a back-off, rings to
      frame records, control records to the fork, `-report` to check a fork by hand; run on the Windows 11 cloud PC against the production fork, elevated and at
      Medium, H.264 and HEVC at 60 fps, a killed fork back in about 3 s. Input in `capture/input`: the input record
      in `shared/media` (move, buttons, keys as HID usages, wheel, text, release all), CGEvent and `SendInput`
      through `purego` and `x/sys/windows`, what is held let go when the stream ends; the live pointer and Left Shift
      test passed on the Mac and on the Windows cloud PC elevated and at Medium. The still in `capture/still`:
      `CGDisplayCreateImage` (gone from the macOS 15 SDK's headers, still found by `dlsym` on macOS 26; ScreenCaptureKit's
      screenshot call if it goes) and GDI `BitBlt`, scaled to 1280 wide, JPEG at 70, at start and every 30 s while
      the helper runs; video only between `OpVideoStart` and `OpVideoStop`),
      Linux (left with Linux): segment and wakes, supervises the fork, frame records out,
      control and input in, XTEST, the 30-second still. Tests: T.14, T.15, T.37.
- [x] P2.5 Daemon's media link: start and stop the helper with the switch, QUIC to the media process on a watch, the
      still as a `ScreenFrame`. Tests: T.16. 2026-12-20: the glue is built (`worker/daemon/remotes.go`):
      `-remote-helper` and `-remote-sunshine` give the computer a remote desktop (`MachineScreen.remote`, `off`, codec
      h264); `RemoteSwitch` starts and stops the helper in order on the socket's reader; each still goes up as a
      `ScreenFrame` of `remote:<machine>` with `cover`, and the first one reports `ready`; `ScreenWatch` of
      `remote:<machine>` dials the session's media address and reports `unavailable`, reason `quic`, when it cannot;
      off reports `off`; a daemon with no helper answers the switch with `unavailable`, reason `helper`. Tested with
      a fake helper (`TestTheRemoteDesktopFollowsTheBroker`); end to end waits for the broker's sessions (P2.8). 2026-12-14: `worker/daemon/remote` built up to the wire: `On` and `Off`
      run the helper and hand its stills on; `Watch` dials the media process with the machine certificate (ALPN,
      stream kinds and the hello in `shared/media`), one stream each for video, sound and control, starts the video
      and passes keyframe asks and input down; a link slower than the video drops to the next keyframe and asks for
      one; `Unwatch` and a link that ends stop the video; a restarted helper gets the video back. Tested against a
      fake media process on real QUIC. Not yet: the `ScreenWatch` and remote desktop switch glue and the still as a
      `ScreenFrame` (both wait for P2.1). Stock quic-go v0.59.1 by the owner's word (2026-12-14) until Thinkmay's
      patched copy is released; `rateControlled` in `link.go` is where its switch goes. The
      helper is started with `cmd.Env` set, since Go gives a process started with another token that user's
      environment.
      2026-12-27: HEVC beside H.264 (D13): the daemon offers both, starts the helper again in the codec a watch names,
      and tells a helper to stop rather than killing it, so its encoder stops too; the broker opens the session in
      the best codec everyone watching decodes, and again when that changes; the web app has the choice in the "…"
      menu, H.264 until HEVC is picked (owner, 2026-12-27). Tests:
      `TestAWatchInAnotherCodecStartsTheHelperInIt`, `TestRemoteDesktopSwitchesItsCodec`, `view.test.ts`, `RemotePage.test.tsx`. Not run: HEVC from a real encoder through the web app.
- [ ] P2.6 Media process `broker/cmd/media`, `broker/pkg/media`: QUIC listener, sessions, fan-out, pion packetisers,
      keyframe asks, TURN, input from the driver only, the internal API. Tests: T.17 to T.22.
      2026-12-14: built, with every test in process (pion viewers, a fake computer over QUIC, a TURN client); the
      e2e:go halves wait for P2.8, which drives it. Choices made here: the broker names the codec when it opens a
      session and the offer carries only that one (the viewer's choice of D13 waits for an encoder per codec); the
      broker passes each viewer's TURN credentials with its offer call, good until the viewer leaves; a data channel
      message is one `shared/media` input record, until P2.1 says otherwise (2026-12-24: one `RemoteInput`, on
      `moves` and `input`, as the wire says); the internal API is
      `proto/openapi/media.yaml`, behind `MEDIA_API_TOKEN`. The relay lets a viewer reach only the media process's
      public address, which must reach itself on its published WebRTC port (a P2.7 check). `media.pem` and
      `media.key` beside each workspace's `ca.pem` are for the broker to write (P2.7). The CA fingerprint moved to
      `shared/common` (`CAFingerprint`), so the media process does not copy `pairing`'s.
- [ ] P2.7 Stack: `deploy/compose/media.yaml`, three UDP ports on a domain from `configure`, none behind a tunnel,
      `doctor`'s outside checks, the read-only certificates. Tests: T.23.
      2026-12-14: built. The media process is `broker media` in the broker's image (`cmd/media` stays for a
      binary of its own); `deploy/compose/media.yaml` is the `media` profile, which `configure` turns on with
      `REMOTE_DESKTOP=on` for a domain, `MEDIA_PUBLIC_IP` from the name's address and a `MEDIA_API_TOKEN`; off for
      this computer only and a tunnel. The broker writes `media.pem` and `media.key` beside each workspace's
      `ca.pem` at start and checks them hourly (`pairing.CA.MediaCert`). `doctor` runs `broker media probe`: a QUIC
      handshake, a TURN allocation and a relayed peer connection at the public address, from this computer (a
      probe from outside needs a host outside). The TURN relay's own address is loopback, so the media process
      reaches it without leaving the host; the relay forwards to the public WebRTC port, which Docker loops back.
      T.23 is in `tools/stack/media.test.mjs`, where `configure` and `doctor` are tested, not `e2e/go/stack`.
      2026-12-20: a broker whose address moved kept the old `MEDIA_PUBLIC_IP`, and every port failed. The media
      process now looks `MEDIA_PUBLIC_HOST` (`BROKER_HOST` by default) up each minute and swaps its WebRTC stacks
      and the relay's peer on a move (`pkg/media/address.go`); `MEDIA_PUBLIC_IP` is only a fixed override.
- [ ] P2.8 Broker `project/remote`: sessions, offer and answer, TURN credentials, driver, the still in memory, the
      can't-reach reasons; the one-driver lock with mode 4 in `project/desktops`; Let Agents Use This Screen on its
      own. Tests: T.24 to T.29.
      2026-12-20: the first half built, in `broker/pkg/remotedesktop` rather than `project/remote`, since it is the
      control side's (your computers) and the media process is the broker's: the switch in the machine's facts
      (passkey to turn on, `unavailable` reason `helper` without one), `RemoteSwitch` to the daemon now or when it
      comes back, `remote.report` and the newest still in memory only, `MachineScreen.remote` (`off`, `allow`,
      `ready`, `unavailable` with `away` or `quic`), the still to apps on `screen.watch remote:<machine>`. Tests:
      `TestRemoteDesktopSwitchAndStill`, `TestNoRemoteDesktopWithoutItsHelper` (e2e, with a stand-in capture helper
      in `e2e/go/fakes/capture`) and the row's table. Then the video sessions: one media session a computer,
      opened with its first viewer and closed with its last, the switch going off or the computer going away; a
      TURN username and password a watch; the codec the app's first the encoder gives; the driver
      (`screen.control remote:<machine>`); `-media-api`, `-media-token`, `-media-host` and the two ports, from the
      stack's `.env` (`TestRemoteDesktopVideoSession`, against the real media process). Not yet: the hand back
      when the driving app goes quiet, the one-driver lock with mode 4, Let Agents Use This Screen.
- [x] P2.9 Web: peer connection in `@app/client`; the remote desktop entry on the computer page and the control view
      per the prototype; held keys, mute, the can't-reach state. Tests: T.30 to T.32. Its switch stands in the Settings
      group of the machine's Details and ships in the same release ([worker-settings](../worker-settings/plan.md), P5).
      2026-12-24: built. `packages/client/src/remote` has the peer connection and the input,
      `features/desktops/remote` the pages, `RemoteRow` the switch. Found on the way and fixed: the media process
      read raw records on `keys` where the wire says `RemoteInput` on `input`; taking control asked for no passkey;
      any app could hand back for the driver. A click's place is sent again in order before it, since a move can be
      lost. The web app hands back after 2 minutes hidden; the broker's own hand back is still P2.8's.
      2026-12-26: built again on the new design of 1.30.0, as one page for desk and phone with the live screen's
      trackpad and key bar; the app's own shortcuts no longer answer to keys meant for the machine.
- [ ] P2.10 The person's path to `HostBackend` and the real screen tile removed on macOS and Windows; Linux keeps them
      until it has the remote desktop; mode 4 stays. Tests: T.33.
- [ ] P2.11 Apple: the WebRTC package; the remote desktop on iPhone, iPad and Mac; held keys, mute. Tests: T.34.
- [ ] P2.12 Tauri shell: the remote desktop where S5 says the web view can. Tests: T.35.
- [ ] P2.13 Release: `helper-linux-<arch>` and `sunshine-linux-<arch>` in GoReleaser's output and the signed
      manifest; the update replaces all three or none. Tests: T.36.
- [ ] P2.14 Docs: the P1 pages again, `updates.md`; `gaps.md` Real screens row (Linux X11 built; macOS and Windows by
      phase). Tests: T.38.

## P3: macOS

- [ ] P3.1 Helper app bundle, signed and notarised with the Developer ID in `release.yml` (keys from the environment
      only). Tests: T.39.
- [ ] P3.2 The fork's macOS build in its repository.
- [ ] P3.3 CGEvent input and the still on macOS. Tests: T.40.
- [ ] P3.4 Release and update carry the bundle; first turn-on asks for both grants and says why. Tests: T.41 to
      T.43.
- [ ] P3.5 Docs and the macOS part of the `gaps.md` row.

## P4: Windows

- [ ] P4.1 Helper in the person's session (per S3). Tests: T.44.
- [ ] P4.2 The fork's Windows build in its repository.
- [ ] P4.3 `SendInput` and the still on Windows. Tests: T.45.
- [ ] P4.4 Release and `install.ps1` carry the helper and the fork. Tests: T.46, T.47.
- [ ] P4.5 Docs; the Windows row of `gaps.md`.

## Finish

- [ ] F.1 Current-state pages updated: `docs/product/infrastructure/desktops.md`, `broker.md`, `run-a-broker.md`,
      `updates.md`, `docs/product/apps.md`, `interaction-contract.md`, `overview.md`, and the broker-to-media API in
      `docs/engineering/`.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap (Wayland, Intel Macs, lock screen and UAC,
      several displays, tunnel-only computers).
- [ ] F.3 Moved to `finished/`, row added.
