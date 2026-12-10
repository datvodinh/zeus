# project

Go module `example.com/app/project`: the project side (threads, chat, inbox, schedules, memory, files, ...). The broker
runs it, and so does the daemon of a computer that hosts a project. It imports only `shared`: what it needs from the
control side is an interface in `shared/seam`. `mise run //project:check`.

New code: a feature is its own package with its own `Service` type; `schedules` is the model, and `side` builds them
all. A feature never imports another feature. No package that holds only `doc.go`.

```sh
mise run //project:check         # lint, compile, test
mise run //project:lint          # golangci-lint with the format check (tools/lint/golangci.yml)
mise run //project:compile       # go build ./...
mise run //project:test          # unit, in-process integration and property tests: no Docker
mise run //project:props         # the property tests (they run with test)
mise run //project:integration   # every test, with the ones that need the Postgres of e2e/compose.yaml
```
