# 0008. OpenAPI specifies the broker's plain HTTP, checked by every e2e test

Status: accepted, 2026-12-06

## Context
ADR 0002 made protobuf the only hand-written wire schema. That covers the two sockets, which carry almost all the
traffic. The broker also answers about forty plain HTTP routes outside them: sign-in and passkeys, the native apps'
handoff, project files, covers, backups, checkpoints, pairing and the install scripts. Their request and response
shapes were written down nowhere but in the handlers and in each client's guess of them.

## Decision
- `proto/openapi/app.yaml` (the app listener) and `proto/openapi/daemon.yaml` (the daemon listener) specify every
  plain HTTP route, in OpenAPI 3.0. Two files, because the listeners reuse paths with different meanings
  (`/v1/files/{project}/raw` for an app, `/v1/files/{run}/raw` for a computer). The sockets stay in protobuf: these
  files name `/v1/ws`, `/v1/daemon`, `/v1/pair` and `/v1/via` only as upgrades.
- The broker built with `-tags apicheck` (`services/internal/broker/apicheck`) checks every request it gets and every
  answer it gives against them with kin-openapi, and writes a report. A release build has none of it.
- Every e2e broker is built that way (`e2e/go/stack/apicheck.go`), so every e2e test fails when the broker or any of
  its clients (the web app, the Apple apps, the daemon, the test itself) breaks the spec. `mise run e2e:openapi` also checks that the
  whole suite drives every operation to success at least once.

ADR 0002 still holds for the sockets: these files are the one other hand-written wire schema, for what the sockets
do not carry.

## Consequences
- A change to a plain HTTP route changes the spec in the same pull request, or its e2e test fails.
- A new route needs a spec entry and an e2e test that drives it, or `mise run e2e:openapi` fails.
- The Apple apps are checked too: their UI tests run against the brokers of the e2e web stack.
