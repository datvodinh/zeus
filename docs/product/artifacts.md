# Artifacts

What a worker thread makes for people to look at: a plan, a report, a page you click through. A thread publishes it,
every app shows it, and nothing in it can reach the network or your session. Phases 1 and 2 of
[the artifacts project](../projects/artifacts/README.md) are built: seven kinds, versions to look back through,
comments that wake the thread that made the artifact, proposals the coordinator reviews, pinned libraries for pages,
the four gates and the viewer, private to the project. Public links and live pages are later phases
([gaps.md](../engineering/gaps.md#artifacts)).

```mermaid
flowchart LR
  A[Worker run] -->|artifact_publish| D[Daemon: the publish gate]
  D -->|tar of the version| B[Broker: every connector value of the workspace]
  B --> H[Project's computer: checked again, owner, base]
  H --> R[(Records: artifacts, artifact_versions)]
  H --> S[(Blobs: one sealed blob a file)]
  H --> W[Writer: .zeus/artifacts/name/]
  H -->|artifact.changed| Apps[iPhone, iPad, Mac, web]
  Apps -->|doc and the typed kinds| V1[Drawn by the app]
  Apps -->|html: a signed address| C[Content host: sandbox, no network]
```

## Publishing

- **Only worker threads make artifacts.** `artifact_publish`, `artifact_get`, `artifact_list`, `artifact_comments`
  and `artifact_reply` are tools of the worker's agent server (`worker/daemon/mcp/tools.go`), for every harness. The
  coordinator has none of them: it shows an artifact a thread published as a card under its message (`post_message`
  `artifacts`, names only; an unknown name posts nothing and says so), starts a thread when something should be made,
  and decides proposals and retracts with `artifact_review` and `artifact_retract`, which never make or change one. Claude Code's own artifact tools
  (`Artifact`, `ArtifactComments`, `ArtifactData`, `ArtifactCheck`) are off in every run, so nothing is published to
  claude.ai on the account a computer signed in with ([agents.md](agents/agents.md#worker-sessions)).
- **One call.** `artifact_publish {path, kind, title, artifact?, base?, note?}` takes a folder of the run's folder,
  or one file. The brief says to draft under `artifacts/<name>/`, which git leaves out of the worktree's commits. A
  new artifact needs a title and is named from the folder, else the title (`artifacts/q4-plan` is `q4-plan`), the
  first free name in the project (`q4-plan-2` when it is taken). Its next version names `artifact` and the `base`
  version the change was made from: a base that is no longer live is refused with the live version and its note,
  and `artifact_get` puts the live one in the run's folder to start again.
- **Owners.** Only the thread that made an artifact publishes its versions; another thread's version is a proposal
  the coordinator reviews ([Proposals, review and retract](#proposals-review-and-retract)).
- **Limits.** A version is at most 200 files and 16 MB together; an artifact takes at most 30 versions an hour; a
  project keeps at most 2 GB of versions. A title is at most 120 characters, a note 200.

## Kinds

Each kind has one entry file in the folder. A typed kind's entry is JSON the agent writes (a table may be CSV), checked
against its schema on the worker and again at intake (`shared/common/artifact`): a field the schema does not name is
refused with the names it allows, and every refusal names the field and what it takes, so nothing an agent writes is
dropped unseen. The core reads each version once into the view every app draws natively (`kinds` in `client-core`):
SwiftUI on the Apple apps, React on the web.

| Kind | Entry | What it holds | Comments pin to |
| --- | --- | --- | --- |
| `doc` | `index.md`, else the folder's only `.md` | Markdown | A section, by its heading |
| `html` | `index.html` | A page with its own scripts, styles and pictures, which runs with no network | The page |
| `deck` | `deck.json` | `slides`, 1 to 60, each with an `id` and any of `eyebrow`, `title`, `subtitle`, `text`, `points` (up to 8), `columns` (2 to 4 of `title`, `value`, `text`), `chart` (a chart, as below) and `image` (a picture in the folder) | A slide, by its `id` |
| `table` | `table.json`, else `table.csv` or the folder's only `.csv` | `title`, `caption`, `columns` (1 to 40: `label`, and `prefix`, `suffix`, `decimals` for numbers), `rows` (up to 5,000, one cell a column: text, a number, true or false, or null). A CSV's first line names the columns | A row, by its first cell |
| `chart` | `chart.json` | `type` (`bar`, `line`, `area`, `pie`), `title`, `caption`, `labels` (up to 200; a pie up to 12), `series` (1 to 6, a pie 1: `name`, `values`, one a label), `prefix`, `suffix`, `stacked` | The chart |
| `diagram` | `diagram.json` | `title`, `direction` (`down` or `right`), `nodes` (1 to 60: `id`, `label`, `shape` box, round or diamond), `edges` (up to 120: `from`, `to`, `label`). The core lays it out in layers, the same on every app, with no box over another | A box, by its `id` |
| `media` | `media.json`, else the folder's only picture, video or sound | `title`, `items` (1 to 50: `id`, `file`, `caption`); pictures are PNG, JPEG, GIF or WebP, video MP4, sound MP3, M4A or WAV | An item, by its `id` |

A chart's series, on its own or on a slide, take the app's own grays (`chart-1` to `chart-6` in `design/tokens.json`),
so an artifact looks like the app on every screen. An app that meets a field it does not know draws the rest.

## The four gates

| Gate | Where | What it checks |
| --- | --- | --- |
| Publish | The worker's daemon (`worker/daemon/artifacts`) | Every file inside the run's folder (hidden files left out), no link out of it, no secret's file name (`.env`, keys); the kind's entry; the limits; the run's own connector values, exact, and the secret patterns. A refusal names the file and line, never the value, and nothing has left the computer |
| Intake | The broker, then the project's computer | The broker matches every connector value of the workspace, exact, in every file. The computer reads nothing the worker says on trust: it checks the paths, sizes, kind and patterns again, the owner and the base, and stamps the thread from the run's certificate |
| View | Every app | A doc is drawn by the app and runs nothing. An html page runs only on the content host, under headers no page can change |
| Share | A person | Phase 3: a public link asks first. Until then an artifact never leaves the project |

## Versions and where they live

Every publish is a version with a one-line note, and a version never changes. On the project's computer the records
keep the index (`artifacts`) and each version's files (`artifact_versions`: path, SHA-256, size, type); each file's
bytes are one sealed blob of the project (`art-<sha256>`), so an unchanged file costs nothing
([storage.md](infrastructure/storage.md)). The writer keeps the source in the project's repository at
`.zeus/artifacts/<name>/`: `artifact.yaml` (kind, title, version, thread, entry, note), every text file under 5 MB with
no secret as it is, and a `<file>.ref.yaml` naming the SHA-256 and size of any other. A change a person makes to that
folder on the branch is held like any outside commit, and once kept it is the next version, by that person. A project
with no repository keeps the records and blobs only.

`ArtifactVersions {project, name}` lists an artifact's versions, newest first, each with its note, kind, entry, the
thread that made it and when (`ArtifactVersionList`); the viewer opens an older one from that list.

`artifact.changed {artifact}` carries the live version's record (`Artifact`: name, kind, title, version, note,
thread, entry, size, times, and a doc's first lines): on `chat:<project>` with id `art:<name>`, one row an artifact,
and on the thread that published it with id `art:<name>@<version>`, where the thread's page shows the card. A chat
message carries `artifacts` (`ArtifactRef {name, version, title, kind}`), the version it reports.

| Route | What it does |
| --- | --- |
| `GET /v1/artifacts/{project}/{name}/raw?version=&path=` | One file of a version, the entry when `path` is empty, from the project's computer: what a doc, a typed kind's entry and their pictures are read from. It answers `Range` requests, which a video or a sound needs to play. It is `nosniff`, and never runs as a page on the app's address |
| `GET /v1/artifacts/{project}/{name}/open?version=` | An address for one version's files on the content host, signed for an hour: `{url, expires_ms}` |
| `/v1/artifacts/{run}`, `/files` and `/comments` on the daemon's API | `artifact_list`, `artifact_publish` (a tar of the version), `artifact_get`, `artifact_comments` and `artifact_reply`, under the run's certificate ([openapi.md](../engineering/openapi.md)) |

## Comments

A person comments on a part of a version: a slide, a row, a box, a section, an item, or the whole artifact.
`ArtifactCommentPost {project, name, version, anchor, label, text, to_agent}` keeps it in the records
(`artifact_comments`, at most 2,000 characters) and tells the apps: `artifact.comment` on `chat:<project>` with id
`cm:<id>`, so an answer to it replaces it. Its anchor is `slide:<id>`, `row:<first cell>`, `node:<id>`,
`section:<the heading's slug>`, `item:<id>`, or empty for the whole artifact.

- **Just comment** keeps a note for people. **Send to the agent** also wakes the thread that made the artifact: its
  page shows "On Q4 plan · Revenue: …" from the person, and the agent's turn names the comment's id, the version and
  what to do. At most 30 comments an hour an artifact go to its thread; past that the app says so, and Just comment
  still works.
- **The thread** lists the comments and their answers with `artifact_comments {artifact}`, publishes the change, and
  answers with `artifact_reply {comment, text}`. Only the thread that made the artifact answers its comments; an answer
  given after a newer version says which version addressed it ("Addressed in v4").
- **Pins.** A comment keeps the version it was made on and follows its part into newer versions; one whose part a newer
  version no longer has moves to the whole artifact's pin. A pin counts its part's comments and turns to a check when
  every one sent to the agent is answered (`artifactComments` in the core gives each part's pin).

## Proposals, review and retract

A thread that publishes a version of another thread's artifact makes a proposal (`artifact_proposals`): its files are
sealed, at most five wait for an artifact, and the coordinator gets the wake `artifact.proposal` naming it. The
coordinator's `artifact_review {proposal, action}` shows it (the note, the files added, changed and removed, and the
entry's diff against the live version), accepts it, which makes it the next version as the proposing thread made it,
or rejects it with a `note`. One made from a version that is no longer live is never accepted: the thread is asked to
make its change again on the live one. The proposing thread hears the answer either way.

`artifact_retract {artifact, reason}`, only on your word, takes an artifact off every app: its records, comments,
proposals and the blobs no other artifact shares go, `artifact.changed` with `retracted` tells the apps, and the writer
deletes its folder from the repository, a file a commit, each named `Retract <title>`, so git keeps its history.

## Pinned libraries

A page loads a library only from its own host: `/lib/<package>@<version>/<file>` on the content host, the one other
address its policy allows for scripts, styles and fonts. The broker fetches each pinned file the first time a page
asks for it, from the npm registry's CDN (`-lib-source`, [run-a-broker.md](infrastructure/run-a-broker.md#broker)),
keeps it in its data folder (`lib/`) only when its SHA-256 is the one compiled into the broker
(`shared/common/artifact/libraries.go`), and serves it to any page for a year of caching. A source whose bytes changed
gets 503 and nothing is kept; any other path is 404 and the source is never asked. `artifact_publish` names the list.

| Package | Files |
| --- | --- |
| `chart.js@4.6.3` | `dist/chart.umd.min.js` |
| `d3@7.9.2` | `dist/d3.min.js` |
| `three@0.187.0` | `build/three.module.min.js`, `build/three.core.js` |
| `mermaid@12.4.1` | `dist/mermaid.min.js` |
| `marked@18.4.2` | `lib/marked.umd.js` |
| `papaparse@5.7.2` | `papaparse.min.js` |
| `@tailwindcss/browser@4.3.5` | `dist/index.global.js` |

## The content host

An html page runs only at `/c/<token>/` on the content host. The token names the workspace, the project, the
artifact and the version, ends after an hour, and is signed with a key the broker keeps in memory only
(`broker/internal/gateway/content`). Every file the page loads comes from that version, passed from the project's
computer, under these headers:

- `Content-Security-Policy: sandbox allow-scripts`: the page has an opaque origin of its own, so it has no cookie,
  storage or service worker of the app's, and no request reaches the app's API. Scripts, styles, pictures, fonts,
  media and fetches come only from `<host>/c/<token>/` (and `data:` and `blob:`), and scripts, styles and fonts also
  from `<host>/lib/` ([Pinned libraries](#pinned-libraries)); forms, frames, objects and
  `<base>` are off; only the app may frame it (`frame-ancestors`).
- `Permissions-Policy` turns off the camera, microphone, location, clipboard reads, payments and device access;
  `Referrer-Policy: no-referrer`; `X-Robots-Tag: none`; `nosniff`. `Set-Cookie` and `X-Frame-Options` are taken off
  whatever the computer sent.

The content host is its own host name when the broker has `-content-url` ([run-a-broker.md](infrastructure/run-a-broker.md#broker)),
else the app's own address, under `/c/`; either way the sandbox gives the page an origin of its own. On the content
host's name nothing but `/c/` and `/lib/` answers. Why it is shaped so: [security.md](infrastructure/security.md#artifacts-pages).

## In the apps

The web app (`components/artifacts`, `features/artifacts`) and the Apple apps (`Features/Artifacts`) draw the same
screens from the core's records (`ChatView.artifacts`, newest first; the thread's `artifact` item; a message's cards).

- **The Overview.** "Artifacts · N" leads the Threads tab when the project has any: a row of live previews, newest
  first, each the start of its live version on a sheet of paper (a doc's first lines drawn by the app, a page in a
  frame that takes no touch), its title, and "Doc · v3 · 15:18". A dot marks a version you have not opened on this
  device. The heading folds the row and it stays folded; See all opens every artifact as a grid.
- **Thread rows** carry a chip for each artifact the thread made; the chip opens the artifact, the row the thread.
  In the Apple apps the row keeps one line: artifact chips first, then file chips, as many as fit, then "+N"; the web
  wraps them.
- **Cards.** The coordinator's message that shows an artifact carries its card, naming the version, and the thread's
  page shows the same card where it published.
- **The viewer.** A capsule with the kind, the title and the version; under it the thread that made it, which opens
  the thread, and when. A doc is drawn with the app's own Markdown by its sections, its pictures only from its own
  files; a deck as slides, a table, a chart, a diagram and media as the app's own views. A page runs in its frame
  under the line "Made by an agent · runs offline", which opens what the sandbox keeps from it. It keeps the version
  it opened on: a newer one waits behind "Updated to vN · Show". On the iPhone the viewer is a page of its own; on
  the Mac, the iPad and a wide web window it opens in the pane beside the chat, with a button that fills the window,
  and Escape gives it back to the pane before it closes the pane.
- **Versions.** On the iPhone and a narrow web window the viewer's bottom bar holds Comment and the version, which
  opens the list as a sheet; on the Mac, the iPad and a wide web window the capsule opens it as a menu. An older version shows "Viewing v3 of 4 · Back to
  v4".
- **Comments.** Comment turns the viewer to "Tap a slide to comment" (a row, a box, a section, an item, or the page;
  "Click" with a pointer), and every part that takes a comment shows it. The composer names the part and sends it
  either way: on the iPhone a sheet over the page, on the Mac, the iPad and the web a panel under the part. A part's
  pin opens its comments with the agent's answers, "the thread is on it" while it works, and "Show vN" once a newer
  version addressed them.
- **The web** shows a page in `<iframe sandbox="allow-scripts">` at the signed address. **The Apple apps** show it
  in a `WKWebView` with a data store of its own that keeps nothing, which opens no window and cancels every
  navigation off the version's own address. On the web a page can still send its own frame elsewhere, which the
  sandbox and the strip above it leave as the remaining risk.
