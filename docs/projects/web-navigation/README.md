# Web app navigation: projects, workers, connections, usage

> Status, 2026-12-15: Ready to finish. Phases 1 (the web shell, from what the broker already sends), 2 (a worker's
> hardware, load, description and labels), 3 (VS Code on a worker and from a thread, run with VS Code's own server on 2026-12-15) and 4 (the
> sign-ins found on a worker, no shared sign-in and no model key in the vault, connections with several values) are
> built and run on the server. Phases 5 and 6 were overtaken: the exact Mac copy keeps the Mac's names,
> [web-catches-up](../finished/web-catches-up/README.md) built the phone layout, and
> [apple-apps-finish](../apple-apps-finish/README.md) built phase 4's Apple tasks. Left: phase 4's three Apple items, which
> wait for Xcode, and an `EDITOR_HOST` in the server's `.env`.
> **The navigation is superseded (2026-12-07):** the owner chose that the web app copies the Mac app screen for screen
> ("exact Mac copy"). The sidebar, the agents list beside the chat and the Workers and Connections names below are
> replaced by the Mac's sidebar, Overview and names ([apps.md](../../product/apps.md#web-app)); the pages this project
> built stay, where the Mac puts them, drawn anew in [new-look](../finished/new-look/README.md) (2026-12-24). The owner answered every question (1 to 9 on 2026-12-06, 10 the same day when phase 4 began).
> Scope: `apps/client` only for the screens; the broker, the daemon and `proto/` for what the screens need that is not
> on the wire yet; a change to `docs/product/interaction-contract.md` (sections 5 to 7); no migration decided.
> Plan: [plan.md](plan.md), which also holds the checklists.

| File | Holds |
| --- | --- |
| [plan.md](plan.md) | Phases, the tasks of each, the test design, the release plan |
| [prototype/index.html](prototype/index.html) | The prototype: every screen below, clickable, dark and light |
| `prototype/*.js`, `prototype/*.css` | Its sample data, one file per screen, and its styles. Colors are read from `packages/tokens` and `packages/ui/src/styles/theme.css` |

To see it, serve the repository root and open the page (it loads the app's own tokens by a relative path):

```sh
python3 -m http.server 8765 --bind 127.0.0.1
# http://127.0.0.1:8765/docs/projects/web-navigation/prototype/index.html
```

## Why

The web app's sidebar today is a project with four pages (Chat, Threads, Schedules, Library), then Inbox, Machines,
Agents and Credentials, with Settings behind the avatar (`apps/client/src/app/App.tsx`, `Sidebar`). The owner wants
the web app (the PWA) reshaped around four sections, taking the chat and usage pages of another product ("openbot")
as the reference:

1. **Projects**, each with a Chat view and an Artifacts view.
2. **Workers**: every computer connected to the broker, its hardware and system, its role and notes, and adding one.
3. **Connections**.
4. **Usage and settings**.

Only the web app changes. The iPhone, iPad and Mac apps keep their navigation.

The reference product was not looked at: no link or screen of it was given. The prototype follows the owner's
description and this repository's design system, and the owner accepted it as it is (question 1).

## The design

```mermaid
flowchart LR
  side[Sidebar] --> inbox[Inbox]
  side --> proj[Projects]
  proj --> chat[Chat]
  proj --> art[Artifacts]
  proj --> sched[Schedules]
  chat --> coord[Coordinator]
  chat --> agent[One chat per agent]
  art --> files[Files: VS Code on a worker]
  art --> assets[Assets: the project's bucket]
  side --> workers[Workers]
  workers --> wdet[Hardware, system, role, notes]
  workers --> add[Add worker]
  side --> conn[Connections]
  side --> acct[Usage and settings]
```

| Today | In the prototype |
| --- | --- |
| Project > Chat | Project > Chat, with the coordinator's chat on the right |
| Project > Threads, and a thread's page | The list of agents beside the chat. An agent is a thread: opening one is talking to that thread |
| Project > Library | Project > Artifacts > Assets |
| Project > Schedules | Project > Schedules, a third view |
| Machines | Workers |
| Agents (sign-ins, models, limits) | Meters and limits under Usage; which sign-ins a worker has, on its Workers page. The broker stores no sign-in |
| Credentials | Connections |
| Settings | Usage and settings |
| Inbox | Inbox, kept above the sections |

### Sidebar

Search, Inbox with its count, then three headed sections: Projects (each row carries the project's icon from `design/icons.json` and opens to Chat, Artifacts and Schedules, with a plus
for New Project), Workers (with how many are online and a plus for Add Worker) and Connections. At the bottom, the
fullest subscription's meter opens Usage, and the account row opens Settings. Under 760 wide the sidebar is a drawer.

### Project > Chat

Two columns. The left one lists the coordinator, then every agent the coordinator started in this project with its
state line and a count when it needs you. The right one is the chat with whichever is chosen:

- **Coordinator:** today's project chat: your messages, its replies with thread tags, posts from threads, questions.
- **An agent:** that thread's own conversation (its tool rows and replies), with its task and state line in the head
  and "Open its files", which opens Artifacts.

No worker or harness name appears in either chat: an agent is known by its task (contract section 7 stays).

### Project > Artifacts

- **Files.** The full VS Code, running on a worker and shown in the page, from the first release. A row of the workers that hold this project's work
  (the coordinator's and each agent's) picks which one. The status bar names the thread's branch and the agent
  editing there, by its task. Files stay on the worker.
- **Assets.** The images and videos in the project's S3 folder as tiles, with a detail column: kind, size,
  dimensions, the thread that made it, and Download, Copy link, Send to chat.

### Project > Schedules

The project's schedules as rows: name, when it runs, how the last run went, the next run, Pause or Resume, and New
Schedule.

### Workers

A list and a detail. The list starts with computers waiting for approval, then every worker with its role, system
and state. The detail has: Description (free text the coordinator reads when placing work), Role (Computer, Code,
Coordinator, Capability), Hardware (processor, memory, disk, graphics, each with its load), System (operating
system, architecture, daemon version, sandbox, environment, last seen), Agents installed, the AI sign-ins found on
it, Labels (free `key=value` text, shown only: placement does not read them), the projects it
coordinates, Open VS Code, Open Screen and Remove.

**Add worker** is one sheet in three steps: describe it (name, environment, role, description), run one command on
the computer, approve it when it connects.

### Connections

A list and a detail. A connection is an outside system: a name, what it is for, its values (shown masked), and where
it may be used (environments, workers). AI sign-ins are not connections: the broker stores none.

### Usage and settings

One page with tabs down the side. **Usage** has a meter per subscription or key (used, window, reset, running now,
and the workers it is signed in on) and the limits (daily cap, agents at once). It shows only what the workers
report: no chart, and no split by project or worker. General, Approvals, Backup and Account are today's Settings
pages.

### AI sign-ins stay on the worker

The owner's rule (question 8): the broker stores no Claude or Codex credential of any kind. A sign-in exists only on
the worker it was made on, and the broker only monitors its usage. Today a sign-in made from the app is kept on one
computer and handed sealed to your others, and model API keys are credentials in the vault
([infrastructure/harnesses.md](../../product/infrastructure/harnesses.md)). Question 10 settled both: sharing goes, so each worker is signed in on
itself, and model API keys leave the vault, so the broker stores no model credential of any kind.

## What is built and what is new

Checked against `proto/protocol/v1/common.proto` and the pages under `docs/product/` on 2026-12-06.

| Screen | Already there | New |
| --- | --- | --- |
| Chat with the coordinator | All of it (`features/chat`) | Nothing |
| Chat with an agent | A thread's page and its composer (`features/thread`) | Showing it beside the chat instead of as a pushed page |
| Files in VS Code | Nothing. The relay carries one call, `host_info` | A VS Code server started by the daemon, and a way for the browser to reach it through the broker. It is a remote shell on your computer in a browser tab, so the plan carries a security review before it ships |
| Assets | The Library and project files as sealed blobs | A bucket folder per project ([the git-as-source-of-truth design](../git-source-of-truth/design.md), not built), thumbnails, video playback |
| Workers list, role, system | `Machine`: name, role, env, os, arch, version, harnesses, online, activity, hosted projects | The sign-ins found on it (phase 4). Hardware, load, description and labels are built (phase 2) |
| Add worker | The setup code, the install command, approval, a description (`SetupCodeCreate.description`) | The three-step sheet |
| Connections | Credentials, one named value each | A group of values with a description (the git-as-source-of-truth design's connectors, not built) |
| Usage meters, limits | `Usage` per login, `daily_spend_cap_usd`, the parallel cap | Which workers each sign-in is on |
| Schedules | All of it (`features/schedules`) | Nothing |

## What this changes in the contract

- **Picking a worker.** The contract says you never pick a machine and keeps machine names in Details and Settings.
  Artifacts > Files asks you to pick the worker whose files you want. The chats keep the rule.
- **Where work starts.** The contract makes the coordinator chat the only place work starts. Talking to an agent
  directly is steering a thread, which exists, but a list of agents beside the chat makes it the first thing you see.
- **Names.** Machines become Workers and Credentials become Connections in every app and in the docs, in a pull
  request of its own (question 4).

## Questions

Answered by the owner on 2026-12-06.

| # | Question | Answer |
| --- | --- | --- |
| 1 | What exactly should be taken from the reference product? | Nothing more: the prototype is right as it is |
| 2 | Where is the Inbox? | Above Projects |
| 3 | Where do Schedules go? | A third project view, beside Chat and Artifacts |
| 4 | Do Workers and Connections rename Machines and Credentials everywhere? | Yes: every app and the docs |
| 5 | May a chat name the worker and the harness? | No: contract section 7 stays |
| 6 | How does VS Code reach the browser? | The full VS Code from the start (the recommendation was a read-only viewer first) |
| 7 | Are worker labels free text or fixed keys? | Free text, shown only |
| 8 | Are AI sign-ins Connections or part of Usage? | Neither stores them: no Claude or Codex credential is stored by the broker. A sign-in lives only on its worker, and the broker only monitors its usage |
| 9 | Is usage by project and by worker recorded? | No: meters only |

| 10 | Answer 8 says a sign-in lives only on its worker. What happens to shared sign-ins (one computer keeps a sign-in and hands it sealed to the others) and to model API keys in the vault? | Remove both: every worker is signed in on itself, by hand, and model API keys are set on the worker too. The broker stores no model credential and only shows usage |
