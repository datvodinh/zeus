# broker

Go module `example.com/app/broker`: the broker binary (`cmd/broker`). Laid out by role, like thinkmay's `gateway/`:
`internal/server` is the wiring (config, HTTP, housekeeping, the host adapters), `internal/gateway/` the edge (sockets,
workspaces, relay, homes, editor, web), `internal/worker/` the background passes (standby, backup), `pkg/` the control
side (auth, pairing, fleet, vault, lease, credentials, grants, logins, models, push, github). Imports `shared` and `project`,
never `worker/daemon`. `mise run //broker:check` (golangci-lint with gofumpt and depguard, compile, property tests).

New code: a control-side feature (sign-in, computers, secrets) goes in its own package under `pkg/<feature>/`, a
background pass under `internal/worker/<pass>/`, a piece of the edge under `internal/gateway/<part>/`,
each with its own `Service` type, not as more methods on `Server`. Work and its records belong in `project/`. Layout in
`docs/engineering/structure.md`. A bug fix ships with a property test in a `*_prop_test.go` file beside the code.
