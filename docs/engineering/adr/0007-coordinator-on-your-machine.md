# 0007. The coordinator and its history run on your machine; the broker is a control plane

Status: accepted, 2026-11-30. Steps 1 and 2 are built; the pages in `docs/` describe `main`, and [gaps.md](../gaps.md)
lists what is left. [ADR 0009](0009-git-is-the-source-of-truth.md) moves a project's durable agentic state (memory,
schedules, policy) from the records database into its git repository on your git host; the conversation stays here.

## Decision
- **The broker is a control plane and a relay.** It keeps sign-in and workspaces, the machine registry (pairing, the
  CA, certificates, daemon updates), the secrets service and a relay between the apps and your machines. It runs no
  harness and stores no conversation. What it keeps about a project is a name, an avatar, which machine hosts it and
  badge counts, plus messages waiting for a machine that is off, sealed for that machine.
- **Each project has a coordinator machine**: one of your own paired machines, chosen when the project is made (filled
  in with the always-on machine) and changeable later. The daemon there, in the role `coordinator`, runs the
  coordinator's harness and holds the project's records: chat, threads, the event log, the Inbox and policy,
  placement, schedules, memory and files. The apps are a remote view of it, the way Remote Control shows a session
  that runs on a computer. There is no central coordinator server.
- **Harness subscription sign-ins are saved only on a coordinator machine.** It finds the sign-ins the CLIs already
  have there, uses them in place, and hands each of your other machines what a run needs, sealed to that machine's
  key. The broker never stores one. With several coordinator machines, one keeps the sign-in and renews it.
- **Other secrets stay in the broker's secrets service** (env sets, API keys, git tokens) and go straight to the
  machine that runs the harness, against a short grant the coordinator machine signs with its machine key. The
  coordinator machine never carries those values, and the relay never carries them at all.
- **A standby machine is optional.** It keeps an encrypted copy of the records and answers while the coordinator
  machine is away. Without one, the apps show what they last loaded and messages wait.
- **Coordinators of one owner's projects can message each other** through the relay, under the rules threads already
  follow: labeled as information, never an approval, with the same loop limits.
- **A broker can serve several workspaces.** Each workspace has its own schema in the database, its own data
  folder, and its own vault key and CA, and the broker runs it as a server of its own behind the shared listeners,
  so what one workspace keeps is out of reach of a request for another by construction and not by a filter on
  every query. Only who signs in and which workspace is theirs is kept in common. A machine belongs to one
  workspace. (First written as "every broker row carries a workspace id"; built as a schema per workspace,
  2026-12-01.)

This replaces "one owner, one broker" (`docs/product/overview.md`, Tenancy; `docs/product/security.md`, Principles) and the shared
sign-ins the broker holds (contract 17).

## Why
The broker host ran the coordinator's harness with the owner's model login, next to the vault key, and a file token
there could lease any stored login. One process also owned both every secret and every conversation, so the control
plane and the content could not have different owners, and a second person needed a whole second broker. Storing
other people's subscription sign-ins in a shared broker was never acceptable. Keeping the work and its history on
the owner's machine removes all three: the broker can be small, shared and hosted anywhere, and a breach of it
exposes no conversation and no subscription.

## Consequences
- A project is as available as its coordinator machine: off means closed, unless a standby is set. A lost disk
  with no standby and no backup loses the history.
- Every event crosses the relay, so the broker must pass traffic without storing it, and later seal it end to end.
- The project side of today's broker moves into the daemon with a local database, and existing records move to the
  machine that hosts each project.
- `services/cmd/coordinator`, the `/v1/coordinator` socket and `coordinator-token` are removed: a coordinator turn is
  a run of kind `coordinator` on the coordinator machine.
- The work lands in steps, each with its docs, contract section and end-to-end tests: (1) the coordinator harness in
  the daemon and a coordinator machine per project; (2) the broker's code split into a control side and a project
  side; (3) the relay and tokens a machine can check; (4) sign-ins on the coordinator machine and grants for other
  secrets; (5) the project side in the daemon and the move of records; (6) standby, backup and moving a project;
  (7) workspace ids, the secrets service and env sets; (8) coordinators messaging each other.
