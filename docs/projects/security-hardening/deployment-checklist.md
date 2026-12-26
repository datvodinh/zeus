# Security hardening: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. The order and its reasons are in
[plan.md](plan.md#release-plan).

- [ ] R.1 Back up the broker's data folder and OpenBao's volume. After: T.25. Confirmed by:
      Verify: the backups open (the OpenBao snapshot inspects clean, the file copy lists `ca.key`, `vault.key`,
      `blob.key`). Rollback: none needed. Result:
- [ ] R.2 Web app released (step-up helper, pair card, editor). After: R.1. Confirmed by:
      Verify: on the old broker, approving a pair card asks for the passkey once and works. Rollback: previous web
      build. Result: 2026-12-14: the server serves the web app from `main` (`22e9db79`); a computer was approved
      with step-up at 12:49Z (`auth.step_up`, `machine.approve` in `audit`). R.1 for this project not recorded.
- [ ] R.3 Apple apps on TestFlight, when the owner says so (`mise run testflight`). After: R.2. Confirmed by:
      Verify: the TestFlight build approves a computer on the old broker. Rollback: previous TestFlight build. Result:
- [ ] R.4 Daemon release built, signed offline with `release sign` (darwin daemons signed with the Developer ID per
      S1), placed in the downloads folder. After: R.3. Confirmed by:
      Verify: `release.json` checks against the release key; one worker takes the update and reports its version;
      on a Mac and a Windows worker the key file is gone after the trial and the daemon reconnects.
      Rollback: put the previous release files back; a daemon that failed its trial is back on `daemon.old`. Result: open 2026-12-14: the downloads folder still serves the signed 1.0.0 of 2026-12-10; the
      Mac worker runs 1.0.0, the Windows worker 1.0.3.
- [ ] R.5 Broker released (release check, scripts, step-up, audit, keys into OpenBao, short-list rule). After: R.4.
      Confirmed by:
      Verify: health and `mise run doctor` clean; every machine reconnects; with `-bao`, no `ca.key`, `vault.key` or
      `blob.key` in the data folder and project files open; a sign-in writes `auth.sign_in`; the pairing command
      installs a daemon on a new computer and the card's fingerprint matches.
      Rollback: previous broker with `-bao` set and `blob.key` restored from R.1; without `-bao`, the data folder from
      R.1. Result: 2026-12-14, not ticked: the broker runs this code with OpenBao (`BROKER_BAO_ADDR`) at `22e9db79`;
      the data folder holds no `ca.key` or `vault.key`, and `blob.key` only sealed; both machines reconnected. Not
      seen: an `auth.sign_in` row (none in `audit`), doctor, a new computer paired by the command. R.4 came first in
      the order and is not done.
- [ ] R.6 Watch R.5 for 24 hours: machines online within 5 minutes of the restart; no daemon stopped on a keystore
      error; pairing works from the web and the iPhone; `editor.refused` rows only with reason `passkey`; computer
      questions appear for send, buy and delete. Stop if: a machine stays offline, or an owner cannot approve a
      computer. Result:
- [ ] R.7 Desktop shell released with the CSP. After: R.6 and S3. Confirmed by:
      Verify: S3's checks on the released build. Rollback: previous desktop build. Result:
