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
- [ ] R.7 Broker with P6. After: T6.1 to T6.5, R.6. Confirmed by:
      Verify: the log lists copies dropped for gone projects; no backup of a live project is deleted. Rollback:
      previous version. Result:
- [ ] R.8 Broker with P7. After: T7.1 to T7.3. Confirmed by:
      Verify: `broker workspace remove` refuses the first workspace and an unknown id. Rollback: previous version.
      Result:
- [ ] R.9 Broker with P8.1 (creation refused, held projects carried; first release, commit fe48b23c). After: T8.1,
      T8.2, `TestEveryHeldProjectIsCarried`, R.7. Confirmed by:
      Before: make sure `-records-on-host` is not off (`BROKER_RECORDS_ON_HOST` unset or not `0` in `.env`): with it
      off this release still makes projects in the broker. Pair at least one always-on computer that can run a
      coordinator, online.
      Between this release and the next the operator: (1) runs, for every workspace schema,
      `SELECT p.id, p.name, p.coordinator_machine FROM projects p` until it returns no row; (2) for each row left,
      reads the broker's log line `project held by the broker` for that project and acts on its `why`: "no computer
      can run its coordinator" means pair or approve one, "its computer is offline" means start that computer, "its
      computer's records are not open" means update that computer's daemon or fix its database, "it has work in
      flight" means wait for it, and a `project not carried to its computer` warning with a schema error means update
      that computer's daemon; (3) watches 24 hours that no row appears again. Only then R.10.
      Verify: the query above is empty in every workspace; New Project with every computer off reads "Pair a
      computer..." or "...is offline". Rollback: previous version. Result:
- [ ] R.10 Back up Postgres, then the broker with P8.2 to P8.4 (the split ac3e76f5 and de85ef67, the refusal
      eadf0ff4, the computers' flags a00fd7a3, the broker's own part 32fd0cb5, the drop 00732907). After: T8.3 to
      T8.9, R.9 (its query empty in every workspace). Confirmed by:
      Before: drop `-records-on-host` from the broker's command line if it was ever added (the flag is gone and an
      unknown flag stops the broker). If the broker exits naming projects, nothing was changed: go back to R.9's
      steps for those projects.
      Verify: the broker starts; `goose_db_version` 52, `goose_control_version` 1 (`machine_approvals`,
      `machine_runs`), `goose_broker_version` 1; `to_regclass('projects')` is null in every workspace schema; pair
      cards still show in the Inbox. Rollback: restore the backup and run the R.9 broker (the drop cannot be undone in
      place). Result:
- [ ] R.11 Daemon with P8.3 (three migration sets). After: R.10. Confirmed by:
      Verify: updated computers report schema 52 in `hello`, as before (`records/` is empty; `control/00001` adds two
      broker tables to their records, unused there); a standby copy from an old daemon is still taken. Rollback: previous daemon. Result:
- [ ] R.12 Watch R.10 and R.11 for 48 hours: machines reconnecting (all paired, always-on computers back within one
      minute of a broker restart), takeovers (none unexpected), `unavailable` answers with reason `no_host` (only
      for creates). Stop if: a project answers `not_found`, or a takeover happens for a connected computer. Result:
- [ ] R.13 Broker with P9 (9d0fd3af). After: T9.1 to T9.3, R.12. Confirmed by:
      Verify: an idle workspace closes after 10 minutes and opens on the next sign-in or computer. Rollback: previous
      version. Result:
