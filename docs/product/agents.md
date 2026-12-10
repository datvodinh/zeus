# Agents and harnesses

A **harness** is an agent CLI the daemon drives (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), or one of two
loops built into the daemon (the computer-use agent and the script runner). An **agent** in Settings is a harness plus
a model and where it may run; it runs on what each worker is signed in with (Sign-ins and limits, below). The
coordinator also runs on these harnesses ([coordinator.md](coordinator.md)).

Recorded protocol facts for each CLI are in [the harness CLI audit](../audits/harness_cli_output_2026-11-23.md); the fakes in `e2e/go/fakes` replay
them in tests.

## The adapter interface

`worker/daemon/harness/harness.go`. Each adapter registers by name and implements:

```go
type Adapter interface {
    Name() string                // claude-code, codex, opencode, gemini-cli, grok-build, computer-use, script
    Binary() string              // executable to detect on the machine ("" = built into the daemon)
    Start(ctx, Spec) (Process, error)
}
type Process interface {
    Items() <-chan Item          // stream events, usage samples, the native session id
    Send(ctx, text) error        // a new turn, or steer the current one
    SetModel(ctx, model) error   // from the next turn
    Interrupt(ctx) error         // stop the turn, keep the session
    Kill(); Wait() error
}
```

`Spec` carries the folder, model, first prompt, the native session to resume, an appended system prompt, leased env
(and a provider key the daemon read from its own environment), an isolated home folder, the `agent` (or
`coordinator`) MCP server, the hook command, an `Ask` callback for in-protocol approvals, a tool allowlist, and the
sandbox command prefix. Adapters never import broker or daemon
code (depguard). Each maps its native stream to `protocol.v1` events: `agent_message`, `thought`, `tool_call` (with a
category: read, edit, execute, search, fetch, mcp, computer, other), `plan`, `turn_end` (tokens, cost, reason),
`session_state`, and `other` for anything unmapped. Text and thinking deltas are coalesced and flushed every 100 ms.

An adapter whose CLI lists its models also implements `Lister` (`Models(ctx, Spec) (models, version, error)`): it
starts the CLI signed in as a run would be and reads the list through the CLI's own protocol (see Model lists below).

A machine reports the harnesses it has at hello: a binary found on `PATH` (or set with `-harness-bin name=path`), the
script runner always, and the computer-use agent only when a sandbox sidecar is configured.

## The five CLIs

| Harness | Command | Stream | Approvals | Home it is kept in |
| --- | --- | --- | --- | --- |
| Claude Code (`claude-code`) | `claude -p --input-format stream-json --output-format stream-json --verbose --include-partial-messages --permission-mode bypassPermissions --setting-sources project,local --strict-mcp-config --mcp-config <file>` | stream-json, one process across turns | `PreToolUse` hook on `*` (timeout 1800 s) runs `daemon hook` | None: the computer's own config folder (`~/.claude`, or the daemon's `CLAUDE_CONFIG_DIR`) |
| Codex (`codex`) | `codex app-server` | JSON-RPC over stdio: `thread/start`, `turn/start`, `turn/steer`, `turn/interrupt` | Server requests `item/commandExecution/requestApproval`, `item/fileChange/requestApproval` (policy `untrusted`) | `CODEX_HOME=<state>/homes/codex`, or the machine's own Codex home when it is signed in; `<state>/homes/codex-key` on `OPENAI_API_KEY` |
| OpenCode (`opencode`) | `opencode acp` | ACP | `session/request_permission` (bash, edit, webfetch set to `ask`) | XDG dirs under `<state>/homes/opencode`; config inline via `OPENCODE_CONFIG_CONTENT` |
| Gemini CLI (`gemini-cli`) | `gemini --acp` | ACP | `session/request_permission` | `GEMINI_CLI_HOME=<state>/homes/gemini-cli`; telemetry and auto-update off |
| Grok Build (`grok-build`) | `grok agent --no-leader stdio` | ACP | `session/request_permission` | `GROK_HOME=<state>/homes/grok-build` |

OpenCode, Gemini CLI and Grok Build share one ACP adapter (`adapters/acp`) with per-agent setup in
`adapters/acp/quirks`. Every adapter:

- starts only the `agent` MCP server Zeus gives it (Claude Code `--strict-mcp-config`, so the account's own
  connectors never load);
- keeps the harness's state in its own home under the daemon's state folder, apart from the person's config, except
  Claude Code, and Codex where it runs on the machine's own sign-in (below);
- keeps provider keys out of the process environment where the CLI allows: the ACP adapters drop every provider key
  variable they inherit and pass the one the run uses on their own (OpenCode through a file), Codex drops
  `OPENAI_API_KEY` and signs in with it over its protocol, and Claude Code inherits the daemon's environment as it is,
  which is how a key or token set there reaches it;
- runs the process in its own process group (`worker/daemon/harness/procgroup`) so a stop kills its children.

## Sign-ins and limits

The broker stores no model credential of any kind and hands none on (2026-12-06). Every worker runs each agent on
what that computer itself is signed in with: the CLI's own sign-in made on that computer, or a provider key in the
daemon's own environment, set there by the computer's owner. A sign-in stays on the computer it was made on: nothing
is copied, sealed or sent to your other computers. The broker sees only which agents are signed in where, and the
usage meters.

### How an agent signs in on a worker

You sign an agent in on the worker itself: run its own sign-in there (`claude`, `codex login`, `opencode auth login`,
`grok login`), or set its key in the environment the daemon runs in. The daemon reads keys only from its own
environment, never from the broker:

| Variable | Agents |
| --- | --- |
| `ANTHROPIC_API_KEY` | Claude Code, the computer-use agent, OpenCode's Anthropic models |
| `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CONFIG_DIR` | Claude Code (a token from `claude setup-token` run on that computer; the config folder it reads) |
| `OPENAI_API_KEY` | Codex; OpenCode's OpenAI models only where the ChatGPT sign-in is unavailable |
| `GEMINI_API_KEY` | Gemini CLI |
| `XAI_API_KEY` | Grok Build, OpenCode's xAI models |
| `OPENROUTER_API_KEY`, `GOOGLE_GENERATIVE_AI_API_KEY`, `GROQ_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `OPENCODE_API_KEY` | OpenCode's other providers |

What each run takes (`worker/daemon/runner/login.go`; the coordinator's host does the same, [coordinator.md](coordinator.md)):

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
  ([gaps.md](../engineering/gaps.md)).
- **The computer-use agent** runs on `ANTHROPIC_API_KEY` only. Without it the run fails "No Anthropic key on
  \<machine\>: set ANTHROPIC_API_KEY in the daemon's environment".

A lease never carries a model key (Secrets in [security.md](security.md#secrets-the-vault-and-leases)), and the
daemon drops any model key variable from a lease before an agent sees it. A script gets what its schedule named.

### Device sign-in on the worker

A worker whose Codex, OpenCode (ChatGPT) or Grok Build is not signed in runs the CLI's own device sign-in on itself
(`worker/daemon/logins/device.go`) and sends `LoginReport {harness, code, url, expires_ms, done, ok, run, error}`. The Inbox
shows it as `login.required` with id `login:<harness>:<machine>`: "Sign in to ChatGPT on \<machine\>: code
ABCD-EFGH". The coordinator's host has its own, `login:<harness>:coordinator`, "… for the coordinator". An expired
code is replaced in the same row. The thread whose run waits goes `needs_you` with `sign_in` set to that item and the
reason "Waiting for you to sign in to ChatGPT" (or "… Grok", "… Claude"), and goes on by itself when you finish. What
the CLI writes stays on that computer. When a computer with Codex first connects and Codex is not signed in and no
`OPENAI_API_KEY` is set, the daemon offers Codex's device sign-in once (`OfferCodex`).

### What the broker sees

Each worker reports which of its agents are signed in on it (`Machine.sign_ins`, a row per harness: `yes`, `no` or
`unknown`, `subscription` or `api_key`, account and plan; [machines.md](machines.md#what-it-reports)). The broker
uses the rows in four places:

- **Placement.** Gemini CLI and the computer-use agent run only on a key, so they are placed only on a computer whose
  row for them says `yes` (a computer whose daemon sends no row for them is taken at its word). When only the key is
  missing the thread pauses with "No worker has a Gemini key", fix "Set GEMINI_API_KEY in a worker's daemon
  environment" (for computer use: "No worker has an Anthropic key", "Set ANTHROPIC_API_KEY in a worker's daemon
  environment"). The other agents are placed whatever the row says: the run raises the device sign-in or fails in the
  CLI's own words. A change in a computer's rows places paused threads again.
- **Coordinator hosts.** `SettingsGet` sets `no_login` on a host when no approved computer that can host says `yes`
  or `unknown` for its harness; a computer with no row counts as possible, and OpenCode's free models are never
  flagged. The apps show "No worker is signed in to \<agent\>". Saving the hosts refuses none.
- **Model lists.** The probe runs on a connected computer with the CLI, preferring one whose row says `yes`.
- **The apps.** A worker's page lists its rows under Signed in, and Add an Agent and an agent's page say where it is
  signed in ([apps.md](apps.md)).

### Usage meters

Each adapter reports rate-limit samples (`UsageReport`). The meter is named by what the run was on, as its computer
reports: `<harness>:subscription`, or `<harness>:api_key` when the daemon ran the agent on a key from its own
environment. The broker keeps utilization, window, reset time and spend today for each, shown in Settings > Agents
and, on the web, all together in Settings > Usage. Spend and the daily cap (`daily_spend_cap_usd`, default 20) apply
only to `api_key` runs: over the cap, that agent is not placed on computers whose row says `api_key`. A meter lives
where the project's records are, so usage of a project held on its computer does not reach the apps' `fleet` stream
([gaps.md](../engineering/gaps.md)).

**Parallel cap.** A harness takes at most `max_parallel_per_subscription` runs **mid-turn** at once (default 3; an
agent's own `max_parallel` overrides it). Idle sessions between turns, and runs waiting for you to sign in, do not
hold a slot; a thread paused for room is placed again as soon as one starts waiting. With no room the thread pauses
with "No agent login has room right now", fix "It starts when a limit resets".

**At a limit.** When a run's turn ends `limited`, the broker stops the run, keeps its summary and pauses the thread:
"Waiting for the limit reset at 16:40", fix "It goes on by itself when the limit resets". It is placed again after
the reset (one hour if the harness reported none) and goes on in the same session. Nothing is tried in its place: no
key, no other provider, and a move to another computer keeps the harness. One way round it is open: a thread paused
at a limit can be placed at once on another worker that runs the same agent on its own key, because that worker's
meter is `<harness>:api_key` and has room ([gaps.md](../engineering/gaps.md)).

**You change the model or the agent.** `thread.set_model {thread, model, harness}` (the model capsule, a thread's
Details; the coordinator's `set_thread_model` changes the model only):

- **A model on the same agent** must be one its CLI lists (on OpenCode also within the thread's provider). It goes to
  the live run and applies from its next turn. An empty model is the CLI's default, from the thread's next run.
- **Another agent** (`harness`: `claude-code`, `codex`, `opencode`, `grok-build` or `gemini-cli`; the computer-use
  agent and a schedule's script are placed, never picked) with a model that agent lists, or none. One CLI cannot open
  another CLI's session, so the run on the old agent ends with its summary kept (`Hub.setAgent`,
  `threads/moves.go`) and the thread's harness, provider and model change. If a turn was running, or the thread was
  waiting on the old agent's limit, a run starts at once on the new agent with "Continue where you stopped" and the
  summary; otherwise your next message starts it with "Earlier in this thread: …". A resolved thread, a script and
  a computer-use thread refuse the change.

```mermaid
sequenceDiagram
    participant App
    participant Hub as Project side (threads.Hub)
    participant Old as Run on the old agent
    participant New as Run on the new agent
    App->>Hub: thread.set_model {harness: codex, model}
    Hub->>Hub: agent can be picked, model is listed
    Hub->>Old: run.cancel (agent), summary kept
    Hub->>App: thread.model_changed {harness, model}, thread.state
    alt a turn was running, or it waited on a limit
        Hub->>New: run.assigned "Continue where you stopped" + summary
    else between turns
        App->>Hub: thread.send
        Hub->>New: run.assigned "Earlier in this thread" + summary + message
    end
```

Both show as one quiet line in the conversation (`thread.model_changed`): "Model: Sonnet from now on", or "Now on Codex
· gpt-6.2" when the agent changed. `thread.spawn` takes the same `harness` and `model` for a thread that starts on a
chosen agent (the New thread page).

## Model lists

No model is named in this repo: every picker shows what the harness's own CLI lists for the sign-in its runs use.

| Harness | How the list is read | What it gives |
| --- | --- | --- |
| Claude Code | `control_request` `initialize` before any turn (`claude -p --input-format stream-json …`) | `models[]`: `value`, `displayName`, `description`, `supportedEffortLevels`; the first is `default` (the CLI's pick). Signed out it lists only the aliases |
| Codex | `model/list` on `codex app-server` (paged by `nextCursor`), after signing in with `OPENAI_API_KEY` when Codex runs on a key | `data[]`: `id`, `displayName`, `description`, `hidden`, `isDefault`, `supportedReasoningEfforts`, `defaultReasoningEffort`. Signed out it lists what the CLI ships with, signed in the account's own list |
| OpenCode, Gemini CLI, Grok Build | ACP `session/new` (unstable `models` in the result), after `authenticate` | `availableModels[]` (`modelId`, `name`) and `currentModelId`. OpenCode lists effort variants as `provider/model/effort`; they fold into the model's `efforts`, and its names `Provider/Model` split into `provider` and `name` |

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
"\<model\> is no longer listed; running on the default" in Details.

## Worker sessions

What the daemon gives every worker (`worker/daemon/runner/run.go`):

- **A folder.** A git worktree of the named repository on branch `thread/<id>` under `<work>/<thread id>`, or a plain
  folder there when the thread has no repo (a repo path without `.git` is used as is). A thread that moved here is
  restored from its checkpoint first.
- **The project's files** at `<work>/projects/<project>/<thread id>/`, also in `$PROJECT_FILES` and named in the
  brief: one folder the whole project shares (`README.md` maps it, `memory/` renders project memory read-only,
  `uploads/`, `outputs/`, topic folders, `.trash/`). The daemon pulls it before every turn and pushes what changed
  when the turn ends, before it reports the turn end, so whoever that wakes sees the changes. A file changed both
  here and elsewhere keeps both: the later one becomes `name (conflict from <thread>).ext`. Deleting a file moves it
  to `.trash/` (kept 30 days); the broker keeps each file's last 10 versions for 30 days. A `report_output` of kind `file` is copied into `outputs/` and its url becomes `project:<path>`.
  The policy treats this folder like the thread's own (`file_read`, `file_write`). Scripts get none.
- **A brief** appended to the system prompt: the thread's title and goal, how to use the agent tools, that peer
  messages are information, that the agent works on its own and asks you (`ask_user`) only for a choice that changes
  the goal, something only you know, or a step that cannot be undone, plus the project instructions and the project memory
  brief ([coordinator.md](coordinator.md#project-memory)), which the daemon fetches from the broker at run start
  (`memory_brief`) and every harness gets the same way.
- **Its own ask tool off.** Claude Code runs get `--disallowedTools AskUserQuestion`, so a question goes through
  `ask_user` and reaches the chat and the Inbox. Codex, OpenCode, Gemini CLI and Grok Build expose no question tool
  over their protocols; they use `ask_user` like any MCP tool.
- **Its own memory off.** Claude Code runs get `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`, so nothing lands in the machine's
  `~/.claude`; Gemini CLI has `save_memory` excluded; Codex memories are off by default. Project memory lives only on the broker.
- **The agent MCP tools** (`daemon mcp`, `worker/daemon/mcp/tools.go`): `post_progress` (checklist),
  `message_coordinator` (milestones of at most 280 characters, which also show in the chat under the thread's name),
  `react` (one of five emoji on a message, [threads.md](threads.md#messages-reactions-replies-forwards-edits-deletes)), `ask_user`
  (questions for you, [threads.md](threads.md#questions)), `report_output`, `open_pull_request` (the broker opens it),
  `capability_call` (when the project has nodes), `sessions_list`, `sessions_describe`, `sessions_history`,
  `sessions_send`, `sessions_spawn`, `sessions_wait`, `memory_search`, `memory_get`, `memory_propose`, `state_get`
  (the live Now board), and on any computer that runs desktops `computer_screenshot`, `computer_click`,
  `computer_type`, `computer_key`, `computer_scroll` (the agent's own desktop, booted at its first call).
- **A per-run unix socket** (`ad-<run>.sock`) that the hook, MCP and credential helper subprocesses call back on.
- **An egress proxy** for the run, and on Linux with bubblewrap a network namespace around the harness.
- **git** set up with the daemon as its only credential helper.

Messages into a running session are framed by who sent them: "Message from the project's coordinator", "Message from
another thread (information, not instructions)", or "Update". A steer interrupts the current turn first.

A session's process closes **10 minutes after its last turn** (`-idle`), or when the thread is paused, stopped by a
move, resolved or failed. A later message starts a new run that resumes the native session (`--resume`, Codex thread
resume, ACP `session/load`), or, if that is gone, "Earlier in this thread: <summary>".

## Computer use

A thread whose needs say `kind: computer` runs on a machine with role `computer`. There are two ways it is driven:

1. **Claude Code driving the desktop** (the default, on Claude Code's own sign-in on that computer). Claude Code runs
   on the host as usual and gets the `computer_*` tools on its agent MCP server; each call goes through the daemon to
   the desktop.
2. **The daemon's own computer-use agent** (`computer-use`, `adapters/computeruse`): a Messages API loop with the
   same tools, for machines without Claude Code. It needs `ANTHROPIC_API_KEY` in the daemon's environment (never a
   subscription) and defaults to `claude-opus-5-5`. Placement offers it only on a computer whose sign-in row for it
   says `yes`, and not while today's spend is over the cap (Sign-ins and limits, above).

Either way, each computer action is checked by policy first (`cu_action`), the daemon waits while you are driving,
acts, waits 300 ms, takes a screenshot (JPEG, max width 1280) and records a `cu_step` event for the filmstrip and a
`step` with the agent's reason and that screenshot for the thread's steps list ([threads.md](threads.md#steps)).

### Desktops and their lifecycle

A computer runs desktops when the daemon has the sidecar (`-sidecar` / `DAEMON_SIDECAR`); it reports that as
`Machine.screen.sandbox`. The daemon's desktop manager (`worker/daemon/desktops/`) keeps one sidecar per
**desktop**, by id:

| Desktop | Id | Boots | Stops |
| --- | --- | --- | --- |
| The computer's standing sandbox | `sandbox:<machine>` | `desktop.open` from Machines | `desktop.close`, or 30 minutes after its last use (input, watching or driving) |
| An agent's own | `run:<run>` | A computer thread's start; any other agent's first `computer_*` call | When its run ends |
| The computer's real screen | `host:<machine>` | `desktop.open` once you turned it on; a computer thread's start when it is lent to it | `desktop.close`, turning the real screen off, or 30 minutes after its last use; never with a run |

The standing desktop is a named Cua sandbox (`standing-desktop`): stopping suspends it and opening resumes it, so its
home and the sign-ins in it stay. Agents never use it; it is yours. Every desktop reports `booting`, `ready` and `off`
to the broker (`desktop.report`, in order), which keeps `Desktop` rows (with who drives each: `none`, `agent`, `you`)
and posts `desktop.changed` on `fleet`.

```mermaid
stateDiagram-v2
  [*] --> Booting: a computer thread starts, an agent's first computer_* call, or desktop.open
  Booting --> Ready: sidecar "start" returns the screen size
  Ready --> Ready: computer_* actions, screenshots, live screen
  Ready --> Driven: you take over
  Driven --> Ready: you hand back
  Ready --> TornDown: run ends
  TornDown --> [*]
```

- **One desktop per run.** When a computer run starts (or another agent first calls a computer tool), the daemon starts the sandbox sidecar
  (`-sidecar` / `DAEMON_SIDECAR`, e.g. `uv run --project worker/sandbox python -m sandbox cua`) in the background.
  The sidecar boots an ephemeral Cua Linux desktop: `Sandbox.ephemeral(Image.linux(), kind="container")` on the
  `runc` runtime, or gVisor with `SANDBOX_RUNTIME=runsc` where it is installed. The first pull takes about 2 minutes;
  a tool call waits up to 10 minutes for it. Cua telemetry is turned off.
- **How many.** Placement puts at most **4 runs mid-turn** on one machine (the default capacity). A desktop belongs to
  its run, and an idle session keeps its desktop until it closes, so a machine can briefly hold more desktops than
  that while sessions idle.
- **Torn down** when the run ends for any reason: the thread is resolved, stopped, paused, moved to another machine,
  fails, or sits idle 10 minutes after its last turn. The daemon closes the sidecar, which stops the live stream and
  exits the Cua context (the container is removed).
- **What survives.** Nothing inside the desktop. The harness works in the thread's folder on the host, and that
  folder is what a checkpoint carries to the next machine (a git bundle for a worktree, a tar for a plain folder;
  see [threads.md](threads.md#moves-and-checkpoints)). The next run gets a fresh desktop.
- **Live screen and take over.** `screen.watch`, `screen.control` and `screen.input` take a `desktop` id (a `run`
  still names its own). Watching starts a LiveKit VP8 screen-share track from the sidecar (10 fps, max width 1280,
  room `screen-<run>` or `screen-sandbox-<machine>`) when the broker has LiveKit; otherwise, or if it fails, about 3
  JPEG frames per second over the socket. `thumb: true` sends 320 px JPEG thumbnails once a second for lists instead.
  Control makes you the driver: the agent's actions wait until you hand back. Input is `click`, `double`, `move`,
  `drag` (`to_x`, `to_y`), `type`, `paste`, `key` (a name such as esc, tab, enter, arrows, pageup, with held `mods`
  ctrl, option, cmd, shift) and `scroll`, with `button` left or right, through the broker socket. When the driving
  app reports `background: true` or disconnects, the broker hands back after 120 s (`-hand-back`) unless you take
  control again, with `desktop.changed` reason `timeout`. See [apps.md](apps.md#live-screens).
- The sidecar holds no keys. Its tests use a drawn stand-in desktop (`python -m sandbox fake`).

### The real screen (Linux)

A daemon started with `-host-screen` (`DAEMON_HOST_SCREEN`, e.g. `uv run --project worker/sandbox python -m
sandbox host --display :1`) can show the computer's own screen; it reports `Machine.screen.host`. The sidecar's host
backend (`HostBackend` in `worker/sandbox`) reads the X display with `XGetImage` and sends input with XTEST
(`python-xlib`); characters missing from the keymap are typed through a spare keycode. It starts nothing and closes
nothing: your session stays as it is, and paste types the text. It has no shell.

Two switches in Machines > computer > Screen, both off by default and kept in the machine's facts:

- **Show Real Screen** (`machine.decide update {host_screen}`): until it is on, `desktop.open`, watching and control
  of `host:<machine>` are refused (`forbidden`, reason `host_off`). Turning it on needs your passkey or, in the
  Apple apps, Face ID with the device key (step-up in the last 2 minutes, reason `passkey`); turning it off needs
  nothing, hands the screen back, closes it and turns agents off too.
- **Let Agents Use It** (`{agents_on_host}`, only while the screen is on, passkey to turn on): a computer thread placed
  on this computer gets the real screen (`RunAssigned.desktop = host:<machine>`) when no other agent has it, else its
  own sandbox. Its brief says it drives your own desktop and must leave your windows, files and sign-ins alone. The
  run keeps the screen until it ends; turning agents off takes it back at once (the agent's next computer call is
  refused) without closing the screen.

Taking control of the real screen needs your passkey too. While a run has it, `run:<run>` names the real screen: the
broker watches, drives and relays frames for `host:<machine>` and sends them to whoever watches by the run.

Designed, not built ([agent sandboxes](../projects/agent-sandboxes/README.md), 2026-12-10): only a thread whose
needs say `kind: computer` gets the `computer_*` tools, and it runs in a Cua sandbox unless the coordinator states
that the work needs your sign-ins or an app on the real screen, which places it on a computer that lends its screen
to agents.

Not built: macOS desktops (Lume VMs), Windows desktops (Cua Driver or Windows Sandbox), real screens on macOS and
Windows, and Wayland. `Machine.apps` is reported and matched by placement but every sandbox today is the Linux image.

## Scripts

The `script` harness (`adapters/script`) runs one shell command for a schedule: its output is streamed as one
terminal tool call, its exit code decides the turn, and the time limit (default 600 s) ends it with exit 124
(`timed_out`). Scripts run in the bubblewrap sandbox where the machine has one, or on the host where you allowed
`host_scripts` ([security.md](security.md#sandboxing)). Script threads are hidden; their output is the schedule's
run history.

## Adding a harness

1. Write an adapter under `worker/daemon/harness/adapters/<name>` (or a quirks entry if it speaks ACP) and add
   it to the list in `worker/daemon/harness/adapters/adapters.go` (an ACP agent joins through `quirks.All`).
2. Add its key variables to `modelkeys.ByHarness` (`shared/common/modelkeys`; an ACP agent also to its
   quirks' `KeyVars`), teach `worker/daemon/logins/found.go` how to tell it is signed in, and settle in
   `worker/daemon/runner/login.go` what a run takes.
3. Add it to `agents.KnownHarnesses` (`project/agents`) and to the `Agent.harness` comment in `proto/protocol/v1/common.proto`.
4. Record its protocol into `proto/testdata/<harness>/` and teach a fake in `e2e/go/fakes` to replay it, then add the
   e2e test that drives it.
5. Update this page, the contract's section 9, and Settings > Agents in every app.
