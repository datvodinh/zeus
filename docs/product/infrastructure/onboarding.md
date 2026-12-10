# Onboarding a worker

How a computer is paired with the broker and the daemon installed.

## Pairing and installing

1. In the app: Machines > Add (or onboarding). The broker returns a one-use code valid 10 minutes and the command for each
   OS:

   ```sh
   curl -fsSL <public-url>/v1/install.sh | sh -s -- CODE-CODE#fingerprint          # macOS, Linux
   $env:SETUP_CODE='CODE-CODE#fingerprint'; irm <public-url>/v1/install.ps1 | iex  # Windows
   ```

2. The script downloads `daemon-<os>-<arch>[.exe]` from the broker's downloads folder into `~/.local/bin` (Windows:
   `%LOCALAPPDATA%\daemon`), runs `daemon pair <daemon-url> <code>`, then starts `daemon run` in the background
   (`nohup`, log in `~/.local/state/daemon.log`; Windows: a hidden process). No admin rights are needed.
3. The daemon pins the broker CA from the code's fingerprint, sends its public key and facts, proves the key, and
   waits (up to 15 minutes) while an "approve this computer" card sits in your Inbox. Approve it there, in the
   Add a Machine sheet or from Machines, with its agents. Details of the handshake: [identity.md](identity.md#machine-identity).
4. A pairing that was cut off (the command stopped, the network dropped, the wait ran out) is finished by running
   `daemon pair` again with a new code: the broker knows the computer by its key, keeps the name and role it
   first joined with, asks for the key proof again, and does not ask you twice if you already
   approved it. A computer you removed stays out until its key file is deleted.

The install script does not register a service: the daemon does not restart after a reboot or logout until you start
it again. LaunchAgent, `systemd --user` and logon-task installs from the contract are not built ([gaps.md](../../engineering/gaps.md)).

To pair by hand, or to give a machine checkouts and apps:

```sh
daemon pair https://broker.example.com:8443 'CODE-CODE#fingerprint'
daemon run -repo org/web=/home/me/src/web -repo org/api=/home/me/src/api -app safari \
           -sidecar 'uv run --project /path/to/worker/sandbox python -m sandbox cua'
```
