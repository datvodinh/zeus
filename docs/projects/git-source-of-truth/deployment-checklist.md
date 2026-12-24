# Git as the source of truth: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. Every phase releases the broker and the daemon together
(`release.yml`); the daemon updates itself, and the iPhone app goes to TestFlight when the owner says so.

## Phase 1: one repository a project

- [ ] R1.1 The broker's GitHub App is set, with access to the repositories projects will name. After: T1.C.
      Confirmed by: Verify: `RepositoryList` answers the repositories. Rollback: none needed. Result:
- [ ] R1.2 Release with the `projects.repository` migration. After: R1.1. Confirmed by: Verify: every project with
      one repository has it set; a new project's clone exists on its computer. Rollback: the previous release; the
      column is ignored. Result:
- [ ] R1.3 Each project from before with several repositories or none is given one in the app. After: R1.2.
      Confirmed by: Verify: no project shows the banner. Rollback: none; the project runs as before until chosen.
      Result:

## Phase 2: the integration branch

- [ ] R2.1 Release. After: T2.C and every worker on the phase 1 daemon. Confirmed by: Verify: a test project's pull
      request is merged into `zeus/integration` by the coordinator. Rollback: the previous release; open pull
      requests stay open. Result:
- [ ] R2.2 Watch for 24 hours: pull requests merged by coordinators, conflicts resolved, merges refused. Stop if:
      any merge reaches a default branch without you. Result:

## Phases 3 to 6: one kind of state at a time

One block of these four items for each of phases 3, 4, 5 and 6.

- [ ] R3.1 Back up the records database of every project (the sealed backup, run now). After: the phase's checks.
      Confirmed by: Verify: a backup dated today for each project. Rollback: not applicable. Result:
- [ ] R3.2 Release. The move runs for one test project only. After: R3.1. Confirmed by: Verify: the files in
      `.zeus/` match the rows by count and content hash. Rollback: switch the project back to its rows. Result:
- [ ] R3.3 The move runs for every project whose computer has the new daemon. After: R3.2 held for 24 hours.
      Confirmed by: Verify: the same match for each; no project left half moved. Rollback: switch a project back
      to its rows; its commits stay in git. Result:
- [ ] R3.4 Watch for 48 hours: state commits pushed, commits refused by the secret scanner, unpushed counts that
      do not fall. Stop if: a secret reaches the git host, or a project's state differs from its rows. Result:

## Phase 7: results as pull requests

- [ ] R7.1 Release. After: T7.C. Confirmed by: Verify: no new file output on a moved project; finished threads show
      a pull request. Rollback: the previous release. Result:

## Phase 8: connector values in OpenBao

- [ ] R8.1 OpenBao runs beside the broker with the policy for the key-value store, and its seal key is backed up.
      After: T8.C and web-navigation phase 4 released. Confirmed by: Verify: the broker's token reads and writes a
      test path. Rollback: none needed. Result:
- [ ] R8.2 Back up Postgres. After: R8.1. Confirmed by: Verify: the dump restores into an empty database.
      Rollback: not applicable. Result:
- [ ] R8.3 Release: the values move at the first start. There is no way back but R8.2's backup. After: R8.2.
      Confirmed by: Verify: every connector opens through a lease; `credentials.value_sealed` is empty.
      Rollback: restore R8.2's backup and the previous release. Result:
- [ ] R8.4 Watch for 24 hours: leases served, leases refused, OpenBao's audit log. Stop if: a run cannot get a
      value it had before. Result:

## Phase 9: thin Postgres

- [ ] R9.1 Back up every project's records database and the broker's Postgres. After: phases 3 to 8 live for two
      weeks with no project switched back. Confirmed by: Verify: each dump restores. Rollback: not applicable.
      Result:
- [ ] R9.2 Release with the migrations that drop the emptied tables. After: R9.1. Confirmed by: Verify: every
      project opens; a standby takes a test project over with its `.zeus/`. Rollback: restore R9.1's backups and
      the previous release. Result:
