# proto

`protocol/v1/*.proto`, package `protocol.v1`. `mise run //proto:gen` (buf generate) writes Go, Rust and TypeScript;
`mise run //proto:lint`; `mise run //proto:breaking` against main (per package: a message may move between files). Add fields, never rename or reuse numbers.
`testdata/` holds recorded harness streams and their expected folded state.
