# Worker settings

> Status, 2026-12-24: In execution. The owner answered D1 to D16 and approved the spec, the prototype and the plan on
> 2026-12-23 (G.1 to G.3). P1 (the wire, the broker, the daemon, the passkey on Run Outside the Sandbox) is released
> in 1.25.0. P2 (the web page), P3 (checkouts, agent desktops) and P4 (Apple) are released; no worker of the server runs them yet (R.2). P5 waits for the remote desktop's viewer.
> The page is drawn in the new design since [new-look](../finished/new-look/README.md) (2026-12-24): the settings stand under
> Details on the machine's page, the words say "machine", and P5's row goes in beside them
> ([apps.md](../../product/apps.md)). What each setting does is unchanged.
> Scope: `proto/`, `shared/computers`, `broker/` (gateway, fleet), `worker/daemon`, `apps/pwa`, `apps/apple`, `e2e/`;
> contract change yes (one event, one report, fields on `MachineDecide` and `Machine`); migration none (a computer's
> facts are JSON).
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | Why, findings, the design and every decision |
| [plan.md](plan.md) | Constraints, the spikes, five phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state and the stage gates |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/index.html](prototype/index.html) | The worker's page with its settings, wide and on the iPhone, every state, and the options D1, D10 and D12 chose from; dark and light |
| `prototype/*.js`, `prototype/*.css` | Its screens, state and layout. Parts and colors are the app's own styles |

To see the prototype, serve the repository root and open the page:

```sh
python3 -m http.server 8765 --bind 127.0.0.1
# http://127.0.0.1:8765/docs/projects/worker-settings/prototype/index.html
```

## Why

What a worker can do is decided where nobody looks: in the flags of `daemon run`, read once when the daemon starts.
What it is allowed to do is decided on its page in the apps. A permission does nothing until its flag is there, and
the install script writes no flag, so a worker added the way the product tells you to has no editor and no agent
desktops, and its page does not say why. To change that, a person signs in to the computer, edits a service file and
restarts the daemon.

The owner's rule (2026-12-23): a worker is configured from its page, not when its daemon starts.

## Findings

Evidence at `ad29edf0`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | The daemon takes its configuration from flags and `DAEMON_*` variables, once | `worker/daemon/cmd/daemon/main.go:89-125` | Any change needs the computer's shell and a restart |
| H2 | The installed service runs `daemon run` with no flag; only `XDG_CONFIG_HOME` and `DAEMON_STATE_DIR` are carried over | `broker/pkg/userservice/sh.go:45-50,87` | Editor, desktops and real screen are missing on every worker installed by the script |
| H3 | Running the install script again writes the service file anew | `broker/pkg/userservice/sh.go:82-95` | A flag added by hand is lost |
| H4 | This server's own worker has code-server and Docker installed, and its service has no flag | `/usr/bin/code-server`, `/usr/bin/docker`, `daemon.service`, looked at on 2026-12-23 | It offers no editor. Docker alone gives no desktops: see H9 |
| H5 | The apps already hold switches the broker keeps in a computer's facts and pushes to its daemon, now or when it comes back | `broker/pkg/remotedesktop/remotedesktop.go:79-122`, `broker/pkg/snapshots/snapshots.go` | The road for a setting exists; this project does not invent one |
| H6 | The parts get their configuration when the daemon is made, and a hello carries the facts worked out from it | `worker/daemon/daemon.go:142-186` | A setting that changes live needs those parts to take a new value and the facts to be sent again |
| H7 | A hello rebuilds the stored facts key by key from the old ones | `broker/internal/gateway/daemon.go:117` | A new setting not named there is lost at the next connect |
| H8 | The security page promises that a broker that is taken over cannot open an editor on a computer whose owner gave no `-editor` | `docs/product/infrastructure/security.md:98` | This project breaks that row as written (D1, D3) |
| H9 | The promise protects little: a script run goes to the shell as the broker sent it, outside the sandbox when `RunAssigned.sandbox` is false, and no code in the daemon reads `host_scripts` | `worker/daemon/harness/adapters/script/script.go:42`, `worker/daemon/runner/connections.go:58-66`; no `HostScripts` in `worker/daemon` | A broker that is taken over already runs commands there; the page itself calls that out of scope (`security.md:235`) |
| H10 | Turning on Run Outside the Sandbox asks for no passkey, unlike the real screen, the remote desktop and opening an editor | `broker/internal/gateway/handle.go:88`, `broker/pkg/fleet/machines.go:225` | A stolen session can turn it on and schedule a script (D4) |
| H11 | A checkout's folder is shown, read only, to every sandboxed script on the computer | `worker/daemon/runner/connections.go:58-64`, `worker/daemon/doors/jail.go:96` | A checkout set to a home folder would undo the sandbox: a path must be checked, not only stored (D4, D5) |
| H12 | A thread works without `-repo`: the daemon keeps its own clone | [workers.md](../../product/infrastructure/workers.md#the-daemon), `-repo` | Checkouts are for work that lives only on that computer, or has no origin |
| H13 | `-app` is matched by placement, but every sandbox is the Linux image | [desktops.md](../../product/infrastructure/desktops.md#the-real-screen-linux), Not built | A setting for apps would change nothing a person sees |
| H14 | The sandbox sidecar is not installed by the install script and has no download of its own | [gaps.md](../../engineering/gaps.md), Desktops by default | The Agent Desktops row says Not installed until the sidecar is shipped |
| H15 | A broker with no `EDITOR_HOST` hides the editor of every computer, and this server has none | `broker/pkg/fleet/machines.go:133`, `compose.yaml:39`, `.env` looked at on 2026-12-23 | Turning the editor on is not enough: the page must say what the server lacks (D14) |

## What stays

- The flags. They serve capability nodes, tests and a person who runs the daemon by hand (D2 says which one wins).
- What stays on the computer only, whatever the answers: the state and work folders, the release key and update
  timing, the records database (`-records-url` holds a password), Postgres and rclone of your own, harness
  executables, a capability node's commands, model keys and `DAEMON_NO_SANDBOX`.
- The passkey each time an editor is opened, and the editor's own origin
  ([security.md](../../product/infrastructure/security.md#the-editor)).
- Show Real Screen and Let Agents Use It.
- The remote desktop's own wire (`MachineDecide.remote_desktop`, `RemoteSwitch`): its row uses it as it is.
- Only a person changes a setting. The coordinator reads them with the fleet and has no tool to change one.

## Design

### What the page sets

| Setting | Values | In place of | Passkey to turn on |
| --- | --- | --- | --- |
| Editor | Off, or one the daemon found: code-server, openvscode-server, VS Code | `-editor` | Yes |
| Agent Desktops | On, off | `-sidecar` | No: a desktop is a container |
| Close Idle Sessions | After 5, 10, 30 min or 1 hour | `-idle` | No |
| Checkouts | A repository and its folder | `-repo` | Yes, to add one |
| Remote Desktop, once its viewer ships (D16) | On, off | `-remote-helper`, found by itself | Yes, as built |
| Run Outside the Sandbox (there today) | On, off | none | Yes, new (H10) |

Turning anything off, or removing a checkout, asks nothing.

### The computer says what it has, the page chooses

The daemon looks for the tools it knows (each a name and a command written in the daemon) at start and every hour, as
it does for Finish Setup, and reports the names. The app sends a name back, never a command. So the most a broker or a
stolen session can start is an editor the person installed, with the arguments the daemon has for it. Since 2026-12-27
(D6) it is also VS Code, which the daemon installs once it is chosen
([workers.md](../../product/infrastructure/workers.md#installing-vs-code)).

VS Code's own server needs Microsoft's license accepted (`--accept-server-license-terms`), and the product accepts
nothing for a person: its passkey sheet says so and Continue is the acceptance.

### How a setting travels

```mermaid
sequenceDiagram
    participant A as App
    participant B as Broker
    participant D as Daemon
    A->>B: machine.decide {update, settings}
    B->>B: passkey, keep in the computer's facts, audit
    B->>D: machine_settings (now, or after its next hello)
    D->>D: check, apply, keep in the state folder
    D->>B: settings_report {applied, set here, errors, facts}
    B->>A: computer.updated
```

- **The broker keeps what you chose; the daemon says what holds.** The page shows the second. They differ while a
  change is on its way, when it failed, and where a flag wins.
- **The daemon keeps a copy** in its state folder, so a restart without the broker keeps the same settings.
- **A flag wins** (D2): the daemon ignores the setting for it and reports the value as set here. With
  `-lock-settings` (D3) it takes none, and reports all of them so.
- **A setting never chosen is unset**, not off: agent desktops are then on where the sidecar is found (D7), the
  editor off, the idle time 10 minutes.
- **A daemon refuses what it cannot check:** an editor it did not find, or a checkout that is not the top folder of a
  git repository its user owns.
- **Old daemons** report no settings: the page says they come with its next update. An old app ignores the new fields.

### When it applies

A new value holds for what starts after it; an agent in the middle of its work is not stopped. Turning the editor off
closes open editors at once, since that is what the person asked for.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What may the page set for a tool such as the editor? | A: one of the tools the daemon found; B: also a command you type | A | 85%: B makes the page a way to run anything on the worker; a flag still serves an odd path | A | Owner, 2026-12-23 |
| D2 | A flag and the page disagree: which wins? | A: the flag, and the page shows "Set on this computer"; B: the page; C: the flag is only the first value | A | 75%: nobody's setup changes by updating, and the computer has the last word | A | Owner, 2026-12-23 |
| D3 | Can a computer refuse settings from the page altogether? | A: yes, a flag `-lock-settings`; B: no | A | 60%: it keeps H8's promise for those who want it, for one flag; changes if nobody would use it | A: `-lock-settings` | Owner, 2026-12-23 |
| D4 | What asks for your passkey? | A: the editor, Run Outside the Sandbox and adding a checkout; B: every setting; C: the editor only | A | 80%: these reach the computer itself (H10, H11); the others do not | A | Owner, 2026-12-23 |
| D5 | Which other flags come to the page? | A: checkouts, by typing a path; B: checkouts and apps; C: neither for now | A | 60%: H12 says most never need a checkout, H13 that apps do nothing yet | A: checkouts, by path | Owner, 2026-12-23 |
| D6 | A tool is missing: what does the page do? | A: shows the command to run there; B: the daemon installs it when asked | A | 75%: as Finish Setup does; B needs root on most systems and makes us its installer | B for VS Code, in place of A: its own program needs no root, no `PATH` and no new sign-in. A for the rest | Owner, 2026-12-27 (A on 2026-12-23) |
| D7 | What is on without asking once it is found? | A: agent desktops; B: nothing; C: desktops and the editor | A | 65%: the gaps list wants desktops by default and they are contained; an editor is a terminal | A: agent desktops | Owner, 2026-12-23 |
| D8 | A setting changes while agents work: what happens to them? | A: they go on, new work takes it; B: it waits until the worker is idle; C: they restart | A | 85%: B may wait for days on a busy worker | A | Owner, 2026-12-23 |
| D9 | Can you change an offline worker's settings? | A: yes, applied when it is back; B: no | A | 85%: the real screen and remote desktop switches do | A | Owner, 2026-12-23 |
| D10 | Where do the settings stand on the page? | A: a Settings group, Checkouts under it; B: each beside what it is about; C: a page of its own | A | 70%: one place to look, few rows | A | Owner, 2026-12-23 |
| D11 | Which times does Close Idle Sessions offer? | A: 5, 10, 30 min, 1 hour; B: also Never; C: no such row | A | 60%: an open session holds memory, and its desktop; nobody has asked for it yet, which speaks for C | A: 5, 10, 30 min, 1 hour | Owner, 2026-12-23 |
| D12 | Can they be set anywhere else? | A: only on the worker's page; B: also at the end of Add a Machine; C: also defaults for every new worker | A | 65%: B is a small second step once the page exists | A | Owner, 2026-12-23 |
| D13 | Which apps first? | A: the web, then Apple in a phase of its own; B: together | A | 70%: this server cannot build or test the Apple apps; the wire change still lands once, for all | A | Owner, 2026-12-23 |
| D14 | The broker has no address for editors (H15): what does the Editor row do? | A: it says "Not set up on the server" and opens what to do there; B: the row is not there | A | 75%: with B a person looks for the editor and finds no word of it; without either, turning it on does nothing | A | Owner, 2026-12-23 |
| D15 | Which remote desktop options stand on the page? | A: the on and off switch; B: also View only; C: also frame rate and bitrate | A | 80%: picture and sound follow the device that watches, and are automatic ([remote-desktop](../remote-desktop/README.md) D13, D14) | A | Owner, 2026-12-23 |
| D16 | When does the Remote Desktop switch appear? | A: with the viewer; B: in P2, before it | A | 80%: before it, turning it on only sends a still every 30 seconds | A | Owner, 2026-12-23 |

## Out of scope

- Shipping the sandbox sidecar with the install script ([gaps.md](../../engineering/gaps.md), Desktops by default).
- The remote desktop's viewer and the shipping of its helper ([remote-desktop](../remote-desktop/README.md), P2.9 and
  P3), View only, and any choice of its picture (D15).
- Who in a team may change a worker ([team-workspaces](../team-workspaces/README.md)): today the owner.
- Host runs for agents and their switch (dropped with [agent-sandboxes](../agent-sandboxes/README.md)).
