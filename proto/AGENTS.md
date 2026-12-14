# proto

`protocol/v1/*.proto`, package `protocol.v1`. `mise run //proto:gen` (buf generate) writes Go, Rust and TypeScript;
`mise run //proto:lint`; `mise run //proto:breaking` against main (per package: a message may move between files). Add fields, never rename or reuse numbers.
`testdata/` holds recorded harness streams and their expected folded state.
`openapi/app.yaml` and `openapi/daemon.yaml` specify the broker's plain HTTP (OpenAPI 3.0), `openapi/media.yaml`
the media process's internal API. Nothing is generated from them: the e2e broker checks every request and answer
against the first two, and `broker/pkg/media` its routes against the third (`docs/engineering/openapi.md`).
