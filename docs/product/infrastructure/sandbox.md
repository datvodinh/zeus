# Sandboxes and egress

Where agent work runs isolated, and how its network traffic leaves the worker.

## Network egress

Code: `worker/daemon/egress`, `worker/daemon/runner/sandbox.go`.

- Every run gets its own HTTP proxy (CONNECT for TLS, absolute URIs for plain HTTP). The proxy resolves DNS itself
  and asks the broker once per host. Every host is reachable except the block list; the first time a thread reaches
  a host outside the allowlist is a quiet line in its Details ("Reached api.datadoghq.com") and an audit row.
- Allowlist: model APIs (Anthropic, OpenAI and ChatGPT, Google Generative Language, xAI, OpenRouter), GitHub hosts,
  and the npm, PyPI, Go, crates.io registries; a schedule's grant can add hosts. It matters only when Settings >
  Network is set to "only listed hosts" (`Settings.network.only_listed_hosts`), which refuses everything else
  without a card.
- **Linux with working bubblewrap:** each agent process runs in its own network namespace whose only way out is a
  bridge to the proxy's unix socket, so a tool that ignores `HTTPS_PROXY` cannot connect directly. Scripts also get a
  read-only file system with the home folder, the daemon state and `/tmp` hidden.
- **macOS, Windows, or Linux without user namespaces:** the proxy is only set through `HTTP(S)_PROXY`. A process that
  ignores it can reach the network directly. Treat egress control as advisory on those machines. A connection's
  values still go only through the proxy: a process that goes around it sends the stand-in.
- **The hosts of a run's connections** are the only ones whose TLS the proxy ends, to put their values in
  (Secrets, Stand-ins).

```mermaid
flowchart LR
  net((Internet))
  a[Agent process] -->|"Linux with bubblewrap: the namespace's only way out"| p[The run's egress proxy]
  a -->|"elsewhere: HTTPS_PROXY, advisory"| p
  a -.->|"macOS, Windows: a process can go around it"| net
  p -->|once per host| b{Blocked?}
  b -- yes --> x[Refused]
  b -- no --> t{A host of the run's connections?}
  t -- no --> tun[A tunnel it cannot read] --> net
  t -- yes --> sw[Ends TLS, puts the values in for the stand-ins] --> net
```

## Sandboxing

What runs where today:

| Work | Isolation |
| --- | --- |
| Terminal agents (Claude Code, Codex, OpenCode, Gemini CLI, Grok Build) | Run as the daemon's OS user with the whole file system visible. Linux with bubblewrap: own network namespace (egress only). Their own sandboxes are not used (Codex runs `danger-full-access`); the policy and the Inbox are the gate |
| Scheduled scripts with runtime `sandbox` (or empty, where available) | bubblewrap: no network but the egress bridge, read-only root, home and daemon state hidden, only the run folder writable, new PID and IPC namespaces |
| Scheduled scripts with runtime `host` | Directly on the host, only on machines where you turned on `host_scripts`. Switching a schedule to `host` asks for no approval today ([gaps.md](../../engineering/gaps.md#machines-and-operations)) |
| Computer-use desktops | A Cua Linux desktop container per run (`ghcr.io/trycua/linux`, runtime `runc` by default, `SANDBOX_RUNTIME=runsc` for gVisor where installed). The agent's files stay on the host; the desktop is thrown away with the run |

Not built: Lume macOS VMs, Windows Sandbox, the rootless Podman or QEMU fallbacks, and running agents as a separate
task user. See [gaps.md](../../engineering/gaps.md).

Designed, not built ([agent sandboxes](../../projects/agent-sandboxes/README.md), 2026-12-10): every agent runs in a
sandbox by default, a container per thread for commands with its worktree, harness, secrets file and the egress
proxy as its only way out. The host is an exception the coordinator asks for with a reason, only on a computer where
you turned host runs on with your passkey.
