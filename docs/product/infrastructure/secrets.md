# Secrets

The vault, connections and leases: how agents use outside systems without holding the values.

## Secrets: the vault and leases

The connector shape of [the git-as-source-of-truth design](../../projects/git-source-of-truth/design.md) is built as the
**connection** (below). An agent's own process never holds a connection's value: its values are in a file of the
run that its commands source, and redacted from what they print (The run's file, below). A person approves each
connection once per thread, and a schedule names its own. Nothing swaps a value in on the way: the run holds the
real values, and a connection's hosts only tell the agent where it is used and let the run reach them without asking
(D20 in [the connectors project](../../projects/connectors/README.md)). Its values are in OpenBao's key-value store,
so a broker needs OpenBao.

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
  a database dump with the data folder holds none, and OpenBao's audit log can record every read. A save writes
  OpenBao before Postgres, so one OpenBao refuses makes nothing, and writes only over the version it read (KV v2's
  check-and-set): of two saves of one connection at once the second is refused with `conflict` ("\<name\> changed
  while you saved it"). Deleting a connection deletes its secret with every version, then its row, so a delete
  OpenBao refuses keeps the connection to delete again. Each part of a name is escaped in OpenBao's address, so a
  name holding `?`, `#` or `%` is a secret of its own. One mount with a prefix a workspace, not a mount each: the
  broker's token cannot mount an engine, and its policy reaches only `secret/data/workspaces/*`
  ([run-a-broker.md](run-a-broker.md#openbao)). A broker without OpenBao does not start. OpenBao changes where a
  value is, not who may use it: that is still the leases and grants below, and machines never talk to OpenBao.
  Only `lease` imports `vault` (depguard). The app API is write-only: `credential.list` returns names, scope, a
  connection's description and variables, and the last characters as a hint, never a value. A connection's scope
  names computers by name; renaming one rewrites it ([workers.md](workers.md#roles)).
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
  hint}`). A new connection's name is letters, digits, `.`, `_` and `-`, with `/` between parts, at most 100
  characters (`stripe/deploy-key`); one named before this rule keeps its name.
  A connection may name its **hosts** (`hosts`: up to 16 host names, or `*.` and a domain; no scheme, port or
  path), where its values are used. They are optional and guard nothing on their own: the run's brief names them,
  and a thread allowed the connection may reach them without a network question. A host that is not a host name is
  refused. There is no `plain` any more (contract v1.79, control migration `00004_no_stand_ins.sql`): every
  connection is what a plain one was.
- **Model sign-ins** are not here. Each agent runs on what its own computer is signed in with: the CLI's own
  sign-in made on that computer, or a provider key in that daemon's environment
  ([harnesses.md](harnesses.md#sign-ins-and-limits)). A run's lease (`LeaseGet {run}`) is only `Lease {env, expires_ms}`
  and never carries one. A stored secret whose name spells a model key variable (`openrouter/api-key` becomes
  `OPENROUTER_API_KEY`), or a connection value under one, is never given to an agent run; a script run still gets
  it. The daemon drops any model key variable from a lease before an agent sees it, and scripts do not inherit the
  daemon's model keys.
- **Task secrets.** A thread's `needs.secrets` names connections (the coordinator's `start_thread`;
  its `connections` tool lists them without values). The broker leases each one whose computers allow this run as
  every one of its values, each under its own variable, and names its hosts in `Lease.connectors` (name and hosts,
  never a value) for the brief; each is recorded as one lease, extended when the run leases again. When OpenBao
  cannot read one the thread is allowed, the whole lease is refused with `unavailable`, naming it ("the connection
  \<name\> could not be read from OpenBao"): a run starting then fails with that line in its thread rather than
  start without the values, and a run allowed it while it works goes on and is told its variables are not in its
  file.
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
- **Hosts.** The brief lists each leased connection's hosts ("Where your connections are used"), and the thread's
  egress allowlist adds the hosts of every connection it names and may have (`side.inboxHost.ThreadEgress`), so the
  run reaches them without a question in the Inbox. The run's egress proxy only tunnels: it holds no value, ends no
  TLS, and the run trusts no CA of its own.
- **The run's file.** A connection's values reach an agent's run in a file, not its environment: the daemon
  writes them as `KEY='value'` lines to `<tmp>/av-<run>.env` (mode `0400`: the run's user may read it, nobody may
  write it), sets `CONNECTORS_FILE` to its path, and the brief names the file and its variables and says to source
  it in the command that needs them (`set -a; . "$CONNECTORS_FILE"; set +a`) and never to print it. A lease is for
  an hour. The daemon leases again when half of it is over, for as long as the run lasts, and writes the file anew.
  It deletes the file when a lease runs out all the same, because the broker gave no other, and when the run ends
  (revoking a connection cancels the runs that leased it); a command that sources it then gets nothing, and one
  already running keeps what it read. A script schedule keeps its values in its environment: the script is the
  command (`worker/daemon/doors`, `worker/daemon/workplace/connections.go`, `worker/daemon/runenv`).
- **Redaction.** While a run has a file, the daemon's PreToolUse hook rewrites each Bash command Claude Code runs so
  its output, stderr too, passes through `daemon redact --file <file>` before the model reads it, keeping the
  command's exit status: each value of 4 characters or more shows as `[redacted NAME]`, and as `[redacted NAME as JSON]`
  where a program wrote it into JSON. The daemon redacts every
  event it keeps for the transcript the same way, on every harness, the steps on a desktop included, and goes on
  redacting a value after a newer lease has replaced it. Best effort: a value encoded in another way or split passes. A wrapped
  command runs in a subshell, so a `cd` in it does not carry to the next command, and its stderr comes merged into its
  output. Other harnesses get no command rewrite, only the transcript's redaction.
- **SSH keys.** A value that is an SSH private key (OpenSSH or PEM, without a passphrase), reaches the run
  through an SSH agent of its own, never as a variable: the daemon
  serves it on `<tmp>/ak-<run>.sock` (mode `0600`, gone when the run ends), sets `SSH_AUTH_SOCK`, and the brief names
  the keys by their variables. The agent lists the keys and signs with them; it hands none out and takes none in, so
  `ssh` and `git` work as they are and no command reads the key (`worker/daemon/runenv`). A key with a passphrase
  stays a value in the file.
- **Where a connection is allowed** (contract v1.80, connectors P8). The approval is the project's, and the broker
  may not hold the project, so the project side tells the broker over the seam (`Credentials.Allow`, `Release`):
  when a person allows a connection in a thread, at each lease of a thread allowed one (so a reopened thread shows
  again), when a thread resolves, and when a person saves or deletes a schedule naming connections. The broker keeps
  them in `connection_uses` and lists them as `CredentialInfo.allowed`; a thread is `running` while a live lease of
  it belongs to a run its computer says is going on. Revoke in a thread (`credential.disallow`) has the thread's
  computer mark its approval `revoked` and stop its run (`connection.disallow` side call), so the thread asks again;
  with no thread it does that to every thread and leaves the schedules. Deleting a connection also has each project's
  computer drop it from its schedules (`schedule.drop_connection`). The seam does not check that the computer
  reporting a use holds that project: what it reports is shown, never leased on.
- **Lease records.** Every lease is recorded (`leases` table, with its run's thread) and audited, and no screen
  shows it: the apps show where a connection is allowed (above). A lease keeps the title of its run's thread, which
  the project side sends with the question. The expiry on a lease is a record: a value already in a process's
  environment stays there until the process ends. Revoking or deleting a connection ends every run holding it.
- **Git.** The broker holds a GitHub App key (`BROKER_GITHUB_APP_KEY_FILE`, or `BROKER_GITHUB_APP_KEY_B64` for an App made in the app). The daemon sets itself as git's only
  credential helper (`GIT_CONFIG_*`, user helpers cleared, `GIT_TERMINAL_PROMPT=0`); on each request the broker mints a
  one-hour installation token that only reads (`contents: read`), for the run's task repositories and those the person lets its project read
  (`Project.readable_repositories`) only. A token that
  writes never leaves the broker: a push passes its gate ([The push gate](#the-push-gate)). Pull
  requests are opened by the broker (`open_pull_request` agent tool), so agents never get a `GH_TOKEN`.
  Checks are read with a second token that can only read checks and commit statuses. Merging (`pr.merge`) is a request
  of a signed-in app; no agent tool reaches it, and the head the person
  looked at is pinned in the merge. The coordinator's `merge_pull_request` merges only a pull request of its project
  whose base is the project's integration branch, never the default branch; others are refused and audited. A pull request's files pass through the broker and are not stored; a thread's own
  changes are stored only in its checkpoints, redacted like them. The computer that runs a project's coordinator
  also gets a token that reads the project's one repository, to keep its clone (`GitCredentialGet` with `project`);
  the project's side answers no other computer, and git gets it as an `http.extraheader` in its environment, never in
  the clone's config or on its command line. The broker changes a project's repository through the App (a commit, a
  branch, a pull request, a merge) only for the computer that holds the project, and a repository belongs to one
  project across every workspace (`homes.Writes`, `repositoryTaken`). Making a project checks that the App reaches its repository and may push
  there, and the App makes a new one only for the broker's first workspace.
- **Daemon-side.** Leased values are kept in memory for the run only, used to redact checkpoints, and never logged.
  Harness homes (`<state>/homes/<harness>`) are kept apart from the person's own config so settings do not leak in
  or out; Claude Code, and Codex where the computer's own Codex is signed in, run on the computer's own sign-in, so a
  computer that is already signed in is never asked again.

## The push gate

Code: `broker/pkg/pushgate`, `worker/daemon/pushgate`, `project/forge/permit.go`.

No computer holds a key of the App's that writes, so a push reaches GitHub only through the broker. A run's git
pushes to `push.gate.invalid` (`url.<gate>.pushInsteadOf` for `https://` and `http://`), which its egress proxy hands
to the daemon; an editor session's git reaches it through a proxy of the session's own. The daemon answers git's
first request with a sign-in challenge, so git asks its credential helper, and the daemon asks the broker as it does
for a token. The computer that holds the project answers with a permit: for a run, its thread's own branch
`thread/<id>` of one of its task's repositories; for an editor session, the branches of the threads it opened. It
asks the broker for the permit (`github.push_permit`), and the broker gives one only to the computer it is for, and
only when the asking computer holds the project. A permit is good for 5 minutes and lives in the broker's memory.

```mermaid
sequenceDiagram
  participant G as git on a computer
  participant D as Its daemon
  participant H as The project's computer
  participant B as Broker gate
  participant GH as GitHub
  G->>D: push to push.gate.invalid/github.com/owner/name.git
  D-->>G: 401, sign in
  G->>D: credential helper, a password for this push
  D->>H: GitCredentialGet, through the broker
  H->>B: github.push_permit for that computer, owner/name and the thread's branch
  B-->>H: a permit for that computer
  H-->>G: the permit as the password, through the broker and D
  G->>D: the push, with the permit
  D->>B: /v1/push/owner/name over mutual TLS, Bearer permit
  B->>B: every ref the push updates is in the permit
  B->>GH: git-receive-pack with the App's write token
  GH-->>G: the push's report, through B and D
```

The daemon passes on only a push (`info/refs?service=git-receive-pack` and `git-receive-pack`): a fetch goes to the
git host itself. The broker refuses a permit for another computer or repository, or one that has ended, at once. It
reads the push's commands before anything reaches GitHub and refuses the whole push when one ref is not in the
permit: git reports each ref as `pushes go only to thread/<id>`. A delete of the thread's own branch is a ref it may
update, so it passes. The project's computer audits each permit it asks for and each it refuses
(`git.push_permit`, `git.push_refused`), and the gate each push it passes or refuses (`git.push`,
`git.push_refused`). When a repository gets no sign-in, git's output says to try again if it is the
project's own, and that a project reaches no other. Policy still asks before a push to the default branch: a remote over SSH, or a credential of
the person's own on the computer, is not the App's and does not pass the gate.
