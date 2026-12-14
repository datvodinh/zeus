# Editor workspace: deployment checklist

One production action per item, in order, on `zeus.thinkmay.net`. Authoritative for deploy state. An item starts only
when the item before it is verified, and only after a person confirms it.

- [ ] R.1 Broker and web app image with P1 to P4 started on the server. After: T.1 to T.24, T.26. Confirmed by:
      Verify: `mise run doctor` passes; the project's tabs read Threads · Files · Outputs · Schedules; Files is a list;
      opening the editor from a thread still works against the server's current daemon. Rollback: the previous image
      (nothing stored changed). Result: 2026-12-14 23:38Z, the owner confirmed ("do what you can"). Only the broker and the
      web were rebuilt from 7309f1d7 and restarted. Rollback images: `app-broker:dev-before-7309f1d7` and
      `app-web:dev-before-7309f1d7`. Checked:
      - doctor reports all good; its only WARN is the old one, no OpenBao snapshot.
      - Both computers were back online in under 10 s, with no WARN or ERROR in the broker's log.
      - The served bundle has "Open in Editor" and "Outputs".
      Not checked, since it needs a signed-in person with a passkey: the tabs on screen, Files as a list, and the
      thread's editor on the current daemons (Mac 1.0.0, Windows 1.0.3).
      2026-12-14 23:58Z: the owner's check failed. The project's computer (the Mac, on 1.0.0) cannot answer
      `editor.trees`, so the page said "Looking for the agents' trees…" forever, and a thread's editor could not open.
      Fixed by fa8b675c:
      - the broker answers `old_daemon`;
      - a thread's editor opens its folder as before;
      - Files offers the project's folder.
      The broker and web now run fa8b675c. Rollback tags: `*-before-fa8b675c`. doctor reports all good, and both
      computers are back online.
- [ ] R.2 Daemons with P1 and P2 built into the downloads (`mise run downloads`) and updated on each computer that
      offers an editor. After: R.1. Confirmed by: Verify: from the Files tab the editor shows the project's trees named
      by title, with no trust banner, no Copilot and no welcome page; a push of a thread's branch is in the audit log
      with the person. Rollback: the previous daemon from the downloads. Result: not done. 2026-12-14: unsigned 1.0.4
      built from 7309f1d7 with the server's release key, in `/home/ubuntu/staging/downloads-1.0.4` on the server
      (vcs.revision 7309f1d7; checksums.txt sha256 d90c15088976…). It waits for the owner to sign it
      (`go run ./cmd/release sign -key <key> -version 1.0.4 <folder>` in `worker/daemon`). Only then does it go into
      `volumes/broker/downloads` and the computers update. The signing key is never on the server.
- [ ] R.3 T.27 on the server: the real run of the editor page. After: R.2. Confirmed by: Verify: T.27 ticked.
      Rollback: R.2, then R.1. Result:
- [ ] R.4 Watch one day: the audit log's `editor.open`, `editor.refused` and `git.credential*` lines, the broker log's
      editor errors. Stop if: an `editor.refused` with reason `tree` for a tree the Trees panel offered, or any
      `git.credential` for a repository that is not a thread's. After: R.3. Result:
