# Worker settings: test checklist

One test run per item. Authoritative for test state. Files and commands are in the plan's
[test design](plan.md#test-design).

## P1

- [x] T.1 The editor turned on from the page opens. Result: pass, 2026-12-23.
- [x] T.2 Turned off, it closes and is refused. Result: pass, in the same test as T.1, 2026-12-23.
- [x] T.3 The passkey to turn on, none to turn off. Result: pass, 2026-12-23.
- [x] T.4 A flag wins; a locked computer takes nothing. Result: pass, 2026-12-23.
- [x] T.5 A worker that was away takes the change; its copy holds with the broker away. Result: pass, 2026-12-23.
- [x] T.6 The idle time changes live. Result: pass as a unit test of the runner: the shortest time is 5 minutes, too long for a flow, 2026-12-23.
- [x] T.7 The broker's refusals. Result: pass, 2026-12-23.
- [x] T.8 The daemon's refusals. Result: pass, 2026-12-23.
- [x] T.9 Any order ends with the last choice, or the flag. Result: pass, 2026-12-23.
- [x] T.10 A daemon from before settings still works. Result: pass: a daemon that says nothing of settings, in the test of T.4, 2026-12-23.

## P2

- [x] T.11 Turning the editor on, on the web. Result: pass, 2026-12-24.
- [x] T.12 A cancelled passkey changes nothing. Result: pass: Cancel on the sheet, 2026-12-24.
- [x] T.13 Every state of the group. Result: pass, 2026-12-24.
- [x] T.14 Run Outside the Sandbox asks. With P1. Result: pass on the web, 2026-12-23.

## P3

- [x] T.15 A checkout from the page is used. Result: pass, 2026-12-24.
- [x] T.16 The paths that are refused. Result: pass, 2026-12-24.
- [x] T.17 A sandboxed script sees the checkout only. Result: pass in CI (#313), where a missing sandbox fails it, 2026-12-24.
- [x] T.18 Desktops follow the page. Result: pass, 2026-12-24.
- [x] T.19 The passkey to add a checkout. Result: pass, 2026-12-24.
- [x] T.20 Checkouts on the web. Result: pass, 2026-12-24.

## P4

- [x] T.21 A setting changed from the iPhone. Result: pass on a simulator in CI, 2026-12-24.
- [ ] T.22 The rows on the Mac. Result:

## P5

- [ ] T.23 The helper found without a flag. Result:
- [ ] T.24 The Remote Desktop row. Result:
