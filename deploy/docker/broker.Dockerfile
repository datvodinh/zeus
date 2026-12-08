# syntax=docker/dockerfile:1
# The broker's image. Build from the repo root:
#   docker build -f deploy/docker/broker.Dockerfile --target broker .       the binary alone (the dev stack)
#   docker build -f deploy/docker/broker.Dockerfile --target broker-web .   with the web app at / (production)
# Only the stages a target needs are built, so the dev image never compiles the web app.
# Migrations are embedded in the binary and run when it starts.

# The web app's core: crates/wasm for the browser, with its bindings (what `cargo xtask wasm` does on a desk).
FROM rust:1.100-bookworm AS wasm
RUN rustup target add wasm32-unknown-unknown
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    cargo install wasm-bindgen-cli --version 0.2.130 --locked
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY .cargo .cargo
COPY crates crates
# A workspace member: cargo reads its manifest and builds none of it.
COPY apps/pwa/desktop/src-tauri apps/pwa/desktop/src-tauri
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/target \
    cargo xtask wasm

# The web app: apps/pwa/app/dist.
FROM node:24-bookworm-slim AS web
RUN npm install -g pnpm@12.23.0
WORKDIR /src
COPY product.json ./
COPY apps/pwa/package.json apps/pwa/pnpm-lock.yaml apps/pwa/pnpm-workspace.yaml apps/pwa/tsconfig.base.json apps/pwa/
COPY apps/pwa/packages apps/pwa/packages
COPY apps/pwa/app apps/pwa/app
COPY --from=wasm /src/apps/pwa/packages/client/wasm apps/pwa/packages/client/wasm
WORKDIR /src/apps/pwa
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile --filter client...
RUN pnpm --filter client build

FROM golang:1.27 AS build
# The version the broker reports.
ARG VERSION=dev
WORKDIR /src
COPY services/go.mod services/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY services .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X example.com/app/services/internal/common.Version=${VERSION}" \
      -o /out/broker ./cmd/broker

# No shell and no package manager: `broker health` is the health check.
FROM gcr.io/distroless/static-debian12:nonroot AS broker
COPY --from=build /out/broker /broker
ENTRYPOINT ["/broker"]

FROM broker AS broker-web
COPY --from=web /src/apps/pwa/app/dist /web
ENV BROKER_WEB_DIR=/web
