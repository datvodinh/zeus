# Onboarding a worker

How a computer is paired with the broker and the daemon installed.

## Pairing and installing

1. In the app: Machines > Add (or onboarding). The broker returns a one-use code valid 10 minutes and the command for each
   OS:

   ```sh
   curl -fsSL <public-url>/v1/install.sh | sh -s -- CODE-CODE#fingerprint          # macOS, Linux
   $env:SETUP_CODE='CODE-CODE#fingerprint'; irm <public-url>/v1/install.ps1 | iex  # Windows
   ```

2. The script downloads `daemon-<os>-<arch>[.exe]` from the broker's downloads folder (the stack's `configure`
   builds them; doctor says when the folder is empty) into `~/.local/bin` (`INSTALL_DIR` picks another folder;
   Windows: `%LOCALAPPDATA%\daemon`), runs `daemon pair <daemon-url> <code>`, then starts the daemon as a user
   service ([The daemon as a user service](#the-daemon-as-a-user-service)). No admin rights are needed.
3. The daemon pins the broker CA from the code's fingerprint, sends its public key and facts, proves the key, and
   waits (up to 15 minutes) while your Inbox asks "Does linux-02 show this code?". Add it there, in the Add a Machine
   sheet or on its page in Machines, with its agents. Details of the handshake:
   [identity.md](identity.md#machine-identity).
4. A pairing that was cut off (the command stopped, the network dropped, the wait ran out) is finished by running
   `daemon pair` again with a new code: the broker knows the computer by its key, keeps the name and role it
   first joined with, asks for the key proof again, and does not ask you twice if you already
   approved it. Until then the computer is `expired`: its Inbox card is resolved, no app offers it, and approving it
   is refused. A computer you removed (or refused) comes
   back the same way, as a new computer: its old key stays out for good, so `daemon pair` makes a new one, joins
   with the same code, and writes the key down once you approve it. What it kept stays on it.

The app follows each pairing on the code it made (contract v1.62, `setup_code.updated`): waiting, the computer joining
with its name and system, waiting for your approval, approved, online; or the failure and what to do (code used, code
expired, signature, denied, no approval in time, the command stopped), with New Command. The broker sees nothing
before `daemon pair` reaches it, so after a minute with no word the sheet lists what to check: the terminal's error,
`curl -I` of the broker's address, and the daemon's log. A code that runs out unused is replaced with a notice that
the command copied before has expired; a used one is never replaced. When the computer waits for you the sheet becomes
that computer: its name, the code to compare with the one it printed, the agents it has, and Yes, Add It, which asks
an owner with a passkey for it ([security.md](security.md)).

```mermaid
sequenceDiagram
  participant Y as You (app)
  participant B as Broker
  participant C as New computer
  Y->>B: Machines, Add
  B-->>Y: a one-use code for 10 minutes, and the install command
  Y->>C: runs the command
  C->>B: downloads the daemon
  C->>B: daemon pair: pins the CA from the code's fingerprint, sends its key and facts
  C->>B: proves the key
  B->>Y: "Does linux-02 show this code?" in the Inbox and in the sheet
  Y->>B: adds it, with its agents
  B-->>C: approved
  C->>B: daemon run: one mTLS socket, its certificate signed at every hello
```

### Finish setup

What keeps a computer from staying on, in its daemon's words: the daemon works it out at start and every hour after
(`worker/daemon/setup`), sends it in its hello and in a heartbeat when it changed, and the broker keeps the last list
in memory beside the computer's load and passes it on as `Machine.setup` (no list while the computer is offline).
The install script prints it last (`daemon setup`), and the apps show it on the computer's page
([apps.md](../apps.md#finish-setup)).

| Key | When | What it says |
| --- | --- | --- |
| `service` | `DAEMON_SERVICE` is unset: no service manager runs the daemon | It won't come back after a reboot; the `--service` command (the broker writes in its own address) |
| `linger` | Linux booted with systemd, and `/var/lib/systemd/linger/<user>` is missing | It stops when you log out; `sudo loginctl enable-linger <user>` |
| `autologin` | macOS with no `autoLoginUser` in `/Library/Preferences/com.apple.loginwindow`, or Windows with `AutoAdminLogon` not `1` | It waits for a login after a reboot; where to turn on automatic login (an administrator, once) |
| `harness` | No agent CLI on the daemon's `PATH` and none given with `-harness-bin` | It can't run projects yet; install Claude Code, Codex or another agent for the account. It goes within a minute of the install |
| `update` | The worker is older than the signed release its broker has (the broker adds this one, not the daemon) | It needs version 1.32.0; it updates itself and gets no new agents until then, and the `--service` command installs it by hand ([updates.md](updates.md#workers-follow-the-broker)) |

A setting the daemon cannot read (linger without systemd, a command that cannot run) leaves its item out.

To pair by hand, or to give a machine checkouts and apps by flags (checkouts are also set on its page on a desk,
[workers.md](workers.md#settings)):

```sh
daemon pair https://broker.example.com:8443 'CODE-CODE#fingerprint'
daemon run -repo org/web=/home/me/src/web -repo org/api=/home/me/src/api -app safari \
           -sidecar 'uv run --project /path/to/worker/sandbox python -m sandbox cua'
```

### The daemon as a user service

The install script runs the daemon as a service of the person who ran it, never as root or an administrator. It
stops a daemon it started before (the service, then any `daemon run` of the same binary), so running the command
again leaves one daemon.

| OS | What it writes | How it starts | After a reboot |
| --- | --- | --- | --- |
| macOS | `~/Library/LaunchAgents/<label>.plist` (`KeepAlive`, `RunAtLoad`; log in `~/Library/Logs/daemon.log`) | `launchctl bootstrap gui/<uid>` | Back once you log in; automatic login brings it back unattended |
| Linux | `~/.config/systemd/user/daemon.service` (`Restart=always`, `RestartSec=5`; log in the journal: `journalctl --user -u daemon`) | `systemctl --user enable` and `restart`, then `loginctl enable-linger` | Back with no login while linger is on; where `enable-linger` needs sudo, Finish setup shows the command |
| Windows | A scheduled task `daemon` for you: at logon, no time limit, one instance; its action is a small loop, `daemon-service.ps1`, that starts `daemon run` again whenever it exits | `Register-ScheduledTask`, `Start-ScheduledTask` | Back once you log in |

The service carries the `PATH` of the shell that ran the script, so the agent CLIs it found are found again, and
`DAEMON_SERVICE` (`launchd`, `systemd` or `task`), which tells the daemon a manager restarts it
([updates.md](updates.md)). The label is a reverse-DNS name from `product.json`'s bundle prefix. A path, `PATH` or
home folder holding a character a service file cannot hold (a newline, `"`, `\`, `<`, `>`, `&`, `%`, `$`; `'` on
Windows) is refused, and the daemon runs without a service.

Where no service manager can be reached (a container, Linux with no user systemd) or `INSTALL_SERVICE=none` is set,
the script starts `daemon run` in the background as before (`nohup`, log in `~/.local/state/daemon.log`; Windows: a
hidden process); it will not come back after a reboot.

A computer installed before the service, or with `INSTALL_SERVICE=none`, gets one without a new code:

```sh
curl -fsSL <public-url>/v1/install.sh | sh -s -- --service                  # macOS, Linux
$env:INSTALL_SERVICE_ONLY=1; irm <public-url>/v1/install.ps1 | iex          # Windows
```

It downloads and checks the daemon as the pairing command does, asks it whether this computer is paired
(`daemon paired`; one that is not is refused and nothing is installed), and writes and starts the service.

Removing the computer does not remove the service: its daemon stays idle under it
([identity.md](identity.md#machine-identity)). To remove it by hand:

```sh
launchctl bootout gui/$(id -u)/<label>; rm ~/Library/LaunchAgents/<label>.plist      # macOS
systemctl --user disable --now daemon; rm ~/.config/systemd/user/daemon.service    # Linux
Unregister-ScheduledTask -TaskName daemon -Confirm:$false                           # Windows
```
