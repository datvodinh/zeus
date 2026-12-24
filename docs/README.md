# Documentation

Zeus (code name; see `product.json`) runs coding and computer-use agents on every computer you pair, and lets you
drive all of them from one chat per project. The pages under `product/` and `engineering/` describe the system
**as built** on `main`. Where the design (`docs/product/interaction-contract.md`, the infrastructure layer) says more than
the code does, the page says so and [`gaps.md`](engineering/gaps.md) lists it.

New here? Read [the product model](product/model.md) and the [overview](product/overview.md), then
[the agent layer](product/agents/README.md) and [the infrastructure layer](product/infrastructure/README.md). To try
it, go to [run-a-broker.md](product/infrastructure/run-a-broker.md). To change it, read
[development.md](engineering/development.md) and the page for the part you are changing.

## Directory map

```
docs/
  product/        What the system is and how it works: the model, the apps and the design system
    agents/       The agent layer: projects, agents, the coordinator, threads, approvals, how agents talk
    infrastructure/  The infrastructure layer: broker, workers, identity, git, storage, secrets, sandboxes
  engineering/    Working in the repo: tools, structure, tests before a push, gaps, speed, checked models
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

A decision has no file of its own. What was decided and why is written into the page it governs (the system's in
[infrastructure/README.md](product/infrastructure/README.md#why-it-is-built-this-way), the repo's in
[development.md](engineering/development.md) and [structure.md](engineering/structure.md)), and when it changes that
page is rewritten in the same pull request. How it was reached stays in its project, and git keeps what it said
before.

The pre-commit hook refuses a change to an existing audit or to a finished project (`tools/docs/frozen.mjs`, see
[development.md](engineering/development.md#docs)).

## How the system works

The product has two layers, and its pages follow them ([model.md](product/model.md#two-layers)).

| Page | What it covers |
| --- | --- |
| [model.md](product/model.md) | The product's shape: what it is for, who it is for, the agent layer and the infrastructure layer, the objects, what reaches you, the rules that hold everywhere |
| [users.md](product/users.md) | Who uses it, the value they get, how they use it day to day, and what is not known yet about real users |
| [overview.md](product/overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [agents/](product/agents/README.md) | The agent layer: projects, agents and their sessions, the coordinator, threads, approvals and questions, how agents talk, schedules |
| [infrastructure/](product/infrastructure/README.md) | The infrastructure layer: components and why it is built this way, the broker, the protocol, workers and the daemon, onboarding, updates, where projects run, identity, harnesses, placement, git, storage, secrets, sandboxes, agent desktops and the remote desktop, security, running a broker |
| [apps.md](product/apps.md) | Clients: the landing page, the Mac window and the wide web drawn for a pointer, the shared Rust core, web app, desktop shell, iPhone/iPad/Mac apps, project files, artifacts, live screens, push and widgets |
| [artifacts.md](product/artifacts.md) | Docs and pages a worker thread publishes for people to read: versions, where they are kept, how the apps show them |
| [interaction-contract.md](product/interaction-contract.md) | The design every app and the broker follow: objects, screens, what asks you, and its version history |
| [design/](product/design/README.md) | The design system every screen follows: principles, colors and type, layout, components, interaction and states, the checklist; the mascot |

## Running it

| Page | What it covers |
| --- | --- |
| [infrastructure/run-a-broker.md](product/infrastructure/run-a-broker.md) | Deployment and operations: build, flags, environment, first owner and more workspaces, TLS, data folder, backups, upgrades |
| [infrastructure/onboarding.md](product/infrastructure/onboarding.md#pairing-and-installing) | Pairing a computer and installing the daemon on it |
| [infrastructure/security.md](product/infrastructure/security.md#threat-model) | What is and is not protected today. Read it before you pair a computer you care about |

## Working in the repo

| Page | What it covers |
| --- | --- |
| [development.md](engineering/development.md) | Tools, codegen, naming, tests, lint and format, docs, releases, pull requests |
| [openapi.md](engineering/openapi.md) | The OpenAPI specs of the broker's plain HTTP and the check every e2e test runs |
| [structure.md](engineering/structure.md) | Where code goes in every language, the size limits, where media may live, and the check that enforces them |
| [testing.md](engineering/testing.md) | The test layers (unit, property, integration, end-to-end), the rules and each module's tools |
| [ci.md](engineering/ci.md) | The tests before a push: the hooks, the lanes and what each one runs; and what is left for GitHub, started on purpose |
| [apple-runner.md](engineering/apple-runner.md) | The Apple workflows on GitHub's macOS runners: what a run does, inputs, signing |
| [public-release.md](engineering/public-release.md) | Making this repository public: what it publishes, the checks and settings first, the runners' fork guard |

Other docs live next to their code: `apps/apple/README.md` (Apple app structure and look), `e2e/README.md` (how the
end-to-end tests work), the root `AGENTS.md` (repo map and hard rules) and each top folder's `AGENTS.md` (its
commands).

## How we know it works

| Page | What it covers |
| --- | --- |
| [gaps.md](engineering/gaps.md) | Every known difference between the design and the code, in one list |
| [property-tests.md](engineering/property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule, and the fixes that have none yet |
| [performance.md](engineering/performance.md) | How fast the paths people wait on are, the speed tests (`mise run perf`), and the numbers before and after each change |
| [formal/](engineering/formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC: the rules they prove and how to run them |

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
