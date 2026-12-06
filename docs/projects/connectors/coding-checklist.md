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

- [ ] P1.1 Wire: `CredentialSet.hosts`, `plain`; `CredentialInfo.hosts`, `plain`; `Lease.connectors`
      (`LeasedConnector`). `mise run gen`.
- [ ] P1.2 Migration: `credentials.hosts`, `credentials.plain`; existing connections plain. Queries.
- [ ] P1.3 Broker: hosts checked and stored; a connection needs hosts unless plain; the lease puts plain values in
      `env` and bound connectors in `connectors`; `connections` tool lists hosts.
- [ ] P1.4 Seam: `credentials.lease` answers a whole lease with stand-ins; `Fill` fills connectors.
- [ ] P1.5 Daemon: stand-ins per run; the run's CA and trust files; the proxy ends TLS for bound hosts and swaps
      both ways; `-egress-roots` for extra upstream roots.
- [ ] P1.6 Web: Add Connection and Edit Connection ask "Where it is used" (hosts) or "Agents see the values"; the page
      shows them. Apple: the page shows them.
- [ ] P1.7 Docs: `security.md`, `apps.md`, `coordinator.md`, `gaps.md`, contract section 1.

## P2: SSH keys through an agent

- [ ] P2.1 Daemon: a private key value goes into a per-run SSH agent; `SSH_AUTH_SOCK`.

## P3: one kind

- [ ] P3.1 Migration moving `env_var`, `secret`, `ssh_key`, `login` into connections (plain).
- [ ] P3.2 Broker and apps: one kind; agent scope, lease length and "ask each time" removed.

## P4: values in OpenBao

- [ ] P4.1 KV v2 store; the broker needs OpenBao; the move; the sealed columns dropped.

## Finish

- [ ] F.1 Current-state pages updated.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.
