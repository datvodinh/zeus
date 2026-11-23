# Week 0 checks (2026-11-23)

Recorded on the build server. Recordings live in `proto/testdata/<harness>/<case>/` with paths and account details scrubbed;
the e2e fake harness replays them instead of paid model calls.

## Claude Code 2.1.329

- `claude -p --output-format stream-json --verbose --include-partial-messages` works. Lines: `system/init` (session id,
  model, tools), `stream_event` (Anthropic SSE: `content_block_delta` text/thinking/input_json), `assistant` (complete
  blocks: text, thinking, tool_use), `user` (tool_result), `rate_limit_event` (`rate_limit_info.status`, `resetsAt`,
  `rateLimitType`, `unifiedWindows.*.utilization`), `system/status`, `system/task_summary`, `system/post_turn_summary`,
  `result` (cost, usage, `permission_denials`, `terminal_reason`).
- `--input-format stream-json` keeps one process open across turns: each stdin line `{"type":"user","message":{...}}`
  starts a turn and ends with its own `result`. This is how the daemon steers a running thread.
- PreToolUse command hooks receive `{hook_event_name, tool_name, tool_input, tool_use_id, session_id, cwd, ...}` on stdin
  and answer `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow|deny","permissionDecisionReason":...}}`.
  A deny reaches the model as a tool_result error `PreToolUse:Bash hook error: <reason>` and is listed in
  `result.permission_denials`. Hook `timeout` is configurable (set 1800 s so a run can wait on the Inbox).
- Workers must run with `--strict-mcp-config --mcp-config <file>`; otherwise the account's claude.ai connectors load.

## Codex 0.166.0 (`codex app-server`)

- JSON-RPC over stdio: `initialize` -> `thread/start {cwd, approvalPolicy, sandbox}` -> `turn/start {threadId, input}`.
  Notifications: `turn/started`, `item/started|completed` (userMessage, agentMessage, reasoning, commandExecution,
  fileChange), `item/agentMessage/delta`, `item/commandExecution/outputDelta`, `turn/plan/updated`, `turn/diff/updated`,
  `thread/tokenUsage/updated`, `account/rateLimits/updated`, `turn/completed`. `turn/steer` and `turn/interrupt` exist.
- Approvals arrive as server requests `item/commandExecution/requestApproval` / `item/fileChange/requestApproval`; the
  client answers `{"decision":"accept"|"decline"|"acceptForSession"}`. Verified accept and decline.
- The user's `~/.codex` config and hooks load unless `CODEX_HOME` points at a per-run directory.
- Full protocol schema: `codex app-server generate-json-schema --out <dir>`.

## OpenCode 1.14.33 (`opencode acp`)

- ACP handshake works (`initialize`, `session/new` returns `configOptions` including the model list). Not recorded end to
  end: the free tier needs OpenCode >= 1.18 and the configured OpenAI key has no credit. Blocked on the user.

## Gemini CLI, Grok Build

- Not installed on the server and no login. Open questions stay as in the architecture page.

## Cua (cua-sandbox 0.10.2, cua CLI 0.31.0)

- `Sandbox.ephemeral(Image.linux(), kind="container", runtime="runc")` boots `ghcr.io/trycua/linux:24.04` (XFCE,
  1280x800) in ~108 s on first pull. `screenshot()`, `mouse.click/scroll/drag`, `keyboard.type/keypress` and
  `shell.run` all work. gVisor is not installed, so `runc` is used. Telemetry is on by default: the sidecar sets
  `CUA_TELEMETRY=0`.
- `get_display_url()` gives a local viewer URL; it is only reachable on the machine, so the live screen goes through the
  daemon (`screen.frame` over the socket, LiveKit later).
