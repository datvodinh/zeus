# Operations and release: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [ ] R.1 Repository secrets set by the owner: the Developer ID Application certificate (base64 p12) and its password;
      the App Store Connect key already there is reused. After: G.3. Confirmed by: Verify: the P4 and P5 jobs read
      them on a test tag. Rollback: delete the secrets. Result:
- [ ] R.2 Broker release with P3: signed images on GHCR. After: T.10. Confirmed by: Verify: `cosign verify` for
      `broker` and `web`. Rollback: delete the tags; the stack keeps the version it runs. Result:
- [ ] R.3 The owner's server moved to the GHCR images (`BROKER_VERSION` in `.env`, `mise run configure`). After: R.2,
      T.11. Confirmed by: Verify: `mise run doctor` clean; computers reconnect. Rollback: `build.yaml` back in
      `COMPOSE_FILE` and the previous version. Result:
- [ ] R.4 Broker with P1 (new install scripts). After: T.1 to T.6. Confirmed by: Verify: a fresh pair on a Mac and a
      Linux server writes the service. Rollback: previous version. Result:
- [ ] R.5 Daemon release with P1 and P4, signed offline and placed in the downloads folder. After: R.4, T.12.
      Confirmed by: Verify: each worker reports the new version once. Rollback: the previous release in the downloads
      folder; `daemon.old` on a computer. Result:
- [ ] R.6 `--service` run on every worker paired before R.4. After: R.5. Confirmed by: Verify: each is back after a
      reboot. Rollback: remove the service by hand and start the daemon as before. Result:
- [ ] R.7 Watch R.5 and R.6 for 24 hours: computers online stay at the count before; no computer reconnects more than
      once an hour; no rollback in a daemon log. Stop if: a computer stays offline over 10 minutes. Result:
- [ ] R.8 Broker, daemon and apps with P2. After: T.7 to T.9. Confirmed by: Verify: a computer without a service
      shows the item. Rollback: previous versions (the field is additive). Result:
- [ ] R.9 The owner registers the self-hosted Linux runner (labels `self-hosted`, `Linux`, `X64`; the server needs
      Docker with compose, mise, bubblewrap, unprivileged user namespaces) and sets `RUNNER_STATUS_TOKEN` (repository
      Administration: read). After: none. Confirmed by: Verify: the next `ci.yml` run's `changes` job prints
      `self_hosted=true` and a Linux job runs on the server. Rollback: delete the secret; jobs go back to hosted
      runners. Result:
- [ ] R.10 Mac app release with P5. After: R.1, T.13. Confirmed by: Verify: the DMG on the release opens on a fresh
      Mac. Rollback: delete the asset. Result:
- [ ] R.11 Back up `<data>/backups`, then the broker with P6. After: T.14. Confirmed by: Verify: the folder is empty,
      every project's backup is listed, one is restored. Rollback: restore the folder and the previous broker. Result:
- [ ] R.12 Broker with P7 and `metrics` in `COMPOSE_PROFILES` on the owner's server. After: T.15. Confirmed by:
      Verify: Prometheus shows the broker target up. Rollback: remove the profile and the variable. Result:
- [ ] R.13 `backup` in `COMPOSE_PROFILES`, the age public key in `.env`, the private key offline. After: D5, T.17.
      Confirmed by: Verify: the first night's backup in the bucket. Rollback: remove the profile. Result:
- [ ] R.14 Watch R.11 to R.13 for 7 days: a backup each night, the newest sealed backup under the backup interval,
      no failed backup series. Stop if: a night is missed. Result:
