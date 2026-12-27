# The OpenAPI specs

The broker answers two kinds of traffic. The two sockets (`/v1/ws` for apps, `/v1/daemon` for computers) carry
protojson frames specified in `proto/protocol/v1`. Everything else is plain HTTP, specified in OpenAPI 3.0
([why two schemas](../product/infrastructure/README.md#two-hand-written-wire-schemas)):

| File | Listener | Who calls it | What it covers |
| --- | --- | --- | --- |
| `proto/openapi/app.yaml` | App (`BROKER_HTTP_ADDR`) | The web app, the Apple apps, browsers, install one-liners | Sign-in, passkeys, step-up, device keys, the native handoff, the GitHub App's manifest flow and the owner's two calls that start it and read where it stands, the app and tunnel sockets, project files, artifacts' files and their pages' signed addresses, covers, step pictures, backups, health, install scripts, downloads |
| `proto/openapi/daemon.yaml` | Daemon (`BROKER_DAEMON_ADDR`, mutual TLS) | Daemons only | Pairing, the daemon socket, checkpoints, a run's project files, staged assets and artifacts, the push gate, downloads for self-update |
| `proto/openapi/media.yaml` | The media process's internal API (`MEDIA_API_ADDR`, a bearer token, the stack's network only) | The broker only | Open and close a session, add and remove a viewer with its offer and answer, name the driver, a session's state. `broker/pkg/media` checks that its routes are the spec's; the e2e check covers it once the broker drives it (remote desktop, P2.8) |

The web app's static files at `/` are outside both. Errors are plain text everywhere (`http.Error`), so each
operation's `default` response is `text/plain`.

The editor's origin (`-editor-url`, `/e/<token>/...`) is in neither spec: what is served there is the editor server's own HTTP, passed on as it is, and the broker's part of it is the gate in front (`docs/product/infrastructure/security.md`, The editor). The connection a computer opens for an editor, `GET /v1/editor/conn`, is in `daemon.yaml`.

Workers' S3 requests for the bucket (`/<bucket>/...`, signed with SigV4), which the broker relays to its S3 server when `-s3-public` is its own address, are in neither spec: they are the S3 API, passed on as they came (`docs/product/infrastructure/run-a-broker.md`, S3).

Artifacts' pages (`/c/<token>/<path>`, on `-content-url` or the app's own address) are in neither spec either: each is a file of an agent's page, under the content host's headers (`docs/product/artifacts.md`, The content host). The signed address they open at, `GET /v1/artifacts/{project}/{name}/open`, is in `app.yaml`.

## How it is checked

```mermaid
flowchart LR
  subgraph clients["Clients"]
    web["web app (Playwright)"]
    apple["Apple apps (XCUITest)"]
    daemon["daemons"]
    tests["Go e2e tests"]
  end
  subgraph broker["Broker built with -tags apicheck"]
    check["apicheck: request and response against the spec"]
    handlers["handlers"]
  end
  clients --> check --> handlers
  check -->|"one JSON line per request"| report[("report")]
  report -->|"at test end"| stack["e2e/go/stack: fail on any violation"]
  report -->|"E2E_OPENAPI_COVER"| cover["TestEverySpecOperationIsDriven"]
```

- **The check.** `broker/internal/gateway/apicheck` wraps both listeners. With `-tags apicheck` and
  `BROKER_APICHECK_DIR` set, it validates each request under `/v1/` and `/.well-known/` before the handler runs, and
  the answer after: status, headers, content type and, for JSON, the body against its schema. A route the broker
  answers with success that the spec does not name is a violation too. An exchange with a client that left is
  reported but not checked: a request whose body stopped before its end, an answer nobody was there to get. It
  never changes an answer. Without the tag, `Wrap` returns the handler as it is, so release builds carry no checking.
- **Every e2e test.** `e2e/go/stack` builds the broker with the tag and gives each broker a report. When a test
  ends, any violation fails it, with the operation, the status and what broke. That covers both sides: the
  broker's answers, and the requests of whatever called it, the web app in `apps/pwa/e2e` included (its brokers run under
  `TestWebStack`). A test that breaks the spec on purpose takes its violations with `Broker.TakeAPIViolations`.
- **The check checks itself.** `e2e/go/openapi` `TestCheckCatchesWhatBreaksTheSpec` sends a body of the wrong shape,
  a missing required field, the wrong content type and a missing parameter, and fails unless each is reported.
- **Coverage.** every group of the two suites collects its brokers' reports (`E2E_OPENAPI_COVER`) and prints the
  operations they answered with success, which stays with its remembered output. `mise run e2e:openapi` gathers them, and
  `TestEverySpecOperationIsDriven` fails if any operation in either spec is in none. Run it after changing a route, or before a release.
- **Speed tests** (`e2e/go/perf`) start their brokers with `NoAPICheck`, so the numbers measure the broker alone.

The Apple apps' UI tests (`e2e/apple`) run against the brokers of the same web stack, so their sign-in, upload and
cover requests are checked as well; a violation fails `TestWebStack`.

## Changing a route

1. Change the handler and the spec in the same pull request. A new route gets an `operationId`.
2. Make sure an e2e test drives it to success, then run that test: it fails if the two disagree.
3. Run `mise run e2e:openapi` for a new route, or when you are not sure every operation is still driven.
