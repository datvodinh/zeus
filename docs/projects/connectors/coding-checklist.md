# Connectors: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 2026-12-07 Spec: the owner chose stand-ins swapped at the egress proxy ("go with (a)").
- [ ] G.2 Prototype of Add Connection's hosts and plain fields: not drawn; the owner asked for the build on `main`
      before it. Owed before P3 changes the sheet further.
- [x] G.3 2026-12-07 Plan: D1 to D12 decided on the owner's go-ahead ("make code changes here and push direct to
      main"); each can be overruled.

## P1: stand-ins and the swapping proxy

- [x] P1.1 2026-12-07 Wire: `CredentialSet.hosts`, `plain`; `CredentialInfo.hosts`, `plain`; `Lease.connectors`
      (`LeasedConnector`). Generated for Go, Rust, TypeScript and Swift (Swift with protoc-gen-swift 1.39.0 built locally).
- [x] P1.2 2026-12-07 Migration `00044_connector_hosts.sql`: `credentials.hosts`, `credentials.plain`; existing
      connections plain. `SetCredentialHosts`.
- [x] P1.3 2026-12-07 Broker (`credentials/hosts.go`, `connections.go`): hosts checked and stored; a connection needs hosts unless plain; the lease puts plain values in
      `env` and bound connectors in `connectors`; `connections` tool lists hosts.
- [x] P1.4 2026-12-07 Seam (`seam/remote/lease.go`, `server.go`, `grants.Fill`; the grants property test covers
      connectors): `credentials.lease` answers a whole lease with stand-ins; `Fill` fills connectors.
- [x] P1.5 2026-12-07 Daemon (`egress/intercept.go`, `swap.go`, `runca.go`, `trust.go`, `runner/connectors.go`;
      the agent's brief says its variables hold stand-ins): stand-ins per run; the run's CA and trust files; the proxy ends TLS for bound hosts and swaps
      both ways; `-egress-roots` for extra upstream roots.
- [x] P1.6 2026-12-07 Web: Add Connection and Edit Connection ask "Where it is used" (hosts) or "Agents see the values"; the page
      shows them. Apple: the page shows them (not built with Xcode here:
      SwiftLint and Xcode are missing on this Mac; owed with web-navigation's Apple build).
- [x] P1.7 2026-12-07 Docs: `security.md`, `apps.md`, `coordinator.md`, `gaps.md`, `property-tests.md`, contract section 1
      (v1.54).

## P2: SSH keys through an agent

- [x] P2.1 2026-12-14 Daemon: a private key value goes into a per-run SSH agent; `SSH_AUTH_SOCK`. Built in a new
      package, `worker/daemon/runenv` (`sshagent.go`), so `runner/` stays at 14 files: an OpenSSH or PEM key without a
      passphrase, from the env or a connector, leaves both and is served read-only (list and sign; add, remove, lock
      and `Signers` refused) on `<tmp>/ak-<run>.sock`, mode `0600`, closed with the run; the brief names the keys.

## P3: one kind

- [ ] P3.1 Migration moving `env_var`, `secret`, `ssh_key`, `login` into connections (plain).
- [ ] P3.2 Broker and apps: one kind; agent scope, lease length and "ask each time" removed.

## P4: values in OpenBao

- [ ] P4.1 KV v2 store; the broker needs OpenBao; the move; the sealed columns dropped.

## P5: the env file

- [ ] P5.1 Daemon: the run's file, read-only to the run's user (`0400`, a Windows ACL), named in the brief; deleted on
      expiry, resolve and revoke; a connector approved during the run added.
- [ ] P5.2 Daemon: every value in the file redacted from command output and the transcript before the model reads it.

## P6: approval once per thread

- [ ] P6.1 Wire and broker: a thread's first need of a connector is an Inbox question; the answer is kept for the
      thread; denied or expired, nothing is leased.
- [ ] P6.2 Schedules name their connectors; a scheduled run is refused any other at once.
- [ ] P6.3 Apps: the question in the Inbox and the chat; a schedule's connectors on its sheet; contract sections 1
      and 16.

## P7: stand-ins removed

- [ ] P7.1 Daemon and broker: TLS interception, the run's CA, the trust variables and `Lease.connectors` stand-ins
      removed; `hosts` and `plain` removed unless D20 keeps hosts.

## Finish

- [ ] F.1 Current-state pages updated.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.
