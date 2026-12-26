# Persistent agents

> Status, 2026-12-24: Dropped by the owner, and nothing of it is built. Agents are ephemeral: one is there for its thread
> and ends with it. The coordinator keeps the project's progress and memory and hands them to the agent of each new
> thread. This page stays as it was designed on 2026-12-10.
> Scope: `proto/`, `project/` (a new agents package, sessions, threads, placement, memory brief), `worker/daemon`
> (the brief, the debrief), outside events waking an agent, the apps (agents in a project, Settings > Harnesses),
> `docs/product/`; contract change: yes (an agent with a role, a thread's agent and requester, a pinned worker);
> migration: likely (a thread's agent), settled in the plan.
> Plan: none.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [prototype/index.html](prototype/index.html) | Every screen the project changes: the project chat with its members, the agents list, an agent's page and chat, a thread ready for review, an agent woken by CI, the Inbox, Settings > Harnesses, and the web app's project and agent pages; dark and light |
| `prototype/*.js`, `prototype/*.css` | Its screens (`phone.js`, `web.js`), builders (`ui.js`) and styles. Colors are read from `apps/pwa/packages/tokens` and `apps/pwa/packages/ui/src/styles/theme.css` |
| [audit_code_2026-12-10.md](audit_code_2026-12-10.md) | The concept checked against the code at `5c52fe08`, rule by rule: what is built, what changes, the rename's size, the work in order |
| [research.md](research.md) | How eleven other systems model agents, tasks and messaging; what the five harnesses can do with sessions; sources |

To see the prototype, serve the repository root and open the page:

```sh
python3 -m http.server 8766
# http://127.0.0.1:8766/docs/projects/persistent-agents/prototype/index.html
```

`plan.md` and the three checklists are written at stage 3, once the spec and the prototype are approved.

## Why

Today the only actor in a project besides the coordinator is the thread. A thread has a goal, runs, and ends. Nothing
outlives it except what it proposes to project memory, so there is no one to give a standing responsibility to
("you benchmark performance for this project", "you maintain this legacy system"), no one to send the next task of
the same kind to, and nowhere for what was learned doing the last one to stay.

The owner's model (2026-12-10) is wider than what the product pages describe:

- A project is anything you are working on, code or not. Its repository is its core and its lasting memory.
- A project and a worker are on two layers. The project is on the **agent layer**: how agents are grouped to do
  something. A worker is on the **infra layer**: where an agent is run. The broker is infra and decides nothing.
- No one collaboration pattern is enforced. The core of the product is that agents on different workers and
  different harnesses talk to each other in one language, and each knows who else exists and what each one's role is.
- The coordinator is the one agent that talks with you by default.

This project adds the missing object, the **agent**, and fits the thread, the run and the coordinator around it.

## Findings

Ours at `087759de`; H3, H4 and H9 corrected from the [code audit](audit_code_2026-12-10.md) at `5c52fe08`. Other systems' facts are cited in [research.md](research.md) (R1 to R12 are its findings).

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | There is no persistent agent. `Agent` on the wire is a harness and model setting; the acting unit is the thread, which has no role | `proto/protocol/v1/common.proto:415-427` (`Agent`), `:103-115` (`Thread`) | A standing responsibility has nowhere to live |
| H2 | Messaging between threads is built: list, describe, history, send (`notify`, `ask`, `steer`), spawn, wait | `docs/product/threads.md:250-262`; `project/sessions/` | The "one language" exists; it addresses threads, not agents |
| H3 | A thread can already start a thread, with limits: a chain at most 3 long, at most 8 open per starter. The limits count only `sessions_spawn`; the coordinator's `start_thread` and your New thread are not counted | `docs/product/threads.md:264-275`; [audit](audit_code_2026-12-10.md) | Spawning by others than the coordinator is a matter of permission, not of new machinery |
| H4 | The coordinator states needs and a pure function picks the worker. `prefer` only ranks. There is no hard pin, not even for schedules: a schedule's machine becomes `prefer`. The only hard filters by machine are the project's machine list and a harness setting's machine list | `project/schedules/tick.go:165-167`; `project/threads/place.go:66-69`; `docs/product/coordinator.md:97` | Matches the owner's two layers; a pin is new, small, and also fixes schedules |
| H5 | Project memory is files in the repository, one entry a file under `.zeus/memory/`. Threads propose, the coordinator reviews. Memory belongs to the project; no agent has notes of its own | `docs/product/coordinator.md:290-312` | The place and the writer for agent files exist; agent notes do not |
| H6 | Every run starts with a brief: the thread's title and goal, the tools, project memory, and a board of the other threads with their states | `docs/product/agents.md:244-248`; `docs/product/coordinator.md:314-318` | The carrier for role, roster and worker facts exists; the roster has no roles |
| H7 | A later message to a thread resumes its harness session on the same worker; on another worker it starts from the summary and checklist | `docs/product/agents.md:270-271`; `docs/product/threads.md:174-175` | Context carries inside one thread, never from one thread to the next |
| H8 | The coordinator is its own kind of thing: turns raised by wakes, one at a time a project, its own tool list, its host's tools off | `docs/product/coordinator.md:1-7`, `:140-160` | "An agent with a role and extra permissions" is a change of model, and its wake loop is the pattern for every agent's mailbox |
| H9 | Thread states assume a deliverable: `working`, `needs_you`, `review_ready`, `done`, `failed`, `paused`. The broker sets `review_ready` when a turn ends with outputs; the agent does not say it. Only you or the coordinator resolve or reopen, never a thread that started another | `project/threads/state.go:72-86` | The waiting moves to the agent; D10 needs the agent to say ready and any requester to accept |
| H10 | Four of the five harnesses can start a session from a copy of another (Claude Code, Codex, OpenCode, Grok Build); Gemini CLI cannot. A copy carries history, not files, and none is documented as portable across machines by default | [research.md](research.md#what-the-harnesses-can-do-with-sessions) | Carrying live context from thread to thread is possible on one worker and one harness only |
| H11 | Published evidence favors a lasting identity with written notes over a long-lived context, and warns against free-form agent networks and parallel writers | [research.md](research.md#findings) R2, R3, R5, R8 | Shapes D6, D7 and the defaults below |

## What stays

- The run: one process for one thread on one worker, at most one live per thread, with moves and checkpoints.
- Placement as a pure function of needs. The broker gains no judgment.
- The sessions tools and their trust rules: a message from an agent is never your word or an approval.
- The limits on threads starting threads (3 deep, 8 open).
- Project memory, its kinds and its review by the coordinator.
- Pull requests into the integration branch, merged by the coordinator; the default branch stays yours.
- One Inbox. Any agent may still put a question in it.

## Design

### The objects

```mermaid
flowchart TB
  you([You])
  subgraph agents [Agent layer: one project]
    coord[Coordinator: an agent with extra permissions]
    bench[Agent: benchmarker]
    maint[Agent: maintainer]
    t1[Thread: benchmark branch X]
    t2[Thread: benchmark branch Y]
    repo[(Repository: .zeus/agents and .zeus/memory)]
  end
  subgraph infra [Infra layer: workers]
    w1[Worker A]
    w2[Worker B]
  end
  you <-->|project chat| coord
  coord -->|opens a thread on| bench
  bench <-->|messages| maint
  bench --- t1
  bench --- t2
  bench -->|notes| repo
  t1 -.->|run| w1
  t2 -.->|run| w2
```

| Object | Lasts | What it is |
| --- | --- | --- |
| Agent | Until the coordinator, an agent granted `spawn`, or you end it | A name, a role, what it needs of a worker, permissions, its own notes, one mailbox |
| Coordinator | As long as the project | The agent whose mailbox is the project chat and who holds every permission by default |
| Thread | Until its goal is met | A request with a deliverable, addressed to an agent, from a requester (you, the coordinator, another agent, a schedule) |
| Run | One process | A thread executing on one worker. Unchanged |

An agent's state is derived, never set: **working** (it has a thread with a live run), **idle** (it has none; it
costs nothing) or **ended**. The standing agent of "maintain this legacy system" is an idle agent with a role: the
waiting is done by the agent, so no thread needs a state for waiting (H9).

### An agent is files in the repository

```
.zeus/agents/<name>/agent.md      front matter: name, needs, pin, permissions, harness and model if fixed; body: the role
.zeus/agents/<name>/notes/*.md    what the agent learned, one note a file
```

Written through the same state writer as `.zeus/memory/` (H5), on the integration branch. Creating the file is
spawning the agent; removing it ends the agent, and git keeps what it was. Only the agent writes its notes, which
avoids the lost updates other systems met with shared writable memory (R9). What everyone should know still goes to
project memory by `memory_propose`.

### A thread belongs to an agent

- A thread names its **agent** and its **requester**. The agent says when the goal is met (`review_ready`); the
  requester accepts (`done`) or reopens it. An agent does not have the last word on its own work.
- Each thread has its own run, session and working copy, as now. An agent with three open threads is three runs,
  possibly on three workers. One live session does not juggle tasks: that loses isolation, per-thread stop and move,
  and puts every task behind one worker (R2, R8).
- A thread with no agent is allowed and is exactly today's thread: a one-off does not need a role (D8).

### What a run starts with

The brief (H6) carries four parts, in this order:

1. **The thread**: goal and requester.
2. **The agent**: its role, permissions and notes (pinned and newest first, within a budget; the rest by search).
3. **The worker**: what the run is on right now: OS, hardware, apps, labels, description. Read live from the fleet,
   never copied into the role, so a role does not go stale when a machine changes.
4. **The roster**: the other agents with role in one line and state, beside the board of threads that exists.

So a thread knows its agent's role, and the role knows the worker in two ways: the role states what it **requires**
of a worker (`needs`, and `pin` when results only compare on one machine), and the run is told what the worker
**is**.

### Keeping what an agent learns

1. **Debrief.** When a thread reaches `review_ready`, its last turn writes what it learned to the agent's notes.
   This is the guarantee: it survives the worker, the harness and compaction, and other agents can read it.
2. **Continue the session, where it can be done.** A new thread of an agent may start from a copy of the agent's
   latest session when that session is on the worker chosen and the harness can fork (H10). This carries what was
   never written down. It is a later phase behind a spike (D7): the evidence says a fresh context with good notes
   often does better than a long one (R8), so it must earn its place by measurement.

### The mailbox

Every agent has one mailbox, addressed by the agent's name. `sessions_send` and `sessions_spawn` take an agent as
well as a thread:

| You send an agent | What happens |
| --- | --- |
| A request with a deliverable | A thread opens on that agent. The result comes back to the requester once |
| `ask` | Answered by the agent's mailbox turn; the asker waits as it does now |
| `notify` | Delivered at the next turn boundary of the agent's open threads; an idle agent gets a mailbox turn |

A **mailbox turn** is the coordinator's wake loop (H8) made general: one at a time per agent, short, and its brief
is answer, note it, or open a thread for yourself. Work never happens in the mailbox. The project chat is the
coordinator's mailbox, and your chat with any other agent is that agent's mailbox, so "you can talk to any agent,
the coordinator is the default" needs no second mechanism.

### Permissions

The coordinator is an agent whose `agent.md` holds every permission. Others hold none unless granted.

| Permission | Lets an agent |
| --- | --- |
| `spawn` | Create and end agents |
| `chat` | Be the default place you talk (one agent a project: the coordinator) |
| `memory` | Review proposals and write project memory |
| `merge` | Merge pull requests into the integration branch |
| `schedules` | Create and change schedules |
| A named command | Run one capability command without asking, such as restarting a service (D19); deleting data and secrets are never grantable (D20) |

Every agent may open a thread on another agent, message it, and ask you a question, within the limits that exist
(H3). A hierarchy is the coordinator granting `spawn` to a lead. A grant is a change to a file in the repository,
so it is visible and reviewable. No message carries a permission (R10).

### The coordinator's workspace (2026-12-10)

The coordinator runs like every other agent (D26): a worktree from the project's clone, a shell in the run's
sandbox, the git credential helper and the egress proxy. Its host no longer runs with its own tools off (H8); its
permissions are what set it apart. Its role's instructions say to hand task work to threads and to use git for
integrating (D27), a norm and not a block, so the chat's context stays small and work stays visible as threads.

- **`merge` covers the integration branch:** merging threads' pull requests, resolving conflicts there, and keeping
  it in step with the default branch.
- **A thread's pull request conflicts** (D28): the coordinator resolves a small, mechanical conflict itself in its
  worktree. One that needs an understanding of the change goes back to the thread that opened it, which merges the
  integration branch into its branch, resolves and pushes.
- **The integration pull request stays clean** (D29, D30): each time the default branch gets a commit the
  integration branch lacks, the broker wakes the coordinator, which merges the default branch into
  `zeus/integration` and pushes. It is never rebased: threads start from it. A conflict in that merge follows D28.
- **The default branch stays yours.** A coordinator that writes on the integration branch can land work there that
  no one else reviewed; you review it on its way to the default branch.

### Placement

A thread's needs are its agent's needs with the thread's own on top. `pin` is new: a hard filter to one worker,
given by the coordinator with a reason, which schedules lack too today: their machine is only a preference (H4). Everything else in
`project/placement` stays.

### Outside events

An outside event (a failing CI run, a webhook) is delivered to an agent's mailbox like a message, labeled as untrusted
outside input: it can wake a mailbox turn and lead the agent to open a thread, never carry a permission or an
approval. Which events, how they are subscribed to and how a sender is checked is the first open part of the plan.

### Running infrastructure

The first project that is not code (D18): the repository holds infrastructure as code, runbooks and an incident
log. Production servers are paired as full workers (D23), and the daemon on each reports health facts about its
computer (D21): services up or down, disk, memory, load. An agent subscribes to facts with conditions written in its
own files, and the broker only matches them (D22). Each incident is a thread that leaves an incident file, a
message to the team and a runbook improvement (D24).

Grants follow D19 and D20: a permission is a line in the agent's file, in force once a person approves it in the
Inbox; deleting data and touching secrets or keys always ask. Because agents may run on the servers themselves, that
rule holds for the actions that go through our tools, not for what a shell on the server can do
([infrastructure/security.md](../../product/infrastructure/security.md#threat-model)). Closing the Linux sandbox gap narrows it most.

### Flexible, with defaults

No pattern is built in, but the defaults are the ones the evidence supports (R3, R5, R12): the coordinator spawns,
requests flow from it, writers do not share a working copy, and the existing limits hold. There is no cap on agents
a project (D16), so the roster in each brief is cut to a budget (each agent's one-line role, working ones first) and
the rest is a `sessions_list` away; the coordinator's brief asks it to end agents that have been idle a long time. A project that wants a
hierarchy or peers asking peers gets it by grants and by agents opening threads on each other, not by a mode.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What is the coordinator | A separate kind of thing; an agent with a role and extra permissions | An agent with a role and extra permissions | | An agent with a role and extra permissions | Owner, 2026-12-10 |
| D2 | Who picks the worker | The coordinator picks; it states needs and may pin | Needs, and a pin when it has a reason | | Needs, and a pin when it has a reason | Owner, 2026-12-10 |
| D3 | Who talks with you | Everything through the coordinator; the coordinator by default and agents may ask directly | The second | | The coordinator by default; agents may ask you directly | Owner, 2026-12-10 |
| D4 | Agent and thread | One thing; two things | Two | | An agent lasts and has a role; a thread is temporary with a deliverable; an agent may hold several threads | Owner, 2026-12-10 |
| D5 | What knows what | | | | A thread knows its agent's role; a role knows the worker configuration | Owner, 2026-12-10 |
| D6 | How an agent's simultaneous threads run | One live session juggles them; each thread its own run | Each its own run | Each thread its own run | Owner, 2026-12-10 |
| D7 | How an agent keeps what it learned | Notes only; notes, plus continuing the agent's session where the harness can fork | Notes first; the session copy as a later phase after a spike that measures it | Notes first; the session copy as a later phase after a spike | Owner, 2026-12-10 |
| D8 | Must every thread have an agent | Yes, with a general agent for one-offs; no | No: a thread with no agent is today's thread | No: a thread with no agent is today's thread | Owner, 2026-12-10 |
| D9 | A message to an idle agent | Kept until its next thread; wakes a short mailbox turn | Wakes a mailbox turn | Wakes a short mailbox turn | Owner, 2026-12-10 |
| D10 | Who says a thread is done | The agent; the requester accepts | The requester accepts | The agent says ready; the requester accepts or reopens | Owner, 2026-12-10 |
| D11 | Who may create and end agents | Only the coordinator, always; a permission the coordinator holds and may grant | A permission it may grant, limits kept | A permission the coordinator holds and may grant; the existing limits hold | Owner, 2026-12-10 |
| D12 | How a role knows the worker | The role is bound to one worker; the role holds needs and an optional pin, facts come live | Needs and an optional pin, facts live | The role holds needs and an optional pin; the worker's facts come live to each run | Owner, 2026-12-10 |
| D13 | The name "Agent" in Settings, which means a harness and model setting today | Keep and call the new thing something else; rename the setting ("Harness") | Rename the setting; "agent" is the lasting one | Rename the setting to "Harness"; "agent" is the lasting one | Owner, 2026-12-10 |
| D14 | What the apps show | Threads only, the agent as a label; agents as named members of a project, each with its chat and threads | Named members; needs a prototype | Agents are named members of a project, each with its chat and threads; a prototype first | Owner, 2026-12-10 |
| D15 | Outside events (a failing CI run, a webhook) waking an agent | In this project; later | Later: messages and schedules wake agents here | In this project | Owner, 2026-12-10 |
| D16 | A limit on agents a project | None; a cap | A cap, since every brief carries the roster; the number is the owner's | No cap | Owner, 2026-12-10 |
| D17 | Where an agent's files live | `.zeus/agents/<name>/`; inside `.zeus/memory/` | `.zeus/agents/<name>/`, notes written only by the agent | `.zeus/agents/<name>/`, notes written only by the agent | Owner, 2026-12-10 |
| D18 | The first project that is not code | | | | Running infrastructure: infra as code, runbooks and an incident log in the repository | Owner, 2026-12-10 |
| D19 | How a dangerous permission is granted | The file is the truth; only a person edits it; the file, then a person approves | The file, then a person approves | | Written in the agent's file; in force only after a person approves it in the Inbox, so no agent grants itself rights | Owner, 2026-12-10 |
| D20 | What can never be granted | | | | Deleting data, and anything touching secrets or keys: they always ask a person | Owner, 2026-12-10 |
| D21 | Where the first outside events come from | Our own workers; monitoring tools; GitHub; chat | | | Our own workers: the daemon reports health facts about its computer | Owner, 2026-12-10 |
| D22 | Who decides a fact is worth waking an agent | The agent's runbook; fixed defaults in the daemon; a person in the app | The agent's runbook | | The agent subscribes with conditions in its files; the broker only matches | Owner, 2026-12-10 |
| D23 | Are the servers an infra agent maintains workers | Capability nodes; full workers; reached over SSH | Capability nodes, with a time-limited mode for an agent on the server | 80%: a terminal agent is the daemon's user on its computer, so D20 holds only for our own tools there | Full workers, agents may run on them; accepted that D20 holds only for actions through our tools | Owner, 2026-12-10 |
| D24 | What an incident leaves | | | | An incident file in the repository, a message to the team, and a pull request improving the runbook | Owner, 2026-12-10 |
| D25 | Who may reach another project | Every agent; only the coordinator | | | Only the coordinator. No other agent can find or message another project: other projects would dilute its context, and the coordinator carries across what matters | Owner, 2026-12-10 |
| D26 | Does the coordinator have a git workspace and the agent framework of its own? | No, tools only (as built, git-source-of-truth S5); yes, like every agent | Yes | 75%: follows from D1; S5 found git needs a shell, which an agent has | Yes, like every agent | Owner, 2026-12-10 |
| D27 | With a shell, does the coordinator still avoid task work? | A norm in its role; no limit | A norm in its role | 70%: the chat's context and visible threads | A norm in its role | Owner, 2026-12-10 |
| D28 | Who resolves a thread's pull request that conflicts with the integration branch? | The coordinator judges; always the coordinator; always the thread (as built) | The coordinator judges | 65%: small conflicts are cheaper to fix in place; a real one needs the change's author | The coordinator judges: small ones itself, the rest to the thread | Owner, 2026-12-10 |
| D29 | When does the coordinator bring the default branch into the integration branch? | Every time it moves; only on conflict | Every time it moves | 70%: threads start from current code and conflicts stay small | Every time it moves | Owner, 2026-12-10 |
| D30 | Merge or rebase the integration branch onto the default branch? | Merge; rebase | Merge | 85%: rebasing rewrites a branch threads started from | Merge | Owner, 2026-12-10 |

## Out of scope

- Agents that belong to a workspace or to more than one project.
- A2A or any wire protocol for agents outside our own workers ([research.md](research.md#findings) R7).
- Members of a workspace other than its owner: [team-workspaces](../team-workspaces/README.md).
- A project with more than one repository: a question for git-source-of-truth, not for this page.
