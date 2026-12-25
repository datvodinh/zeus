# The durable core: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before it
is verified. The owner approved the build and its releases on 2026-12-23; an item that cannot be undone
waits for a word of its own.

Until 2026-12-24 the plan was one part at a time: on for one project, then for new ones, then for the others, a week
after each. The owner wants all that is left in one pull request and one release, so R.2 turns it on for every project,
and the way back is a switch for one project, one computer or all ([plan.md](plan.md#p9-moving-over)).

- [x] R.1 P1 to P4 released with the new core off. After: their tests. Verify: the release's own checks, and the trial
      broker's threads and coordinator work as before. Rollback: the release before. Result: 2026-12-24, 1.28.1; the
      trial broker runs it.
- [x] R.2 P5 to P7 and P9 released: on for every project. After: T.25 to T.37, T.40, T.41, T.57 to T.61, T.P9, and the runs
      on GitHub's Mac and Windows. Verify, on the trial broker: each thread that was open goes on; a daemon restarted in
      the middle of a command, a switch, a move; nothing in the logs of refused lines or failed stays. Rollback:
      `UPDATE projects SET core = 0;` in the records of the project's computer, or `AGENT_CORE=0` for one daemon, from
      each thread's next run on. To the release before: [as below](#back-to-an-older-release). Result: 2026-12-25,
      1.30.0. The trial broker runs it since 5:09 in the morning, with its records on the new version and nothing in the
      logs. No agent has run there since, so the restarts, crashes, switches and moves were tried with the released
      programs themselves on a stack of their own: all 118 tests of agents, coordinators, desktops and scripts passed.
- [ ] R.3 The old parts deleted. After: R.2, and the owner's word (2026-12-25), which took the place of a week of
      waiting; T.64. It goes out with the next release. Verify, on the trial broker: the records are on their new version,
      each thread that was open goes on, and nothing is in the logs. Rollback: [to 1.30.0](#back-to-1300). Open here for
      good, since the pull request that deletes them closes this folder.

## Back to 1.30.0

Tried on 2026-12-25 with the released programs, in the middle of a turn, which went on. With the daemon of the project's
computer stopped, in its records: the part of `shared/db/records/00065_old_core_goes.sql` after `-- +goose Down`, and

```sql
DELETE FROM goose_records_version WHERE version_id = 65;
```

Then the older programs are started. The journals stay as they are, on the daemons too, and every agent goes on with its own.

## Back to an older release

From 1.30.0. Tried on 2026-12-25 with the real 1.29.0, in the middle of a turn. With the daemon of the project's computer
stopped, in its records:

```sql
UPDATE projects SET core = 0;
UPDATE threads SET state = 'failed', reason = 'The app was set back to an older version', fix = '', in_turn = false
WHERE in_turn AND id IN (SELECT thread_id FROM runs WHERE core = 1 AND state IN ('queued', 'starting', 'running', 'handing_off'));
UPDATE runs SET state = 'finished', ended_at = now()
WHERE core = 1 AND state IN ('queued', 'starting', 'running', 'handing_off');
```

Then `agents.db*`, `boxes/` and `desks/` are deleted from the state folder of every daemon, which ends the agents that are
still at work there, and the older programs are started. Their journals stay in the records. The release after that is on the
new core again only when `UPDATE projects SET core = 1` is run by hand.
