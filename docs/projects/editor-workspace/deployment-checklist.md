# Editor workspace: deployment checklist

One production action per item, in order, on `zeus.thinkmay.net`. Authoritative for deploy state. An item starts only
when the item before it is verified, and only after a person confirms it.

- [ ] R.1 Broker and web app image with P1 to P4 started on the server. After: T.1 to T.24, T.26. Confirmed by:
      Verify: `mise run doctor` passes; the project's tabs read Threads · Files · Outputs · Schedules; Files is a list;
      opening the editor from a thread still works against the server's current daemon. Rollback: the previous image
      (nothing stored changed). Result:
- [ ] R.2 Daemons with P1 and P2 built into the downloads (`mise run downloads`) and updated on each computer that
      offers an editor. After: R.1. Confirmed by: Verify: from the Files tab the editor shows the project's trees named
      by title, with no trust banner, no Copilot and no welcome page; a push of a thread's branch is in the audit log
      with the person. Rollback: the previous daemon from the downloads. Result:
- [ ] R.3 T.27 on the server: the real run of the editor page. After: R.2. Confirmed by: Verify: T.27 ticked.
      Rollback: R.2, then R.1. Result:
- [ ] R.4 Watch one day: the audit log's `editor.open`, `editor.refused` and `git.credential*` lines, the broker log's
      editor errors. Stop if: an `editor.refused` with reason `tree` for a tree the Trees panel offered, or any
      `git.credential` for a repository that is not a thread's. After: R.3. Result:
