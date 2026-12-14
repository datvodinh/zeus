# Connectors: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [ ] R.1 Broker with P1 (migration adds `hosts` and `plain`; existing connections plain). After: T1 to T4.
      Confirmed by: Verify: every connection listed as plain; runs on old daemons still get plain values.
      Rollback: previous version (the columns are additive). Result:
- [ ] R.2 Daemons with P1 released and signed. After: R.1. Confirmed by: Verify: a run on an updated worker shows a
      stand-in for a bound connection. Rollback: previous version (`daemon.old`). Result:
- [ ] R.3 Back up Postgres, then the broker with P4. After: T7. Confirmed by: Verify: every connector opens through a
      lease; the `value_sealed` and `sealed_as` columns are gone (`credential_values` stays, with variables and
      hints). Rollback: restore the backup and the previous broker. Result:
