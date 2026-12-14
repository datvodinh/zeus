# Connectors: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [x] R.1 Broker with P1 (migration adds `hosts` and `plain`; existing connections plain). After: T1 to T4.
      Confirmed by: Verify: every connection listed as plain; runs on old daemons still get plain values.
      Rollback: previous version (the columns are additive). Result: deployed with R.3 and P8 on 2026-12-14 13:36Z
      at f84abbc2, jumping from 9b44478c (64+ commits, project-host-resilience R.9 to R.13 included); backup taken first.
- [ ] R.2 Daemons with P1 released and signed. After: R.1. Confirmed by: Verify: a run on an updated worker shows a
      stand-in for a bound connection. Rollback: previous version (`daemon.old`). Result: open; 1.0.2 built from
      f84abbc2, waiting for the owner's signature. Until then Revoke on a thread fails on the old daemons.
      Checked 2026-12-14 17:07Z: the downloads folder still serves the signed 1.0.0 of 2026-12-10; the Mac worker runs
      1.0.0, the Windows worker 1.0.3.
- [x] R.3 Back up Postgres, then the broker with P4. After: T7. Confirmed by: Verify: every connector opens through a
      lease; the `value_sealed` and `sealed_as` columns are gone (`credential_values` stays, with variables and
      hints). Rollback: restore the backup and the previous broker. Result: deployed 2026-12-14 13:36Z at f84abbc2,
      after a full backup and rollback image tags. No sealed column is left; the one GitHub token is in OpenBao (the
      broker's policy gained `workspaces/*`). Signed in 2026-12-14: the old link lands on Connections (empty state), and the token sits under Settings, Accounts, GitHub. Allowed in and Delete need a connection to check.
