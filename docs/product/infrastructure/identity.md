# Identity

Who is who: the owner's sign-in, each machine's mTLS identity, the coordinator's identity and relay tokens.

## Owner sign-in

Code: `broker/pkg/auth`.

- **Workspaces.** A person belongs to one workspace and a session's identity names it; the broker hands a
  signed-in request only to that workspace's server ([broker.md](broker.md#workspaces)). A workspace
  beside the first is made by the operator (`broker workspace add`), whose one-time link (stored hashed) claims it
  the same way, once (`-workspaces=false` turns that off). The GitHub App is shared: a workspace beside the first
  gets its tokens only for repositories its own GitHub connection can push to.
- **Claiming the workspace.** With no user, the broker writes a random `owner-setup-token` to its data folder and
  logs `<public-url>/#setup=<token>`. Only a request carrying it (constant-time compare) can create the owner, by any
  first factor. Anyone who can read the log or the data folder can claim the workspace, so keep both private.
  The token is deleted at the owner's first sign-in (and at any start that finds an owner); with `-bao` it is
  kept sealed by OpenBao as `owner-setup-token.sealed` ([run-a-broker.md](run-a-broker.md#openbao)).
  Welcome, opened from the link, leads with Continue with GitHub where the broker has it, then a passkey, which
  registers the owner's first passkey with the token (`register/begin` with `setupToken`) and needs no email code;
  email and Apple stay below. Without the token, or once the workspace has an owner, the registration is refused
  ("the setup token is wrong", "this workspace already has an owner"). Opened without the link, a broker with no
  owner says so and shows no sign-in field: there is nothing to sign in to until its owner claims it. On a broker
  with no mail the passkey, GitHub and Apple are the only ways to claim.
- **First factor:** email code (six digits, 10 minutes, sent only to the owner's address; the endpoint answers the
  same either way), GitHub OAuth, or Sign in with Apple (id_token checked against Apple's keys). Each is on only when
  configured (`BROKER_SMTP_URL`, `BROKER_GITHUB_CLIENT_*`, `BROKER_APPLE_*`). Email is on only with mail: SMTP, or
  `-mail-outbox` (`BROKER_MAIL_OUTBOX=1`), which writes the codes to `<data>/mail-outbox.jsonl` (0600) for whoever
  reads the data folder. Without either, `/v1/auth/state` says `providers.email: false`, the email endpoints answer
  404 before anything is read or written, and the apps show no email field: most brokers have no mail server, and a
  code the owner has to fetch from a file on the server is no easier than a passkey.
- **A lost passkey: the owner link.** On the server, `mise run owner-link` (`broker -cmd owner-link`) prints
  `<public-url>/#recover=<token>`, once the first workspace has an owner (before that it points at `setup-link`). The
  token is random, one use and 10 minutes; `<data>/owner-recovery` (0600) holds only its SHA-256 and expiry, and
  each run replaces it. Opened in the web app, Add a New Passkey registers a passkey for the existing owner
  (`register/begin` with `recoverToken`): the token is spent when the passkey is made, and the session is a full
  one. A wrong, used, replaced or expired token is refused, and no second person is ever made. The trust is the setup
  link's: whoever can run commands on the server controls the broker already. Recovery codes stay a way back too.
- **GitHub is a whole sign-in.** GitHub checks the password and the second factor of its own account, so the broker
  asks for nothing after it, also when the owner has a passkey. The account is found by its number, not its name. An
  account nobody linked is refused by name, and the next try has GitHub ask which account to use.
- **Linking an account.** The owner's GitHub or Apple account is linked in Settings, Accounts, and only right after a
  step-up: a stolen session could otherwise link the thief's own account and keep the way in. A sign-in an app starts
  runs in the person's own browser, which may be signed in here too; it links only when the app entered with its
  session's ticket. The operator can do both at once: `mise run configure --github-sign-in`
  ([run-a-broker.md](run-a-broker.md#the-stack)) makes the GitHub App that signs people in and links the account that
  made it to the first workspace's owner, if they have none.
- **Second factor: passkey** (WebAuthn, relying party = the public URL's host). Once the owner has a passkey, an
  email code or Apple only opens a *partial* session (10 minutes) that the passkey step completes. The first passkey comes with
  8 one-time recovery codes (stored hashed). An owner who claimed another way meets Add a Passkey as the first step
  of onboarding; on a device that cannot make one, Not on This Device gives the 8 recovery codes instead
  (`POST /v1/auth/recovery/new`: a full session, no passkey and no unused codes, so once), and the passkey stays an
  item to do. A first passkey added after that keeps those codes and makes no more. `/v1/auth/state` reports
  `passkeys` and `recoveryCodes` (unused) for the signed-in owner.
- **Sessions:** a random 32-byte token in the `app_session` cookie (HttpOnly, SameSite=Lax, Secure on HTTPS), stored
  as a SHA-256 hash. It ends 400 days after its last use, the longest a browser keeps a cookie: opening an app
  (`/v1/auth/state`) gives the session and its cookie the whole time again, at most once a day. So a device stays
  signed in until someone signs out there. `Require` admits only full (MFA-complete) sessions to `/v1/ws`. While the
  broker's database does not answer, nobody is told that they are signed out: the answer is a 503, and an app keeps what
  it has and tries again.
- **Sign-in audit:** each step of a known person signing in is a row in their workspace's `audit` table, with the
  person as actor: `auth.sign_in` (a full session starts; `method` passkey, email, github, apple or
  recovery, `ip`, `user_agent`), `auth.first_factor` (an email or Apple sign-in that still owes the
  passkey), `auth.refused` (a wrong passkey, email code or device key for a known person, with `reason`),
  `auth.passkey_added` (one more passkey made in a browser that is signed in, whose session goes on; `ip`,
  `user_agent`), `auth.step_up` (`method` passkey or device, `ip`) and `auth.sign_out` (`ip`). A try for nobody
  known writes nothing, since it has no workspace. The address is the connection's own; the first
  `X-Forwarded-For` hop is believed only from a proxy named in `-trusted-proxy`.
- **Step-up:** a passkey assertion with user verification in the last 2 minutes. Turning on a computer's real screen
  or letting agents use it needs one, and so does taking control of a real screen (see [desktops.md](desktops.md#the-real-screen-linux)), turning on a
  computer's remote desktop or taking control of it; turning them off never does.
  Approving a new computer needs one (it is then trusted with runs and their secrets), and so does turning on or
  opening an editor on a computer (a terminal there) and letting scripts run outside its sandbox; denying or removing a computer never does. Letting a project always use a
  machine needs one, on its ask and in settings; Allow Once, Don't Allow and taking a machine back never do
  ([approvals.md](../agents/approvals.md#a-project-asks-to-use-a-machine)). Until the owner registers a passkey,
  step-up is treated as satisfied: register one early.
- **Step-up with a device key (iPhone, iPad, Mac apps).** Apple checks an app's passkey association from the public
  internet, so on a broker only a private network reaches (a tailnet name) the app's passkeys never run natively, and
  a phone that signed in with a recovery code holds no passkey for the browser sheet either. So the app confirms
  with a key of its own first: P-256, made in the Secure Enclave, never out of it, and every signature takes Face ID,
  Touch ID or the device passcode. The session enrolls the public key once (`POST /v1/auth/device/enroll`, right
  after sign-in); the column is written only while empty, so a copied cookie cannot swap in its own key later.
  `device/begin` hands out a 32-byte challenge (two minutes, one per session, used up by any answer) and
  `device/finish` checks an ECDSA signature over `app-stepup-v1\n<relying party host>\n<challenge>`, then marks that
  session stepped up for two minutes, exactly like a passkey assertion. The app falls back to a passkey when the
  device cannot hold such a key or the session holds another. Limit: a session that never enrolled takes the first
  key offered, the same trust a signed-in session already has to add a passkey.
- **Native apps:** the same endpoints. Provider sign-in runs in a browser sheet whose callback hands the app a
  one-time redeem code on its URL scheme; where the app cannot use passkeys for the host, a one-time ticket carries
  the session into a broker passkey page. Passkeys and links rely on `/.well-known/apple-app-site-association`, served
  only for `BROKER_APPLE_APP_IDS`.
- HTTP responses carry `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `X-Frame-Options: DENY`.
  An artifact's page under `/c/` has headers of its own instead: a sandbox, no referrer, and only the app may frame
  it ([artifacts.md](../artifacts.md#the-content-host)).
  The HTTP listener speaks plain HTTP: put TLS in front of it (see [run-a-broker.md](run-a-broker.md)).

## Machine identity

Code: `broker/pkg/pairing`, `broker/pkg/fleet/pair.go`, `broker/internal/gateway/daemon.go`, `worker/daemon/{pair,state}.go`.

```mermaid
sequenceDiagram
  participant You as App
  participant B as Broker
  participant D as Daemon
  You->>B: setup_code.create {name, role}
  B-->>You: setup code with the CA fingerprint, install command (10 min, one use)
  D->>B: TLS to /v1/pair, accept only a chain holding the CA whose fingerprint came with the code
  D->>B: PairJoin {code, Ed25519 public key, facts}
  B-->>D: Challenge {nonce}
  D->>B: PairProve {signature over nonce}
  B->>You: Inbox "Does linux-02 show this code?" (15 min), setup_code.updated at each stage
  You->>B: approve
  B-->>D: PairResult {machine id, client cert (24 h), CA}
  Note over D,B: every later connect
  D->>B: TLS 1.3 to /v1/daemon with the client cert
  B-->>D: Challenge {nonce}
  D->>B: DaemonHello {signature, version, facts}
  B-->>D: HelloResult {machine, renewed cert}
```

- Each workspace has its own CA (`ca.pem`/`ca.key`, Ed25519, 10 years). With OpenBao (`-bao`,
  [run-a-broker.md](run-a-broker.md#openbao)) its key is in OpenBao's Transit engine and never on the broker's disk:
  the broker builds what the CA signs and OpenBao signs it, each signature a line in OpenBao's audit log. The daemon listener's server cert for that
  workspace and every one of its machines' client certs are signed by it, so a certificate from one workspace is
  nothing in another. A machine names its workspace's CA in the TLS server name and checks that the broker's
  certificate is a server's from that CA ([broker.md](broker.md#workspaces)).
- A setup code is 8 characters from an alphabet without look-alikes, stored hashed (SHA-256), one use, 10 minutes.
  The `#fingerprint` part pins the CA (first 16 base32 characters of SHA-256 over its certificate), so a daemon
  pairing over an untrusted network cannot be pointed at another server.
- The machine key is Ed25519, created on first run. On Windows it is kept in DPAPI (`machine.key.dpapi`, opened only
  by the same user); on macOS and Linux in `<state>/machine.key` (0600, directory 0700). The
  client certificate carries the same key, so the socket is mutual TLS **and** each connect proves the key again by
  signing a fresh nonce.
- Behind a tunnel or proxy that ends TLS, a machine runs that same mutual TLS inside a WebSocket on the public
  address (`via+` daemon URL, [run-a-broker.md](run-a-broker.md#machines-through-the-public-address)). The tunnel
  carries ciphertext between the machine and the broker: it holds no key of either, so it cannot read the socket,
  pose as a machine or pose as the broker to one. The pinned CA, not the public host's web certificate, is what a
  machine trusts.
- Certificates last 24 hours and renew on every hello. A machine whose cert lapsed less than 30 days ago can still
  reconnect (it must still prove the key) and get a new one.
- While it waits, `daemon pair` prints the machine's fingerprint ("Fingerprint K7QF 2MXD 9RTA": the first 60 bits of
  the SHA-256 of its public key in Crockford base32, `common.MachineFingerprint`), and the Inbox, Add a Machine and
  the machine's page show the same one (`Approval.fingerprint`, `Machine.fingerprint`, computed from
  `machines.public_key`) under "Does it show this code?". A leaked setup code used first gives a card whose
  fingerprint differs from the one your computer printed.
- You approve a new machine in the Inbox, in Add a Machine or on its page (`machine.decide approve`); all need step-up
  and answer `forbidden` with reason `passkey` without it, before anything is decided, so the card stays pending and
  the apps confirm and send once more. Only a machine that is waiting for you (`pending`) or already in can be
  approved: one whose pairing socket closed before your answer (the wait ran out or its command stopped) is `expired`,
  its card resolved, and approving it is refused until it proves its key again with a new code
  (`broker/pkg/fleet/pairstate.go`).
- The setup code carries the pairing's progress for the app that made it (`setup_codes.state`, `failure`,
  `machine_id`): each stage and refusal is recorded only forward, and the event that tells the apps names the code by
  an id, never by the code itself. What the daemon is told is unchanged.
- Revoking a machine (`machine.decide revoke`) closes its socket, moves its runs off, and makes `fleet.Pairing.CertMachine` answer
  it `410` on every later connect, which no other status of a computer gets (`403`). The daemon then ends its agents and
  the project side, writes `removed` into `machine.json` and never connects again, also when it was off while you removed
  it (`worker/daemon/removed.go`). `daemon paired` and `daemon run` say so and exit 1; under a service manager `run` stays
  and does nothing, so it is not started again and again. Its records, work folders and key stay on it. It pairs again
  only as a new computer ([onboarding.md](onboarding.md)).
- Each daemon also has a **box key**, X25519, `<state>/box.key` (0600), made on first start. At hello it sends the
  public key and its machine key's Ed25519 signature over `box-key-v1\n` followed by the key; the broker checks the
  signature and holds the key in memory with the machine certificate it just issued (`BoxKey {machine, cert, key,
  sig}`). It is what a backup's data key is sealed for in a restore ([hosts.md](hosts.md#a-project-on-its-computer)). Whoever seals
  for a `BoxKey` checks against the broker's CA that the certificate is in date, names that machine, and that its key
  signed the box key.
- The keys are made once. A daemon that finds a key file it cannot read, or a keystore that is locked, stops with
  the reason; it never makes a new key over one, since a new key is a new computer to the broker. On Windows an
  updated daemon moves the key files into DPAPI and reads them back; it deletes the files only once its version is
  marked healthy, so a rollback still finds them. A file and a keystore entry that differ are both refused
  (`worker/daemon/utils/keystore`).
- Not built yet: the macOS Keychain (it needs Developer ID-signed daemons that keep their item across a
  self-update), and nothing better than the file on Linux ([gaps.md](../../engineering/gaps.md#security)).

## Coordinator identity

The coordinator has no identity of its own. A project's coordinator runs on one of your paired machines
([hosts.md](hosts.md#the-coordinator-machine)), and its turns speak on that machine's daemon socket:
mutual TLS with the machine's certificate, then the signed nonce. The broker takes a turn's tool calls, live output
and end only from the machine it handed that turn to. It hands the host no model sign-in or key: the host runs on
what that computer is signed in with ([hosts.md](hosts.md#hosts-and-failover)). There is no coordinator
token and no `/v1/coordinator` socket: a
broker that still has an old `<data>/coordinator-token` deletes it on start.

Each wake's coordinator MCP endpoint is a localhost streamable-HTTP server with a token for that wake only.

## Relay tokens

An app reaches the computer that hosts a project through the broker's relay (`relay.call`). The broker is
the road, not the authority: the computer acts on a relayed call only by the token that comes with it
(`shared/common/relaytoken`).

```mermaid
sequenceDiagram
  participant A as App
  participant B as Broker (relay)
  participant M as Daemon (the project's computer)
  A->>B: relay.call {project, call}
  B->>B: signed in? project's computer connected?
  B->>M: relay_request {id, token, call bytes}
  M->>M: check token: CA signature, this computer, these bytes, this project, in time, not used before
  M->>B: relay.reply {id, result or error}
  B->>A: relay_result (nothing stored)
```

- **What a token says:** `id`, `user` (who asked), `machine` (the only computer that may answer), `project`, `sum`
  (SHA-256 of the call's protobuf bytes), `exp_ms` (two minutes from signing) and `stepped`, set when that person
  confirmed with their passkey or device key in the last two minutes: the computer holds no sessions, so this is how
  it knows before it always allows a machine. A refusal comes back with its reason (`RelayReply.error_reason`), so
  the app can confirm and send the call again. It is the claims as JSON and an
  Ed25519 signature, each in base64url, joined by a dot.
- **Who signs:** the broker CA key, over `relay-token-v1\n` followed by the claims, so a token can never be read as
  a certificate or the other way round. Every paired computer pinned that CA at pairing (`ca.pem`), so it checks
  the token with no call back to the broker.
- **What the computer refuses** (`worker/daemon/relay.go`): a signature that does not verify, a token for another
  computer, for other call bytes or another project, one past its time or lasting more than twice the two
  minutes, one that names no user, and a token it has already answered. It answers `forbidden` with the reason.
- **What the broker refuses:** a call from a socket that is not signed in, a project with no computer
  (`unavailable`, reason `no_host`), a computer that is offline (`away`) or does not answer within `-relay-timeout`
  (`timeout`), and an answer from any computer but the one it asked.
- **What is not built yet:** the call's content is not sealed, so the broker can read what it relays: `host_info`
  and every app request for a project on its computer (`relay.call`). Sealing end to end, and a signing key apart
  from the CA, come with the later steps
  ([gaps.md](../../engineering/gaps.md)).

### The tunnel to a computer with records

`host_frame` rides the daemon socket in both directions: mutual TLS with the certificate the computer got at
pairing, like every other daemon message. A frame carries no token of its own. The mirror the broker sends (your
computers' rows with their public keys, the workspace's settings, who is connected) holds no secret: no stored
credential, no sign-in, no key. The computer takes it only from the broker it is paired with, and writes only the
mirrored rows (`machines`, and the settings keys `workspace`, `agents`, `policy.saved`, `models:*`).

For a project, which is always on its computer, the tunnel carries more, and who is trusted for what is:

- **The computer trusts the broker for who a request is from.** An app's request arrives with a relay token
  (above) naming the user. A request from another of your computers arrives as `machine.request` with that
  computer's id, which the broker took from its client certificate.
  HTTP is the same: the broker checks the app's session or the computer's certificate before it passes a request on
  (`http.open`), and the computer takes the broker's word for which computer asked. Of the request's headers only
  the content type, the range and cache conditions and the checkpoint's description go on; cookies and tokens stay
  at the broker. The broker sees the body
  in passing, as it sees every relayed message, and keeps none of it.
- **No secret value goes to the computer that holds a project.** What its project side asks the broker for a run
  (a thread's secrets and connections, a GitHub token) is answered with a stand-in against a grant it signs, and the
  broker puts the value in only on the way to the computer that runs the agent ([secrets.md](secrets.md)).
- **A standby's copy crosses the same way.** The project's computer gives a snapshot of its rows and blobs, the
  broker passes each piece on and keeps none, and the standby seals the whole in one file with a key in its own
  state folder ([hosts.md](hosts.md#the-standbys-copy)). The standby is your computer and can open
  its copy; the seal keeps the copy unreadable to someone who gets the file without the key. The broker decides
  when a standby takes a project over and when a computer sets its rows aside: a broker that is taken over could
  make a standby run a project early or have a computer set one aside, but the rows set aside stay on that computer.
- **The sealed backup is the one conversation data the broker keeps, and it cannot read it**
  ([hosts.md](hosts.md#the-sealed-backup)). The app makes a recovery
  phrase and from it an X25519 key pair; only the public half reaches the broker. The project's computer seals
  each backup for that key before a byte leaves it (HPKE for a data key that is new for every backup, then
  AES-256-GCM in chunks), under an info that names the project, so one project's backup does not open as
  another's. The broker has the sealed bytes, their size, their time and the short name of the key; it has no
  private key, in its database, its data folder or its memory. Whoever copies the broker's disk gets nothing they
  can read, and so does whoever runs the broker. Lose the phrase and the backups cannot be opened by anyone.
  Turning backups off deletes them. Setting the key is in the audit log (`backup.key`). What is left open: the
  computer takes the key from the broker's word, so a broker that is taken over could name a key of its own and
  read the backups made after that (the same broker could ask for a standby's copy); the phrase screens will
  have the computer check the key against the app that made it ([gaps.md](../../engineering/gaps.md)).
- **A restore hands the data key from the app to one computer.** The app opens the backup's data key with the
  phrase and seals it for the box key of the computer that restores, under an info that names the project and
  that computer, so the sealed key is of no use for another computer or another project. The broker carries it
  and the sealed backup and opens neither. The computer keeps the backup only if every chunk opens and it is the
  project asked for. The app gets the box key from the broker with the computer's certificate and signature
  (`BoxKey`); an app that does not check them against the broker's CA would seal for whatever key a broker
  that is taken over names ([gaps.md](../../engineering/gaps.md)).
- **The backup phrase never leaves the app and is stored nowhere.** It is twelve words made from sixteen bytes
  of the device's secure random generator; the key pair is derived from them in the shared core
  (`apps/shared/client-core/src/backup.rs`), the same code in the browser and on Apple devices. The app shows the
  words once and keeps them in memory only while that sheet or the restore sheet is open: not in the keychain,
  not in browser storage, not in a log. A copy to the clipboard stays on the device (and expires after two
  minutes on iPhone; the web clears it when the sheet closes). The broker gets the public half and the sealed
  restore key, never a word.
- **The broker passes a computer's events to your other computers** (`machine.event`): the computer that holds a
  project starts turns and runs on them, as the broker itself does for the projects it holds. Every computer is
  yours; a computer you revoke is disconnected and cannot send frames.
- **What the project side asks the control side** (`control.call`) is the seam: the named secrets for
  a run it holds (the broker sends such leases to the computers that run the work today), model lists, a push to
  your phones. The broker stores no conversation of such a
  project. Its `inbox` and `projects` events pass through the broker's streams of those names and are kept in the
  broker's memory only, and the row the broker stores for the list of projects has no words of its last message.
- **What the control side asks the project side** (`side.call`) is the other way round: one thread or run row, a
  thread's state or the sign-in it waits for, a run to stop, how many runs a computer has. The broker reads back only
  what it asked for and keeps none of it; no message, tool call or file crosses in such a call.
