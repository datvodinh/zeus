# Harnesses

A **harness** is an agent CLI the daemon drives (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), or one of two
built into the daemon's program (the computer-use agent and the script runner). Each runs in the keeper of its run
([workers.md](workers.md#agents-that-outlive-the-daemon)). An **agent** in Settings is a harness plus a model and where it
may run; it runs on what each worker is signed in with (Sign-ins and limits, below). The
coordinator also runs on these harnesses ([coordinator.md](../agents/coordinator.md)).

Recorded protocol facts for each CLI are in [the harness CLI audit](../../audits/harness_cli_output_2026-11-23.md); the fakes in `e2e/go/fakes` replay
them in tests.

## The adapter interface

`worker/daemon/harness/harness.go`. Each adapter registers by name and implements:

```go
type Adapter interface {
    Name() string                // claude-code, codex, opencode, gemini-cli, grok-build, computer-use, script
    Binary() string              // executable to detect on the machine ("" = built in)
    Start(ctx, Spec) (Process, error)
}
type Process interface {
    Items() <-chan Item          // stream events, usage samples, the native session id, the id of a message it has read
    Send(ctx, text) error        // a new turn, or steer the current one
    SetModel(ctx, model) error   // from the next turn
    Interrupt(ctx) error         // stop the turn, keep the session
    Kill(); Wait() error
}
type Reader interface {          // a Process that also reads in the middle of a turn, and says when it has read
    Process
    SendAs(ctx, id, text) error  // Send for a message with an id; one sent twice is read once
}
```

Claude Code is the one `Reader`: it takes a message's id as its `uuid` and answers with `command_lifecycle` lines, of
which `started` says that the model reads the message with its next request.

`Spec` carries the folder, model, first prompt (a session without one does nothing before its first `Send`, also when
it goes on with an older one), the native session to resume, an appended system prompt, leased env
(and a provider key the daemon read from its own environment), an isolated home folder, the `agent` (or
`coordinator`) MCP server, the hook command, an `Ask` callback for in-protocol approvals, a tool allowlist, and the
sandbox command prefix. Adapters never import broker or daemon
code (depguard). Each maps its native stream to `protocol.v1` events: `agent_message`, `thought`, `tool_call` (with a
category: read, edit, execute, search, fetch, mcp, computer, other), `plan`, `turn_end` (tokens, cost, reason),
`session_state`, and `other` for anything unmapped. Text and thinking deltas are coalesced and flushed every 100 ms.

An adapter whose CLI lists its models also implements `Lister` (`Models(ctx, Spec) (models, version, error)`): it
starts the CLI signed in as a run would be and reads the list through the CLI's own protocol (see Model lists below).

A machine reports the harnesses it has at hello: a binary found on `PATH` (or set with `-harness-bin name=path`), the
script runner always, and the computer-use agent only while the computer offers desktops.

## The five CLIs

| Harness | Command | Stream | Approvals | Home it is kept in |
| --- | --- | --- | --- | --- |
| Claude Code (`claude-code`) | `claude -p --input-format stream-json --output-format stream-json --verbose --include-partial-messages --permission-mode bypassPermissions --setting-sources project,local --strict-mcp-config --mcp-config <file>` | stream-json, one process across turns | `PreToolUse` hook on `*` (timeout 1920 s) runs `daemon hook`, which refuses the step itself when it has no answer after 31 minutes, because Claude Code runs a step whose hook ran out of time or failed: one shell command that ends with 2, which is a no, whenever the program does not come to an answer, and on Windows the program with its `args` and `onFailure: block`, since Claude Code runs a hook string in PowerShell there when Git Bash is missing | None: the computer's own config folder (`~/.claude`, or the daemon's `CLAUDE_CONFIG_DIR`) |
| Codex (`codex`) | `codex app-server` | JSON-RPC over stdio: `thread/start`, `turn/start`, `turn/steer`, `turn/interrupt` | Server requests `item/commandExecution/requestApproval`, `item/fileChange/requestApproval` (policy `untrusted`), and `mcpServer/elicitation/request` before an MCP tool runs (accepted for the session's own server only) | `CODEX_HOME=<state>/homes/codex`, or the machine's own Codex home when it is signed in; `<state>/homes/codex-key` on `OPENAI_API_KEY` |
| OpenCode (`opencode`) | `opencode acp` | ACP | `session/request_permission` (bash, edit, webfetch set to `ask`) | XDG dirs under `<state>/homes/opencode`; config inline via `OPENCODE_CONFIG_CONTENT` |
| Gemini CLI (`gemini-cli`) | `gemini --acp` | ACP | `session/request_permission` | `GEMINI_CLI_HOME=<state>/homes/gemini-cli`; telemetry and auto-update off |
| Grok Build (`grok-build`) | `grok agent --no-leader stdio` | ACP | `session/request_permission` | `GROK_HOME=<state>/homes/grok-build` |

OpenCode, Gemini CLI and Grok Build share one ACP adapter (`adapters/acp`) with per-agent setup in
`adapters/acp/quirks`. Every adapter:

- starts only the `agent` MCP server Zeus gives it (Claude Code `--strict-mcp-config`, so the account's own
  connectors never load);
- leaves off the CLI's own tools that would go around Zeus: Claude Code runs get `--disallowedTools` with
  `AskUserQuestion` and its artifact tools (`Artifact`, `ArtifactComments`, `ArtifactData`, `ArtifactCheck`), so a
  question is `ask_user` and a page is `artifact_publish` ([artifacts.md](../artifacts.md)). Codex is started with
  `tools.experimental_request_user_input.enabled = false` for the same reason, and with `features.sleep_tool = false`:
  its sleep takes up to 12 hours, in a turn that no message reaches (seen with Codex 0.180.0);
- keeps the harness's state in its own home under the daemon's state folder, apart from the person's config, except
  Claude Code, and Codex where it runs on the machine's own sign-in (below);
- keeps provider keys out of the process environment where the CLI allows: the ACP adapters drop every provider key
  variable they inherit and pass the one the run uses on their own (OpenCode through a file), Codex drops
  `OPENAI_API_KEY` and signs in with it over its protocol, and Claude Code inherits the daemon's environment as it is,
  which is how a key or token set there reaches it;
- gives the CLI 36 minutes for a tool of ours, one more than our MCP server waits itself (35), because a tool can wait
  for a person: a question, or a step that asks first. Left alone OpenCode gives a tool one minute, Claude Code gives
  one to a server over HTTP (the coordinator's) and Codex gives five, and an answer that came later reached nobody
  (measured with Claude Code 2.1.336, Codex 0.179.0 and OpenCode 1.14.33 and 1.19.6 on 2026-12-23). Gemini CLI gives it
  ten minutes, which ACP has no way to change
  ([gaps.md](../../engineering/gaps.md#agents-on-their-own-questions-only-contract-16-2026-11-27-broker-built));
- runs the process in its own process group (`worker/daemon/harness/procgroup`) so a stop kills its children. An agent's
  adapter and its process are in the agent's keeper, apart from the daemon
  ([workers.md](workers.md#agents-that-outlive-the-daemon)); the two built-in loops are in the daemon.

## Sign-ins and limits

The broker stores no model credential of any kind and hands none on (2026-12-06). Every worker runs each agent on
what that computer itself is signed in with: the CLI's own sign-in made on that computer, or a provider key in the
daemon's own environment, set there by the computer's owner. A sign-in stays on the computer it was made on: nothing
is copied, sealed or sent to your other computers. The broker sees only which agents are signed in where, and the
usage meters.

### How an agent signs in on a worker

An agent is signed in on the worker itself, in one of three ways: from an app, which has the worker start the CLI's
own device sign-in and shows you its code (Codex, OpenCode and Grok Build,
[below](#device-sign-in-on-the-worker)); in a terminal on the worker, with the CLI's own command (`claude`,
`codex login`, `opencode auth login`, `grok login`); or with a key in the environment the daemon runs in. The daemon
reads keys only from its own environment, never from the broker:

| Variable | Agents |
| --- | --- |
| `ANTHROPIC_API_KEY` | Claude Code, the computer-use agent, OpenCode's Anthropic models |
| `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CONFIG_DIR` | Claude Code (a token from `claude setup-token` run on that computer; the config folder it reads) |
| `OPENAI_API_KEY` | Codex; OpenCode's OpenAI models only where the ChatGPT sign-in is unavailable |
| `GEMINI_API_KEY` | Gemini CLI |
| `XAI_API_KEY` | Grok Build, OpenCode's xAI models |
| `OPENROUTER_API_KEY`, `GOOGLE_GENERATIVE_AI_API_KEY`, `GROQ_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `OPENCODE_API_KEY` | OpenCode's other providers |

What each run takes (`worker/daemon/workplace/signin.go`; what a coordinator takes is in [hosts.md](hosts.md#hosts-and-failover)):

- **Claude Code** runs in the computer's own config folder (`~/.claude`, or the daemon's `CLAUDE_CONFIG_DIR`) and
  inherits the daemon's environment, so a key or a token set there reaches it. It is metered `api_key` when
  `ANTHROPIC_API_KEY` is set. A thread that resumes in a new work folder, or whose session is still in the daemon's
  old `<state>/homes/claude-code`, has its session copied to where the new run looks for it. Without any sign-in the
  run fails in the CLI's own words.
- **Codex** runs on its own sign-in (`auth.json` in `<state>/homes/codex`, or the computer's own `$CODEX_HOME` or
  `~/.codex`, so a signed-in computer is never asked). Else on `OPENAI_API_KEY`, signed in over the app-server
  protocol in `<state>/homes/codex-key`. Else it runs Codex's device sign-in on that computer (below).
- **OpenCode** takes the provider from the model (`openrouter/…`). OpenAI models use the ChatGPT sign-in OpenCode
  keeps in `<state>/homes/opencode`, or its device sign-in; a computer where that flow is unavailable runs on
  `OPENAI_API_KEY`. Any other provider uses that provider's key from the daemon's environment, which the adapter
  writes to a 0600 file referenced as `{file:...}` in config. Without it the run fails "No \<provider\> key on
  \<machine\>: set \<VAR\> in the daemon's environment". OpenCode's free `opencode/` models need nothing.
- **Gemini CLI** runs on `GEMINI_API_KEY` only (Google AI Pro and Ultra no longer work in Gemini CLI). Without it the
  run fails "No Gemini key on \<machine\>: set GEMINI_API_KEY in the daemon's environment".
- **Grok Build** runs on its own sign-in in `<state>/homes/grok-build`, else on `XAI_API_KEY`, else on its device
  sign-in. Its own PreToolUse hook fails open on timeout, so Zeus takes approvals over ACP instead. The contract
  says Grok runs only where the network namespace holds; placement does not enforce that yet
  ([gaps.md](../../engineering/gaps.md)).
- **The computer-use agent** runs on `ANTHROPIC_API_KEY` only. Without it the run fails "No Anthropic key on
  \<machine\>: set ANTHROPIC_API_KEY in the daemon's environment".

A lease never carries a model key (Secrets in [secrets.md](secrets.md#secrets-the-vault-and-leases)), and the
daemon drops any model key variable from a lease before an agent sees it. A script gets what its schedule named.

### Device sign-in on the worker

A worker whose Codex, OpenCode (ChatGPT) or Grok Build is not signed in runs the CLI's own device sign-in on itself
(`worker/daemon/logins/device.go`) and sends `LoginReport {harness, code, url, expires_ms, done, ok, run, error}`. The
Inbox shows it as `login.required` with id `login:<harness>:<machine>`: "Sign in to ChatGPT on \<machine\>: code
ABCD-EFGH". A coordinator on OpenCode has its own, `login:opencode:coordinator`, "… for the coordinator". What the CLI
writes stays on that computer. Three things start one:

- **A run that needs it.** Its thread goes `needs_you` with `sign_in` set to that item and the reason "Waiting for you
  to sign in to ChatGPT" (or "… Grok", "… Claude"), also when you write to it meanwhile, and goes on by itself when
  you finish.
- **You, from an app** (`sign.in_start`, contract v1.100). The worker's row for the agent says whether it can
  (`MachineSignIn.starts`: the CLI is there and has a device sign-in, so never Claude Code, Gemini CLI or computer
  use). The daemon answers with the code, or with `done`: signed in already, or the CLI's own words for why it could
  not start (`worker/daemon/logins/start.go`). The broker passes that on to the app, waits for it 25 seconds at most,
  and writes `login.asked` in the audit log (`broker/pkg/logins/start.go`). A sign-in that is under way is joined, not
  started twice.
- **The first time a computer with Codex connects**, when Codex is not signed in and no `OPENAI_API_KEY` is set
  (`OfferCodex`).

**You can close its card** (`sign.in_close`, contract v1.101, `broker/pkg/logins/close.go`): the item's last event says
`closed` and has nothing left to do, so it is gone from every device, and after a restart of the broker too. A fresh code
for the same sign-in does not bring it back. Sign In in an app does, and so does a run that started after you closed it
and needs the sign-in; a sign-in that succeeds ends it. The coordinator's own has no Sign In in an app, so its closed
card stays away for 24 hours.

A code that ran out is replaced in the same row while a run or an open sheet still waits. The row keeps the time it was
first asked for; one that had been over for more than five minutes counts as asked again, so its age starts anew
(`asked_again` in `apps/shared/client-core/src/fold.rs`). The daemon looks at its sign-ins right after one ends, so the
agent's row changes at once.

### What the broker sees

Each worker reports which of its agents are signed in on it (`Machine.sign_ins`, a row per harness: `yes`, `no` or
`unknown`, `subscription` or `api_key`, account and plan; [workers.md](workers.md#what-it-reports)). The broker
uses the rows in four places:

- **Placement.** Gemini CLI and the computer-use agent run only on a key, so they are placed only on a computer whose
  row for them says `yes` (a computer whose daemon sends no row for them is taken at its word). When only the key is
  missing the thread pauses with "No machine has a Gemini key", fix "Set GEMINI_API_KEY where a machine's daemon runs"
  (for computer use: "No machine has an Anthropic key", "Set ANTHROPIC_API_KEY where a machine's daemon runs"). The
  other agents are placed whatever the row says: the run raises the device sign-in or fails in the CLI's own words. A
  change in a computer's rows places paused threads again.
- **Coordinator hosts.** `SettingsGet` sets `no_login` on a host when no approved computer that can host says `yes` or
  `unknown` for its harness; a computer with no row counts as possible, and OpenCode's free models are never flagged.
  The apps show "No machine is signed in" at that agent. Saving the hosts refuses none.
- **Model lists.** The probe runs on a connected computer with the CLI, preferring one whose row says `yes`.
- **The apps.** A machine's page has each agent it uses with its plan or Sign In, and an agent's page has a switch for each
  machine, or Sign In where it is not signed in. Sign In shows the code in place where the row says it can be started, else the command to run on
  the machine ([apps.md](../apps.md#agents)).

### Usage meters

Each adapter reports rate-limit samples (`UsageReport`), whether a thread or a coordinator has the turn. The meter is
named by what the run was on, as its computer reports: `<harness>:subscription`, or `<harness>:api_key` when the daemon
ran the agent on a key from its own environment. It keeps, for each limit the provider reports, how full it is and when
it starts again (`Usage.windows`: this session and this week), and for a key what it has cost today. An agent's page
shows both limits and that cost, and the desk's list of agents what is left of the limits
([apps.md](../apps.md#agents)).

**What a key costs.** Claude Code and the computer-use agent say it at each turn's end (`TurnEnd.cost_usd`), and the
project side adds that to the key's meter and shows it to the apps at once (`Hub.Cost`), whether a thread or a
coordinator had the turn. The day ends at midnight in the owner's time zone (`EndSpendDay`). At the daily cap
(`daily_spend_cap_usd`, default 20, 0 for none) that agent is not placed on computers whose row says `api_key`. One that
is at work there ends its turn and leaves (`Hub.keyHolds`), and its thread is placed like a new one when something waits
for it: on a computer where the same agent is on a plan, else it is paused with "The API key has reached its daily
limit", fix "It goes on tomorrow, or when you raise the limit on the agent's page". A thread that waits for
that goes on the next day, or as soon as you raise the cap, which the apps then show too (`Hub.SettingsChanged`). A
coordinator's next message goes to the next host ([hosts.md](hosts.md#hosts-and-failover)).
Claude Code's own number is what all turns of its program have cost so far, so the adapter takes the earlier ones off.
The daemon kills the program, and the next one counts from nothing. Only when it ended in good order, as when its
machine was shut down, does the CLI bring the old number back with the session, and the next turn counts those turns
once more.

**One meter for all computers.** A meter lives where the project's records are, so each computer that holds projects
counts what its own projects use. The broker keeps the latest word of each and gives the apps one meter
(`homes/kept/meters.go`, on `fleet` and for `usage.list`): running threads and today's cost added up, the later window,
and within one window the fuller reading. What a computer said on an earlier day is not of today, so one that is off
adds nothing after midnight. The daily cap is for all of them too: the mirror tells each computer what a key has cost
today on the others (`spent`), which counts with its own (`Hub.SpentElsewhere`), about a second later.

**Parallel cap.** A harness takes at most `max_parallel_per_subscription` runs **mid-turn** at once (default 3; an
agent's own `max_parallel` overrides it). Idle sessions between turns, and runs waiting for you to sign in, do not
hold a slot; a thread paused for room is placed again as soon as one starts waiting. With no room the thread pauses
with "No agent login has room right now", fix "It starts when a limit resets".

**At a limit.** When a run's turn ends `limited`, the project side ends the run and pauses the thread:
"Waiting for the limit reset at 16:40", fix "It goes on by itself when the limit resets". It is placed again after
the reset (one hour if the harness reported none) and goes on with what it had open, in the same session. The meter is
at its limit until then, so no other thread begins on that plan, also when it was a coordinator that met the limit.
Today nothing is tried in its place: no key, no other provider, and a move to another computer keeps the harness. The
design is a backup at a limit, another account or harness with room and back after the reset
([model.md](../model.md#usage-designed)). One way round it is open today: a thread paused
at a limit can be placed at once on another worker that runs the same agent on its own key, because that worker's
meter is `<harness>:api_key` and has room ([gaps.md](../../engineering/gaps.md)).

**You change the model or the agent.** `thread.set_model {thread, model, harness}` (the model in the message box; the coordinator's `set_thread_model` changes the model only):

- **A model on the same agent** must be one its CLI lists (on OpenCode also within the thread's provider). It goes to
  the live run and applies from its next turn. An empty model is the CLI's default, from the thread's next run.
- **Another agent** (`harness`: `claude-code`, `codex`, `opencode`, `grok-build` or `gemini-cli`; the computer-use
  agent and a schedule's script are placed, never picked) with a model that agent lists, or none. The run on the old
  agent ends (`Hub.setAgent`, `threads/moves.go`) and the thread's harness, provider and model change. One CLI cannot open
  another CLI's session, so the new agent is told the thread from its journal: what was said and what was done, word for
  word, up to 200,000 characters, and beyond that the goal, the messages, the checklist and the last steps, with a file
  that has all of it, in which it is told to look for what it needs. If a turn was running, or the thread was waiting on the old agent's limit, it begins at once and goes
  on where the turn stopped; otherwise it begins with your next message. An agent that had the thread before goes on in the
  session that it had there, and is told what happened since. A resolved thread, a script and a computer-use thread
  refuse the change.

```mermaid
sequenceDiagram
    participant App
    participant Hub as Project side (threads.Hub)
    participant Old as Run on the old agent
    participant New as Run on the new agent
    App->>Hub: thread.set_model {harness: codex, model}
    Hub->>Hub: agent can be picked, model is listed
    Hub->>Old: run.cancel (agent)
    Hub->>App: thread.model_changed {harness, model}, thread.state
    Old-->>Hub: the last lines of the journal, the work folder
    alt a turn was running, or it waited on a limit
        Hub->>New: run.assigned, what the turn had open
    else between turns
        App->>Hub: thread.send
        Hub->>New: run.assigned, your message
    end
    New->>New: told the talk so far, from the journal
```

Both show as one quiet line in the conversation (`thread.model_changed`): "Model: Sonnet from now on", or "Now on
Codex · gpt-6.2" when the agent changed. `thread.spawn` takes the same `harness` and `model` for a thread that starts
on a chosen agent (the New Thread page).

## Model lists

No model of a CLI is named in this repo: every picker shows what the harness's own CLI lists for the sign-in its
runs use. The one exception is the daemon's own computer-use agent, which has no CLI to ask and defaults to
`claude-opus-5-5` ([desktops.md](desktops.md#computer-use)).

| Harness | How the list is read | What it gives |
| --- | --- | --- |
| Claude Code | `control_request` `initialize` before any turn (`claude -p --input-format stream-json …`) | `models[]`: `value`, `displayName`, `description`, `supportedEffortLevels`; the first is `default` (the CLI's pick). Signed out it lists only the aliases |
| Codex | `model/list` on `codex app-server` (paged by `nextCursor`), after signing in with `OPENAI_API_KEY` when Codex runs on a key | `data[]`: `id`, `displayName`, `description`, `hidden`, `isDefault`, `supportedReasoningEfforts`, `defaultReasoningEffort`. Signed out it lists what the CLI ships with, signed in the account's own list |
| OpenCode, Gemini CLI, Grok Build | ACP `session/new`, after `authenticate`: `models` in the result, or with a newer agent the option of the category `model` in `configOptions` | `availableModels[]` (`modelId`, `name`) and `currentModelId`, or the option's `options[]` (`value`, `name`; also in groups) and `currentValue`. An older OpenCode lists effort variants as `provider/model/effort`; they fold into the model's `efforts`. Its names `Provider/Model` split into `provider` and `name` |

**Probe.** `models.list {harness, refresh}` answers at once with the stored `Models` (`models[]`, `fetched_ms`,
`cli_version`, `login`, `machine_name`, `error`). When the list is missing, older than an hour, or `refresh` is set,
the broker pushes `ModelsProbe {harness}` to one connected computer with that CLI, one whose sign-in row says `yes`
first, and answers with `refreshing: true`. The daemon runs the adapter's `Lister` signed in as its runs are on that
computer (`worker/daemon/logins/models.go`: its own sign-in, else the key in its environment; OpenCode with every provider
key there) and sends `ModelsReport`, whose `login` says which (`subscription` or `api_key`). A changed list is
stored (setting `models:<harness>`) and announced on the fleet stream as `models.updated {harness}`; the apps ask
again and update the picker in place. An unchanged list only moves `fetched_ms`. A failed probe keeps the last good
list and records why; with no list, the picker shows the error with Retry (`refresh`). With no computer online the
answer is `error: "offline"` and the web picker asks again when the fleet changes.

**Defaults.** An empty model is the CLI's own default (no `--model`). A new thread takes its agent's model, else the
workspace's "Model for new threads" when its harness lists it, else the CLI's default. The coordinator's first host
has no model set. A thread whose model its CLI stopped listing keeps it, but its next run starts on the default, with
"\<model\> is no longer listed; running on the default" on the thread's stream.

## Adding a harness

1. Write an adapter under `worker/daemon/harness/adapters/<name>` (or a quirks entry if it speaks ACP) and add
   it to the list in `worker/daemon/harness/adapters/adapters.go` (an ACP agent joins through `quirks.All`).
2. Add its key variables to `modelkeys.ByHarness` (`shared/common/modelkeys`; an ACP agent also to its
   quirks' `KeyVars`), teach `worker/daemon/logins/found.go` how to tell it is signed in, and settle in
   `worker/daemon/workplace/signin.go` what a run takes.
3. Add it to `agents.KnownHarnesses` (`project/agents`) and to the `Agent.harness` comment in `proto/protocol/v1/common.proto`.
4. Record its protocol into `proto/testdata/<harness>/` and teach a fake in `e2e/go/fakes` to replay it, then add the
   e2e test that drives it.
5. Update this page, the contract's section 9, and [Agents](../apps.md#agents) in every app.
