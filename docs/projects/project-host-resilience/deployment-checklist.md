# Project host resilience: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. The release plan is in [plan.md](plan.md#release-plan).

- [ ] R.1 Daemon with P1 released and signed. After: T1.1 to T1.7. Confirmed by:
      Verify: updated computers report the new version on Machines; no `schema` refusal in the broker's log.
      Rollback: previous daemon (`daemon.old`). Result:
- [ ] R.2 Broker with P1. After: R.1. Confirmed by:
      Verify: within one pass, every standby's copy is in its project's schema (`copy.list`). Rollback: previous
      version. Result:
- [ ] R.3 Broker with P2 (migration `broker_clock`, `shared_kept`, `shared_marks`). After: T2.1 to T2.8, R.2.
      Confirmed by: Verify: restart the broker with one computer off; its Inbox cards stay shown. Rollback: previous
      version (the tables are additive). Result:
- [ ] R.4 Daemon and broker with P3. After: T3.1 to T3.8, R.3. Confirmed by:
      Verify: updated computers' records have `held_inputs` and `project_outbox`; a peer message to an away project
      says it is held. Rollback: previous versions (additive). Result:
- [ ] R.5 Broker, daemon, web and Apple apps with P4. After: T4.1 to T4.6, R.4, G.2. Confirmed by:
      Verify: a move shows "Moving to" on the web and the Mac. Rollback: previous versions; old apps ignore `moving`.
      Result:
- [ ] R.6 Daemon, then broker, with P5. After: T5.1 to T5.6, R.5. Confirmed by:
      Verify: the broker sends `late.*` only to the new daemons; one takeover with late work makes one thread.
      Rollback: previous broker (no report sent, aside files kept). Result:
- [ ] R.7 Broker with P6. After: T6.1 to T6.5, R.6, D5 answered. Confirmed by:
      Verify: the log lists copies dropped for gone projects; no backup of a live project is deleted. Rollback:
      previous version. Result:
- [ ] R.8 Broker with P7. After: T7.1 to T7.3. Confirmed by:
      Verify: `broker workspace remove` refuses the first workspace and an unknown id. Rollback: previous version.
      Result:
- [ ] R.9 Broker with P8.1 and P8.2 (creation refused, held projects carried). After: T8.1 to T8.3, R.7. Confirmed by:
      Verify: the broker's `projects` table is empty for every workspace; watch for 24 hours that no project is
      created in the broker. Rollback: previous version. Result:
- [ ] R.10 Back up Postgres, then the broker with P8.3 and P8.4 (migrations split, project tables dropped, flag
      removed). After: T8.4 to T8.9, R.9. Confirmed by:
      Verify: the broker starts; no project table in its schema; every project answers through its computer.
      Rollback: restore the backup and the R.9 broker. Result:
- [ ] R.11 Daemon with P8.3 (two migration sets). After: R.10. Confirmed by:
      Verify: updated computers report the records set's version; a standby copy from an old daemon is taken
      forward. Rollback: previous daemon. Result:
- [ ] R.12 Watch R.10 and R.11 for 48 hours: machines reconnecting (all paired, always-on computers back within one
      minute of a broker restart), takeovers (none unexpected), `unavailable` answers with reason `no_host` (only
      for creates). Stop if: a project answers `not_found`, or a takeover happens for a connected computer. Result:
- [ ] R.13 Broker with P9. After: T9.1 to T9.3, R.12. Confirmed by:
      Verify: an idle workspace closes after 10 minutes and opens on the next sign-in or computer. Rollback: previous
      version. Result:
