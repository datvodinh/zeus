# broker

Go module `example.com/app/broker`: the broker binary (`cmd/broker`) and the media process (`cmd/media` with
`pkg/media`: the remote desktop's QUIC, WebRTC and TURN, which imports only `shared/`). Laid out by role:
`internal/server` is the wiring (config, HTTP, housekeeping, the host adapters), `internal/gateway/` the edge (sockets,
workspaces, relay, homes, editor, web, apicheck, deletes, content: the artifact pages' host), `internal/worker/` the background passes (standby, backup,
late, alive: the broker watches itself), `pkg/` the control side (auth, pairing, fleet, vault, lease, credentials, grants, logins, models, push, github,
githubapp, pushgate: the push gate, bucket, s3relay: workers reach the bucket through the broker, userservice,
certmanager: its own HTTPS, remotedesktop: a computer's remote desktop and its media sessions, snapshots: the pictures of its own screen, in memory). Imports `shared` and `project`,
never `worker/daemon`. `mise run //broker:check` (golangci-lint with gofumpt and depguard, compile, property tests).

New code: a control-side feature (sign-in, computers, secrets) goes in its own package under `pkg/<feature>/`, a
background pass under `internal/worker/<pass>/`, a piece of the edge under `internal/gateway/<part>/`,
each with its own `Service` type, not as more methods on `Server`. Work and its records belong in `project/`. Layout in
`docs/engineering/structure.md`. A bug fix ships with a property test in a `*_prop_test.go` file beside the code.

```sh
mise run //broker:check         # lint, compile, test
mise run //broker:lint          # golangci-lint with the format check (tools/lint/golangci.yml)
mise run //broker:compile       # go build ./...
mise run //broker:build         # the binaries into bin/
mise run //broker:test          # unit, in-process integration and property tests: no Docker
mise run //broker:props         # the property tests (they run with test)
mise run //broker:integration   # the packages with tests that need the Postgres of e2e/compose.yaml
```
