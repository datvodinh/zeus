# Usage and control

> Status, 2026-12-10: Designing. Why, findings, research and the design written; all 15 questions answered; no
> prototype yet; nothing built.
> Scope: `proto/` (meters per account, usage records), `project/` (records, placement at a limit, pools),
> `worker/daemon` (readings, several sign-ins of one harness), `shared/db`, the apps (Settings > Usage, a context
> meter, notifications); contract change: yes; migration: yes (usage records, meters per account).
> Plan: not written yet (stage 3, after the spec is approved).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [research.md](research.md) | How OpenBot reads, keeps and shows usage, at `60b95dd0`, compared with ours |

`plan.md` and the three checklists are written at stage 3, once the spec is approved and every question answered.

## Why

Teams run agents mostly on coding-agent subscriptions (Claude Max, ChatGPT Pro and the like): a flat fee, limited by
the provider's 5-hour and weekly windows. With schedules, agents that start others and no cap on agents, use grows by
itself, and a team needs to see who and what used its windows.

The owner's rule (2026-12-10): **monitor, do not limit.** The product shows usage; it does not budget or cap a
team's credit. It follows OpenBot's usage model instead of inventing one, adding a warning before a limit, which
OpenBot lacks. What it does at a provider's own limit is keep work moving, not stop it.

## Findings

Ours at `fe11785c`; OpenBot's in [research.md](research.md).

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | One meter per harness and kind of sign-in (`<harness>:subscription`, `<harness>:api_key`): utilization, window, reset and spend today. Two Claude subscriptions on two workers are one meter | `docs/product/agents.md:147-155` | A team cannot see which account is full |
| H2 | No history: spend today only; no tokens or cost per turn, project, agent or model | `docs/product/agents.md:150-152` | No answer to "who used our window" |
| H3 | A $20 daily cap stops placing API-key runs | `docs/product/agents.md:152-153` | A credit limit, against the owner's rule |
| H4 | At a limit the thread pauses until the reset; nothing is tried in its place | `docs/product/agents.md:161-166` | Work stops for hours while other harnesses have room |
| H5 | A parallel cap of 3 turns at once per subscription | `docs/product/agents.md:157-160` | Keeps a subscription from being rate-limited by bursts; not a credit limit |
| H6 | A meter lives where the project's records are. The broker adds up those of all computers for the apps (2026-12-28) | [harnesses.md](../../product/infrastructure/harnesses.md#usage-meters) | None any more: the apps show all of it |
| H7 | A sign-in is made on its worker and never copied; one sign-in of a harness a worker | `docs/product/agents.md:75-95` | Several accounts on one worker need a folder each |
| H8 | OpenBot keeps live plan meters apart from stored usage records, reads windows from what runs report plus a paced read, rotates pools of accounts, and switches to a backup model at a limit; it warns only once the limit is hit | [research.md](research.md) | The model to follow, plus one addition |

## What stays

- The broker holds no model credential; sign-ins stay on each worker.
- The parallel cap per subscription (D4).
- Usage of a provider is never read by sending a billed prompt.

## Design

### Meters: live, per account

A meter is one **account**: a harness and the identity it is signed in as (the email or account id the CLI
reports), not a harness. Two Claude subscriptions are two meters; one subscription signed in on two workers is one.
Each meter has every window the provider reports (5-hour, weekly, a per-model weekly window), the share used, the
reset time and, where reported, whether credits are in use.

Readings come from what runs already report: Claude's `rate_limit_event`, Codex's `account/rateLimits/updated`, ACP
`usage_update`. An account with no run gets a paced read, at most every 4 minutes, backing off to an hour after a
failure, and never by a prompt that is billed. Meters are live, not stored, and reach the apps on the `fleet` stream
wherever the project is held (H6).

### Records: stored, per turn

Each turn leaves one usage record: thread, project, agent, harness, model, account, worker, tokens (input, output,
cache), and cost. Cost is what the provider reports, or an **estimate** from a dated price table bundled with the
broker, marked as an estimate in every view, blank when the price is unknown. Records are kept as long as the
project (D7).

### What people see

- **Settings > Usage**: a row per account, "40% left, resets in 2 h 10 min", with a pace line (time left in the
  window against share left); below, 7, 30 and 90-day charts of tokens and estimated cost by project, agent, model
  and harness.
- **A context meter** on each thread: how full the run's context is.
- **Notifications** at 80% of a window and at its reset, to the members who use that account (D8). Nothing stops
  at 80%.
- The coordinator can read the same meters and records (`usage`) to answer "what used our Claude this week".

### At a provider's limit: a backup

When a run's turn ends at a limit, the thread moves to a **backup**: another account of the same harness that has
room (a pool, below), else another harness the thread may use. It goes back after the reset. A move to another
harness starts a new session from the thread's summary and checklist, and in the agent design the agent's role and
notes, so each switch costs some live context (D2). When nothing has room, the thread waits for the reset as today.

### Pools of accounts

Several accounts of one provider form a pool. A worker can hold several sign-ins of one harness, each in its own
folder, and placement picks one per turn: **fill first** (one account until it nears its limit: 85% of a window of
24 hours or less, 95% of a longer one) or **spread** (by room left; move only when another account has 1.25 times
more). Gemini is never pooled: Google may suspend accounts switched automatically. Pools are built with the rest of
this project, not held for a terms check (D14); pooling people's personal subscriptions may still be outside a
provider's terms, which the team using it weighs.

### Our own limits

The $20 daily spend cap goes (D4): spend is shown, not capped. The parallel cap stays: it is not a credit limit but
keeps bursts from tripping a provider's rate limit.

### Wakes and switches

From the same brainstorm. It was for lasting agents ([persistent-agents](../persistent-agents/README.md), dropped on
2026-12-24); now an agent is there for its thread, so to pause one is to pause its thread:

- A fact that repeats unchanged does not wake an agent again until it changes or clears; facts and messages that
  arrive within a minute wake it once, together (D10, D11).
- A person can always **stop everything** in the workspace at once (every run killed, every agent paused), **pause
  a worker** (nothing new placed there), and **pause one agent** (it neither wakes nor starts threads; its grants and
  notes stay) (D12).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Limit or monitor | Budgets per project; monitor only | | | Monitor only, after OpenBot's model; replaces the budgets, window shares, pause at a budget, `urgent` grant and people-first order decided earlier the same day | Owner, 2026-12-10 |
| D2 | At a provider's limit | Pause until the reset; a backup model; ask a person | Pause | 60%: a switch costs live context twice | A backup model or account, back after the reset | Owner, 2026-12-10 |
| D3 | Several accounts of one provider | A meter each; pools; one account a provider | A meter each, no rotation | 60%: provider terms | Pools with fill first or spread, as OpenBot; Gemini never | Owner, 2026-12-10 |
| D4 | Our own limits | Drop the spend cap; drop both; keep both | Drop the spend cap, keep the parallel cap | | Drop the $20 spend cap; keep the parallel cap | Owner, 2026-12-10 |
| D5 | What a meter is | Per harness; per account | Per account | | Per account | Owner, 2026-12-10 |
| D6 | What is stored | Nothing; a record per turn | A record per turn | | A record per turn | Owner, 2026-12-10 |
| D7 | How long records are kept | As long as the project; 90 days; 13 months | As long as the project | | As long as the project | Owner, 2026-12-10 |
| D8 | Warnings | At the limit only; at a threshold and the reset | 80% and the reset | | 80% and the reset, notifications only | Owner, 2026-12-10 |
| D9 | What runs on | Subscriptions; API keys; both | | | Mostly subscriptions | Owner, 2026-12-10 |
| D10 | A fact that repeats | Wakes each time; only when it changes | | | Only when it changes or clears | Owner, 2026-12-10 |
| D11 | A burst of facts | Each wakes; batched in a minute; batched plus a wake limit | Batched in a minute | | Batched in a minute | Owner, 2026-12-10 |
| D12 | Switches a person always has | Pause a project; pause an agent; stop everything; pause a worker | | | Stop everything, pause a worker, pause one agent | Owner, 2026-12-10 |
| D13 | Estimated cost | None; from a dated price table | From a dated price table, marked as an estimate | | From a dated price table, marked as an estimate | Owner, 2026-12-10 |
| D14 | When pools are built | With the rest; after checking each provider's terms | After the terms check, with a switch per provider | 70%: consumer plans are sold to one person; terms not checked yet | With the rest of usage, not after a terms check | Owner, 2026-12-10 |
| D15 | Who gets the 80% notification | Every member; the members who use that account; owners | The members who use that account | 60%: product shape; depends on team-workspaces | The members who use that account | Owner, 2026-12-10 |

## Out of scope

- Budgets, quotas and caps on credit (D1).
- Billing for the product itself.
