# Updates

How the daemon on each worker updates itself, and what keeps an update safe.

## Daemon updates

Code: `worker/daemon/cmd/release`, `worker/daemon/update/`. Releases are signed offline with an Ed25519 key
(`release keygen`, keep it off the server). The daemon pins the release public key at install and never replaces it.
It accepts only a manifest signed by that key, only newer versions, checks each binary's SHA-256, swaps when no work
runs, keeps the previous binary as `daemon.old`, and rolls back if the new one has not connected within a minute;
a version that failed is never tried again on that machine. The broker never signs: it checks the manifest against its
own copy of the release key and each binary against the manifest, and serves and relays only a release that checks
([run-a-broker.md](run-a-broker.md#daemon-downloads)). The install scripts check the first download against the same
SHA-256s.

## Self-update

Build each daemon with the version and release key, sign the folder, and the broker offers it:

```sh
go run ./cmd/release keygen -out release.key        # once; keep it offline. Prints the public key
VERSION=1.2.0 RELEASE_KEY=<public key> mise run //worker/daemon:dist   # GoReleaser: every OS, into dist/downloads
go run ./cmd/release sign -key release.key -version 1.2.0 dist/downloads/   # writes release.json and release.json.sig
```

Merging the daemon's release PR does the build on GitHub (`release.yml`): the six `daemon-<os>-<arch>` binaries and
`checksums.txt` go to the Cloudflare R2 bucket under `daemon/v1.2.0/` and `daemon/latest/`
(`mise run //worker/daemon:publish`, with the `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID` and
`R2_SECRET_ACCESS_KEY` repository secrets), on the `daemon-v1.2.0` GitHub release and in a workflow artifact, built
with the public key in the repository variable `DAEMON_RELEASE_KEY`. GitHub never holds the private key, so to offer that release, download
its files into the broker's downloads folder and run `release sign` there.

The broker notices a new `release.json` within 30 s and offers it to every connected daemon on another version. Each
daemon checks the signature against the key it pinned at install, takes only newer versions, verifies the binary's
SHA-256, waits until no work runs, swaps (keeping `daemon.old`), and rolls back if the new binary does not connect
within a minute. Windows uses the same scheme; a real Windows worker is not yet verified.

```mermaid
sequenceDiagram
  participant R as Release signer (offline key)
  participant B as Broker downloads folder
  participant D as Daemon
  R->>B: the binaries, release.json and release.json.sig
  Note over B: notices a new release.json within 30 s
  B->>D: DaemonUpdate with the signed manifest
  D->>D: checks the signature against the pinned key, a newer version, each SHA-256
  D->>D: waits until no work runs, swaps, keeps daemon.old
  alt the new binary connects within a minute
    D->>B: hello from the new version
  else it does not
    D->>D: rolls back to daemon.old and never tries that version again
  end
```
