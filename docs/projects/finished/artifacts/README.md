# Artifacts

> Status, 2026-12-18: Finished. The owner approved the design on 2026-12-16 with the four recommended answers (D1 to
> D4) and the prototype's three layout picks (L1 to L3) and added D5 (only worker threads make artifacts); on
> 2026-12-17 asked for everything left in one change, tested once, and kept artifacts inside the project (D3): no
> public links. Built in PR 239, released as 1.12.0 and on the trial broker on 2026-12-18. Left open: the Artifacts
> gaps in `gaps.md` and the boards (coding checklist, F.2).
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
| Share | The project | An artifact never leaves its project (D3): only the project's people see it, in their apps |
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
- Phase 2 adds pinned libraries at `<host>/lib/` (below); no page loads anything from an outside host.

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

### Phase 2: kinds and comments

**Kinds.** Each typed kind is one JSON entry the agent writes (a table may be CSV), checked against its schema on
the worker and again at intake, and drawn natively from the core's view of it: SwiftUI on the Apple apps, React on
the web. A field the schema does not name is refused with the names it allows, so nothing an agent writes is
dropped unseen. An app that meets a field it does not know draws the rest.

| Kind | Entry | What it holds | Comments pin to |
| --- | --- | --- | --- |
| `deck` | `deck.json` | `slides`, 1 to 60, each with an `id` and any of `eyebrow`, `title`, `subtitle`, `text`, `points` (up to 8), `columns` (2 to 4 of `title`, `value`, `text`), `chart` (a chart, as below) and `image` (a picture in the folder) | A slide, by its `id` |
| `table` | `table.json`, else `table.csv` or the folder's only `.csv` | `title`, `caption`, `columns` (1 to 40: `label`, and `prefix`, `suffix`, `decimals` for numbers), `rows` (up to 5,000, one cell a column: text, a number, true or false, or null). A CSV's first line names the columns | A row, by its first cell |
| `chart` | `chart.json` | `type` (`bar`, `line`, `area`, `pie`), `title`, `caption`, `labels` (up to 200; a pie up to 12), `series` (1 to 6, a pie 1: `name`, `values`, one a label), `prefix`, `suffix`, `stacked` | The chart |
| `diagram` | `diagram.json` | `title`, `direction` (`down` or `right`), `nodes` (1 to 60: `id`, `label`, `shape` box, round or diamond), `edges` (up to 120: `from`, `to`, `label`). The core lays it out in layers, the same on every app | A box, by its `id` |
| `media` | `media.json`, else the folder's only picture, video or sound | `title`, `items` (1 to 50: `id`, `file`, `caption`); pictures are PNG, JPEG, GIF or WebP, video MP4, sound MP3, M4A or WAV | An item, by its `id` |
| `doc` | as in phase 1 | Markdown | A section, by its heading |
| `html` | as in phase 1 | A page | The page |

A chart's and a slide's numbers carry the series in the app's own grays (`chart-1` to `chart-6` in
`design/tokens.json`), so an artifact looks like the app on every screen.

**The version menu.** `ArtifactVersions` lists an artifact's versions, newest first, with each one's note, who made
it and when. On the iPhone the viewer's bottom bar holds Comment and the version (vN), which opens the list as a
sheet; on the Mac and the web the title opens it as a menu. An older version shows "Viewing v3 of 4 · Back to v4".

**Comments.** Comment turns the viewer to "Tap a slide to comment" (a row, a box, a section, an item, or the page);
the composer names what it pins to and sends it two ways: Just comment keeps a note for people; Send to the agent
also wakes the thread that made the artifact. A pin on the slide counts its comments, turns to a check when every
one sent to the agent is answered, and opens them with the agent's answers ("Addressed in v4"). A comment keeps the
version it was made on and follows its slide, row, box, section or item into newer versions; one whose anchor a
newer version no longer has stays on the page's pin.

- `ArtifactCommentPost` keeps the comment in the records (`artifact_comments`) and tells the apps
  (`artifact.comment` on the project's chat stream, one id a comment, so its answer replaces it).
- Sent to the agent, it is a message to the thread: its page shows "On Q4 plan · Slide 2: …" from the person, and
  the agent is told the comment's id, the version and what to do. At most 30 an hour an artifact go to the agent;
  past that the app says so and Just comment still works.
- The thread's tools: `artifact_comments {artifact}` lists the comments and their answers; `artifact_reply
  {comment, text}` answers one. An answer after a newer version says which version addressed it.

**Proposals, review and retract (D5 stays).** A thread that publishes a version of another thread's artifact makes a
proposal instead of being refused: its files are sealed, and the coordinator is told. The coordinator's
`artifact_review {proposal}` shows what it changes (the note, the files, the entry's diff); with `decision` accept it
becomes the next version if its base is still live, and with reject the thread is told the reason. Either way the
thread that proposed it hears the answer. `artifact_retract {artifact, reason}`, only on the person's word, takes an
artifact off every app: its records, comments, proposals and unshared blobs go, its folder is deleted through the
writer so git keeps its history, and `artifact.changed` with `retracted` tells the apps. Neither tool makes or
changes an artifact's content.

**Pinned libraries.** A page loads a library from its own host: `/lib/<package>@<version>/<file>` on the content
host, the only other path its CSP allows (`script-src`, `style-src` and `font-src`). The broker fetches each pinned
file once from the npm registry's CDN, keeps it only if its SHA-256 is the one compiled into the broker, and serves
it from its data folder; a broker that cannot fetch answers 503 and the page shows its own failure.

| Package | Files |
| --- | --- |
| `chart.js@4.6.3` | `dist/chart.umd.min.js` |
| `d3@7.9.2` | `dist/d3.min.js` |
| `three@0.187.0` | `build/three.module.min.js`, `build/three.core.js` |
| `mermaid@12.4.1` | `dist/mermaid.min.js` |
| `marked@18.4.2` | `lib/marked.umd.js` |
| `papaparse@5.7.2` | `papaparse.min.js` |
| `@tailwindcss/browser@4.3.5` | `dist/index.global.js` |

### Phase 4: live pages, edits and scripts

- **Live pages.** A page loads `/lib/bridge.js` and keeps rows by key through `bridge.rows` (`list`, `put`,
  `remove`, `watch`). It holds no token: the app that shows it answers each call with its own session for that
  artifact's rows alone, and a preview only reads. The rows are the artifact's (`artifact_rows` in the records), at
  most 1,000 of at most 8 KB of JSON; a change sends the artifact's record again with `rows_ms`, and every open page
  reads them again. The thread that made it changes them with `artifact_rows`.
- **Edits in the app.** Edit in the viewer opens the live version's file; Save makes the next version in the
  person's name (`ArtifactEdit`), refused when a newer version came in meanwhile. Media is not edited.
- **Scripts and schedules.** `daemon artifact publish|list|get|rows` calls the run's artifact tools over its socket
  (`DAEMON_SOCK`, `DAEMON_BIN`); a schedule's later run publishes the next version of what an earlier run made and
  takes it on.

The product page holds the details: [artifacts.md](../../../product/artifacts.md#live-pages).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Where do versions live? | Git through the writer; the blob store only; a pull request per publish | Git through the writer, a thread's own artifact accepted by rule | 75%: history and review in git, no new road into `.zeus/` | Git through the writer | Owner, 2026-12-16 |
| D2 | How do artifacts render? | Typed kinds native and html in a sandbox; html only, as Claude does | Typed kinds native, html sandboxed | 70%: native views follow the app's type and work offline; script runs only where it must | Typed native, html sandboxed | Owner, 2026-12-16 |
| D3 | Public links? | Allowed with an ask, one version, 30 days; nothing leaves the workspace | Allowed with an ask | 70%: sharing a result is the common case; the ask keeps a person on every link | None: artifacts stay in the project ("I don't need that. Only internally.") | Owner, 2026-12-17 |
| D4 | Libraries in html pages? | Pinned on the content host; Claude's CDN allowlist | Pinned on the content host | 80%: every outside host is a way out | Pinned on the content host | Owner, 2026-12-16 |
| D5 | Who makes artifacts? | Worker threads only; workers and the coordinator | Worker threads only | The owner's rule | Worker threads only, never the coordinator | Owner, 2026-12-16 |
| L1 | Where does the full list live? | See all under the row; an Artifacts tab | See all | 65%: the Overview keeps its tabs on every app | See all | Owner, 2026-12-16 |
| L2 | Where does the row sit? | On top of Threads; under Needs you | On top, as in Claude | 60% | On top | Owner, 2026-12-16 |
| L3 | Where does an artifact open on the Mac and the web? | The pane beside the chat; a window or tab of its own | The pane, with a button that fills the window | 65%: you talk about it while you read it | The pane | Owner, 2026-12-16 |

## Out of scope

- People with team workspaces as a sharing level: it waits for [team-workspaces](../../team-workspaces/README.md).
- Deleting an artifact from the apps: phase 2's `artifact_retract` is the coordinator's, on the person's word.
