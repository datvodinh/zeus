# Remote desktop: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. The order and its reasons are in
[plan.md](plan.md#release-plan).

## P1: agent desktops without LiveKit and control

- [ ] R.1 Back up the broker's data folder. After: T.12. Confirmed by:
      Verify: the copy lists the workspace folders. Rollback: none needed. Result:
- [ ] R.2 Daemon release built, signed offline with `release sign`, placed in the downloads folder. After: R.1.
      Confirmed by:
      Verify: one worker takes the update and reports its version; an agent's thread shows frames on the old broker.
      Rollback: previous release files in the downloads folder. Result:
- [ ] R.3 Broker released; `configure` run, which removes the `livekit` service. After: R.2. Confirmed by:
      Verify: health and `mise run doctor` clean; every machine reconnects; no `livekit` container; an agent's screen
      shows frames; Take Over is refused. Rollback: previous broker image and `.env` from R.1, `configure` again.
      Result:
- [ ] R.4 Web app released. After: R.3. Confirmed by:
      Verify: watch an agent; no Take Over. Rollback: previous web build. Result:
- [ ] R.5 Apple apps on TestFlight, when the owner says so (`mise run testflight`). After: R.4. Confirmed by:
      Verify: the TestFlight build watches an agent with no Control. Rollback: previous TestFlight build. Result:

## P2: the remote desktop on Linux X11

- [ ] R.6 Back up the broker's data folder. After: T.38. Confirmed by: Verify: as R.1. Rollback: none needed.
      Result:
- [ ] R.7 Sunshine fork released in its own repository. After: R.6. Confirmed by:
      Verify: the checksums match the binaries the daemon release will carry. Rollback: none needed. Result:
- [ ] R.8 Broker and media service released; `configure` publishes the three UDP ports. After: R.7. Confirmed by:
      Verify: `doctor` reaches each port from outside; health clean; machines reconnect; an old daemon's computer says
      "update the computer". Rollback: previous broker image; `configure` removes the media service and its ports.
      Result:
- [ ] R.9 Daemon release with the Linux helper and fork, signed and placed. After: R.8. Confirmed by:
      Verify: one Linux worker updates all three files; turn on, watch, drive and hand back from the web; the still
      appears within a minute. Rollback: previous release files; a failed trial rolls all three back. Result:
- [ ] R.10 Web app released. After: R.9. Confirmed by:
      Verify: T.30 to T.32's steps on the released app. Rollback: previous web build. Result:
- [ ] R.11 Apple apps on TestFlight, when the owner says so. After: R.10. Confirmed by:
      Verify: the TestFlight build watches and drives a Linux worker, with sound. Rollback: previous TestFlight
      build. Result:
- [ ] R.12 Watch R.8 to R.11 for 7 days: no session open after its last viewer; media process memory flat; keyframe
      asks at most one a second a session; the fork restarts fewer than once an hour a computer. Stop if: a session
      leaks, or a computer's fork restarts in a loop. Result:

## P3: macOS

- [ ] R.13 Daemon release with the signed and notarised macOS helper and fork. After: R.12 and T.43. Confirmed by:
      Verify: on a Mac worker, grants asked once, video, input, sound; one more update keeps the grants.
      Rollback: previous release files. Result:

## P4: Windows

- [ ] R.14 Daemon release and `install.ps1` with the Windows helper and fork. After: R.13 and T.47. Confirmed by:
      Verify: on a Windows 11 worker, as R.13; lock and unlock recover. Rollback: previous release files and script.
      Result:
- [ ] R.15 Announce the remote desktop on all three platforms (D5), or name the platform a spike dropped. After: R.14.
      Confirmed by: Verify: `gaps.md` and `apps.md` say the same. Rollback: none needed. Result:
