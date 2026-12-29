<div align="center">

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/readme/mochi-hello-light.webp">
  <img src="docs/readme/mochi-hello.webp" width="200" alt="Mochi, a cat's head of clear glass with two pixel eyes, saying hello">
</picture>

# Zeus

**Your agents, on every machine you own, in one chat.**

Pair your servers and desktops once. Plan at your desk, ask in a chat. A coordinator decides which machine and<br>
which agent does the work, and you follow along and answer from your phone.

[How it works](#how-it-works) · [Screens](#screens) · [Run it](#run-it) · [Docs](docs/README.md) · [Changelog](CHANGELOG.md) · [What is not built yet](docs/engineering/gaps.md)

</div>

<p align="center">
  <img src="docs/readme/web-chat.webp" width="100%" alt="A project's chat in the web app: the projects at the left, the chat in the middle with a question from the coordinator where you write, and the project's threads at the right, three at work and three done">
</p>

<p align="center"><sub>A project's chat, with its threads beside it. The coordinator asks its question where you write.</sub></p>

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
- **You never pick a machine.** The broker places each thread on a machine that has the repository, the agent and the
  room for it, and moves it when that machine goes away. A project starts with the machine its coordinator runs on and
  asks before it uses another: Allow Once, Always Allow or Don't Allow.
- **The agents you already use.** Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, signed in once for every
  machine, plus computer use on a desktop of its own. Pick the agent and model from the input bar, or leave it to
  the coordinator.
- **Agents work on their own.** They ask only when they have a question or reach a short list of steps that always
  confirm (capability writes, publishing, pushing to a default branch). What needs you waits in the Inbox, and in the
  chat where you write.
- **Docs and pages to read.** A thread can publish a plan, a report or a page you click through as an artifact, in
  versions, shown in every app. Secrets an agent needs reach it as connections: allowed once per thread, kept in
  OpenBao, and redacted from what it prints.
- **Watch the work.** See an agent's desktop live with its steps beside it. A Linux machine's real screen you can
  also drive yourself; a remote desktop of a Mac or a Windows PC is being built.
- **Native apps.** SwiftUI on iPhone, iPad and Mac, a React web app, and a Tauri shell for Windows and Linux, all on
  one shared Rust core, in dark and light. The Mac window and a wide browser are drawn for a pointer and a keyboard,
  with menu bar commands and their keys. A question can be answered from the Lock Screen, and widgets show what runs.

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
| Media process | Optional, beside the broker: carries a machine's remote desktop to the apps as video | `broker/cmd/media` |
| Client core | One Rust library every app shares | `apps/shared/` |
| Apps | SwiftUI for Apple platforms, React for the web, Tauri for Windows and Linux | `apps/` |

The full picture is in [docs/product/infrastructure/README.md](docs/product/infrastructure/README.md).

## Screens

These are the real apps, showing a made-up workspace. The Mac app has the same layout as the web app in a wide window.

<p align="center">
  <img src="docs/readme/web-inbox.webp" width="100%" alt="The Inbox in the web app: four things that wait for you, from four projects, and beside them the chat that asks, with two answers to choose from">
</p>

<p align="center"><sub>The Inbox: what needs you, from every project, and beside it the chat that asks.</sub></p>

<p align="center">
  <img src="docs/readme/web-machines.webp" width="100%" alt="Machines in the web app: a home server that runs six projects, two Linux machines with the live screens of the agents on them, a Mac at work, and a Windows PC that is offline">
</p>

<p align="center"><sub>Your machines: what runs on each one, with the live screen where an agent uses a desktop.</sub></p>

<p align="center">
  <img src="docs/readme/iphone-chat.webp" width="36%" alt="A project's chat on the iPhone, with a question and its two answers where you write">
  <img src="docs/readme/iphone-thread.webp" width="36%" alt="A thread on the iPhone: an agent at work, with its plan's step in the title">
</p>

<p align="center"><sub>On the iPhone: a question to answer, and an agent at work.</sub></p>

## Meet Mochi

Mochi is a cat's head of clear glass with two pixel eyes, and says everything with them. Every project has its own, in
one color with a hat, and you see from its eyes and the tool in its hand what an agent is doing: thinking, searching,
running a command, waiting for you. Mochi is also the app icon, the menu bar item on the Mac, and every empty or
failed page.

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
own machines keeps that sign-in and hands your other machines what a run needs, sealed for each one; the broker
never holds it. Details and limits: [docs/product/infrastructure/harnesses.md](docs/product/infrastructure/harnesses.md).

## Run it

You need Docker and [mise](https://mise.jdx.dev), which pins every tool, then one or more machines to pair.

```sh
mise install
mise run configure     # this computer only, or a domain with HTTPS; writes .env, starts the stack, prints the setup link
```

Open the setup link to become the owner. `mise run doctor` checks the stack, `mise run logs broker` follows it,
and everything it keeps is under `volumes/`. On a domain the broker gets its own certificate from Let's Encrypt,
so phones, other machines and the native apps can reach it.

Then, in the app, open Machines, choose Add, and run the command it shows on each machine you want to pair. There
is no coordinator to start: it runs in the daemon of a machine that has an agent CLI (`claude` at least).

```sh
curl -fsSL <your-broker>/v1/install.sh | sh -s -- CODE-CODE#fingerprint
```

[docs/product/infrastructure/run-a-broker.md](docs/product/infrastructure/run-a-broker.md) has every flag, TLS, reaching the broker from a phone, backups and
upgrades. The iPhone and Mac apps are built from `apps/apple` with Xcode
([apps/apple/README.md](apps/apple/README.md)).

> [!WARNING]
> Agents work on their own by default. Once a project may use a machine, they run commands and reach the network
> there without asking first. Read [docs/product/infrastructure/security.md](docs/product/infrastructure/security.md) for what is protected today before you pair a machine you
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
| `worker/` | What runs on your machines: `daemon/` (Go module) and `sandbox/` (the computer-use desktop sidecar) |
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

[CONTRIBUTING.md](.github/CONTRIBUTING.md) has the rules that differ from most projects (tests that run on your machine, docs with
every change). Report vulnerabilities privately: [SECURITY.md](.github/SECURITY.md).

## License

[Apache License 2.0](LICENSE). Third-party notices are in [NOTICE](NOTICE).
