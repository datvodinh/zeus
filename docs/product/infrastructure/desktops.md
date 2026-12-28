# Agent desktops

Computer use: the Cua desktops agents work on and the computer's real screen.

## Computer use

A thread whose needs say `kind: computer` runs on a machine with role `computer`. There are two ways it is driven:

1. **Claude Code driving the desktop** (the default, on Claude Code's own sign-in on that computer). Claude Code runs
   on the host as usual and gets the `computer_*` tools on its agent MCP server; each call goes through the daemon to
   the desktop.
2. **The daemon's own computer-use agent** (`computer-use`, `adapters/computeruse`): a Messages API loop with the
   same tools, for machines without Claude Code. It needs `ANTHROPIC_API_KEY` in the daemon's environment (never a
   subscription) and defaults to `claude-opus-5-5`. Placement offers it only on a computer whose sign-in row for it
   says `yes`, and not while today's spend is over the cap ([harnesses.md](harnesses.md#sign-ins-and-limits)).

Either way, each computer action is checked by policy first, for every harness: a click or key states its intent, the
daemon waits while you are driving, reads the label under it from the desktop (the sidecar's `label_at` and
`focused_label`: AT-SPI names, else OCR with the computer's `tesseract`), and asks as `cu_action:send`, `buy` or
`delete` when the intent or the label says so, else as `cu_action`
([approvals.md](../agents/approvals.md#approvals-and-policy)). Then it acts, waits 300 ms, takes a screenshot (JPEG,
max width 1280) and records a `cu_step` event, the words beside the live picture, and a `step` with the agent's reason
and that screenshot for the thread's steps list ([threads.md](../agents/threads.md#steps)).

### Desktops and their lifecycle

A computer runs desktops when the daemon has the sidecar, found by itself or given with `-sidecar`, and they
were not turned off ([workers.md](workers.md#settings)); it reports that as
`Machine.screen.sandbox`. The daemon's desktop manager (`worker/daemon/desktops/`) keeps one sidecar per
**desktop**, by id. The one of an agent runs in a process of its own beside the daemon, `daemon desk`
(`worker/daemon/desktops/holder`), as the agent does in its keeper; that of the real screen is the daemon's child.

| Desktop | Id | Boots | Stops |
| --- | --- | --- | --- |
| An agent's own | `run:<run>` | A computer thread's start; any other agent's first `computer_*` call | When its run ends |
| The computer's real screen | `host:<machine>` | `desktop.open` once you turned it on; a computer thread's start when it is lent to it | `desktop.close`, turning the real screen off, or 30 minutes after its last use; never with a run |

There is no desktop of your own beside the agents': `desktop.open` and `desktop.close` take only the real screen
(`kind: host`), and any other kind is refused. An agent's desktop is only watched; a person drives only the real
screen. Driving a worker's whole screen from anywhere is the [remote desktop](../../projects/remote-desktop/README.md),
in progress. Every desktop reports `booting`, `ready` and `off`
to the broker (`desktop.report`, in order), which keeps `Desktop` rows (with who drives each: `none`, `agent`, `you`)
and posts `desktop.changed` on `fleet`. Each `desktop.changed` carries the desktop as the broker holds it when the
event is written, one at a time, so the last one an app gets is where the desktop stands: a daemon's `ready` that
lands while `desktop.open` is still finishing is never followed by the open's older `booting`. A report is repeated while the
broker answers `unavailable`, because the project that the run belongs to is away, and on each new connection a daemon says
again how its desktops stand. Each report is answered with who watches the desktop, so a live screen goes on by itself
after a dropped connection, a restart of the broker or an update of the daemon.

```mermaid
stateDiagram-v2
  [*] --> Booting: a computer thread starts, an agent's first computer_* call, or desktop.open of the real screen
  Booting --> Ready: sidecar "start" returns the screen size
  Ready --> Ready: computer_* actions, screenshots, live screen
  Ready --> Driven: you take control of the real screen
  Driven --> Ready: you hand back
  Ready --> TornDown: run ends
  TornDown --> [*]
```

- **One desktop per run.** When a computer run starts (or another agent first calls a computer tool), the daemon starts the sandbox sidecar
  (`sandbox-sidecar cua`, or `-sidecar` / `DAEMON_SIDECAR`, e.g. `uv run --project worker/sandbox python -m sandbox cua`) in the background.
  The sidecar boots an ephemeral Cua Linux desktop: `Sandbox.ephemeral(Image.linux(), kind="container")` on the
  `runc` runtime, or gVisor with `SANDBOX_RUNTIME=runsc` where it is installed. The first pull takes about 2 minutes;
  a tool call waits up to 10 minutes for it. Cua telemetry is turned off.
- **How many.** Placement puts at most **4 runs mid-turn** on one machine (the default capacity). A desktop belongs to
  its run, and an idle session keeps its desktop until it closes, so a machine can briefly hold more desktops than
  that while sessions idle.
- **Torn down** when the run ends for any reason: the thread is resolved, stopped, paused, moved to another machine,
  fails, or sits idle 10 minutes after its last turn. The daemon has the desktop's process end, and the sidecar with it,
  which stops sending frames and exits the Cua context (the container is removed).
- **What survives.** A restart, a crash or an update of the daemon leaves the desktop as it is, and the next daemon goes on
  with it. Nothing inside it survives its run, a move or a restart of the computer. The harness works in the thread's
  folder on the host, and that folder is what a checkpoint carries to the next machine (a git bundle for a worktree, a tar
  for a plain folder; see [placement.md](placement.md#moves-and-checkpoints)). The next run gets a fresh desktop.
- **Live screen.** `screen.watch`, `screen.control` and `screen.input` take a `desktop` id (a `run` still names its
  own). Watching sends about 3 JPEG frames per second over the socket (max width 1280); `thumb: true` sends 320 px
  JPEG thumbnails once a second for lists instead. An agent's desktop is only watched: `screen.control` and
  `screen.input` on a `run:` desktop are refused (`forbidden`, reason `agent_desktop`), and the daemon drops a
  person's input to any desktop but the real screen. On the real screen, control makes you the driver: the agent
  lent it waits until you hand back. Input is `click`, `double`, `move`,
  `drag` (`to_x`, `to_y`), `type`, `paste`, `key` (a name such as esc, tab, enter, arrows, pageup, with held `mods`
  ctrl, option, cmd, shift) and `scroll`, with `button` left or right, through the broker socket. When the driving
  app reports `background: true` or disconnects, the broker hands back after 120 s (`-hand-back`) unless you take
  control again, with `desktop.changed` reason `timeout`. See [apps.md](../apps.md#live-screens).
- The sidecar holds no keys. Its tests use a drawn stand-in desktop (`python -m sandbox fake`).

### Pictures of a computer's own screen

The Machines page shows each computer's screen as one picture, apart from the remote desktop (video) and from the
agents' desktops. Every daemon says in its hello whether it can take them (`screen.snapshots` on its row: `off`, or
`unavailable` with a reason `platform`, `display`, `wayland` or `permission`); an older daemon says nothing and its
row has none. It is off for every computer until you turn it on: `machine.decide {screen_snapshots: true}` needs your
passkey (step-up, else `forbidden`, reason `passkey`), refuses a computer that cannot with `unavailable` and its
reason, and turning it off needs nothing. It turns on nothing else: not the remote desktop, not the real screen, not
agents on it, and turning those on does not turn it on. The broker keeps the switch in the computer's facts
(`snapshots`, `snapshotsWhy`, `snapshotsOn`, and `snapshotsStillMs`, when the newest was taken), audits each change (`machine.screen_snapshots`) and tells the daemon
(`SnapshotSwitch`) now or when it comes back. The daemon stops whenever its connection ends and starts again only when
the broker says on, so one switched off while the computer was away stays off.

With it on, the daemon takes a picture every 30 seconds, only while the screen is in use (keyboard or pointer input in
the last 2 minutes, `snapshots.Default`) and never while it is locked; a computer that is idle, locked, or whose use
cannot be read sends none, and its last picture simply grows older. It sends the JPEG as a `ScreenFrame` of
`snapshot:<machine>` (not a cover) and says `snapshot.report` (`on`, or `unavailable` with a reason). The broker takes
the machine from the connection, never from the desktop string, so a computer can only send a picture of itself.
How it reads use and lock:

| OS | Picture | Input and lock |
| --- | --- | --- |
| macOS | CoreGraphics display copy, needs Screen Recording (the daemon asks once per run, else says `permission`) | seconds since the last event of the session; `CGSSessionScreenIsLocked` |
| Windows | GDI screen copy | `GetLastInputInfo`; the input desktop is not the person's (lock screen) |
| Linux | the X11 root window over the wire protocol (no helper, no flags) | the X server's screen saver extension (idle time, saver on) and systemd-logind's `LockedHint` of the daemon's session, else of the user's graphical one |
| Wayland, no `DISPLAY`, other | none: `wayland`, `display` or `platform` | none |

The picture (2 MB at most) is held in the broker's memory only: never in the database, the bucket, a backup or a log. The newest
stays on the row while the computer is idle or offline (`still_ms` is when it was taken, so its age grows; an offline
computer with the switch on says `unavailable`, reason `away`). It is dropped when the switch goes off (the row
changes to `off`, `still_ms` 0, which is how every app deletes its copy; a picture still on its way is refused), when
the computer is removed, and when the broker restarts. A restart keeps only `still_ms`, so the phone's copy of the last
picture stands until a newer one comes; turning the switch off or on again clears it, and with it every copy. `screen.watch {desktop: snapshot:<machine>, on, thumb}` sends an
app the newest at once and each one after; only the workspace's own signed-in apps are viewers, and a workspace
never reaches another's computers.

### The remote desktop

A person sees, hears and drives a computer's own screen as video, apart from the agents' desktops
([project](../../projects/remote-desktop/README.md), built in part). A daemon started with `-remote-helper` and
`-remote-sunshine` (the capture helper and the encoder it starts) offers one: its row's `screen.remote` says
`off`. `machine.decide {remote_desktop: true}` turns it on with your passkey (step-up, else `forbidden`, reason
`passkey`); off needs nothing. A computer without the helper is refused `unavailable`, reason `helper`. The broker
keeps the switch in the computer's facts and tells the daemon (`RemoteSwitch`) now or when it comes back.

While it is on, the helper takes a still of the screen every 30 seconds. The daemon sends it as a `ScreenFrame` of
`remote:<machine>`; the broker keeps only the newest, in memory, never on disk or in the bucket, and forgets it when
the switch goes off or the computer goes away. `screen.watch {desktop: remote:<machine>, on}` sends an app the newest
still at once and each one after. The row's state is `allow` until the first still (a Mac asks its owner for Screen
Recording first), then `ready` with `still_ms`; `unavailable` with reason `away` while the computer is offline, or
`quic` when the computer could not reach the media process.

`remote.watch {machine, on: true, codecs}` opens it as video. The broker opens the computer's session on the media
process (one however many apps watch), tells the daemon to link to it over QUIC with its machine certificate
(`ScreenWatch` with the session, the media process's address and the codec: the app's first the computer's encoder
gives, else H.264), and answers `ScreenLive`: the media process's offer for this app and a TURN server with a
username and password good for this watch only. The computer encodes one codec at a time, h264 or hevc, the best that
everyone watching asks for (the web app asks for hevc only once it is picked): when an app that opens it changes
which one that is, the broker starts the session again in it (the daemon starts its helper again), the driver has to take control anew, and the other apps open it again by
themselves. The app answers with `remote.answer {session, sdp}`. Opening it
again starts the app's peer connection afresh; `on: false`, or the app going away, takes it off, and the last one
off closes the session, as do turning it off and the computer going away. Refused: `unavailable` with reason
`helper` (no capture helper), `media` (the broker runs no media process, [run-a-broker.md](run-a-broker.md)) or
`away` (offline); `conflict` while it is off. `screen.control {desktop: remote:<machine>, take_over}` makes the app
that watches it the driver, and hands it back; taking it needs your passkey too, and only the app that drives can
hand it back. The row says `driver` (`you` or `none`) and how many `viewers`.

The driver's input goes over the peer connection, one `RemoteInput` (protobuf) a message: pointer moves on the
channel `moves`, which never sends a lost one again, and the rest in order on `input`. A click's place goes on `input`
just before it, so a lost move never puts the click somewhere else. The media process drops input from any other
viewer, and a message the computer could not be sent. Keys and buttons go down and up as they are held, and everything
held is let go when the driver changes or leaves.

The web app shows it ([apps.md](../apps.md#the-remote-desktop-web)); the Apple apps and the Tauri shell do not yet.
Not built either: the hand back by the broker when the driving app goes quiet (the web app hands back by itself), the
one-driver lock with an agent using the screen (mode 4), telling an app that another of yours took control, and a
released daemon with the capture helper beside it
([gaps.md](../../engineering/gaps.md#threads-from-threads-desktops-and-delegation-contract-14-designed-2026-11-27)).

### The real screen (Linux)

A daemon started with `-host-screen` (`DAEMON_HOST_SCREEN`, e.g. `uv run --project worker/sandbox python -m
sandbox host --display :1`) can show the computer's own screen; it reports `Machine.screen.host`. The sidecar's host
backend (`HostBackend` in `worker/sandbox`) reads the X display with `XGetImage` and sends input with XTEST
(`python-xlib`); characters missing from the keymap are typed through a spare keycode. It starts nothing and closes
nothing: your session stays as it is, and paste types the text. It has no shell.

Two facts of the machine say who may use it. Adding a machine takes your passkey and allows both, so the apps have no
switch for them; one that was added before and has one off keeps it so until you remove it and add it again, or until
you turn it on where the screen itself is opened (Turn On):

- **You may control its screen** (`machine.decide update {host_screen}`): until it is on, `desktop.open`, watching and control
  of `host:<machine>` are refused (`forbidden`, reason `host_off`). Turning it on needs your passkey or, in the Apple
  apps, Face ID with the device key (step-up in the last 2 minutes, reason `passkey`); turning it off needs nothing,
  hands the screen back, closes it and turns agents off too.
- **Agents may use it** (`{agents_on_host}`, only while the screen is on, passkey to turn on): a computer thread
  placed on this computer works on a desktop of its own, and gets the real screen (`RunAssigned.desktop =
  host:<machine>`) only when its task needs it (`Needs.real_screen`, or apps it names) or when the computer can give it
  no desktop, and no other agent has it. Its brief says it drives your own desktop and must leave your windows, files and sign-ins
  alone. The run keeps the screen until it ends; turning agents off takes it back at once (the agent's next computer
  call is refused) without closing the screen.

Taking control of the real screen needs your passkey too. While a run has it, `run:<run>` names the real screen: the
broker watches, drives and relays frames for `host:<machine>` and sends them to whoever watches by the run.

Not built: macOS desktops (Lume VMs), Windows desktops (Cua Driver or Windows Sandbox), real screens on macOS and
Windows, and Wayland. `Machine.apps` is reported and matched by placement but every sandbox today is the Linux image.
