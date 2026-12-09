# Persistent agents: research

Sources for the [spec](README.md). Gathered on 2026-12-10 from each project's own documentation and engineering
posts. Nothing was run and no source code was read. A cell marked * rests on a search summary, not on a page read in
full, and is a guess until checked.

## How other systems model agents, tasks and messaging

| System | Does an agent outlive a task | Task and agent | Roles and roster | Messaging | Who spawns | Memory | Failures they document |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Claude Code subagents | An instance per call, resumable by name within the session | The agent is the task | A definition file; no roster | A final report to the parent; a message to a named agent | Any agent, 3 deep, 20 at once | An optional memory folder per role | No inherited history |
| Claude Code agent teams (experimental) | A named teammate lives for the lead's session | A separate shared task list with dependencies | From the definition; the roster is a members file | A file mailbox per agent; direct message by name | The lead only | The shared project context | Stale task status blocks dependents; same-file overwrites; the lead finishes early |
| A2A v1.0 | Out of scope: an agent is a server at a URL | The task is first-class, with states such as input-required | An Agent Card of skills; no registry API | Request and response, streaming, push | Out of scope | Out of scope | A finished task takes no more messages |
| Letta | Yes: a persistent server object | One agent, many conversations; identity and memory shared, history apart | No roster; tags* | Async and wait-for-reply tools* | Developer or user | Per-agent memory backed by git; shared blocks now discouraged | Last writer wins on shared blocks; lossy compaction |
| Microsoft Agent Framework 1.0 | The agent is configuration; state is in a session | The session is the thread | Fixed in workflow code | Sequential, concurrent, handoff, group chat, a manager | Developer | Session state | Sessions not portable across agent settings |
| CrewAI | An object per crew | The task is a separate object | Role, goal, backstory; coworkers addressed by role | Delegate work to, or ask a question of, a coworker | Developer | Optional | Delegation loops |
| LangGraph | A graph node; state in a checkpointer* | The thread is state | Fixed in the graph | A handoff is a state change; subagents are tools | Developer | Checkpointer and store* | The supervisor library is no longer recommended |
| OpenAI Agents SDK, Codex | SDK: configuration only. Codex: agent threads until closed | The thread is the agent | Codex roles in files | A handoff tool passing the history; Codex spawn, message, wait, close* | The parent | Not covered on the pages read | More tokens; write conflicts |
| Gas Town | Yes for the standing roles; workers have "persistent identity, ephemeral sessions" | Work is an item on the agent's hook | Fixed roles with addresses | Durable mail and a throwaway nudge; groups, queues, channels | The Mayor, a daemon, a person | State in git worktrees and work items | Mail pollutes history; duplicate escalations; stuck agents hard to see past 20 to 30 |
| Devin, Cursor | Sessions, not persistent agents | The session is the task | A coordinator and children, or planners and workers | Devin: the manager messages children. Cursor: one handoff up, no cross-talk | The coordinator or planner | Playbooks, a scratchpad | See R2 to R4 |

Not verified: AutoGen itself (only its successor's pages were read); Factory, Amp and OpenHands (search summaries
only; all three look like an orchestrator with subagents and no persistent agent).

## Findings

| # | Finding | Source |
| --- | --- | --- |
| R1 | An agent as an identity with separate threads has precedent. Letta: "One agent can have many conversations, and every conversation uses the same agent identity and long-term memory." Gas Town's workers have the same shape. Neither documents simultaneous threads on one live context | [Letta conversations](https://docs.letta.com/concepts/conversations), [Gas Town overview](https://github.com/gastownhall/gastown/blob/main/docs/overview.md) |
| R2 | Parallel writers remain the unsupported case. Cognition (April 2026): multi-agent works "where agents contribute intelligence while writes stay single-threaded" | [Cognition](https://cognition.com/blog/multi-agents-working) |
| R3 | No enforced pattern is the riskiest choice. Cursor's flat self-coordination failed: "Twenty agents would slow down to the effective throughput of two or three". Its final design is planners and workers that do not talk to each other | [Cursor, scaling agents](https://cursor.com/blog/scaling-agents), [self-driving codebases](https://cursor.com/blog/self-driving-codebases) |
| R4 | Agents do not talk upward or sideways by default. "Agents assume they share state with their children when they don't"; "The open problems are all communication problems." A mailbox does not make agents use it | [Cognition](https://cognition.com/blog/multi-agents-working) |
| R5 | Multi-agent wins on breadth that can be split and loses on sequential work. Anthropic: +90.2% on its research evaluation at about 15 times the tokens of a chat, and a poor fit for most coding. Google and MIT: +80.8% on tasks that split, -70.0% on sequential planning | [Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system), [arXiv 2512.08296](https://arxiv.org/abs/2512.08296) |
| R6 | Split durable and throwaway messages. Gas Town: default to the nudge; use mail only when the message must outlive the recipient's session, after durable mail produced about 120 commits a day and duplicate escalations | [Gas Town mail protocol](https://github.com/gastownhall/gastown/blob/main/docs/design/mail-protocol.md) |
| R7 | A2A fits a task, not an agent. It has a task lifecycle and cards, but no registry API and nothing on spawning, memory or mailboxes. No evidence that coding harnesses speak it | [A2A specification](https://a2a-protocol.org/latest/specification/), [discovery](https://a2a-protocol.org/latest/topics/agent-discovery/) |
| R8 | A lasting identity should not mean a lasting context. Chroma, 18 models: "performance consistently degrades with increasing input length". Anthropic: compaction can lose "subtle but critical context". Cursor still needs "periodic fresh starts" | [Chroma](https://www.trychroma.com/research/context-rot), [Anthropic](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents) |
| R9 | Shared writable memory needs one owner. Letta: concurrent rewrites lead "to lost updates"; it no longer recommends shared blocks and moved to per-agent memory backed by git | [Letta shared memory](https://docs.letta.com/guides/agents/multi-agent-shared-memory) |
| R10 | A message from an agent must never carry authority. Claude Code treats a peer message as untrusted and throttles loops; neither it nor Codex gives a spawned agent permissions of its own | [Claude Code cross-session messaging](https://code.claude.com/docs/en/cross-session-messaging), [agent teams](https://code.claude.com/docs/en/agent-teams) |
| R11 | Standing role agents are fragile across model versions. Yegge (August 2026): Gas Town "fell apart at the seams" on a new model and "took too much elbow grease to keep it running" | [Yegge](https://yegge.ai/essays/the-shape-of-things-to-come/) |
| R12 | Only the coordinator spawning is the norm: Claude Code teams (the lead), Devin (the manager), Gas Town (the Mayor or a daemon) | [Claude Code agent teams](https://code.claude.com/docs/en/agent-teams) |

## What the harnesses can do with sessions

Driven without a person (headless, SDK or protocol). "Not found" means the docs did not say.

| | Claude Code | Codex | OpenCode v2 | Gemini CLI | Grok Build |
| --- | --- | --- | --- | --- | --- |
| Resume by id | `--resume`, SDK `resume` | `codex exec resume`, app-server `thread/resume` | `run --session`, ACP `session/load` | `-r`, ACP `loadSession` | `-r` |
| Where a session is kept | A JSONL file per session under `~/.claude/projects/` | JSONL under `$CODEX_HOME/sessions/` and an index | SQLite under `~/.local/share/opencode/` | `~/.gemini/tmp/<project>/chats/`, 30 days | Under `~/.grok`; path not found |
| Portable to another machine | By copying the file or a session-store adapter; the folder path must match | Not documented | `session export` and `import` | Export mentioned; flag not found | Not documented |
| Start from a copy of a session | `--resume X --fork-session`, SDK `forkSession` | `codex exec fork`, app-server `thread/fork` | `POST /api/session/{id}/fork`, ACP `session/fork` | None | `-r X --fork-session` |
| Own worktrees for parallel sessions | `--worktree` | `--worktree` (not with `resume`) | `POST /api/worktree` | `--worktree`, experimental | `--worktree` |
| Give a session a role | `--append-system-prompt`, agent files | `AGENTS.md`, `developer_instructions`; per-thread not found | `AGENTS.md`, agent files, session instructions (experimental) | `GEMINI.md`; no append flag found | `--rules`, rule and persona files |
| Its own memory between sessions | Files the agent writes, per project and per agent role | Generated in the background, not written by the agent | None found | Markdown memory files | Exists; path and format not documented |
| Internal tasks seen and stopped from outside | Yes: task events, `stopTask` | Seen as child threads; per-task stop not documented | Child sessions; experimental job cancel | Not found | Not documented outside the terminal |
| When the context fills | Auto-compact, a hook before it that can add instructions | Auto-compact, hooks | Auto-compact, events | Auto-compress; its hook cannot block | Auto-compact, hooks |

ACP itself: `session/new`, `session/load`, `session/resume`, `session/list`, `session/close` and `session/delete`
are stable, as is a `systemPrompt` at session setup. `session/fork` is still a proposal; the adapters for Claude
Code and Codex and OpenCode are listed as shipping it. A client can only cancel a child session.

Three facts that differ from what our pages assume, to check against
[harness-adapters](../harness-adapters/README.md): Codex has removed its MCP server mode, and its app-server is the
only protocol surface; OpenCode's docs describe a v2 with a new REST surface; the Gemini CLI docs carry a notice that
it was replaced by Antigravity CLI on 2026-06-18, which was not researched.

What this means for the spec:

- A fork copies history, never files, and is tied to one harness and in practice one worker. It can only be an
  extra on top of notes (D7).
- A harness's own memory differs on all five, and on Codex the agent cannot write it. Agent notes have to be ours,
  in the repository, and reach every harness through the brief.
- Tasks a harness runs inside one session can be stopped from outside on Claude Code only. A thread that we show,
  stop and move must be a session of its own (D6).

## Sources read

- Claude Code: [headless](https://code.claude.com/docs/en/headless), [sessions](https://code.claude.com/docs/en/agent-sdk/sessions),
  [session storage](https://code.claude.com/docs/en/agent-sdk/session-storage), [worktrees](https://code.claude.com/docs/en/worktrees),
  [memory](https://code.claude.com/docs/en/memory), [hooks](https://code.claude.com/docs/en/hooks),
  [subagents](https://code.claude.com/docs/en/agent-sdk/subagents)
- Codex: [non-interactive mode](https://learn.chatgpt.com/docs/non-interactive-mode), [app-server](https://learn.chatgpt.com/docs/app-server),
  [subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents), [memories](https://learn.chatgpt.com/docs/customization/memories),
  [worktrees](https://learn.chatgpt.com/docs/environments/git-worktrees)
- OpenCode: [server](https://opencode.ai/docs/server/), [ACP](https://opencode.ai/docs/cli/acp/), [agents](https://opencode.ai/docs/agents/),
  [compaction](https://opencode.ai/docs/compaction/)
- Gemini CLI: [sessions](https://geminicli.com/docs/cli/session-management/), [ACP mode](https://geminicli.com/docs/cli/acp-mode),
  [worktrees](https://geminicli.com/docs/cli/git-worktrees), [memory](https://geminicli.com/docs/tools/memory)
- Grok Build: [sessions](https://docs.grok.com/build/features/sessions), [worktrees](https://docs.grok.com/build/features/worktrees),
  [subagents](https://docs.grok.com/build/features/subagents), [reference](https://docs.grok.com/build/cli/reference)
- ACP: [session setup](https://agentclientprotocol.com/protocol/v1/session-setup), [session fork proposal](https://agentclientprotocol.com/rfds/session-fork),
  [subagents](https://agentclientprotocol.com/protocol/v1/subagents)
