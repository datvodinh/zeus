# Workers propose, one writer commits: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## Phase 1: proposals and one writer

- [x] R1.1 Release (merge to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result: 1.5.0 published 2026-12-16 (pull request 237); the broker image, the daemons and TestFlight
      all passed in the release run.
- [ ] R1.2 The trial broker on the new version. Verify: a state commit on a trial project lands, and an edit on
      GitHub to its `.zeus/` shows a card. Rollback: the previous image. Result: the trial runs 1.7.1 since
      2026-12-17 (the owner's rule: the trial takes every release), its daemon's records at schema 55. Not verified:
      the trial broker has no GitHub App, which a commit to a project's repository and a push through the gate both
      need, and no bucket. The checks of R1.2, R2.1 and R3.1 wait for both.

## Phase 2: workers lose write keys

- [ ] R2.1 Release. Verify: a run on the trial pushes its branch through the gate. Rollback: the previous release.
      Result: released 2026-12-16 as 1.6.0 (pull request 240; cut first as 2.0.0 and cut again by pull request 241,
      as a breaking change no longer moves the first number); on the trial since 2026-12-17, the check waits for a
      GitHub App there (R1.2).

## Phase 3: bucket staging

- [ ] R3.1 Release. Verify: a run's file reaches assets only once accepted. Rollback: the previous release. Result:
      released 2026-12-16 as 1.7.0 (pull request 242), with the broker image, the daemons and TestFlight; on the trial
      since 2026-12-17, the check waits for a bucket and a GitHub App there (R1.2).
