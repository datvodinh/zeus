# OpenBot compared at the worker: isolation and sign-ins, 2026-12-07

Part of a set that compares how our worker runs agents with how OpenBot does; the
[overview](openbot_worker_overview_2026-12-07.md) has the scope, the method and the summary. This part covers what
keeps an agent inside its lane on the machine: files, network, environment, the OS user, and where agent sign-ins and
keys are kept. Approvals are in [tools and approvals](openbot_worker_tools_2026-12-07.md).

**Result.** The two confine opposite things. We confine the **network** (a proxy per run, enforced on Linux by a
network namespace) and leave files open. OpenBot confines **file writes** (each CLI's own sandbox, or its own Seatbelt
profile on macOS) and leaves the network open. Neither confines reads. Both run agents as the person's own OS user.
OpenBot's default is full access; ours is the proxy on every run.

## How it was gathered

See the [overview](openbot_worker_overview_2026-12-07.md#how-it-was-gathered). Ours at `2011f41d`, theirs at
`4866e0dd` (v0.85.0). GitHub code search hit its rate limit during the OpenBot read, so three searches (`firejail`,
`AppContainer`, `network-outbound`) were not run; their absence below is from reading the files named, not from a
search.

## Files

| | Ours | OpenBot |
| --- | --- | --- |
| Levels | None: every run is the same | Per agent, `full` (the default) or `workspace` (`DEFAULT_AGENT_ACCESS`, `packages/contracts/src/ipc-agents.ts`). An agent may narrow its own or a teammate's level; only the person widens it (`widensAgentSettings`) |
| Agents in a terminal (Claude, Codex, ACP) | The whole host filesystem. On Linux, `bwrap --unshare-net --dev-bind / /`: a new network namespace and nothing else (`runner/sandbox.go`, `netPrefix`) | Workspace level only: Codex `workspace-write` (Codex's own Seatbelt or bubblewrap); Claude the SDK `sandbox` settings with `failIfUnavailable`, plus a PreToolUse hook that denies writes into excluded folders and asks for writes outside the roots (`src/backend/claude-workspace-sandbox.ts`); every other CLI under `sandbox-exec` with `(allow default) (deny file-write*)` and the roots allowed back (`src/backend/process-confinement.ts`) |
| Scripts | Read-only root, home and state hidden, the work folder bound, repositories read-only, new PID, IPC and network namespaces (`runner/sandbox.go`, `sandboxPrefix`) | A minimal environment for routine check scripts (`PATH`, `HOME`, `LANG`, `OPENBOT_*`); no filesystem confinement found |
| Writable roots | Not applicable | The agent's folder, the shared folder, up to 32 added folders, temp (`workspaceWritableRoots`); disk roots, home and OpenBot's data refused |
| Protected files | None | The agent's own settings, hooks, skills and plugins, and project settings (`.claude`, `.codex`, `.cursor`, `.mcp.json`, `.github/hooks`) in every root are never writable; links are resolved one part at a time (at most 40) and a link inside a write area is refused (`fixedRealPath`) |
| Platforms | Linux; macOS and Windows have no file or network confinement (gaps: "Agent sandboxes beyond Linux") | Codex and Claude everywhere their own sandbox runs. Every other CLI only on macOS (`canConfineProcesses`); on Windows and Linux they cannot be set to the workspace level |
| Reads | Not confined | Not confined (`allow default`) |

## Network

| | Ours | OpenBot |
| --- | --- | --- |
| Per run | An egress proxy (`daemon/egress`): HTTP CONNECT and absolute URLs, the proxy resolves names, each new host is decided once by the broker's policy and may wait 2 minutes for a person (`runner/tools.go`, `decideHost`) | None found. Codex `networkAccess: true`, the Seatbelt profile allows network, Claude `enableWeakerNetworkIsolation: true` with no domain list seen |
| Enforced by | On Linux, a network namespace whose only way out is the proxy (`egress-bridge`). On macOS and Windows, `HTTP(S)_PROXY` only, which a process can ignore (gaps: "Egress enforcement off Linux") | Their hosted Docker servers only: a firewall chain that drops private, local and listed addresses (`docs/docker.md`) |
| Exceptions | The VS Code server is outside the proxy (gaps: "VS Code on a worker") | Not applicable |

## The OS user and the environment

| | Ours | OpenBot |
| --- | --- | --- |
| OS user | The daemon's user, the person's own on a personal machine. No task user (gaps) | The app's user, the person's own. User `openbot` in their Docker image |
| Environment | Inherited. Stripped: every provider key and `CLAUDE_CODE_OAUTH_TOKEN` for ACP agents (`quirks.IsKeyVar`), `OPENAI_API_KEY` for Codex, every model key for scripts (`common/modelkeys`). **Claude Code gets the daemon's environment unchanged** (`claudecode.go`, `os.Environ()`) | Inherited (`{ ...process.env, ...agentEnvironment }`). Stripped: nested Claude Code session variables, an inherited `OPENCODE_API_KEY` when a key is stored; a provider's own settings cannot override `PATH`, `HOME`, `NODE_OPTIONS` or its account folder |
| Agent homes | `state/homes/<harness>` for Codex, OpenCode, Gemini CLI and Grok Build (`logins/device.go`, `Home`). Claude Code uses `~/.claude` with project and local settings only and auto memory off | The CLI's real home for the default account; a 0700 folder per added account, set through `CODEX_HOME`, `CLAUDE_CONFIG_DIR`, `GROK_HOME`, `GEMINI_HOME` (`src/backend/agent/provider-account-store.ts`) |
| Git credentials | Our own helper, `daemon git-credential`, asks the daemon over the run's socket | A GitHub connector helper set through `GIT_CONFIG_PARAMETERS`, reading a token file |

## Sign-ins and keys

| | Ours | OpenBot |
| --- | --- | --- |
| Subscription sign-ins | Stay on the worker, in each CLI's own store; the daemon finds them every minute and reports them (`logins/found.go`) | Stay in each CLI's own store: the macOS Keychain, Windows Credential Manager or files (`src/backend/claude-stored-sign-in.ts`) |
| Starting one | Device codes for Codex, OpenCode (ChatGPT) and Grok, raised by a run that needs one and shown in the Inbox (`logins/device.go`). Claude Code, Gemini CLI and the computer-use agent by hand on the worker (gaps: "Sign in from the app") | Device codes for Codex and Grok, a paste flow for Claude (Linux), ACP `authenticate` with sign-in URLs allowed only on Google and Devin hosts (`src/backend/acp-sign-in.ts`) |
| Several accounts | One per harness per worker | Up to 100 per provider, each its own home. A pool picks one per turn, filling the first and keeping 5 to 15% headroom, or spreading (`src/backend/agent/provider-account-pool.ts`) |
| Keys held by the product | None on the worker: model keys come from the daemon's environment; leased secrets never take a model key's name (`runner/login.go`) | Provider keys in one file sealed with Electron `safeStorage` (the OS keyring); without a keyring, AES-256-GCM with its key in a 0600 file beside it (`src/main/secret-storage-cipher.ts`). Agent API keys as plain 0600 files the agent reads by path (`src/backend/agent-api-keys.ts`) |
| Machine identity | An Ed25519 `machine.key`, a 0600 file; the package comment says OS keystore (gaps: "Machine key in the OS keystore") | Not applicable: no machine identity beyond the app's account |
| Redaction | Secret scanner on checkpoints | Every log line through `redactText` (key prefixes, bearer tokens, PEM, JWTs, URL passwords, registered values); MCP values masked in logs and in what the model sees (`packages/logging`, `src/backend/mcp-redaction.ts`) |

## Local attack surface

| | Ours | OpenBot |
| --- | --- | --- |
| Local control | A unix socket per run, `ad-<run>.sock`, for the hook, the MCP server and git credentials | A loopback HTTP server for scripts, only while an agent allows it: a random bearer token, `Host` and `Origin` checked first, files 0600 in a 0700 folder, 30 runs an hour per agent (`src/main/automation-server.ts`) |
| Screen control | The sidecar is a child on stdio; nothing listens | The `cua-driver` socket in a 0700 folder: "whoever reaches it can drive the whole desktop" (their `docs/architecture/computer-use.md`) |
| What a confined agent can read | Everything the daemon's user can, including `state/` | Everything the app's user can. Not tested, but nothing in the profiles stops a workspace-level agent reading the automation token, the fallback key file or other agents' key files |

## Differences that matter to us

1. **We enforce the network and not files; they enforce files and not the network.** An agent of ours can write
   anywhere the person can, including another project's checkout and its own CLI's settings, which OpenBot protects.
   Their protected-files list (agent settings, hooks, `.mcp.json`, `.github/hooks`) is the part an agent most often
   uses to raise its own permissions.
2. **Claude Code inherits every key in the daemon's environment.** The other harnesses have their keys stripped.
3. **Off Linux we have no enforcement at all**, files or network. OpenBot's file confinement works on macOS for every
   agent, using `sandbox-exec`, which is there on every Mac.
4. **One account per harness per worker.** OpenBot pools accounts with headroom per window; we spread load by
   placing threads on other workers instead.
5. **Neither confines reads.** Our `state/` (the machine key, the CLIs' homes) is open to every agent of the same user.

## Not checked

- What Claude Code's own sandbox does with the network when OpenBot passes no domain list.
- Whether OpenBot's Codex policy enforces excluded folders (only the Claude hook does, as read).
- OpenBot's browser egress through a member's computer (`src/main/browser-egress-*.ts`), which is not an agent's
  network.
