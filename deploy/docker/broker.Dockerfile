# syntax=docker/dockerfile:1
# The broker's image from this checkout (deploy/compose/build.yaml); a release builds it with ko (broker.ko.yaml).
# Build from the repo root:
#   docker build -f deploy/docker/broker.Dockerfile .
# The binary alone: the web app has an image of its own (web.Dockerfile) that the broker passes requests to.
# Migrations are embedded in the binary and run when it starts.

FROM golang:1.27 AS build
# The version the broker reports, and the public key daemon releases are signed with (the daemon's RELEASE_KEY):
# the broker serves and offers only a release it checks against it.
ARG VERSION=dev
ARG RELEASE_KEY=
WORKDIR /src/broker
# The broker module replaces shared/ and project/ with their folders, so all three come in.
COPY shared/go.mod shared/go.sum /src/shared/
COPY project/go.mod project/go.sum /src/project/
COPY broker/go.mod broker/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY shared /src/shared
COPY project /src/project
COPY broker .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X example.com/app/shared/common.Version=${VERSION} -X example.com/app/shared/common.ReleaseKey=${RELEASE_KEY}" \
      -o /out/broker ./cmd/broker

# No shell and no package manager: `broker health` is the health check. On PATH, as in the released image that ko
# builds (broker.ko.yaml), so the stack calls it the same way in both.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/broker /usr/local/bin/broker
ENTRYPOINT ["/usr/local/bin/broker"]
