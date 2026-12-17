# Artifacts: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the one before
it is verified, and only after a person confirms it. A merge to `main` releases the broker and the daemon
(`release.yml`); the daemon updates itself.

## The one release: phases 1, 2 and 4

- [x] R1 Release (merge PR 239 to `main`). Verify: the release workflow publishes the version. Rollback: the previous
      release. Result: PR 239 merged as `da084513` and released as 1.12.0 (`699da2c6`, tag `v1.12.0`), 2026-12-18.
- [ ] R2 The trial broker, its web app and the server's daemon on the new version; the records take migrations
      00056 to 00058 as the daemon starts; the broker reaches its library source (`LIB_SOURCE`, by default the npm
      registry's CDN). Verify: the broker and the daemon answer at the new version, and the trial's web app loads.
      Rollback: the previous programs. Result: on 1.12.0 since 2026-12-18 03:22 UTC+7; the daemon came up on records
      schema 58; through the public address `/lib/bridge.js` and a pinned library answer, one not pinned and a bad
      `/c/` token are refused, and the web app loads the new bundle.
