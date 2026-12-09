# Harness adapters: research

Sources for the [spec](README.md). Gathered on 2026-12-09 by reading each project's source at the commit named, plus
the [OpenBot audit of 2026-12-07](../../audits/openbot_worker_harnesses_2026-12-07.md). Nothing was run. Claims not
checked in source are marked as guesses.

## What was read

| Project | What it is | Commit or version |
| --- | --- | --- |
| [OpenBot](https://github.com/nightly-labs/openbot) | Electron workspace that runs about 15 agent CLIs | audit at `4866e0dd` (v0.85.0); rechecked at `7557ec8d` (2026-12-09) |
| [Vibe Kanban](https://github.com/BloopAI/vibe-kanban) (VK) | Kanban board that runs agents per task, Rust `executors` crate | `09576b3e65` |
| [Happy](https://github.com/slopus/happy) | Mobile and remote control of Claude Code and Codex, `packages/happy-cli` | `98000013dc` |
| [emdash](https://github.com/generalaction/emdash) | Desktop app running about 40 agents, ACP for all | `6ccbecee0e` |
| [Sculptor](https://github.com/imbue-ai/sculptor) | Imbue's agent workspace, hardened Claude process manager | `363de3a829` |
| [agentapi](https://github.com/coder/agentapi) | HTTP API over agent CLIs by terminal emulation. **Archived** | `7c468d5b25` |
| [ACP](https://github.com/agentclientprotocol/agent-client-protocol) | The Agent Client Protocol spec | `3d12a9dc`; `schema-v1.36.1`, `schema-v2.0.0-beta.5` |
| [claude-agent-acp](https://github.com/agentclientprotocol/claude-agent-acp), [codex-acp](https://github.com/agentclientprotocol/codex-acp) | ACP adapters for Claude Code and Codex, moved from Zed to the ACP org | v0.116.0 (`06f79a85`), v2.13.0 (`0c4a5880`) |
| [ACP registry](https://github.com/agentclientprotocol/registry), [Goose](https://github.com/aaif-goose/goose) | Agents that speak ACP; Goose as server and client | `4baf7ff0`, `20a5a9ec` |
| Claude Agent SDK | `@anthropic-ai/claude-agent-sdk` `sdk.d.ts`; [Python SDK](https://github.com/anthropics/claude-agent-sdk-python) | 0.3.337 (Claude Code 2.1.337); Python `57b4e4be` |
| [Codex](https://github.com/openai/codex) | `codex-rs/app-server-protocol` | `34368316` (rust-v0.175.0) |

Left out: Crystal (no push since 2026-02), claude-squad (terminal multiplexing, the agentapi approach), Omnara (seems to
have become its own agent platform; a guess from its folders).

## The field at a glance

| | Ours | OpenBot | VK | Happy | emdash | Sculptor |
| --- | --- | --- | --- | --- | --- | --- |
| Common interface | `harness.Adapter` / `Process` (Go) | `AgentClient`: the Codex app-server protocol, which every other client emulates | `StandardCodingAgentExecutor` trait | `AgentBackend` | a declarative plugin record per agent | `Harness` and `Agent` classes |
| Canonical events | our own `protocol.v1` | Codex `ThreadItem` | own `NormalizedEntry`, sent as JSON patches | own union with Codex shapes | ACP | own message classes |
| Claude Code | stream-json + control | Agent SDK | stream-json + control | Agent SDK (+ PTY mode) | via claude-agent-acp | stream-json + control |
| Codex | app-server | app-server | app-server | app-server | via codex-acp | terminal only |
| Others | ACP (3) | ACP (~12), Pi, Muse | ACP, OpenCode HTTP | ACP | ACP (~40) | PTY with hooks, Pi |
| Message during a turn | interrupt + send | native steer per agent | queue (one; dropped if the turn failed) | queue | queue | queue (removable) |
| Stall watchdog | none | yes, per agent, sleep-aware, loop detection | none found | interrupt grace 3 s, then restart and resume | none found | start and shutdown deadlines only |
| Failed resume | new session, summary only | handoff of 32,000 characters | none found | starts fresh, tells the person | replaced only if the session had no history, else an error | session id reused only once validated |
| Effort | listed, not set | set | set per executor | set, sticky per message | ACP config option | set (Claude default `xhigh`) |
| Real-CLI tests | none | live e2e by hand; canary every 6 h | test that checks the pinned CLI versions | opt-in integration tests | `release-canary.yml` (not read) | fake Claude only |

Paths for each cell are in the sections below and in the audit.

## OpenBot, rechecked

At `7557ec8d`, 289 commits after the audit:

- **Stall limits** (`src/backend/acp-client.ts:190-194`, `app-server-client.ts:75-78`, `claude-client.ts:531-535`):
  ACP turn 5 min and compaction 60 min; Grok 12 min and an open tool 30 min; Kimi 12 min; Mistral 13 min (new on
  2026-12-07); Codex turn 15 min, open item 60 min, retrying 25 min; Claude turn 15 min, tools or compaction 60 min;
  checks every 60 s. Whether "turn" counts silence or the whole turn was not settled (spec D3).
- **Steering:** Codex `turn/steer`; Grok `_x.ai/interject`; OpenCode and custom ACP agents `_session/steering` when
  `initialize` advertises `_meta.steering.supported` (a `promptRequired` answer counts as failure); Devin and
  Antigravity a second prompt behind a capability check (`acp-flavor.ts:671`).
- **Claude steering changed on 2026-12-08** (`claude-client.ts:2536-2595`): with tools running it first moves
  foreground subagents to the background, then sends the steer with no priority (`next`); with no tools, or while
  the model thinks, `now`; while the model writes its reply, the steer is held.
- **Handoff** (`agent/handoff-history.ts:7-13`): 32,000 characters: 24,000 recent, 4,000 older, 2,000 steps, 2,000
  header; 8,000 for a routine handoff. Unchanged.
- **Canary** (`.github/workflows/provider-cli-canary.yml`): cron `17 */6 * * *`; installs each provider's newest CLI
  and runs conformance cases against a fake model on loopback with no account; a failing version goes into
  `provider-runtime-blocklist.json`; an issue opens on the second failure in a row and closes after a pass.

## Other open-source tools

**Vibe Kanban** (`crates/executors/src/executors/mod.rs:311-399`). Each follow-up is a new process: Claude gets
`--resume` and `--resume-session-at` to cut history at a message (which lets a person edit an earlier message),
Codex `thread_fork` (`claude.rs:371-376`, `codex.rs:606-617`). One queued message per session, run after the turn
and dropped if the turn failed (`services/src/services/queued_message.rs`). Pins each CLI's npm version and tests the
pin against the protocol crate (`codex.rs:775-790`). A `Capabilities` enum (`SessionFork`, `ContextUsage`) is the
same idea as our optional interfaces.

**Happy** (`packages/happy-cli/src/agent/core/AgentBackend.ts:24-170`). The one tool besides OpenBot that recovers
a stuck turn: interrupt, 3 s grace, force-restart `app-server`, resume the thread, and tell the person whether it came
back (`codex/runCodex.ts:432-446`, `codexAppServerClient.ts:1038-1059`); every RPC has a timeout. Model and effort can
change on any message and stay (`runCodex.ts:277-334`). Sets `CLAUDE_CODE_ENTRYPOINT` so its sessions show in
`claude --resume` (`claude/sdk/query.ts:58-66`). Integration tests against a real `codex` (≥ 0.153.0) on `PATH`.

**emdash** (`packages/plugins/src/agents/impl/`). ACP for every agent, Claude and Codex through the bundled ACP
adapters, Grok through xAI's native `grok agent stdio`. A declarative capability record per agent (`sessions:
resumable`, `models: selectable`). Its resume rule is worth copying: a lost session is replaced silently only if it
had no history; otherwise it is an error the person sees
(`core/src/runtimes/acp/node/runtime/session-materializer.ts:166-181`). Many property and randomized tests.

**Sculptor** (`sculptor/interfaces/agents/harness.py:57-252`). Claude over raw stream-json like ours. A session id
is reused only after it is validated from a state file (`claude_code_sdk/process_manager.py:629-718`); an interrupt
falls back to SIGTERM on the process group (`:500-512`). `FakeClaude` writes JSONL and session files like the real
CLI (`agents/testing/fake_claude.py`).

**agentapi** scrapes a terminal: a screen is "stable" after 2 s without change, and a message is refused while it is
not. It is archived, and the approach loses tool structure; listed only to rule it out.

**Takeaways.** ACP is becoming the common shape for agents beyond Claude and Codex, while Claude's control protocol
and Codex's app-server stay the richer native paths. No open-source tool besides OpenBot steers natively; they queue
or interrupt. Only OpenBot and Happy recover a stuck turn. Pinning and testing CLI versions (VK), a canary against new
releases (OpenBot) and opt-in real-CLI tests (Happy) are the three ways seen to catch CLI changes.

## ACP

- **Two lines.** v1 is stable at 1.36.1; v2 is 2.0.0-beta.5 with its RFDs in preview (`schema/v1/Cargo.toml`,
  `schema/v2/Cargo.toml`).
- **v1 stable:** `session/new`, `load`, `resume`, `prompt`, `cancel`, `set_mode`, `set_config_option`, `list`,
  `delete`, `close`; plans; `subagent_update` (stable since 1.34.0); `usage_update` (`used`, `size`, `cost`);
  permissions, terminals, slash commands, MCP over stdio, HTTP and SSE. `session/fork` is unstable;
  `session/set_model` was **removed** on 2026-06-01, and a model is a config option. Config categories include
  `thought_level`, so effort is standard, as a hint (`docs/rfds/updates.mdx:483`, `schema.json`).
- **Per-turn token counts** are unstable only (`PromptResponse.usage`; RFD `end-turn-token-usage` is a draft).
- **v2:** `session/load` and `set_mode` go; resume replays from a cursor; a `session/prompt` while work runs is
  allowed and answers when the message is inserted; the end of a turn is a `state_update` to idle
  (`docs/rfds/v2/prompt.mdx`).
- **Steering is not standard.** v2 leaves it "to a later RFD" (`v2/prompt.mdx:88,371`). The live proposal is PR #1261
  (`delivery: "steer" | "queue"` on `session/prompt`, open, updated 2026-12-08). In practice both claude-agent-acp
  and codex-acp offer the extension `_session/steering`, advertised in `initialize` `_meta.steering.supported`, with
  outcomes `injected`, `startedNewTurn` or `promptRequired` (`src/v1/steering.ts`); codex-acp maps it to
  `turn/steer`.
- **Adapters:** claude-agent-acp cancels with `query.interrupt()` and forces the turn to cancelled after 30 s if the
  SDK hangs (`src/v1/acp-agent.ts:549-558`); effort is a `thought_level` option applied with
  `applyFlagSettings({effortLevel})` (`src/session-effort.ts`). codex-acp retries `turn/interrupt` with backoff
  (`src/CodexAcpServer.ts:440-468`) and cannot resume a session on another model provider. Both lose some fidelity:
  no model on `usage_update`, and JetBrains-specific `_meta` for what ACP lacks.
- **Who speaks it:** the registry probe of 2026-12-08 found 43 agents, 42 of which initialize
  (`.protocol-matrix/latest.md`): Gemini CLI, OpenCode, Goose, Kimi, Grok Build (xAI's own), Cursor, Copilot CLI,
  Junie, Qwen Code, Mistral Vibe, Cline and more. Goose is both a server (`goose acp`) and a client of other ACP
  agents (`crates/goose/src/acp/provider.rs`). Clients: Zed, JetBrains, Emacs, VS Code, Neovim plugins and others.
- **SDKs:** official Rust, TypeScript, Python, Kotlin and Java; no official Go SDK. `coder/acp-go-sdk` (v0.20.0)
  targets 1.34.1.

## Vendor control surfaces

**Claude Code over stream-json** (Agent SDK `sdk.d.ts` 0.3.337, Claude Code 2.1.337):

- Control requests: `interrupt`, `set_model`, `apply_flag_settings` (with `effortLevel`: low to max),
  `set_permission_mode`, `list_models`, `mcp_status` and the other MCP calls, `background_tasks`, `stop_task`,
  `get_task_output`, `cancel_async_message` (drop a queued message), `get_context_usage`, `rewind_files`.
- A user message has `priority`: `next` (default; read inside the turn after running tools finish), `later` (held
  for a new turn), `now` (interrupts; with `origin: {kind: "human"}` since 2.1.286 it first moves running work to the
  background and reads the message in the same turn). `shouldQuery: false` adds context without a turn.
- Effort: `effort` low, medium, high, xhigh, max; `thinking` adaptive, enabled with a budget, or disabled. The `init`
  message reports the effort in use.
- Sessions: `resume`, `forkSession`, `resumeSessionAt` (cut at a message), stored under
  `$CLAUDE_CONFIG_DIR/projects/<cwd>/<id>.jsonl`; subagent transcripts beside them.
- Background work: `task_started`, `task_progress`, `task_updated`, `task_notification` system messages; subagent
  messages carry `agent_id`. 35 hook events.

**Codex app-server** (rust-v0.175.0, `codex-rs/app-server-protocol`):

- `turn/start` takes `model`, `effort` and `summary`, each sticky for later turns.
- `turn/steer` takes `threadId`, `input` and a required `expectedTurnId`; `turn/interrupt` takes `threadId` and
  `turnId`. Whether a steer waits for running tools is not in the types (not verified).
- `thread/start`, `resume` and `fork` are stable; `turn/settings/update` (effort or model mid-turn) and a server-side
  queue (`thread/queue/*`) are experimental, behind `capabilities.experimentalApi`.
- Effort values: none, minimal, low, medium (default), high, xhigh, max, and newer ones (`ultra`, `persistent`) whose
  meaning was not checked.

## Not verified

- What OpenBot's "turn" limit counts (silence or wall time), and why it changed its Claude steering on 2026-12-08.
- Whether Gemini CLI and OpenCode steer, or report usage, beyond what they advertise in `initialize`.
- Whether Go's monotonic timers skip sleep on every platform we ship (macOS, Linux, Windows); a spike in the plan.
- Whether emdash's `release-canary.yml` runs real CLIs, and whether Happy's real-CLI tests run in CI.
- Absence claims (no stall watchdog in VK, emdash, Sculptor; no native steering outside OpenBot) come from searching
  the source, not from reading every file.
