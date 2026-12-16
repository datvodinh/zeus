# Workers propose, one writer commits: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## Phase 1: proposals and one writer

- [x] R1.1 Release (merge to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result: 1.5.0 published 2026-12-16 (pull request 237); the broker image, the daemons and TestFlight
      all passed in the release run.
- [ ] R1.2 The trial broker on the new version. Verify: a state commit on a trial project lands, and an edit on
      GitHub to its `.zeus/` shows a card. Rollback: the previous image. Result:

## Phase 2: workers lose write keys

- [ ] R2.1 Release. Verify: a run on the trial pushes its branch through the gate. Rollback: the previous release.
      Result: released 2026-12-16 as 1.6.0 (pull request 240; cut first as 2.0.0 and cut again by pull request 241,
      as a breaking change no longer moves the first number); the trial check waits for R1.2.

## Phase 3: bucket staging

- [ ] R3.1 Release. Verify: a run's file reaches assets only once accepted. Rollback: the previous release. Result:
      released 2026-12-16 as 1.7.0 (pull request 242), with the broker image, the daemons and TestFlight; the trial
      check waits for R1.2.
