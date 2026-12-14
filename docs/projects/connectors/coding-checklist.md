# Connectors: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 2026-12-07 Spec: the owner chose stand-ins swapped at the egress proxy ("go with (a)").
- [x] G.2 2026-12-14 Waived by the owner: not drawn. The build went on `main` without it, and P7 removed the
      plain field the prototype was for.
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

- [x] P3.1 2026-12-14 Migration moving `env_var`, `secret`, `ssh_key`, `login` into connections (plain). In the
      control set (`shared/db/control/00002_one_kind.sql`; `shared/sqlc.yaml` now reads `control/` too): one value
      under the variable the name spelled, a taken name suffixed with the kind (`stripe_SECRET`), leases follow, and
      `sealed_as` holds what each value was sealed under; the vault (`move.go`, `moved`) reseals it once for that
      connection and variable only. `agents` and `lease_s` dropped in the same migration. `db.UpBrokerTo` brings a
      broker's database to a control version, for the test of a release before.
- [x] P3.2 2026-12-14 Broker and apps: one kind; agent scope, lease length and "ask each time" removed ("ask each
      time" was already gone, contract v1.67). `credential.set` refuses the old kinds ("Add it as a connection"); a
      lease is recorded for an hour. Wire v1.77: `CredentialSet`/`CredentialInfo` 8 and 9 reserved. Web: Add a
      Connection is two steps (the connection, then its computers), no Agents or Lease rows. Apple: the same in
      `AddCredentialSheet.swift`, `CredentialScreens.swift`, `CredentialWords.swift`, `ConnectionSheets.swift`
      (checked with `swift format lint` and `swiftc -parse`; the build and `e2e/apple` `ConnectionTests` and
      `testAddAConnection` wait for an `apple.yml` dispatch).

## P4: values in OpenBao

- [x] P4.1 2026-12-14 KV v2 store; the broker needs OpenBao; the move; the sealed columns dropped. `vault.KV` reads
      and writes one secret a credential under `workspaces/<workspace>/` of one mount (`-bao-kv`, `secret`):
      `connectors/<name>` and `github-token`. `lease.MoveStep` moves the sealed values (under `vault.key` or Transit)
      just before `control/00003_values_in_openbao.sql`, which drops `value_sealed` and `sealed_as` and refuses
      while one is left (`db.Step`, `db.UpBroker`). A workspace does not open without `-bao`; the policy in
      `deploy/openbao/bootstrap.sh` reaches `secret/data/workspaces/*` and deletes under `secret/metadata/`.

## P5: the env file

- [x] P5.1 2026-12-14 Daemon: the run's file, read-only to the run's user (`0400`, a Windows ACL), named in the brief; deleted on
      expiry, resolve and revoke; a connector approved during the run added. Built: `<tmp>/av-<run>.env` written
      whole (`runenv.WriteFile`), `CONNECTORS_FILE`, the brief's line, deleted when the lease runs out and when the
      run ends; revoking a connection cancels the runs that leased it (`CancelRevoked`), which deletes their file.
      Adding a connector approved during the run comes with P6.1. Windows: `0400` marks it read-only only; the ACL
      is left (gaps.md).
- [x] P5.2 2026-12-14 Daemon: every value in the file redacted from command output and the transcript before the model reads it.
      Command output: Claude Code's Bash commands, rewritten by the PreToolUse hook (`updatedInput`) to pipe through
      `daemon redact`; the transcript: every event the daemon keeps (`redactEvent`). Property test
      `runenv.TestNoValueSurvivesTheStream`.

## P6: approval once per thread

- [x] P6.1 2026-12-14 Wire and broker: a thread's first need of a connector is an Inbox question; the answer is kept for the
      thread; denied or expired, nothing is leased. The existing `secret` approval action, detail the name, pattern
      `secret|<name>` (policy: allowed after the first approval in the thread, asked otherwise, in every mode);
      `RunLease` leases only what `inbox.ConnectorApproved` allows. The daemon asks in the background at the run's
      start and, allowed, leases again into the file (`askConnectors`, `relet`); a lease taken again extends the
      run's lease (`RenewLease`). No new wire field.
- [x] P6.2 2026-12-14 Schedules name their connectors; a scheduled run is refused any other at once. A schedule's
      connections count once a person saved it naming them (`ApprovedBy` is that person); one the coordinator or a
      file named or added waits until you save it (D21).
- [x] P6.3 2026-12-14 Apps: the question in the Inbox and the chat; a schedule's connectors on its sheet; contract sections 1
      and 16. The Inbox and thread already show a `secret` approval; its words are "Use a connection" (push) and
      "Hands a connection to this thread until it resolves". The schedule's sheet lists Connections (web; Apple,
      checked with `swift format lint` and `swiftc -parse`, the build waiting for an `apple.yml` dispatch).
      Contract v1.78, sections 1, 11 and 16.

## P7: stand-ins removed

- [x] P7.1 2026-12-14 Daemon and broker: TLS interception, the run's CA, the trust variables and `Lease.connectors` stand-ins
      removed; `hosts` and `plain` removed unless D20 keeps hosts. `egress/intercept.go`, `runca.go`, `swap.go`,
      `trust.go` and `-egress-roots` are gone; every value reaches `Lease.env`, and `Lease.connectors` is name and
      hosts for the brief. Hosts stay (D20): optional, in the brief and the thread's allowlist (`ThreadEgress`).
      `plain` is removed (contract v1.79, control `00004`); the web and Apple forms lose the switch, hosts optional.

## P8: the Connections page

- [x] G.4 2026-12-14 Spec and prototype of P8 approved by the owner; D21 and D25 to D29 answered as recommended.
- [x] P8.1 2026-12-14 Wire: `ConnectionUse`, `CredentialInfo.allowed`, `credential.disallow`; the seam's `connections.allowed`,
      `connections.released`, `connections.disallow`; OpenAPI untouched (socket only); `mise run gen`.
- [x] P8.2 2026-12-14 Broker: `connection_uses` (control migration), filled from the seam, cleared on resolve, revoke and delete;
      `List` fills `allowed`; `disallow` passed to the project side; delete removes it from schedules.
- [x] P8.3 2026-12-14 Project side: reports an allowance when a `secret|<name>` approval is allowed, a release when the thread
      resolves or is revoked, and a schedule's connections when a person saves it; `disallow` marks the approval
      revoked and cancels the run.
- [x] P8.4 2026-12-14 Web: `features/connections/` (rename), routes and redirects, rows, Allowed in, Revoke, Revoke Everywhere,
      Delete Connection, empty state with its button; GitHub token out of the list and in Settings > Accounts.
- [ ] P8.5 Apple (code and unit tests done 2026-12-14; waits for a build with Xcode): the same in `Features/Credentials/` (renamed `Connections`), `CredentialGroups.swift`,
      `AccountsSettings`.
- [x] P8.6 2026-12-14 Docs: apps.md, secrets.md, the contract (section 1, a version), design system 03 and 06, overview.

## Finish

- [x] F.1 2026-12-14 Current-state pages updated: secrets, sandbox, security, workers, the contract (v1.79), apps,
      coordinator, the infrastructure index.
- [x] F.2 2026-12-14 What is left open is named, and in `gaps.md` where it is a gap: the Connectors row (Windows ACL,
      best-effort redaction, other harnesses' transcript only, D21). The "Values out of the agent's context" row is
      closed.
- [ ] F.3 Moved to `finished/`, row added (after P8).
