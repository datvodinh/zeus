# Web app navigation: plan

The spec is [README.md](README.md). The owner asked for the build on 2026-12-06 with question 10 still open; it
blocks phase 4 only.

## Constraints

- Only the web app's screens change. The Apple apps keep their navigation.
- Every address that worked before still opens its page (`/machines`, `/credentials`, `/p/<id>/library`).
- No worker or harness name in a chat (contract section 7).
- The broker stores no AI sign-in for the pages built here; Usage shows only what workers report.

## Phases

| # | Phase | Done when | State |
| --- | --- | --- | --- |
| 1 | The web shell from what the broker already sends: the sidebar's sections, agents beside the chat, Artifacts (project files and assets), Workers and Connections as names and addresses, Usage in Settings | The tasks below are ticked and `e2e/web` passes | Built 2026-12-06 |
| 2 | Workers say more: hardware and its load, description, labels. New fields in `proto/` reported by the daemon, kept by the broker, shown on the worker's page and in Add Worker | A worker's page shows them from a real daemon (`e2e/go`, `e2e/web`) | Built 2026-12-06 |
| 3 | VS Code on a worker: the daemon starts the server, the broker carries it to the browser, Artifacts > Files shows it. Starts with a security review, since it is a shell on your computer in a browser tab | The review is answered in `docs/product/security.md` and an editor opens on a real daemon | Built 2026-12-06, with a stand-in for the server: a real VS Code server has not been run through it |
| 4 | Connections as groups of values with a description (ADR 0009's connectors), where AI sign-ins live (question 10), and the sign-ins found on each worker (moved here from phase 2: it depends on the same answer) | Question 10 is answered; a connection holds several values | Blocked on question 10 |
| 5 | The names everywhere: Workers and Connections in the Apple apps, the docs, the remaining web wording and the contract | No page or screen says Machines or Credentials | Not started |
| 6 | The phone layout of the web app follows the new sections | `*.phone.spec.ts` drives them | Not started |

## Phase 1 tasks

- [x] 2026-12-06 Sidebar: Search, Inbox, Projects (icon; Chat, Artifacts, Schedules), Workers, Connections, usage,
      account (`apps/client/src/app/Sidebar.tsx`)
- [x] 2026-12-06 Agents beside the chat and beside a thread (`components/thread/AgentList.tsx`)
- [x] 2026-12-06 Artifacts: Files lists the project's folder (`features/files`), Assets is the project's Library
- [x] 2026-12-06 `/workers` and `/connections`, with the old addresses still opening them
- [x] 2026-12-06 Settings > Usage: a meter per subscription or key, the limits
- [x] 2026-12-06 The Agents screen is removed; the coordinator's hosts and each agent's setup are Settings > Agents
- [x] 2026-12-06 `e2e/web/tests/navigation/navigation.spec.ts`, and the specs that named the old places follow
- [x] 2026-12-06 `docs/product/apps.md`, the layout page and `docs/engineering/gaps.md`

## Phase 2 tasks

- [x] 2026-12-06 Wire: `Machine.hardware`, `load`, `description`, `labels`; `Heartbeat.load`; `MachineDecide.description`
      and `labels`; `SetupCodeCreate.description` (`proto/protocol/v1/common.proto`, `machines.proto`)
- [x] 2026-12-06 Daemon reads the hardware once and the load at each heartbeat, per operating system
      (`services/internal/daemon/hardware`)
- [x] 2026-12-06 Broker keeps the hardware, description and labels in the machine's facts and the load with the
      connection; `machine.decide update` sets description and labels (`internal/broker/fleet/describe.go`);
      migration 00030 keeps a setup code's description
- [x] 2026-12-06 The coordinator's `fleet` tool lists description, labels and hardware
- [x] 2026-12-06 Web: `features/machines/MachineAbout.tsx` on the worker's page; a description line in Add Worker
- [x] 2026-12-06 `e2e/go/fleet/describe_test.go`, `e2e/web/tests/machines/about.spec.ts`
- [x] 2026-12-06 `docs/product/machines.md`, `apps.md`, `coordinator.md`, `docs/engineering/gaps.md`

Left out of phase 2, each in `docs/engineering/gaps.md`: the AI sign-ins found on a worker (phase 4), processor load
on Windows, and the Apple apps (they show none of the new fields).

## Phase 3 tasks

- [x] 2026-12-06 Security review: `docs/product/security.md`, The editor (its own origin, the worker's opt-in, no
      production, what is left open)
- [x] 2026-12-06 Wire: `machines.proto` (`editor.open`, `editor.close`, `editor.report`, `editor_start`,
      `editor_dial`, `editor_stop`), `Machine.editor`
- [x] 2026-12-06 Daemon: `-editor <command>`, `services/internal/daemon/editor` (start on a unix socket, join
      connections, stop)
- [x] 2026-12-06 Broker: `-editor-url`, `services/internal/broker/editor` (sessions, the proxy on the editor's
      origin, `GET /v1/editor/conn` in `proto/openapi/daemon.yaml`), the gate between the two origins, audit
- [x] 2026-12-06 Web: `components/editor/EditorFrame.tsx`, the row in Artifacts > Files, Open VS Code on a worker
- [x] 2026-12-06 `e2e/go/editor`, `e2e/web/tests/machines/editor.spec.ts`, with `e2e/go/fakes/editor`
- [ ] Run a real server through it (`code serve-web`, which fetches VS Code's server and needs its license
      accepted: the owner's call), then an editor host in `deploy/prod`
- [ ] Open a thread's folder from the thread, and name the agent editing there

## Test design

| Behavior | Test | Command |
| --- | --- | --- |
| The sidebar's sections open Workers, Connections and Usage; the plus opens Add Worker; old addresses open the renamed pages | `navigation.spec.ts`, first test | `mise run e2e:web` |
| Artifacts opens on Files, switches to Assets and back; a project's old Library address opens Assets | `navigation.spec.ts`, second test | same |
| Each thread is a row beside the chat, named by its task only; a row opens it and Coordinator goes back | `navigation.spec.ts`, third test | same |
| A project lists Chat, Artifacts and Schedules in the sidebar | `chat.spec.ts`, sidebar test | same |
| A real daemon reports cores, memory, disk and a load; the description given with the setup code, and the description and labels set later, survive the daemon starting again; a label that is not `key=value` and a description over 500 characters are refused | `e2e/go/fleet/describe_test.go` | `mise run e2e:go` |
| An editor opens on a worker through the broker: page, request body and socket; the two origins stay apart (the app serves no editor, the editor's host nothing else, the app refuses the editor's origin); one editor per person and folder; close, sign-out and the worker going off end it; audit | `e2e/go/editor`, first test | `mise run e2e:go` |
| An editor is refused on a production worker, on a worker without `-editor`, when the server fails (with its words) and on a broker without `-editor-url` | `e2e/go/editor`, second test | same |
| Files shows VS Code on a worker in a frame from another origin, a socket works in it and the app's cookie is not sent; Project Folder goes back; the worker's page opens it; a worker without an editor offers none | `e2e/web/tests/machines/editor.spec.ts` | `mise run e2e:web` |
| A worker's page shows Hardware with its meters and System; the description typed in Add Worker is on it; description and labels are edited there and kept | `e2e/web/tests/machines/about.spec.ts` | `mise run e2e:web` |

## Release plan

Phase 1 is the web build only: the broker serves it at `/`, and a new build shows on the next load. No migration, no
wire change, and an old daemon or Apple app is unaffected. Rolling back is serving the previous build.
