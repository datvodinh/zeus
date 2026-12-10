# Product

What the system is and how it works, as built on `main`. Always current: a change that makes one of these pages wrong
updates it in the same pull request. What is designed but not built is in [gaps.md](../engineering/gaps.md).

| Page | What it covers |
| --- | --- |
| [model.md](model.md) | The product's shape: what it is for, the two layers, projects, agents, the coordinator, threads, workers, how agents talk. Some sections are designed, not built |
| [users.md](users.md) | Who uses it, the value they get, how they use it day to day, and what is not known yet about real users |
| [overview.md](overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [architecture.md](architecture.md) | Components, workspaces, how a message becomes work, the relay, a project on its computer, the wire protocol, streams, delivery and storage |
| [security.md](security.md) | Trust boundaries, sign-in and step-up, machine identity, the vault and leases, approvals and policy, sandboxing, threat model |
| [coordinator.md](coordinator.md) | The coordinator: the machine it runs on, wakes, context pack, hosts and failover, its tools, project memory |
| [threads.md](threads.md) | Thread and run lifecycle, questions, message actions, pull requests and changes, steps, placement, moves and checkpoints, schedules |
| [machines.md](machines.md) | Machine roles, pairing, the daemon on each machine, capability nodes, self-update |
| [agents.md](agents.md) | The harness adapters, sign-ins on each worker and limits, model lists, computer use and its desktops, scripts |
| [apps.md](apps.md) | Clients: the landing page, the shared Rust core, web app, desktop shell, iPhone, iPad and Mac apps, the design system |
| [design/](design/README.md) | The design system (principles, colors and type, layout, components, states, checklist) and the mascot |
| [run-a-broker.md](run-a-broker.md) | Deployment and operations: build, flags, environment, first owner, TLS, data folder, backups, upgrades |
| [interaction-contract.md](interaction-contract.md) | The agreement between UI and architecture: objects, states, events, screens. Some sections are designed, not built |

The design files (`design/`) live outside `docs/`, next to the code generated from them.
