# Product

What the system is and how it works, as built on `main`. Always current: a change that makes one of these pages wrong
updates it in the same pull request. What is designed but not built is marked on the page, links to its project and
is in [gaps.md](../engineering/gaps.md).

The product has two layers ([model.md](model.md#two-layers)), and so do these pages:

- **[The agent layer](agents/README.md)**: what is done and by whom. Projects, agents and the coordinator, threads,
  approvals and questions, how agents talk, schedules.
- **[The infrastructure layer](infrastructure/README.md)**: where it runs and how it is kept safe. The broker, workers
  and the daemon, onboarding and updates, identity, placement, git, storage, secrets, sandboxes, desktops, security,
  running a broker.

Beside both layers:

| Page | What it covers |
| --- | --- |
| [model.md](model.md) | The product's shape: what it is for, who it is for, the two layers, the objects, what reaches you, the rules that hold everywhere. Some sections are designed, not built |
| [users.md](users.md) | Who uses it, the value they get, how they use it day to day, and what is not known yet about real users |
| [overview.md](overview.md) | What the system is, the objects you see (project, thread, run, machine), tenancy, what is built |
| [apps.md](apps.md) | Clients: the landing page, the shared Rust core, web app, desktop shell, iPhone, iPad and Mac apps |
| [artifacts.md](artifacts.md) | The docs and pages workers publish: the four gates, versions, where they live, the content host, how the apps show them |
| [design/](design/README.md) | The design system (principles, colors and type, layout, components, states, checklist) and the mascot |
| [interaction-contract.md](interaction-contract.md) | The agreement between UI and architecture: objects, states, events, screens. Some sections are designed, not built |

The design files (`design/`) live outside `docs/`, next to the code generated from them.

## The interaction contract

`docs/product/interaction-contract.md` is the agreement between the UI and the architecture: objects, states, events per
surface, screens, placement, logins, coordinator hosts, schedules, and section 12, "as built". Change it only when
both sides agree, in the same pull request as the proto and UI changes.
