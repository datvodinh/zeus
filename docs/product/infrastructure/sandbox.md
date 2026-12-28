# Sandboxes and egress

Where agent work runs isolated, and how its network traffic leaves the worker.

## Network egress

Code: `worker/daemon/egress`, `worker/daemon/doors/jail.go`.

- Every run gets its own HTTP proxy (CONNECT for TLS, absolute URIs for plain HTTP). The proxy resolves DNS itself
  and asks the broker once per host. Every host is reachable except the block list; the first time a thread reaches
  a host outside the allowlist is an event of the thread ("Reached api.datadoghq.com") and an audit row.
- Allowlist: model APIs (Anthropic, OpenAI and ChatGPT, Google Generative Language, xAI, OpenRouter), GitHub hosts,
  and the npm, PyPI, Go, crates.io registries; a schedule's grant can add hosts. It matters only when Settings >
  Approvals has "Block every website" on (`Settings.network.only_listed_hosts`), which refuses everything else
  without a card.
- **Linux with working bubblewrap:** each agent process runs in its own network namespace whose only way out is a
  bridge to the proxy's unix socket, so a tool that ignores `HTTPS_PROXY` cannot connect directly. Scripts also get a
  read-only file system with the home folder, the daemon state and `/tmp` hidden.
- **macOS, Windows, or Linux without user namespaces:** the proxy is only set through `HTTP(S)_PROXY`. A process that
  ignores it can reach the network directly. Treat egress control as advisory on those machines.
- **The hosts of a run's connections** are on its allowlist once the thread may have the connection: the proxy
  tunnels them like any other host, holds no value and ends no TLS ([secrets.md](secrets.md), Hosts).

```mermaid
flowchart LR
  net((Internet))
  a[Agent process] -->|"Linux with bubblewrap: the namespace's only way out"| p[The run's egress proxy]
  a -->|"elsewhere: HTTPS_PROXY, advisory"| p
  a -.->|"macOS, Windows: a process can go around it"| net
  p -->|once per host| b{Blocked?}
  b -- yes --> x[Refused]
  b -- no --> tun[A tunnel it cannot read] --> net
```

## Sandboxing

What runs where today:

| Work | Isolation |
| --- | --- |
| Terminal agents (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build) | Run as the daemon's OS user with the whole file system visible. Linux with bubblewrap: own network namespace (egress only). Their own sandboxes are not used (Codex runs `danger-full-access`); the policy and the Inbox are the gate |
| Scheduled scripts on a machine that has a sandbox | bubblewrap: no network but the egress bridge, read-only root, home and daemon state hidden, only the run folder writable, new PID and IPC namespaces |
| Scheduled scripts on a machine that has none | Directly on the host, and only where you turned on "Run scripts without a sandbox" (`host_scripts`; on needs your passkey). A schedule with runtime `sandbox` never runs there. A sandbox that is there is always used: the runtime `host` is read as empty |
| Computer-use desktops | A Cua Linux desktop container per run (`ghcr.io/trycua/linux`, runtime `runc` by default, `SANDBOX_RUNTIME=runsc` for gVisor where installed). The agent's files stay on the host; the desktop is thrown away with the run |

Not built: Lume macOS VMs, Windows Sandbox, the rootless Podman or QEMU fallbacks, and running agents as a separate
task user. See [gaps.md](../../engineering/gaps.md).

A thread has no container of its own. It works in a worktree or a new folder, on a branch of its own
([agents.md](../agents/agents.md#worker-sessions)), and the owner decided on 2026-12-24 that this is enough: a container
for each thread would make the code harder for something that agents do not do in practice
([agent sandboxes](../../projects/agent-sandboxes/README.md), dropped).
