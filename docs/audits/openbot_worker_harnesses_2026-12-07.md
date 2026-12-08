# OpenBot compared at the worker: harnesses, 2026-12-07

Part of a set that compares how our worker runs agents with how OpenBot does; the
[overview](openbot_worker_overview_2026-12-07.md) has the scope, the method and the summary. This part covers the
layer that starts an agent CLI, talks to it, and turns its output into events: our `services/internal/harness` and
`services/internal/daemon/runner`, their `src/backend/*-client.ts` and `src/backend/agent/`.

**Result.** Both put one interface over every agent and one shared ACP client under many agents. OpenBot's interface
is the Codex app-server protocol itself, which every other client emulates; ours is a small Go interface. OpenBot runs
four times as many agents, steers every one of them natively, and watches every turn for stalls and loops. We have no
stall watchdog, no effort setting, and no steering beyond interrupt and resend.

## How it was gathered

See the [overview](openbot_worker_overview_2026-12-07.md#how-it-was-gathered). Ours at `2011f41d`, theirs at
`4866e0dd` (v0.85.0). Paths in the "Ours" columns are under `services/internal/`; paths in the "OpenBot" columns are
in their repository.

## The shape

| | Ours | OpenBot |
| --- | --- | --- |
| Interface | `harness.Spec` in, `harness.Process` out (`Items`, `Send`, `SetModel`, `Interrupt`, `Kill`, `Wait`); adapters register by name (`harness/harness.go`) | `AgentClient` (`src/backend/agent-client.ts`): `request`, `notify`, `respond`, with Codex app-server methods and events (`thread/start`, `turn/start`, `turn/steer`, `item/*`). Codex passes through; Claude, ACP, Pi and Muse emulate it (`ClaudeAgentClient.request`) |
| Event model | Our own items: message, thought, `ToolCall` with a category, `Usage`, `TurnEnd`, `Other` | Codex-shaped notifications and `ThreadItem` (`src/backend/agent/thread-items.ts`) |
| Coalescing | Message and thought chunks every 100 ms (`claudecode/mapper.go`, `acp/mapper.go`) | `DeltaBuffer`: every 100 ms or 8 KB, saved every 1 s (`src/backend/agent/delta-buffer.ts`) |
| Where it runs | The daemon on a worker; the runner owns one run per assigned session | Inside the Electron main process of the desktop app or server (`src/backend`) |

## Agents and transports

| Agent | Ours | OpenBot |
| --- | --- | --- |
| Claude Code | `claude -p` with stream-json in and out, parsed by us (`adapters/claudecode`) | The Claude Agent SDK (`query`) with its own process spawner (`src/backend/claude-client.ts`) |
| Codex | `codex app-server` (`adapters/codex`) | `codex app-server --listen stdio://` (`src/backend/app-server-client.ts`) |
| Grok Build | ACP, `grok agent --no-leader stdio` | ACP plus xAI extensions (`_x.ai/interject`, `_x.ai/auth/info`), `grok --permission-mode default agent stdio` (`src/backend/grok-client.ts`) |
| Gemini CLI | ACP, `gemini --acp` | Through Antigravity over ACP (`acp-flavor-antigravity.ts`) |
| OpenCode | ACP, `opencode acp` | ACP, `opencode acp` (`acp-flavor-opencode.ts`) |
| Other ACP agents | None | Cursor, Cline, Kimi, Devin, Copilot, Mistral, Hermes; custom agents with Goose, Qwen Code and Oh My Pi as presets (`provider-drivers.ts`, `packages/contracts/src/acp-agent-presets.ts`) |
| Other protocols | None | Pi RPC (`pi --mode rpc`, also for key-only providers such as DeepSeek and OpenRouter), Muse (`@muse-code/sdk`) |
| Our own loop | `computer-use`: a Messages API loop with the computer toolset, in the daemon (`adapters/computeruse`); `script`: `sh -c` under the sandbox (`adapters/script`) | None: computer use is a tool every agent gets ([screens](openbot_worker_screens_2026-12-07.md)) |

Per-agent differences live in a table in both. Ours, `acp/quirks/quirks.go`, holds the binary, arguments, home,
sign-in and keys for three agents. Theirs, `AcpFlavor` in `src/backend/acp-flavor.ts`, is a record of about 80 optional
hooks: how a lost session shows, how to steer, stall limits, which tools are subagents, which chunks are noise, how a
failure reads. A custom agent gets a flavor from its executable's name (`customAgentFlavor`), and a new one is checked
by starting it and calling `initialize` (`src/backend/acp-agent-check.ts`).

## Sessions

| | Ours | OpenBot |
| --- | --- | --- |
| Processes | One process per session across turns, every adapter | Codex: one app-server for all threads. ACP: one process per agent with sessions multiplexed over it, one per session only where the flavor asks (`#sessionProcesses`). Claude and Pi: one per thread |
| Idle | Closed 10 minutes after the last turn (`runner/run.go`, `armIdle`) | `IdleThreadPool` releases a thread after 5 minutes (`src/backend/idle-thread-pool.ts`) |
| Resume | Claude `--resume` (the session file is copied into place first, `runner/claudehome.go`); Codex `thread/resume`; ACP `session/load` when advertised. The broker asks for it only on the same machine and harness (`project/threads/place.go`) | Codex `thread/resume`; ACP `session/resume` or `session/load`; Claude SDK `resume`. A missing session is replaced at once (`isMissingProviderSessionError`, `src/backend/agent/thread-lifecycle.ts`) |
| When resume fails | A new session, silently. The next prompt carries "Earlier in this thread" with the thread's summary and checklist (`project/threads/state.go`) | A handoff: up to 32,000 characters of recent messages, older messages and work steps (`src/backend/agent/handoff-history.ts`), written to disk first and reloaded after a crash |
| Kill | Process group: `SIGKILL` on Unix, `taskkill /T /F` on Windows (`harness/procgroup`) | `SIGTERM` to the group, `SIGKILL` 2 s later, every group killed on quit (`src/backend/provider-process-group.ts`, `windows-process-tree.ts`) |

## Turns

| | Ours | OpenBot |
| --- | --- | --- |
| Stall watchdog | None. Adapters time out at start (2 minutes); ACP `session/prompt` runs on `context.Background()` | ACP: 5 minutes of silence (60 while compacting, none while waiting on the person), then cancel; 3 minutes to the first update; a turn that repeats a step 8 times or a failing tool 5 times is stopped. Codex: 15 minutes a turn, 60 an open tool. Claude: 15 and 60. Time the machine slept is not counted |
| Cancel | Claude `interrupt` control request, Codex `turn/interrupt`, ACP `session/cancel` | The same, plus a confirm and close if the stop is ignored (Claude, 10 s) and per-flavor "cancel locally then resume" |
| A message during a turn | Claude Code queues it; Codex and ACP: interrupt, then send (`runner/run.go`, `input`). `docs/product/agents.md` names Codex `turn/steer`, which the code does not call | Steer by default (`DEFAULT_BUSY_MESSAGE_MODE`), or queue. Native steering for Codex (`turn/steer`), Pi, Grok (`_x.ai/interject`), OpenCode (`_session/steering`), Claude (a user message, `priority: "now"`); others queue. A steer nobody read is put back (`restoreUnsteered`) |
| Models | Listed: Claude `initialize`, Codex `model/list`, ACP `session/new`. Switched: Claude `set_model`, Codex at the next `turn/start`, ACP `session/set_config_option` | Listed and switched the same ways, plus Pi `set_model` |
| Effort | Listed (`ModelInfo.efforts`) but never set: no field on `Spec` or the run | Set: Claude `effortLevel`, ACP the `thought_level` config option, Pi `set_thinking_level` |
| Subagents | Our own `sessions_spawn` tool, a new thread placed by the broker, depth and count limits there (`project/sessions/spawn.go`). Claude Code's `Task` and `Agent` tools are allowed and not shown | Each agent's own subagents are recognised and shown as cards (`src/backend/agent/subagent-updates.ts`: Claude `Agent`/`Task`, Codex `spawnAgent`, Cline, Hermes, Kimi, OpenCode child sessions). Their own parallel work is `start_task`, up to 8 open |
| Background work | Not handled | Claude background tasks wake the agent for a turn of its own when they end (`wakesAfterBackgroundWork`) |

## Tests

| | Ours | OpenBot |
| --- | --- | --- |
| Fakes | Fake Claude, Codex and ACP CLIs under `e2e/go/fakes`, driven through a paired daemon | 60 fake agents under `scripts/provider-fakes/`; 602 `scripts/*-e2e.ts`, 173 named after a provider |
| Real CLIs | Never run in tests | `provider-live-e2e.yml` runs one real turn on Codex, Claude and Gemini by hand; `provider-cli-canary.yml` runs the newest CLIs every 6 hours and opens an issue when one breaks |
| Property or unit tests | `claudecode/mcpconfig_prop_test.go`, `codex/config_prop_test.go`, `runner/*_prop_test.go` | 59 `*.test.ts` in `src/backend`, mostly migrations; none seen for the clients |

## Differences that matter to us

1. **No stall watchdog.** A turn whose CLI goes quiet, or loops on one tool, holds its run until a person stops it.
   OpenBot found the limits it uses (5 and 15 minutes, 8 repeats) the hard way; they are a starting point.
2. **Steering is interrupt and resend for Codex and every ACP agent.** The interrupted turn's partial work is lost to
   the model's context unless the CLI kept it. Our own page says Codex steers; the code does not.
3. **Effort is listed and dropped.** A picker can show efforts that no run will use.
4. **A failed resume loses the conversation** down to the thread summary. OpenBot carries 32,000 characters of it.
5. **No canary against new CLI versions.** Every harness test uses a fake; a CLI release that changes its output is
   found by a person.
6. **Their single-protocol design** (every client speaks Codex app-server) made steering, stalls and handoff one
   implementation each. Ours has the same features per adapter, three times.

## Not checked

- How the Claude Agent SDK talks to the CLI underneath OpenBot's client (inferred, not read).
- The 5,059-line `src/backend/agent/turn-lifecycle.ts`, read only through their docs.
- Whether our ACP adapter would run their other agents (Cursor, Cline, Kimi) unchanged; none was tried.
