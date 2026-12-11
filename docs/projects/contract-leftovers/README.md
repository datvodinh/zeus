# Contract leftovers

> Status, 2026-12-11: In execution. P1 built (not released), as contract v1.67: `Request.idem`, `Subscribe.detail`,
> the failover switches and "Ask each time" are gone from the wire, the apps and the `credentials` table; the Apple
> Outbox checks its echo before a retry; `Thread.desktop` is marked as waiting for remote-desktop. P2 built (not
> released), as v1.68: the core's steps view, the web's steps list under the live screen and the Apple apps' step
> rows, each showing a computer step's picture with Live; its Apple UI test waits for a dispatch of `apple.yml`. P3
> built (not released), as v1.69: Settings > Network in every app, and the broker refuses a blocked entry that is
> not a host; its Apple UI test waits for a dispatch of `apple.yml`. P5 built (not released), as v1.70: onboarding
> shows the broker's GitHub App and stores no token; the quiet lines speak of sign-ins; its Apple UI test waits for a
> dispatch. P4 built (not released), as v1.71: `project.delete` behind a passkey step-up and the Archived list in
> every app; S1 held, S2 was disproved and its fallback built (`ProjectForget`); its Apple UI test waits for a
> dispatch of `apple.yml`. Built (not released): every coding item but F.3 is done.
> Scope: proto, broker, project side, daemon, client core, web and Apple apps; five contract changes, one pull request
> each, each taking the next free contract number (P1 took v1.67); migrations: `00048` drops
> `credentials.ask_each_time`, `00049` adds `deleted_projects` and `project_drops`.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, phases, order, the test design and the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state and the stage gates |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/index.html](prototype/index.html) | The new screens, approved by the owner: Settings > Network, the credential page without "Ask each time", the Archived list, deleting a project |
| [prototype/proto.css](prototype/proto.css) | The prototype's layout; colors come from the app's tokens only |

## Why

The [interaction contract](../../product/interaction-contract.md) promises features that were designed with a
contract section, half built (usually the broker and the wire) and never finished in the apps, or never built at all.
Each is small; together they leave wire fields that nothing reads and screens that promise more than they do. This
project decides, item by item, whether to build it or take it out of the contract, so the contract says what is true.

## Findings

All evidence re-checked at `35f28ca9` (2026-12-10). Line numbers are at that commit.

| # | Finding | Evidence at `35f28ca9` | Effect |
| --- | --- | --- | --- |
| H1 | `Thread.desktop` is in the contract (live thumbnails on cards) but not on the wire; section 15 says it "is already there" | `proto/protocol/v1/common.proto:103-143` (no `desktop` field), `docs/product/interaction-contract.md:183,195` | No card can show a live thumbnail, and the contract says the field exists |
| H2 | `thread.steps` and the step pictures are built; no app and not the core reads them | `proto/protocol/v1/threads.proto:73-83`, `project/threads/steps.go:41-80`, `project/side/requests.go:162-167`, `project/side/http.go:10`; no `threadSteps`, `screenshot_blob` or `/steps/` in `apps/` outside generated code | Tapping a step shows the tool call, not the screen as it was |
| H3 | Projects cannot be deleted: no `project.delete` request; `ProjectRemoved` is defined and nothing sends or folds it; apps archive but no app lists archived projects, so an archived one cannot be brought back | `proto/protocol/v1/events.proto:62,462-465`, `proto/protocol/v1/frames.proto:33-160` (no delete), `apps/apple/Shared/Sources/ClientKit/AppModel.swift:302-311`, `apps/pwa/app/src/components/menu/rows.ts:36`; no `ProjectRemoved` in `apps/` or non-generated Go | A project lives for ever; archive is one way |
| H4 | The push for a question names the project and thread only; Apple registers only approval categories | `broker/internal/server/devices.go:145-175`, `apps/apple/App/Sources/Services/Push.swift:26-29` | A question cannot be answered from the notification |
| H5 | `Settings.switch_on_limit` and `switch_back_after_reset` are set as defaults and read nowhere; failover and the return after the reset always happen; both apps still draw the two switches | `proto/protocol/v1/settings.proto:39-41`, `project/side/settings.go:16`, `project/chat/wakes.go:101-128`, `project/chat/coordinator.go:180-183`, `apps/pwa/app/src/features/settings/agents/CoordinatorDetail.tsx:85-103`, `apps/apple/App/Sources/Features/Agents/AgentsScreen.swift:47-49,263-264`, `interaction-contract.md:120` | Switches that do nothing |
| H6 | Settings > Network (block list, only listed hosts) is read by the broker and has no screen. The credentials' "Ask each time" switch is still shown; `ask_each_time` is stored and listed and decides nothing | `project/policy/policy.go:88-126`, `project/inbox/approvals.go:150-160`, `proto/protocol/v1/settings.proto:109-117`; `apps/pwa/app/src/features/credentials/CredentialDetail.tsx:104-112`, `apps/apple/App/Sources/Features/Credentials/CredentialScreens.swift:225-231`, `proto/protocol/v1/logins.proto:78,203`, `broker/pkg/credentials/credentials.go:93,114` (the only non-test readers: store and list), `shared/db/queries/credentials.sql:19-30` | A switch that lies; a setting nobody can change |
| H7 | Onboarding's GitHub row stores a `github_token`: a pasted token, or GitHub's sign-in with the `repo` scope | `apps/pwa/app/src/features/onboarding/GitHubConnect.tsx:8-42,72-73`, `apps/apple/App/Sources/Features/Onboarding/OnboardingScreens.swift:68,79-126`, `broker/pkg/auth/github.go:42-58` | Against "nothing stored that a worker could hold itself" |
| H8 | The coordinator's quiet lines say "login", not sign-in | `apps/shared/client-core/src/screens.rs:459-461`, `project/chat/wakes.go:110-113` | Wording the contract retired (v1.53) |
| H9 | `Request.idem` and `Subscribe.detail` are sent by the apps and never read by the broker; Apple's Outbox comment counts on the key | `proto/protocol/v1/frames.proto:2,39,267-268`, `apps/pwa/packages/client/src/client.ts:225,245`, `apps/apple/Shared/Sources/ClientKit/Client.swift:131,366,408`, `apps/apple/Shared/Sources/ClientKit/Outbox.swift:4-6,73-82`; no `GetIdem` or `Subscribe` detail read in non-generated Go | Wire fields that promise idempotency and summaries |
| H10 | One read mark per project, shared by the workspace | `project/projects/rows.go:109` | Becomes wrong with a second member |
| H11 | ETAs on covers and steps, and a machine's last frame on its tile, are promised only by two rows of gaps.md. Corrected: the design system pages and the contract no longer draw either (checked `docs/product/design/design_system/`, `design/`, the contract) | `docs/engineering/gaps.md:259-260` | A gap for a design that no longer exists |
| H12 | Thumbnails for PDFs and videos | `project/files/app.go:7-8,22-26`, `apps/apple/App/Sources/Features/Files/Files.swift:135` | Images only |
| H13 | Closed: the `open_pull_request` tool now says base defaults to the project's integration branch, as the broker does | `worker/daemon/mcp/tools.go:36`, `project/forge/forge.go:197-201` | None |

## What stays

- Every contract section that is built and true: the question panels, the model capsule, sign-ins on each worker,
  pinned, muted and archived as flags (`project.flags`), the live screen and its caption (`ScreenInfo.step_label`).
- The coordinator's failover as it runs today: on a limit, an error or a host no worker is signed in to, the next host
  in the order takes the wake, and the first host is used again after the reset (`wakes.go`, `coordinator.go`).
- The policy behind Settings > Network: metadata and link-local hosts always blocked, the built-in listed hosts
  (`defaultEgress`) and a schedule's grant. The "Reached api.datadoghq.com" line in Details.
- The `github_token` credential kind and the broker's Connect GitHub flow: a second workspace's gate and the forge's
  fallback still read it (`broker/internal/server/features.go:62`, `project/forge/forge.go:120`); only onboarding stops
  writing one.
- `Thread.desktop` stays in the contract, marked as waiting for [remote-desktop](../remote-desktop/README.md).
- The steps' wire (`Step`, `thread.steps`, the picture route): built, unchanged.
- The Rust core's strict decoding of `StreamEvent` (unknown fields are refused): no phase adds a field to an event.

## Design

Each finding is built, removed, or left to another project. A contract change is one pull request across `proto/`,
`docs/product/interaction-contract.md` and every platform: the broker and project side, the Rust core
(`apps/shared`), the web (`apps/pwa`) and the Apple apps (`apps/apple`). Version numbers below assume the phases land
in the plan's order on v1.60; each takes the next free number when it merges.

| # | Decision | Phase | Contract |
| --- | --- | --- | --- |
| H1 | Wait for remote-desktop; the contract says so | P1 | v1.61, sections 14 and 15 |
| H2 | Build the steps list in every app | P2 | v1.62, section 15 |
| H3 | Build `project.delete` behind a step-up, and the Archived list | P4 | v1.64, section 18 |
| H4 | Not here: stays designed and a gap | none | none |
| H5 | Remove the switches | P1 | v1.61, section 10 |
| H6 | Build Settings > Network; remove "Ask each time" and its field | P1 (field), P3 (screen) | v1.61 section 12, v1.63 section 16 |
| H7 | Onboarding shows the GitHub App only | P5 | v1.65, section 6 |
| H8 | Sign-in wording | P5 | v1.65, section 10 |
| H9 | Remove `Request.idem` and `Subscribe.detail` | P1 | v1.61, section 5 |
| H10 | With team-workspaces | none | none |
| H11 | Remove the two gap rows | P1 | none (the contract has no text on it) |
| H12 | Not here: stays designed and a gap | none | none |
| H13 | Closed in code at `35f28ca9` | none | none |

### H1: live thumbnails on cards wait for remote-desktop

Not built here. The contract keeps the thumbnail and marks it as waiting: section 14's wire line reads "`Thread.desktop`
while the thread is on a screen (waits for the remote-desktop project; not on the wire)", and section 15's "`Thread.desktop`
is already there" becomes "`Thread.desktop` waits for the remote-desktop project". Section 5's `screen.*` row says the
card's live thumbnail waits the same way. No proto change, no screen change. The gaps.md row stays, owned by
remote-desktop.

### H2: the steps list in every app

Built. No wire change: `thread.steps {thread, after, limit}`, the `step` events (id `step:<index>`) on the thread's
stream and `GET /v1/threads/{id}/steps/{index}` are used as they are.

- **Core** (`apps/shared/client-core`): a `steps` view per thread. Opening a thread pages `thread.steps` from 0
  (limit 200, the next page as the list scrolls); live `step` events are folded in by `index`, so a replay and a page
  never double a row. A row is `{index, kind, label, why, status, at_ms, has_picture}`; `has_picture` is a computer
  step with `screenshot_blob`. The view is exposed to the web through `wasm` and to Swift through `ffi`.
- **iPhone and iPad**: the thread sheet's step rows come from the view, not from the feed's tool calls. Tapping a
  computer step shows its picture in the screen's place, with the step's label, why and time, and the Live capsule
  to go back (the approved thread sheet, "Look back"; `apps/apple/App/Sources/Features/Thread/ThreadLive.swift`). A
  tool step opens its tool call as today. A failed step is marked as failed.
- **Mac**: the same in the thread pane beside the chat.
- **Web**: the thread screen gets the same list under the live screen, with the same tap (picture in the screen's
  place, Back to Live). It follows the iPhone's approved design; the web's thread layout itself is
  [web-catches-up](../web-catches-up/README.md)'s.
- **Refusals**: `thread.steps` on an unknown thread is `not_found` (built); a picture that is gone (the thread's
  blobs deleted with its project) answers 404 and the row shows its label without a picture.
- **Contract**: section 15's "Wire (planned)" for steps becomes "as built", and "Steps beside the screen" says the
  apps draw it (v1.62). gaps.md's "Steps list" row closes.

### H3: deleting a project, and the Archived list

Built. Delete is final and is offered only for an archived project, from the Archived list, behind a step-up.

**Proto** (`proto/protocol/v1/projects.proto`, `frames.proto`):

```proto
// ProjectDelete deletes an archived project and everything it keeps, except its repository. Needs a passkey step-up
// in the last two minutes (the device key on Apple). Answers Ok; project.removed follows on `projects`.
message ProjectDelete {
  string id = 1;
}
```

`Request` gains `ProjectDelete project_delete = 160;` (the next free number). `ProjectRemoved` (events.proto, field 44)
is unchanged; only its comment changes to say who sends it. `docs/product/infrastructure/protocol.md` gets a row for
`project.delete` (the docs check requires one).

**What delete removes, and where.**

| Where | What goes | What stays |
| --- | --- | --- |
| The project's computer (its project side and database) | Every row of the project: chat, threads, runs, steps, the event log of `chat:`, `thread:`, `files:` and `schedules:` streams, the Inbox items and questions it raised, schedules, memory index, state changes, pulls it tracks, coordinator state. Its blobs: uploads, project files with their versions and Trash, step pictures, covers, checkpoints | Nothing of the project |
| Running work | Every running turn is stopped and every run told to end before rows go; schedules stop with them | |
| Worker computers that ran its threads | Each run's folder for the project, when the daemon is told the run ended (a guess to check at build: whether a daemon keeps a project's folder past its run) | Their sign-ins and their own state |
| The standby computer | Its sealed copy under `project/copies/`, through a new host frame kind `copy.drop {project}`; at its next connection if it is away | |
| The broker | The sealed backup and its row, the `project_homes` row, the row kept in memory for `projects`, the project's Inbox items in memory | An audit row `project.deleted` (who, when, the project's name); workspace credentials; computers |
| The git host | Nothing | The repository, its `zeus/integration` branch, `.zeus/`, `thread/` branches and pull requests. The sheet says so |

**Flow.**

```mermaid
sequenceDiagram
    participant A as App
    participant B as Broker
    participant H as Project's computer
    participant S as Standby computer
    A->>B: project.delete {id}
    B-->>A: forbidden, reason passkey (no step-up in 2 minutes)
    A->>B: step-up (passkey, or Face ID with the device key)
    A->>B: project.delete {id}
    B->>B: deleted_projects: id, at
    B->>H: relay_request project.delete
    H->>H: stop runs, delete rows and blobs
    H->>B: emit project.removed {id} on projects
    B->>S: host_frame copy.drop {project}
    B->>B: delete backup, project_homes row, audit project.deleted
    B-->>A: Ok
```

- **A computer that is away.** The broker writes the tombstone, deletes what it holds, sends `project.removed {id}`
  itself and answers Ok. When that computer next connects and offers the project's rows, the broker finds the
  tombstone and sends it `project.delete` before it takes any row; the same for a standby's `copy.drop`. The
  tombstone is a broker table, `deleted_projects (id, deleted_at)`, kept for good (one row a project).
- **A project the broker holds** (no computer yet, or `-records-on-host=false`) runs the same project-side delete in
  the broker.
- **Refusals**: `forbidden` reason `passkey` (no step-up); `not_found`; `conflict` reason `not_archived`; `conflict`
  reason `restoring` (a restore is running); `conflict` reason `update_computer` when the project's computer runs a
  daemon that does not know `project.delete` (the broker writes nothing then; the app says "Update linux-01 to
  delete this project").

**Apps.** The core folds `project.removed`: the row leaves Projects and Archived, the project's Inbox rows go, and an
open chat, thread or Overview of it closes to Projects with the toast "Storefront was deleted".

- **Archived list** (every app). Projects (iPhone, iPad) ends with an "Archived" row with the count; the Mac and web
  sidebars end their project list with "Archived" and the count. Either shows only when the count is above 0. The
  app reads `project.list {archived: true}` at start and follows `project.changed` (a row with `archived` true joins
  the list). The list has the same rows as Projects (Mochi, name, last message, date), newest first. Actions: swipe
  or hold Unarchive, and hold Delete Project (red) on the iPhone; right-click or the row's menu on the Mac and web.
  Unarchive is `project.flags {archived: false}` (built).
- **Delete confirmation.** A sheet (a dialog on the Mac and web): "Delete Storefront?", what goes ("Its chat,
  threads, files, schedules and memory, on linux-01 and its standby, and its backup"), what stays ("The repository
  acme/storefront on GitHub is not touched"), Cancel and Delete (red). Delete asks for the step-up only when the
  broker answers `passkey`: Face ID with the device key on iPhone, iPad and Mac, the passkey on the web; then sends
  again. While it works the button spins; a refusal shows its line over the buttons.
- **Contract**: section 18 gains "Deleting a project" with the above; its "Wire (planned)" line names
  `project.delete`; section 12's step-up line adds deleting a project (v1.64). gaps.md's "Removed rows" row closes,
  and "Rows in the apps" loses "No place lists archived projects yet".

### H4: question notifications

Not built in this project. They stay designed in the contract and stay a gap.

### H5: the limit switches go

Removed. The coordinator's failover always follows the host order and always returns after the reset, as it does
today; the [usage](../usage/README.md) design (a backup at a limit) replaces the switches.

- **Proto** (`settings.proto`, `Settings`): `switch_on_limit = 6` and `switch_back_after_reset = 7` are removed and
  `reserved 6, 7; reserved "switch_on_limit", "switch_back_after_reset";` added. The comment "Coordinator failover."
  goes.
- **Project side**: the defaults in `project/side/settings.go:16` go; a saved settings row that still holds them is
  read with unknown fields discarded (built).
- **Web**: `CoordinatorDetail.tsx` loses its second group (both switches). **Apple**: `AgentsScreen.swift` loses the
  two toggles and the "Switches on limit, back after reset" line under the hosts. **Core**: nothing reads them.
- **Contract**: section 10's "switch on limit/error", "switch back after reset" becomes "On a limit, an error or no
  sign-in, the next host in the order takes over, and the first comes back after its reset" (v1.61).
- No refusal: there is nothing left to set.

### H6: Settings > Network, and "Ask each time" goes

**"Ask each time" (P1).** Nothing decides on it (only the store and the list read it), so it goes from the wire and the
database.

- **Proto** (`logins.proto`): `CredentialSet.ask_each_time = 10` and `CredentialInfo.ask_each_time = 10` removed, each
  with `reserved 10; reserved "ask_each_time";`.
- **Migration**: `credentials.ask_each_time` dropped (the next free number, `00046` today), with `SetCredentialScope`,
  `GetCredentialScope`, `ListCredentialInfo` and `ListRunCredentials` regenerated without it.
- **Broker**: `credentials.go` stops storing and listing it.
- **Apps**: the credential page loses the switch (web `CredentialDetail.tsx`, Apple `CredentialScreens.swift`); its
  Machines, Agents and Lease Length rows stay. The prototype shows the page.
- **Contract**: section 12's line "'ask each time' no longer raises `secret` approvals" becomes "Credentials have no
  'ask each time'" (v1.61).
- This takes "ask each time" from the [connectors](../connectors/README.md) project's P3.2, which keeps agent scope
  and lease length.

**Settings > Network (P3).** No wire change: `Settings.network {blocked[], only_listed_hosts}` and `settings.set` are
built.

- **Screen** (every app; Settings on the web and the Mac, Settings behind the avatar on the iPhone and iPad, under
  Approvals): a "Blocked hosts" group listing each host with a delete action, and an "Add a Host" field that takes a
  host name, an address or a `*.` pattern; a note "Cloud metadata and link-local addresses are always blocked." Then
  an "Only Listed Hosts" switch, off by default, with "Agents then reach only the model providers, code hosts and
  package registries, and the hosts a schedule names." Every change saves at once with `settings.set`.
- **Refusal** (new, broker `SaveSettings`): a blocked entry that is not a host name, an address or a `*.` pattern is
  refused, `invalid` reason `host` with the entry ("ftp://x is not a host"); the field keeps the text and shows the
  line. Today such an entry is trimmed silently (`hostOnly`).
- **Contract**: section 16's "Network is open by default" says the screen is built (v1.63). gaps.md's "Network and
  ask before settings in the apps" row narrows to the "Agents ask before" list.

### H7: onboarding shows the GitHub App only

Built, no wire change. The onboarding step's GitHub row stores nothing. It reads `repository.list`: with the App
(`app` true) it reads "GitHub App" with "Connected · 12 repositories"; without it, "This broker has no GitHub App"
with "Whoever runs the broker adds it with `mise run configure`." (New Project's approved words, component 54). There
is no Connect, no token sheet and no GitHub sign-in with the `repo` scope from onboarding: web `GitHubConnect.tsx`
loses `TokenSheet` and the `connect` link; Apple `ConnectScreen` loses `TokenSheet` and reads the App's state instead
of `github_token`. Contract section 6, Onboarding: "and GitHub" becomes "and whether the broker's GitHub App is
there" (v1.65). gaps.md's "GitHub in onboarding" row closes.

### H8: sign-in wording

Built, no wire change. `screens.rs` `host_line`: "Coordinator on Codex: no login for opus" becomes "Coordinator on
Codex: no worker is signed in for opus". `project/chat/wakes.go`: "no host has a login for its model" becomes "no
worker is signed in for its model". The tests that pin the old words (`screens_test.rs:49,56`,
`apps/pwa/e2e/tests/agents.spec.ts:174`) change with them. Contract section 10's quiet line examples gain this one
(v1.65). gaps.md's "The coordinator's quiet line" row closes.

### H9: `Request.idem` and `Subscribe.detail` go

Removed. Nothing reads either.

- **Proto** (`frames.proto`): `Request.idem = 3` removed, `reserved 3; reserved "idem";`; `Subscribe.detail = 2`
  removed, `reserved 2; reserved "detail";`. The file's opening comment loses "Requests carry idempotency keys for
  side effects".
- **Web client**: `request()` loses its `idem` argument; `subscribe` sends `streams` only. **Apple**: `Client.send`
  and `AppModel.run` lose `idem`; both `sub.detail = "full"` lines go.
- **Apple Outbox**: it already compares its message's echoes before and after (`echoes(of:)`); before a retry it now
  checks for the echo first and does not send again when one arrived, and its comment stops promising a key.
- **Contract**: no section names them; v1.61's change log line says they are gone. `protocol.md` lines 15 and 188 and
  gaps.md's two rows change with it.

### H10: read marks per person

Later, with [team-workspaces](../team-workspaces/README.md). Not here.

### H11: ETAs and a machine's last frame

Removed. Neither the design system nor the contract draws them any longer, so the removal is the two gaps.md rows
(259, 260) in P1. No app draws either.

### H12: PDF and video thumbnails

Not built in this project. They stay designed and stay a gap.

## Changed in the build

- P1, 2026-12-11: The contract entry is v1.67, not v1.61: guided-onboarding took v1.61 to v1.64 and
  security-hardening v1.65 and v1.66 first; the later phases take the next free number too. The migration is
  `00048_drop_ask_each_time.sql`, not `00046`. `mise run //apps/apple:gen` had not run since security-hardening, so
  the committed Swift wire types also gain its `Machine.fingerprint`, `Approval.fingerprint` and the reserved
  `RunAssigned.task_token`. Removing `ask_each_time` also took what read it besides the switch: "Asks every use" and
  the lock on Apple's credential rows, and "N ask every use" under Credentials on the phone's Machines (web and
  iPhone). The Outbox also counts a message as sent when every try failed but the chat shows it, so the bubble does
  not say Not sent; `-state unanswered` (a chat send reaches the broker and its answer is lost) lets `MessagesTests`
  drive that. Onboarding's `GitHubConnect.tsx` stops sending `askEachTime` now; P5 still removes its token sheet.
  `docs/product/infrastructure/secrets.md` changes too (it said the apps still show the switch), and gaps.md's
  "Protocol and clients" row no longer names this project. `TestSettingsDefaults` is the renamed
  `TestSettingsOfANewWorkspaceAreTheDefaults`; the credential test is `TestCredentialsHaveNoAskEachTime` in
  `credentials_integration_test.go`.

- P2, 2026-12-11: The contract entry is v1.68, not v1.62. The core's view is `Core::steps` (`StepsView` with rows
  `StepRowVm`), paged with `add_steps` from `StepsView.after`, `STEPS_PAGE` (200) at a time; a row also carries
  `call`, the tool call it came with in the thread's stream, which is how the Apple apps put each step in its tool
  group. A row whose calls made no step yet (an older thread, a call still running) keeps the call's own row. On the
  web a tool step opens its call in the conversation (the feed's group carries `data-calls`). The Apple apps' look
  back is `StepLookCard` in the strip's place, on the iPad (not compact) above the feed; the iPad draws step rows
  wherever a group has steps, so it no longer folds those groups into `ToolGroup`. The property test is hand-rolled
  over a seeded generator (`tests/steps_prop_test.rs`), not proptest: no Rust property-test library was in the
  workspace, and none was brought for one test.

- P3, 2026-12-11: The contract entry is v1.69, not v1.63. The refusal is `bad_request` reason `host`, not `invalid`:
  the wire has no `invalid` code (`ErrorInfo.code`), and every other refusal of a bad value is `bad_request`. The
  broker also keeps each taken entry as the policy matches it, lowercased and without a port (`policy.BlockedHost`),
  so the list shows what blocks. On the iPhone and iPad the Network row is a group of its own in the Account sheet:
  that sheet has no Agents Ask Before row to sit under (only the Mac's Settings window has one). The Apple page
  needed `AppModel.saveSettings` to hand a refusal back instead of only showing it as a toast.

- P5, 2026-12-11: The contract entry is v1.70, not v1.65. Without an App, onboarding's GitHub row uses the words and
  command guided-onboarding built for New Project ("This broker has no GitHub App.", "Whoever runs the broker adds
  the App on its server:" and `mise run configure --github-app` with Copy), not "adds it with `mise run configure`".
  With the App the row also keeps its check mark. `wakes.go`'s line lives in `noHostLeft`, and `hosts.md` changed
  with it. The Apple test checks the App's row only: the Apple stack has no switch for a broker without an App, so
  the no-App row is checked on the web and in `ConnectScreen.test.tsx`.

- P4, 2026-12-11: The contract entry is v1.71, not v1.64. The migration is `00049_deleted_projects.sql` and holds
  two tables: the tombstone `deleted_projects (id, name, deleted_at)`, and `project_drops (project_id, machine_id,
  what)`, what each computer that was away still has to remove (`records` for the project's computer, `files` for
  every computer). The broker does not relay the app's `project.delete` to the project's computer: it checks the
  refusals itself (archived from the row that computer last sent, `restoring` from `homes`), writes the tombstone,
  and sends that computer the host frame `project.delete` (`tunnel.KindProjectDelete`), at once or at its next hello
  before its first mirror; a project the broker holds goes through its own project side, which refuses as the design
  says. `update_computer` is read from the records schema the computer says hello with: migration `00049` came with
  the daemon that knows deletes (`tunnel.DeleteSchema`). A computer that is away is never refused; if it is on an
  old daemon when it is back, its records keep the project until it is updated, and nothing of it is listed (a row
  in gaps.md). S2 was disproved, so every computer gets `ProjectForget {project}` (Event 38, a wire addition the
  design did not have): the folders `work/<thread>` and `work/projects/<project>`, the coordinator's clone, the
  standby copy and the set-aside rows go; the standby pass also drops a deleted project's copy with `copy.drop` on
  any daemon, which replaces the design's direct `copy.drop` to the standby. S1 found that the project's events on
  the shared `inbox` and `projects` streams were not in `carry`'s list: the delete removes them in its transaction.
  The broker writes the one `project.deleted` audit row (with the name and the computer). A coordinator turn that
  is running is not stopped (the wire has no way to cancel a turn): it ends by itself and what it sends finds no
  project. On the Apple apps Archived opens as a sheet from Projects (iPhone), the iPad sidebar and the Mac sidebar,
  not as a pushed page. The web shell now follows the `projects` stream, so `project.removed` reaches every page; the
  web client names a removed project only after the stream's replay reached its head, and the Apple app only for a
  project it listed, so an old removal never toasts. The core exposes `removed_projects` and leaves the removed
  project's chat, threads, pull requests and Inbox rows out of every view. The tests are
  `TestEveryRefusalComesBeforeAnythingIsWritten` and the property test `TestARefusedDeleteChangesNothing`
  (`broker/internal/gateway/deletes`, integration), `TestDeletingAProjectAsksForStepUpFirst` (`gateway`, unit),
  `TestDeleteRefusesWhatIsNotAnArchivedProjectAndDeletesNothing` and `TestDeleteLeavesOtherProjectsWhole`
  (`project/projects`), not a `delete_test.go` in `broker/internal/server`; `archived.spec.ts` is under
  `apps/pwa/e2e/tests/projects/`.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Live thumbnails on cards (H1) | Build `Thread.desktop`; remove from the contract | Wait for [remote-desktop](../remote-desktop/README.md) | 60%: that project changes how screens are served | Wait for remote-desktop; not built here; the contract keeps it marked as waiting | The owner, 2026-12-10 |
| D2 | Limit switches (H5) | Wire them up; remove them | Remove; the [usage](../usage/README.md) design replaces them | 70%: usage designs a backup at a limit | Removed from the wire and the contract | The owner, 2026-12-10 |
| D3 | Project delete (H3) | Build with a step-up; archive only | Build with step-up | 65%: a small team will make test projects | Build `project.delete` behind a passkey step-up (Face ID with the device key on Apple), sending `project.removed`, and an Archived list in every app; the repository is not deleted | The owner, 2026-12-10 |
| D4 | ETAs and the machine frame (H11) | Build; take out of the design system | Take out | 70%: the broker has no estimate and no plan to make one | Removed from the design system and the contract | The owner, 2026-12-10 |
| D5 | Read marks per person (H10) | Now; with team workspaces | With [team-workspaces](../team-workspaces/README.md) | 80%: one person today | Later, with team-workspaces | The owner, 2026-12-10 |
| D6 | `Request.idem` and `Subscribe.detail` (H9) | Build idempotency and summaries; remove | Remove | 75%: nothing reads them and the Outbox can check echoes | Removed from the wire and the contract | The owner, 2026-12-10 |
| D7 | The steps list (H2) | Build in every app; leave | Build | 70%: the broker side is built | Build in every app: tapping a step shows the screen as it was | The owner, 2026-12-10 |
| D8 | Question notifications (H4) and PDF and video thumbnails (H12) | Build here; leave as gaps | Leave | 60%: each needs its own design work | Not built here; they stay designed and stay gaps | The owner, 2026-12-10 |
| D9 | Settings > Network and "Ask each time" (H6) | Build the screen and remove the switch; leave | Build and remove | 80%: the broker reads the setting; the switch decides nothing | Build Settings > Network in every app; remove "Ask each time" and its wire field (nothing else reads it) | The owner, 2026-12-10 |
| D10 | Onboarding's GitHub row (H7) | GitHub App only; keep the token | App only | 75%: projects need the App anyway | The GitHub App only; onboarding stores no `github_token` | The owner, 2026-12-10 |
| D11 | The coordinator's quiet line (H8) | Sign-in wording; leave | Sign-in wording | 90%: the contract retired "login" | Sign-in wording in `screens.rs` | The owner, 2026-12-10 |

## Out of scope

- Question notifications (H4), PDF and video thumbnails (H12), read marks per person (H10) and the live thumbnail
  (H1): each stays a gap with its owner.
- Adding hosts of your own to the listed hosts that "Only Listed Hosts" allows: not designed; the switch stays off by
  default.
- The `github_token` kind and the broker's Connect GitHub flow outside onboarding ([git-host-adapter](../git-host-adapter/README.md)).
- The web catching up with the Mac ([web-catches-up](../web-catches-up/README.md)), the Mac app's own rows
  ([apple-apps-finish](../apple-apps-finish/README.md)), Effort and model lists
  ([harness-adapters](../harness-adapters/README.md)).
