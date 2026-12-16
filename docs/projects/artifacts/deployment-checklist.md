# Artifacts: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## Phase 1: publish and view

- [ ] R1.1 Release (merge to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result:
- [ ] R1.2 The trial broker, its web app and the server's daemon on the new version. Verify: a trial thread
      publishes a doc and a page; the Overview shows both and the page runs in the sandbox. Rollback: the previous
      programs. Result:
