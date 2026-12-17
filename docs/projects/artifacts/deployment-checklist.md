# Artifacts: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## The one release: phases 1, 2 and 4

- [ ] R1 Release (merge PR 239 to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result:
- [ ] R2 The trial broker, its web app and the server's daemon on the new version; the records take migrations
      00056 to 00058 as the daemon starts; the broker reaches its library source (`LIB_SOURCE`, by default the npm
      registry's CDN). Verify: the broker and the daemon answer at the new version, and the trial's web app loads.
      Rollback: the previous programs. Result:
