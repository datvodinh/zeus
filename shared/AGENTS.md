# shared

Go module `example.com/app/shared`: what the broker, the daemon and the project side all use. `gen/protocolv1` (from
`proto/`, `mise run gen`), `db` (migrations, queries, `db/gen/store` from sqlc), `eventlog`, `computers`, `seam` (the
project side's view of the control side), `media` (the remote desktop's frame and control records) and `common`. Imports nothing else in the repo. `mise run //shared:check`;
`mise run //shared:sqlc:gen` after editing `db/migrations/` or `db/queries/` (the broker applies migrations on start).

```sh
mise run //shared:check         # lint, compile, test
mise run //shared:lint          # golangci-lint with the format check (tools/lint/golangci.yml)
mise run //shared:compile       # go build ./...
mise run //shared:test          # unit, in-process integration and property tests: no Docker
mise run //shared:props         # the property tests (they run with test)
mise run //shared:integration   # every test, with the ones that need the Postgres of e2e/compose.yaml
mise run //shared:sqlc:gen      # regenerate db/gen/store from migrations and queries
mise run //shared:migrate       # apply migrations to $DATABASE_URL
```
