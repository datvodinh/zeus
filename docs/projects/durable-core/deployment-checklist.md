# The durable core: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before it
is verified. The owner approved the build and the releases of stage 1 on 2026-12-23; an item that cannot be undone
waits for a word of its own.

- [ ] R.1 Each part of stage 1 released with the new core off. After: its tests. Verify: the release's own checks, and
      the trial broker's threads and coordinator work as before. Rollback: the release before. Result:
- [ ] R.2 On for one project of the trial broker. After: T.P4, T.25 to T.37. Verify: a daemon restarted in the middle
      of a command, a switch, a move, a limit; nothing in the broker's log of refused lines or failed stays for three
      days. Rollback: the project's switch. Result:
- [ ] R.3 On for new projects. After: R.2. Verify: as R.2, for a week. Rollback: the default. Result:
- [ ] R.4 The other projects move over. After: R.3, T.40. Verify: each thread that was open goes on. Rollback: the
      project's switch, at a thread's next stay. Result:
- [ ] R.5 The old parts deleted. After: R.4, and a week in which no project used them. Not undone by a switch: the
      release before is the way back. Result:
