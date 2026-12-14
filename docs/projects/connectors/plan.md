# Connectors plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

- Work on `main`, pushed directly (the owner's instruction, 2026-12-07); no worktree.
- Wire changes in `proto/` then `mise run gen`; every platform builds after it.
- New code in new files; no file on `tools/structure/baseline.json` grows; 500 lines a file, 15 source files a folder.
- Fail closed: a connector no person approved for the thread, or no schedule named, is never written to a run's file.
- The model provider's traffic is never decrypted. After P7 no traffic is.

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |
| S1 | Common clients trust a run's CA given through environment variables | curl, Python or Node refuses a certificate from a CA in `SSL_CERT_FILE` / `CURL_CA_BUNDLE` / `NODE_EXTRA_CA_CERTS` | macOS 26 (x86_64), curl 8.7.1 (SecureTransport, LibreSSL 3.3.6), system `python3`, Node, git, a Go 1.2x client; `2011f41d` | curl, `python3` `urllib`, Node `fetch` and git accept it. A Go program on macOS does not (it uses the platform verifier) and fails its TLS check with no value sent | Go clients on macOS listed as failing closed; Go on Linux reads `SSL_CERT_FILE` |
| S2 | Bubblewrap's run sees the CA files written in the system temp folder | The sandboxed run cannot read them | Not run: no Linux machine here | The full sandbox binds the folder in after its own `/tmp` (`sandbox.go`); the jail sees the whole file system | |
| S3 | OpenBao's KV answers a lease in under 50 ms more than the sealed column (git-source-of-truth S4) | The added time is over 50 ms at the median | macOS 26, OpenBao 2.6.6 in Docker (`e2e/compose.yaml`) on loopback, curl, 200 reads of a three-value secret, 2026-12-14 | Not disproved: a read takes 0.94 ms at the median, 1.45 ms at p95 | None |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | Stand-ins and the swapping proxy. `hosts` and `plain` on a connection (wire, migration, broker, web); `Lease.connectors`; the seam's `credentials.lease` and `Fill`; the daemon makes stand-ins and its egress proxy ends TLS for bound hosts and swaps | `mise run //services:check`, `mise run check`; T1 to T4 pass |
| P2 | SSH keys through the run's own SSH agent | T5 passes |
| P3 | One kind: env var, secret, SSH key and login become connectors (migration); Add Connection without a type; agent scope, lease length and "ask each time" removed; contract section 1 | T6 passes; no kind but `connection` and `github_token` in `credentials` |
| P4 | Values in OpenBao KV; the broker needs OpenBao; values moved and the sealed columns dropped (was git-source-of-truth phase 8) | T7 passes; no sealed value in Postgres |
| P5 | The env file: the daemon writes the approved values to a file only the run's user may read and nobody may write, names it in the brief, deletes it on expiry, resolve and revoke; command output and the transcript are redacted of every value in it (D13, D14, D18) | T8, T9 pass |
| P6 | Approval once per thread: a thread's first need of a connector is an Inbox question (wire, broker, apps); a schedule names its connectors and its runs are refused anything else (D16, D17) | T10, T11 pass |
| P7 | Stand-ins removed: the proxy's TLS interception, the run's CA and trust variables, `hosts` and `plain` unless D20 keeps hosts | T12 passes; no run's environment holds a stand-in |
| P8 | The Connections page: one word, rows by outside system, Allowed in (threads and schedules) with Revoke, Delete Connection, the GitHub token in Settings > Accounts; `CredentialInfo.allowed`, `credential.disallow`, the seam's `connections.*`, `connection_uses`; web, iPhone, iPad, Mac (D22 to D29) | T13 to T15 pass; no screen says Credential, Lease or Accounts for a connection |

## Order

P1 is the point of the project and ships first. P2 needs P1's lease shape. P3 needs P1 (plain). P4 is independent of
P2 and P3 and last, because it is the one move with no way back. P5 and P6 come before P7, so runs keep getting
their values while stand-ins go; P6 needs P3's one kind, so every secret asks the same way. P8 needs P6: what it
shows is P6's approvals. Its order: wire and seam, broker and project side, web, Apple apps, docs.

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1 | A connection bound to a host: the run's environment holds a stand-in, never the value; a request to the host carries the value (header, Basic auth, query, body); the response's echo of the value comes back as the stand-in; nothing the thread shows holds the value | `TestTheAgentSeesAStandIn` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestTheAgentSeesAStandIn` |
| P1 | A stand-in sent to a host the connector does not name reaches it as the stand-in | same test | e2e:go | same |
| P1 | Refused: a connection with no host that is not plain; a host that is not a host name; a plain connection's values reach the run as variables | `TestAConnectionHoldsSeveralValuesWithADescription` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections` |
| P1 | A project on its computer: the lease through the grant carries the connector with values filled in for the worker only | `TestTheAgentSeesAStandIn/on_its_computer`, and the property test `grants.TestASecretCrossesOnlyToTheComputerItIsGrantedTo` | e2e:go | same |
| P1 | Add Connection asks where it is used, or for plain; the page shows the hosts or "Agents see the values" | the connection test in `credentials.spec.ts` in `e2e/web` | e2e:web | `pnpm --filter e2e-web e2e credentials.spec.ts` |
| P2 | An SSH key in a connector: the run has `SSH_AUTH_SOCK`, `ssh-add -L` lists it, the key is in no variable | `TestSSHKeyThroughAnAgent` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestSSHKeyThroughAnAgent` |
| P3 | Old kinds are connectors after the migration; Add Connection has no type | `TestOneKind` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestOneKind` |
| P4 | A lease is served from OpenBao; no sealed value is left in Postgres; a broker without OpenBao refuses to start | `TestValuesInOpenBao` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestValuesInOpenBao` |
| P5 | The run's file holds the approved values, read-only to the run's user; a command that sources it has them; the file is gone after expiry, resolve and revoke | `TestTheRunSourcesItsFile` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestTheRunSourcesItsFile` |
| P5 | A value printed by a command never reaches the transcript or the model's input | `TestAPrintedValueIsRedacted` in `e2e/go/connections`, and a property test that no leased value survives redaction of any output | e2e:go | `cd e2e/go && go test ./connections -run TestAPrintedValueIsRedacted` |
| P6 | A thread's first need of a connector asks in the Inbox; approved, its later runs and moves do not ask; denied or expired, the file never has it | `TestAConnectorIsApprovedOncePerThread` in `e2e/go/connections`, and the Inbox question in `e2e/web` | e2e:go, e2e:web | `cd e2e/go && go test ./connections -run TestAConnectorIsApprovedOncePerThread` |
| P6 | A scheduled run gets the connectors its schedule names and is refused any other at once | `TestAScheduleNamesItsConnectors` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestAScheduleNamesItsConnectors` |
| P7 | No stand-in anywhere: the run's environment and file hold values, and the proxy tunnels every host | `TestTheAgentSeesAStandIn` replaced by `TestNoStandIns` in `e2e/go/connections` | e2e:go | `cd e2e/go && go test ./connections -run TestNoStandIns` |
| P8 | A thread allowed a connection is listed in its `allowed` until it resolves, also when its project is on another computer; a saved schedule naming it is listed; Revoke takes the approval away, ends the run and the thread asks again | `TestAConnectionListsWhereItIsAllowed` in `e2e/go/connections`; a property test that `allowed` never names a resolved or revoked thread | e2e:go | `cd e2e/go && go test ./connections -run TestAConnectionListsWhereItIsAllowed` |
| P8 | The page: Connections tab and words, a row's description and "Allowed in", Revoke, Delete Connection; no GitHub token in the list; Settings > Accounts shows it | `connections.spec.ts` in `apps/pwa/e2e` (renamed from `credentials.spec.ts`) | e2e:web | `pnpm --filter e2e-web e2e connections.spec.ts` |
| P8 | The same on the iPhone, iPad and Mac | the Connections UI test in `e2e/apple` | Apple (by hand) | dispatched by hand |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
| P1 migration | `credentials.hosts`, `credentials.plain`; existing connections set plain | Old apps do not send hosts: a new connection from one is refused unless plain, which they cannot set; they edit existing (plain) ones fine | Every existing connection is plain after start | The columns are additive; the previous broker ignores them |
| P1 broker | Lease carries `connectors` | An old daemon reads `env` only: plain connections still work, bound ones do not reach it (fails closed) | A run on an updated daemon gets stand-ins | Previous version |
| P1 daemon | Stand-ins and the proxy | | `printenv` in a run shows a stand-in | Previous version (`daemon.old`) |
| P4 | Values move to OpenBao | | Every connector opens through a lease after the move | None once moved: restore Postgres from the backup taken before |
