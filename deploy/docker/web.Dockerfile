# syntax=docker/dockerfile:1
# The web app's image: the built app behind nginx (deploy/web/nginx.conf). Build from the repo root:
#   docker build -f deploy/docker/web.Dockerfile .
# The broker passes it every request outside /v1 (BROKER_WEB_URL), so a new web build never restarts the broker.

# The web app's core: apps/shared/wasm for the browser, with its bindings (what `cargo xtask wasm` does on a desk).
# This stage and the next build files that are the same on every platform, so they run on the builder's own and a
# release for two platforms builds them once, with no emulation.
FROM --platform=$BUILDPLATFORM rust:1.100-bookworm AS wasm
RUN rustup target add wasm32-unknown-unknown
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    cargo install wasm-bindgen-cli --version 0.2.130 --locked
WORKDIR /src
COPY apps/shared apps/shared
# A workspace member: cargo reads its manifest and builds none of it.
COPY apps/pwa/desktop/src-tauri apps/pwa/desktop/src-tauri
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/apps/shared/target \
    cd apps/shared && cargo xtask wasm

# The web app: apps/pwa/app/dist.
FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS build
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
# Each text file once more as .gz, which nginx hands to a browser that takes gzip. Pictures and video are
# compressed already, and under 1 KiB it saves nothing worth a header.
RUN find app/dist -type f -size +1023c \
      \( -name '*.html' -o -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.wasm' -o -name '*.json' \
         -o -name '*.svg' -o -name '*.map' -o -name '*.txt' -o -name '*.webmanifest' -o -name '*.xml' -o -name '*.ico' \) \
      -exec gzip -9 -k {} +

# Runs as nginx's own user, not root, on port 8080.
FROM nginxinc/nginx-unprivileged:1.30.6-alpine
COPY deploy/web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/apps/pwa/app/dist /usr/share/nginx/html
