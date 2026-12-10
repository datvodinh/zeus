# Contract leftovers: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner (README: findings, design, questions D1 to D11 answered). 2026-12-10.
- [x] G.2a Prototype `prototype/index.html`, Settings > Network, approved by the owner. 2026-12-10.
- [x] G.2b Prototype `prototype/index.html`, a credential's page without "Ask each time", approved by the owner. 2026-12-10.
- [x] G.2c Prototype `prototype/index.html`, Archived projects, approved by the owner. 2026-12-10.
- [x] G.2d Prototype `prototype/index.html`, deleting a project with its step-up, approved by the owner. 2026-12-10.
- [x] G.3 Plan and checklists approved by the owner; every question answered. 2026-12-10.

## P1: removals and contract truths (v1.61)

Pull request: not opened.

- [ ] P1.1 Proto: `Request.idem`, `Subscribe.detail`, `Settings.switch_on_limit`, `switch_back_after_reset`,
      `CredentialSet.ask_each_time`, `CredentialInfo.ask_each_time` removed and reserved by number and name;
      `frames.proto`'s opening comment; `mise run gen`. Tests: T.1.
- [ ] P1.2 Migration dropping `credentials.ask_each_time`; the four credential queries; `credentials.go`. Tests: T.3.
- [ ] P1.3 Project side: the switch defaults leave `settings.go`. Tests: T.2, T.4.
- [ ] P1.4 Web: `client.ts` without `idem` and `detail`; `CoordinatorDetail.tsx` without the switches;
      `CredentialDetail.tsx` without "Ask each time". Tests: T.5.
- [ ] P1.5 Apple: `Client.swift`, `AppModel.swift` without `idem` and `detail`; the Outbox checks its echo before a
      retry; `AgentsScreen.swift` and `CredentialScreens.swift` without the switches. Tests: T.6.
- [ ] P1.6 Docs: contract v1.61 (sections 10, 12, 14, 15 and 5 as in the README), `protocol.md`, `apps.md`, gaps.md
      rows for idempotency, `Subscribe.detail`, ETAs and the machine frame removed. Tests: none, because docs;
      `mise run docs` passes.

## P2: the steps list (v1.62)

Pull request: not opened.

- [ ] P2.1 Core: the `steps` view, paging and the live fold; `wasm` and `ffi` exports. Tests: T.7.
- [ ] P2.2 iPhone, iPad and Mac: the thread sheet and pane read the view; the step picture with Live. Tests: T.10.
- [ ] P2.3 Web: the list under the live screen; the step picture with Back to Live. Tests: T.9.
- [ ] P2.4 Docs: contract section 15, `apps.md`, `threads.md`, gaps.md's "Steps list" row closed. Tests: T.8.

## P3: Settings > Network (v1.63)

Pull request: not opened.

- [ ] P3.1 Broker: `SaveSettings` refuses a blocked entry that is not a host. Tests: T.11.
- [ ] P3.2 Web: `features/settings/network/`. Tests: T.13.
- [ ] P3.3 Apple: the Network page on iPhone, iPad and Mac. Tests: T.14.
- [ ] P3.4 Docs: contract section 16, `apps.md`, gaps.md's network row narrowed. Tests: T.12.

## P4: deleting a project and the Archived list (v1.64)

Pull request: not opened.

- [ ] P4.0 Spikes S1 and S2 run and recorded in the plan. Tests: none, because spikes.
- [ ] P4.1 Proto: `ProjectDelete`, `Request.project_delete = 160`, `ProjectRemoved`'s comment; `mise run gen`.
      Tests: T.15.
- [ ] P4.2 Broker: migration `deleted_projects`; step-up check; tombstone; the relay to the project's computer;
      `copy.drop` to the standby; the backup deleted; `project_homes` row; audit `project.deleted`; a returning
      computer told to delete. Tests: T.15, T.17, T.18.
- [ ] P4.3 Project side and daemon: stop runs, clear rows and blobs, emit `project.removed`; `copy.drop` drops the
      sealed copy. Tests: T.16, T.17.
- [ ] P4.4 Core: fold `project.removed`. Tests: T.19.
- [ ] P4.5 Web: the Archived row and list in `features/projects/archived/`, Unarchive, the delete dialog with the
      passkey step-up. Tests: T.20.
- [ ] P4.6 Apple: the Archived row and list, Unarchive, the delete sheet with Face ID (the device key). Tests: T.21.
- [ ] P4.7 Docs: contract sections 12 and 18, `protocol.md` row, `hosts.md` on what delete removes, `apps.md`,
      gaps.md's "Removed rows" closed and "Rows in the apps" narrowed. Tests: T.22.

## P5: words (v1.65)

Pull request: not opened.

- [ ] P5.1 Web and Apple onboarding: the GitHub App's state from `repository.list`; no token sheet, no connect link.
      Tests: T.23, T.24.
- [ ] P5.2 `screens.rs` and `wakes.go`: "no worker is signed in for". Tests: T.25.
- [ ] P5.3 Docs: contract sections 6 and 10, `apps.md`, gaps.md's onboarding and quiet line rows closed. Tests: T.26.

## Finish

- [ ] F.1 Current-state pages updated: `docs/product/interaction-contract.md`, `docs/product/apps.md`,
      `docs/product/agents/threads.md`, `docs/product/infrastructure/protocol.md`, `docs/product/infrastructure/hosts.md`.
- [ ] F.2 What is left open is named, and in `gaps.md`: live thumbnails (remote-desktop), question notifications,
      PDF and video thumbnails, read marks per person (team-workspaces).
- [ ] F.3 Moved to `finished/`, row added.
