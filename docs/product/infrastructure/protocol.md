# Protocol, streams and delivery

How the apps, the broker and the daemons talk: the protocol, streams and what delivery guarantees.

## Wire protocol

Hand-written schema: `proto/protocol/v1` (package `protocol.v1`). Generated into Go (`shared/gen`), Rust
(`apps/shared/protocol`), TypeScript (`apps/pwa/packages/protocol`) and Swift (`apps/apple/Shared/Sources/Wire/gen`). The socket
carries **protojson** text frames. The plain HTTP routes outside the sockets (sign-in, files, checkpoints, pairing,
install) are specified in OpenAPI, `proto/openapi/app.yaml` and `daemon.yaml`, and every e2e test checks the broker
and its clients against them ([openapi.md](../../engineering/openapi.md)).

| File | Contents |
| --- | --- |
| `frames.proto` | `Frame { req | res | event }`, `Request` (id, method, params oneof), `Response` (id, ok, error, result oneof), `Event` (pushed), `ErrorInfo` |
| One file per feature | Request, result and push bodies: `projects`, `chat`, `threads`, `inbox`, `logins` (sign-ins, models, credentials, leases), `machines`, `desktops`, `runs`, `schedules`, `settings` (with agents), `coordinator`, `files`, `git` (each with the records only it uses, such as `Schedule` or `Login`). Subscribing and the plain results are in `frames.proto` |
| `common.proto` | Records several features share: `Needs`, `Project`, `Thread`, `Run`, `Machine`, `Approval`, `Agent`, `Usage`, capability commands |
| `events.proto` | `StreamEvent` and its body oneof: the one shape every surface folds |

Two socket roles, each with its own endpoint and authentication:

| Role | Endpoint | Auth | Sends | Receives |
| --- | --- | --- | --- | --- |
| App | `GET /v1/ws` on the HTTP listener | `app_session` cookie (full session, passkey done) | `subscribe`, `chat.send`, `thread.*`, `approval.resolve`, `credential.*`, `machine.*`, `schedule.*`, settings, screens, devices | `StreamEvent`, `ScreenFrame` |
| Daemon | `GET /v1/daemon` on the daemon listener | mutual TLS with a broker-signed client cert, then a signed nonce | `daemon.hello`, heartbeat, `run.accept`, `run.events`, `run.lines`, `journal.get`, `run.finish`, `lease.get`, `approval.ask`, `agent.tool`, `git.credential_get`, `bucket.access_get`, login and usage reports, capability results, screen frames, `desktop.report`; for a coordinator without a [journal](#journals): `wake.done`, `coord.tool`, `coord.events` (live output for the chat); the host's sign-in reports | `Wake`, `Challenge`, `RunAssigned`, `RunInput`, `RunCancel`, `RunSetModel`, `ScreenWatch`, `ScreenInput`, `DesktopOpen`, `DesktopClose`, `RemoteSwitch`, `RunPushBranch`, `CapabilityRun`, `SignInStart` (an agent's own sign-in, as an app asked), `DaemonUpdate`, `ProjectForget` (remove what it keeps of a deleted project outside the records) |

### Requests

Every request on the wire, by who sends it. A method is the name of its field in `Request`'s `params` oneof with
the first underscore a dot (`chat_send` is `chat.send`, `wire.MethodName`); the body is the message of the same name
in the file the table gives. `mise run docs` fails when `frames.proto` has a request this section does not name.

From an app, about a project and its work:

| Method | What it does |
| --- | --- |
| `subscribe`, `unsubscribe` | Replay each stream to its head, then follow it live; stop ([Streams](#streams)) |
| `project.create`, `project.update`, `project.list` | Make a project with its coordinator chat; change its settings (the whole set each time); list them, pinned first, then by latest message, archived only when asked |
| `project.read`, `project.flags` | Move your read mark forward; pin, mute or archive a project |
| `project.delete` | Delete an archived project and everything it keeps but its repository, after a passkey step-up (the device key on Apple); refused `not_archived`, `restoring` or `update_computer` (its computer's daemon is too old) and then nothing is deleted. `project.removed` follows on `projects` |
| `chat.send` | Your message in a project chat; the coordinator wakes on it |
| `thread.list`, `thread.get`, `thread.steps` | A project's threads; one thread with its runs (Details); a thread's steps, oldest first, 200 a page (at most 500) |
| `thread.send`, `thread.spawn` | Talk to a thread directly; start a thread from a thread's menu or the Overview, with the first thread's goal and summary as context |
| `thread.act`, `thread.set_model`, `thread.set_inbound` | Pause or resume a thread; change its model (from its next run); set whether it takes messages from other threads |
| `thread.diff` | A thread's work against its base, from the computer that has it or its last saved turn |
| `message.react`, `message.edit`, `message.delete`, `message.forward` | Your reaction; correct or hide your own message (agents that had it are told); pass a message on to a thread, or start one with it |
| `question.list`, `question.answer`, `decision.answer` | Open questions across projects; answer one (the first answer wins everywhere); answer a decision card |
| `approval.list`, `approval.resolve` | The Inbox's pending items; answer one (an app only; allowing a pair card needs step-up) |
| `rule.list`, `rule.delete` | Saved "Always" rules; remove one |
| `output.list` | A project's outputs, for its Files |
| `schedule.list`, `schedule.set`, `schedule.act`, `schedule.runs` | Schedules of a project or of every project; create or change one (active at once); run now, pause, resume or delete; its history |
| `files.list`, `files.search`, `file.versions`, `file.move`, `file.delete`, `file.restore`, `conflict.resolve` | The project folder ([Project files](../apps.md#project-files)) |
| `asset.list` | The objects in a project's bucket folder, for a project with a repository ([storage](storage.md)) |
| `artifact.versions`, `artifact.comment_post` | An artifact's versions, newest first, each with its note, kind and the file it opens at; your comment on one part of a version, which goes to the thread that published it too when you send it to the agent ([artifacts](../artifacts.md)) |
| `artifact.rows`, `artifact.row_put`, `artifact.row_delete` | A page's rows, a row kept in place of the one with its key in your name, and a row taken away: what a page's bridge asks the app for, for that page alone ([artifacts](../artifacts.md#live-pages)) |
| `artifact.edit` | Your edit of an artifact's file, made the next version over the one you edited; refused when a newer version came in ([artifacts](../artifacts.md#edits-in-the-app)) |
| `repository.list`, `integration.get`, `integration.propose` | Repositories a new project may name; where the integration branch stands; open its pull request into the default branch |
| `pr.get`, `pr.files`, `pr.checks`, `pr.merge` | A pull request, its files and checks, read from the git host now; merge it (an app only) |

From an app, about your computers, secrets and settings:

| Method | What it does |
| --- | --- |
| `setup.code_create`, `machine.list`, `machine.decide` | Start pairing a computer; list them (each with its fingerprint); approve (step-up, else `forbidden` with reason `passkey`) or remove one ([identity](identity.md#machine-identity)) |
| `sign.in_start` | Start an agent's own device sign-in on a computer whose row for that agent says it can (`MachineSignIn.starts`). The answer comes once its code is in the Inbox (`login.required`) or the computer is signed in already; `unavailable` while it is offline, `failed_precondition` with the reason when the sign-in did not start ([harnesses](harnesses.md#device-sign-in-on-the-worker)) |
| `repo.list` | The repositories your computers have checked out |
| `desktop.list`, `desktop.open`, `desktop.close` | A computer's desktops; open or close its real screen (`kind: host`, the only kind they take) |
| `screen.watch`, `screen.control`, `screen.input` | Watch a screen; take it over or hand it back; your mouse and keys while you drive ([desktops](desktops.md)) |
| `remote.watch`, `remote.answer` | Open or leave a computer's remote desktop (answered with `ScreenLive`: the media process's offer, TURN servers, the session); the app's SDP answer. One media session a computer, a TURN username and password a watch; `screen.control {desktop: remote:<machine>}` drives it, and `machine.decide {remote_desktop}` turns it on and off ([desktops](desktops.md#the-remote-desktop)) |
| `machine.decide {screen_snapshots}` | Turn the pictures of a computer's own screen on (step-up, else `forbidden`, reason `passkey`; `unavailable` with a reason when it cannot) or off; `screen.watch {desktop: snapshot:<machine>}` reads the newest and each one after ([desktops](desktops.md#pictures-of-a-computers-own-screen)) |
| `machine.decide {settings}` | Set a computer's editor (on needs step-up) and idle time; refused with reason `local`, `locked`, `missing` or `version` where it cannot hold ([workers](workers.md#settings)) |
| `editor.open`, `editor.close`, `editor.trees_get` | VS Code on a computer that offers it (step-up): the agents' git trees it holds, one folder per thread named by its title, or the computer's folder; end it; a project's trees with the computer holding each |
| `node.calls` | The recent calls a capability node answered |
| `credential.set`, `credential.list`, `credential.revoke`, `credential.disallow` | Store a secret for an outside system (write only); names only, and where each connection is allowed; end every live lease of one, and remove it when asked; take a connection from one thread or every thread, which asks again ([secrets](secrets.md)) |
| `agent.list`, `agent.set`, `agent.delete` | The harness and model settings named Agent on the wire |
| `models.list` | A harness's model catalog, asked of a computer's CLI again when it is old or you ask ([harnesses](harnesses.md#model-lists)) |
| `usage.list` | One meter per harness and kind of sign-in ([harnesses](harnesses.md#usage-meters)) |
| `settings.get`, `settings.set` | Workspace and coordinator settings |
| `device.register`, `device.unregister` | Let this app take pushes; stop |
| `backup.key_set`, `backup.list`, `backup.box`, `backup.restore` | The key backups are sealed for; the backups the broker keeps; a computer's key to seal a backup's data key for; restore a project onto another of your computers ([hosts](hosts.md#the-sealed-backup)) |

From a daemon:

| Method | What it does |
| --- | --- |
| `pair.join`, `pair.prove`, `daemon.hello`, `heartbeat` | Redeem a setup code; answer the challenge; open an approved computer's session; every 15 s, two missed and it is offline, with the runs and coordinator turns it has |
| `run.accept`, `run.events`, `run.finish` | A run started; its mapped events, ordered per run (the broker drops repeats and numbers the stream); its end |
| `run.lines`, `journal.get` | An agent's [journal](#journals), in place of `run.events`: its next lines, answered with how far the project has it; the lines that the computer does not have |
| `approval.ask`, `lease.get`, `git.credential_get` | Wait for policy or you to decide a step; the run's secrets, short-lived; a credential for one git remote |
| `bucket.access_get` | This worker's own keys to the broker's bucket, which read the workspace's assets (it mounts them read only) and write only its own staging folder; each ask makes new keys and ends the ones before |
| `agent.tool` | An agent's tool call, passed on by its daemon. With an id (`call`) it is carried out once, however often it is sent |
| `usage.report`, `login.report`, `models.report` | A run's usage; a device sign-in on this computer, or its end; the CLI's model list |
| `screen.frame`, `desktop.report`, `editor.report`, `diff.report`, `capability.result` | A JPEG frame (not stored); where a desktop stands, repeated while the answer is `unavailable` ([desktops](desktops.md#desktops-and-their-lifecycle)); whether an editor is up; a thread's work against its base; a capability node's answer, capped and redacted |
| `snapshot.report` | Where the pictures of the computer's own screen stand (`on`, or `unavailable` with a reason); the picture itself is a `screen.frame` of `snapshot:<machine>` |
| `settings.report` | What holds of the settings you chose for this computer, after each change; its hello carries the same ([workers](workers.md#settings)) |
| `remote.report` | Where the computer's remote desktop stands (`ready` with its first still, `off`, `unavailable` with a reason) |
| `wake.done`, `coord.tool`, `coord.events` | A turn of a coordinator without a journal: its end, its tool calls, its live output for the chat, each with the turn's hand-out and its own number |
| `relay.call`, `relay.reply` | An app's request passed to the computer that holds its project (the broker sends it; an app that does is refused); that computer's answer |
| `host.frame` | Everything else between the broker and a computer that holds projects' records, in either direction ([hosts](hosts.md#a-project-on-its-computer)) |

Every role's handler refuses the others' methods (`forbidden`). A daemon can only act on runs assigned to it
(`ownRun`) and on the coordinator turns the broker handed it (`FromMachine` in `project/chat/hostmachine.go`), and
only an app session can resolve an approval.

Error codes: `bad_request`, `unauthorized`, `forbidden`, `not_found`, `conflict`, `unavailable`, `internal`.

Compatibility rules: `buf lint` and `buf breaking` against `main` on every pull request, checked per package
(`PACKAGE` in `proto/buf.yaml`), so a message may move between files of `protocol.v1`; a breaking change
is a new `protocol.v2` beside v1. An app may be older than its broker (a tab left open, an app not updated yet), so
it passes over a field or a kind of event it does not know and reads the rest (`ignore_unknown_fields` in
`proto/buf.gen.yaml`, `ignoreUnknownFields` in `Client.swift`). What it refuses is an event that is cut, malformed or
names no stream. Event `Other { harness, raw_json }` keeps any native event an adapter does not map, so nothing is
dropped.

### Journals

An agent has a journal: a numbered list of all that was said to it and all that it did. The computer that has the agent
writes it, and the project keeps a copy, so the agent goes on from it whatever ends
([workers.md](workers.md#agents-that-outlive-the-daemon)). For its runs this holds:

| What | How |
| --- | --- |
| What is said to the agent | `RunAssigned.agent` and `RunInput.items` bring everything that waits, each with an id (`AgentItem`), and so does every answer to `run.lines`. It is sent again until a line of the journal shows it, so nothing is lost and nothing is done twice. `AgentItem.context` is what the app says beside it, such as how a project stands: it is told once, with the item, and is no part of the talk |
| What the agent does | `run.lines` brings the lines after one that the project has. A line's event goes to the thread's stream when the line is stored, and lines that come again have to be the same ones, else `conflict`: the agent is somewhere else by now |
| Its tools and questions | `agent.tool` and `approval.ask` carry an id. A tool is carried out once its line is here; asked again, both have the answer they had. An error says nothing of a call and it is asked again, so what a tool refuses is an answer too (`AgentToolResult.refused`) |
| A connection that ends | Nothing ends with it. On the next one the computer asks how far the project has the journal and what waits (`run.lines` with no lines), and sends the rest. A daemon that has just started waits for that answer, ten seconds at most, before it starts a program: what you wrote while the computer was off is in the program's first turn |
| A project's coordinator | It is such an agent too. Its runs are named after the project (`cs_<project>_…`) and are in no list of runs. Each wake is one thing said to it, given once the one before it is done, and its lines go to the project's chat |
| A scheduled script | It has one as well. Its first item is its command, and nothing that is said later is ever run |

An agent has none on a computer whose daemon does not say that it keeps them all (`Machine.all_agents`), because it is
older or was [told not to](workers.md#agents-that-outlive-the-daemon). It ends with its daemon there and uses `run.events`,
or for a coordinator `Wake`, `coord.events`, `coord.tool` and `wake.done`.

## Streams

The event log is one table (`events`), keyed by stream and `seq`. `seq` is assigned per stream by the broker under a
per-stream lock (`stream_heads`). An append of any number of events is one statement (`eventlog.AppendMany`): it
moves the head on by their count and inserts every row at its seq, all or none.

| Stream | Carries |
| --- | --- |
| `chat:<project>` | Chat messages, the rows of its threads (`thread.started`, `thread.state`), questions (`question.asked`, `question.answered`), relays, quiet lines, host changes, the coordinator's live output, the pull requests it names (`pr.changed`), the project's artifacts (`artifact.changed`, one id an artifact, so the latest version wins) and the comments on them (`artifact.comment`, one id a comment, so its answer replaces it) |
| `thread:<id>` | How it started (`thread.origin`, once), then everything one thread does: user and agent messages, thoughts, tool calls, plan, steps, turn ends, placement and moves, screen info, peer messages, relays, questions, outputs, the pull requests it names, each version of an artifact it published (`artifact.changed`, one id a version) |
| `inbox` | `question.asked` / `question.answered`, `approval.requested` / `approval.resolved`, sign-in rows (`login.required`) |
| `fleet` | `computer.joined`, `computer.offline`, `computer.updated`, `desktop.changed`, `models.updated`, usage meters |
| `projects` | `project.changed` with the whole row of a project, `project.removed` ([apps.md](../apps.md#project-rows)) |
| `schedules:<project>` | `schedule.*` events |
| `files:<project>` | `file.changed` for every create, edit, move, delete and restore in the project's files |

An event's `id` is its **merge key**: a later event with the same id replaces the earlier one (streamed text appends
with `append: true`, a tool call updates its status). UI state is each stream's events folded in `seq` order, merged
by `id` (`apps/shared/client-core/src/fold.rs`). The broker sets `visibility`: `chat` (shown in the conversation) or
`details` (placement, moves, sessions).

A client subscribes with `{stream, since_seq}` per stream. The broker replays what came after `since_seq`, then
streams live; the `subscribe` response comes after the replay so the client knows it caught up. After a
reconnect the client resubscribes with the cursors the core keeps, so only missed events are sent.

```mermaid
sequenceDiagram
  participant C as App (client core)
  participant B as Broker
  C->>B: subscribe with stream and since_seq
  B-->>C: what came after since_seq, folded
  B-->>C: the subscribe response, so it knows it caught up
  loop live
    B-->>C: every new event, in seq order
  end
  Note over C: folds each stream by id, in seq order
  C->>B: after a reconnect, subscribe again with the cursor it kept
```

The replay is **folded** (`eventlog.Replay`, read 5,000 stored events at a time): it folds to exactly the state the
stored events would, on top of whatever the client already holds, in far fewer events. Per id, within a window:

- the first event is always sent as it is (it gives the item its place and its first time);
- events that a later whole replace of the same id made dead are left out (a message sent again whole after its
  deltas, a thread card's earlier states). A tool call update and a text append build on what came before, so they
  never count as a whole replace; an id whose events carry different `turn` values is sent in full;
- a run of text appends is sent as one append, and a run of tool call updates as one update, with the last one's seq.

So a client can rely on this and no more: seqs in a stream only rise, they need not be consecutive in a replay, and
the stream's head is always sent, so the cursor ends at the head. Live events are every event, one by one. The log
itself has every seq from 1 to the head (`stream_heads`) until retention shrinks it.

Retention (`-retention`, default 30 days): hourly, events older than the window are shrunk to what their stream
folds to (`eventlog.Compact`). Of each id the first old event stays (the item keeps its place and time), the last
old event is rewritten as the whole item (everything the id's old events fold to, by the apps' own merge rules), and
the old events between the two are deleted (streamed deltas, terminal chunks, earlier states). A thread folds to
the same messages, tool summaries and outputs before and after, for as long as it exists, and so does an app that
comes back holding the stream up to any seq. The one item left as it is: a tool call that was another kind of item on the way.

## Delivery guarantees

- Daemon to broker, a journal: the daemon sends the lines after the last one it was told is stored, and asks again on
  each connection how far that is. The project side stores a batch of lines with their events and with how far it is, in
  one transaction, and takes a line that comes twice only when it is the same one ([Journals](#journals)). Every line is
  on the computer's disk before it is sent, so a daemon that restarts sends the rest.
- Daemon to broker, a run without a journal: its events carry a `dseq` from 1. The daemon keeps them in an in-memory spool until
  `RunEventsAck { upto_dseq }`, resends from the first unacknowledged event after a gap or reconnect, and the broker
  skips anything at or below the run's `last_dseq`. The daemon resends a batch on its next socket while the broker
  may still be handling the first copy, so `Hub.RunEvents` reads `last_dseq`, stores the events and advances
  `last_dseq` as one step: one batch of a run at a time, and one transaction (`eventlog.AppendManyWith`), whose
  `last_dseq < upto` update fails the whole batch if another writer got there first. A broker that dies mid-batch has
  stored all of it with its `last_dseq`, or none of it. A daemon restart loses the spool, but it also ends the
  process, so there is nothing after it to lose. An agent's own tool call (an output, a checklist) is a direct request,
  so the daemon first waits up to two seconds for the spool to be acknowledged: what the tool posts lands after the
  steps before it, not between them.
- Broker to apps: every stored event, in seq order, with no gap. Live events go through a buffer of 1024 per
  subscription; when it is full the event is dropped from the buffer, the subscription is marked behind
  (`eventlog.Sub.Behind`) and the pump reads what is missing from the log, so the end of a burst never waits for a
  later event to show the gap. Across reconnects delivery is at-least-once through replay by cursor; folding by `id`
  makes duplicates harmless.

```mermaid
sequenceDiagram
  participant D as Daemon (the journal on its disk)
  participant P as Project side
  D->>P: run.lines, the lines after n
  P->>P: stores them, their events and how far it is, one transaction
  P-->>D: stored up to m, and what waits for the agent
  Note over D,P: after a reconnect, or a restart of either
  D->>P: run.lines with no lines
  P-->>D: stored up to k
  D->>P: run.lines, the lines after k
```

- The spool and the way to the apps are model-checked in
  [`formal/Delivery.tla` and `formal/Subscribe.tla`](../../engineering/formal/README.md).
- An agent's tool calls and questions have ids, and each is carried out once however often it is sent. So are the events
  and calls of a coordinator without a journal, which are numbered from 1 in each turn
  ([coordinator.md](../agents/coordinator.md#on-an-older-daemon)).
- Other requests carry no idempotency key (`Request.idem` was removed in contract v1.67: nothing read it). A daemon sends a
  request again when its connection ended before the answer, numbered anew by the next connection, except the
  tool call of an agent without a journal, which it never sends twice ([workers.md](workers.md#connection)). A retried app
  request can repeat a side effect, so the iPhone's Outbox looks for its message in the chat before it sends again.
