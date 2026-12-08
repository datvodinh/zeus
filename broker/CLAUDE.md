# broker

Go module `example.com/app/broker`: the broker binary (`cmd/broker`). The root package holds the wiring (config,
HTTP, housekeeping, the host adapters); every feature is a package under `internal/`. Imports `shared` and `project`,
never `worker/daemon`. `mise run //broker:check` (golangci-lint with gofumpt and depguard, compile, property tests).

New code: a control-side feature (sign-in, computers, secrets) goes in its own package under `internal/<feature>/` with
its own `Service` type, not as more methods on `Server`. Work and its records belong in `project/`. Layout in
`docs/engineering/structure.md`. A bug fix ships with a property test in a `*_prop_test.go` file beside the code.
