# Monorepo

Broker, coordinator and daemon (Go), a shared Rust client core, a React web app, a Tauri desktop shell and a SwiftUI
Apple app, all generated from one protobuf contract and one design contract.

```sh
mise install && mise run gen && mise run check
```

Start with [`docs/README.md`](docs/README.md) for how the system works (architecture, security, agents, operations).
See `CLAUDE.md` for the repo map and `docs/adr/` for the decisions behind it.
