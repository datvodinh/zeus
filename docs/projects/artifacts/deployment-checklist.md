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

## Phase 2: kinds and comments

- [ ] R2.1 Release (merge to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result:
- [ ] R2.2 The trial broker, its web app and the server's daemon on the new version; the broker reaches its library
      source (`LIB_SOURCE`, by default the npm registry's CDN). Verify: a trial thread publishes a deck and a chart,
      a comment sent to the agent comes back answered with the next version, and a page that loads a pinned library
      runs it. Rollback: the previous programs. Result:
