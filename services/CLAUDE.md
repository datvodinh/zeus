# services

One Go module, three binaries (`cmd/broker`, `cmd/daemon`, `cmd/release`). The daemon also runs coordinator turns (`internal/daemon/coordinator`). Everything else is under `internal/`.
`mise run //services:check` (golangci-lint with gofumpt and depguard over this module and `e2e/go`, compile, property tests). A bug fix ships with a property test in a
`*_prop_test.go` file beside the code and a row in `docs/engineering/property-tests.md`; `mise run //services:props` runs them. `mise run //services:sqlc:gen` after editing
`internal/db/migrations/` or `internal/db/queries/` (the broker applies migrations on start). `gen/protocolv1` and `internal/db/gen/store` are generated.

New code: a feature goes in its own package with its own `Service` type, not as more methods on `Server`: under
`internal/broker/<feature>/` on the control side (sign-in, computers, secrets), under `internal/project/<feature>/` on the
project side (the work and its records; it never imports `internal/broker`, and takes what it needs from the control side
as an interface in `internal/seam`). Layout and feature names in `docs/engineering/structure.md`; `internal/project/schedules` is the model. No package that holds only `doc.go`.

Daemon releases: `go run ./cmd/release keygen -out release.key` once (keep the key offline; it prints the public key).
Build each daemon with `-ldflags "-X …/internal/common.Version=1.2.0 -X …/internal/common.ReleaseKey=<public key>"`,
put the `daemon-<os>-<arch>[.exe]` files in the broker's downloads folder and run `release sign -key release.key
-version 1.2.0 <folder>`. Daemons pin the key at install, take only newer signed versions when idle, keep the previous
binary as `daemon.old` and roll back if the new one has not connected within a minute.
