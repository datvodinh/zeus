# Repo map

One repo for the broker, the daemon on every machine, and every app. The product name lives only in `product.json`;
code uses neutral names. Status: the broker, the daemon (with the
coordinator's turns), the web app and the iPhone, iPad and Mac apps are built, and `docs/engineering/gaps.md` lists what is not;
every module has unit and integration tests, and the end-to-end suites are in `e2e/`.

## Talking to the owner

How every agent writes to the owner: chat replies, reports and pull request descriptions.

- **Plain and simple words.** The owner is a senior developer: technical terms are fine, long explanations are not.
- **Short.** The answer first, then only what is needed to act on it. No long paragraphs.
- **Bullet points and tables** wherever they fit, instead of flat paragraphs.
- **A picture when it helps** (a flow, a structure, a timeline): a Mermaid diagram, never ASCII art.
- **Ask open questions directly,** with the question tool (`AskUserQuestion` in Claude Code), never as a line in a reply
  where it gets lost. Each question gives its context, so it reads on its own, and one clear recommendation.
- **Ask only when you are less than 80% sure of the answer you recommend.** Otherwise take that answer and say so.

## Building and testing a change

The owner's rules, for every agent and every change. Where another page or a habit says more, these win.

1. **Before the merge, only the builds, lint and quick tests:** `mise run verify` on Linux, and for the Apple apps
   `mise run verify:mac` on a Mac, in the background. When they pass, merge.
2. **Never for a change, not even a single one:** an end-to-end test, a UI test in a simulator, a run that takes pictures or
   films. And never a push or a run on GitHub to see a result.
3. **The end-to-end tests run once a day, at night, on `main`,** and nowhere else (`mise run daily --report`). Agents
   fix what that run finds under these same rules, and the next night's run shows whether the fix holds.
4. **To look at a change, use the built app by hand,** on a Mac in the background or in a simulator, never through an
   automated UI test. It holds up neither the merge nor the release: say in the pull request what you saw, or that
   nobody has looked yet.
5. **One pull request for one piece of work, and one release for all that is merged.** A release waits for the
   builds, lint and quick tests and nothing else. The owner's trial server gets every release. TestFlight gets a version only
   when the owner says so, for that version.

## Folders

| Folder | What | Tool |
| --- | --- | --- |
| `proto/` | Wire types, package `protocol.v1`. The only hand-written schema | Buf |
| `design/` | What every app shares of the design: `tokens.json`, `avatars.json`, `kinds.json`, `icons.json` | Style Dictionary |
| `broker/` | Go module: the broker (`cmd/broker`) and the media process (`cmd/media`, `pkg/media`, imports only `shared/`); wiring in `internal/server`, the edge in `internal/gateway`, background passes in `internal/worker`, control-side features in `pkg/` | go |
| `project/` | Go module: the project side (threads, chat, inbox, schedules, memory, files), run by the broker and by the daemon that hosts a project | go |
| `shared/` | Go module: what every Go module uses: wire types (`gen/`), `db` (migrations, queries), `eventlog`, `computers`, `seam`, `media`, `common` | go, sqlc, goose |
| `worker/` | What runs on a user's computer: `daemon/` (Go module: the daemon, release signing, harness adapters) and `sandbox/` (Python sidecar, stdio JSON-RPC over Cua, no keys) | go, uv |
| `apps/shared/` | The Rust every client app links, one Cargo workspace: `protocol`, `client-core`, `ffi` (UniFFI), `wasm`, `xtask` | Cargo |
| `apps/pwa/` | Every web client, one pnpm workspace: `app/` (web app and PWA, also the desktop frontend), `packages/` (`@app/protocol`, `@app/tokens`, `@app/client`, `@app/ui`), `desktop/` (Tauri 2 shell for Windows and Linux), `e2e/` (Playwright) | pnpm, Vite + React, Tauri |
| `apps/landing/` | The public landing page, a static site; its own pnpm project | Vite + React |
| `apps/apple/` | iPhone, iPad, Mac app + Widgets; `Shared` Swift package | Tuist |
| `compose.yaml`, `.env.example`, `volumes/` | The broker's stack, one for a laptop and a server: `mise run configure` writes `.env` and starts it; everything it keeps is under `volumes/` | Docker |
| `deploy/` | The stack's parts: `compose/` (one file a service, `https.yaml` for a domain), `openbao/`, `scripts/` (configure, doctor, clear-data), `docker/` (the broker's image and the web app's), `web/` (its nginx config) | Docker |
| `changes/` | What the next version will say: one file for each change a person would notice, turned into `CHANGELOG.md` by the release (`changes/README.md`) | |
| `tools/` | `affected` (the lanes of a change), `verify` (the tests before a push), `lint` (lint and format, every language), `structure` (structure check), `docs` (docs check, diagrams), `formal` (TLC over the checked models), `rename` (product.json), `publish` (public snapshot), `gen-icons` (what Glass wears and how it is drawn, and the icons of files), `testkit` (throwaway git repos for the tools' tests) | |
| `docs/` | Start at `docs/README.md`. `product/` and `engineering/` describe the system as it is now (`product/` in two layers, `agents/` and `infrastructure/`, beside the model, the apps and the design system; development, structure, CI, gaps); `projects/` is work in flight; `audits/`, `research/` and `releases/` are point in time | |

## Commands

```sh
mise install                 # every pinned tool
mise run gen                 # proto + tokens + the looks of Glass + Swift core bindings (commit the output)
mise run verify              # the builds and quick checks your change needs; run it before you push (--list shows them)
mise run daily --report      # what the daily run of every end-to-end test found last
mise run verify:github       # the Mac and Windows builds a release still needs (--start starts them once, for a release only)
mise run verify:mac          # on a Mac: builds the Apple apps and runs their quick checks; a release counts it
mise run release             # release everything merged since the last version (--check starts nothing)
mise run testflight          # upload a released version's iPhone app to TestFlight: only when the owner says so
mise run check               # lint, type-check, build and unit-test every lane, touched or not
mise run //broker:check      # one Go module (shared, project, broker, worker/daemon)
mise run test                # every unit and in-process integration test (also part of each //<lane>:check)
mise run integration         # the Go tests that need Postgres (starts the one in e2e/compose.yaml)
mise run e2e                 # every end-to-end test: only the daily run has them, never a change
mise run configure           # the broker stack: .env, volumes/, start, doctor (then up, down, logs, doctor)
mise run affected            # lanes your diff touches
mise run lint                # lint and format checks for every language; lint:fix rewrites (docs/engineering/development.md)
mise run structure           # file and folder size, generated names (also in the pre-push hook; docs/engineering/structure.md)
mise run docs                # docs check: links, text GitHub drops (docs:diagrams also parses every Mermaid block)
mise run changelog           # CHANGELOG.md and the files in changes/ (changelog:next prints what the next release says)
mise run //apps/apple:open   # macOS only: build core, generate Xcode project
mise run gen:verify          # fail if generated code is out of date
mise run structure:update    # drop fixed entries from tools/structure/baseline.json
mise run hooks               # use the repo's git hooks: quick checks on a commit, the tests on a push
mise run e2e:openapi         # the same under the OpenAPI check: the daily run has it, never a change
mise run perf                # speed tests, only when the owner asks for numbers (docs/engineering/performance.md)
mise run e2e:real            # the agents' own CLIs on your sign-ins, only when the owner asks (docs/engineering/testing.md)
mise run formal              # TLC over the checked models in docs/engineering/formal
mise run clear-data          # stop the stack and move volumes/ to volumes/_backups/
mise run downloads           # build the daemons machines download into volumes/broker/downloads
mise run publish:check       # what going public would publish: tree, history, authors; changes nothing
mise run rename              # apply product.json across the repo
```

## Rules

- Wire types change only in `proto/`, then `mise run gen`. A plain HTTP route outside the sockets changes its OpenAPI
  spec in `proto/openapi/` in the same pull request: every e2e broker checks itself and its clients against it
  (`docs/engineering/openapi.md`). Never hand-edit `shared/gen`, `apps/shared/protocol/src/gen`,
  `apps/pwa/packages/protocol/src/gen`, `apps/pwa/packages/tokens/tokens.gen.css`, `*.gen.ts`, `*.gen.swift`, `Shared/Sources/CoreFFI/gen` or `shared/db/gen/store`.
- A contract change is one pull request: edit `proto/` or `design/`, run gen, update every platform.
- Import boundaries are enforced by depguard and Oxlint. Only `lease` imports `vault`; harness adapters never
  import broker or daemon code; `@app/ui` never imports `@app/client`; in `apps/pwa/app` a feature never imports
  another feature and the shell uses a feature only through its `index.ts`.
- Structure (`docs/engineering/structure.md`): group code by feature, one main thing per file, at most 500 lines a file
  and 15 source files a folder. New code goes where the target layout puts it, in a new file: a file on
  `tools/structure/baseline.json` may shrink but never grow. Never add to the baseline by hand.
- No design pictures, screenshots or exported diagrams in the repo: diagrams are Mermaid, designs are HTML, and media
  lives only where an app ships it or in `docs/readme/` for the README (`docs/engineering/structure.md`, Media; the check enforces it).
- Lint and format (`docs/engineering/development.md`): every language has a formatter and a strict linter, and the git hooks
  refuse a commit or push that breaks them (`mise run lint`, `mise run lint:fix`). Fix a finding; silence one only on
  its own line with the reason, and never switch a rule off to get a change through.
- Comments (`docs/engineering/development.md`, Comments): only the why the code cannot say, at most 3 lines in a row,
  none in JSX markup, none narrating the change. Docs are English. The `comments` lint lane checks the lines you add.
- No secrets in the repo. Apple signing and App Store Connect keys come from environment variables only.
- Each top folder has a short AGENTS.md with its own commands: read it before you change that folder. `CLAUDE.md` is
  only a link to this file.
- A change file ships with the change: what a person using an app or running a broker would notice adds one file,
  `changes/<a-few-words>.<fix|feature|breaking>.md`, with plain lines under the parts it changes
  (`changes/README.md`). Never edit `CHANGELOG.md` or a version number by hand: the release writes both.
- One pull request for one piece of work, and one release for many (`docs/engineering/development.md`, Releases).
  Merging releases nothing. When the work in flight is merged, `mise run release` puts all of it out as one version;
  never release after each merge.
- Docs ship with the change, in the same pull request: every doc the change makes wrong is fixed in it, never later.
  That is the page in `docs/product/` or `docs/engineering/` that describes the behavior, `docs/engineering/gaps.md`
  when you open or close a gap, the layout in `docs/engineering/structure.md` when you add or remove a package, and
  any README or AGENTS.md that names what changed. Before you push, search the docs for what the old behavior was
  called. Those docs are always current. Drafts, plans and measurements of work in flight stay in
  `docs/projects/<name>/` (`docs/projects/framework.md`).
- A decision has no file of its own: what was decided and why goes in the page it governs (the system's in
  `docs/product/infrastructure/README.md`, Why it is built this way; the repo's in `development.md` or `structure.md`). When it
  changes, rewrite that page; git keeps what it said before.
- Never edit an existing file in `docs/audits/` or `docs/projects/finished/`: they are point in time and the pre-commit
  hook refuses it. A correction is a new dated audit; a finished project is reopened by moving it back out.
- Tests (`docs/engineering/testing.md`): a change ships with its tests, written first. Start at the flow: an
  end-to-end test (`e2e/go`, `apps/pwa/e2e`, `e2e/apple`) for what a person or a machine reaches, which you write and do
  not run: the daily run is the first to run it. A unit test beside
  the code only for what no flow shows (an error path, a table of inputs, a rule about timing or limits, the security
  packages), an integration test only where no flow crosses (`*_integration_test.go` behind the `integration` tag
  when it needs Postgres), one test per behavior, and a bug fix also ships a property test for the rule it restored
  (`*_prop_test.go`, `docs/engineering/property-tests.md`).
- Everything Linux can test is tested here, never on GitHub (`docs/engineering/ci.md`). The pre-commit hook runs the
  fast linters and the pre-push hook the builds, lint, unit and database tests the change needs, and refuses the push
  when one fails. Run `mise run verify` first, in the background: it remembers what passed, and the push after it takes
  seconds. Never use `--no-verify`.
- What passed is remembered for each group of tests, a mise task with its `sources` (`docs/engineering/ci.md`, What is
  remembered). When a test starts to read files of another folder, add that folder to them: a change there is skipped
  otherwise. A new package with tests in `e2e/go` or for Postgres in `project/` gets its line in the folder's `mise.toml`.
- GitHub is only for the daily run and the release. No push or pull request starts a run, and neither do you for a
  change. A release may need one for the Windows builds, or for the Apple apps when no Mac is at hand: one run for
  everything in it (`mise run verify:github --start`), after `mise run verify` passed.
- TestFlight is by hand: no merge and no release uploads the iPhone app, and a finished release is no reason to run
  `mise run testflight`.
