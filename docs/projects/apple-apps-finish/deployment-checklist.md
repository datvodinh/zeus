# Finish the Apple apps: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. No broker, daemon or migration step: the apps change alone.
A merge uploads nothing: the iPhone app goes to TestFlight when the owner says so (`mise run testflight`), after the
release that has the change.

- [ ] R.1 P1 merged to `main`. After: T.1 to T.6. Confirmed by: Verify: the `testflight.yml` run of the version
      with it passed and the build is in TestFlight. Rollback: expire the build in App Store Connect and
      revert the commit. Result:
- [ ] R.2 P2 merged. After: R.1, T.7 to T.11. Confirmed by: Verify: R.1's check; the TestFlight build on an iPad opens
      to the Mac's sidebar and a chat with its pane. Rollback: as R.1. Result:
- [ ] R.3 P3 merged. After: R.2, T.12 to T.16. Confirmed by: Verify: R.1's check; the Mac app installed with
      `apps/apple/mac-install.sh` shows General and Advanced. Rollback: as R.1; reinstall the Mac app from the commit
      before. Result:
- [ ] R.4 P4 merged. After: R.3, T.17 to T.21. Confirmed by: Verify: R.1's check; Command F on an iPad with a keyboard.
      Rollback: as R.3. Result:
- [ ] R.5 P5 merged. After: R.4, T.22 to T.26. Confirmed by: Verify: R.1's check; a connection added from the iPhone
      shows on the web. Rollback: as R.1. Result:
- [ ] R.6 P6 merged. After: R.5, T.27, T.28. Confirmed by: Verify: R.1's check; VoiceOver reads the Projects tab and a
      chat on the TestFlight build. Rollback: as R.1. Result:
- [ ] R.7 P7 merged. After: R.6, T.29, T.30. Confirmed by: Verify: the `mac-pictures` artifact holds both modes.
      Rollback: revert (test code only). Result:
- [ ] R.8 Watch TestFlight for 7 days after R.6: crashes reported for the build (normal: none), and the owner's use on
      the iPad and the Mac. Stop if: a crash on launch or in the desk layout. Result:
