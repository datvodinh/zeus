# Artifacts: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Test items are
in [test-checklist.md](test-checklist.md).

## Gates

- [x] G.1 Design approved by the owner, with D1 to D4 and L1 to L3 answered as recommended and D5 added. 2026-12-16.
- [x] G.2 Plan written; the prototype is in [prototype/](prototype/index.html); the owner asked for the build. 2026-12-16.

## Phase 1: publish and view

- [x] 1.1 Wire: `Artifact`, `ArtifactChanged` (`artifact.changed`), `ArtifactRef` on `ChatMessage`; the HTTP routes in
      `proto/openapi/`.
- [x] 1.2 Records: `artifacts` and `artifact_versions`, their queries.
- [x] 1.3 The daemon: `artifact_publish`, `artifact_get`, `artifact_list` in the worker's agent server; the publish
      gate; a line in the worker's brief.
- [x] 1.4 The project side: intake (paths, sizes, kind, patterns, owner, base), sealed blobs, versions, the events.
- [x] 1.5 The writer: `.zeus/artifacts/<name>/` on every version; a kept change on the branch is the next version.
- [x] 1.6 The broker: the intake check of every connector value; the token; the content route and its headers;
      `-content-url`.
- [x] 1.7 The coordinator: `post_message` `artifacts`; no publish tool; `read_thread` names what a thread published.
- [x] 1.8 Claude Code's own artifact tools off in every run.
- [x] 1.9 The core: the artifact records, the chat view's list, message cards, the thread's publish item.
- [x] 1.10 The web app: the row and See all, chips, cards, the viewer (doc, html in the sandbox, the strip), the pane.
- [x] 1.11 The Apple apps: the same, with the page's web view and its navigation rules.
- [x] 1.12 Docs: the product and engineering pages, `gaps.md`, a change file.

Phase 1 built 2026-12-16 in PR 239. Found on the way and fixed there: a moved project, its standby's copy and its
backup now carry `artifacts`, `artifact_versions` and the files' blobs (`project/carry`); a page's address is kept a
minute, since a broker that restarts signs with a new key; a `-content-url` on the app's own host name is refused at
start.

## Phase 2: kinds and comments

Design in [README.md](README.md), Phase 2. Built on the branch `feat/artifacts-kinds`, on top of phase 1.

- [x] 2.1 `deck`, `table`, `chart`, `diagram`, `media`: schemas and checks in `shared/common/artifact`; the core's
      views, a doc's sections and every anchor's label; the diagram's layout; `chart-1` to `chart-6` in the tokens;
      SwiftUI and React.
- [x] 2.2 The version menu: `ArtifactVersions`; the sheet on the iPhone, the menu on the Mac and the web, "Viewing
      v3 of 4".
- [x] 2.3 Comments: `ArtifactComment`, `artifact.comment`, `ArtifactCommentPost`; `artifact_comments` in the
      records; the thread woken, the hourly cap; `artifact_comments` and `artifact_reply`; the core's comments and
      pins; the composer, pins and answers on every app.
- [x] 2.4 Proposals: `artifact_proposals`, a version of another thread's artifact kept as one; the coordinator's
      `artifact_review` and `artifact_retract`; `retracted` on `Artifact`.
- [x] 2.5 Pinned libraries at `<host>/lib/`: the list and hashes, the fetch and its folder, the route, the CSP, the
      worker's brief.
- [x] 2.6 Docs: the product and engineering pages, `gaps.md`, a change file.

## Phase 4: live pages

- [x] 4.1 The bridge: `/lib/bridge.js`, `artifact_rows` in the records, `ArtifactRows`, `ArtifactRowPut` and
      `ArtifactRowDelete`, `rows_ms` on the record; the web frame's and the Apple web view's answers; `artifact_rows`
      for the thread.
- [x] 4.2 Edits in the app: `ArtifactEdit`, the editor sheet on every app, the viewer moving to the new version.
- [x] 4.3 `daemon artifact` for scripts (`DAEMON_SOCK`, `DAEMON_BIN`); a schedule's later run takes its artifact on.
- [x] 4.4 Docs: the product and engineering pages, `gaps.md`, a change file.

## Finish

- [x] F.1 Current-state pages updated with the change: `docs/product/artifacts.md`, and security, protocol, agents,
      coordinator, harnesses, storage, workers, hosts, identity, run-a-broker, OpenAPI, apps, the Apple README, the
      overview, the interaction contract and `docs/engineering/gaps.md`. 2026-12-17.
- [x] F.2 What is left open is named, and in `gaps.md` (Artifacts): late work from a computer that lost the project,
      Escape over a filled page on the iPad and a tap inside a page, which GitHub's simulators cannot test, and a
      page's last ways out (a frame sending itself elsewhere on the web, WebRTC and DNS). Also open: the boards
      `ArtifactsShotsTests` and the Mac flow `mac_pictures_artifacts.py` were not run on the released code; a
      `shots=true` dispatch of `apple.yml` and a Mac run make them. 2026-12-18.
- [x] F.3 Moved to `finished/`, row added. 2026-12-18.
