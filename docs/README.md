# Documentation

Zeus (code name; see `product.json`) runs coding and computer-use agents on every computer you pair, and lets you
drive all of them from one chat per project. These pages describe the system **as built** on `main`. Where the
design (`contract/interaction-contract.md`, the architecture page) says more than the code does, the page says so and
[`gaps.md`](gaps.md) lists it.

Start with the overview, then read the page for the part you are changing.

| Page | What it covers |
| --- | --- |
| [overview.md](overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [architecture.md](architecture.md) | Components, how a message becomes work, the wire protocol, streams and storage |
| [security.md](security.md) | Trust boundaries, sign-in, machine identity, the vault and leases, approvals, sandboxing, threat model |
| [agents.md](agents.md) | The harness adapters (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), logins and limits, computer use and its desktops, scripts |
| [coordinator.md](coordinator.md) | The coordinator: the machine it runs on, wakes, context pack, hosts and failover, its tools |
| [threads.md](threads.md) | Thread and run lifecycle, placement, moves and checkpoints, sessions talking to each other, schedules |
| [machines.md](machines.md) | Machine roles, pairing, the daemon on each machine, capability nodes, self-update |
| [run-a-broker.md](run-a-broker.md) | Deployment and operations: flags, environment, data folder, trial broker, backups |
| [apps.md](apps.md) | Clients: the shared Rust core, web app, desktop shell, iPhone/iPad/Mac apps, push and widgets |
| [development.md](development.md) | Working in the repo: tools, codegen, tests (end-to-end only), workflows and lanes |
| [structure.md](structure.md) | Where code goes in every language, the size limits, and the check that enforces them |
| [ci.md](ci.md) | What runs on GitHub (only release and deploy) and which tests to run before you push |
| [performance.md](performance.md) | How fast the paths people wait on are, the speed tests (`mise run perf`), and the numbers before and after each change |
| [property-tests.md](property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule, and the fixes that have none yet |
| [apple-runner.md](apple-runner.md) | The self-hosted Mac runner for the Apple workflows |
| [public-release.md](public-release.md) | The public repository: what is published, how the snapshot is made, what stays private |
| [gaps.md](gaps.md) | Every known difference between the design and the code, in one list |
| [formal/](formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC: the rules they prove and how to run them |
| [adr/](adr/) | One decision per file |
| [spikes/week0.md](spikes/week0.md) | What each harness CLI actually emits, recorded before the adapters were written |

Other docs live next to their code: `apps/apple/README.md` (Apple app structure and look), `e2e/README.md` (how the
end-to-end tests work), and each top folder's `CLAUDE.md` (its commands).

## Keeping these pages true

Docs are part of every change. A pull request that changes behavior updates the page that describes it, and a pull
request that closes a gap removes it from `gaps.md`. File and identifier names in these pages are real: search for
them before you trust a page that has drifted.

`mise run docs` checks every page: links, headings and text GitHub would drop. `mise run docs:diagrams` also
parses every Mermaid block. See
[development.md](development.md#docs).
