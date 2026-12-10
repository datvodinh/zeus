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
host, git, storage, and secrets ([architecture.md](architecture.md#the-foundations-are-built-for-compliance)). The
git host sits behind an adapter, so no customer is tied to GitHub: git is the record, wherever it is hosted
([architecture.md](architecture.md#git-is-the-record-the-git-host-is-an-adapter)).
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
that go through the product's own tools ([security.md](security.md#threat-model)).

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
function of what the work needs and which workers can take it ([threads.md](threads.md#placement)).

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
| Worker | Infra | A paired server or desktop that stays on, running the daemon, with a role: `computer`, `code` or `capability` | Until you remove it |
| Harness | Infra | A CLI and model an agent's run uses. Called "Agent" in Settings today | Configuration |
| Inbox | Both | Everything that needs you, from every project | Always |

## The project and its repository

A project is the unit you think in: what you are working on and who works on it. Its git repository is its core
and its lasting memory, the agents' included; it is hosted on GitHub today, and the host is an adapter that GitLab
or another can fill. Work lands there as pull requests; the coordinator merges them into the project's
integration branch, and only you merge into the default branch. Project memory is files in `.zeus/memory/`, one
entry a file ([coordinator.md](coordinator.md#project-memory)). How far the rest of `.zeus/` is built is in
[gaps.md](../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06).

## Agents (Designed)

An agent is a lasting member of a project. It has:

- **a role**, in its own words: "you measure performance for this project", "you keep the billing service healthy";
- **needs of a worker** (OS, hardware, apps, secrets) and, when there is a reason, a **pin** to one worker;
- **permissions**, none unless granted;
- **notes**: what it learned, written by it alone after each thread;
- **a mailbox**: one place every message to it arrives.

It lives as files in the repository, `.zeus/agents/<name>/`. An agent with no open thread is **idle** and costs
nothing; a message, or an outside event it watches such as CI failing, wakes it for a short turn in which it answers,
takes a note, or opens a thread for itself. It keeps what it learns across threads through its notes, never through
one context that grows for ever. Agents are started and ended by the coordinator, or by an agent it has granted that
permission; there is no cap on how many a project has.

Today there is no such object: the acting unit is the thread, and "Agent" in Settings means a harness and model
setting.

## The coordinator

Each project has one coordinator. It is where you talk by default: it answers short questions itself and turns work
into threads, never doing the work itself ([coordinator.md](coordinator.md)). In the design it is an agent like the
others, distinguished only by its permissions: starting and ending agents, being your default chat, curating project
memory, merging into the integration branch, and managing schedules. Any of these except the chat can be granted to
another agent, which is how a hierarchy forms.

## Threads and runs

A thread is a request with a deliverable: "benchmark this branch", "fix the failing test". It is temporary: it ends
when its goal is met. Today a thread shows ready for review when a turn leaves outputs, and you or the coordinator mark it done or
reopen it. In the design it is addressed to an agent and comes from a requester (you, the coordinator, another
agent, a schedule); the agent says when the goal is met and the requester accepts or reopens it. A thread
with no agent is a one-off, exactly as threads are today.

Each thread runs on its own: its own run, its own harness session, its own working copy. An agent with three open
threads is three runs, possibly on three workers. A run can move to another worker between turns and lose nothing
but its process ([threads.md](threads.md#moves-and-checkpoints)).

Every run starts knowing where it stands: the thread and who asked, project memory, and the other threads; in the
design also its agent's role and notes, the worker it is on as it actually is, and the other agents with their
roles.

## Workers and placement

A worker is a server or a desktop that stays on: a place where agents run 24/7, while nobody watches. A laptop that
sleeps or travels is not the computer to pair ([machines.md](machines.md#which-computers-to-pair)).

You never pick a machine. The coordinator says what a piece of work needs and which workers it prefers, and a pure
function picks a worker that has it. In the design a **pin** also holds work to one worker when results only compare
there; today a preference only ranks, schedules' included. Machine and harness names stay out of the
chat and thread bodies; they show in thread Details, Settings and the model picker.

## How agents talk

Agents in a project find each other, message each other (a notice, a question that waits for an answer, a steer
into a running turn), start threads and wait on their results, through one set of tools every harness gets
([threads.md](threads.md#sessions-talking-to-each-other)). Coordinators of different projects can message each
other, and only they can: no other agent can find or message another project, so its context stays on its own
project ([coordinator.md](coordinator.md#coordinators-messaging-each-other)). In the design every message is addressed to an agent, not only to a thread.

Whatever the pattern, the same rules hold:

- **A message never carries authority.** What an agent or an outside event says is information, never your word or
  an approval ([security.md](security.md#sessions-talking-to-each-other)).
- **Limits stop runaway chains**: a chain of threads that agents start is at most 3 long, and one thread has at most
  8 open threads it started.
- **Writers do not share a working copy.** Results meet as pull requests.

## What reaches you

The coordinator is the place you talk by default, and you can message any agent directly. In a team (designed), a
project has one chat shared by its members: anyone can ask for work, the coordinator says who asked what, and only
members who approve can make a project rule or approve a step. Any agent can put a
question in front of you: it lands in the one Inbox for the workspace and in the chat it came from. Agents work on
their own: policy allows by default, and only a short list of steps (capability writes, publishing, pushing to a
default branch) confirms with you ([security.md](security.md#approvals-and-policy)).

## Usage (Designed)

Teams run agents mostly on subscriptions, which providers limit by 5-hour and weekly windows. The product
**monitors usage and never limits a team's credit**: no budgets, no quotas. It shows each account's windows with
time to reset, records every turn's tokens and estimated cost by project, agent, model and account, and notifies at
80% of a window and at its reset. At a provider's own limit it keeps work moving: the thread goes to another
account or harness with room, and back after the reset. Several accounts of one provider can form a pool.

What a person can always do instead is stop: everything in the workspace at once, one worker, or one agent. The
design is in [the usage project](../projects/usage/README.md). Today a meter is per harness, a $20 daily cap stops
API-key runs, and a thread at a limit waits for the reset ([agents.md](agents.md#usage-meters)).

## Rules that hold everywhere

1. You never pick a machine; the broker never picks what to do.
2. The repository is the project's memory; what is not written there is not kept.
3. A message from an agent or from outside is never your word.
4. Only you merge into the default branch.
5. Machine and harness names stay out of the conversation.
6. Usage is shown, never capped by the product; a person can always stop everything.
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
