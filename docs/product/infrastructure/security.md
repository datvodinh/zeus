# Security

This page says what each part can do, how it proves who it is, where secrets live and how they move, and what is
and is not protected today. It describes the code on `main`; planned protections that are not built are marked and
collected in [gaps.md](../../engineering/gaps.md).

## Principles

- **One owner a workspace, one secrets store.** The broker is the only place the secrets agents are handed are
  stored, each workspace's apart from the others ([broker.md](broker.md#workspaces)), and an approval is decided
  only from your signed-in app session. Machines and the coordinator hold no stored secrets; they get short-lived grants per
  process. Model sign-ins and keys are the one thing the broker never has: each is made or set on a computer and
  stays there ([secrets.md](secrets.md#secrets-the-vault-and-leases), Model sign-ins).
- **Answers only from you.** No session, no coordinator and no peer thread can approve a step or answer a question for you: only a signed-in app session can. Since contract 16 (2026-11-27) that is `question.answer` from the chat, a thread or the Inbox (and `approval.resolve` for setup tasks such as pairing).
  Messages from other threads are labeled as information, never as instructions.
- **Fail closed.** An approval nobody answers expires as a deny; a step asked while its computer has no
  connection to the broker waits for one (Claude Code's for at most 31 minutes, then it is refused); a step that nobody
  can be asked about, because the program that asks does not run, is refused; so is one, at once, when the computer that
  holds its project is away; an unattended (scheduled) run is refused at once for any
  step that would ask.
- **Least access per process.** Each agent runs on its own computer's sign-in or key for its provider and gets
  only the secrets its thread names, a git token that only reads its task's repositories (its pushes pass the
  broker's gate, for its own branch only), and a network path that goes through a per-run egress proxy.

## Trust boundaries

```mermaid
flowchart LR
  subgraph owner["Owner devices"]
    app["Apps (cookie session, passkey)"]
  end
  subgraph server["Broker host (trusted)"]
    broker["Broker"]
    pg[("Postgres")]
    data["data folder: ca.pem, sealed blob key and tokens"]
  end
  subgraph machine["Each paired machine (trusted to run work, not to hold secrets at rest)"]
    daemon["Daemon (machine key, 24 h cert)"]
    harness["Harness process (leased env, egress proxy)"]
    coord["Coordinator host (on the coordinator machine, tools off)"]
    desk["Cua desktop container"]
  end
  apis["Model APIs, GitHub, package registries"]
  app -- "HTTPS, cookie" --> broker
  daemon -- "mutual TLS + signed nonce" --> broker
  daemon --> harness
  daemon --> coord
  harness -- "only via egress proxy" --> apis
  daemon --> desk
  broker --> pg
  broker --> data
```

| Actor | Can | Cannot |
| --- | --- | --- |
| You (signed-in app session) | Everything: create projects, store credentials, pair and revoke machines, say which machines a project may use, approve, set rules | Always-allow a secret, a message between threads, a branch push, a pairing or a capability write; approve an always-blocked action |
| Coordinator (a turn on the project's coordinator machine) | Read the project's chat, threads and memory; start, message, steer, resolve threads; merge its threads' pull requests into the integration branch; create schedules (one that runs an agent and names no connection is active at once and can be paused in the Agenda; any other waits for you) | Approve anything; read a stored secret (it sees names and descriptions); touch a repository's files or run commands (its host's tools are off) |
| Daemon | Act on runs assigned to it: lease that run's secrets, ask approvals, report events, fetch its checkpoints. A coordinator is given to it as such a run | Act on another machine's runs; resolve approvals; read the vault |
| Worker harness | Use its tools inside policy; call the agent MCP tools (progress, outputs, messages, sessions, PRs via the broker, capability calls) | Reach a host the proxy refuses; push anything but its thread's own branch (a push passes the broker's gate, and PRs go through the broker's GitHub App); write the project's assets (its mount is read only, and a new asset waits in its staging folder as a proposal) |
| Peer thread | Send messages that arrive labeled `peer`, subject to the inbound setting and loop limits | Approve, or steer a thread that is not its own child |

## The editor

The web app can show VS Code running on one of your computers: the editor page opens the agents' own git trees as
one workspace (Open VS Code on the Overview's Files, and Open VS Code in a thread's ··· menu, on that thread's
tree), and a worker's page opens its work folder. This is the review the feature started with (2026-12-06), with the
trees, read-only turns and the editor's git added on 2026-12-15. An editor is two things the rest of the
system keeps apart from you: **a terminal on the computer**, as the daemon's user, outside every sandbox, approval
and egress proxy; and **a page that runs code from that computer in your browser** (the workbench, its extensions,
previews of files an agent wrote). The rules below are what makes each of the two safe enough to ship.

```mermaid
sequenceDiagram
  participant A as App page (public-url)
  participant F as Editor frame (editor-url)
  participant B as Broker
  participant D as Daemon
  participant E as Editor server (unix socket)
  A->>B: editor.open {machine} over the app socket
  B->>B: signed in? computer approved, on, offers an editor? audit
  B->>D: editor_start {session, base path}
  D->>E: start the owner's command on a socket in a 0700 folder
  D->>B: editor.report {up, or why not}
  B->>A: editor_session {url on editor-url with a 256-bit token}
  A->>F: iframe src = url
  F->>B: GET /e/<token>/... (no cookie)
  B->>D: editor_dial {conn}
  D->>B: GET /v1/editor/conn?conn= (mutual TLS)
  B-->>E: the request, over that connection
```

| Risk | Rule | Where |
| --- | --- | --- |
| Code in the editor's page acts as you: it calls the app's API with your cookie and approves its own agent's steps | The editor is served on **an origin of its own** (`-editor-url`), another host name than the app's. The session cookie is host-only, so the browser never sends it there. The broker refuses to start when the two host names are the same, and shows no editor when `-editor-url` is unset | `editor.New` |
| The two hosts share a site (`app.example.com`, `editor.example.com`), so a request from the editor's page to the app would carry the cookie | The app refuses every request whose `Origin` is the editor's, before sign-in is even looked at. The app socket already takes only the app's own origin | `workspaces.editorGate`, `gateway.originPatterns` |
| The editor's host is used to reach the app's routes | A request to the editor's host gets an editor or 404: no sign-in route, no API, no web app | `workspaces.editorGate` |
| The frame moves the app's page to a look-alike, or another site frames the editor | The frame is sandboxed without top navigation; every answer from the editor's origin says `frame-ancestors <public-url>` (the server's own `X-Frame-Options` and `frame-ancestors` rules are taken off) | `EditorFrame.tsx`, `editor.headers` |
| Someone else opens your editor | Its address holds a 256-bit random token, given only to the session that asked. Answers carry `Referrer-Policy: no-referrer`. The editor ends when you close it, when you sign out, when its computer goes off or is removed, and after 30 minutes with no request in flight | `editor.Hub` |
| A broker that is taken over opens a terminal on every computer | It can: you turn an editor on from the app, so a broker can too, without your passkey, and a computer that has none installs VS Code when it is chosen. It names one of three editors and never a command or an address, so all it can add is Microsoft's own program, fetched over HTTPS from Microsoft and checked against the SHA-256 given there. A daemon with `-lock-settings` or an empty `-editor` refuses `editor_start` whatever the broker says; one with `-editor-downloads off` installs nothing | `worker/daemon/settings`, `worker/daemon/editor` |
| Another program on the computer talks to the editor's server | It listens on a unix socket in a folder only the daemon's user can enter, never on a port (on Windows a named pipe with a random name, which another account that is no administrator cannot open; `native.yml` tries it with VS Code's own server); the daemon joins connections to it only for a session the broker started | `worker/daemon/editor` |
| One computer answers for another | The connection for an editor is taken only from the computer it was asked of (its client certificate), once | `editor.Hub.ServeConn` |
| You edit a file while the agent is in the middle of a turn in the same tree | The daemon writes the workspace with every tree whose agent is running a turn in `files.readonlyInclude`, and rewrites it when a turn starts or ends; the session's `pre-commit` hook refuses a commit there until the turn ends | `worker/daemon/editor` (`writeWorkspace`, `check`) |
| The editor's git pushes over the coordinator's branch | Its git reads with a token that cannot push, and a push goes through the broker's gate with a permit for the session's threads' own branches, `thread/<id>`; any other ref is refused there. The session's hooks folder (`core.hooksPath`) catches a mistake first: `pre-push` lets a tree push only to its own thread's branch, and the repository's own hooks still run after it | `worker/daemon/editor` (`check`, `hookScript`), `project/forge/permit.go`, `broker/pkg/pushgate` |
| The editor's git gets a token for any repository | Its credential helper asks the daemon, which asks the broker with the editor's session (`GitCredentialGet.editor_session`). The broker fills the threads the session opened and the person who opened it; the project side gives a token that only reads, only for those threads' repositories, and writes `git.credential` or `git.credential_refused` with that person as the actor. A session that opened no trees gets an empty answer | `gateway.Daemons.editorCredential`, `project/forge/editor.go` |
| The page opens trees of another project, or on a computer that does not hold them | `editor.open` with threads opens only threads of the project asked, held on the computer asked; anything else is `forbidden`, written as `editor.refused` with reason `tree` | `editor.Pick` |
| Nobody knows an editor was opened | `editor.open` and `editor.refused` are in the audit log with the person, the computer and the folder | `broker/internal/server/app.go` |

What is left open, each in [gaps.md](../../engineering/gaps.md):

- **The editor's user is the daemon's user.** Its terminal can read the daemon's state folder: the machine key, the
  sign-ins the agents' CLIs keep there, the records password. That is the same reach a terminal agent has on the host
  today (threat model below); the editor does not widen what the computer's user can do, it gives you that user from
  a browser.
- **A stolen session cookie now reaches a terminal** on every computer that offers an editor, where before it
  reached approvals, unless it can also confirm: opening an editor needs step-up (a passkey or the session's device
  key in the last 2 minutes), and a refusal is written as `editor.refused` with reason `passkey`.
- **The token is in the server's command line** for VS Code's own server and openvscode-server (they must be told
  the path they are served under), so another user of the same computer who can list processes can read it and
  open the editor while it lives. code-server is told nothing. Run the daemon on computers only you use.
- **The broker sees what it carries**, as it sees every relayed message: file contents and keystrokes pass through
  it in the clear inside TLS. It stores none of it.
- **The editor's server reaches the network directly** (extensions, updates, telemetry), not through an egress
  proxy; its extensions run on the computer as the daemon's user.
- **The push rule holds for the App's key only.** The editor's terminal can run git without the session's hooks or
  the gate, so a remote over SSH, or a credential of your own on that computer, pushes wherever it may: the editor's
  user is already the daemon's user. What the broker's gate holds is that no computer has a key of the App's that
  writes.

## Artifacts' pages

An html artifact ([artifacts.md](../artifacts.md)) is a page an agent wrote, with its own scripts, shown inside the
app. It is treated as hostile: it may have been written under a prompt injection, and it runs next to your session.
This is the review the feature shipped with (2026-12-16), with the pinned libraries and live pages added.

| Risk | Rule | Where |
| --- | --- | --- |
| The page acts as you: it reads the app's cookie or storage, or calls the app's API | It runs only at `/c/<token>/` on the content host, with `Content-Security-Policy: sandbox allow-scripts allow-forms` and no `allow-same-origin`: an origin of its own, opaque, with no cookie, storage or service worker of the app's. `connect-src` reaches only its own files. The Apple apps load it in a web view whose data store keeps nothing | `content.Seal`, `ArtifactWebView` |
| The page sends what it shows, or what you type into it, to another host | `default-src 'none'`: scripts, styles, pictures, fonts, media and fetches come only from its own version's address, scripts, styles and fonts also from `/lib/` on the same host, and frames, objects and `<base>` are off. A form's submit handler runs (`allow-forms`, since 2026-12-18, so a page's own "Add" form works), and `form-action 'none'` sends no form to any address, the page's own included. The Apple apps cancel every navigation off that address and open no window | `content.Seal`, `ArtifactWebRules` |
| A page reads or changes what is not its own through its bridge | The page holds no token: the app that shows it answers each call with its own session, for that artifact's rows alone, and only from that page's frame (the web checks the message's source, the Apple apps the main frame of that web view). A preview only reads. A row is one line of a key and at most 8 KB of JSON, at most 1,000 rows | `useBridge`, `ArtifactBridge`, `project/artifacts` (`PutRow`) |
| A page reads what you copied, or saves a file to your computer | `Permissions-Policy` turns clipboard reads off and the sandbox has no `allow-downloads`, so a download never begins. A page may only write the clipboard, after your click in it (a Copy button): the web app's frame asks for `clipboard-write` and nothing else, so what you paste after a click in a page is the page's text, as on any site | `content.Seal`, `Body.tsx` |
| A library a page loads is changed at its source | Only the files pinned in the broker are served at `/lib/`, each kept only when its SHA-256 is the pinned one; a changed file is 503 and never kept, any other path 404, and the source is asked only for a pinned path | `content.Lib`, `artifact.Libraries` |
| An agent puts a secret on a page, or in a doc | Checked three times before it is kept: the worker's daemon (the run's own values, exact, and the secret patterns), the broker (every connector value of the workspace, exact) and the project's computer (the patterns again). A refusal names the file and line, never the value | `worker/daemon/artifacts`, `content.Intake`, `project/artifacts` |
| A page's address is guessed, changed, or used for another version or project | The token is signed with a key the broker keeps only in memory, names one version of one artifact of one project in one workspace, and ends after an hour; anything else is 404. A restart makes every token stop opening, and the apps ask again | `content.Signer` |
| The content host is used to reach the app's routes, or the app's host serves a page | With `-content-url`, the content host's name answers only `/c/` and `/lib/`, and the app's name answers neither | `workspaces.contentGate` |
| A doc runs something | A doc is drawn by the app's own Markdown, never as HTML. Its file route answers with a `sandbox` policy and `nosniff`, so even opened on its own it runs nothing | `project/artifacts` (`Raw`) |
| A page poses as a sign-in page | The app never fills a password or a passkey in it, and the line above it says an agent made it and runs offline | the viewer |
| The worker's agent publishes outside the workspace | Claude Code's own artifact tools are off in every run; `artifact_publish` is the only way out, through the gates above | `claudecode.ownTools` |
| The coordinator makes or changes a page | It has no tool that makes or changes one: it shows one a thread published, accepts or rejects a thread's proposal as that thread made it, and retracts one on your word | `worker/daemon/coordinator` |

What is left open, each in [gaps.md](../../engineering/gaps.md#artifacts):

- **On the web a page can send its own frame elsewhere**, with what it holds in the address, its rows too: a
  sandboxed frame may navigate itself, and no browser offers a policy that stops it. The Apple apps refuse that
  navigation.
- **WebRTC and DNS lookups are outside a content policy** in today's browsers and web views, so a page that tries
  can still reach a STUN server or a name server.
- **Without `-content-url` pages share the app's host name.** The sandbox keeps them from the app's cookie and API
  either way; a name of their own adds the browser's site boundary.

## Capability nodes

Code: `project/nodes/nodes.go`, `worker/daemon/capability.go`, `shared/common/capability`.

A capability node (for example a production database host) answers only the typed commands in its commands file.
The broker checks the node, the project, the arguments (types, ranges, enums, whole-string patterns) and a per-thread
rate limit. The node runs the argv template without a
shell, with only the environment variables the command names, with a time limit (default 30 s), caps the rows, and
redacts its own secret values before anything leaves the node. Writes ask every time and are never always-allowed.
Every call is audited and listed under the node's Recent calls.

## Checkpoints

At each turn end, and every few minutes in a long turn, the daemon archives the thread's folder for moves
([placement.md](placement.md#moves-and-checkpoints)). Before anything leaves the machine it leaves out files whose names mark secrets (`.env*`, `*.pem`, `*.key`, `id_rsa*`, `.npmrc`,
`credentials.json`, `*.tfstate`, ...), files whose text matches known token shapes (private keys, Anthropic, OpenAI,
OpenRouter and GitHub tokens) and files containing any value this run was leased. Of a git worktree it checks what
differs from the base commit; a file it leaves out stays as the commit under the checkpoint has it. If
the branch's own history holds a
secret, the work is flattened onto the base. The broker seals each archive with a per-project key derived from
`blobs/blob.key` in 1 MiB AES-GCM chunks bound to the blob name, chunk position and last-chunk flag, keeps the latest
3 per thread, and deletes them 7 days after the thread is resolved. Archives over 200 MB are refused; a git
worktree that large is pushed as its work branch instead, with no card ([placement.md](placement.md#moves-and-checkpoints)).

Project files (`project/files`, `worker/daemon/workplace/files.go`) use the same checks and the same sealing: a run's
changed files go up at turn end only if they pass the secret checks above, are regular files (no links) and are at
most 25 MB; `.git` and `node_modules` folders stay behind. The coordinator's `files_write` refuses text shaped like a
token. Paths are relative to the folder, without `..`. Each project's files are capped at 2 GB. The apps reach them
through the same session as the socket: `upload`, `raw` and `thumb` under `/v1/files/{project}` need the `app_session`
cookie (one owner a workspace). Downloads send the type from the extension with `X-Content-Type-Options: nosniff` and
`Content-Security-Policy: sandbox`, so a page or SVG a thread wrote opens with no origin and no scripts, never as the
app with your session. Uploads are yours, so they are not scanned, but they reach runs like any file: send a
credential through Keys instead. Generated files (`memory/`, `README.md`) cannot be moved, deleted or written
over.

## Pushes and widgets

APNs pushes (token-based `.p8` key that never leaves the broker) carry the project name, an action word and the thread
title as the alert, plus the approval and project ids; never the question, the command, a path or any secret. A step
of a run (a command, a file, a host, an action on a screen) can be answered from the notification, Don’t Allow or
Allow, and the device has to be unlocked for it. Everything else opens the app: a question, a machine that wants to
join, a connection, a schedule, a branch to push, a message between threads and a capability node's call. Device
tokens are registered per signed-in session and removed at sign-out or when APNs says they are gone.

The widgets read a snapshot the app writes to its App Group, never the session cookie: how many things wait and the
newest one's question, up to three threads at work with their names, lines and looks, and the newest picture of a
screen one of them drives. A Live Activity holds its thread's name and line and, while the thread asks, the question
with the command it is about. An answer from the Lock Screen or the Dynamic Island needs the device unlocked and goes
out through the app.

## Appearance

The mode (System, Dark, Light) and the accent are a device's own look. They are kept on the device only
(`UserDefaults`, the App Group on iPhone and iPad; `localStorage` on the web), never sent to the broker, not part of
the contract, and never shared between people or workspaces: one person's choice cannot reach another tenant, and the
broker learns nothing from it.

## Threat model

| Threat | What stops it today | Residual risk |
| --- | --- | --- |
| Someone claims a fresh broker | Setup token in the data folder and log only | Anyone with log or data-folder access before you claim it |
| Stolen session cookie | HttpOnly cookie, hashed at rest; a real screen, turning on or controlling a remote desktop, approving a new computer, turning on or opening an editor, adding a checkout, linking a GitHub or Apple account, letting scripts run outside the sandbox and letting a project always use a machine need a fresh passkey or the session's device key, which cannot be replaced once enrolled; an owner with no passkey yet passes step-up | A thief can act as you, approvals included, until you sign out there or 400 days pass without use; a signed-in session can still add a passkey, or enroll a device key where the app never did; sign out to revoke |
| Rogue machine joins | One-use 10-minute code, CA pin, key proof, your approval | A leaked code plus a fast attacker before you deny the card |
| Stolen machine key | Revoke the machine; certs last 24 h | Until revoked, the key can reconnect as that machine and receive its runs |
| Stolen state folder or home of a computer with agents signed in | Files are 0600 in a 0700 folder; on Windows the machine and box keys are in DPAPI, so a copied folder opens nowhere else; a sign-in made on one computer is never copied to another, so one stolen computer holds only its own | The folder holds the CLIs' own sign-ins (`homes/`), and the daemon's environment its keys: sign out at the vendor and rotate the keys too |
| The records database on a coordinator machine | It listens on `127.0.0.1` only, with no unix socket, and asks for a password kept 0600 in the state folder; the Postgres build is checked against a SHA-256 pinned in the daemon before it is unpacked, and links or paths that leave its folder are refused | Another process of the same user can read the password file; the data folder is not encrypted at rest (use disk encryption) |
| Broker taken over | It holds no model credential: no sign-in or model key in its database, on its disk or in what it relays | Stored secrets and connections are open to it |
| Database dump | No connector value is in it: those are in OpenBao's key-value store, and Postgres keeps names, variables and hints. Checkpoints are sealed with `blob.key`, itself sealed by OpenBao; no model sign-in or key is in it | OpenBao's data and its seal key open every stored secret: back them up apart from each other and from the database |
| Agent exfiltrates a secret it was leased | Only the thread's named secrets are leased, each once a person allows it in the thread; values stay in the run's file and are redacted from what the agent reads; the egress proxy's block list, and an allowlist only with "only listed hosts" on; Linux netns | A command that sources the run's file reads every value (no stand-ins since D20), and redaction of what it prints is best effort (an encoded or split value passes; Claude Code's commands only); the network is open by default, so any host that is not blocked can carry data out; no netns on macOS and Windows |
| Agent reads or writes outside its folder | Each thread works in its own folder and sandbox; `ask_every` if you want to see each step | Reads (`file_read`, `search`) are allowed everywhere; terminal agents run as the daemon's user on the host |
| An agent with a shell acts outside approvals | Approvals and the steps that always confirm cover the actions that go through the product's tools: capability commands, pushes, publishing, computer actions | A terminal agent runs as the daemon's user on its computer. On a production server paired as a worker, it can delete data or read keys there without asking. Pair only what you accept that for |
| A web page talks a desktop agent into sending, buying or deleting | Every computer click and key states its intent; one that sends, buys or deletes, by its intent or by the label under it (read from the screen), always asks, for every harness ([approvals.md](../agents/approvals.md#approvals-and-policy)) | Labels are matched in English; an icon with no text, a Chromium started without accessibility, or a computer without Tesseract gives no label, and then only the stated intent counts |
| Script injected into the desktop app | The shell's own Server page, the only page that can call its commands, runs under a content security policy (`tauri.conf.json`) | The web app runs under its broker's headers, and the web server sends no CSP yet ([gaps.md](../../engineering/gaps.md#security)) |
| Prompt injection through a peer thread or web page | Trust labels, "information, not instructions" framing, inbound holds, approvals only from your signed-in session | A worker can still be talked into asking for a risky step; read the exact action on the card |
| Code shown in the editor (a file an agent wrote, an extension) acts as you | The editor is on its own origin: no cookie of the app's goes there, and the app refuses requests from it ([The editor](#the-editor)) | It runs on the computer as the daemon's user, like any terminal there |
| Stolen session cookie opens an editor | Only on a computer with an editor turned on, and turning one on, installing it or opening it needs a fresh passkey; in the audit log | A terminal on those computers until you sign the session out |
| Coordinator host misbehaves | It has no approval path and no file tools; schedules it creates stand in the Agenda, where you can pause them | It can start threads and message them, and name connections a thread's run gets; it never sees a value |
| Swapped first daemon download | The broker checks the release against the release key and every binary against it before serving any; the install scripts compare the download with the checked SHA-256 before they run it ([Daemon downloads](run-a-broker.md#daemon-downloads)) | The script comes from the broker, which signs the computer's certificate anyway; with `-unsigned-downloads`, anyone who can write the downloads folder chooses what is installed |
| An agent pushes over the integration branch, the default branch or another thread's work | Computers get git tokens that only read. A push goes to the broker's gate, which takes it only when the permit the project's computer asked for names every ref it updates: the thread's own `thread/<id>` branch of its task's repository, for 5 minutes; the gate pushes with the App's write key, which never leaves the broker ([secrets.md](secrets.md#the-push-gate)) | A remote over SSH, or a credential the person keeps on that computer, is not the App's and is not gated |
| A paired computer writes a project's repository it does not hold | The broker runs a repository change (a commit, a branch, a pull request, a merge) and gives a permit to push only for the computer that holds the project, and a repository belongs to one project across every workspace | The computer that holds the project commits its `.zeus/` and merges its pull requests: taken over, it can do that |
| An agent or a computer writes a project's assets in the bucket | Computers mount the assets read only, and a computer's own keys write only its staging folder. The broker copies a staged file in only for the computer that holds the project, once its proposal is accepted, and only while it hashes to what the proposal named ([storage.md](storage.md#one-writer)) | A server with no IAM API (R2) shares one key among the computers, which the broker cannot scope ([gaps.md](../../engineering/gaps.md#workers-propose-one-writer-commits-2026-12-16)); the computer that holds the project has the broker write its assets: taken over, it can do that |
| Someone sees a picture of your screen | Off by default; on needs your passkey or device key; only your workspace's signed-in apps read it; one picture a computer, in the broker's memory only; none while the screen is idle or locked; off, removing the computer and a restart drop it ([Pictures of a computer's own screen](#pictures-of-a-computers-own-screen)) | Whoever acts as you with a stepped-up session, and the broker's memory, see the newest picture; it can show what is on screen at that moment; Wayland and a Linux lock the desktop does not tell logind about ([gaps.md](../../engineering/gaps.md#pictures-of-a-computers-own-screen-2026-12-22)) |
| Malicious daemon update | Offline-signed manifest, pinned key, SHA-256, no downgrades, rollback; the broker offers only a release it checked | A stolen release key; keep it offline |
| Broker compromise | Out of scope: the broker is the root of trust | Everything |

## Pictures of a computer's own screen

A picture of someone's screen shows whatever is on it: mail, chats, passwords being typed into a page. It is the most
sensitive thing the Machines page can hold, so it is built to be the smallest it can be ([desktops.md](desktops.md#pictures-of-a-computers-own-screen)).

- **Off by default, behind step-up.** Turning it on ("Show Its Screen") needs the passkey or the session's device key, as the remote
  desktop does; turning it off does not. It never comes with another switch.
- **Only while someone uses the screen.** The daemon takes a picture every 30 seconds with input in the last 2
  minutes, never while the screen is locked, and none when it cannot tell. It stops when told off and whenever its connection ends.
- **Who gets it.** The workspace's signed-in apps and nobody else: each workspace has its own server, and a daemon
  can send only for its own id. Apps get it as one thumbnail; it is the same JPEG, scaled to 1280 pixels.
- **Where it lives.** The newest picture of each computer, in the broker's memory. Never on disk, in the database, the
  bucket, backups or logs, and the broker does not log its bytes. A restart forgets it. Only the time it was taken is
  stored.
- **How it is deleted.** Turning the switch off, removing the computer and restarting the broker drop it from the broker at once; a
  picture sent after the switch went off is dropped. The apps are told by the row (`off`, `still_ms` 0) and delete
  theirs.
- **On the iPhone and iPad.** Only the newest picture of each computer, one file in `Application Support/ScreenPictures/`
  written with complete file protection (unreadable while the device is locked) and excluded from backup; never in
  settings or logs. It stays while the computer is away, grayed with its age. It is deleted when the row says off, when the computer is unpaired or leaves the fleet, and on
  sign-out. The Mac and the web app never ask for it.
- **Audit.** Each change is `machine.screen_snapshots` with the computer and `on`.

## Reporting and audit

The `audit` table records every approval decision (by policy or by you), every lease and git credential, every
permit to push and every push the broker's gate passes or refuses ([secrets.md](secrets.md#the-push-gate)), every
asset the broker copies in or removes for a project's computer and every such write it refuses (`asset.promote`,
`asset.remove`, `asset.refused`; [storage.md](storage.md#one-writer)), device
sign-ins on a computer (`login.asked`, `login.required`, `login.done`, and `login.closed` for a card you closed),
capability calls and results, credential and rule changes,
machine decisions and scopes, checkpoint uploads and restores, pull requests opened, merged and refused, session sends
and project creation, and every sign-in, refusal, step-up and sign-out of a known person, with the address and the
browser ([identity.md](identity.md)). There is no UI for the audit log; query Postgres directly.
