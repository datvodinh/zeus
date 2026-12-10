# Harness adapters, state of the art

> Status, 2026-12-10: Designing. Findings and the proposed design are written and all 12 questions answered;
> nothing built.
> Scope: `worker/daemon` (harness, runner), `project/` (threads: effort, handoff), `proto/`, `e2e/go` (fakes,
> conformance), `.github/workflows` (canary), the apps if D6 adds an effort picker; contract change: yes (effort on a
> run, a `stalled` turn end, steer outcomes); migration: likely (a thread's effort), settled in the plan.
> Plan: not written yet (stage 3, after the spec is approved).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [research.md](research.md) | OpenBot, five other open-source tools, the ACP ecosystem and the vendors' own control surfaces, with sources |

`plan.md` and the three checklists are written at stage 3, once the spec is approved and every question answered.

## Why

The adapter layer (`worker/daemon/harness`) is what turns Claude Code, Codex, Gemini CLI, OpenCode and Grok Build into
one stream of `protocol.v1` events. Its interface is small and clean, but the [OpenBot audit of
2026-12-07](../../audits/openbot_worker_harnesses_2026-12-07.md) and the wider comparison in
[research.md](research.md) show it falls behind where the work is hardest: a turn that hangs holds its run until a
person notices; a message sent during a turn throws the turn away; a reasoning effort a person can see listed is
never used; a failed resume loses the conversation; and a new CLI release that changes its output is found by a
person, not a test.

The goal is a layer that is at least as good as the best open-source tool on each of those, without giving up what
ours does better (a small interface of our own, adapters that cannot reach daemon code, one process group a session,
native transports for Claude and Codex).

## Findings

Ours at `710e419a`. Paths are under `worker/daemon/` unless named otherwise. Other projects' facts are cited in
[research.md](research.md).

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | Nothing watches a running turn. The runner only ranges over `Items()`; the ACP prompt runs on `context.Background()`. The only timeouts are at start (1 to 2 minutes) and the 10-minute idle close after a turn ends | `runner/run.go:88-118`, `harness/adapters/acp/acp.go:295`, `codex/codex.go:155`, `runner/run.go:204-211` | A CLI that goes quiet, loops on one tool or waits forever on a dead MCP server holds its run, its desktop and its sign-in slot until a person stops it |
| H2 | A steer is interrupt, then send, for every harness. Codex and ACP queue a message sent during a turn inside the adapter; Claude Code gets it on stdin | `runner/run.go:213-256` (`input`), `codex/codex.go:265-275`, `acp/acp.go:276-287`, `claudecode/claudecode.go:147-154` | The interrupted turn's partial work is lost to the model unless the CLI kept it. All three vendors now steer natively ([research](research.md#vendor-control-surfaces)) |
| H3 | `docs/product/agents.md` says Codex uses `turn/steer`; no code calls it | `docs/product/agents.md:49`; `grep -rn turn/steer worker/` is empty | The product page is wrong today |
| H4 | Effort is listed and dropped: `ModelInfo.efforts` reaches the broker, but neither `harness.Spec` nor the run assignment has an effort, and no app shows one | `proto/protocol/v1/logins.proto:23-25`, `harness/harness.go:13-48`, `proto/protocol/v1/runs.proto:18-19` | Every run uses the CLI's default effort |
| H5 | When a resume fails, the run starts a new session and says so in `RunAccept.restore_error`; the thread's next prompt carries only its summary and checklist | `runner/run.go:96-98`; `project/threads/state.go` (from the audit, lines not re-read) | The agent loses the conversation down to a summary |
| H6 | An interrupt is fire and forget: nothing checks that the turn stopped, and nothing escalates if it did not | `claudecode/claudecode.go:167-175`, `runner/run.go:214-221` | A CLI that ignores the interrupt keeps working while the thread shows it stopped |
| H7 | The queue of messages sent during a turn is written twice (Codex, ACP) and differently a third time (Claude Code's own) | as H2 | Steering, stalls and handoff would each be built three times if added per adapter, the cost the audit names |
| H8 | Every harness test drives a fake CLI (`e2e/go/fakes/{claude,codex,acp}`); no workflow runs a real CLI or pins the versions we support | `.github/workflows/` has `ci`, `release`, `apple`, `desktop`, `testflight`, `cache-cleanup` | A CLI release that changes its output reaches users before we see it |
| H9 | ACP covers three agents, each a hand-written quirk entry; the ACP registry lists 43 agents, 42 of which initialize | `harness/adapters/acp/quirks/quirks.go:29,71,116`; [research](research.md#acp) | Adding Cursor, Copilot CLI, Kimi, Qwen or Goose is a code change each |
| H10 | Subagents and background work inside a CLI are not shown: Claude Code's `Task`/`Agent` and background tasks, Codex's spawned agents and ACP `subagent_update` are mapped to plain tool calls or dropped | the audit; `claudecode/mapper.go` | A thread looks idle or stuck while its agent's subagents work |

## What stays

- `harness.Adapter` and `harness.Process` stay the contract, and adapters still never import daemon or broker code.
- Our own event model (`protocol.v1` stream events) stays the canonical one. We do not adopt ACP or the Codex
  app-server protocol as our internal shape (D1).
- Claude Code stays on stream-json with control requests, and Codex on `codex app-server` (D2).
- One process a session, the process-group kill, the 10-minute idle close and resume by native session id.
- Tools, approvals, isolation and sign-ins: covered by the other audits of the set, not this project.

## Design

The idea in one line: **adapters report what their CLI can do; the runner does everything that is the same for every
CLI once.** That is how we get OpenBot's "one implementation each" without its 80-hook flavor record or a vendor
protocol as our core.

### 1. Capabilities, as optional interfaces

The pattern `Lister` already uses. An adapter implements the ones its CLI supports; the runner asks with a type
assertion and falls back when it is absent.

```go
// Steerer adds a message to the running turn instead of interrupting it.
type Steerer interface {
	Steer(ctx context.Context, text string) (SteerOutcome, error) // Injected | StartedTurn | NotRunning
}

// Effort sets reasoning effort from the next turn (Claude apply_flag_settings, Codex turn/start effort,
// ACP the thought_level config option).
type Efforter interface {
	SetEffort(ctx context.Context, effort string) error
}
```

`Spec` gains `Effort`. `Item` gains a typed `Activity` signal (tool started or finished, compaction started or
finished, waiting on a person), which the supervisor reads; it is derived from what mappers already parse.

| CLI | Steer | Effort | Source |
| --- | --- | --- | --- |
| Claude Code | a user message with `priority: "now"` and `origin: {kind: "human"}` (2.1.286+): moves running work to the background where it can and reads the message in the same turn | `--effort` at start, `apply_flag_settings {effortLevel}` later | Agent SDK `sdk.d.ts` 0.3.337 |
| Codex | `turn/steer` with the required `expectedTurnId` | `effort` on `turn/start` | app-server protocol, rust-v0.175.0 |
| ACP | `_session/steering` when `initialize` advertises `_meta.steering.supported`; else none | the `thought_level` config option when the session offers one | ACP v1.36.1; claude-agent-acp, codex-acp, OpenBot |
| Grok Build | `_x.ai/interject` (a quirk entry) | `thought_level` | OpenBot `grok-client.ts` |

When `Steer` is absent or answers that it could not steer, the runner falls back to today's interrupt and send.

### 2. A turn supervisor in the runner

One supervisor per run reads `Items()` and owns the turn's clocks:

- **No first update** within a limit after `Send`.
- **Silence:** no item within a limit, paused while a tool runs, while compacting and while a person is asked.
- **Open tool** longer than its own, longer limit.
- **Loop:** the same tool call with the same input N times in a turn, or the same failing tool M times.

When one fires: interrupt, wait a grace period, and if the turn has not ended, kill the process group and resume the
session in a new process (the pattern Happy and claude-agent-acp use). The turn ends with reason `stalled` (or
`looped`) and a line in the thread saying what happened and whether the session came back. Limits start from
OpenBot's measured defaults and are per harness (D3). Go's monotonic clock does not count time the machine sleeps on
macOS or Linux, so a sleeping laptop is not a stall; this is a guess to prove in a spike.

The same escalation fixes H6: every interrupt, from a person or the supervisor, is followed by the grace check.

### 3. Messages during a turn, once

The queue moves out of the Codex and ACP adapters into the runner. A message sent during a turn is, in order: steered
when the adapter can (section 1), else queued and sent when the turn ends; a person's explicit stop still interrupts.
A steer the CLI did not read before the turn ended (`StartedTurn` with no injection) is sent as the next turn, as
OpenBot does. Whether a message during a turn steers or queues by default is D4.

### 4. Effort end to end

`RunAssign` and a thread's settings carry an effort; the runner passes it in `Spec.Effort` and calls `SetEffort` when a
person changes it during a thread, as `SetModel` works today. The value is one of the model's own `efforts`; the
broker refuses any other. Whether the apps show a picker is D6.

### 5. Handoff when a resume fails

When `RunAccept.restore_error` is set, the broker builds the next prompt from the thread's stored events: the newest
messages first up to a budget, then older ones, then the work steps, under a header saying the session was lost
(OpenBot's split is 24,000, 4,000 and 2,000 characters with a 2,000 header). It replaces the summary-only prompt.
The budget is D7.

### 6. Subagents and background work shown (later phase)

Map Claude Code's `task_*` system messages and `agent_id`, Codex's spawned agents and ACP `subagent_update` to a
parent tool call with child events, and do not count a running subagent as silence. Needs a `protocol.v1` field for
the parent; D10.

### 7. More ACP agents from the registry

A generic ACP entry: binary and arguments from a pinned copy of the ACP registry, capabilities read from `initialize`,
quirks only where an agent breaks the spec. Then add the agents the owner picks (D8). Building on ACP v1 stable,
tracking v2 and the steering proposal (ACP PR #1261, `delivery: "steer" | "queue"`) without adopting either yet (D12).

### 8. Conformance and a canary

- **One conformance suite** of scenarios every adapter must pass against its fake (first update, steer, stall,
  loop, interrupt ignored, resume fails, effort set), so a behavior is specified once, not per adapter.
- **Pinned versions:** the daemon knows the CLI versions each adapter was tested with and reports a CLI outside them on
  the worker's page; a version known to break is refused with a message (VK pins and tests its pins; OpenBot keeps a
  blocklist).
- **A canary workflow** every 6 hours: install the newest release of each CLI, run the conformance scenarios with
  the CLI pointed at a fake model server on loopback (no account, no spend), open an issue on the second failure in a
  row and close it on the next pass (OpenBot's `provider-cli-canary.yml`).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What is the canonical event model? | Our own `protocol.v1` events; ACP; the Codex app-server protocol (OpenBot) | Our own, with ACP v1 names where we add concepts (plans, subagents, config options) | 85%: ACP is still splitting into v1 and v2 and has no steering standard; Codex's is one vendor's; changes if ACP v2 stabilizes with steering | As recommended: our own, with ACP v1 names where we add concepts | Owner, 2026-12-10 |
| D2 | Claude Code and Codex: native transports, or through the ACP adapters (claude-agent-acp, codex-acp)? | Native; ACP adapters; both | Native | 75%: the adapters are Node processes, lag the CLIs and drop fields (no model on usage); emdash and Goose show the ACP path works; changes if we want many agents with no Go code | As recommended: native | Owner, 2026-12-10 |
| D3 | Stall and loop limits, and what happens when one fires | Each limit's value per harness; stop the turn only, or stop, kill and resume | Start from OpenBot's (first update 3 min; silence 5 min for ACP, 15 for Claude and Codex; open tool 30 to 60 min; 8 repeats, 5 failing); stop, then kill and resume, then tell the thread | 60%: their numbers come from their users, not ours; what "turn 15 min" counts must be confirmed in a spike | As recommended: start from OpenBot's limits; stop, then kill and resume, then tell the thread | Owner, 2026-12-10 |
| D4 | When a person sends a message during a turn, does it steer or wait? | Steer by default; queue by default; the person picks per message | Steer by default where the CLI steers natively, queue otherwise; the composer keeps "stop" separate | 70%: OpenBot defaults to steer; Vibe Kanban, Happy, emdash and Sculptor queue; product shape, so a person decides | Steer by default where the CLI steers natively, queue otherwise; stop stays separate | Owner, 2026-12-10 |
| D5 | Claude Code steer: `priority: "now"` with a human origin, or OpenBot's newer rule (background foreground subagents, then `next`; `now` only while the model thinks; hold while it writes the reply)? | `now` + human origin; OpenBot's rule | `now` + human origin | 65%: it is the CLI's own documented behavior since 2.1.286 and one line; OpenBot changed theirs on 2026-12-08 for reasons not yet read | As recommended: `now` with a human origin | Owner, 2026-12-10 |
| D6 | Do the apps show an effort picker beside the model picker? | Yes, every app; web only first; no, a project setting only | Yes, beside the model, only for models that list efforts | 70%: the data is already there; product shape; needs a prototype before app code | Yes, beside the model, only for models that list efforts; a prototype first | Owner, 2026-12-10 |
| D7 | Handoff budget when a resume fails | 32,000 characters (OpenBot); smaller; tokens instead of characters | 32,000 characters, split as OpenBot does | 70%: a working figure from one product; fits every model we run | As recommended: 32,000 characters, split as OpenBot does | Owner, 2026-12-10 |
| D8 | Which ACP agents beyond the current three? | The generic entry only; plus Cursor, Copilot CLI; plus Kimi, Qwen, Goose | The generic entry, plus Copilot CLI and Cursor | 55%: guess at demand; each needs a sign-in story on a worker | The generic entry, plus Copilot CLI and Cursor | Owner, 2026-12-10 |
| D9 | The canary: build it, and how often? | Every 6 hours; daily; not now | Every 6 hours, against a fake model server, opening an issue on the second failure | 80%: the failure it catches (a CLI changing its output) has no other guard; cost is CI minutes only | As recommended: every 6 hours against a fake model server, an issue on the second failure | Owner, 2026-12-10 |
| D10 | Subagents and background work: this project or later? | In this project as its last phase; a project of its own | Last phase of this one | 60%: it touches the same mappers and the supervisor must not call a running subagent silence; it needs a proto field | As recommended: the last phase of this project | Owner, 2026-12-10 |
| D11 | Our own JSON-RPC, or `coder/acp-go-sdk`? | Keep `harness/rpc`; adopt the SDK | Keep ours | 70%: the SDK targets ACP 1.34.1, two minors behind, and we use few methods; changes if we add many ACP features | As recommended: keep `harness/rpc` | Owner, 2026-12-10 |
| D12 | ACP v2 and the steering proposal | Build on v1 stable and watch; adopt v2 beta now | v1 stable; revisit when PR #1261 merges or v2 leaves beta | 80%: v2 is beta and its RFDs are in preview | As recommended: v1 stable; revisit when PR #1261 merges or v2 leaves beta | Owner, 2026-12-10 |

## Out of scope

- Tools, approvals, MCP servers, isolation, agent homes and sign-ins: the other parts of the OpenBot set.
- Computer use and the `script` harness, except that the supervisor also watches them.
- The coordinator's own turn logic, beyond using the same adapters.
- Steering or effort for a harness whose CLI offers neither; it keeps interrupt and send.
