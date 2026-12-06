# Agents and harnesses

A **harness** is an agent CLI the daemon drives (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build), or one of two
loops built into the daemon (the computer-use agent and the script runner). An **agent** in Settings is a harness plus
a model, a login and where it may run. The coordinator also runs on these harnesses ([coordinator.md](coordinator.md)).

Recorded protocol facts for each CLI are in [the harness CLI audit](../audits/harness_cli_output_2026-11-23.md); the fakes in `e2e/go/fakes` replay
them in tests.

## The adapter interface

`services/internal/harness/harness.go`. Each adapter registers by name and implements:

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

`Spec` carries the folder, model, first prompt, the native session to resume, an appended system prompt, leased env,
an isolated home folder, the `agent` (or `coordinator`) MCP server, the hook command, an `Ask` callback for in-protocol
approvals, an `APIKeyHelper`, a tool allowlist, and the sandbox command prefix. Adapters never import broker or daemon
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
| Claude Code (`claude-code`) | `claude -p --input-format stream-json --output-format stream-json --verbose --include-partial-messages --permission-mode bypassPermissions --setting-sources project,local --strict-mcp-config --mcp-config <file>` | stream-json, one process across turns | `PreToolUse` hook on `*` (timeout 1800 s) runs `daemon hook` | `CLAUDE_CONFIG_DIR=<state>/homes/claude-code` when a token or key is leased; none on the machine's own sign-in |
| Codex (`codex`) | `codex app-server` | JSON-RPC over stdio: `thread/start`, `turn/start`, `turn/steer`, `turn/interrupt` | Server requests `item/commandExecution/requestApproval`, `item/fileChange/requestApproval` (policy `untrusted`) | `CODEX_HOME=<state>/homes/codex`, or the machine's own Codex home when it is signed in (`codex-key` on an API key) |
| OpenCode (`opencode`) | `opencode acp` | ACP | `session/request_permission` (bash, edit, webfetch set to `ask`) | XDG dirs under `<state>/homes/opencode`; config inline via `OPENCODE_CONFIG_CONTENT` |
| Gemini CLI (`gemini-cli`) | `gemini --acp` | ACP | `session/request_permission` | `GEMINI_CLI_HOME=<state>/homes/gemini-cli`; telemetry and auto-update off |
| Grok Build (`grok-build`) | `grok agent --no-leader stdio` | ACP | `session/request_permission` | `GROK_HOME=<state>/homes/grok-build` |

OpenCode, Gemini CLI and Grok Build share one ACP adapter (`adapters/acp`) with per-agent setup in
`adapters/acp/quirks`. Every adapter:

- starts only the `agent` MCP server Zeus gives it (Claude Code `--strict-mcp-config`, so the account's own
  connectors never load);
- keeps the harness's state in its own home under the daemon's state folder, apart from the person's config, except
  where it runs on the machine's own sign-in (below);
- strips every provider key variable from the inherited environment, so only the leased one reaches it;
- runs the process in its own process group (`harness/procgroup`) so a stop kills its children.

## Logins, limits and fallback

Each harness is signed in once, the way its own CLI signs in. One of your own computers keeps that sign-in and hands
your other computers what a run needs, sealed for each one; the broker never holds it (ADR 0007, contract 17, see
Shared sign-ins below). A computer's own sign-in, the per-computer device sign-in and the API key are the fallbacks,
in that order.

### Shared sign-ins

`login.list` returns one `Login` per harness (`login:<harness>`) with the methods its CLI has (`methods[].command` is
the command you would type). `login.start {harness, method}` picks the keeper and pushes `LoginRun` to it
(`unavailable`, reason `offline`, when no connected computer has the CLI). The keeper is, among connected computers
with the CLI: the one that keeps the sign-in now, else one that hosts a project, else one paired for coordinators,
else the one that connected last. The daemon runs the CLI's own sign-in in an empty scratch home
(`<state>/scratch/<random>`): `codex login --device-auth` through the app-server, OpenCode's and Grok Build's device
sign-in over ACP, `claude setup-token` for Claude. Each step comes back as a `LoginReport` with the login id and
reaches the apps as `login.step` on the fleet stream (`confirm_code`, `open_url`, `paste_code`, then `done` or
`failed`); `login.answer` carries a pasted code or a key, `login.cancel` stops it.

```mermaid
sequenceDiagram
  participant K as Keeper (daemon)
  participant B as Broker
  participant W as Another computer (daemon)
  K->>K: CLI signs in, file kept in <state>/kept/<harness>.json
  K->>B: LoginReport {done, ok, account, plan, expires}
  B->>B: shared_logins: who keeps it (no sign-in)
  W->>B: LeaseGet {run}
  B->>K: LoginSeal {harness, run, W's box key, token}
  K->>K: check token and W's key, seal a LoginGrant for W
  K->>B: LoginSealed {sealed}
  B->>W: Lease {sealed, keeper's box key}
  W->>W: open with its box key, start the run
```

**Kept on the computer.** When the CLI is done the daemon keeps what it wrote (Claude: the token) in
`<state>/kept/<harness>.json` (0600), wipes the scratch home, and reports `done`, `ok` and what it read from the
sign-in: `account`, `plan`, `token_expires_ms`. The broker writes that to `shared_logins` with the computer's id, says
`login.changed`, clears the harness's sign-in items (and the per-computer ones), reads the model list again (on the
keeper, so it lists signed in as runs are) and places threads that were waiting. A token you paste (`login.answer`
with the method `token`, or `credential.set` kind `claude_token`) goes to the keeper in a `LoginRun` and is kept the
same way; with no computer connected yet it waits in the broker's memory until one is.

Runs get it through their lease (`LeaseGet`), as `Lease.sealed`: a `LoginGrant` the keeper sealed for the computer
that asked ([security.md](security.md#sealed-sign-ins)). The same goes for a coordinator turn (`LeaseGet` with `ref`,
the wake).

- **Claude Code** gets its token as `CLAUDE_CODE_OAUTH_TOKEN` (`LoginGrant.env`), in its own config folder.
- **Codex** gets only the access token (`LoginGrant.token`), never the file. The daemon starts Codex in
  `<state>/homes/codex-shared` with `cli_auth_credentials_store = "ephemeral"` and signs it in over the app-server
  with `account/login/start` `chatgptAuthTokens`; nothing is written to disk. When Codex asks for a new token
  (`account/chatgptAuthTokens/refresh`), the daemon leases again and answers with the keeper's current one.
- **Grok Build** and **OpenCode** (OpenAI models) get the file (`LoginGrant.file`), written 0600 into
  `<state>/homes/<harness>-shared`, so the computer's own sign-in is never overwritten. If the CLI renewed the file
  during the run, the daemon seals it for the keeper (`Lease.keeper`) and sends it back (`LoginFileChanged`); the
  broker passes it on as `LoginKeep`, and holds it, still sealed, in `shared_logins.pending` while the keeper is off.
  Signing out removes these files on every computer.

**Renewal.** Only the keeper's copy renews. Codex renews when less than half of the access token's life is left and
at least every `-login-renew` (default 24h): the broker pushes `LoginRenew` to the keeper, which renews its kept file
in a scratch home with the CLI's own call (`account/read` with `refreshToken`), keeps the new file and reports.
Running threads keep going and take the new token at their next refresh. A renewal the vendor refuses
(`refresh_token_reused`, `invalid_grant`, ...) marks the sign-in `expired` with a hint and raises the one item
`login.required` `login:codex`; a network failure is tried again at the next check. Grok Build and OpenCode renew in
file mode only.

**Waiting.** While the shared sign-in is expired, or the computer that keeps it is off (`Lease.away`), a run on a
computer with a sign-in of its own runs on that. On one without, the run waits: its thread goes `needs_you` with
`sign_in = login:<harness>` (the same item, no per-computer one) and the reason "Waiting for you to sign in to ..."
or "Waiting for \<computer\> to come back", and starts by itself when you sign in again or the keeper reconnects. A
Claude Code run always waits for the shared token, because Claude Code's own sign-in cannot be read from outside. A
computer that joins while a shared sign-in exists is not asked for one of its own.

**Sign out.** `login.end` deletes the broker's record and tells every computer; the keeper deletes its copy (a keeper
that is off deletes it when it reconnects). Runs holding it stop and their threads pause ("Signed out", fix "Sign in
again in Agents"); they go on when you sign in again or send them a message. Removing the computer that keeps a
sign-in ends that sign-in (`expired`, "The computer that kept it was removed. Sign in again.").

What follows is how each harness signs in without a shared sign-in.

Subscriptions are the default and API keys the fallback (contract section 9). What each harness gets is in the table
in [security.md](security.md#secrets-the-vault-and-leases). How it plays out:

- **Claude Code**: while no computer keeps a Claude token, the first machine with Claude Code that connects runs
  `claude setup-token` in a terminal (`daemon/logins/claudesetup.go`, broker `logins/claudesetup.go`). Its sign-in page waits in
  the Inbox as "Sign in to Claude for every machine" with Open and a field for the code that page shows (`LoginCode`);
  a wrong code brings a fresh page in the same item (3 tries), and a page unused for 30 minutes (`-setup-page`) is
  replaced by a fresh one, so the item waits until you come to it. The token it prints is kept on
  that machine, so every machine paired later gets it from there, sealed; pasting a token in Credentials ends the
  setup. `credential.list` still shows it as kind `claude_token` (where it is kept, never its value); each run
  gets it as `CLAUDE_CODE_OAUTH_TOKEN`, in its own config folder. Without one, the run uses the machine's own Claude
  sign-in: no `CLAUDE_CONFIG_DIR`, so Claude Code reads the default config folder (or the daemon's own
  `CLAUDE_CONFIG_DIR`). A thread that resumes under the other login, or in a new work folder, has its session copied
  to where the new run looks for it. On a key, the daemon's
  `api-key` helper serves the key to Claude Code's `apiKeyHelper` (TTL 5 minutes), so it is never in the environment.
- **Codex**: no long-lived token. A machine whose Codex is already signed in (`auth.json` in `$CODEX_HOME` or
  `~/.codex`) runs Codex there and is never asked. Otherwise, the first time a machine with Codex connects, the daemon starts a ChatGPT
  device-code sign-in and the Inbox shows "Sign in to ChatGPT on \<machine\>: code ABCD-EFGH". A Codex thread on a
  machine that is not signed in goes `needs_you` and continues by itself once you finish; an expired code is replaced
  in the same Inbox row. On an API key, Codex is signed in over the protocol in a separate home and the sign-in file
  is removed at exit.
- **OpenCode**: OpenAI models use OpenCode's headless ChatGPT sign-in per machine (an Inbox Sign In row). Other
  providers use that provider's key, written to a 0600 file referenced in config. Never the Claude subscription. A
  machine where the ChatGPT flow is unavailable falls back to the key. SuperGrok sign-in is not built.
- **Gemini CLI**: API key only (`GEMINI_API_KEY`); not offered at all without a Google key.
- **Grok Build**: `grok login --device-auth` per machine (Inbox row), or `XAI_API_KEY`. Its own PreToolUse hook fails
  open on timeout, so Zeus takes approvals over ACP instead. The contract says Grok runs only where the network
  namespace holds; placement does not enforce that yet ([gaps.md](../engineering/gaps.md)).

**Usage meters.** Each adapter reports rate-limit samples (`UsageReport`); the broker keeps one meter per login
(`<harness>:subscription`, `<harness>:api_key`) with utilization, window, reset time and spend today, shown in
Settings > Agents and, on the web, all together in Settings > Usage.

**Parallel cap.** A harness's subscription takes at most `max_parallel_per_subscription` runs **mid-turn** at once
(default 3; an agent's own `max_parallel` overrides it). Idle sessions between turns, and runs waiting for you to sign
in, do not hold a slot; a thread paused for room is placed again as soon as one starts waiting.

**At a limit.** When a run's turn ends `limited`, the broker stops the run. If the provider has an API key and today's
spend is under the cap (`daily_spend_cap_usd`, default 20), the thread is placed again at once on the key with
"Continue where you stopped". Otherwise it is `paused` ("Waiting for the limit reset at 16:40") and resumes after the
reset (one hour if the harness reported none). By itself a thread keeps its harness and provider: it only ever falls
back to the same provider's key, and a move to another computer keeps the harness.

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
| Codex | `model/list` on `codex app-server` (paged by `nextCursor`), after the API key sign-in when the run has one | `data[]`: `id`, `displayName`, `description`, `hidden`, `isDefault`, `supportedReasoningEfforts`, `defaultReasoningEffort`. Signed out it lists what the CLI ships with, signed in the account's own list |
| OpenCode, Gemini CLI, Grok Build | ACP `session/new` (unstable `models` in the result), after `authenticate` | `availableModels[]` (`modelId`, `name`) and `currentModelId`. OpenCode lists effort variants as `provider/model/effort`; they fold into the model's `efforts`, and its names `Provider/Model` split into `provider` and `name` |

**Probe.** `models.list {harness, refresh}` answers at once with the stored `Models` (`models[]`, `fetched_ms`,
`cli_version`, `login`, `machine_name`, `error`). When the list is missing, older than an hour, or `refresh` is set,
the broker pushes `ModelsProbe {harness, login, env}` to one online computer with that harness (env is the login's
lease, as `LeaseGet` gives a run; OpenCode gets every stored provider key) and answers with `refreshing: true`. The
daemon runs the adapter's `Lister` in the run's home (`daemon/logins/models.go`) and sends `ModelsReport`. A changed list is
stored (setting `models:<harness>`) and announced on the fleet stream as `models.updated {harness}`; the apps ask
again and update the picker in place. An unchanged list only moves `fetched_ms`. A failed probe keeps the last good
list and records why; with no list, the picker shows the error with Retry (`refresh`). With no computer online the
answer is `error: "offline"` and the web picker asks again when the fleet changes.

**Defaults.** An empty model is the CLI's own default (no `--model`). A new thread takes its agent's model, else the
workspace's "Model for new threads" when its harness lists it, else the CLI's default. The coordinator's first host
has no model set. A thread whose model its CLI stopped listing keeps it, but its next run starts on the default, with
"\<model\> is no longer listed; running on the default" in Details.

## Worker sessions

What the daemon gives every worker (`services/internal/daemon/runner/run.go`):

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
- **The agent MCP tools** (`daemon mcp`, `services/internal/daemon/mcp/tools.go`): `post_progress` (checklist),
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

1. **Claude Code driving the desktop** (the default, on the Claude subscription). Claude Code runs on the host as
   usual and gets the `computer_*` tools on its agent MCP server; each call goes through the daemon to the desktop.
2. **The daemon's own computer-use agent** (`computer-use`, `adapters/computeruse`): a Messages API loop with the
   same tools, for machines without Claude Code. It needs an Anthropic **API key** under today's spend cap (never the
   subscription token) and defaults to `claude-opus-5-5`. Placement offers it only when such a key exists.

Either way, each computer action is checked by policy first (`cu_action`), the daemon waits while you are driving,
acts, waits 300 ms, takes a screenshot (JPEG, max width 1280) and records a `cu_step` event for the filmstrip and a
`step` with the agent's reason and that screenshot for the thread's steps list ([threads.md](threads.md#steps)).

### Desktops and their lifecycle

A computer runs desktops when the daemon has the sidecar (`-sidecar` / `DAEMON_SIDECAR`); it reports that as
`Machine.screen.sandbox`. The daemon's desktop manager (`services/internal/daemon/desktops/`) keeps one sidecar per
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
  (`-sidecar` / `DAEMON_SIDECAR`, e.g. `uv run --project sidecars/sandbox python -m sandbox cua`) in the background.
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

A daemon started with `-host-screen` (`DAEMON_HOST_SCREEN`, e.g. `uv run --project sidecars/sandbox python -m
sandbox host --display :1`) can show the computer's own screen; it reports `Machine.screen.host`. The sidecar's host
backend (`HostBackend` in `sidecars/sandbox`) reads the X display with `XGetImage` and sends input with XTEST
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

Not built: macOS desktops (Lume VMs), Windows desktops (Cua Driver or Windows Sandbox), real screens on macOS and
Windows, and Wayland. `Machine.apps` is reported and matched by placement but every sandbox today is the Linux image.

## Scripts

The `script` harness (`adapters/script`) runs one shell command for a schedule: its output is streamed as one
terminal tool call, its exit code decides the turn, and the time limit (default 600 s) ends it with exit 124
(`timed_out`). Scripts run in the bubblewrap sandbox where the machine has one, or on the host where you allowed
`host_scripts` ([security.md](security.md#sandboxing)). Script threads are hidden; their output is the schedule's
run history.

## Adding a harness

1. Write an adapter under `services/internal/harness/adapters/<name>` (or a quirks entry if it speaks ACP), register
   it in `init()`, and import it in `cmd/daemon` (which also hosts the coordinator).
2. Add its login to `lease.ModelLogin` and its key variables to the quirks so they are stripped from other agents.
3. Add it to `knownHarnesses` (broker) and to the `Agent.harness` comment in `proto/protocol/v1/common.proto`.
4. Record its protocol into `proto/testdata/<harness>/` and teach a fake in `e2e/go/fakes` to replay it, then add the
   e2e test that drives it.
5. Update this page, the contract's section 9, and Settings > Agents in every app.
