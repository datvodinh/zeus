# Zeus

Run coding and computer-use agents on every computer you own, and drive all of them from one chat per project, on
your phone, your desktop or the web. "Zeus" is a code name: the product name is one setting in `product.json`.

You pair each computer once. A coordinator per project decides which machine and which agent runs each thread, so
you never pick a machine by hand. Agents are the CLIs you already use (Claude Code, Codex, OpenCode, Gemini CLI,
Grok Build), plus full computer-use desktops.

## Status

Early and built for one owner running their own broker. The broker, coordinator, daemon, web app and the iPhone and
Mac apps work end to end; [`docs/gaps.md`](docs/gaps.md) lists everything designed but not built.

**Read before you run it:** agents work on their own by default. They run commands and reach the network on the
machines you pair without asking first. [`docs/security.md`](docs/security.md) says what is protected today. Signing in
to a model with a subscription instead of an API key is subject to that provider's terms: check them for your use.

## What is in the repo

Broker, coordinator and daemon (Go), a shared Rust client core, a React web app, a Tauri desktop shell and a SwiftUI
Apple app, all generated from one protobuf contract and one design contract.

```sh
mise install && mise run gen && mise run check
```

Start with [`docs/README.md`](docs/README.md) for how the system works (architecture, security, agents, operations),
and [`docs/run-a-broker.md`](docs/run-a-broker.md) to run your own. See `CLAUDE.md` for the repo map and `docs/adr/`
for the decisions behind it.

## Building your own copy

Change `bundleIdPrefix`, `displayName` and `registry` in `product.json`, run `mise run rename`, and use your own
icon and artwork: the name, the icon and the Mochi mascot are not part of the open license ([NOTICE](NOTICE)).

## Contributing and security

[CONTRIBUTING.md](CONTRIBUTING.md) has the rules that differ from most projects (end-to-end tests only, docs with
every change). Report vulnerabilities privately: [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE). Third-party notices are in [NOTICE](NOTICE).
