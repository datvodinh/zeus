# Contract leftovers: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. The order and what old apps do are in
[plan.md](plan.md#release-plan).

## P1

- [ ] R.1 Broker with migration dropping `credentials.ask_each_time` released. After: T.1 to T.5. Confirmed by:
      Verify: credentials list; an old web build sends a chat message and saves settings. Rollback: previous broker and
      the down migration. Result:
- [ ] R.2 Web app released. After: R.1. Confirmed by: Verify: the Coordinator page and a credential page have no
      switches. Rollback: previous web build. Result:
- [ ] R.3 Apple apps through Xcode Cloud to TestFlight. After: R.2 and T.6. Confirmed by: Verify: the build reaches
      TestFlight; a message sent offline goes once. Rollback: the previous TestFlight build. Result:

## P2, P3, P5

- [ ] R.4 Broker with the Network refusal (P3) released. After: T.11, T.12. Confirmed by: Verify: a bad host is
      refused from the web. Rollback: previous broker. Result:
- [ ] R.5 Web app with P2, P3, P5 released. After: R.4, T.9, T.13, T.23, T.25. Confirmed by: Verify: steps,
      Network and onboarding on the live web. Rollback: previous web build. Result:
- [ ] R.6 Apple apps with P2, P3, P5 to TestFlight. After: R.5, T.10, T.14, T.24. Confirmed by: Verify: the build
      reaches TestFlight. Rollback: the previous build. Result:

## P4

- [ ] R.7 Daemon release with `project.delete` and `copy.drop`. After: T.16, T.17. Confirmed by: Verify: every
      computer reports the new version in Machines. Rollback: `daemon.old`. Result:
- [ ] R.8 Broker with migration `deleted_projects` and `project.delete` released. After: R.7, T.15, T.18. Confirmed
      by: Verify: a test project made and deleted on the live stack; its repository is still on GitHub; its backup
      is gone. Rollback: previous broker; the table stays. Result:
- [ ] R.9 Web app with the Archived list and delete released. After: R.8, T.20. Confirmed by: Verify: archive,
      Unarchive, and delete a test project with the passkey. Rollback: previous web build. Result:
- [ ] R.10 Apple apps with the Archived list and delete to TestFlight. After: R.9, T.21. Confirmed by: Verify: the
      build reaches TestFlight; delete a test project with Face ID. Rollback: the previous build. Result:
- [ ] R.11 Watch R.8 to R.10 for 7 days: `project.delete` refusals by reason, `deleted_projects` rows, computers
      coming back that are told to delete. Stop if: a project is deleted that no one asked to delete, or a delete
      leaves rows on its computer. Result:
