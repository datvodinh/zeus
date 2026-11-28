# Dev image for one Go binary (broker or coordinator). Releases use ko -> distroless instead.
# CMD=migrate builds an image that runs goose against $DATABASE_URL.
FROM golang:1.27 AS build
ARG CMD=broker
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN if [ "$CMD" = migrate ]; then go install github.com/pressly/goose/v3/cmd/goose@v3.30.1 && cp /go/bin/goose /out; \
    else CGO_ENABLED=0 go build -o /out ./cmd/$CMD; fi

FROM gcr.io/distroless/static-debian12
ARG CMD=broker
COPY --from=build /out /app
COPY --from=build /src/internal/broker/db/migrations /migrations
ENTRYPOINT ["/app"]
