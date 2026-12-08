# OpenBot compared at the worker: tools and approvals, 2026-12-07

Part of a set that compares how our worker runs agents with how OpenBot does; the
[overview](openbot_worker_overview_2026-12-07.md) has the scope, the method and the summary. This part covers the
tools the product gives an agent, how they reach each CLI, questions to the person, and how a CLI's permission
request is answered: our `daemon/mcp`, `daemon/hook` and `daemon/runner/tools.go`, their `src/backend/openbot-tools.ts`,
`local-mcp-bridge.ts`, MCP gateway and approval code.

**Result.** We give every agent one MCP server of 22 tools over stdio, and send every other tool call to the broker's
policy, which fails closed. OpenBot gives more than 100 tools in three different ways (Codex dynamic tools, an in-process
SDK server for Claude, a loopback HTTP MCP bridge for the rest) behind a search tool, lets the person and the agent add
their own MCP servers, and approves everything by default (Full access).

## How it was gathered

See the [overview](openbot_worker_overview_2026-12-07.md#how-it-was-gathered). Ours at `2011f41d`, theirs at
`4866e0dd` (v0.85.0). The tool policy's own rules on our side live in the broker and are out of scope; only what the
worker does with an answer is here.

## The product's own tools

| | Ours | OpenBot |
| --- | --- | --- |
| How many | 22 (`daemon/mcp/tools.go`): thread (`message_coordinator`, `react`, `ask_user`, `post_progress`, `report_output`, `open_pull_request`), `capability_call`, six `sessions_*`, three `memory_*`, `state_get`, five `computer_*` | More than 100 (`OPENBOT_TOOL_DEFINITIONS`) plus about 35 browser tools: messaging teammates and tasks, channels, outside chats, questions and cards, routines, waits, memory, history, SQLite data, files and media, sites, profiles, skills, MCP servers, API keys |
| What the model sees | All of them | 18 direct tools and 7 browser tools; the rest through `tool_search`, `tool_describe` and `tool_call` (`src/backend/agent/tool-catalog.ts`). `web_search` is dropped for CLIs that have their own |
| Codex | Our server in the `mcp_servers` config override (`codex.go`, `config`) | App-server **dynamic tools**, called as `item/tool/call`. A fingerprint of tools, MCP servers, access and instructions is kept per session (`provider-toolsets/`); a change replaces the session with a history handoff |
| Claude | Our server through `--strict-mcp-config`; the account's own connectors never load (`claudecode/mcpconfig.go`) | Two in-process SDK MCP servers, `openbot` and `openbot_browser`, always loaded (`createSdkMcpServer`) |
| ACP and others | Our server over stdio in `session/new`, over HTTP only where the agent offers it (`acp.go`, `mcpServers`) | `LocalMcpBridge`: streamable HTTP on `127.0.0.1`, a random port, a 32-byte bearer token per namespace; a call goes to the thread the token or `_meta` names, else fails when several threads are mid-turn |
| Long calls | `ask_user` waits 2 minutes, then returns pending | Progress every 20 s, or the call detaches after 45 s |
| How a call reaches the product | `daemon mcp` sends it to the run's unix socket (`ad-<run>.sock`); the daemon handles it or forwards it to the broker as `AgentToolCall` (`runner/tools.go`) | In the same process |

## MCP servers the person adds

| | Ours | OpenBot |
| --- | --- | --- |
| Allowed | No. "Only our MCP server, never the account's own connectors" (`claudecode/mcpconfig.go`, `codex.go`) | Yes: stdio or HTTP, stored in SQLite (`src/backend/mcp-server-store.ts`), shared by every agent or limited to some, by member role |
| Agents can add them | Not applicable | Yes, with `save_mcp_server` and four more tools; each change waits for an approval, which Full access answers at once |
| Sign-in | Not applicable | OAuth with dynamic client registration (`src/backend/mcp-oauth-provider.ts`); a loopback proxy adds the sign-in, so the CLI only sees the proxy's URL (`mcp-oauth-proxy.ts`) |
| Secrets in them | Not applicable | Values of env, headers and URL queries masked in logs and in what the model sees (`src/backend/mcp-redaction.ts`) |
| Per CLI | Not applicable | Claude, ACP, Codex (placeholders written into the person's `config.toml`, the real entries per thread), Pi (a generated extension), Cursor (its disabled list edited). Stdio servers are relayed over loopback HTTP where a CLI cannot run them (`src/backend/mcp-stdio-relay.ts`) |

Outside services reach our agents another way: Connections, leased by the broker, and the egress proxy.

## Questions to the person

| | Ours | OpenBot |
| --- | --- | --- |
| Tool | `ask_user` for every harness, 1 to 4 questions; Claude Code's own `AskUserQuestion` is disallowed (`--disallowedTools`) | `ask_user` (1 to 3 questions, secret answers allowed) and `ask_ui` (a card of up to 4 buttons). Claude keeps its own `AskUserQuestion`, caught in `canUseTool` |
| Waiting | 2 minutes; then "pending", and the answer arrives later as the person's message | 10 minutes; then the question detaches with the same rule ("the answer arrives as the user's next message"). A secret question never detaches |

## Permission requests

| | Ours | OpenBot |
| --- | --- | --- |
| Levels | None on the worker; the broker's policy decides Allow, Deny or Ask per call | Workspace only, Ask first, Full access (`agentPermissionLevel`). **Default: Full access**, every request approved without a person (`defaultAutoApprove: true`). Claude agents have no Ask first |
| Claude | Our PreToolUse hook on every tool (`daemon hook`, 1800 s), CLI in `bypassPermissions`. Our own MCP tools, `TodoWrite`, `Task` and `Agent` pass without a question (`hook.Ours`) | `canUseTool` allows every tool except questions, plans and, at the workspace level, writes outside the roots |
| Codex | `approvalPolicy: "untrusted"`, `danger-full-access`; command and file-change requests asked; any other request refused (`codex.go`, `request`) | `untrusted` for Ask first, else `on-request`; `workspace-write` at the workspace level; command, file-change and permission requests |
| ACP | `session/request_permission` asked; file and terminal requests refused | `session/request_permission` mapped by tool kind to command, file or permission; bridge calls allowed without a card when the CLI is confined |
| Their own tools | Not asked, except computer actions for the computer-use agent | Some always ask (`delete_workflow`), some only the owner may answer (`delete_agent`) |
| Who answers | The person in the Inbox; unattended scheduled runs are refused (`RefuseUnattended`) | The owner; members with `chat` on the agent; local scripts as a non-owner, who cannot answer owner-only requests |
| No answer | Denied: a broker error, a lost connection, an unreachable socket ("approval service is unreachable") or 30 minutes without an answer (`ApprovalTTL`) | Declined when the turn stops or the CLI stops waiting; there is no timer, so a request can wait indefinitely |

## Differences that matter to us

1. **Default posture.** Every tool call of ours that is not our own goes through a policy; theirs are approved unless
   the person picks a stricter level. Ours fails closed on every path read. Theirs waits without a timer.
2. **No outside MCP servers.** It keeps the agent's tool surface to what we wrote, at the cost of every integration an
   MCP server would bring. Their OAuth proxy, which keeps a server's sign-in out of the CLI, is the part that fits our
   model if we ever allow them.
3. **One delivery path versus three.** Ours is simpler and the same for every CLI. Theirs uses each CLI's native path,
   which avoids Claude's tool search hiding our tools and lets Codex treat them as first-class, but costs a session
   replacement whenever the tool set changes.
4. **Tool search.** With 22 tools we show everything. If ours grow, their two tiers (a few direct, the rest searched)
   is the pattern; their docs note that Claude often fails to load a tool hidden behind its own tool search, which is
   why they mark theirs `alwaysLoad`.
5. **Computer actions** are the one class of our own tools a policy sees, and only for one harness
   ([screens](openbot_worker_screens_2026-12-07.md)).

## Not checked

- Where OpenBot keeps MCP OAuth tokens, and whether they are encrypted.
- Whether Codex in Ask first asks per call for OpenBot's dynamic tools.
- What the Claude CLI does when our 1800 s hook timeout lapses.
