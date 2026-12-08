# shared

Go module `example.com/app/shared`: what the broker, the daemon and the project side all use. `gen/protocolv1` (from
`proto/`, `mise run gen`), `db` (migrations, queries, `db/gen/store` from sqlc), `eventlog`, `computers`, `seam` (the
project side's view of the control side) and `common`. Imports nothing else in the repo. `mise run //shared:check`;
`mise run //shared:sqlc:gen` after editing `db/migrations/` or `db/queries/` (the broker applies migrations on start).
