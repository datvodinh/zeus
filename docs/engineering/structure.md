# Code structure

Where code goes, in every language, and the check that keeps it there. The top-level folders are in the
[repo map](../../AGENTS.md). This page is about what happens inside them.

Why a check and not review: each area had grown as a few very large files in one folder (one broker package with
every handler on one type, Swift files of up to 1,159 lines, a flat web app). Most code here is written by agents,
which add to the file they are already in unless something refuses, and review did not hold the shape. The same
holds for import direction: each language's own tool checks it (depguard, Oxlint, the Swift package manifest,
`cargo deny`), not a reviewer. A new top-level folder is a line on this page and in the check, in the same pull
request.

Each client owns its toolchain inside its own folder, so the root holds only what every language shares
(`product.json`, `mise.toml`), and the broker's stack (`compose.yaml`, `.env.example`, `volumes/`), which
Docker Compose and an operator look for there. `apps/shared/` is the Rust every client links, one Cargo workspace whose `.cargo/`,
`Cargo.lock` and `deny.toml` stay with it; the Tauri shell joins it from `apps/pwa/desktop`. `apps/pwa/` is one
pnpm workspace with the web app, its `@app/*` packages, the Tauri shell and the Playwright suite, and keeps its
lockfile, Oxlint and Biome config and `tsconfig.base.json`. `apps/landing/` and `tools/` are pnpm projects of their
own that extend that lint config. An Android app would arrive as `apps/android/` the same way.

## Rules

1. **Group by feature, not by kind.** A folder is named after what the product does (`inbox`, `threads`,
   `schedules`), not after what a file is (`screens`, `kit`, `lib`, `utils`). The feature names are the same in Go,
   Swift, TypeScript, Rust and proto: `chat`, `threads`, `inbox`, `projects`, `machines`, `schedules`, `desktops`,
   `files`, `memory`, `logins`, `agents`, `credentials`, `settings`, `onboarding`.
2. **One main thing per file.** A file is named after the one screen, component, handler or type it holds. A
   hand-written source file is at most **500 lines**. Small private helpers live beside what they help.
3. **Dependencies point one way.** App shell, then features, then shared code, then generated wire types. A feature
   never imports another feature: what two features share moves down a layer.
4. **A folder stays small.** At most **15 source files** directly in one folder, not counting test files
   (`*_test.go`, `*_test.rs`, `*.test.ts(x)`, `*.test.mjs`, `test_*.py`): a test sits beside the file it tests, so
   counting it would halve every folder. A folder never exists only to hold a placeholder: a package appears when
   its code does.
5. **Generated code is obvious.** It lives in a `gen/` folder or has `.gen.` in its file name. Nothing else, so one
   pattern covers lint excludes, diffs and reviews. Never edit it by hand (`mise run gen`).
6. **Tools enforce it.** `mise run structure` checks rules 2, 4 and 5 and the list of top-level folders; the
   linters check rule 3 (below). The pre-push hook runs the structure check and the linters.

## The check

`mise run structure` (`tools/structure/check.mjs`, also part of `mise run check`) fails on:

- a source file over 500 lines, or more than 15 source files in one folder;
- a folder whose only source file is `doc.go`;
- generated code outside `gen/` without `.gen.` in its name;
- a new top-level folder;
- a picture, video, font or archive outside the folders in [Media](#media).

Source files are `.go .swift .ts .tsx .mjs .rs .py .css .proto .sh`. Reference boards, fixtures, migrations and
queries are not counted.

`tools/structure/baseline.json` lists what was over the limits when the rules arrived (2026-11-28). An entry may
shrink or go, never grow or appear: a file on the list fails the check when it gets longer, so new code goes into a
new file in the right folder. When you bring something under a limit, run `mise run structure:update` and commit the
smaller baseline. Never add to it by hand. `warn_only` listed the areas whose move had not happened yet (there the
check only warned); it is empty now, so the Apple code is checked like the rest. The baseline is empty: the refactor below is done.

`mise install` points git at `.githooks/`, so every push runs the check (`mise run hooks` does the same by hand). It
takes well under a second.

## Layout per area

"Today" is what `main` holds. "Target" is where each area is going; the status table at the end says how far it is.
New code follows the target now: put a new file where it will live, even when its neighbours have not moved yet.

### Go

The Go code is four modules, one per place it runs or is shared, each with its own `go.mod` and its own
`mise run //<module>:check`. A module names its siblings with a `replace` directive to their folder.

| Module | Folder | What | Imports |
| --- | --- | --- | --- |
| `example.com/app/shared` | `shared/` | Wire types, the schema and its queries, the event log, the connected computers, the seam, `common` | nothing in the repo |
| `example.com/app/project` | `project/` | The project side: the work and its records. Run by the broker, and by the daemon of a computer that hosts a project | `shared` |
| `example.com/app/broker` | `broker/` | The broker: the control side, the edge and the wiring | `shared`, `project` |
| `example.com/app/worker/daemon` | `worker/daemon/` | The daemon, release signing and the harness adapters | `shared`, `project` |

The module graph is the boundary that matters most: the daemon cannot link broker code and the project side cannot
link either, because their modules do not require them.

Why: one module for everything (`services/`, until December 2026) held these boundaries only by depguard lists that each
new package had to join, and gave every program every dependency of every other. A module per place the code runs
(the server, the user's computer) makes the folder say where code runs, gives each its own dependencies and checks, and
turns a crossing into a build error. The project side is its own module rather than part of either program because
both run it.

The broker is laid out by role rather than flat: binaries in `cmd/`, the wiring in
`internal/server/`, the edge (sockets, relay, tunnels, the web app) in `internal/gateway/`, background passes in
`internal/worker/`, and the control-side features in `pkg/`. The daemon has no `internal/`: the root package is the
`Daemon` that joins the parts, each part is a package at the module root, and small helpers that are not a part of
their own (hardware facts, the keystore, the spool) are under `utils/`. Nothing else may import the daemon anyway,
since no other module requires it. `project/` and `shared/` have no `internal/` either, since other modules import
them.

Why: twenty packages side by side under `broker/internal/` and fifteen wiring files at the module root said nothing of
what each was for. A folder per role says it, and a new package has one obvious place.
Each feature is a package with its own `Service` type that owns its state and lock and takes what it needs (the store,
the event log, a way to reach machines) as small interfaces.

```
broker/                the broker
  cmd/broker/            main: flags, environment, health
  cmd/media/             the remote desktop's media process (pkg/media)
  internal/
    server/              the wiring: config, HTTP, housekeeping, phone pushes, host adapters
    gateway/             the app and daemon sockets, request routing, stream subscriptions
      workspaces/        the listeners, sign-in, one server.Server per workspace
      relay/  homes/  editor/  web/  apicheck/  deletes/  content/ (the artifact pages' content host)
    worker/              background passes
      standby/  backup/  late/  alive/ (the broker watches itself)
  pkg/                   the control side: who you are, your computers, your secrets
    auth/  pairing/  fleet/  vault/  lease/  credentials/  grants/  logins/  models/  push/  github/  githubapp/
    pushgate/  bucket/  s3relay/  userservice/  media/  certmanager/  remotedesktop/  snapshots/  machinesettings/
project/               the project side: the work and its records
  threads/     threads, placement, runs, checkpoints
  steps/       a thread's steps, made of what its agent does
  journals/    the project's copy of its agents' journals, what waits for them and what their calls came to
  sessions/    agent sessions: list, send, spawn, wait
  chat/        messages, the coordinator and what wakes it, project rows
  inbox/       approvals, questions
  schedules/   scheduler
  desktops/    desktops, screens, live view
  files/       files
  state/       the one writer of the project's .zeus/
  policy/  placement/  cronexpr/  blob/  carry/  assets/  late/
  memory/  projects/  forge/  nodes/  agents/
  artifacts/   what worker threads publish for people to read
  side/        the assembly: builds every project service and joins them; what runs the project side
shared/                what every module uses
  gen/protocolv1/  wire types (generated from proto/)
  db/          migrations/ (frozen)  control/  records/  broker/  queries/  gen/store/ (generated by sqlc)  dbtest/  pgval/
  eventlog/    the event log
  computers/   the connected computers, what each reported, which may host
  seam/        what the project side needs from the control side, as interfaces
  media/       the remote desktop's frame and control records
  common/      tunnel, relaytoken, sealbox, who, secrets, ...
worker/
  daemon/              the daemon: root package = Daemon (the facade), pairing, state, capability commands
    cmd/daemon/  cmd/release/  cmd/helper/ (the remote desktop's capture helper)
    link/          the broker connection every part shares: Call, HTTPClient, Life; linktest/ is a broker for the parts' tests
    workplace/     what an agent has on this computer: its folder, the project's files, sign-in, connections, desktop, tools, brief and checkpoints
    runner/  runenv/  coordinator/  logins/  records/  host/  update/  editor/  checkpoint/  egress/  sidecar/  hook/  mcp/
    desktops/      the desktops here and the real screen; holder/ has an agent's in a process of its own (`daemon desk`)
    doors/         what an agent's program reaches outside its folder: our tools and hooks, git's credentials, the network, its keys and values
    agents/        the agents that are here, threads' and coordinators': agent/ is an agent's journal and what to do next, disk/ keeps the journals
    keeper/        has a program of theirs in a process of its own (`daemon keep`), so that no daemon that ends takes it along; apart/ runs a process apart, with a folder and a socket of its own, and ends all that it started
    pushgate/  bucket/  remote/  capture/  snapshots/  settings/  setup/  artifacts/
    harness/       the harness interface (Adapter, Process, Lister), procgroup/, rpc/, proptest/, harnesstest/ (a made-up harness for tests)
      adapters/    the list of adapters (adapters.go) and each one: claudecode, codex, acp, computeruse, script
    utils/         again/ (tries again what the project side could not answer)  toolname/ (which of our tools a harness calls)  hardware/  keystore/  spool/
  sandbox/             the Python sandbox sidecar (not Go)
```

Every broker feature is its own package and `broker/internal/server` holds only the wiring:
config, HTTP, housekeeping, phone pushes and the host adapters of the control side (`agents_host.go`: credentials and
models; `fleet_host.go`: pairing and machines; `seam_host.go`: what the broker gives the project side). The host adapters
of the project side are in `project/side`, one file per area (`threads.go`: threads, forge, the hub, sessions
and chat; `projects.go`: projects and files). In the daemon, each part (`runner/`, `workplace/`, `desktops/`, `logins/`, `update/`, …) is a package at the module root; the root
package keeps pairing, state, the capability commands and the `Daemon` that joins the parts (development.md, Go design).

How a feature package is cut out (`schedules` is the model):

- `schedules.Service` holds the store, the pool, the event log and its own config. Its exported methods are what the
  broker calls: `Request`, `Tick`, `List`, `Set`, `Act`, `Runs`, `Decided`, `ThreadEnded`, `OfThread`, `Tool`.
- `schedules.Host` is the short list of things it needs from the rest of the broker (emit an event, start a thread,
  cancel a run, …). `side/schedules.go` implements it over the assembly (small adapters share a file with
  their area, see above). As more features move out, a
  host method ends up pointing at another feature's service instead of at `Server`.
- The project services are built in one place, `side.New`, and the broker embeds the result in `Server` (`s.Schedules`, `s.Memory`, `s.Files`); `features.go` builds the control services and the sockets around it.
- A feature keeps its own state under its own lock (`models` holds the running model probes, `desktops` who watches and drives each screen; they left `Server`). It may
  import `computers` for the connected computers, never another feature.
- Column helpers shared by every feature are in `db/pgval`. `e2e/go` is one test package per feature (`e2e/go/inbox`, `e2e/go/threads`, …) on the shared `stack/`,
so the tests for a feature are a folder; helpers more than one feature uses are in `e2e/go/kit`, and `webstack/` serves the web suite. `real/` drives the agents' own programs and `perf/` measures; both run only when they are asked for.

The packages are in two sides, so that the project side can move to the computer that hosts a project
and the broker can keep only the control side. The control side is in `broker/`; the project side is the `project`
module, which links no broker code, so the daemon can run it too:

| Side | Packages | What it is |
| --- | --- | --- |
| Control (`broker/pkg`) | `auth`, `pairing`, `fleet`, `vault`, `lease`, `credentials`, `grants`, `logins`, `models`, `push`, `github`, `githubapp`, `pushgate`, `bucket`, `s3relay`, `userservice`, `certmanager`, `remotedesktop`, `media` | Who you are, your computers, your secrets |
| Project (`project/`) | `side`, `chat`, `threads`, `sessions`, `inbox`, `policy`, `placement`, `schedules`, `cronexpr`, `memory`, `files`, `blob`, `carry`, `projects`, `forge`, `desktops`, `nodes`, `agents`, `artifacts`, `assets`, `state`, `late` | The work and its records |
| Edge (`broker/internal/gateway`, `broker/internal/worker`) | `gateway` with `workspaces`, `relay`, `homes`, `editor`, `web`, `apicheck`, `deletes`, `content`; `worker/standby`, `worker/backup`, `worker/late`, `worker/alive` | `workspaces` is the front of the broker: the listeners, sign-in, the list of workspaces and a `server.Server` for each. `alive` has the broker start over once it is stuck. `standby` keeps each project's copy on its standby computer current; `backup` keeps the sealed backup of each project that the broker stores and cannot read. The app and daemon sockets, which route to both sides; `homes`, the tunnels to the computers that run the project side on their own records, with the mirror it sends them, whose records hold what, and their streams (`common/tunnel` is the pairing of calls and replies both ends use; `gateway/route.go` sends each request to the right place); and the relay: an app's call passed to the computer that hosts a project, with a token that computer checks (`relay` imports only the control side) |
| Shared (`shared/`) | `gen`, `db`, `eventlog`, `computers`, `common`, `media`, `seam` (with `seam/remote`, the seam carried between two computers) | The schema and its queries, the event log, the connected computers and their facts, and the seam between the sides |

The control side never imports the project side (`control-no-project` in depguard; add each new broker package to
its list), and the project side and the shared packages cannot import broker or daemon code: their modules do not
require them.
The project side is one assembly, `side.Side`: `side.New` builds every project service and joins them, `Start` runs
the coordinator's loop and `Tick` its housekeeping. The daemon on a computer that hosts projects runs it on its
records database (`worker/daemon/host`). The broker builds it too (`features.go` builds the control services, then
the assembly, then the sockets) but never starts it: it answers only what names no project, your agents and rules,
the screens it shows, its GitHub App's repositories (`server/own.go`, the sockets' `Routed.Local`), and every request
about a project goes to that project's computer. The sockets reach it through one narrow interface, `gateway.Project`: `Request` answers an app's request when it is about
projects and their work, `FromMachine` a computer's, and it hears when an app or a computer comes or goes; every
other request stays in the gateway's own switch (sign-in, computers, secrets). That interface is what the relay
carries when the assembly runs on another computer. Besides the seam, the assembly asks its runner for `side.Control`:
the list of computers, a pairing decision, and a push to the owner's phones. What the project side takes
from the control side is written down in `shared/seam`, as interfaces the broker implements in process today and
the relay carries for a project on its computer, where a secret crosses only as a stand-in against a signed grant
(`shared/seam/remote/grant.go`, `broker/pkg/grants`): leases (`seam.Leases`), the coordinator host's device sign-in (`seam.Logins`), credentials
(`seam.Credentials`), model lists (`seam.Models`), the passkey step-up (`seam.StepUp`), which computer an HTTP
request comes from (`seam.Certs`) and GitHub (`seam.GitHub`). Who is asking is `common/who.Identity`, and the
connected computers are `computers.Online`.
What both the broker and the daemon must agree on to trust each other across the relay is in `shared/common`:
`relaytoken` (a token a computer checks) and `sealbox` (a message sealed for one computer's key).

Boundaries inside a module (`depguard` in `tools/lint/golangci.yml`): only `lease` imports `vault`; the harness
adapters never import the rest of the daemon (`harness-stays-neutral`); `placement`, `policy` and `cronexpr` are pure.
A feature package never imports another feature package (`features-stand-alone`: add each new package to its `files`
and `deny` lists), and only `broker/internal/server` imports them all.

### Apple (`apps/apple/`)

```
App/Sources/
  App/          App.swift, Root, Nav, ProjectTabs, sign-in; Mac/ holds the Mac window and scenes
  Features/
    Thread/     ThreadScreen.swift, ThreadHead.swift, PlanSteps.swift, ThreadInspector.swift, …
    Chat/  Inbox/  Projects/  Machines/  Schedules/  Agents/  Credentials/
    Files/  Desktops/  SignIn/  Onboarding/  Settings/  Agenda/
  Feed/         the transcript Chat and Thread share
  Common/       shared views that read the client
  Services/     Passkeys, Push, Dictation, LiveScreens, GlanceWriter
Shared/Sources/
  DesignSystem/ theme, cells, controls, chips, Mochi, text size
  ClientKit/  Wire/  CoreFFI/  Tokens/  Glance/
```

Today the screens are in `Features/`, one folder per feature and one screen or sheet per file (`Overview/` is a
folder of its own beside the ones above). `Kit/` is gone too: the transcript is `Feed/`, the theme and shared views are
`DesignSystem/`, and its feature pieces went to their features. `DesignSystem` is a target of the `Shared` package
that depends on `Tokens` only, so the manifest stops it importing `ClientKit`; every type the app uses from it is
`public`. Shared views that read the client (covers, faces, states, scenes, the toast) are `App/Sources/Common/`.
The app's frame (`App.swift`, root, navigation, sign-in, and the Mac window in `App/Mac/`) is `App/`, and what talks
to the system (passkeys, push, dictation, live screens, the widget snapshot) is `Services/`.

SwiftLint keeps the style: its defaults and a set of opt-in rules (no force unwraps, performance idioms, `Self` in
static references; `docs/engineering/development.md`, Lint and format), minus the rules that fight this code (short names, long
SwiftUI bodies, one closure after another), with lines up to 180 characters. `swift format` (`apps/apple/.swift-format`) sets the layout.
`mise run //apps/apple:lint` checks both on a Mac, and `mise run //apps/apple:format` rewrites the code to pass.

### Web (`apps/pwa/app/`, `apps/pwa/packages/ui/`)

```
apps/pwa/app/src/
  main.tsx
  app/          App.tsx (gate, shell, routes, sidebar, tab bar), app.css and its parts in styles/
  features/
    inbox/      index.ts, InboxScreen.tsx, ApprovalDetail.tsx, MessageDetail.tsx, RuleSheet.tsx, held.ts, words.ts
    agents/  chat/  credentials/  library/  machines/  onboarding/  projects/
    schedules/  search/  settings/  thread/  threads/
  feed/         the transcript chat and thread share, and the question panel
  components/   app-side parts more than one feature uses: chrome/, form/, thread/, machines/, credentials/, mochi/
  hooks/        useClient (useView, useLoad), useScreen, useModels, useAuth, useProjects, useNow, useWide, …
  lib/          router.ts, toast.ts, format.ts, names.ts
  assets/
apps/pwa/packages/ui/src/
  components/<group>/<Name>.tsx   one component per file; groups: basics, lists, cards, chat, code,
                                  inbox, screen, settings. index.ts lists what the package exports
  styles/*.css, styles/mac/*.css  the board kit in parts; native.css imports them in cascade order
  lib/cx.ts
```

Both have this shape. A screen, a detail pane and a sheet are each their own file in the feature's folder; words and
option lists a feature shares go in a small `.ts` file beside them. A new `@app/ui` component is a new file in its
group plus a line in `components/index.ts`; its classes go in the matching `styles/` part. `@app/ui` is
presentational and never imports `@app/client` (Oxlint).

Import rules (Oxlint, `apps/pwa/.oxlintrc.json`):

- A feature never imports another feature or `app/`. What two features share lives in `components/`, `hooks/` or
  `lib/` (`AddCredentialSheet`, `ApproveGroups`, `PairCommand`, `PhoneTabs`, `ThreadMiniCard`, `useStickToBottom`
  moved there for that reason).
- `components/`, `hooks/`, `lib/` and `feed/` never import a feature or `app/`.
- `app/` uses a feature only through its `index.ts`, which lists what the shell may use.

Oxlint lints the TypeScript and Biome formats it; the rule set, and the rules left off with their reasons, are in
[development.md](development.md) (Lint and format). Turn a rule back on in the pull request that fixes its
findings; do not add to the off list.

### Rust (`apps/shared/`)

Flat `apps/shared/`, one folder per crate, no nesting. A crate's `lib.rs` only declares modules and exports.
`client-core` is `core.rs`, `streams.rs`, `error.rs`, `fold.rs`, `screens.rs` (builds the views) and `view/` with one file
per screen (`chat.rs`, `thread.rs`, `inbox.rs`, `fleet.rs`). It keeps no UI, Tauri or platform dependencies.

### Proto (`proto/`)

One package, `protocol.v1`, one file per feature (`threads.proto`, `inbox.proto`, …) beside `common.proto`,
`events.proto` and `frames.proto`. Moving a message between files keeps it in the package, so nothing on the wire
changes; `apps/pwa/packages/protocol/src/index.ts` exports every generated file.

### Python (`worker/sandbox/`)

The standard `src/` layout with uv and ruff. No change.

### Media

The repo stays light: it holds no design pictures, screenshots, exported diagrams or review boards. Git keeps every
version of a binary file for good, so one screenshot pass costs megabytes that never go away.

- A diagram is a `mermaid` block in its Markdown page. GitHub draws it.
- A design or a board is HTML, React or CSS (`design/boards`), never an exported picture of one.
- Screenshots and review pictures from test runs are run output: they go to the run's artifact or the project files,
  not into a commit.
- A picture, video, font or archive is committed only where an app ships it or the README shows it:

| What | Where |
| --- | --- |
| Apple app and widget resources (Mochi loops and posters, app icon, avatars, fonts) | `apps/apple/*/Resources/` |
| Web app assets | `apps/pwa/app/src/assets/`, `apps/pwa/app/public/` |
| Landing page screens, films and mascot pictures | `apps/landing/public/` (the business page's own set in `public/business/`, the mascot in `public/glass/`) |
| Desktop app icons | `apps/pwa/desktop/src-tauri/icons/` |
| Pictures the README shows | `docs/readme/` |

The check fails on any `.png .jpg .gif .webp .svg .ico .icns .mov .mp4 .webm .pdf .zip .ttf .otf .woff` (and
similar) file anywhere else. Before adding one to an app, check that the app loads it.

### Generated code

| Kind | Where |
| --- | --- |
| Proto: Go, Rust, TypeScript, Swift | `shared/gen`, `apps/shared/protocol/src/gen`, `apps/pwa/packages/protocol/src/gen`, `apps/apple/Shared/Sources/Wire/gen` |
| Component and icon contracts | `*.gen.ts`, `*.gen.swift`, `*.gen.go` |
| sqlc | `shared/db/gen/store` |
| UniFFI bindings | `apps/apple/Shared/Sources/CoreFFI/gen` |
| Tokens | `apps/pwa/packages/tokens/tokens.gen.css`, `apps/apple/Shared/Sources/Tokens/Tokens.gen.swift` |

## Status

| Track | What | State |
| --- | --- | --- |
| 0 | This page, the structure check, the baseline and the pre-push hook | Done |
| A | Web: `@app/ui` per component, `apps/pwa/app` into features, Biome rules on | Done |
| B | Go: `db/`, one broker feature package at a time, daemon root, `e2e/go` per feature | `db/` done, stubs removed, `schedules`, `memory`, `files`, `logins`, `desktops`, `inbox`, `projects`, `agents`, `credentials` and `models`, `nodes` (capability nodes) and `forge` (git credentials, pull requests) moved out, `fleet` holds connected computers, pairing and installs. `steps` and `journals` hold what a thread keeps of its steps and of its agent's journal, and `threads` covers, checkpoints and the hub (`threads.Hub`: start, placement, runs, turns, moves, leases; it holds the feature services directly and reaches chat, sessions and the apps through its Host). `sessions` holds the session protocol (agent tools `sessions_*`, messages between threads, New Thread); like `threads` it sits above the features and uses the hub directly. `chat` holds messages (`chat.Messages`: reactions, edits, deletes, forwards, replies, thread tags) and the coordinator's side (`chat.Coordinator`: wake queue, the machine that runs each project's turns, its tools, the agents' tools that reach the chat, the daily brief). `gateway` holds the app socket (`gateway.App`: sessions, request routing, stream subscriptions) and the daemon socket (`gateway.Daemons`: hello, heartbeats, request routing); `fleet.Machines` manages computers for the apps (list, setup code, approve or remove, scope), your chat message and decision answers are in `chat`, thread detail and usage in `threads`. The root (`broker`, about 1,700 lines in 20 files) is the wiring: config, HTTP, housekeeping, settings, phone pushes and the host adapters. In the daemon, `coordinator` (the turns of the coordinators this machine hosts), `update` (self-update from a signed release) and `logins` (sign-ins run on the computer, the sign-ins found on it, model lists) and `desktops` (`desktops.Set`: the sandbox desktops and the real screen, live frames, your input) are their own packages with a Host; `runner` (`runner.Runner`) holds the agent runs: lifecycle (`run.go`), start and working folder (`start.go`), tool socket, asks and computer use (`tools.go`), holding a run for its sign-in (`login.go`), project files, checkpoints and the sandbox. No Go file is over the size limit any more: the broker's sign-in is split by provider (`auth/email.go`, `github.go`, `apple.go`, `stepup.go`) and each fake harness into `scenario.go`, `signin.go`, `turn.go` and `mcp.go`; the daemon root keeps only the wiring. `e2e/go` is one test package per feature with shared helpers in `kit/`; the packages run one after another (`-p 1`), as the single package did |
| C | Generated names to one rule, one proto file per feature, `client-core` per screen | `client-core` done: `view/` has one file per screen (`chat`, `thread`, `inbox`, `fleet`) and `screens.rs` builds them, `core.rs` holds the folded streams, `lib.rs` only declares and exports. The web tests keep their support code in `apps/pwa/e2e/support/` the screenshot specs in `tests/shots/` and the machine specs in `tests/machines/`. The proto split is done: `proto/protocol/v1/` has one file per feature and every language regenerates from it (Swift into `Shared/Sources/Wire/gen`). The last generated names follow the rule too: `tokens.gen.css`, `Tokens.gen.swift` and `CoreFFI/gen`. Done |
| D | Apple: feature folders, `DesignSystem` in `Shared`, SwiftLint and `swift format` | `Screens/` is gone: every screen is in `Features/<feature>/`, no screen file over the limit. `Kit/` is gone: `Feed/` and `DesignSystem/` hold it, no file over the limit. `Client` keeps the socket and requests in `Client.swift`, with its types, sign-ins, view models and live screens in `Client*.swift` extensions; the Apple tests have `AppCase.swift` and `PlanShotsTests.swift` out of the two long files. No Apple file is over the limit. `DesignSystem` is a target of `Shared`. `Shell/` is `App/` and `Support/` is `Services/`. SwiftLint checks the hand-written Swift (`apps/apple/.swiftlint.yml`, `mise run //apps/apple:lint`, or `apple.yml` with `-f lint=true`). The code is written with `swift format` (`apps/apple/.swift-format`, `mise run //apps/apple:format`), and the lint task checks that too |

A move is its own pull request: `git mv` and splits only, no behavior change, with the docs for the paths it moves and
a smaller baseline.
