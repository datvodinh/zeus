# Documentation

Zeus (code name; see `product.json`) runs coding and computer-use agents on every computer you pair, and lets you
drive all of them from one chat per project. The pages under `product/` and `engineering/` describe the system
**as built** on `main`. Where the design (`contract/interaction-contract.md`, the architecture page) says more than
the code does, the page says so and [`gaps.md`](engineering/gaps.md) lists it.

New here? Read the [overview](product/overview.md), then [architecture](product/architecture.md) and
[security](product/security.md). To try it, go to [run-a-broker.md](product/run-a-broker.md). To change it, read
[development.md](engineering/development.md) and the page for the part you are changing.

## Directory map

```
docs/
  product/        What the system is and how it works: objects, architecture, security, apps, running a broker
  engineering/    Working in the repo: tools, structure, CI, gaps, speed, checked models, decisions (adr/)
  projects/       Work in flight: each project folder is its own scratch space
    stale/        Projects that stopped moving before they finished: revived or finished from here
    finished/     The record of shipped work: frozen once a project lands here
  audits/         Point-in-time reports: never edited; a correction is a new dated audit
  research/       Point-in-time answers to one question each, with nothing built
  releases/       Point-in-time record of what each release carries
  readme/         Pictures for the root README, the only media in docs/ (engineering/structure.md, Media)
```

## What each folder is for

Every folder answers one question, and that question decides who may change a file in it and when.

| Folder | What it is | Rule |
| --- | --- | --- |
| `product/`, `engineering/` | **The system as it is now** | Always current. A change that makes one of these pages wrong updates it in the same pull request. If the code and a page disagree, one of them is a bug |
| `audits/` | **The system as it was on one date** | Point in time. Never edited after it lands, not for a typo, not for a moved link. A correction is a new dated audit that names the one it corrects |
| `research/<name>/` | **An answer to one question, as of its date** | Research that builds nothing. Its README states the question, the date, the short answer and what was decided from it. A delivered report is not rewritten: a follow-up is a new dated report beside it |
| `releases/<date>/` | **What one release carried** | Point in time, like an audit. Its plan is ticked while the release runs; after that the folder is not rewritten |
| `projects/<name>/` | **A playground for work in flight** | People and agents draft, measure and plan here freely, inside the project's own folder. Nothing outside the folder depends on it as a description of the running system: what ships is written into `product/` or `engineering/` |
| `projects/stale/<name>/` | **Work that stopped before it finished** | No real commit for 14 days or more, neither shipped nor driven. Not frozen: it is revived by moving it back to `projects/<name>/`, or finished through stage 6 of the [framework](projects/framework.md) |
| `projects/finished/<name>/` | **The record of what was done** | Frozen. Moving a project in is its last edit. After that nobody touches it, its links included: a dead link there is history, not a defect. Only the `finished/README.md` index gains a row |

Two consequences. A project is not finished until what it built is described in `product/` or `engineering/`,
because `finished/` is never read as the description of the system. And those pages never link into a project's
drafts for a fact they should carry themselves.

The pre-commit hook refuses a change to an existing audit or to a finished project (`tools/docs/frozen.mjs`, see
[development.md](engineering/development.md#docs)).

## How the system works

| Page | What it covers |
| --- | --- |
| [overview.md](product/overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [architecture.md](product/architecture.md) | Components, workspaces, how a message becomes work, the relay, a project on its computer (records, standby, backup), the wire protocol, streams, delivery and storage |
| [security.md](product/security.md) | Trust boundaries, sign-in and step-up, machine identity, the vault and leases, approvals and policy, sandboxing, threat model |
| [coordinator.md](product/coordinator.md) | The coordinator: the machine it runs on, wakes, context pack, hosts and failover, its tools, coordinators messaging each other, project memory |
| [threads.md](product/threads.md) | Thread and run lifecycle, questions, message actions, pull requests and changes, steps, placement, moves and checkpoints, sessions talking to each other, schedules |
| [machines.md](product/machines.md) | Machine roles, pairing, the daemon on each machine, capability nodes, self-update |
| [agents.md](product/agents.md) | The harness adapters (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), sign-ins on each worker and limits, model lists, computer use and its desktops, scripts |
| [apps.md](product/apps.md) | Clients: the landing page, the shared Rust core, web app, desktop shell, iPhone/iPad/Mac apps, project files, live screens, push and widgets |
| [design/](product/design/README.md) | The design system every screen follows: principles, colors and type, layout, components, interaction and states, the checklist; the mascot |

## Running it

| Page | What it covers |
| --- | --- |
| [run-a-broker.md](product/run-a-broker.md) | Deployment and operations: build, flags, environment, first owner and more workspaces, TLS, data folder, backups, upgrades |
| [machines.md](product/machines.md#pairing-and-installing) | Pairing a computer and installing the daemon on it |
| [security.md](product/security.md#threat-model) | What is and is not protected today. Read it before you pair a computer you care about |

## Working in the repo

| Page | What it covers |
| --- | --- |
| [development.md](engineering/development.md) | Tools, codegen, naming, tests, lint and format, docs, releases, pull requests |
| [openapi.md](engineering/openapi.md) | The OpenAPI specs of the broker's plain HTTP and the check every e2e test runs |
| [structure.md](engineering/structure.md) | Where code goes in every language, the size limits, where media may live, and the check that enforces them |
| [ci.md](engineering/ci.md) | What runs on GitHub (only release and deploy) and which tests to run before you push |
| [apple-runner.md](engineering/apple-runner.md) | The self-hosted Mac runner for the Apple workflows |
| [public-release.md](engineering/public-release.md) | The public repository: what is published, how the snapshot is made, what stays private |

Other docs live next to their code: `apps/apple/README.md` (Apple app structure and look), `e2e/README.md` (how the
end-to-end tests work), the root `CLAUDE.md` (repo map and hard rules) and each top folder's `CLAUDE.md` (its
commands).

## How we know it works

| Page | What it covers |
| --- | --- |
| [gaps.md](engineering/gaps.md) | Every known difference between the design and the code, in one list |
| [property-tests.md](engineering/property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule, and the fixes that have none yet |
| [performance.md](engineering/performance.md) | How fast the paths people wait on are, the speed tests (`mise run perf`), and the numbers before and after each change |
| [formal/](engineering/formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC: the rules they prove and how to run them |

## Decisions and records

| Page | Decision |
| --- | --- |
| [adr/0001](engineering/adr/0001-monorepo-tooling.md) | Native build tools under mise |
| [adr/0002](engineering/adr/0002-protobuf-contract.md) | Protobuf with Buf is the only hand-written wire schema |
| [adr/0003](engineering/adr/0003-neutral-names.md) | The product name lives only in `product.json` |
| [adr/0004](engineering/adr/0004-shared-client-core.md) | One Rust client core for every app |
| [adr/0005](engineering/adr/0005-generated-code-and-boundaries.md) | Generated source is committed; boundaries are enforced by tools |
| [adr/0006](engineering/adr/0006-structure-rules.md) | Code is grouped by feature and a check keeps it that way |
| [adr/0007](engineering/adr/0007-coordinator-on-your-machine.md) | The coordinator and its history run on your machine; the broker is a control plane |
| [adr/0008](engineering/adr/0008-openapi-for-plain-http.md) | OpenAPI specifies the broker's plain HTTP, checked by every e2e test |
| [adr/0009](engineering/adr/0009-git-is-the-source-of-truth.md) | A project is a git repository; git, S3, Postgres and the vault each hold one kind of state |

## Work in flight and records

| Page | What it covers |
| --- | --- |
| [projects/](projects/README.md) | Every project being driven, with its status; [framework.md](projects/framework.md) says how one is started, planned, built and closed |
| [projects/stale/](projects/stale/README.md) | Projects that stopped before they finished, and what would revive each |
| [projects/finished/](projects/finished/README.md) | Projects that shipped, and what each left open |
| [audits/](audits/README.md) | Dated reports: measurements, investigations, reviews |
| [research/](research/README.md) | Questions answered without building anything |
| [releases/](releases/README.md) | What each release carried |

## Keeping these pages true

Docs are part of every change. A pull request that changes behavior updates the page under `product/` or
`engineering/` that describes it, and a pull request that closes a gap removes it from `gaps.md`. File and identifier names in these pages are real: search for
them before you trust a page that has drifted.

`mise run docs` checks every page: links, headings and text GitHub would drop. `mise run docs:diagrams` also
parses every Mermaid block. See
[development.md](engineering/development.md#docs).
