# The checks cover everything: deployment checklist

One action on `main` per item, in order. Authoritative for deploy state. An item starts only when the item before it
is verified, and only after a person confirms it. Nothing here reaches users except R.6, the daemon release.

- [ ] R.1 P3 merged to `main`. After: T.8 to T.10. Confirmed by:
      Verify: the push run's `e2e-go` job is green. Rollback: revert the commit. Result:
- [ ] R.2 P1 merged. After: R.1, T.1 to T.4. Confirmed by:
      Verify: the push run's `proto` job is green; then `gh workflow run apple.yml --ref main -f lint=true` is green
      (T.5 on `main`). Rollback: revert the commit. Result:
- [ ] R.3 P2 merged. After: R.1, T.6, T.7. Confirmed by:
      Verify: the push run's `desktop` job is green and `summary` needs it. Rollback: revert. Result:
- [ ] R.4 P5 and P6 merged. After: R.1, T.14 to T.21. Confirmed by:
      Verify: the push run is green. Rollback: revert. Result:
- [ ] R.5 P7 merged. After: R.4, T.22, T.23. Confirmed by:
      Verify: `gh workflow run ci.yml --ref main`, watched with `gh run watch`: `formal` green (T.24). Rollback:
      revert. Result:
- [ ] R.6 P4 merged, then shipped in the next daemon release through its release-please pull request. After: R.1,
      T.11 to T.13. Confirmed by:
      Verify: on the owner's computer with the new daemon, one coordinator wake that writes text and then calls a
      tool shows the text first in the chat. Rollback: revert, release the previous daemon. Result:
- [ ] R.7 Watch the next weekly run (Sunday 20:00 UTC) after R.5: every job green, `formal` among them. Stop if: any
      job red. Result:
