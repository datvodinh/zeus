# Across projects

> Status, 2026-12-10: Designing. Why, findings, the design and 4 questions answered; 3 wait for the owner;
> nothing built. It follows [team-workspaces](../team-workspaces/README.md) (members). A thread's requester and outside
> events, which it also needs, were part of [persistent-agents](../persistent-agents/README.md), dropped on 2026-12-24.
> Scope: likely `project/chat` (the coordinator's tools across projects), `project/threads` (a thread requested by
> another project), `broker/` (links between projects), `proto/`, the apps (project cards, links, the map);
> contract change: yes; migration: likely (links).
> Plan: not written yet (stage 3, after the spec is approved).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |

`plan.md` and the three checklists are written at stage 3, once the spec is approved and every question answered.

## Why

A project has one repository and keeps its state on its own computer, so work that spans repositories spans
projects, and no project can read another's chat or memory. Today coordinators can send each other a notice and
nothing more ([agents/coordinator.md](../../product/agents/coordinator.md#coordinators-messaging-each-other)). Once agents last and
teams share a workspace, projects need to ask each other for work, follow each other's events, and stay apart where
their members differ.

The owner's rule (2026-12-10): **a project is a context boundary and its coordinator is the only door.** Only the
coordinator reaches another project; no other agent can find one, since other projects would dilute its context.
This page designs how projects work together once the rest of the concept is built.

## Findings

Ours at `d31869fa`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | Only the coordinator can list or message another project; threads find sessions only inside their project | `project/chat/coordinator.go:121`; `docs/product/threads.md` (Sessions talking to each other) | The boundary the owner wants is already where the code puts it |
| H2 | `list_projects` gives each project's id and name, nothing about what it is for | `project/chat/across.go` (`listProjects`) | A coordinator cannot tell which project should get a request |
| H3 | A message across is a notice only: it shows in the other chat as a peer line and wakes its coordinator as information | `project/chat/across.go` (`FromProject`) | No request with a deliverable, no result coming back |
| H4 | Limits: 4,000 characters, 10 a minute, 5 to one project until a person speaks; the counts live in memory and start again on restart | `docs/product/coordinator.md` (Coordinators messaging each other) | Loops are stopped today; a chain across projects is not counted with chains of threads |
| H5 | A message to a project whose computer is away is refused, not kept | `docs/engineering/gaps.md` | Requests across projects need to wait for the other side |
| H6 | Both projects are in one workspace by construction, and a workspace has one member | `docs/product/overview.md` (Tenancy) | Nothing separates projects with different members yet |

## What stays

- Only the coordinator crosses between projects (D1).
- A message from another project is information, never a person's word or an approval.
- The broker only finds the other project and passes the message on; it keeps none of it.
- Each project's own grants and policy decide what it does.

## Design

### The door

Inside a project, agents see only their project. At its edge the coordinator decides what goes out and what comes
in, and writes every message complete on its own: nothing crosses raw. No agent reads another project's chat, memory
or repository, and an agent working on a request from another project gets its own project's thread, never the other
project's conversation.

### Project cards

`list_projects` returns a card for each project instead of a name: what it is for, what it owns (its repository,
services, servers) and what it accepts requests for. The project writes its card as a file in its own repository.
Only coordinators read cards, and a coordination project sees cards and nothing more (D4).

### Three kinds of message

| Kind | What happens | Built |
| --- | --- | --- |
| **Notice** | "The endpoint changed, see #142." A line in the other chat; wakes its coordinator as information | Yes |
| **Request** | Project A asks B for work with a deliverable. It becomes a thread in B, owned by B's coordinator, with A's coordinator as its requester. B's agent says when the goal is met; A accepts or reopens it. B's coordinator takes it on by itself within its grants, may decline, and asks its own people for what needs them (D2) | No |
| **Subscription** | A's coordinator follows B's events: B merged to its default branch, B opened an incident. They arrive as outside events, information only | No |

### Links between projects

With team workspaces, projects whose members are the same talk freely. Projects with different members talk only
once a **link** between them is approved by a person who is a member of both, so one client's details do not reach
another client's chat (D3).

### A coordination project

A project whose work is coordinating others, such as "Release", is an ordinary project: its repository holds the
plan, and its coordinator sends requests to the other projects. Nothing is built for it; it follows from the rest.

### Limits

A request across projects counts toward the same chain limit as threads that start threads, so A asking B asking A
cannot loop (D5, proposed). The existing limits on messages stay.

### What people see

Every message across projects shows in both chats, as it does today. Later, a map of the workspace shows the links
between projects and the requests open between them, read at the desk.

### Order

1. Notices (built).
2. Project cards.
3. Requests as threads with a requester, which threads do not have yet.
4. Subscriptions, on outside events, which wake nothing yet.
5. Links, after team-workspaces gives a workspace members.
6. The map.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Who may reach another project | Every agent; only the coordinator | | | Only the coordinator: other projects would dilute an agent's context, and the coordinator carries across what matters ([persistent-agents](../persistent-agents/README.md) D25) | Owner, 2026-12-10 |
| D2 | May a coordinator take on a request from another project by itself | Yes, within its grants; a person confirms first | Yes, within its grants | | Yes, within its grants; risky steps still ask its own people | Owner, 2026-12-10 |
| D3 | May projects with different members message each other | Yes, by default; only once linked; never | Only once linked | | Same members talk freely; different members only once a person in both approves a link ([team-workspaces](../team-workspaces/README.md) D9) | Owner, 2026-12-10 |
| D4 | What a coordination project sees of other projects | Cards only; cards and thread states | Cards only | | Cards only; it learns state by asking | Owner, 2026-12-10 |
| D5 | Does a request across projects count toward the chain limit | Yes; a limit of its own | Yes, the same limit | 75%: one rule for every chain is easier to reason about; changes if real chains across projects need to be longer | | |
| D6 | Where a project's card lives | `.zeus/project.md`; the project's settings; generated by the coordinator from memory | `.zeus/project.md`, written by the coordinator and reviewable as a pull request | 70%: follows the repository as the project's memory; changes if git-source-of-truth moves project settings elsewhere | | |
| D7 | Is a request kept when the other project's computer is away | Refused, as notices are; kept and delivered when it returns | Kept and delivered | 65%: a request is work someone waits on, unlike a notice; changes if standby makes away projects rare | | |

## Out of scope

- Projects in different workspaces: a workspace's server knows no other's projects.
- Agents other than the coordinator reaching another project.
- A memory shared by every project of a workspace.
