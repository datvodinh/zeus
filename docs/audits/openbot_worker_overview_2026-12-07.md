# OpenBot compared at the worker: overview, 2026-12-07

[OpenBot](https://github.com/nightly-labs/openbot) is an open-source desktop workspace that runs coding-agent CLIs
(Codex, Claude Code, Grok and a dozen more) as persistent teammates. It solves the problem our worker solves, from
the other side: one Electron app per machine that is the whole product, where we have many headless daemons driven by
a broker. This set compares the two at the **worker level only**: what happens on the machine that runs an agent.

**Scope.** In: starting and talking to agent CLIs, the tools they get, approvals, isolation, agent sign-ins on the
machine, screens and the browser, and the host process itself. Out: everything a broker or a team manages (projects,
the vault and Connections, workspaces, schedules and OpenBot's routines, memory, channels, billing, teams, CRM,
workflows), and both products' apps.

## The set

| Part | Covers |
| --- | --- |
| [Harnesses](openbot_worker_harnesses_2026-12-07.md) | Agents and transports, per-agent quirks, sessions, resume and handoff, stalls, steering, models and effort, subagents, tests |
| [Tools and approvals](openbot_worker_tools_2026-12-07.md) | The product's own tools and how they reach each CLI, outside MCP servers, questions, permission requests |
| [Isolation and sign-ins](openbot_worker_isolation_2026-12-07.md) | Files, network, the OS user and environment, agent homes, sign-ins and keys, local attack surface |
| [Screens and the browser](openbot_worker_screens_2026-12-07.md) | Computer use, watching and driving from another device, browser control |
| [The host process](openbot_worker_runtime_2026-12-07.md) | Process model, connecting, crash recovery, updates, state, moving work, machine reporting |

## How it was gathered

- **Ours:** commit `2011f41d` on `main`, clean tree, read on a MacBook (macOS 26.4, arm64, Go 1.27.3). Code was read
  under `services/cmd/daemon`, `services/internal/daemon`, `services/internal/harness` and `sidecars/sandbox`;
  `docs/product/agents.md`, `machines.md`, `security.md` and `docs/engineering/gaps.md` for orientation. Where the
  docs and the code disagree, the code is reported.
- **OpenBot:** commit `4866e0dd332c824311011e09376ad838bd3bbf08` (6 December 2026, release v0.85.0), read file by file
  through the GitHub API (`gh api repos/nightly-labs/openbot/contents/...?ref=...`): their `docs/architecture/`
  pages and the `src/backend`, `src/main` and `packages/contracts` files each part names. GitHub code search hit its
  rate limit once; the [isolation part](openbot_worker_isolation_2026-12-07.md#how-it-was-gathered) says which
  searches did not run.
- Five readers worked in parallel, one per topic on OpenBot and one across our worker, each told to cite a file for
  every claim. Claims that looked surprising were checked again by hand: `turn/steer` is absent from `services/`,
  Claude Code starts from `os.Environ()` (`claudecode.go`), and the spool is in memory (`spool/spool.go`).
- Nothing was run. Neither product's agents, screens or updates were exercised; every finding is from code and docs.

## Summary

| | Ours | OpenBot |
| --- | --- | --- |
| Shape | Many headless daemons, a broker places each thread | One Electron app per machine, the source of truth for its agents |
| Agents | Claude Code, Codex, 3 over ACP, our computer-use loop, scripts | Claude Code (Agent SDK), Codex, 10 over ACP plus custom ones, Pi, Muse |
| Turn handling | Interrupt and resend; no stall watchdog; effort never set | Native steering for most; stall and loop limits per CLI; effort set |
| Tools | 22 on one MCP server for every CLI; no outside MCP servers | More than 100, three delivery paths, a search tool; outside MCP servers with OAuth |
| Approvals | Every call through the broker's policy; fails closed | Full access by default; Ask first and Workspace only on request; no timer |
| Isolation | Network: a proxy per run, enforced on Linux. Files: open | Files: confined at the workspace level (macOS for most CLIs). Network: open |
| Screens | A Linux container desktop per run; the real screen on Linux X11 | The person's real desktop on macOS, Windows and Linux; a browser for agents; a real remote desktop |
| Host process | Signed updates with rollback; work moves between machines at each turn end; spool in memory, no service | Staged updates; crash reconciliation with each CLI's history; systemd and a watchdog on servers; moves by copy only |

## What stands out

Where we are ahead:

- Work moves live between machines, at every turn end, by checkpoint.
- Every tool call is decided by one policy and fails closed; OpenBot approves by default.
- Network egress is decided per host and enforced on Linux; OpenBot does not control the network.
- An agent's desktop is its own container, away from the person's windows and sign-ins.
- Updates are signed with our own key and roll back by themselves.

Where OpenBot is ahead, roughly in the order a user would feel it:

1. **Turns that hang or loop are stopped** ([harnesses](openbot_worker_harnesses_2026-12-07.md#turns)). Ours run until
   a person stops them.
2. **Messages steer a running turn** instead of interrupting it, for most CLIs.
3. **File writes are confined**, and an agent can never rewrite its own settings or hooks
   ([isolation](openbot_worker_isolation_2026-12-07.md#files)). Ours can write anywhere the person can.
4. **The host survives crashes and reboots** ([host process](openbot_worker_runtime_2026-12-07.md#surviving-a-crash)).
   Our spool is in memory and nothing restarts the daemon.
5. **Many more agents**, through one ACP client with a hook record per agent and custom agents added by command.
6. **Computer use on macOS and Windows**, a browser for agents, and remote desktop built for driving
   ([screens](openbot_worker_screens_2026-12-07.md)).
7. **A canary against new CLI releases** every 6 hours; our harness tests only ever see fakes.

## Our docs that disagree with our code

Found on the way, not part of the comparison. Each belongs in the page or in
[gaps.md](../engineering/gaps.md), not here:

- `docs/product/agents.md` names Codex `turn/steer`; nothing in `services/` calls it. Codex steering is interrupt, then
  send (`runner/run.go`, `input`).
- `daemon/spool/doc.go` says events are buffered on disk; they are in memory (gaps.md already says so).
- `daemon/keystore/doc.go` says the machine key is in the OS keystore; it is a file (gaps.md already says so).
