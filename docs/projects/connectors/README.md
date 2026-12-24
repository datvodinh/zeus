# Connectors: secrets an agent uses but never sees

> Status, 2026-12-14: Ready to finish. The broker, the web app and the migrations run on the server (R.1, R.3); left:
> the Apple app built with Xcode (P8.5, T15) and the signed daemon (R.2: the server still offers daemon 1.0.0, which
> the Mac worker runs, so Revoke fails there). How it got here: P1 is built: a connection names its hosts or is plain, a run holds
> stand-ins and its egress proxy swaps the values in for those hosts only. On 2026-12-10 the owner replaced stand-ins
> with an env file the daemon writes for the run and a person's approval once per thread (D13 to D20); P1 is removed
> when P5 ships. P2 to P7 are built (2026-12-14): no stand-ins are left. P8, the Connections page, was opened on
> 2026-12-14 because the apps still show the old model (H8 to H13): D21 to D29 answered, the
> [prototype](prototype/index.html) approved (G.4); P8 built on the broker, the project side, the web and the Apple
> apps (2026-12-14), the Apple apps not yet built with Xcode (P8.5, T15).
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

### The Connections page (2026-12-14)

At commit `e99511a6`, after P7. The model is built; the page that shows it is not.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H8 | The list groups by storage kind: "Accounts" (`github_token`) over "Credentials", each row a name in mono and the kind | `features/credentials/CredentialsScreen.tsx` `groups`; `Features/Credentials/CredentialScreens.swift` | A connector is an outside system and what it is for (rule 1); the row shows neither, and the description is a click away |
| H9 | The GitHub token is the first row, as "github · GitHub · Not in use" | same; the token is written by the GitHub sign-in (`broker/pkg/auth/github.go`, `OnGitHubToken`) | Git hosting is the platform's exception, not a connector ([design, section 3](../git-source-of-truth/design.md#3-secrets-are-connectors)); here it reads as one, with lease words it never has |
| H10 | The page speaks in leases: "Not in use" or "Leased to N", "Leases now" with countdown bars, Revoke All Leases | `CredentialDetail.tsx`, `CredentialScreens.swift` `Leases Now` | Since D16 what a person decided is which threads may use it, kept until each resolves; a lease's expiry is "a record and a UI hint" ([secrets.md](../../product/infrastructure/secrets.md)). A thread allowed and between runs shows "Not in use", and a bar counts down to nothing |
| H11 | Three words for one thing: the tab, the button and the empty state say Credential, the sheet says Connection, the design says connector | `MachinesPage.tsx`, `AddCredentialSheet.tsx`, `03_layout_and_elements.md` | The person cannot tell whether a credential and a connection differ |
| H12 | The empty state has no button on the web | `CredentialsScreen.tsx` `credentials-empty` | The design system's empty state has Add Credential ([06](../../product/design/design_system/06_interaction_and_states.md)); the Apple apps have it |
| H13 | No app deletes a connection | `credentialRevoke` takes `delete`; no screen sends it | A connection made in error stays in the workspace's pool, and every thread may ask for it |

## What stays

- The description, the variable names, the coordinator's `connections` tool (never a value) and `needs.secrets`.
- Environments, and the machine scope (D7).
- Model sign-ins and keys: on each worker, never in the broker, never a connector.
- The GitHub App and the owner's GitHub token: git hosting is the platform's exception; the token moves into OpenBao
  with the rest (P4) but is not a connector.
- The grants between a project's computer and the broker (H7): unchanged, they carry the new lease shape.

## Design

### An env file, approved once per thread (2026-12-10)

The owner's decisions D13 to D20 replace stand-ins and the swapping proxy. The sections after this one describe P1
as built; P7 removes it.

- **A connector is a group of key-values for one outside system**, such as an S3 bucket's key id, secret key,
  bucket and endpoint. The agent writes the code that connects to it (rule 3); the platform never writes an adapter.
- **A person approves, once per thread** (D16). The first time a thread needs a connector, a question goes to the
  Inbox naming the thread, the connector and why the thread needs it. Approved, the thread keeps it until it
  resolves, across its runs and moves; a new thread asks again. An unanswered question expires as a deny.
- **A schedule is approved when it is made** (D17). Making or editing a schedule names its connectors, and that
  approval counts for its runs; anything else a scheduled run asks for is refused at once.
- **The daemon writes an env file for the run** (D13): the approved connectors' values, one `KEY=value` a line, in a
  file the run's user may read and nobody may write (mode `0400` on Linux and macOS, an ACL granting that user read
  only on Windows). The brief names the file's path and the variables in it, and says to source it for the commands
  that need it (`set -a; . <path>; set +a`) and never to print it. A connector approved during the run is added to
  the file. The agent's own process never holds a value; a command that sources the file does.
- **Temporary by construction** (D18). The daemon deletes the file when the lease expires, when the thread resolves,
  and when the connector or its lease is revoked, so the next command that sources it gets nothing. A process
  already running keeps what it read.
- **Output is redacted** (D14). The daemon scrubs every value in the run's file from command output and from the
  transcript before the model reads it, as it does for checkpoints. Best effort: a value encoded or split passes.
- **Real values, no swap** (D15). Every value in the file is real, so the egress proxy ends no TLS and every host is
  a tunnel again; a connector is no longer plain or bound, since every connector is what plain was. SSH keys still
  go through the run's own SSH agent (P2, D5): `ssh` and `git` need no file.
- **The workspace's pool** (D19). Any project's threads may ask for any connector; the approval is the gate, and the
  computers scope (D7) still limits where a value may go.

What this does not stop: the file is only as private as the run's user. Terminal agents run as the daemon's user
([sandbox.md](../../product/infrastructure/sandbox.md)), so on one computer another run of the same user could read it.
A container for each thread was designed and dropped ([agent sandboxes](../agent-sandboxes/README.md)).

### The run sees stand-ins; the proxy swaps them in (P1, removed by P7)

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
(D7). "Ask each time" may already be gone: [contract-leftovers](../finished/contract-leftovers/README.md) P1 removes it, and
P3 then skips it.

### Values in OpenBao (P4)

Each connector is one KV v2 secret at `connectors/<env>/<name>` in the workspace's mount, a map of its variables:
written whole, versioned by OpenBao, read whole for a lease. Postgres keeps the name, environment, description,
hosts, plain, computers, and each variable with its hint (D8). The broker refuses to start without OpenBao; the
sealed values are moved once and their columns dropped. This is git-source-of-truth's phase 8, done here (D11).

### The Connections page (P8)

The page shows the model as it is built: one kind of thing, an outside system with what it is for and its values,
which a person allows a thread to use. Screens: [prototype/index.html](prototype/index.html).

- **One word: Connection** (D22). Machines' tab is Connections (`/machines/connections`; `/machines/credentials`
  and `/credentials` redirect), with Add Connection, "No connections yet" and its button (H12). The wire keeps
  `credential.*` and the kind `connection`.
- **A row is the outside system.** The name, then the first line of What it is for, then where it is allowed:
  "Allowed in 2 threads · 1 schedule", or "Not allowed anywhere yet". No kind, no lease (H8, H10).
- **Its page** holds, in order: What it is for, Values (each variable with ••••hint), Where it is used (the hosts,
  when there are any), **Allowed in**, Computers, then Edit Connection, Revoke Everywhere and Delete Connection.
- **Allowed in** (D24) lists each thread that allowed it and has not resolved, as its project and title with
  "Running" while a run holds the file and "Allowed 2 h ago" otherwise, each with Revoke; then each schedule a
  person saved naming it, which opens that schedule (D28). With none: "No thread has it. A thread asks you the first
  time it needs it." Revoke takes the thread's approval away, ends its run (its file goes), and the thread asks
  again next time (D26). Revoke Everywhere does that to every thread and leaves the schedules. No countdown bars
  (H10); a lease stays a record in the audit log.
- **Delete Connection** (D29) asks once, then revokes everywhere, removes it from the schedules that name it and
  deletes its values from OpenBao (H13).
- **The GitHub token leaves the page** (D23). Settings > Accounts' GitHub row, which already shows the sign-in,
  says what the token is for: "octocat · Repository access", with Remove Access. It is never listed with
  connections, and the coordinator's `connections` tool never names it.
- **Every app.** The web (`features/credentials/` becomes `features/connections/`), and the iPhone, iPad and Mac
  (`Features/Credentials/`, `CredentialGroups.swift`), the same words and order.

How the broker knows where a connection is allowed (D25): the approval is the project's (`inbox.ConnectorApproved`),
and the project may be held on its own computer, so the broker cannot read it. The project side tells the broker
over the seam when a thread is allowed a connection (`connections.allowed {name, thread, title, project}`) and when
that ends (`connections.released`: the thread resolved, or you revoked it), and when a person saves a schedule naming
connections. The broker keeps them in `connection_uses` and lists them in `CredentialInfo.allowed`. Revoke is
`credential.disallow {name, thread}`, which the broker passes to the project side, which marks the approval revoked
and cancels the run.

### Wire

- P8: `CredentialInfo.allowed` (17), repeated `ConnectionUse {thread, title, project, project_name, schedule,
  schedule_name, since_ms, running}`; the request `credential.disallow {name, thread}` (an empty thread is every
  thread); the seam's `connections.allowed`, `connections.released` and `connections.disallow`. `leases` (11) stays
  for an older app. Contract section 1 and the change log get a version.
- `CredentialSet` and `CredentialInfo` gain `hosts` and `plain`.
- `Lease` gains `connectors`: each with its name, hosts and values. `Lease.env` carries plain values only. A daemon
  from before this reads `env` only, so it gets plain connectors and none bound to hosts: it fails closed (D9).
- The seam gains `credentials.lease`, which answers a whole `Lease` with stand-ins for every value, and the broker's
  `Fill` fills the connectors too. `credentials.lease_secrets` stays for a project computer that runs an older
  daemon and answers plain values only.

## Questions

D1 to D12 were decided by Claude on the owner's go-ahead of 2026-12-07 ("go with (a)", then "make code changes here
and push direct to main"). D13 to D19 are the owner's, 2026-12-10, and overrule D1 to D4, D10 and D12: there are no
stand-ins left to place, swap or put back. The build follows the answer.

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
| D13 | How does a run get a connector's values? | Stand-ins in its environment, swapped by the proxy; an env file the daemon writes | An env file | The owner's: the daemon writes a read-only file and tells the agent its path, and the agent sources it for the commands that need it | An env file | The owner, 2026-12-10 |
| D14 | The agent can read the file, so `cat` or `echo` puts a value in its context. What guards? | Redact output; the brief only | Redact output | 75%: the brief alone guards nothing an agent is talked into printing | Redact output | The owner, 2026-12-10 |
| D15 | What goes in the file for a connector bound to hosts? | Stand-ins where possible; real values for all | Stand-ins where possible | 60%: stand-ins keep an API key out of reach; the owner chose one path for every value | Real values for all | The owner, 2026-12-10 |
| D16 | Does using a connector need a person? | Never (contract v1.31); once per thread; every lease; once per project | Once per thread | 70%: least privilege per task with one card a thread, not one a run | Once per thread | The owner, 2026-12-10 |
| D17 | A scheduled run, with nobody there to approve | Approved in the schedule; waits for approval | Approved in the schedule | 80%: fail closed for what the schedule did not name, and no run waits on an Inbox at night | Approved in the schedule | The owner, 2026-12-10 |
| D18 | When does a value stop being available? | When the run ends; when the file is deleted | When the file is deleted | 80%: follows from D13, and makes lease expiry and revocation hold for every later command | When the file is deleted | Claude, following D13, 2026-12-10 |
| D19 | Who may use a connector? | The workspace's pool; per project | Per project | 55%: a team's projects may not all need every key | The workspace's pool | The owner, 2026-12-10 |
| D20 | Does a connector still name hosts? | No; yes, as information for the agent and the egress allowlist | Yes | With no swap, hosts guard nothing on their own; as the brief's information and the run's egress allowlist they still say where a value may go | Yes: the brief names each connector's hosts and the run's egress allowlist admits them | The owner, 2026-12-14 |
| D21 | A schedule the coordinator makes names connections. Who approves them? | Its runs get them (made is approved); they wait until you save the schedule; an Inbox card when it names them | Wait until you save it, until there is a card | 70%: D17 says the approval is in the making, and the coordinator is not a person; a card is the better flow but there is none for schedules yet | Wait until you save it; a card can replace it later | The owner, 2026-12-14 |
| D22 | What are they called in the apps? | Connections; Connectors; Credentials | Connections | 75%: the sheet and the wire kind already say it; fewest renames | Connections | The owner, 2026-12-14 |
| D23 | Where does the GitHub token go? | GitHub setup, off this page; its own section on this page; out of the apps | GitHub setup | 80%: git hosting is the platform's exception, not a connector | GitHub setup: Settings > Accounts' GitHub row, where the sign-in that writes it already is (the place is Claude's) | The owner, 2026-12-14 |
| D24 | What does a connection's page show instead of leases? | The threads and schedules it is allowed in; the leases relabelled | Threads and schedules | 80%: that is what a person decided (D16, D17), and it lasts past a run | Threads and schedules | The owner, 2026-12-14 |
| D25 | How does the broker learn where a connection is allowed? | The project side reports it over the seam; the broker asks every project at each list; from the lease records | The project side reports it | 75%: a project on an offline computer still shows; leases end with the run and miss a thread between runs | The project side reports it | The owner, 2026-12-14 |
| D26 | What does Revoke on a thread do? | Takes the approval away and ends its run, and the thread asks again; ends the run only | Takes the approval away | 80%: ending a run alone is undone by its next lease, since the approval stands | Takes the approval away and ends its run | The owner, 2026-12-14 |
| D27 | Does a row show the description? | Its first line; no | Its first line | 70%: it is what says which outside system this is; a long one is cut at one line | Its first line | The owner, 2026-12-14 |
| D28 | A schedule in Allowed in | Opens the schedule, no Revoke here; Revoke removes it from the schedule | Opens the schedule | 70%: the schedule is where its connections are saved (D17); a change there is one place | Opens the schedule | The owner, 2026-12-14 |
| D29 | Delete Connection in the apps? | Yes, with one confirmation; no | Yes | 85%: no app can remove one today (H13) | Yes, with one confirmation | The owner, 2026-12-14 |

## Changed in the build

- P2 (2026-12-14): the SSH agent lives in a new daemon package, `worker/daemon/runenv`, not in `runner/`, which is
  at the 15-file limit's edge. Its socket is `<tmp>/ak-<run>.sock` beside the run's tool socket, so a jailed run
  reaches it the same way. A key with a passphrase is not one the agent can hold: it stays a plain value.

- P3 (2026-12-14): the migration is in the control set (`control/00002_one_kind.sql`), not the frozen one. A name
  a connection already had gets the old kind as a suffix (`stripe_SECRET`), as one environment did. Moved values
  are not resealed in SQL: each keeps what it was sealed under in `sealed_as` and the broker reseals it on start.
  A lease is recorded for a fixed hour, the run's lease length.

- P4 (2026-12-14): one KV mount with a prefix a workspace (`secret/workspaces/<id>/connectors/<name>`), not a mount
  each: the broker's token cannot mount an engine. There is no environment yet, so the path has none; the GitHub
  token is `workspaces/<id>/github-token`. The move runs as a step of the migrations, just before the one that drops
  the sealed columns, so no release reads both. A test-only link flag (`main.keysInFiles`) builds a broker that
  starts without OpenBao, to make the data folder a release before left. Removing a workspace leaves its values in
  OpenBao and prints them, since the broker's token may not list them. Spike S3 ran: 0.94 ms a read.

- P5 (2026-12-14): until P7 the file holds a plain connection's values only; one with hosts still reaches the run
  as stand-ins. A script schedule keeps its values in its environment, since the script is the command. The path
  is also `$CONNECTORS_FILE`, so a scenario or a script need not read the brief. Command output is redacted by
  rewriting Claude Code's Bash commands in the PreToolUse hook to pipe through `daemon redact`; the redactor reads
  the run's file, so it needs no socket. A wrapped command runs in a subshell (a `cd` in it does not carry over)
  with stderr merged; values under 4 characters are not redacted. Other harnesses get the transcript's redaction
  only. Revoking a connection already cancels the runs that leased it, which deletes their file; adding a connector
  approved during the run comes with P6.

- P6 (2026-12-14): the question is the `secret` approval action the apps already drew, not a new one, so no wire
  field changed (contract v1.78 is words). The daemon asks for every connection the thread names at each run's
  start; one already allowed in the thread is allowed at once with no card. A connection allowed during the run is
  leased again into the file, an SSH key into the run's agent with `SSH_AUTH_SOCK` in the file. A lease taken again
  extends the run's one lease. A schedule's connections count only once a person saved it naming them: one the
  coordinator named waits until you save it (D21, open), since schedules have no Inbox card yet. Until P7 a
  connection with hosts allowed during a run does not reach it: stand-ins are made at the start only
  (`TestTheAgentSeesAStandIn` is skipped until P7 removes it).

- P7 (2026-12-14): `plain` is removed, not kept: with no swap every connection is what a plain one was (D15), so the
  flag would mean nothing. Its fields are reserved (contract v1.79) and control migration `00004` drops the column.
  Hosts stay, optional, per D20: the brief lists them and the thread's egress allowlist adds the hosts of every
  connection it names and may have (`ThreadEgress`, renamed from `ScheduleEgress`). `-egress-roots` is gone with the
  interception. The broker's grants, the stand-ins a project's computer gets for secrets it grants to another, stay:
  they are not this proxy's stand-ins. G.2 (a prototype of the hosts and plain fields) was waived by the owner.

- P8 (2026-12-14): `RunLease` also notes a thread's allowed connections, so a thread allowed one before P8, or
  reopened, shows at its next lease; a scheduled run's thread is never noted (its schedule is). Running asks the
  run's computer for the run's state, since a lease is recorded for an hour. Two pending questions for the same
  connection from two threads collapse into one card, as before P8. The web confirms in place (`Confirm.tsx`), as
  Delete Schedule does, not in a dialog; the Apple apps keep the old accessibility ids. The seam does not check that a
  computer reporting a use holds that project (gaps.md, Connectors).

## Out of scope

- Desktop agents typing a login into a browser (the Cua container would need the run's CA).
- gRPC and HTTP/2 to a bound host from the agent.
- Re-signing requests (AWS SigV4): that is code that connects to a system, which rule 3 rules out.
