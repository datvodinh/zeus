# services

One Go module, three binaries (`cmd/broker`, `cmd/coordinator`, `cmd/daemon`). Everything else is under `internal/`.
`mise run //services:check` (vet, golangci-lint with depguard, tests). `mise run //services:sqlc:gen` after editing
`migrations/` or `queries/`. `gen/protocolv1` and `internal/broker/store` are generated.
