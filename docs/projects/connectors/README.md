# Connectors: secrets an agent uses but never sees

> Status, 2026-12-07: In execution. P1 is built: a connection names its hosts or is plain, a run holds stand-ins and
> its egress proxy swaps the values in for those hosts only. P2 to P4 are not started. D1 to D12 were decided on the
> owner's go-ahead and can be overruled.
> Scope: `proto/`, the broker, the daemon, the web app, the Apple apps (show only); contract section 1; migrations in
> the broker's Postgres, and a one-way move of secret values into OpenBao (P4).
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

[The git-as-source-of-truth design, section 3](../git-source-of-truth/design.md#3-secrets-are-connectors) sets the
rules for secrets:

1. A secret is a connector: a group of key-value pairs with a description of the outside system and what it is for,
   the workspace's, scoped by environment.
2. Its values are in OpenBao's key-value store, which is required; Postgres holds no secret.
3. Nothing connects to the outside system in code; the agent works out how from the description.
4. A secret never enters an agent's context (best effort: every path is built to keep values out).
5. A worker holds a value only while it needs it.

The connection built on 2026-12-06 (web-navigation phase 4) has the shape of rule 1 and breaks rules 2, 4 and 5, and
it sits beside the old kinds rather than replacing them.

## Findings

At commit `2011f41d`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | A connection's values reach the agent's process as plain environment variables | `services/internal/daemon/runner/start.go:37-40` puts `Lease.env` into the run's env; `broker/credentials/connections.go` `leaseConnection` fills it with the values | `printenv` or `echo $STRIPE_API_KEY` puts the value in the transcript, the model's context and the provider's logs. Rule 4 is not even attempted |
| H2 | Redaction covers checkpoints only | `runner/checkpoints.go:20` (`Scanner{Known: r.known}`); nothing scans tool output before the model reads it | A value an agent prints is not caught on the way to the model |
| H3 | The egress proxy is a pass-through `CONNECT` tunnel; it never sees inside TLS | `daemon/egress/egress.go` `connect` and `pipe` | Swapping a value in on the way out needs the proxy to end TLS for the hosts that use it |
| H4 | A connection is one more kind beside `env_var`, `secret`, `ssh_key`, `login`, `github_token`, and carries their scopes (`machines`, `agents`, `lease_s`, `ask_each_time`) | `broker/credentials/credentials.go:47`, `proto/protocol/v1/logins.proto` `CredentialSet` | Rule 1 says secrets are connectors; today they are connectors and four other things. An SSH key or a login reaches a run as a plain variable too |
| H5 | Values are sealed in Postgres (`credentials.value_sealed`, `credential_values`); OpenBao is optional and holds only the key | `broker/vault/values.go`, `vault/transit.go`, migration `00043_connections.sql` | Rule 2 is planned as git-source-of-truth phase 8, which now has a new table to move |
| H6 | A lease's expiry is a record only: the value stays in the process for the whole run | `docs/product/security.md`, Lease records; [gaps.md](../../engineering/gaps.md) Lease expiry | Rule 5: the agent's process holds the value as long as it runs |
| H7 | The broker already swaps stand-ins for values, one hop: the computer that holds a project gets stand-ins and the broker fills them in on the way to the worker | `broker/grants/grants.go` `Stand`, `Fill`; `seam/remote/grant.go` | The same idea, one hop further, keeps values from the agent |

## What stays

- The description, the variable names, the coordinator's `connections` tool (never a value) and `needs.secrets`.
- Environments, and the machine scope (D7).
- Model sign-ins and keys: on each worker, never in the broker, never a connector.
- The GitHub App and the owner's GitHub token: git hosting is the platform's exception; the token moves into OpenBao
  with the rest (P4) but is not a connector.
- The grants between a project's computer and the broker (H7): unchanged, they carry the new lease shape.

## Design

### The run sees stand-ins; the proxy swaps them in

```mermaid
sequenceDiagram
  participant A as Agent (process)
  participant P as Run's egress proxy (daemon)
  participant S as api.stripe.com
  Note over A: STRIPE_API_KEY=sk_test_9f3c…(stand-in)
  A->>P: CONNECT api.stripe.com:443
  Note over P: api.stripe.com is a host of the connector: end TLS with the run's CA
  A->>P: POST /v1/charges, Authorization: Bearer <stand-in>
  P->>S: same request, the value in the stand-in's place (real TLS, verified)
  S-->>P: response
  P-->>A: response, any value in it put back as its stand-in
```

- **A connector names its hosts** (D1, D2): the host names its values are sent to (`api.stripe.com`,
  `*.supabase.co`). The proxy swaps a stand-in for its value only in a request to one of its connector's hosts, and
  only over TLS (D3). A stand-in sent anywhere else is worth nothing, so an agent that is talked into sending it to
  another host sends nothing of value.
- **The proxy ends TLS only for those hosts.** Every other connection, the model provider's included, stays a
  pass-through tunnel as today. For a bound host it presents a certificate from a CA made for the run (an ECDSA
  key in the daemon's memory, never on disk, gone when the run ends), and talks to the real host over TLS that it
  verifies against the system's roots.
- **The run trusts that CA** through the variables clients read: `SSL_CERT_FILE`, `CURL_CA_BUNDLE`,
  `REQUESTS_CA_BUNDLE`, `GIT_SSL_CAINFO` (the system bundle with the run's CA added) and `NODE_EXTRA_CA_CERTS` (the
  run's CA alone). A client that ignores them (a Go program on macOS, spike S1) fails its TLS check: it gets an
  error, never a value.
- **What is swapped:** the request's path and query, every header (an `Authorization: Basic` header is decoded,
  swapped and encoded again) and the body. In the response, any value is put back as its stand-in, headers and
  body, so an API that echoes a key does not hand it to the agent (D12). The proxy asks the host for an uncompressed
  response so it can read it.
- **A stand-in** keeps the value's leading letters up to its last `_` or `-` within the first 12 characters
  (`sk_test_`, `ghp_`), then random characters, so SDKs that check a key's prefix accept it. It is made by the daemon
  for the run, new for every run.
- **WebSocket**: the opening request is swapped; frames after it are not. **HTTP/2 to the agent**: the proxy speaks
  HTTP/1.1 to the agent for bound hosts (HTTP/2 to the real host is fine), so gRPC to a bound host does not work
  (a gap).

### When a value cannot be swapped: plain

Some secrets cannot work as stand-ins: a database password on its own protocol, a key that signs requests on the
client (AWS SigV4, HMAC webhooks). A connector can be marked **plain** ("Agents see the values"): its values reach the
run as today, and the apps say so on it (D4). A connector needs hosts unless it is plain. Connectors that exist
before this ships are moved as plain, so nothing breaks, and the apps ask the owner to add hosts.

### SSH keys through an agent socket (P2)

A value that is an OpenSSH or PEM private key is not put in the environment at all: the daemon loads it into an
SSH agent of its own for the run and gives the run `SSH_AUTH_SOCK` (D5). `ssh` and `git` sign with it; the key is
never readable from the run.

### One kind (P3)

`env_var`, `secret`, `ssh_key` and `login` become connectors: one value each, under the variable their name spells
today, plain, with the description "Moved from \<kind\> \<name\>: say what it is for and where it is used" (D6). Add
Connection offers no type. The agent scope, lease length and "ask each time" go; environment and computers stay
(D7).

### Values in OpenBao (P4)

Each connector is one KV v2 secret at `connectors/<env>/<name>` in the workspace's mount, a map of its variables:
written whole, versioned by OpenBao, read whole for a lease. Postgres keeps the name, environment, description,
hosts, plain, computers, and each variable with its hint (D8). The broker refuses to start without OpenBao; the
sealed values are moved once and their columns dropped. This is git-source-of-truth's phase 8, done here (D11).

### Wire

- `CredentialSet` and `CredentialInfo` gain `hosts` and `plain`.
- `Lease` gains `connectors`: each with its name, hosts and values. `Lease.env` carries plain values only. A daemon
  from before this reads `env` only, so it gets plain connectors and none bound to hosts: it fails closed (D9).
- The seam gains `credentials.lease`, which answers a whole `Lease` with stand-ins for every value, and the broker's
  `Fill` fills the connectors too. `credentials.lease_secrets` stays for a project computer that runs an older
  daemon and answers plain values only.

## Questions

Decided by Claude on the owner's go-ahead of 2026-12-07 ("go with (a)", then "make code changes here and push direct
to main"). Each can be overruled; the build follows the answer.

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Where is a stand-in swapped for its value? | Any host; only the connector's hosts | Only its hosts | 90%: swapping on any host turns a stand-in into the value for whoever an agent is talked into sending it to | Only its hosts | Claude on the owner's go-ahead, 2026-12-07 |
| D2 | Hosts per connector or per value? | Connector; value | Connector | 75%: one system, one set of hosts; changes if a connector mixes systems | Connector | same |
| D3 | Swap over plain HTTP? | Yes; no | No | 85%: the value would cross the network in the clear | No | same |
| D4 | What of a secret that cannot be swapped? | Refuse it; plain, marked | Plain, marked in the apps | 70%: the git-as-source-of-truth design says best effort; refusing leaves databases and AWS out | Plain | same |
| D5 | SSH keys | A variable; an SSH agent socket | Agent socket | 85%: `ssh` and `git` use it as they are | Agent socket | same |
| D6 | The other kinds | Keep; move into connectors as plain | Move, plain | 80%: one shape; plain keeps their runs working until hosts are added | Move | same |
| D7 | Scopes | Keep all; environment and computers; environment only | Environment and computers | 65%: "only on my workstation" is real least privilege; agent scope and lease length were never enforced in a way that held | Environment and computers | same |
| D8 | Hints (last 4 characters of a long value) | In Postgres; in OpenBao metadata; none | In Postgres | 55%: four characters of a 30+ character key, what GitHub and Stripe show; changes if the owner reads rule 2 strictly | In Postgres | same |
| D9 | An older daemon | Plain values for it; nothing bound to hosts | Nothing bound to hosts | 80%: fail closed; daemons update themselves when idle | Fail closed | same |
| D10 | Scripts | Plain values; stand-ins like agents | Stand-ins | 70%: a script's output is read by agents too | Stand-ins | same |
| D11 | The move to OpenBao | git-source-of-truth phase 8; here | Here (P4) | 80%: the same code, and that plan waits on this shape | Here | same |
| D12 | Put values in responses back as stand-ins? | Yes; no | Yes | 85%: some APIs echo keys back | Yes | same |

## Out of scope

- Desktop agents typing a login into a browser (the Cua container would need the run's CA).
- gRPC and HTTP/2 to a bound host from the agent.
- Re-signing requests (AWS SigV4): that is code that connects to a system, which rule 3 rules out.
