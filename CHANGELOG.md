# Changelog

What changed in each version of Zeus, written for the people who use the apps and the people who run a broker. One
version covers every part: the iPhone, iPad and Mac apps, the web app, the broker and the daemon. Every push to
`main` that changes one of them is released as the next version, by itself, and what it says here comes from the
files in [`changes/`](changes/README.md) ([how versions work](docs/engineering/development.md#releases)).

## 1.0.4 (2026-12-14)

The starting point of this file: what Zeus does on the day versions began. Nothing before it was a numbered release.
The iPhone app went to TestFlight as 1.0 with a build number, and the daemon was built by hand as 1.0.0 to 1.0.4.

### Everywhere

- One chat per project with its coordinator, which answers short questions itself and turns the rest into threads.
- The broker places each thread on a computer that has the repository, the agent and the room for it. You never
  pick a machine.
- Threads show their plan, steps and output live, and can start more threads and message each other.
- The agents you already use: Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, plus computer use on a
  desktop of its own. Pick the agent and model from the input bar, or leave it to the coordinator.
- Agents work on their own. A question, or one of the few steps that always confirm, shows in one Inbox and inline
  in the chat it came from.
- Schedules, project files and memory, and pull requests with their checks in the chat.
- Connections hold the secrets for outside systems and say which computers may use them.
- One environment: no split into dev, staging and production.

### iPhone, iPad and Mac

- Native SwiftUI apps: projects as a chat list, the Inbox as one mail-style list, Schedules, Machines, a project's
  Overview and Files, and threads as full pages.
- Sign in with a passkey, an email code or a recovery code, and pair a computer from the app.
- The app opens on its last screens before it is connected, and messages written offline are sent later.
- Push notifications, Widgets and a Live Activity.
- Watch an agent's desktop live, and drive a computer's real screen from the phone.

### Web and desktop

- The web app draws the Mac app's three-column window from 700 px wide and the iPhone layout below that.
- The editor: VS Code on a worker, with every agent's tree of the project.
- A desktop shell for Windows and Linux around the web app.

### Broker

- The control plane you host: sign-in, pairing, placement, policy, the vault and the relay between the apps and
  your computers. A project's coordinator, its records and your agent sign-ins stay on your own machines.
- Several workspaces on one broker, each with its own data, keys and owner.
- One stack for a laptop and a server: `mise run configure` writes the settings and starts it, with OpenBao for
  the keys and, when you turn it on, a daily encrypted backup.

### Daemon

- Runs on Linux, macOS and Windows, keeps one outbound connection to the broker, starts the agents and runs the
  project's coordinator.
- Updates itself from releases signed with a key that never leaves the signer.
- A thread moves to another computer between turns without losing its work.
- Each computer keeps its own agent sign-ins and reports its models.
