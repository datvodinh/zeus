# worker

What runs on a user's computer. Each folder is its own project.

- `daemon/`: Go module `example.com/app/worker/daemon`, the daemon (`cmd/daemon`), release signing (`cmd/release`) and
  the harness adapters (`harness/`); each part is a package at the module root, small helpers under `utils/`. Imports `shared` and `project`, never `broker`. `mise run //worker/daemon:check`;
  `mise run //worker/daemon:dist` builds the daemon for every OS with GoReleaser (`.goreleaser.yaml`) and signs it. Design rules (development.md, Go design):
  an interface only where something has several forms (the harness adapters), otherwise concrete types; `Daemon` composes
  the parts and embeds the broker `link`; no `init()` registries, factories or other patterns.
- `sandbox/`: uv project, `src/` layout. Stdio JSON-RPC that the daemon calls for sandbox actions. It never holds
  model keys or secrets. `mise run //worker/sandbox:check` (ruff, pytest).

Daemon releases: `go run ./cmd/release keygen -out release.key` once (keep the key offline; it prints the public key).
Build with `VERSION=1.2.0 RELEASE_KEY=<key> mise run //worker/daemon:dist` (or take the files from R2's `daemon/v1.2.0/` or
the `daemon-v1.2.0` GitHub release, which `release.yml` builds and `mise run //worker/daemon:publish` uploads), put the `daemon-<os>-<arch>[.exe]` files in the broker's downloads folder
and run `release sign`. Daemons pin the key at
install, take only newer signed versions when idle, and roll back if the new one has not connected within a minute.
