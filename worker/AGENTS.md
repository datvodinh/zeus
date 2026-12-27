# worker

What runs on a user's computer. Each folder is its own project.

- `daemon/`: Go module `example.com/app/worker/daemon`, the daemon (`cmd/daemon`), release signing (`cmd/release`), the remote desktop's capture
  helper (`cmd/helper`, with `capture/` and `remote/`) and the harness adapters (`harness/`); each part is a package at the module root, small helpers under `utils/`. Imports `shared` and `project`, never `broker`. `mise run //worker/daemon:check`;
  `mise run //worker/daemon:dist` builds the daemon for every OS with GoReleaser (`.goreleaser.yaml`) and signs it. Design rules (development.md, Go design):
  an interface only where something has several forms (the harness adapters), otherwise concrete types; `Daemon` composes
  the parts and embeds the broker `link`; no `init()` registries, factories or other patterns.
- `sandbox/`: uv project, `src/` layout. Stdio JSON-RPC that the daemon calls for sandbox actions. It never holds
  model keys or secrets. `mise run //worker/sandbox:check` (ruff, pytest).

Daemon releases: `RELEASE_SIGNING_KEY=<key file> mise run release:sign` signs what `release.yml` built, and brokers of that
version fetch it. By hand: `go run ./cmd/release keygen -out release.key` once (keep the key offline; it prints the public key).
Build with `VERSION=1.2.0 RELEASE_KEY=<key> mise run //worker/daemon:dist` (or take the files from R2's `daemon/v1.2.0/` or
the `v1.2.0` GitHub release, which `release.yml` builds, with the darwin binaries Developer ID signed and notarized from repository secrets, and `mise run //worker/daemon:publish` uploads), put the `daemon-<os>-<arch>[.exe]` files in the broker's downloads folder
and run `release sign`. Daemons pin the key at
install, take only newer signed versions, while their agents work on, and roll back if the new one has not connected within
a minute.

```sh
mise run //worker/daemon:check           # lint, compile, test, release:check
mise run //worker/daemon:lint            # golangci-lint with the format check (tools/lint/golangci.yml)
mise run //worker/daemon:compile         # every package, and the daemon for every OS it ships on
mise run //worker/daemon:build           # the binaries into bin/
mise run //worker/daemon:test            # unit, in-process integration and property tests: no Docker
mise run //worker/daemon:props           # the property tests (they run with test)
mise run //worker/daemon:integration     # the packages with tests that need the Postgres of e2e/compose.yaml
mise run //worker/daemon:release:check   # validate .goreleaser.yaml
mise run //worker/daemon:dist            # build (and sign) the daemon for every OS into $DIST
mise run //worker/daemon:publish         # upload $DIST to Cloudflare R2 (DRY_RUN=1 only prints)
mise run //worker/sandbox:check          # ruff, format check, pytest
mise run //worker/sandbox:test           # pytest
```
