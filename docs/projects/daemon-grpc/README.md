# Daemon socket over gRPC

> Status, 2026-12-10: Designing. Findings and the design written; 8 questions wait; nothing built.
> Scope: shared (`common/wire`), broker (`internal/gateway`, `internal/gateway/workspaces`, `pkg/fleet`), worker
> (`daemon`), proto (a gRPC service, no message changes), e2e (`e2e/go/stack`); no migration.
> Plan: not written yet.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |

## Why

The broker runs on a server, and each paired computer dials it directly on the daemon port. Between two Go
programs, nothing makes that socket a WebSocket. gRPC fits it better: HTTP/2 flow control, deadlines and
cancellation, keepalive, and binary protobuf are part of gRPC, and it is the usual way for services to talk.

Today the socket has these built by hand. `wire.Conn` matches responses to requests by id. A fixed 30-second write
timeout stands in for deadlines. A 15-second heartbeat finds dead connections. Frames are protojson text. The
WebSocket was chosen because the app socket already used one, not because the daemon socket needed it.

This project moves only the daemon ↔ broker connection to gRPC. The apps keep their WebSocket: a browser cannot
open a gRPC stream that goes both ways.

## Findings

All at `06c5b953`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | One type carries the transport: `wire.Conn` sends protojson frames over a `coder/websocket` connection. It matches responses to requests by id, limits writes to 30 s and reads to 32 MiB, and handles `InOrder` requests one at a time | `shared/common/wire/conn.go:47-197` | The swap happens below `wire.Conn`; its methods (`Call`, `Push`, `Serve`, `Close`, `Closed`) stay |
| H2 | Code above `wire.Conn` does not know the transport: 30 call sites in 20 files of `broker/` and `project/` use `Machine.Conn`, and the daemon's `coordinator`, `link` and `relay` take `*wire.Conn` | A search for `.Conn.Push`, `.Conn.Call` and `.Conn.Close`; `worker/daemon/coordinator/service.go:118`, `worker/daemon/link/link.go:24`, `worker/daemon/relay.go:77` | None of these change if `wire.Conn` keeps its methods |
| H3 | The app socket uses the same `wire.Conn` | `broker/internal/gateway/app.go:117` | `wire` keeps the WebSocket transport and gains a second one |
| H4 | The broker accepts the daemon socket with `websocket.Accept` after `CertMachine(r)`. `CertMachine` reads the client certificate from the `*http.Request`. The nonce challenge and `DaemonHello` run over `wire` | `broker/internal/gateway/daemon.go:60-104`, `broker/pkg/fleet/pair.go:164` | `CertMachine` needs a form that takes a `tls.ConnectionState`, which gRPC exposes through `peer` |
| H5 | The daemon dials with `websocket.Dial`, using `reach.Transport` and its TLS config (CA pin, workspace fingerprint as server name). It reconnects with backoff from 1 s to 30 s | `worker/daemon/daemon.go:183-246` | Becomes `grpc.NewClient` with `credentials.NewTLS` and the same `tls.Config` |
| H6 | The heartbeat does more than show the computer is alive. It carries the runs the daemon holds (used to reconcile runs both ways), its load and its sign-ins | `worker/daemon/daemon.go:356-360`; [workers.md](../../product/infrastructure/workers.md#the-daemon) | gRPC keepalive cannot replace it. Only its role of finding dead connections could move to keepalive |
| H7 | Pairing is a second `wire` socket. The daemon skips the normal certificate check and checks the CA fingerprint itself | `broker/pkg/fleet/pair.go:47-52`, `worker/daemon/pair.go:29-45` | Moves with the daemon socket, or stays a WebSocket (D3) |
| H8 | The daemon listener is one `net/http` server: TLS 1.3, a certificate per workspace picked by the TLS server name, `RequestClientCert`, wrapped by `apicheck`. On it: `/v1/pair`, `/v1/daemon`, `/v1/editor/conn`, checkpoints, project files, downloads | `broker/internal/gateway/workspaces/host.go:237-258`, `broker/internal/server/server.go:341-351` | gRPC can share this listener (Go's server speaks HTTP/2 over TLS) or get a port of its own (D5) |
| H9 | `via+` mode runs the daemon listener's TLS inside a WebSocket at `/v1/via` on the app listener | `shared/common/reach/`, `host.go:270-274` | Must carry HTTP/2 inside, or be removed (D1) |
| H10 | The editor's connection is a second WebSocket, used as a raw byte pipe (`websocket.NetConn`, binary) | `worker/daemon/editors.go:27-39`, `broker/internal/gateway/editor/proxy.go:126-146` | Stays a WebSocket, or becomes a gRPC byte stream (D2) |
| H11 | No `.proto` declares a `service`, and Buf runs no gRPC plugin. The TypeScript, Rust and Swift plugins run over the same files | `proto/buf.gen.yaml`, `proto/protocol/v1/` | Add `protoc-gen-go-grpc` for Go only. A service in its own file keeps the other languages' output unchanged |
| H12 | `apicheck` checks every request on the daemon listener against `proto/openapi/daemon.yaml`, which describes `/v1/daemon` as a socket | `host.go:239`, `proto/openapi/daemon.yaml:72-80` | gRPC requests are left out of the check, or written into the spec (D8) |
| H13 | The e2e stack fakes daemons over WebSocket, and 13 Go test files use `coder/websocket` | `e2e/go/stack/rawdaemon.go`, `e2e/go/stack/wire.go`, `e2e/go/fleet/via_test.go` | The fakes move to gRPC; WebSocket tests stay for the app socket |
| H14 | The delivery model (each run's `dseq`, the spool, `RunEventsAck`) does not depend on the transport | `docs/engineering/formal/Delivery.tla`, [protocol.md](../../product/infrastructure/protocol.md#delivery-guarantees) | Stays as it is. A gRPC stream also breaks on reconnect |

## What stays

- Every protocol message: `Frame`, `Request`, `Response`, `Event`, every body, and the `buf breaking` rules.
- Every handler on both sides, `Machine.Conn`, and the methods of `wire.Conn`.
- Identity: setup code, CA fingerprint pin, Ed25519 machine key, signed nonce, 24-hour certificates renewed at hello,
  one CA per workspace chosen by the TLS server name, revocation.
- The `dseq` spool and acks, the heartbeat message and what it carries, reconcile on reconnect, backoff.
- Plain HTTP routes on the daemon listener (checkpoints, project files, downloads) and their OpenAPI spec.
- The app socket and every app.

## Design

```mermaid
flowchart LR
  subgraph daemon["Daemon"]
    dh["handlers, coordinator, relay, link"] --> dw["wire.Conn"]
    dw --> dg["gRPC stream transport (binary protobuf)"]
  end
  subgraph broker["Broker daemon listener (TLS 1.3, workspace CA)"]
    bg["gRPC: protocol.v1.Daemon/Session"] --> bw["wire.Conn"] --> bh["Daemons.handle, features"]
    http["plain HTTP: checkpoints, files, downloads"]
  end
  dg -- "HTTP/2, mutual TLS, keepalive" --> bg
```

1. **Service.** A new file, `proto/protocol/v1/daemon_service.proto`, generated for Go only:

   ```proto
   service Daemon {
     rpc Session(stream Frame) returns (stream Frame); // after the client certificate: Challenge, DaemonHello, then everything
     rpc Pair(stream Frame) returns (stream Frame);    // D3
   }
   ```

   One stream that goes both ways carries the same `Frame` envelope as today. Order on the socket stays as it is,
   and so does `InOrder` for `host_frame`.
2. **`wire` gets transports.** `wire.Conn` reads and writes through a small interface: read a frame, write a frame,
   close. There are two kinds. The WebSocket one (protojson) is kept for apps. The gRPC one (binary protobuf over
   `grpc.BidiStreamingServer` or client) is new. `wire.New(ws)` stays, and `wire.NewStream(s)` is added. The 30 s
   write limit becomes cancelling the stream's context: unlike `websocket.Write`, `Send` on a gRPC stream takes no
   context.
3. **Broker.** The gRPC server is mounted on the existing daemon listener. Requests with content type
   `application/grpc` go to `grpc.Server.ServeHTTP`, so the per-workspace certificates, routing by server name and
   `RequestClientCert` stay as they are (D5). The handler gets the client certificate from `peer.FromContext`
   (`credentials.TLSInfo`) and runs a `CertMachine` that takes the TLS state. After that it is the same code as
   `Daemons.Serve`. `MaxRecvMsgSize` is 32 MiB, as the read limit is today. A keepalive enforcement policy allows
   the client's pings.
4. **Daemon.** `grpc.NewClient` with `credentials.NewTLS(st.tlsConfig())` and keepalive pings every 15 s. The
   session opens `Session` and wraps it in `wire.NewStream`. Reconnect and backoff stay. The heartbeat stays for what
   it carries; keepalive finds a dead connection sooner.
5. **Rollout.** For one release the broker serves both `/v1/daemon` (WebSocket) and `Session` (gRPC). New daemons
   try gRPC and fall back to WebSocket when the broker answers with no gRPC (an older broker). Daemons update
   themselves through `DaemonUpdate`. The WebSocket path is removed once no daemon below the first gRPC version
   connects (D6).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What happens to `via+` mode (daemon TLS inside a WebSocket on the public address)? | a) Remove it: the broker runs on a server with the daemon port open. b) Keep it: dial gRPC over the `reach` connection | a | 60%: the owner said the broker runs on a server, not behind a tunnel; changes if Cloudflare Tunnel stays a supported setup in [run-a-broker.md](../../product/infrastructure/run-a-broker.md) | | |
| D2 | Does the editor's byte pipe (`/v1/editor/conn`) move too? | a) A gRPC stream of byte chunks, so the daemon speaks only gRPC to the broker. b) It stays a WebSocket on the same listener | a | 60%: one transport is simpler to reason about; but b is less work and the pipe has no protocol of its own | | |
| D3 | Does pairing move? | a) `Pair` as a gRPC stream. b) It stays a WebSocket | a | 75%: same listener and same fingerprint check; pairing left on WebSocket keeps the dependency for one call | | |
| D4 | How are frames encoded over gRPC? | a) Binary protobuf. b) protojson through a custom codec | a | 80%: smaller and faster, and the standard; frames are no longer readable in a capture, so the daemon's debug log prints them as JSON | | |
| D5 | Where does gRPC listen? | a) The existing daemon listener, through `grpc.Server.ServeHTTP`. b) A port of its own with grpc-go's own HTTP/2 server | a | 65%: keeps the per-workspace certificates, routing by server name and one port to open; grpc-go calls `ServeHTTP` experimental and slower; changes if the spike measures a cost that matters | | |
| D6 | How long does the broker keep the WebSocket daemon socket? | a) One release, then removed once no older daemon connects. b) Indefinitely | a | 80%: daemons update themselves; two transports kept forever means two paths to test | | |
| D7 | Does the heartbeat change? | a) It stays as it is; keepalive is added. b) Heartbeat carries only reconcile data, less often; keepalive finds dead connections | a | 85%: reconcile and the "offline after two missed heartbeats" rule depend on its 15 s rhythm (H6) | | |
| D8 | How does `apicheck` treat gRPC requests? | a) Leave them out: proto describes them, not OpenAPI. b) Describe the gRPC path in `daemon.yaml` | a | 80%: OpenAPI cannot describe a gRPC stream usefully; `buf breaking` already guards it | | |

## Out of scope

- The app socket, and any app.
- Moving the plain HTTP routes (checkpoints, project files, downloads) to gRPC.
- Reading `Request.idem` ([gaps.md](../../engineering/gaps.md)).
- Changing the delivery model: the `dseq` spool and acks stay.
