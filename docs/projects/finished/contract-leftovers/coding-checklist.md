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

## P1: removals and contract truths (v1.67)

Pull request: none; committed on `main` (the owner's rule), not pushed.

- [x] P1.1 Proto: `Request.idem`, `Subscribe.detail`, `Settings.switch_on_limit`, `switch_back_after_reset`,
      `CredentialSet.ask_each_time`, `CredentialInfo.ask_each_time` removed and reserved by number and name;
      `frames.proto`'s opening comment; `mise run gen`. Tests: T.1. 2026-12-11: done; `mise run //apps/apple:gen` as
      well, which also brought security-hardening's Swift fields (README, Changed in the build). The Rust round-trip
      test and the e2e stack's `Subscribe` stop setting the fields. `mise run gen:verify` and
      `//apps/apple:gen:verify` pass; `//proto:breaking` reports the six removals, as a reserved removal does.
- [x] P1.2 Migration dropping `credentials.ask_each_time`; the four credential queries; `credentials.go`. Tests: T.3.
      2026-12-11: `00048_drop_ask_each_time.sql`; sqlc regenerated; `shared/seam/remote`'s fakes lose the field.
- [x] P1.3 Project side: the switch defaults leave `settings.go`. Tests: T.2, T.4. 2026-12-11: done; failover was
      already unconditional (`wakes.go`, `coordinator.go`), so nothing else changed.
- [x] P1.4 Web: `client.ts` without `idem` and `detail`; `CoordinatorDetail.tsx` without the switches;
      `CredentialDetail.tsx` without "Ask each time". Tests: T.5. 2026-12-11: also `ScopeFields.tsx` (Add a Credential
      and the scope sheet), `ScopeSheet.tsx`, `ConnectionAbout.tsx`, `GitHubConnect.tsx` and the phone's Machines
      row ("N ask every use").
- [x] P1.5 Apple: `Client.swift`, `AppModel.swift` without `idem` and `detail`; the Outbox checks its echo before a
      retry; `AgentsScreen.swift` and `CredentialScreens.swift` without the switches. Tests: T.6. 2026-12-11: written
      and type-checked with `swiftc` for macOS (Wire, ClientKit, App without LiveKit); also `CredentialGroups.swift`,
      `MachinesScreen.swift`, `e2e/apple` `Stack.swift`, `ShotsTests.swift` and `mac_pictures.py`, and `-state
      unanswered` for T.6. Not built with Xcode, not SwiftLinted: no Xcode on this machine.
- [x] P1.6 Docs: contract v1.61 (sections 10, 12, 14, 15 and 5 as in the README), `protocol.md`, `apps.md`, gaps.md
      rows for idempotency, `Subscribe.detail`, ETAs and the machine frame removed. Tests: none, because docs;
      `mise run docs` passes. 2026-12-11: as v1.67 (the next free number); also `hosts.md` and `secrets.md`, and the
      live thumbnail row in gaps.md names remote-desktop. `mise run docs`: 164 pages, 0 problems.

## P2: the steps list (v1.68)

Pull request: none; committed on `main` (the owner's rule), not pushed.

- [x] P2.1 Core: the `steps` view, paging and the live fold; `wasm` and `ffi` exports. Tests: T.7. 2026-12-11:
      `client-core/src/steps.rs` (`Core::steps`, `add_steps`, `add_steps_json`), `view/steps.rs` (`StepsView`,
      `StepRowVm`, `STEPS_PAGE`); `wasm` `steps`, `addSteps`; `ffi` `steps`, `addSteps`, `stepsPage`; CoreFFI
      regenerated with `mise run gen`.
- [x] P2.2 iPhone, iPad and Mac: the thread sheet and pane read the view; the step picture with Live. Tests: T.10.
      2026-12-11: `ClientKit/ClientSteps.swift`, `Features/Thread/ThreadSteps.swift` (step rows from the view) and
      `StepLook.swift` (`StepLookCard`, the pictures, paging), wired in `ThreadScreen.swift` and `FeedRow.swift`.
      Type-checked with `swiftc` for macOS (Shared modules, then the whole App with a LiveKit stand-in and `@Entry`
      written out), `swift format lint --strict` passes. Not built with Xcode, not SwiftLinted: no Xcode on this
      machine.
- [x] P2.3 Web: the list under the live screen; the step picture with Back to Live. Tests: T.9. 2026-12-11:
      `features/thread/steps/` (`StepsList`, `StepPicture`, `useSteps`), `Client.pageSteps` in `@app/client`.
- [x] P2.4 Docs: contract section 15, `apps.md`, `threads.md`, gaps.md's "Steps list" row closed. Tests: T.8.
      2026-12-11: as v1.68; gaps.md's index row now names only the live thumbnail (remote-desktop).

## P3: Settings > Network (v1.69)

Pull request: none; committed on `main` (the owner's rule), not pushed.

- [x] P3.1 Broker: `SaveSettings` refuses a blocked entry that is not a host. Tests: T.11. 2026-12-11:
      `policy.BlockedHost` (`project/policy/hosts.go`) reads an entry as the policy matches it; `saveSettings` refuses
      anything else with `bad_request` reason `host` and keeps the rest lowercased and without a port. Property test
      `TestABlockedEntryIsTakenOnlyAsAHost`.
- [x] P3.2 Web: `features/settings/network/`. Tests: T.13. 2026-12-11: `NetworkPage.tsx`, the Network row under
      Agents Ask Before in `SettingsList.tsx` and the `network` page in `SettingsScreen.tsx`.
- [x] P3.3 Apple: the Network page on iPhone, iPad and Mac. Tests: T.14. 2026-12-11: `NetworkSettings.swift`, a row
      in `PhoneSettings` (under Agents Ask Before on the Mac; a group of its own on the iPhone and iPad, which have no
      Agents Ask Before row); `AppModel.saveSettings` can hand a refusal back. Type-checked with `swiftc` for macOS,
      `swift format lint --strict` passes. Not built with Xcode, not SwiftLinted: no Xcode on this machine.
- [x] P3.4 Docs: contract section 16, `apps.md`, gaps.md's network row narrowed. Tests: T.12. 2026-12-11: as v1.69;
      gaps.md's row is now the "Agents ask before" list only.

## P4: deleting a project and the Archived list (v1.71)

Pull request: none; committed on `main` (the owner's rule), not pushed.

- [x] P4.0 Spikes S1 and S2 run and recorded in the plan. Tests: none, because spikes. 2026-12-11: S1 held, with the
      project's events on the shared streams added to the delete (`TestEveryTableThatNamesAProjectIsCarried` keeps
      it true); S2 disproved (a thread's folders stay), so the plan's fallback is built: `ProjectForget` to every
      computer.
- [x] P4.1 Proto: `ProjectDelete`, `Request.project_delete = 160`, `ProjectRemoved`'s comment; `mise run gen`.
      Tests: T.15. 2026-12-11: also `ProjectForget` (Event 38, S2's fallback); `//apps/apple:gen` too;
      `protocol.md` names `project.delete` and `ProjectForget`.
- [x] P4.2 Broker: migration `deleted_projects`; step-up check; tombstone; the relay to the project's computer;
      `copy.drop` to the standby; the backup deleted; `project_homes` row; audit `project.deleted`; a returning
      computer told to delete. Tests: T.15, T.17, T.18. 2026-12-11: `00049_deleted_projects.sql` (with
      `project_drops`), `broker/internal/gateway/deletes`, `homes/deleted.go` (tombstones, what a computer still has
      to drop, at its hello before the first mirror and when it connects), the step-up in `handle.go`,
      `backup.Forget`, the standby pass's `dropDeleted`. The project's computer gets the host frame
      `project.delete`, not a relay; `update_computer` reads the records schema (README, Changed in the build).
- [x] P4.3 Project side and daemon: stop runs, clear rows and blobs, emit `project.removed`; `copy.drop` drops the
      sealed copy. Tests: T.16, T.17. 2026-12-11: `project/projects/delete.go` (`Delete`, `Remove`), the side's
      `project.delete`, `threads.Hub.StopRun`; the daemon's `host/forget.go` (records and copies) and `forget.go`
      with `runner.Forget` and `coordinator.ForgetClone` for `ProjectForget`.
- [x] P4.4 Core: fold `project.removed`. Tests: T.19. 2026-12-11: `client-core/src/projects.rs`
      (`removed_projects`, `is_removed`), the Inbox view leaves a removed project's rows out; `wasm`
      `removedProjects`, `ffi` `removedProjects`, CoreFFI regenerated.
- [x] P4.5 Web: the Archived row and list in `features/projects/archived/`, Unarchive, the delete dialog with the
      passkey step-up. Tests: T.20. 2026-12-11: `ArchivedScreen`, `ArchivedEntry`, `DeleteSheet` (with `stepped`),
      `useDeletedProjects` (toast, open pages close); the Archived row in `MacSidebar.tsx`; the client's
      `onRemoved`; the shell follows the `projects` stream.
- [x] P4.6 Apple: the Archived row and list, Unarchive, the delete sheet with Face ID (the device key). Tests: T.21.
      2026-12-11: `ArchivedScreen.swift` (with `ArchivedRow`), `DeleteProjectSheet.swift` (with
      `ApproveDraft.stepped`), `ClientKit/Archived.swift`, `Nav.forget`, the rows in Projects, the iPad and Mac
      sidebars; Archived is a sheet. Type-checked with `swiftc` for macOS (`p2-swift.sh`, 0 errors) and `swift format
      lint --strict` passes. Not built with Xcode, not SwiftLinted: no Xcode on this machine.
- [x] P4.7 Docs: contract sections 12 and 18, `protocol.md` row, `hosts.md` on what delete removes, `apps.md`,
      gaps.md's "Removed rows" closed and "Rows in the apps" narrowed. Tests: T.22. 2026-12-11: as v1.71;
      `hosts.md`, Deleting a project; `threads.md` and `workers.md` on the folders a deleted project leaves;
      gaps.md's "Removed rows" became "Deleting on an old daemon" (what stays open).

## P5: words (v1.70)

Pull request: none; committed on `main` (the owner's rule), not pushed.

- [x] P5.1 Web and Apple onboarding: the GitHub App's state from `repository.list`; no token sheet, no connect link.
      Tests: T.23, T.24. 2026-12-11: web `ConnectScreen.tsx` (`GitHubConnect.tsx` deleted), Apple `GitHubRow.swift`
      (`TokenSheet` gone from `OnboardingScreens.swift`); without an App both show New Project's words and the
      command `mise run configure --github-app`, as guided-onboarding built them. `ShotsTests` stops pasting a token.
- [x] P5.2 `screens.rs` and `wakes.go`: "no worker is signed in for". Tests: T.25. 2026-12-11: `wakes.go`'s line moved
      into `noHostLeft` so a unit test pins it.
- [x] P5.3 Docs: contract sections 6 and 10, `apps.md`, gaps.md's onboarding and quiet line rows closed. Tests: T.26.
      2026-12-11: as v1.70; `hosts.md` too.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/interaction-contract.md`, `docs/product/apps.md`,
      `docs/product/agents/threads.md`, `docs/product/infrastructure/protocol.md`, `docs/product/infrastructure/hosts.md`.
      2026-12-11: each phase's pages in its commit; P4's in v1.71, with `workers.md` too. `mise run docs`: 164 pages,
      0 problems.
- [x] F.2 What is left open is named, and in `gaps.md`: live thumbnails (remote-desktop), question notifications,
      PDF and video thumbnails, read marks per person (team-workspaces). 2026-12-11: rows "Live thread cards"
      (remote-desktop), "Question notifications", "Thumbnails for documents" and "Read mark per person"
      (team-workspaces); new, "Deleting on an old daemon" (an away computer on an old daemon keeps the records until
      updated, an old worker keeps the folders, a running coordinator turn ends by itself). Open and owned by no
      one here: the Apple UI tests T.6, T.10, T.14, T.21 and T.24, each waiting for a dispatch of `apple.yml` by hand
      (no Xcode on this machine).
- [x] F.3 Moved to `finished/`, row added. 2026-12-14.
