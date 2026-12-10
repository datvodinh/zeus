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
   builds them; doctor says when the folder is empty) into `~/.local/bin` (Windows:
   `%LOCALAPPDATA%\daemon`), runs `daemon pair <daemon-url> <code>`, then starts `daemon run` in the background
   (`nohup`, log in `~/.local/state/daemon.log`; Windows: a hidden process). No admin rights are needed.
3. The daemon pins the broker CA from the code's fingerprint, sends its public key and facts, proves the key, and
   waits (up to 15 minutes) while an "approve this computer" card sits in your Inbox. Approve it there, in the
   Add a Machine sheet or from Machines, with its agents. Details of the handshake: [identity.md](identity.md#machine-identity).
4. A pairing that was cut off (the command stopped, the network dropped, the wait ran out) is finished by running
   `daemon pair` again with a new code: the broker knows the computer by its key, keeps the name and role it
   first joined with, asks for the key proof again, and does not ask you twice if you already
   approved it. Until then the computer is `expired`: its Inbox card is resolved, no app offers it, and approving it
   is refused. A computer you removed stays out until its key file is deleted.

The app follows each pairing on the code it made (contract v1.62, `setup_code.updated`): waiting, the computer
joining with its name and system, waiting for your approval, approved, online; or the failure and what to do (code
used, code expired, signature, denied, no approval in time, the command stopped), with New Command. The broker sees
nothing before `daemon pair` reaches it, so after a minute with no word the card lists what to check: the
terminal's error, `curl -I` of the broker's address, and the daemon's log. A code that runs out unused is replaced
with a notice that the command copied before has expired; a used one is never replaced.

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
  B->>Y: an approve this computer card in the Inbox
  Y->>B: approves it, with its agents
  B-->>C: approved
  C->>B: daemon run: one mTLS socket, its certificate signed at every hello
```

The install script does not register a service: the daemon does not restart after a reboot or logout until you start
it again. LaunchAgent, `systemd --user` and logon-task installs from the contract are not built ([gaps.md](../../engineering/gaps.md)).

To pair by hand, or to give a machine checkouts and apps:

```sh
daemon pair https://broker.example.com:8443 'CODE-CODE#fingerprint'
daemon run -repo org/web=/home/me/src/web -repo org/api=/home/me/src/api -app safari \
           -sidecar 'uv run --project /path/to/worker/sandbox python -m sandbox cua'
```
