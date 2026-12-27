# Worker settings: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner. 2026-12-23, D1 to D16 answered.
- [x] G.2 Prototype `prototype/index.html` approved by the owner. 2026-12-23.
- [x] G.3 Plan and checklists approved; every question answered. 2026-12-23.

## Spikes

- [ ] S1 The service finds the editors by name and starts them. Before P1. 2026-12-23: code-server on Linux holds;
      VS Code on a Mac is not run, and waits for one.
- [x] S2 What says that desktops are found. Before P3. 2026-12-24: not the sidecar alone; the daemon also asks Docker or
      Podman.

## P1: the road, the editor and the idle time

- [x] P1.1 `proto/`: the messages of the plan's Wire table, `mise run gen`, the Swift types from the pinned generator built in a
      Swift container (it reproduces `main`'s files exactly).
- [x] P1.2 `shared/computers`: the chosen settings and the reported state in the facts, kept through a hello (H7).
- [x] P1.3 `broker/pkg/machinesettings`: check, passkey, keep, audit, send now and after a hello. Tests: T.3, T.5, T.7.
- [x] P1.4 `worker/daemon/settings`: find the tools, flags first, the lock, the copy in the state folder, the report.
      Tests: T.4, T.8, T.9, T.10.
- [x] P1.5 The editor and the runner read their value from it; off closes open editors. Tests: T.1, T.2, T.6.
- [x] P1.6 Run Outside the Sandbox asks for the passkey, in the broker, on the web and in the Apple apps. Tests: T.3, T.14.
      2026-12-24: `apple.yml` compiled the Swift and passed on the pull request; released in 1.25.0.
- [x] P1.7 Docs of the phase and its `changes/` file.

## P2: the web page

- [x] P2.1 `features/machines/settings/`: the group, its states, the sheets. Tests: T.11 to T.13. 2026-12-24: no state
      for an editor that did not start, since the daemon starts one only when it is opened; "Not available on Windows"
      added, where the daemon offers no editor.
- [x] P2.2 `docs/product/apps.md` and its `changes/` file.

## P3: checkouts and agent desktops

- [x] P3.1 Daemon: a checkout's path is checked, the runner and the sandbox read the live list. Tests: T.15 to T.17.
- [x] P3.2 Daemon: desktops found, on by default, live. Tests: T.18.
- [x] P3.3 Broker and web: Checkouts, the desktops row. Tests: T.19, T.20. 2026-12-24: one sheet takes the path and the passkey;
      the worker says in the row why it refuses a folder, since only it can look.
- [x] P3.4 Docs of the phase and its `changes/` file.

## P4: Apple

- [x] P4.1 Settings and Checkouts in the worker's Details on iPhone, iPad and Mac. Tests: T.21, T.22.
- [x] P4.2 `docs/product/apps.md` and its `changes/` file.

## P5: the Remote Desktop row

- [ ] P5.1 Daemon: the helper is found without a flag. Tests: T.23.
- [ ] P5.2 Web and Apple: the row, released with the viewer (D16). Tests: T.24. 2026-12-24: the web row is built with
      the viewer (remote-desktop P2.9), shown where the daemon offers a remote desktop; Apple's waits for P2.11.

## P6: VS Code installs itself

- [x] P6.1 The wire, the broker, the daemon, the web page and the Apple apps (D6 as answered on 2026-12-27). Tests:
      `TestAnEditorTheWorkerLacksIsInstalledWhenYouChooseIt` in `e2e/go/editor`.

## Finish

- [x] F.1 Current-state pages updated: the list at the end of the plan.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.
