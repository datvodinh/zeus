# Usage and control: research

How OpenBot reads, keeps and shows the usage of agent subscriptions and keys, for the [spec](README.md). Read on
2026-12-10 at OpenBot `main` `60b95dd0` (v0.87.0, 2026-12-09), from its source and architecture docs. Nothing was run.
Paths are OpenBot's at that commit.

## Two kinds of data, kept apart

OpenBot keeps **plan meters** (live, per provider account: share used and reset time of each window; never stored)
apart from **usage analytics** (token and cost records in SQLite, by agent, session, turn, provider, model and day)
(`docs/architecture/analytics.md:218`).

## Where readings come from

| Provider | Windows | Tokens and cost |
| --- | --- | --- |
| Claude | The Agent SDK's experimental usage call (5-hour, weekly, and the Sonnet-only weekly window for Sonnet) and the stream's `rate_limit_event` (`src/backend/claude-client.ts:1548-1563`, `:2871-2884`, `:4305-4325`) | `modelUsage` with `costUSD`; context from `context_usage` (`src/backend/agent/usage-collection.ts:57-87`) |
| Codex | App-server `account/rateLimits/read` and `account/rateLimits/updated`, with a credits flag (`src/backend/agent/account-usage.ts:26-96`) | `thread/tokenUsage/updated` (`usage-collection.ts:35-55`) |
| ACP agents | | `usage_update`: context used and size, cost in USD (`src/backend/acp-client.ts:3759-3774`) |
| Others | Provider APIs (Cursor, OpenCode, Kimi); Gemini through the Antigravity CLI's `/usage`, abandoned if that run turns out billed (`src/backend/antigravity-usage.ts:37`, `:123`) | |

Reads are cached for 4 minutes and back off 5, 10, 20, 40 minutes up to an hour after a failure, because Claude's
endpoint answers 429 (`src/backend/agent/usage-read-gate.ts`). Where a provider reports no cost, it estimates one
from a bundled price table with its sources and an effective date (`src/backend/agent/usage-pricing.ts:3-7`). It does
not parse the CLIs' local logs.

## What it shows

- Settings > Providers: a row per account ("5-hour 40% left, resets 2h 10m"), with optional pace lines
  (`packages/team-client/src/plan-limits.ts:93`); a ring meter on the rail.
- A context meter per conversation (`packages/ui/src/features/conversation/ContextUsage.tsx:88`).
- A Usage page: 7, 30 or 90 days or a range; tokens or cost by provider; daily, model, agent and skill tables
  (`packages/ui/src/features/usage/AgentUsageReport.tsx`).
- At a limit: "Usage limit reached" or "Using credits" in the composer, a waiting line in the chat, and a desktop
  notification (`src/main/desktop-notifications.ts:57`). No warning before the limit was found (a guess from a search
  of the code and its strings).

## What it does at a limit

- Holds an agent's turns until the reset, checking every 15 minutes (`src/backend/agent/usage-limit-gate.ts:11-15`).
- Switches to backup models at a limit, a spending limit or a provider error, and back after the reset
  (`docs/architecture/agents.md:1136-1146`), or asks the person which model to use.

## Several accounts

Up to 100 accounts a provider, each in its own config folder, kept in `provider-accounts.json` with the pools
(`src/backend/agent/provider-account-store.ts:20-55`). A pool picks an account per turn
(`src/backend/agent/provider-account-pool.ts`): fill first (until 85% of a window of 24 hours or less, 95% of a
longer one) or spread (by room left, moving only for 1.25 times more). Gemini is never pooled, since Google may
suspend accounts switched automatically (`docs/architecture/providers.md:1241-1244`).

## Storage

SQLite tables `agent_usage_records` (tokens, estimated cost and its price basis), `agent_usage_checkpoints` and
`agent_usage_activity` (`src/backend/migrations/0015-agent-usage.ts:7-39`), kept until the agent is deleted. Plan
meters are in memory only.

## Compared with ours

| | OpenBot | Ours at `fe11785c` |
| --- | --- | --- |
| Meters | Per account, every window, per model group | Per harness and kind of sign-in |
| Readings | SDK, app-server, ACP, provider APIs; paced | What runs report (`UsageReport`) |
| History | A record per turn; charts by day, provider, model, agent | Spend today only |
| Estimated cost | Dated price table | None |
| Context meter | Yes | No |
| Several accounts | Pools, fill first or spread | One sign-in a harness a worker |
| Warnings | At the limit | A thread's pause text |
| Spend cap | None | $20 a day on API-key runs |
| At a limit | Hold, backup model, or ask | Pause until the reset |
