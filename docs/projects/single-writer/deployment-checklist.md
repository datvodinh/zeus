# Workers propose, one writer commits: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## Phase 1: proposals and one writer

- [x] R1.1 Release (merge to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result: 1.5.0 published 2026-12-16 (pull request 237); the broker image, the daemons and TestFlight
      all passed in the release run.
- [x] R1.2 The trial broker on the new version. Verify: a state commit on a trial project lands, and an edit on
      GitHub to its `.zeus/` shows a card. Rollback: the previous image. Result: the trial runs every release since
      2026-12-17 (the owner's rule), and got a GitHub App and a bucket that day for these checks. Verified
      2026-12-17 on 1.7.1 with a project on a scratch repository: the writer took the branch as it was, then committed
      the policy, a memory entry, an asset's reference and a thread's summary, each pushed by the App. An edit to the
      memory entry made on GitHub was held as one Inbox card; the owner approved it, the writer kept it and committed
      it, and the other files kept committing while it waited.

## Phase 2: workers lose write keys

- [x] R2.1 Release. Verify: a run on the trial pushes its branch through the gate. Rollback: the previous release.
      Result: released 2026-12-16 as 1.6.0 (pull request 240; cut first as 2.0.0 and cut again by pull request 241,
      as a breaking change no longer moves the first number). Verified 2026-12-17 on the trial: the check thread's
      branch reached GitHub created by the broker's App (GitHub's activity names the App), so through the gate, and
      the coordinator merged its pull request.

## Phase 3: bucket staging

- [x] R3.1 Release. Verify: a run's file reaches assets only once accepted. Rollback: the previous release. Result:
      released 2026-12-16 as 1.7.0 (pull request 242), with the broker image, the daemons and TestFlight. Verified
      2026-12-17 on the trial (SeaweedFS 4.56): the check thread's 6 MB file reached the project's assets only through
      its proposal, the broker's copy and the writer's reference commit. The computer's bucket user reads the assets
      and writes only its staging folder: a write into the assets with that policy was refused, and the mount is read
      only.
