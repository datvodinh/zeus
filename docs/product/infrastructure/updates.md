# Updates

How the daemon on each worker updates itself, and what keeps an update safe.

## Daemon updates

Code: `worker/daemon/cmd/release`, `worker/daemon/update/`. Releases are signed offline with an Ed25519 key
(`release keygen`, keep it off the server). The daemon pins the release public key at install and never replaces it.
It accepts only a manifest signed by that key, only newer versions, checks each binary's SHA-256, swaps when no work
runs that would end with it, keeps the previous binary as `daemon.old`, and rolls back if the new one has not connected
within 45 seconds; a version that failed is never tried again on that machine, unless the daemon was stopped or the broker was
away for a few seconds of the trial or at its end, which says nothing of the version. The broker never signs: it checks the manifest against its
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

Every release does the build on GitHub (`release.yml`, the `daemon` job, at the version every part shares): the six `daemon-<os>-<arch>` binaries and
`checksums.txt` go to the Cloudflare R2 bucket under `daemon/v1.2.0/` and `daemon/latest/`
(`mise run //worker/daemon:publish`, with the `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID` and
`R2_SECRET_ACCESS_KEY` repository secrets), on the `v1.2.0` GitHub release and in a workflow artifact, built
with the public key in the repository variable `DAEMON_RELEASE_KEY`. GitHub never holds the private key, so the release waits
for one step by hand, on the computer that has the key:

```sh
RELEASE_SIGNING_KEY=release.key mise run release:sign   # the newest version, or the one named
```

It downloads that version's binaries, checks them against `checksums.txt`, signs them and puts `release.json` and
`release.json.sig` on the GitHub release (`tools/release/sign-daemons.sh`). The key is read there and sent nowhere. When the
`daemon` job of a release is run again its binaries are new ones: sign them again. The checksums come from the same release, so
they find a broken download and not a release that somebody changed as a whole ([gaps](../../engineering/gaps.md)).

### Workers follow the broker

A broker that is a release looks for the signed daemons of its own version when it starts, and every 5 minutes until they
are there (`fleet.Fetch`). It takes them from the version's GitHub release (`-release-url`, built in by `release.yml`), checks
the signature, that the version is its own, and each SHA-256, and only then keeps them, in `daemon-release/<version>/` in its data
folder. A fetch that broke off goes on with the binaries it has, and a release whose binaries are not the signed ones is
downloaded again only once it is signed again, or after an hour. The address built in has releases signed with the key built in,
so a broker with a `-release-key` of its own fetches nothing until it has a `-release-url` too. So an upgraded broker brings its workers along with nothing put in its downloads folder. It has the newer of that release
and a signed one in the downloads folder, for updates and for installs alike. A broker that is no release (`dev`), one with no release
key and one with `-release-url off` fetch nothing: their workers follow the signed release in the downloads folder.

A worker that is older than the signed release its broker has gets no new agents until it has updated itself:

- What runs on it goes on. A new thread, and a scheduled script, goes to another worker, or waits and says so
  ([placement.md](placement.md#a-worker-that-is-too-old)). A project whose coordinator is on it keeps answering.
- It is offered the release again every 5 minutes while it stays behind, so a download that failed is made up for.
- A worker of a system that the release has no daemon for is not held back.
- When a release is taken back, the workers it held back get agents again, and threads that waited for one start.
- Its page says "It needs version 1.32.0" under Finish setup, with the command that installs it by hand. That stays when
  the update failed there, which is never tried again, and on a worker that updates never reach because it was installed
  from unsigned downloads.
- A worker that is newer than the release, as after a broker went back a version, is not held back: it takes no older one.
- While the broker has no signed release for its own version no worker is held back, since there is nothing it could update
  to. `mise run doctor` says so.

### Signed macOS binaries

On GitHub the two darwin binaries are signed with the team's Developer ID Application certificate and notarized
before `checksums.txt` is written, so `release sign` covers the signed bytes (`notarize` in
`worker/daemon/.goreleaser.yaml`, quill, from Linux). The certificate (a base64 `.p12` and its password,
`APPLE_DEVELOPER_ID_P12_BASE64`, `APPLE_DEVELOPER_ID_P12_PASSWORD`) and the App Store Connect key the TestFlight
upload already uses (`ASC_KEY_P8_BASE64`, `ASC_KEY_ID`, `ASC_ISSUER_ID`) are repository secrets passed to that one
step. Without them, as on a desk, the step is skipped and the binaries carry only the Go linker's ad hoc signature;
with a certificate that does not chain to Apple the release fails rather than ship unsigned. A bare binary cannot be
stapled, so Gatekeeper checks the notarization online the first time.

Why: macOS keys a Screen Recording or Accessibility grant to the program's signature. An ad hoc signature changes
with every build, so each self-update would ask for the grant again; one Developer ID should keep it (not yet seen: no signed
release has run). Windows binaries are
not signed (`Invoke-WebRequest` leaves no mark of the web, so SmartScreen should not ask; not yet seen on a real
Windows computer), and Linux needs none beyond the signed release.

The broker notices a new signed release, fetched or put in the downloads folder, within 30 s and offers it to every connected
daemon on another version, and to each one that connects later. Each
daemon checks the signature against the key it pinned at install, takes only newer versions, verifies the binary's
SHA-256, swaps (keeping `daemon.old`), and rolls back if the new binary does not connect within 45 seconds. That is less than the minute after
which the threads of a computer that is away go on somewhere else, so they are still its own when the last version is back.
A new version that cannot open what the last one kept of its agents ends by itself and says no hello.
The [records](workers.md#records) of the projects on a computer it opens only once it has connected: that brings them up to
date, and before that the last version may need them as it knows them. The last version closes them before the swap, and has
them open again when it is back.

Agents, their desktops, coordinators and scheduled scripts work on meanwhile: they are not the daemon's children, and the
new version goes on with them ([workers.md](workers.md#agents-that-outlive-the-daemon)). A keeper runs on from the version that
started it, until its run is over. In versions before 1.30 the agents end with their daemon, so it waits with an update until
none is left; it is given no new ones meanwhile ([placement.md](placement.md#what-is-from-before-the-journals)).

Windows uses the same scheme; a real Windows worker is not yet verified. It does not remove the file of a program that still
runs: one that is in the way gets a name of its own (`daemon.exe.old.<number>`), and a later update removes it.

```mermaid
sequenceDiagram
  participant R as Release signer (offline key)
  participant G as GitHub release
  participant B as Broker
  participant D as Daemon
  R->>G: release.json and release.json.sig, beside the binaries
  B->>G: fetches the release of its own version
  B->>B: checks the signature, the version, each SHA-256
  Note over B: older workers get no new agents from here on
  B->>D: DaemonUpdate with the signed manifest
  D->>D: checks the signature against the pinned key, a newer version, each SHA-256
  D->>D: swaps, keeps daemon.old
  alt the new binary connects within 45 seconds
    D->>B: hello from the new version
  else it does not
    D->>D: rolls back to daemon.old and never tries that version again
  end
```

### Under a service manager

The swap starts the new binary as a trial, a child in a process group of its own, with `DAEMON_UPDATE_TRIAL` set to
its version; the trial writes `update-healthy` once it connects. That variable is the updater's, never a setting:
set by hand, the daemon takes itself for a trial. Without a service manager the old process exits and the trial
goes on as the daemon.

Under a service manager (`DAEMON_SERVICE` set, which the install scripts write into the service) that would leave a
daemon the manager does not know of: systemd stops the whole unit when its main process exits, and launchd starts a
second copy. So once the trial is healthy, the old process asks it to stop (killing what is left after 10 s) and
exits with code 75; the manager starts the binary at the same path, which is now the new version. The manager owns
the only daemon at every moment, for the price of one reconnect. A trial that fails rolls back the same way with a
manager or without.

```mermaid
sequenceDiagram
  participant M as Service manager
  participant O as daemon (old)
  participant N as daemon (trial)
  O->>N: start trial (DAEMON_UPDATE_TRIAL)
  N-->>O: healthy (update-healthy file)
  O->>N: stop
  O->>M: exit 75
  M->>M: start the binary at the same path (the new version)
```
