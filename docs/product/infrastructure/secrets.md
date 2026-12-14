# Secrets

The vault, connections and leases: how agents use outside systems without holding the values.

## Secrets: the vault and leases

The connector shape of [the git-as-source-of-truth design](../../projects/git-source-of-truth/design.md) is built as the
**connection** (below). An agent's own process never holds a connection's value: a plain connection's values are in
a file of the run that its commands source, and redacted from what they print (The run's file, below); a connection
with hosts reaches the run as stand-ins that its egress proxy swaps for the values on the way to those hosts
(Stand-ins, below). Its values are in OpenBao's key-value store, so a broker needs OpenBao.

Designed, not built ([the connectors project](../../projects/connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10),
2026-12-10): stand-ins and the swapping proxy go, so every value goes through the run's file, and a person approves
each connection once per thread (a schedule names its own).

The vault holds what you gave the broker to hand out: connections and the GitHub token. It
holds no model credential of any kind: no subscription sign-in, no model API key, no Claude token (Model sign-ins,
below).

Code: `broker/pkg/vault`, `broker/pkg/lease`, `broker/pkg/credentials`
(`LeaseSecrets`, `connections.go`), `broker/pkg/grants`, `project/threads/leases.go`
(`RunLease`).

- **Storage.** Every credential value is in OpenBao's key-value store (KV v2, `-bao-kv`, `secret` by default), one
  secret a credential under the workspace's own prefix: `workspaces/<workspace>/connectors/<name>` holds a
  connection's values by the variable each reaches a run as, written whole on each change, and
  `workspaces/<workspace>/github-token` holds `{"token": …}`. Postgres keeps only each connection's row and each
  value's variable and hint in `credential_values (kind, name, key, hint)`; no value and no sealed value is there, so
  a database dump with the data folder holds none, and OpenBao's audit log can record every read. Deleting a
  connection deletes its secret with every version. One mount with a prefix a workspace, not a mount each: the
  broker's token cannot mount an engine, and its policy reaches only `secret/data/workspaces/*`
  ([run-a-broker.md](run-a-broker.md#openbao)). A broker without OpenBao does not start. OpenBao changes where a
  value is, not who may use it: that is still the leases and grants below, and machines never talk to OpenBao.
  Only `lease` imports `vault` (depguard). The app API is write-only: `credential.list` returns names, scope, a
  connection's description and variables, and the last characters as a hint, never a value.
- **The move into OpenBao.** Before, values were sealed in Postgres, under `<data>/vault.key` or a Transit key. The
  first start of this release opens each one, writes it into the key-value store, clears it, deletes `vault.key`
  (it logs `deleted vault.key`), and only then runs `control/00003_values_in_openbao.sql`, which drops the sealed
  columns and refuses to while any sealed value is left (`lease.MoveStep`, a `db.Step` before that migration). A
  move cut short keeps what it has not moved, and the next start goes on.
- **Kinds:** `connection` and `github_token` (one kind, contract v1.77). Each has a name unique for its kind and an
  optional list of computers it may be used on. `credential.set` refuses `env_var`, `secret`, `ssh_key` and `login`
  with `bad_request` ("Add it as a connection: …"). Migration `control/00002_one_kind.sql` moved every one kept
  before into a plain connection with one value under the variable its name spelled (`deploy/token` became
  `DEPLOY_TOKEN`), described "Moved from \<kind\> \<name\>: say what it is for and where it is used"; a name a
  connection already had got the kind as a suffix (`stripe_SECRET`). Each moved value keeps what it was sealed under
  in `sealed_as`, and the vault reseals it once, on start, for that connection and that variable only. The agent
  scope and the lease length went with it (they were never enforced in a way that held): a lease is recorded for
  an hour, as the run's lease is good for. There is no "ask each time": it decided nothing and
  left the wire, the table (migration `00048_drop_ask_each_time.sql`) and the apps in contract v1.67. `credential.set` refuses the kinds
  `api_key` and `claude_token` with `bad_request`: "A model key or sign-in is set on the worker, not stored here".
  Migration `00042_no_model_credentials.sql` deleted every stored credential and lease of kinds `api_key`,
  `claude_token` and `agent_login`.
- **Connections.** A connection is an outside system your agents may use: a name, a description
  (required, at most 1000 characters: what it connects to and what for; agents read it, so it is never a secret) and
  1 to 32 values (`CredentialSet.description`, `values`: `CredentialValue {key, value}`). Each value is stored under
  the environment variable it reaches a run as: capitals, digits and `_`, not starting with a digit, at most 64
  characters. A change sends the whole set: a key left out is removed, an empty value keeps the stored one, and no
  values at all keeps every value (a change of scope only, still with the description). Refused: no description
  ("Say what the connection is for: …"), no value ("A connection needs at least one value"), a bad variable name, a
  key twice, a new key without a value, and a model key variable ("\<KEY\> is a model key: it is set on the worker,
  not stored here"). `CredentialInfo` carries the description and the keys with their hints (`CredentialKey {key,
  hint}`). Values are addressed by connection and key, so moving them into OpenBao later changes only the store.
  A connection also names its **hosts** (`hosts`: up to 16 host names, or `*.` and a domain; no scheme, port or
  path), where its values may be sent, or is **plain** (`plain`: agents see its values, for what cannot be swapped
  on the way, such as a database password or a key that signs requests). One with neither is refused ("Say where
  the connection is used: …"), as is a host that is not a host name. Migration `00044_connector_hosts.sql` made every
  connection from before plain, so their runs work as they did until hosts are named.
- **Model sign-ins** are not here. Each agent runs on what its own computer is signed in with: the CLI's own
  sign-in made on that computer, or a provider key in that daemon's environment
  ([harnesses.md](harnesses.md#sign-ins-and-limits)). A run's lease (`LeaseGet {run}`) is only `Lease {env, expires_ms}`
  and never carries one. A stored secret whose name spells a model key variable (`openrouter/api-key` becomes
  `OPENROUTER_API_KEY`), or a connection value under one, is never given to an agent run; a script run still gets
  it. The daemon drops any model key variable from a lease before an agent sees it, and scripts do not inherit the
  daemon's model keys.
- **Task secrets.** A thread's `needs.secrets` names connections (the coordinator's `start_thread`;
  its `connections` tool lists them without values). The broker leases each one whose computers allow this run: a
  plain connection as every one of its values, each under its own variable, and a connection with hosts as `Lease.connectors` (its name, hosts and values), which the
  daemon gives the run as stand-ins; each is recorded as one lease, extended when the run leases again.
- **Approval once per thread** (contract v1.78). The broker leases only the connections a person allowed the
  thread, or that the thread's schedule names as a person saved it (`inbox.ConnectorApproved`). At its start the
  daemon asks for each connection the thread names (an approval, `action` `secret`, `detail` its name): one
  allowed before in the thread, or named by the schedule, is allowed at once; another is a question in the Inbox
  and the thread, and the run goes on meanwhile. Allowed, the daemon leases again and writes the run's file whole,
  an SSH key going to the run's agent and `SSH_AUTH_SOCK` into the file. Denied or expired, nothing is leased. A
  scheduled run is refused at once any connection its schedule does not name, with a line in its thread and no
  card; a schedule the coordinator or a file named connections in waits until you save it in the app
  (`schedules.ConnectorsApproved`). For a project held on its computer a connection's values go through the
  broker's stand-ins like any other secret (below).
- **A project on its computer: grants.** The computer that holds a project decides which run gets which secret, and
  never has a value (`broker/pkg/grants`, `shared/seam/remote/grant.go`). When its project
  side asks the broker for a task secret, a connection or a GitHub token, the question carries a grant: the computer the
  secret is for, an expiry a minute away, and a signature by the asking computer's machine key over
  `secret-grant-v1`, the question, that computer and the expiry. The broker checks it against the key the computer
  paired with and answers with a stand-in, a random name for the value. It puts the value in the stand-in's place
  only in two spots: in the lease or git credential it passes on from that computer to the computer the grant names,
  and when that same computer has the broker use a GitHub token at GitHub. A stand-in is good for five minutes, is
  worth nothing to any other computer, and one that reaches a computer it was not granted to is dropped. A question
  with no grant gets no secret. Each grant is audited (`secret.grant`: who granted, what, to which computer).
  What this does not stop: the computer that holds a project decides its runs, so it can grant a secret to any of
  your computers the credential's own scope allows, itself included. It cannot read a value it grants to another.

  ```mermaid
  sequenceDiagram
    participant R as Computer that runs the agent
    participant B as Broker (vault)
    participant C as Computer that holds the project
    R->>B: lease for run r
    B->>C: passes the request on
    C->>B: which key? + grant signed for R
    B-->>C: stand-in
    C-->>B: lease with the stand-in
    B-->>R: lease with the value
  ```
- **Stand-ins.** For each value of a connection with hosts the daemon makes a stand-in for the run: the value's kind
  prefix when it is 24 characters or more and starts with one (`sk_test_`, `ghp_`), then random letters and digits,
  as long as the value and at least 24. The run's variable holds the stand-in, and the agent's brief says so; only the
  run's egress proxy holds the values (`worker/daemon/egress`, `runner/connectors.go`). For a host that a
  connection names, and only for those, the proxy ends the run's TLS with a certificate from a CA made for the run (a
  key in the daemon's memory only, gone with the run) and sends each request on over TLS it checks against the
  system's roots (and `-egress-roots`, a PEM file for a company's own CA). On the way out it puts each value in for
  its stand-in in the path, the query, every header (a `Basic` authorization is opened and closed again) and the
  body; on the way back it puts the stand-in in for any value of 8 characters or more, in the headers and the body,
  so an API that echoes a key does not hand it to the agent. It asks the host for an uncompressed answer to read it.
  Every other host, the model provider's included, stays a tunnel the proxy cannot read, so a stand-in sent anywhere
  else is worth nothing. Plain HTTP is never swapped. The run trusts the CA through `SSL_CERT_FILE`,
  `CURL_CA_BUNDLE`, `REQUESTS_CA_BUNDLE`, `GIT_SSL_CAINFO` (the system's roots and the run's CA, in
  `<tmp>/ae-<run>-ca/`, bound into a sandbox) and `NODE_EXTRA_CA_CERTS`; curl, Python, Node and git read them. A
  client that reads none of them (a Go program on macOS) fails its TLS check and sends nothing. A WebSocket's opening
  request is swapped and its frames are not; the proxy speaks HTTP/1.1 to the run for these hosts, so gRPC to one
  does not work ([gaps.md](../../engineering/gaps.md)). What this does not stop: an agent that can make the host echo a
  value in a form the proxy does not match (encoded, split) can read it.

  ```mermaid
  sequenceDiagram
    participant A as Agent (STRIPE_API_KEY = stand-in)
    participant P as Run's egress proxy
    participant S as api.stripe.com
    A->>P: CONNECT api.stripe.com:443, then TLS with the run's CA
    A->>P: Authorization: Bearer stand-in
    P->>S: Authorization: Bearer value (TLS checked against the real roots)
    S-->>P: answer
    P-->>A: answer, any value in it put back as the stand-in
  ```
- **The run's file.** A plain connection's values reach an agent's run in a file, not its environment: the daemon
  writes them as `KEY='value'` lines to `<tmp>/av-<run>.env` (mode `0400`: the run's user may read it, nobody may
  write it), sets `CONNECTORS_FILE` to its path, and the brief names the file and its variables and says to source
  it in the command that needs them (`set -a; . "$CONNECTORS_FILE"; set +a`) and never to print it. The daemon
  deletes it when the lease runs out and when the run ends (revoking a connection cancels the runs that leased it);
  a command that sources it then gets nothing, and one
  already running keeps what it read. A script schedule keeps its values in its environment: the script is the
  command (`worker/daemon/runner/envfile.go`, `worker/daemon/runenv`).
- **Redaction.** While a run has a file, the daemon's PreToolUse hook rewrites each Bash command Claude Code runs so
  its output, stderr too, passes through `daemon redact --file <file>` before the model reads it, keeping the
  command's exit status: each value of 4 characters or more shows as `[redacted NAME]`. The daemon redacts every
  event it keeps for the transcript the same way, on every harness. Best effort: a value encoded or split passes. A
  wrapped command runs in a subshell, so a `cd` in it does not carry to the next command, and its stderr comes
  merged into its output. Other harnesses get no command rewrite, only the transcript's redaction.
- **SSH keys.** A value that is an SSH private key (OpenSSH or PEM, without a passphrase), from a plain connection or
  one with hosts, reaches the run through an SSH agent of its own, never as a variable or a stand-in: the daemon
  serves it on `<tmp>/ak-<run>.sock` (mode `0600`, gone when the run ends), sets `SSH_AUTH_SOCK`, and the brief names
  the keys by their variables. The agent lists the keys and signs with them; it hands none out and takes none in, so
  `ssh` and `git` work as they are and no command reads the key (`worker/daemon/runenv`). A key with a passphrase
  stays a plain value.
- **Lease records.** Every lease is recorded (`leases` table, shown per credential in Settings) and audited; Revoke
  All Leases ends a connection's like any other. A lease keeps the title of its run's thread, which the project side
  sends with the question: the broker holds no thread of a project on its computer, and Leases now names it all the same. The
  expiry on a lease is a record and a UI hint: a value already in a process's environment stays there until the
  process ends. Revoking a credential ends every run holding it (the thread is placed again and leases fresh).
- **Git.** The broker holds a GitHub App key (`BROKER_GITHUB_APP_KEY_FILE`). The daemon sets itself as git's only
  credential helper (`GIT_CONFIG_*`, user helpers cleared, `GIT_TERMINAL_PROMPT=0`); on each request the broker mints a
  one-hour installation token with `contents` and `pull_requests` write, for the run's task repositories only. Pull
  requests are opened by the broker (`open_pull_request` agent tool), so agents never get a `GH_TOKEN`.
  Checks are read with a second token that can only read checks and commit statuses. Merging (`pr.merge`) is a request
  of a signed-in app; no agent tool reaches it, and the head the person
  looked at is pinned in the merge. The coordinator's `merge_pull_request` merges only a pull request of its project
  whose base is the project's integration branch, never the default branch; others are refused and audited. A pull request's files pass through the broker and are not stored; a thread's own
  changes are stored only in its checkpoints, redacted like them. The computer that runs a project's coordinator
  also gets a token for the project's one repository, to keep its clone (`GitCredentialGet` with `project`); the
  project's side answers no other computer, and git gets it as an `http.extraheader` in its environment, never in the
  clone's config or on its command line. Making a project checks that the App reaches its repository and may push
  there, and the App makes a new one only for the broker's first workspace.
- **Daemon-side.** Leased values are kept in memory for the run only (a connection with hosts: in its proxy only),
  used to redact checkpoints, and never logged.
  Harness homes (`<state>/homes/<harness>`) are kept apart from the person's own config so settings do not leak in
  or out; Claude Code, and Codex where the computer's own Codex is signed in, run on the computer's own sign-in, so a
  computer that is already signed in is never asked again.
