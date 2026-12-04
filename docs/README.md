# Documentation

Zeus (code name; see `product.json`) runs coding and computer-use agents on every computer you pair, and lets you
drive all of them from one chat per project. These pages describe the system **as built** on `main`. Where the
design (`contract/interaction-contract.md`, the architecture page) says more than the code does, the page says so and
[`gaps.md`](gaps.md) lists it.

New here? Read the [overview](overview.md), then [architecture](architecture.md) and [security](security.md). To try
it, go to [run-a-broker.md](run-a-broker.md). To change it, read [development.md](development.md) and the page for
the part you are changing.

## How the system works

| Page | What it covers |
| --- | --- |
| [overview.md](overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [architecture.md](architecture.md) | Components, workspaces, how a message becomes work, the relay, a project on its computer (records, standby, backup), the wire protocol, streams, delivery and storage |
| [security.md](security.md) | Trust boundaries, sign-in and step-up, machine identity, the vault and leases, approvals and policy, sandboxing, threat model |
| [coordinator.md](coordinator.md) | The coordinator: the machine it runs on, wakes, context pack, hosts and failover, its tools, coordinators messaging each other, project memory |
| [threads.md](threads.md) | Thread and run lifecycle, questions, message actions, pull requests and changes, steps, placement, moves and checkpoints, sessions talking to each other, schedules |
| [machines.md](machines.md) | Machine roles, pairing, the daemon on each machine, capability nodes, self-update |
| [agents.md](agents.md) | The harness adapters (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), shared sign-ins and limits, model lists, computer use and its desktops, scripts |
| [apps.md](apps.md) | Clients: the landing page, the shared Rust core, web app, desktop shell, iPhone/iPad/Mac apps, project files, live screens, push and widgets, the design system and its dark and light modes |

## Running it

| Page | What it covers |
| --- | --- |
| [run-a-broker.md](run-a-broker.md) | Deployment and operations: build, flags, environment, first owner and more workspaces, TLS, data folder, backups, upgrades |
| [machines.md](machines.md#pairing-and-installing) | Pairing a computer and installing the daemon on it |
| [security.md](security.md#threat-model) | What is and is not protected today. Read it before you pair a computer you care about |

## Working in the repo

| Page | What it covers |
| --- | --- |
| [development.md](development.md) | Tools, codegen, naming, tests, lint and format, docs, releases, pull requests |
| [structure.md](structure.md) | Where code goes in every language, the size limits, where media may live, and the check that enforces them |
| [ci.md](ci.md) | What runs on GitHub (only release and deploy) and which tests to run before you push |
| [apple-runner.md](apple-runner.md) | The self-hosted Mac runner for the Apple workflows |
| [public-release.md](public-release.md) | The public repository: what is published, how the snapshot is made, what stays private |

Other docs live next to their code: `apps/apple/README.md` (Apple app structure and look), `e2e/README.md` (how the
end-to-end tests work), the root `CLAUDE.md` (repo map and hard rules) and each top folder's `CLAUDE.md` (its
commands).

## How we know it works

| Page | What it covers |
| --- | --- |
| [gaps.md](gaps.md) | Every known difference between the design and the code, in one list |
| [property-tests.md](property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule, and the fixes that have none yet |
| [performance.md](performance.md) | How fast the paths people wait on are, the speed tests (`mise run perf`), and the numbers before and after each change |
| [formal/](formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC: the rules they prove and how to run them |

## Decisions and records

| Page | Decision |
| --- | --- |
| [adr/0001](adr/0001-monorepo-tooling.md) | Native build tools under mise |
| [adr/0002](adr/0002-protobuf-contract.md) | Protobuf with Buf is the only hand-written wire schema |
| [adr/0003](adr/0003-neutral-names.md) | The product name lives only in `product.json` |
| [adr/0004](adr/0004-shared-client-core.md) | One Rust client core for every app |
| [adr/0005](adr/0005-generated-code-and-boundaries.md) | Generated source is committed; boundaries are enforced by tools |
| [adr/0006](adr/0006-structure-rules.md) | Code is grouped by feature and a check keeps it that way |
| [adr/0007](adr/0007-coordinator-on-your-machine.md) | The coordinator and its history run on your machine; the broker is a control plane |
| [spikes/week0.md](spikes/week0.md) | What each harness CLI actually emits, recorded before the adapters were written |

## Keeping these pages true

Docs are part of every change. A pull request that changes behavior updates the page that describes it, and a pull
request that closes a gap removes it from `gaps.md`. File and identifier names in these pages are real: search for
them before you trust a page that has drifted.

`mise run docs` checks every page: links, headings and text GitHub would drop. `mise run docs:diagrams` also
parses every Mermaid block. See
[development.md](development.md#docs).
