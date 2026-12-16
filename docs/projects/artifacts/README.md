# Artifacts

> Status, 2026-12-16: In execution. The owner approved the design on 2026-12-16 with the four recommended answers
> (D1 to D4) and the prototype's three layout picks (L1 to L3), added D5 (only worker threads make artifacts), and
> asked for it built in four phases, each its own pull request. Phase 1 (publish and view) is built in PR 239 and
> merges once its checks and the Apple tests pass.
> Scope: `proto/`, the project side, the broker, the daemon, the Rust core, the web app, the Apple apps; migrations
> in the records database.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md). Prototype: [prototype/index.html](prototype/index.html).

| Doc | What it holds |
| --- | --- |
| This README | The findings, the design and every decision |
| [plan.md](plan.md) | Constraints, phases, the test design, the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [prototype/](prototype/index.html) | The clickable iPhone, Mac, web and public-link screens |

## Why

The owner, 2026-12-15: an agent's result that people look at (a plan, a report, a page you click through) should be
an artifact any agent can publish and every app can show, as in Claude projects, without giving up what Zeus keeps:
one writer per project, secrets an agent never shows, and no page that can reach the network or the person's
session. Today a worker's result is a pull request or a link (`report_output`), and a document is a file in the
project's files, so nothing an agent makes is shown as what it is.

## Findings

Read from main at `08a476e1` and again at `6d17862d` with the single-writer branch (PR 237).

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| A1 | A worker's result is a pull request or a link; a file as a result is refused | `project/chat/agenttools.go` `report_output` | A report or a page an agent makes has nowhere to be shown |
| A2 | Claude Code runs disallow only `AskUserQuestion`, so its own artifact tools could publish to claude.ai on the worker's account | `worker/daemon/harness/adapters/claudecode/claudecode.go` | A page with the project's data could leave the workspace under an account Zeus does not control |
| A3 | Nothing checks what an agent publishes: in an outside test of Claude's artifacts, 10 of 85 prompt-injection trials ended with `.env.local` values on a page | Pluto Security's test, the proposal page of 2026-12-15 | Publishing needs the same secret checks as a checkpoint |
| A4 | The broker answers every app response with `X-Frame-Options: DENY` and keeps no project records; a project's bytes are on its computer and reach the apps through `homes.Pass` | `broker/internal/gateway/workspaces/host.go` `securityHeaders`, `broker/internal/server/passed.go` | A page must be served by the broker from the computer's bytes, with headers of its own |
| A5 | The broker already serves a second origin for editors (`-editor-url`) beside the app on one listener | `broker/internal/gateway/workspaces/editor.go` | A content host is the same shape |
| A6 | The single writer (PR 237) commits `.zeus/` and holds every commit it did not make for a person, with an importer per folder | `project/state/state.go`, `project/state/watch.go` | Artifacts keep their source in git through the writer, with no new road into `.zeus/` |

## Design

```mermaid
flowchart LR
  A[Worker run, any harness] -->|artifact_publish| D[Daemon: folder, kind, size, the run's values, secret patterns]
  D -->|tar bundle| B[Broker: every connector value of the workspace]
  B --> H[Project's computer: schema, owner, base version]
  H --> R[(Records: index, versions)]
  H --> S[(Blob store: one sealed blob a file)]
  H --> W[Writer: .zeus/artifacts/name/]
  H -->|artifact.changed| Apps[iPhone, Mac, web]
  Apps -->|doc: native| V1[Markdown views]
  Apps -->|html: a token| C[Content host: CSP sandbox, no network]
```

### Publishing

1. **Only worker threads publish (D5).** `artifact_publish`, `artifact_get` and `artifact_list` are tools of the
   worker's agent server, for every harness. The coordinator has none of them: it attaches an artifact a thread
   published to its chat message (`post_message` `artifacts`), and never makes or changes one.
2. **One call.** `artifact_publish {path, kind, title, artifact?, base?, note?}` takes a folder (or one file) in the
   run's folder. A new artifact is named from the folder (`artifacts/q4-plan` is `q4-plan`) or the title. The next
   version names `artifact` and the `base` version it was built on; a base that is not the live version is refused
   with `stale_base: live is v3 (note)`, and the agent gets the live one with `artifact_get` and publishes again.
3. **Kinds.** Phase 1: `doc` (Markdown, its entry `index.md` or the folder's only `.md`) and `html` (its entry
   `index.html`, with its own scripts, styles and pictures). Phase 2 adds `deck`, `table`, `chart`, `diagram` and
   `media`, each a schema the apps draw natively.
4. **The owner rule.** A thread publishes new versions of its own artifacts only (accepted by rule). Another
   thread's artifact is refused in phase 1, with the owner's title in the error; phase 2 adds the coordinator's
   review of such a proposal.
5. **Versions.** Every publish is a version with a one-line note. The records keep the index (`artifacts`) and each
   version's files (`artifact_versions`: path, SHA-256, size, type); each file's bytes are one sealed blob of the
   project (`art-<sha256>`), so a version never changes and an unchanged file costs nothing. The writer keeps the
   source in `.zeus/artifacts/<name>/`: `artifact.yaml` (kind, title, version, thread, entry, note) and every text
   file under 5 MB with no secret; any other file is a `<file>.ref.yaml` naming its SHA-256 and size. A project with
   no repository keeps the records only. A change to that folder on the branch is held for the person, as every
   outside commit is; kept, it becomes the next version, made by the person.

### The four gates

| Gate | Where | What it checks |
| --- | --- | --- |
| Publish | The worker's daemon | Every file inside the run's folder, no link out of it, no secret's file name (`.env`, keys); the kind's entry; at most 16 MB and 200 files; the run's own connector values, exact, and the secret patterns. A refusal names the file and line, never the value |
| Intake | The broker, then the project's computer | The broker matches every connector value of the workspace, exact; the computer checks the paths, sizes, kind and patterns again (nothing the worker says is trusted), the owner and the base, and stamps the owner from the run, never from the request |
| Share | A person | Phase 3: a public link asks an owner or approver, checks for secrets again, pins one version, ends after 30 days, and can be stopped |
| View | Every app | A doc is drawn natively and runs nothing. An html page runs only on the content host, in a sandbox, with a strip of the app's own above it ("Made by an agent · runs offline") |

### Showing an html page

- The app asks the broker for a short-lived address (`GET /v1/artifacts/{project}/{name}/open?version=`). The broker
  checks that the project is the person's and signs a token naming the workspace, the project, the artifact, the
  version and an expiry of one hour with a key of the workspace's that never leaves the broker's memory.
- `GET /c/{token}/{path}` on the content host checks the token and passes the file to the project's computer, then
  answers with headers no page can change:
  `Content-Security-Policy: sandbox allow-scripts; default-src 'none'; script-src <bundle> 'unsafe-inline' blob:;
  style-src <bundle> 'unsafe-inline'; img-src <bundle> data: blob:; media-src <bundle> data: blob:; font-src
  <bundle> data:; connect-src <bundle>; form-action 'none'; frame-src 'none'; object-src 'none'; base-uri 'none';
  frame-ancestors <app>`, with `Permissions-Policy` off for the camera, microphone, location, clipboard reads and
  payments, `Referrer-Policy: no-referrer` and `X-Robots-Tag: none`. `<bundle>` is `<host>/c/<token>/`: one
  version's files and nothing else.
- The content host is its own host name when the broker has `-content-url` (as `-editor-url`), else the app's own,
  under `/c/`. Either way the page has an opaque origin (`sandbox` without `allow-same-origin`): no cookies, no
  storage of the app's, no service worker, no request to the app's API (`connect-src`).
- The web app shows it in `<iframe sandbox="allow-scripts">`; the Apple apps in a `WKWebView` with a data store of
  its own that is never kept, which cancels every navigation off the bundle and opens no window.
- What stays open on the web: a page can navigate its own frame to another address with what it has. The Apple apps
  refuse that navigation; on the web it is the residual risk, as in Claude, and the banner says the page was made by
  an agent.
- Phase 2 adds pinned libraries at `<host>/lib/`; no page loads anything from an outside host.

### In the apps (the prototype)

- **Overview, Threads.** "Artifacts · N" leads the tab, newest first, each a live preview of its latest version
  (a doc's first lines, an html page drawn once and kept as a picture), with a dot for a version you have not
  opened; the heading folds the row, See all opens the grid of every artifact (L1, L2).
- **Thread rows** carry a chip for each artifact the thread made: the chip opens the artifact, the row the thread.
- **Chat.** The coordinator's message that reports an artifact carries its card, naming the version; a thread's page
  shows the same card where it published.
- **Viewer.** The title, then a line with the version, the thread that made it (which opens the thread) and when.
  A doc is drawn with the app's own Markdown; an html page in the sandbox, under the app's strip, whose ⓘ says what
  the sandbox blocks. A newer version while open shows "Updated to vN · Show". On the iPhone it is a page of its
  own; on the Mac and the web it opens in the pane beside the chat (L3), with a button that fills the window.

### Later phases

- **Phase 2, kinds and comments:** `deck`, `table`, `chart`, `diagram`, `media` drawn natively; the version menu
  ("Viewing v3 of 4"); comments pinned to a block, slide, row or box that wake the thread that made it, which
  answers with `artifact_comments` and `artifact_reply` and publishes the change (30 an hour per artifact); the
  coordinator's `artifact_review` for another thread's proposal and `artifact_retract`; pinned libraries.
- **Phase 3, links:** `artifact_share {artifact, to: "public"}` asks in the Inbox and the chat with the page attached;
  Share in the viewer for a person; a link shows one version, read only, no sign-in, no comments, not indexed, ends
  after 30 days and stops on demand; moving it to a newer version asks again. The broker keeps hashed link tokens
  in its own Postgres (`artifact_shares`) and a copy of the shared version, so a link works while the computer is off.
- **Phase 4, live pages:** a bridge that reads and writes the project's data rows with no token in the page, edits
  in the app, and schedules that republish through `daemon artifact`.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Where do versions live? | Git through the writer; the blob store only; a pull request per publish | Git through the writer, a thread's own artifact accepted by rule | 75%: history and review in git, no new road into `.zeus/` | Git through the writer | Owner, 2026-12-16 |
| D2 | How do artifacts render? | Typed kinds native and html in a sandbox; html only, as Claude does | Typed kinds native, html sandboxed | 70%: native views follow the app's type and work offline; script runs only where it must | Typed native, html sandboxed | Owner, 2026-12-16 |
| D3 | Public links? | Allowed with an ask, one version, 30 days; nothing leaves the workspace | Allowed with an ask | 70%: sharing a result is the common case; the ask keeps a person on every link | Allowed with an ask | Owner, 2026-12-16 |
| D4 | Libraries in html pages? | Pinned on the content host; Claude's CDN allowlist | Pinned on the content host | 80%: every outside host is a way out | Pinned on the content host | Owner, 2026-12-16 |
| D5 | Who makes artifacts? | Worker threads only; workers and the coordinator | Worker threads only | The owner's rule | Worker threads only, never the coordinator | Owner, 2026-12-16 |
| L1 | Where does the full list live? | See all under the row; an Artifacts tab | See all | 65%: the Overview keeps its tabs on every app | See all | Owner, 2026-12-16 |
| L2 | Where does the row sit? | On top of Threads; under Needs you | On top, as in Claude | 60% | On top | Owner, 2026-12-16 |
| L3 | Where does an artifact open on the Mac and the web? | The pane beside the chat; a window or tab of its own | The pane, with a button that fills the window | 65%: you talk about it while you read it | The pane | Owner, 2026-12-16 |

## Out of scope

- People with team workspaces as a sharing level: it waits for [team-workspaces](../team-workspaces/README.md).
- Deleting an artifact from the apps: phase 2's `artifact_retract` is the coordinator's, on the person's word.
