<div align="center">

<img src="docs/readme/mochi-hello.webp" width="200" alt="Mochi, a gray British Shorthair, waving hello">

# Zeus

**Your agents, on every computer you own, in one chat.**

Pair your servers and desktops once. Plan at your desk, ask in a chat. A coordinator decides which machine and<br>
which agent does the work, and you follow along and answer from your phone.

[How it works](#how-it-works) · [Screens](#screens) · [Run it](#run-it) · [Docs](docs/README.md) · [Changelog](CHANGELOG.md) · [What is not built yet](docs/engineering/gaps.md)

</div>

<p align="center">
  <img src="docs/readme/iphone-projects.png" width="24%" alt="Projects: one chat per project, each with a Mochi avatar and what needs you">
  <img src="docs/readme/iphone-chat.png" width="24%" alt="A project chat: the coordinator starts a thread, and its question shows inline">
  <img src="docs/readme/iphone-thread.png" width="24%" alt="A thread: an agent working through its plan, step 3 of 4">
  <img src="docs/readme/iphone-settings.png" width="24%" alt="Project settings: its repository, its coordinator, and which machines it may use">
</p>

<p align="center"><sub>Real screens of the iPhone app at version 1.19, taken by the end-to-end tests on a simulator against a real broker.</sub></p>

## What it is

Zeus is a self-hosted system for running coding agents and computer-use agents across your own machines: a Linux
server, a Mac, a Windows PC. Each machine runs a small daemon. One broker, which you host, connects them to the apps.
The broker is a control plane: a project's coordinator, its records and your agent sign-ins stay on your own
machines.

- **One chat per project.** You talk to that project's coordinator. It answers short questions itself and turns the
  rest into threads.
- **A project is a repository.** Each project has one GitHub repository, and its memory, instructions and files live
  in it under `.zeus/`. Threads open pull requests, the coordinator merges them into an integration branch, and only
  you merge into the default branch.
- **You never pick a machine.** The broker places each thread on a computer that has the repository, the agent and
  the room for it, and moves it when that computer goes away. A project starts with the computer its coordinator
  runs on and asks before it uses another: Allow Once, Always Allow or Don't Allow.
- **The agents you already use.** Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, signed in once for every
  computer, plus computer use on a desktop of its own. Pick the agent and model from the input bar, or leave it to
  the coordinator.
- **Agents work on their own.** They ask only when they have a question or reach a short list of steps that always
  confirm (capability writes, publishing, pushing to a default branch). What needs you shows in the Inbox and inline
  in the chat. A project asks before it uses a machine other than its coordinator's: once, always,
  or not at all.
- **Docs and pages to read.** A thread can publish a plan, a report or a page you click through as an artifact, in
  versions, shown in every app. Secrets an agent needs reach it as connections: allowed once per thread, kept in
  OpenBao, and redacted from what it prints.
- **Watch the work.** See an agent's desktop live with its steps beside it. A Linux computer's real screen you can
  also drive yourself; a remote desktop of a Mac or a Windows PC is being built.
- **Native apps.** SwiftUI on iPhone, iPad and Mac, a React web app, and a Tauri shell for Windows and Linux, all on
  one shared Rust core, in dark and light. The Mac window and a wide browser are drawn for a pointer and a keyboard,
  with menu bar commands and their keys.

"Zeus" is a code name. The product name is one setting in [`product.json`](product.json).

## How it works

```mermaid
flowchart LR
  you([You]) --> apps["Apps<br/>iPhone · iPad · Mac · web · desktop"]
  apps <-->|WebSocket| broker[("Broker<br/>+ Postgres")]
  broker <-->|mutual TLS| d1["Daemon<br/>Linux server<br/>runs the coordinator"]
  broker <-->|mutual TLS| d2["Daemon<br/>Mac"]
  broker <-->|mutual TLS| d3["Daemon<br/>Windows PC"]
  d1 --> a1["Claude Code · Codex<br/>OpenCode · Gemini CLI · Grok Build"]
  d2 --> a2["Computer use<br/>on its own desktop"]
```

A message becomes work like this:

```mermaid
sequenceDiagram
  participant You
  participant Coordinator
  participant Broker
  participant Daemon as Daemon on a machine
  participant Agent
  You->>Coordinator: Fix the currency bug in billing
  Coordinator->>Broker: start a thread with a goal
  Broker->>Broker: place it (repository, agent, room)
  Broker->>Daemon: run assigned
  Daemon->>Agent: start the CLI in the thread's folder
  Agent-->>You: plan, steps and output, live
  Agent->>You: a question, only when it needs one
  You-->>Agent: answer in the chat, the thread or the Inbox
  Agent-->>You: done, with a pull request
```

| Part | What it does | Code |
| --- | --- | --- |
| Broker | The control plane: your sign-in, pairing, placement, policy, the vault for keys, the relay between the apps and your machines | `broker/cmd/broker` (Go, Postgres) |
| Daemon | Runs on every paired machine: starts agents, gates what they do, streams their output and screen | `worker/daemon/cmd/daemon` |
| Coordinator | One per project, run by the daemon of a machine you choose, on a harness of your choice with failover to the next one | `worker/daemon/coordinator` |
| Sandbox sidecar | Gives agents a desktop to work on for computer use | `worker/sandbox` (Python, Cua) |
| Media process | Optional, beside the broker: carries a computer's remote desktop to the apps as video | `broker/cmd/media` |
| Client core | One Rust library every app shares | `apps/shared/` |
| Apps | SwiftUI for Apple platforms, React for the web, Tauri for Windows and Linux | `apps/` |

The full picture is in [docs/product/infrastructure/README.md](docs/product/infrastructure/README.md).

## Screens

Every picture here is the real app, driven by the end-to-end tests against a real broker and daemons, with fake
agent CLIs standing in for the models.

### iPhone

<p align="center">
  <img src="docs/readme/iphone-machines.png" width="24%" alt="Machines: paired computers with their load, and the one that runs the coordinators">
  <img src="docs/readme/iphone-pair.png" width="24%" alt="Pairing a computer: its system, fingerprint and agents, then Approve and Add">
  <img src="docs/readme/iphone-all-clear.png" width="24%" alt="Inbox with Getting Started above it, and Mochi loafing: nothing needs you">
</p>

<p align="center"><sub>Machines · pairing a computer · nothing needs you</sub></p>

### Mac

<p align="center">
  <img src="docs/readme/mac-thread.png" width="100%" alt="The Mac app: projects in the sidebar, the project chat in the middle, a finished thread with its steps and pull request beside it">
</p>

<p align="center"><sub>Drawn for a pointer and a keyboard: projects in the sidebar, the chat in the middle, a finished thread beside it.</sub></p>

<p align="center">
  <img src="docs/readme/mac-inbox.png" width="100%" alt="The Mac app's Inbox: a list beside the selected item, an agent asking before it pushes to main">
</p>

<p align="center"><sub>The Inbox, a list beside the item you select: an agent asks before pushing to main, one of the few steps that always confirm.</sub></p>

### Web

<p align="center">
  <img src="docs/readme/web-demo.webp" width="100%" alt="Recording of the web app: asking which account to use, the coordinator's question arriving, the answer folding it to one line, then a thread started and opened beside the chat">
</p>

<p align="center"><sub>A recording: the coordinator asks, the answer folds the question to one line, and a thread opens beside the chat.</sub></p>

<p align="center">
  <img src="docs/readme/web-chat.png" width="100%" alt="The web app: the project chat in the middle and a finished thread beside it, with its steps, pull request and diff">
</p>

<p align="center"><sub>The web app, reached through the broker, at the Mac's sizes. It is also the frontend of the Windows and Linux desktop app.</sub></p>

## Meet Mochi

Mochi is a British Shorthair who naps on your machines and wakes the moment there is work. Mochi is the app's empty,
loading and error states, the app icon, the menu bar item on the Mac, and the face of every project.

<p align="center">
  <img src="apps/apple/App/Resources/Mochi/mochi-hello.png" width="150" alt="Mochi waving: welcome">
  <img src="apps/apple/App/Resources/Mochi/mochi-idle.png" width="150" alt="Mochi loafing on a laptop: nothing needs you">
  <img src="apps/apple/App/Resources/Mochi/mochi-working.png" width="150" alt="Mochi typing: connecting">
  <img src="apps/apple/App/Resources/Mochi/mochi-offline.png" width="150" alt="Mochi asleep: offline">
  <img src="apps/apple/App/Resources/Mochi/mochi-error.png" width="150" alt="Mochi startled: something failed to load">
</p>

<p align="center"><sub>Welcome · all clear · connecting · offline · error. In the apps each one is an animated loop.</sub></p>

Mochi's artwork is not part of the open license: a fork brings its own mascot ([NOTICE](NOTICE)).

## Agents

| Agent | How Zeus drives it | Sign-in |
| --- | --- | --- |
| Claude Code | `claude -p` with stream-json, one process across turns | Subscription token (`claude setup-token`), or an API key |
| Codex | `codex app-server` (JSON-RPC) | ChatGPT device sign-in, or an API key |
| OpenCode | `opencode acp` | ChatGPT sign-in for OpenAI models, a provider key for the rest |
| Gemini CLI | `gemini --acp` | API key |
| Grok Build | `grok agent` over ACP | Device sign-in, or an xAI key |
| Computer use | Claude Code driving a desktop, or the daemon's own agent | The Claude sign-in, or an Anthropic API key |

Subscriptions are the default and API keys the fallback. You sign in to each one once, from the app. One of your
own computers keeps that sign-in and hands your other computers what a run needs, sealed for each one; the broker
never holds it. Details and limits: [docs/product/infrastructure/harnesses.md](docs/product/infrastructure/harnesses.md).

## Run it

You need Docker and [mise](https://mise.jdx.dev), which pins every tool, then one or more computers to pair.

```sh
mise install
mise run configure     # this computer only, or a domain with HTTPS; writes .env, starts the stack, prints the setup link
```

Open the setup link to become the owner. `mise run doctor` checks the stack, `mise run logs broker` follows it,
and everything it keeps is under `volumes/`. On a domain the broker gets its own certificate from Let's Encrypt,
so phones, other computers and the native apps can reach it.

Then, in the app, open Machines, choose Add, and run the command it shows on each computer you want to pair. There
is no coordinator to start: it runs in the daemon of a machine that has an agent CLI (`claude` at least).

```sh
curl -fsSL <your-broker>/v1/install.sh | sh -s -- CODE-CODE#fingerprint
```

[docs/product/infrastructure/run-a-broker.md](docs/product/infrastructure/run-a-broker.md) has every flag, TLS, reaching the broker from a phone, backups and
upgrades. The iPhone and Mac apps are built from `apps/apple` with Xcode
([apps/apple/README.md](apps/apple/README.md)).

> [!WARNING]
> Agents work on their own by default. Once a project may use a machine, they run commands and reach the network
> there without asking first. Read [docs/product/infrastructure/security.md](docs/product/infrastructure/security.md) for what is protected today before you pair a computer you
> care about. Signing in to a model with a subscription instead of an API key is subject to that provider's terms:
> check them for your use.

## Status

Early, and built for one owner per workspace on a broker you run yourself. The broker, the daemon, the web app and
the iPhone, iPad and Mac apps work end to end, and a new version is released by itself with every change to `main`
([CHANGELOG.md](CHANGELOG.md)). The iPhone and web apps are furthest along. The Mac app is built on every change to it and
checked in pictures, with no signed download yet, the Windows and Linux desktop app has no installer, and the remote
desktop runs on the broker and the daemon with no app showing it yet.

Nothing here is hidden: [docs/engineering/gaps.md](docs/engineering/gaps.md) lists every place where the design says more than the code
does, from sandboxing outside Linux to installing the daemon as a service.

## In the repo

| Folder | What |
| --- | --- |
| `broker/` | The broker (Go module) |
| `project/`, `shared/` | The project side, which the broker and a hosting daemon both run, and what every Go module shares |
| `apps/shared/` | Wire types, the shared client core, its Swift and wasm bindings |
| `apps/apple/` | iPhone, iPad and Mac app, Widgets and Live Activity (SwiftUI) |
| `apps/pwa/` | Web app (React), the Tauri shell around it, their shared packages and Playwright tests |
| `apps/landing/` | The public landing page |
| `proto/`, `design/` | The wire schema and the design tokens everything is generated from |
| `worker/` | What runs on your computers: `daemon/` (Go module) and `sandbox/` (the computer-use desktop sidecar) |
| `e2e/` | End-to-end tests: real binaries, fake agent CLIs that speak the real protocols |
| `docs/` | How it all works |

```sh
mise install && mise run gen && mise run check
```

## Docs

| Start here | |
| --- | --- |
| [Overview](docs/product/overview.md) | What the system is and the objects you see |
| [Architecture](docs/product/infrastructure/README.md) | Components, the wire protocol, streams and storage |
| [Security](docs/product/infrastructure/security.md) | Trust boundaries, the vault, policy, sandboxing, threat model |
| [Agents](docs/product/infrastructure/harnesses.md) | The adapters, sign-ins, model lists, computer use |
| [Run a broker](docs/product/infrastructure/run-a-broker.md) | Deployment and operations |
| [Development](docs/engineering/development.md) | Working in the repo |
| [All pages](docs/README.md) | The index |

## Building your own copy

Change `bundleIdPrefix`, `displayName` and `registry` in `product.json`, run `mise run rename`, and use your own
icon and artwork: the name, the icon and the Mochi mascot are not part of the open license ([NOTICE](NOTICE)).

## Contributing and security

[CONTRIBUTING.md](.github/CONTRIBUTING.md) has the rules that differ from most projects (end-to-end tests only, docs with
every change). Report vulnerabilities privately: [SECURITY.md](.github/SECURITY.md).

## License

[Apache License 2.0](LICENSE). Third-party notices are in [NOTICE](NOTICE).
