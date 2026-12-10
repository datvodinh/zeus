# The product model

The shape every other page fits into: what the product is for, the objects it is made of, the two layers they live
on, and the rules that hold everywhere. Read it first; the other pages under `product/` describe how each part
works, and [users.md](users.md) describes the same product from the side of the people who use it.

Most of this page is built. Where it describes what is designed and not built yet, the section heading says
**Designed**, and [gaps.md](../engineering/gaps.md#persistent-agents-2026-12-10) lists what is left. The design and
every decision behind it are in [the persistent-agents project](../projects/persistent-agents/README.md).

## What it is for

A team of persistent agents, on the team's own computers. Each agent has a role, remembers what it learned, knows
the other agents and talks to them, and keeps working while nobody watches. That is the reason to use the product,
and what a hosted agent that runs one task and forgets does not give. Three things make it possible, and are reasons
of their own:

- **Any harness, one place.** Agents run on whatever the team already pays for: Claude Code, Codex, OpenCode, Gemini
  CLI, Grok Build, and a computer-use agent that drives a desktop.
- **Real computers.** Agents use the team's real desktops, apps, sign-ins and hardware, not a cloud sandbox.
- **Your own machines and data.** Work and secrets stay on computers the team owns.

Agents are grouped by what is being worked on, a **project**, which can be anything: a codebase, a fleet of servers
to keep running, a legacy system to keep alive, research. Inside a project the agents talk to each other in one
language whatever computer or harness each runs on. People talk to one of them, the **coordinator**, and it brings
in the others.

The product does not decide how agents should work together. A coordinator with helpers, a lead with its own team,
peers asking peers, an agent that only watches and waits: each is a way of using the same few objects. What the
product does is make agents on different machines and harnesses able to work together at all, and keep people in
charge of what matters.

## Who it is for

The first user is **a small software team or agency**, three to twenty people. Today they run agent CLIs by hand in
terminals on each machine and carry context between them themselves, or they pay people for work agents could do.

They are technical. The repository is part of the product, not hidden behind it: people read and change runbooks,
agent roles and notes as files in git, and the app shows them. A project need not be about code, but the people who
run it can use git.

They work in two modes. At a desktop they define a project, plan it and read what agents produce with care; on the
phone they follow the work as it runs and answer what needs them ([users.md](users.md#two-modes-plan-at-the-desk-run-from-the-phone)).

A workspace has one member today; a team sharing it is designed in
[the team-workspaces project](../projects/team-workspaces/README.md) and listed in
[gaps.md](../engineering/gaps.md#team-workspaces-2026-12-10).

## Where it is going

The product goes to market in two phases.

1. **Open source, to find the use cases.** The product is published as an open source project, and the people who
   use it show where the concept fits best: software teams first, then whatever else they run with it, such as
   infrastructure. In this phase the product stays neutral about how people work: it builds no workflow for one kind
   of user into the product, and features serve every use case or none.
2. **Monetize the strongest use case.** Once one or more use cases prove strong, the strongest is picked and built
   into a paid product: a hosted cloud service, or a solution delivered end to end into an enterprise's own
   environment.

The second phase puts the product inside enterprises, where compliance decides whether it is bought. So the layers
that compliance looks at are built to that standard from the start, in the first phase, not added later: the git
host, git, storage, and secrets ([infrastructure/README.md](infrastructure/README.md#the-foundations-are-built-for-compliance)). The
git host sits behind an adapter, so no customer is tied to GitHub: git is the record, wherever it is hosted
([infrastructure/README.md](infrastructure/README.md#git-is-the-record-the-git-host-is-an-adapter)).
A feature may stay generic in the first phase; these four may not cut corners.

## An example: running infrastructure (Designed)

The first project that is not code is keeping a fleet of servers healthy.

- **The repository** holds the infrastructure as code, the runbooks (how each kind of problem is handled) and an
  incident log, one file an incident.
- **The servers are workers.** Each production server is paired and runs the daemon, which reports facts about it:
  a service is down, a disk is 95% full. Agents may run on it.
- **A Maintainer agent** watches. Its runbooks say which facts wake it (a disk over 90%, a service down for two
  minutes); the broker only matches facts to those conditions and decides nothing.
- **What it may do without asking** is granted to it, one permission at a time: "may restart services". A grant is
  written in its file and takes effect only once a person approves it. Deleting data and anything touching secrets
  or keys can never be granted: they always ask.
- **Each incident** is a thread, and ends with an incident file, a message to the team, and a pull request that
  improves the runbook so the next one is faster.

An agent running on a server can do there whatever the daemon's user can. What always asks covers only actions
that go through the product's own tools ([infrastructure/security.md](infrastructure/security.md#threat-model)).

## Two layers

```mermaid
flowchart TB
  you([You])
  subgraph agent [Agent layer: what is being done]
    project[Project]
    repo[(Its repository)]
    coord[Coordinator]
    a1[Agent]
    a2[Agent]
    th[Threads]
  end
  subgraph infra [Infra layer: where it runs]
    broker[Broker]
    w1[Worker]
    w2[Worker]
  end
  you <--> coord
  project --- repo
  project --- coord
  project --- a1
  project --- a2
  a1 --- th
  th -.->|runs on| w1
  th -.->|runs on| w2
  broker --- w1
  broker --- w2
```

| Layer | Holds | Decides |
| --- | --- | --- |
| **Agent layer** | Projects, the coordinator and the other agents, threads, project memory | What is done, by whom, and what each piece of work needs of a computer |
| **Infra layer** | The broker, workers (your paired computers), harness sign-ins, the vault | Nothing by judgment: it places work by fixed rules, carries messages, keeps sign-in and secrets |

The broker is infrastructure. It never chooses what an agent does or which agent does it; its placement is a pure
function of what the work needs and which workers can take it ([infrastructure/placement.md](infrastructure/placement.md#placement)).

Each layer has its own pages: [the agent layer](agents/README.md) (projects, agents, the coordinator, threads,
approvals, how agents talk) and [the infrastructure layer](infrastructure/README.md) (the broker, workers, identity,
git, storage, secrets, sandboxes).

## The objects

| Object | Layer | What it is | Lasts |
| --- | --- | --- | --- |
| Workspace | Both | Everything one owner has: projects, workers, credentials, one Inbox | Always |
| Project | Agent | A group of agents working on one thing, with instructions, memory and one repository | Until you remove it |
| Repository | Agent | The project's core: its work, and in `.zeus/` its lasting state (memory, and in the design its agents) | With the project |
| Agent (designed) | Agent | A member of a project with a role, its needs of a worker, permissions, its own notes and a mailbox | Until it is ended |
| Coordinator | Agent | The project's agent that talks with you; in the design, the agent holding every permission | With the project |
| Thread | Agent | One request with a deliverable; in the design addressed to an agent, from a requester | Until its goal is met |
| Run | Both | A thread executing on one worker: one harness process. At most one live a thread | One process |
| Worker | Infra | A paired server or desktop that stays on, running the daemon, with a role: `computer`, `code`, `capability` or `coordinator` | Until you remove it |
| Harness | Infra | A CLI and model an agent's run uses. Called "Agent" in Settings today | Configuration |
| Inbox | Both | Everything that needs you, from every project | Always |

## What reaches you

The coordinator is the place you talk by default, and you can message any agent directly. In a team (designed), a
project has one chat shared by its members: anyone can ask for work, the coordinator says who asked what, and only
members who approve can make a project rule or approve a step. Any agent can put a
question in front of you: it lands in the one Inbox for the workspace and in the chat it came from. Agents work on
their own: policy allows by default, and only a short list of steps (capability writes, publishing, pushing to a
default branch) confirms with you ([agents/approvals.md](agents/approvals.md#approvals-and-policy)).

## Usage (Designed)

Teams run agents mostly on subscriptions, which providers limit by 5-hour and weekly windows. The product
**monitors usage and never limits a team's credit**: no budgets, no quotas. It shows each account's windows with
time to reset, records every turn's tokens and estimated cost by project, agent, model and account, and notifies at
80% of a window and at its reset. At a provider's own limit it keeps work moving: the thread goes to another
account or harness with room, and back after the reset. Several accounts of one provider can form a pool.

What a person can always do instead is stop: everything in the workspace at once, one worker, or one agent. The
design is in [the usage project](../projects/usage/README.md). Today a meter is per harness, a $20 daily cap stops
API-key runs, and a thread at a limit waits for the reset ([infrastructure/harnesses.md](infrastructure/harnesses.md#usage-meters)).

## Rules that hold everywhere

1. You never pick a machine; the broker never picks what to do.
2. The repository is the project's memory; what is not written there is not kept.
3. A message from an agent or from outside is never your word.
4. Only you merge into the default branch.
5. Machine and harness names stay out of the conversation.
6. Usage is shown, never capped by the product; a person can always stop everything (designed: today a daily cap
   stops API-key runs, [Usage](#usage-designed)).
7. No collaboration pattern is built in; the defaults are the ones that work (one coordinator starting work, writers
   apart, limits on chains).
8. The git host, git, storage and secrets layers are built to an enterprise's compliance standard from the start.
9. Git is the single source of truth; the git host is an adapter, never a dependency.

## Words

| Word | Means | Not |
| --- | --- | --- |
| Agent | A lasting member of a project with a role (designed) | A harness, a process |
| Harness | The CLI and model a run uses | An agent |
| Coordinator | The project's agent that talks with you | A server: it runs on one of your workers |
| Thread | A request with a deliverable | A conversation that never ends |
| Run | One process for one thread on one worker | Shown outside Details |
| Worker | A paired server or desktop that stays on | Part of a project, a laptop |
| Requester | Who asked for a thread, and accepts its result (designed) | |
