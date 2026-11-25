# Machines and the daemon

## Roles

| Role | Takes | Needs |
| --- | --- | --- |
| `code` | Terminal agent work (`needs.kind: code`) | At least one harness CLI on `PATH`, or the script runner |
| `computer` | Code work and computer-use work (`needs.kind: computer`) | Docker (for the Cua desktop) and a sandbox sidecar command (`-sidecar`) |
| `capability` | Only typed commands from its commands file; never agent sessions | A commands file (`-commands`) and the node's own credentials in its environment |

The role, name and environment (`dev`, `staging`, `prod`) come from the setup code you created. You can change the
environment and which agents may run there later (Machines > the machine, `machine.decide update`).

## Pairing and installing

1. In the app: Machines > Add (or onboarding). Pick a name, role and environment; the broker returns a one-use code
   valid 10 minutes and the command for each OS:

   ```sh
   curl -fsSL <public-url>/v1/install.sh | sh -s -- CODE-CODE#fingerprint          # macOS, Linux
   $env:SETUP_CODE='CODE-CODE#fingerprint'; irm <public-url>/v1/install.ps1 | iex  # Windows
   ```

2. The script downloads `daemon-<os>-<arch>[.exe]` from the broker's downloads folder into `~/.local/bin` (Windows:
   `%LOCALAPPDATA%\daemon`), runs `daemon pair <daemon-url> <code>`, then starts `daemon run` as a user service that
   comes back after a reboot. No admin rights are needed. Log in `~/.local/state/daemon.log` (Windows: `daemon.log` in
   the install folder).
3. The daemon pins the broker CA from the code's fingerprint, sends its public key and facts, proves the key, and
   waits (up to 15 minutes) while an "approve this computer" card sits in your Inbox. Approve it there or from
   Machines. Details of the handshake: [security.md](security.md#machine-identity).

| OS | Service | Starts again |
| --- | --- | --- |
| macOS | LaunchAgent `~/Library/LaunchAgents/daemon.agent.plist`, `KeepAlive` | At login |
| Linux | `systemd --user` unit `~/.config/systemd/user/daemon.service`, `Restart=always` | At boot when linger is on (the script runs `loginctl enable-linger`; if that needs admin it prints `sudo loginctl enable-linger <you>`), else at login |
| Windows | Scheduled task `daemon` at logon, restarted on failure (else the `HKCU\…\Run` key) | At sign-in |
| Other | `nohup` | Not until you run `daemon run` again |

The service keeps the `PATH` of the shell that ran the script, so harness CLIs in `~/.local/bin` or nvm are found. To
give the machine computer-use desktops, set `DAEMON_SIDECAR` for the install and the service keeps it:

```sh
curl -fsSL <public-url>/v1/install.sh | DAEMON_SIDECAR='uv run --project /path/to/sidecars/sandbox python -m sandbox cua' sh -s -- CODE-CODE#fingerprint
```

After a self-update the daemon exits once the new version is healthy, and the service starts it again on the new
binary. Stop it with `systemctl --user disable --now daemon.service` or `launchctl bootout gui/$(id -u)/daemon.agent`.

To pair by hand, or to give a machine checkouts and apps:

```sh
daemon pair https://broker.example.com:8443 'CODE-CODE#fingerprint'
daemon run -repo org/web=/home/me/src/web -repo org/api=/home/me/src/api -app safari \
           -sidecar 'uv run --project /path/to/sidecars/sandbox python -m sandbox cua'
```

## The daemon

`services/cmd/daemon`. Subcommands:

| Command | What |
| --- | --- |
| `daemon pair <daemon-url> <code#fingerprint>` | Pair this machine |
| `daemon run` | Connect and take work |
| `daemon version` | Print the version |
| `daemon hook`, `daemon mcp`, `daemon api-key`, `daemon git-credential`, `daemon egress-bridge` | Helpers each harness session starts; they call back on the run's unix socket. Not for people |

`run` flags:

| Flag | Meaning |
| --- | --- |
| `-state` (`DAEMON_STATE_DIR`) | State folder; default `<user config dir>/app-daemon` (`~/.config` on Linux, `~/Library/Application Support` on macOS, `%AppData%` on Windows) |
| `-work` | Per-thread folders; default `<state>/work` |
| `-repo name=path` | A checkout threads may work in (repeatable); reported to the broker and used for placement and worktrees |
| `-app name` | An app this computer can drive (repeatable); matched against `needs.apps` |
| `-harness-bin name=path` | Override a harness executable (repeatable) |
| `-sidecar` (`DAEMON_SIDECAR`) | Command that starts the sandbox sidecar; without it the machine offers no computer-use |
| `-idle` | Close a session's process this long after its last turn (default 10m) |
| `-commands` | A capability node's commands file |
| `-release-key` | Release public key to pin at install (built in with `-ldflags`) |
| `-update-health` | How long a new version has to connect before rollback (default 1m) |

`DAEMON_NO_SANDBOX=1` turns off the bubblewrap sandbox probe.

State folder contents (all files 0600 in a 0700 folder): `machine.key` (Ed25519), the machine cert and the broker CA,
the machine id and daemon URL, the pinned release key, `homes/<harness>` (each harness's own config and sign-ins),
`work/<thread id>` (thread folders and worktrees), and markers such as `codex-login-offered`.

### Connection

The daemon keeps one WebSocket to `<daemon-url>/v1/daemon` over mutual TLS, answers the broker's challenge, and then
sends a heartbeat every 15 seconds listing the runs it holds. The broker marks it offline after two missed
heartbeats, and moves its runs elsewhere if it stays away for a minute. On reconnect the broker re-sends runs that were still queued or starting, and each
heartbeat reconciles: a run the daemon holds that the broker has ended or moved elsewhere is cancelled. Reconnects back off from 1 s to
30 s. Requests made while the socket is down wait for the next connection and retry.

### What it reports

At pairing and every hello: hostname, OS (`macos`, `linux`, `windows`), architecture, version, the harnesses it
found, its repos and apps, whether it can sandbox scripts (`bwrap` with a working network namespace), and for a node
its commands. Facts are reported by the machine; placement trusts them.

## Capability nodes

A node is a daemon with role `capability` and a commands file. It answers typed commands with its own credentials,
so production secrets never leave the production machine.

```json
{
  "commands": [
    {
      "name": "failed_orders",
      "description": "Orders that failed in the last N hours",
      "args": [{ "name": "hours", "type": "int", "min": 1, "max": 48 }],
      "returns": "rows, max 100",
      "write": false,
      "run": ["psql", "-At", "-c", "select id, error from orders where failed_at > now() - interval '{{hours}} hours'"],
      "secrets": ["PGPASSWORD"],
      "timeout_s": 30,
      "max_rows": 100
    }
  ]
}
```

- Unknown fields are refused. Arguments are `int` (with `min`/`max`) or `string` (with `enum` or a whole-string
  `pattern`), optionally `optional`.
- `run` is an argv template with `{{arg}}` placeholders; it runs without a shell, with only the variables in
  `secrets` from the node's own environment. Output is capped (rows and bytes) and those secret values are redacted.
- Threads call it with `capability_call(node, command, args)`; it shows in `sessions_list` as `n_<machine>`. Approval
  rules and limits: [security.md](security.md#capability-nodes). The node's page in Machines lists its recent calls.

## Self-update

Build each daemon with the version and release key, sign the folder, and the broker offers it:

```sh
go run ./cmd/release keygen -out release.key        # once; keep it offline. Prints the public key
go build -ldflags "-X example.com/app/services/internal/common.Version=1.2.0 \
  -X example.com/app/services/internal/common.ReleaseKey=<public key>" -o downloads/daemon-linux-amd64 ./cmd/daemon
go run ./cmd/release sign -key release.key -version 1.2.0 downloads/   # writes release.json and release.json.sig
```

The broker notices a new `release.json` within 30 s and offers it to every connected daemon on another version. Each
daemon checks the signature against the key it pinned at install, takes only newer versions, verifies the binary's
SHA-256, waits until no work runs, swaps (keeping `daemon.old`), and rolls back if the new binary does not connect
within a minute. Windows uses the same scheme; a real Windows worker is not yet verified.
