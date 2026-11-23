# services

One Go module, three binaries (`cmd/broker`, `cmd/coordinator`, `cmd/daemon`). Everything else is under `internal/`.
`mise run //services:check` (vet, golangci-lint with depguard, tests). `mise run //services:sqlc:gen` after editing
`internal/broker/migrations/` or `queries/` (the broker applies migrations on start). `gen/protocolv1` and `internal/broker/store` are generated.
