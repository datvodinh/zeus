# Agent sandboxes

> Status, 2026-12-24: Dropped by the owner, and nothing of it is built. Every thread works in a worktree or a new folder on
> a branch of its own, which is enough; a container for each makes the code more complicated. The desktops that agents
> work on stay as they are ([desktops.md](../../product/infrastructure/desktops.md)). This page stays as it was designed
> on 2026-12-10.
> Scope: `worker/daemon` (runner, desktops, sandbox), `worker/sandbox`, `project/threads` (placement, needs), `proto/`,
> the apps (a computer's switches), `deploy/` (install); contract change yes (`needs.runtime` for agents, a computer's
> host-runs switch); migration none.
> Plan: none.

| Doc | What it holds |
| --- | --- |
| This README | Why, findings, the design and every decision |

## Why

An agent runs in one of four modes ([remote-desktop](../remote-desktop/README.md), owner, 2026-12-09): commands or
computer use, each in a sandbox or on the worker computer. Only computer use in a sandbox (mode 2) is defined from
start to end. Nothing says who chooses between a sandbox and the host, what a sandbox for commands holds, or when
computer use runs on the computer's own screen. Two designs already lean on a sandbox that does not exist for agents:
the run's secrets file is only as private as the run's user ([connectors](../connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10)),
and the coordinator's own workspace is a shell "in the run's sandbox"
([persistent agents](../persistent-agents/README.md#the-coordinators-workspace-2026-12-10)).

## Findings

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | Terminal agents run as the daemon's OS user with the whole file system visible; on Linux with bubblewrap only their network is confined | [infrastructure/sandbox.md](../../product/infrastructure/sandbox.md#sandboxing), Sandboxing; [gaps.md](../../engineering/gaps.md), Agent sandboxes beyond Linux | Mode 1 does not exist for agents; every run on a computer can read every other run's files |
| H2 | `needs.runtime: sandbox\|host` exists, for scheduled scripts only | [agents/threads.md](../../product/agents/threads.md), placement | No way to ask for a sandbox or the host for an agent |
| H3 | Any agent on a computer with the sidecar gets the `computer_*` tools and boots a desktop at its first call | [infrastructure/desktops.md](../../product/infrastructure/desktops.md#computer-use), Desktops and their lifecycle; [gaps.md](../../engineering/gaps.md), Desktops by default | A terminal agent can switch itself into computer use |
| H4 | A computer thread gets the real screen when Let Agents Use It is on and no agent has it, else its own sandbox | [infrastructure/desktops.md](../../product/infrastructure/desktops.md#the-real-screen-linux) | Which screen a thread gets depends on timing, not on what the work needs |
| H5 | Cua sandboxes are Linux containers; the real screen is Linux X11 only | [infrastructure/desktops.md](../../product/infrastructure/desktops.md#the-real-screen-linux), Not built | A Mac or Windows worker offers mode 3 only |
| H6 | Remote-desktop decisions remove taking over a sandbox and the standing sandbox, and send work that needs a person's sign-ins to mode 4 (D21, D26) | [remote-desktop](../remote-desktop/README.md) | Mode 4 becomes the place for signed-in work, with no rule yet for when a thread needs it |

## What stays

- The four modes and the split between a person's remote desktop and agent desktops
  ([remote-desktop](../remote-desktop/README.md)).
- Mode 2 as built: one ephemeral Cua desktop per run, booted by the sidecar, which holds no keys.
- Policy, the Inbox, the egress proxy and checkpoints: a sandbox adds isolation, it does not replace them.
- Placement as a pure function of needs, with a pin when the coordinator has a reason
  ([persistent agents](../persistent-agents/README.md), D2).

## Design

### A sandbox by default

Every agent runs in a sandbox (D1). The host is an exception: the coordinator asks for it per thread with a reason
(`needs.runtime: host`), and placement puts such a thread only on a computer where the person turned host runs on
(D7). That switch is per computer, off by default, and turning it on needs the person's passkey, as Show Real Screen
does. The coordinator follows the same rule for its own workspace (D6).

### Mode 1: a container per thread

A thread working on commands gets one container on the worker it runs on (D2):

- **Inside it:** the thread's worktree, mounted; the harness CLI with its sign-in from the computer's harness home;
  the git credential helper; the run's secrets file, mounted read-only; and the egress proxy as its only way out.
- **The agent may install anything inside it.** It runs as root in the container and as no one on the host, which
  is the "separate task user" the gaps list asks for.
- **It lasts as long as the thread on that worker:** later runs of the thread there reuse it, with what was
  installed. It is removed when the thread resolves or moves; the checkpoint carries the work, as today, and the
  next worker starts a fresh container.

### Mode 2 or mode 4: sandbox unless sign-ins are needed

Computer use runs in a Cua sandbox (mode 2) by default (D3). When the work needs the person's sign-ins, or an app on
the computer's own screen, the coordinator says so in the thread's needs, and placement puts it on a computer that
lends its screen to agents (Let Agents Use This Screen), in mode 4. A thread no longer gets the real screen because it
happened to be free.

### Computer use only when stated

The `computer_*` tools are given only to a thread whose needs say `kind: computer` (D4). A terminal agent that finds it
needs a desktop asks the coordinator, which starts a computer thread.

### Workers by platform

| Worker | Mode 1 | Mode 2 | Mode 3 | Mode 4 |
| --- | --- | --- | --- | --- |
| Linux | Container | Cua Linux container | When host runs are on | Cua driver on the screen (X11 today) |
| macOS | Linux container (Docker or Podman) | Cua Linux container | When host runs are on | Cua driver on the Mac's own screen |
| Windows | Not decided (D9) | Not decided (D9) | When host runs are on | Not decided (D9) |

A Mac worker runs Linux containers for its sandboxes (D5). macOS virtual machines (Lume) come later, for work that
needs macOS apps inside a sandbox.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Who decides between a sandbox (mode 1) and the host (mode 3) for an agent's commands? | A sandbox by default, the host as a stated exception; a setting per computer; the coordinator per thread with no default | A sandbox by default | 70%: H1; the secrets file and the coordinator's workspace need it | A sandbox by default; the coordinator asks for the host with a reason | Owner, 2026-12-10 |
| D2 | What is a mode 1 sandbox? | A container per thread; a container per run; the Cua container for commands too | A container per thread | 65%: installs survive between runs; a move starts clean from the checkpoint | A container per thread | Owner, 2026-12-10 |
| D3 | When does computer use run in a sandbox (mode 2) or on the computer's own screen (mode 4)? | A sandbox unless the work needs sign-ins; the real screen whenever it is lent and free (as built) | A sandbox unless sign-ins are needed | 70%: H4, H6 | A sandbox unless the coordinator states a need for sign-ins or an app on the real screen | Owner, 2026-12-10 |
| D4 | Does any agent on a computer with the sidecar get `computer_*`? | Only a thread whose needs say `kind: computer`; any agent (as built) | Only when stated | 70%: H3; the mode follows from needs | Only when stated | Owner, 2026-12-10 |
| D5 | Which modes does a macOS worker offer? | Linux containers and the host; macOS VMs first; the host only | Linux containers and the host | 60%: Docker and Podman run on a Mac today; Lume later for macOS apps | Linux containers for modes 1 and 2, modes 3 and 4 where allowed; Lume later | Owner, 2026-12-10 |
| D6 | Where does the coordinator's own workspace run? | In a sandbox like any agent; on the host | In a sandbox | 70%: the same rule for every agent | In a sandbox, the host only by the same exception | Owner, 2026-12-10 |
| D7 | What allows host runs on a computer? | The person's switch, off by default, with a passkey; on by default | The person's switch with a passkey | 75%: the host is the person's own computer | A switch per computer, off by default, turned on with a passkey; a thread runs there only when the coordinator asked | Owner, 2026-12-10 |
| D8 | Does a computer thread that also runs commands have one sandbox or two (its mode 1 container and its Cua desktop)? | One: commands run in the Cua container; two | | Open: settled in the plan with a spike on the Cua image | | |
| D9 | What do Windows workers offer? | Linux containers (WSL 2 or Docker); Windows Sandbox; the host only | | Open | | |

## Out of scope

- A person's remote desktop: [remote-desktop](../remote-desktop/README.md).
- macOS virtual machines (Lume) until a project needs macOS apps in a sandbox.
