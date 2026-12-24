# The durable core: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before it
is verified. The owner approved the build and the releases of stage 1 on 2026-12-23; an item that cannot be undone
waits for a word of its own.

Until 2026-12-24 the plan was one part at a time: on for one project, then for new ones, then for the others, a week
after each. The owner wants all that is left in one pull request and one release, so R.2 turns it on for every project,
and the way back is a switch for one project, one computer or all ([plan.md](plan.md#p9-moving-over)).

- [x] R.1 P1 to P4 released with the new core off. After: their tests. Verify: the release's own checks, and the trial
      broker's threads and coordinator work as before. Rollback: the release before. Result: 2026-12-24, 1.28.1; the
      trial broker runs it.
- [ ] R.2 P5 to P7 and P9's switch released: on for every project. After: T.25 to T.37, T.40, T.41, T.P9, and the runs
      on GitHub's Mac and Windows. Verify, on the trial broker: each thread that was open goes on; a daemon restarted in
      the middle of a command, a switch, a move; nothing in the logs of refused lines or failed stays. Rollback:
      `UPDATE projects SET core = 0;` in the records of the project's computer, or `AGENT_CORE=0` for one daemon, from
      each thread's next run on. To go back to the release before, set the projects back first. Result:
- [ ] R.3 The old parts deleted. After: R.2, P9.1, P9.2, and a week in which no project used them. Not undone by a
      switch: the release before is the way back. Result:
