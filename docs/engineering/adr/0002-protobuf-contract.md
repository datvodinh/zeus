# 0002. Protobuf with Buf is the only hand-written wire schema

Status: accepted, 2026-11-23

## Decision
Wire types live in `proto/protocol/v1` (package `protocol.v1`). `buf generate` writes Go (`services/gen`), Rust
(`crates/protocol`, prost + pbjson) and TypeScript (`packages/protocol`, protobuf-es). The socket carries protojson.
Every plugin runs locally at a pinned version (go.mod tool, mise, pnpm), so codegen works offline.

## Rules
- `buf lint` and `buf breaking` against main on every pull request, checked per package
  (a message may move between files of one package). A breaking change is a new `protocol.v2` side by side.
- Swift gets no protobuf types; it reads view models from client-core.

## Update (2026-11-25)
The Apple client now encodes and decodes socket frames with SwiftProtobuf types generated from `proto/`
(`proto/buf.gen.swift.yaml`, `mise run //apps/apple:gen`). Stream events still go through client-core, and screens
still read its views. See `docs/product/apps.md`.
- Event content is a `oneof`; apps render unknown kinds as `other` so older apps keep working.

## Update (2026-12-06)
The plain HTTP routes outside the sockets are specified in OpenAPI in `proto/openapi`, the one other hand-written wire
schema ([ADR 0008](0008-openapi-for-plain-http.md)). The sockets stay in protobuf.
