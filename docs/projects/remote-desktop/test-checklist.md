# Remote desktop: test checklist

One test run per item. Authoritative for test state. Designs and commands are in [plan.md](plan.md#test-design).

## P1

- [ ] T.1 P1.1 and P2.1, lint and gen: the reservations, every platform generated. `mise run //proto:breaking`,
      `mise run gen:verify`. Result:
- [ ] T.2 P1.2, e2e:go and unit: `TestAgentDesktopRefusesControl` in `e2e/go/desktops`;
      `TestControlRefusedForAgentDesktops` in `project/desktops`. Result:
- [ ] T.3 P1.2, property: `TestNoPersonDrivesAnAgentDesktop` in `project/desktops`. Result:
- [x] T.4 P1.2, e2e:go: `TestWatchingAnAgentIsFrames`. Result: pass 2026-12-11.
- [x] T.5 P1.2, e2e:go: `TestThreadCover`, unchanged. Result: pass 2026-12-11.
- [x] T.6 P1.3, e2e:go: `TestNoStandingSandbox`. Result: pass 2026-12-11.
- [x] T.7 P1.3, e2e:go: `TestAgentDesktopBootsAtFirstCall`, unchanged. Result: pass 2026-12-11; it now also expects the `agent_desktop` refusal.
- [x] T.8 P1.4, unit: `tests/test_methods.py`, `mise run //worker/sandbox:test`. Result: pass 2026-12-11, 126 tests.
- [ ] T.9 P1.5, e2e:web and unit: `screen.spec.ts`, `ThreadScreen.test.tsx`. Result:
- [ ] T.10 P1.6, e2e:apple: `LiveScreenTests.testTheLiveScreenIsFramesAndOnlyWatched`,
      `DesktopTests.testTurnOnTheRealScreenControlItAndHandBack`,
      `gh workflow run apple.yml --ref main -f only=AppUITests/DesktopTests`. Result:
- [ ] T.11 P1.7, e2e:go: `TestStackHasNoLiveKit` in `e2e/go/stack`. Result:
- [ ] T.12 P1.8, docs: `mise run docs`; every lane's check from the plan's P1 row at the phase's last commit. Result:

## P2

- [x] T.13 P2.2, unit and property (2026-12-14, with `TestShortReadIsAnError` and `TestRefusedRecords`): `TestFrameRecordRoundTrip`, `TestFrameRecordsSurviveAnySplit` in `shared/media`.
      Result:
- [ ] T.14 P2.4, unit: `TestHelperRestartsTheEncoder`. Result:
- [ ] T.15 P2.4, unit and property: `TestInputOrderIsKept`, `TestEveryDownHasItsUp`. Result:
- [ ] T.16 P2.5, e2e:go and unit: `TestMediaLinkUsesTheMachineCertificate`, `TestMediaRefusesAStrangerComputer`.
      2026-12-14: the unit half in `worker/daemon/remote` against a fake media process, with
      `TestWatchRefusesAMediaProcessOfAnotherWorkspace`; the e2e half and the stranger refusal wait for P2.6.
      2026-12-14: `TestMediaRefusesAStrangerComputer` passes in `broker/pkg/media` (seven strangers refused, the
      right machine linked; it fails with the machine check taken out). The e2e half waits for P2.8.
      Result:
- [ ] T.17 P2.6, e2e:go: `TestRemoteDesktopVideo`, `TestSecondViewerSharesTheStream`. 2026-12-14: in process in
      `broker/pkg/media`, `TestViewerFirstGetsAKeyframeAndSound` and `TestSecondViewerSharesTheStream` pass (the
      second fails with the keyframe gate taken out); the e2e:go tests wait for P2.8. Result:
- [x] T.18 P2.6, property: `TestKeyframeAsksAreLimited`. Result: passes 2026-12-14; fails at once with the limit taken
      out.
- [ ] T.19 P2.6, e2e:go: `TestRemoteDesktopSound`. 2026-12-14: Opus on its own track checked in process
      (`TestViewerFirstGetsAKeyframeAndSound`); the e2e:go test waits for P2.8. Result:
- [ ] T.20 P2.6, e2e:go and property: `TestOnlyTheDriverSendsInput`, `TestInputComesOnlyFromTheDriver`.
      2026-12-14: the property passes, and `TestOnlyTheDriverSendsInput` passes in process with pion viewers; the
      e2e:go test waits for P2.8. Result:
- [x] T.21 P2.6, unit: `TestMovesAreUnreliableKeysAreNot`. Result: passes 2026-12-14, with the outbox's
      `TestAMoveReplacesTheMoveBeforeIt` and `TestAKeyGivesUpTheLinkRatherThanBeDropped`.
- [ ] T.22 P2.6, e2e:go and unit: `TestViewerConnectsOverTURN`, `TestTURNCredentialsAreOneWatch`. 2026-12-14:
      the unit test passes, and `TestViewerConnectsOverTURN` passes in process (relay-only, on a relayed pair); the
      e2e:go test waits for P2.8. Result:
- [ ] T.23 P2.7, e2e:go: `TestMediaPortsOnADomain`, `TestNoMediaBehindATunnel`. 2026-12-14: both, and four
      more on `configure` and `doctor`, pass in `tools/stack/media.test.mjs` with the stack's stand-ins; the
      probe's own test (`TestTheProbeReachesEveryPortAtThePublicAddress`) in `broker/pkg/media`. A real start on
      a domain is still to run. Result:
- [ ] T.24 P2.8, e2e:go: `TestRemoteDesktopNeedsThePasskey`, `TestDriverIsHandedBackAfterTwoMinutes`. Result:
- [ ] T.25 P2.8, e2e:go: `TestLastViewerClosesTheSession`. Result:
- [ ] T.26 P2.8, e2e:go and property: `TestStillEveryThirtySeconds`, `TestNoScreenIsStored`. Result:
- [ ] T.27 P2.8, e2e:go: `TestRemoteDesktopCannotBeReached`, one case a reason. Result:
- [ ] T.28 P2.8, e2e:go and property: `TestDrivingPausesTheAgent`, `TestOneDriverAtATime`. Result:
- [ ] T.29 P2.8, e2e:go: `TestAgentsUseTheScreenWithoutTheRemoteDesktop`. Result:
- [x] T.30 P2.9, e2e:web: `remote-desktop.spec.ts`, entry, still, video, input, held keys, mute. Result: pass 2026-12-24 and, on the new design, 2026-12-26, against the real broker and media process with a stand-in capture helper that sends H.264 and no sound: mute is checked on the page only.
- [x] T.31 P2.9, e2e:web: `remote-desktop.spec.ts`, can't-reach case. Result: pass 2026-12-24 and, on the new design, 2026-12-26: no media process, then offline. No picture in 10 seconds is a unit test (`view.test.ts`).
- [x] T.32 P2.9, e2e:web: `remote-desktop.phone.spec.ts`. Result: pass 2026-12-24 and, on the new design, 2026-12-26.
- [ ] T.33 P2.10, unit and e2e:web: `TestNoPersonInputThroughTheSidecar`; no real screen tile. Result:
- [ ] T.34 P2.11, e2e:apple: `RemoteDesktopTests`. Result:
- [ ] T.35 P2.12, unit and by hand: `desktop.test.ts`; S5's steps on the built Tauri shell (Windows, Linux). Result:
- [ ] T.36 P2.13, unit and property: `TestUpdateCarriesTheHelper`, `TestUpdateIsAllOrNothing`. Result:
- [ ] T.37 P2.3 and P2.4, e2e:go on a Linux runner with Xvfb: `TestRealEncoderOnX11`. Result:
- [ ] T.38 P2.14, docs: `mise run docs`, `mise run docs:diagrams`; `mise run e2e` and every lane's check at the
      phase's last commit. Result:

## P3

- [ ] T.39 P3.1, CI: the helper bundle passes `spctl -a -vv` in `release.yml`. Result:
- [ ] T.40 P3.3, by hand on the owner's Apple silicon Mac: turn on, grants, video at 60 fps, sound, drive with held
      keys, hand back, still; update the daemon and confirm no grant is asked again. Result:
- [ ] T.41 P3.4, e2e:apple on the Mac: `RemoteDesktopTests.testMacAsksForGrants`. Result:
- [ ] T.42 P3, e2e:go: `TestRemoteDesktopCannotBeReached`, the macOS cases. Result:
- [ ] T.43 P3, e2e:go against a Mac worker: `E2E_WORKER=mac mise run e2e:go`. Result:

## P4

- [ ] T.44 P4.1, by hand on a Windows 11 worker: the helper in the person's session, no admin rights. Result:
      2026-12-15, part run (cloudpc, Windows 11 Pro 26100, UAC off, main's helper at 255bc7f1 with the fork
      shmsunshine ccd5bbb7, not a released build): the helper ran in session 1 under a filtered token (Medium
      integrity, Administrators deny-only), h264 and hevc at 60 fps, first frame in under 2.8 s. Not run: a separate
      standard-user account.
- [ ] T.45 P4.3, by hand: video, sound, `SendInput`, still; lock screen and a UAC prompt give a still picture and
      recover. Result: 2026-12-15, part run (as T.44): video at 60.0 fps (h264 1.29 Mb/s, hevc 2.40 Mb/s; frame gap
      p99 under 20 ms, keyframe in 14 to 36 ms), sound (Opus packets), `SendInput` (pointer move to frame 9 to 18 ms)
      and the still every 5 s (1280x720, about 110 KB) pass. Not run, they need a person: the lock screen (S3: the
      fork gets no frames while locked; the GDI still was never tried there) and a UAC prompt (UAC is off on this PC).
- [ ] T.46 P4.4, e2e:go on the Windows runner: `TestWindowsInstallCarriesTheHelper`. Result:
- [ ] T.47 P4, e2e:go: `TestRemoteDesktopCannotBeReached`, the Windows case. Result:
