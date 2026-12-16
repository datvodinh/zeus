# Artifacts

What a worker thread makes for people to look at: a plan, a report, a page you click through. A thread publishes it,
every app shows it, and nothing in it can reach the network or your session. Phase 1 of
[the artifacts project](../projects/artifacts/README.md) is built: two kinds (`doc` and `html`), versions, the four
gates and the viewer, private to the project. Typed kinds, comments, public links and live pages are later phases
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
  Apps -->|doc| V1[Drawn by the app]
  Apps -->|html: a signed address| C[Content host: sandbox, no network]
```

## Publishing

- **Only worker threads make artifacts.** `artifact_publish`, `artifact_get` and `artifact_list` are tools of the
  worker's agent server (`worker/daemon/mcp/tools.go`), for every harness. The coordinator has none of them: it shows
  an artifact a thread published as a card under its message (`post_message` `artifacts`, names only; an unknown name
  posts nothing and says so), and starts a thread when something should be made. Claude Code's own artifact tools
  (`Artifact`, `ArtifactComments`, `ArtifactData`, `ArtifactCheck`) are off in every run, so nothing is published to
  claude.ai on the account a computer signed in with ([agents.md](agents/agents.md#worker-sessions)).
- **One call.** `artifact_publish {path, kind, title, artifact?, base?, note?}` takes a folder of the run's folder,
  or one file. The brief says to draft under `artifacts/<name>/`, which git leaves out of the worktree's commits. A
  new artifact needs a title and is named from the folder, else the title (`artifacts/q4-plan` is `q4-plan`), the
  first free name in the project (`q4-plan-2` when it is taken). Its next version names `artifact` and the `base`
  version the change was made from: a base that is no longer live is refused with the live version and its note,
  and `artifact_get` puts the live one in the run's folder to start again.
- **Kinds.** `doc`: Markdown, its entry `index.md` or the folder's only `.md`. `html`: a page with its own scripts,
  styles and pictures, its entry `index.html`. Every file it needs is in the folder: it runs with no network.
- **Owners.** Only the thread that made an artifact publishes its versions; another thread is refused with the
  owner's title.
- **Limits.** A version is at most 200 files and 16 MB together; an artifact takes at most 30 versions an hour; a
  project keeps at most 2 GB of versions. A title is at most 120 characters, a note 200.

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

`artifact.changed {artifact}` carries the live version's record (`Artifact`: name, kind, title, version, note,
thread, entry, size, times, and a doc's first lines): on `chat:<project>` with id `art:<name>`, one row an artifact,
and on the thread that published it with id `art:<name>@<version>`, where the thread's page shows the card. A chat
message carries `artifacts` (`ArtifactRef {name, version, title, kind}`), the version it reports.

| Route | What it does |
| --- | --- |
| `GET /v1/artifacts/{project}/{name}/raw?version=&path=` | One file of a version, the entry when `path` is empty, from the project's computer: what a doc and its pictures are read from. It is `nosniff`, and never runs as a page on the app's address |
| `GET /v1/artifacts/{project}/{name}/open?version=` | An address for one version's files on the content host, signed for an hour: `{url, expires_ms}` |
| `/v1/artifacts/{run}` and `/files` on the daemon's API | `artifact_list`, `artifact_publish` (a tar of the version) and `artifact_get`, under the run's certificate ([openapi.md](../engineering/openapi.md)) |

## The content host

An html page runs only at `/c/<token>/` on the content host. The token names the workspace, the project, the
artifact and the version, ends after an hour, and is signed with a key the broker keeps in memory only
(`broker/internal/gateway/content`). Every file the page loads comes from that version, passed from the project's
computer, under these headers:

- `Content-Security-Policy: sandbox allow-scripts`: the page has an opaque origin of its own, so it has no cookie,
  storage or service worker of the app's, and no request reaches the app's API. Scripts, styles, pictures, fonts,
  media and fetches come only from `<host>/c/<token>/` (and `data:` and `blob:`); forms, frames, objects and
  `<base>` are off; only the app may frame it (`frame-ancestors`).
- `Permissions-Policy` turns off the camera, microphone, location, clipboard reads, payments and device access;
  `Referrer-Policy: no-referrer`; `X-Robots-Tag: none`; `nosniff`. `Set-Cookie` and `X-Frame-Options` are taken off
  whatever the computer sent.

The content host is its own host name when the broker has `-content-url` ([run-a-broker.md](infrastructure/run-a-broker.md#broker)),
else the app's own address, under `/c/`; either way the sandbox gives the page an origin of its own. On the content
host's name nothing but `/c/` answers. Why it is shaped so: [security.md](infrastructure/security.md#artifacts-pages).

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
  the thread, and when. A doc is drawn with the app's own Markdown, its pictures only from its own files. A page
  runs in its frame under the line "Made by an agent · runs offline", which opens what the sandbox keeps from it. It
  keeps the version it opened on: a newer one waits behind "Updated to vN · Show". On the iPhone the viewer is a
  page of its own; on the Mac, the iPad and a wide web window it opens in the pane beside the chat, with a button
  that fills the window, and Escape gives it back to the pane before it closes the pane.
- **The web** shows a page in `<iframe sandbox="allow-scripts">` at the signed address. **The Apple apps** show it
  in a `WKWebView` with a data store of its own that keeps nothing, which opens no window and cancels every
  navigation off the version's own address. On the web a page can still send its own frame elsewhere, which the
  sandbox and the strip above it leave as the remaining risk.
