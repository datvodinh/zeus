# Team workspaces

> Status, 2026-12-10: Designing. Why and all 9 questions answered; findings from the code, the design and a prototype
> are next; nothing built.
> Scope: likely `broker/` (sign-in, members), `project/` (chat, memory rules, approvals), `proto/`, the apps;
> contract change: yes; migration: yes (members of a workspace).
> Plan: not written yet (stage 3, after the spec is approved).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |

`plan.md` and the three checklists are written at stage 3, once the spec is approved and every question answered.

## Why

The first user is a small software team or agency, three to twenty people ([model.md](../../product/model.md#who-it-is-for)),
and a workspace has one member: whoever claims it is its owner, sign-in accepts only that person, and one person
belongs to one workspace ([overview.md](../../product/overview.md#tenancy)). A team cannot share a project today.
That makes members the precondition for the first user, ahead of most of
[persistent-agents](../persistent-agents/README.md).

The owner's model for a team (2026-12-10): a project has **one chat**, shared by its members, with one coordinator.
Anyone can ask for work. Only some people's word can make a rule or approve a step.

## Findings

To be written from the code at stage 2: where "the owner" is assumed (sign-in, approvals, step-up, rules that cite
the owner's message, the Inbox, device keys, notifications), and what each would need.

## What stays

- One broker serves several workspaces, each apart from the others.
- Approvals come only from a signed-in person, never from a message.
- One Inbox a workspace, one coordinator a project.

## Design

To be written. The decisions so far:

- A project's chat is shared by its members, with one coordinator (D1).
- Every member's message is a request, and the coordinator says who asked what. Only members who approve can make a
  project rule or approve a step (D2).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | How people share a project | One shared chat; shared agents with a chat each; an owner and guests; roles a project | | | One shared chat with the coordinator | Owner, 2026-12-10 |
| D2 | Whose word makes a rule or approves | Anyone's; requests from all and rules from some; the latest word wins | Requests from all, rules from some | | Requests from all; rules and approvals from members who approve | Owner, 2026-12-10 |
| D3 | Roles | Owner and member; owner, approver, member; per project | Owner, approver, member, on the workspace | 60%: enough for D2; per-project roles can come later | Owner, approver, member, on the workspace | Owner, 2026-12-10 |
| D4 | Who is in a project | Every member of the workspace; members chosen a project | Every member, at first | 55%: simplest for three to twenty people; agencies with clients may need per project | Every member of the workspace, at first | Owner, 2026-12-10 |
| D5 | How someone joins | An invite link by the owner; email domain; open sign-up | An invite link, one use, by an owner | 75%: matches the setup link of today | An invite link, one use, made by an owner | Owner, 2026-12-10 |
| D6 | Who sees and adds credentials and connections | Owners only; owners and approvers; everyone | Owners and approvers add; everyone's runs use them | 60%: product shape | Owners and approvers add; everyone's runs use them; members see names only | Owner, 2026-12-10 |
| D7 | Whose Inbox | One for the workspace, everyone sees all; each sees what they may answer | Each sees what they may answer; questions go to whoever asked for the work first | 60%: product shape | Each sees what they may answer; a question goes first to whoever asked for the work | Owner, 2026-12-10 |
| D8 | Who pairs a worker | Owners only; owners and approvers; anyone | Owners only | 70%: a worker can run agents on someone's machine | Owners only | Owner, 2026-12-10 |
| D9 | May projects with different members message each other | Yes, by default; only once linked; never | Only once linked | | Projects with the same members talk freely; with different members, only once a person who is a member of both approves a link ([across-projects](../across-projects/README.md)) | Owner, 2026-12-10 |

## Out of scope

- Billing and plans.
- People outside the workspace (clients) reading a project.
