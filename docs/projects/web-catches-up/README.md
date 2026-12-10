# The web catches up

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; H1 and most of H2 closed
> by `c214d1f5` (PR 216) the same day; design and questions next.
> Scope: `apps/pwa/app`, `apps/pwa/packages/ui`; no contract change (the contract already says it); no migration.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

On 2026-12-07 the owner chose that the web app copies the Mac app screen for screen
([apps.md](../../product/apps.md#web-app)). The iPhone and the Mac were built first, so the web lacks what they have:
new threads from a thread or the Overview, the Screen list, files you can open. Message actions and hold menus
landed in PR 216. The
[web-navigation](../web-navigation/README.md) project owns the sidebar sections it designed (VS Code on a worker,
assets, worker facts, connections); this project owns the rest of the distance to the Mac.

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | Closed by `c214d1f5`: reactions, Reply, Copy, Forward, Edit and Delete from the message menu, with their marks | `apps/pwa/app/src/feed/actions/` | |
| H2 | Mostly closed by `c214d1f5`: right-click and hold menus on messages, project rows, Inbox rows, schedule rows and thread links. Left: Mascot in the project row menu | `apps/pwa/app/src/components/menu/` | |
| H3 | No New Thread from a thread's menu or the Overview's plus; nothing sends `thread.spawn` | `apps/pwa/app/src/features/thread/ThreadScreen.tsx:160-175`, `apps/pwa/app/src/app/mac/Overview.tsx:40` | Work starts only from the chat |
| H4 | No Screen list on a machine, no standing desktop, no Control view, no real-screen switches; Take Over only from a thread | `apps/pwa/app/src/features/machines/MachineDetail.tsx:65-67` | The web cannot watch or drive a computer |
| H5 | No step count on thread cards | `plan_now` read only in Apple files and the core | Cards say less than on the Mac |
| H6 | Files tab browses folders only: no viewer, search, upload, versions or trash | `apps/pwa/app/src/features/files/FilesScreen.tsx` | Files must be opened elsewhere |
| H7 | No picture in picture, no Text size | gaps.md, The web app as the Mac's window | |
| H8 | The palette searches threads and projects only; the Library is reachable only at `/library` | `apps/pwa/app/src/app/mac/Palette.tsx:26-55` | `apps.md:207,215` says more |
| H9 | Under 700 px the tab bar is Projects, Inbox, Library and Search, not the iPhone's Projects, Inbox, Schedules, Machines; no agenda at that width | `apps/pwa/app/src/app/App.tsx:343-349`, `apps/pwa/app/src/app/mac/routes.tsx:95` | The phone web differs from the iPhone and from the design system |
| H10 | The Inbox still offers Always Allow and Allow This Host with a 7, 30 or 90 day rule sheet; the Apple apps and the docs dropped them | `apps/pwa/app/src/features/inbox/ApprovalDetail.tsx:97-100`, `RuleSheet.tsx` | Two answers to one card |
| H11 | Settings has General, Usage and Advanced; the Mac has none of them, and no Apple app has Usage | `apps/pwa/app/src/features/settings/SettingsList.tsx:118-132` | The web is not the Mac's Settings window |
| H12 | The Windows and Linux desktop runs the wasm build against its own origin and cannot pick a broker; the shell exposes only `core_version` | `apps/pwa/desktop/src-tauri/src/lib.rs:11` | The desktop app reaches no broker of yours |

## What stays

The Mac shell at 700 px and wider, `@app/ui` as the board kit, the routes the web-navigation project built.

## Design

To write at stage 2, one phase a group: starting work (H3), screens (H4, H5),
files (H6), the rest (H7 to H11). Prototypes are the Mac boards already approved.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | The phone web's tab bar (H9) | Copy the iPhone's four tabs; keep Library and Search | Copy the iPhone | 70%: the design system names one tab bar | | |
| D2 | Always Allow on the web (H10) | Remove, as on Apple; bring it to Apple too | Remove | 65%: the product says allow by default with a short list | | |
| D3 | Usage in Settings (H11) | Keep on the web and add to Apple; move it to Machines | Decide with [usage](../usage/README.md) | 50%: that project redesigns the page | | |

## Out of scope

The web-navigation project's own rows; the desktop's CSP ([security-hardening](../security-hardening/README.md)).
