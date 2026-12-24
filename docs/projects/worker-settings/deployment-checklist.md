# Worker settings: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [x] R.1 The version with P1 on the server's broker and web app. After: T.1 to T.10, T.14. Confirmed by: the owner,
      2026-12-24. Verify: doctor is green and every worker is online. Rollback: the previous version. Result: `main` at
      `2ac0e59c` (1.25.0), doctor green, 2026-12-24.
- [ ] R.2 The daemons take the new version. After: R.1. Confirmed by: Verify: each worker's page shows the new version
      and the same facts as before. Rollback: the daemon's own, or the previous signed version. Result: open. The
      server hands out 1.27.0 since 2026-12-24, unsigned, so each worker runs the install command once; all three
      still run 1.14.1.
- [ ] R.3 `EDITOR_HOST` on the server, if editors are wanted there (H15). After: R.1. Confirmed by:
      Verify: the Editor row stops saying the server lacks it. Rollback: empty it again. Result:
- [ ] R.4 The version with P2. After: T.11 to T.13, R.2. Confirmed by: Verify: the editor turned on from the page
      opens on one worker. Rollback: the previous web image. Result: deployed at `dec884f0`, doctor green,
      2026-12-24; not verified, it waits for R.2 and R.3.
- [ ] R.5 The version with P3. After: T.15 to T.20, R.4. Confirmed by: Verify: a checkout added on the page is used.
      Rollback: the previous version. Result: deployed at `c79ac1ae` (1.27.0), doctor green, 2026-12-24; not
      verified, it waits for R.2.
- [ ] R.6 The Apple apps with P4. After: T.21, T.22. Confirmed by: Verify: a setting changed on the iPhone shows on
      the web. Rollback: the previous build. Result: on TestFlight since 2026-12-24; not verified on a phone, it
      waits for R.2.
- [ ] R.7 The Remote Desktop row, with the release that carries its viewer (P5). After: T.23, T.24. Confirmed by:
      Verify: turned on from the page, the screen opens. Rollback: turn it off. Result:
