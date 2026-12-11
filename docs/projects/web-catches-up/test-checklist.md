# The web catches up: test checklist

One test run per item. Authoritative for test state. Commands are in [plan.md](plan.md#test-design).

- [ ] S1 Spike: a Tauri window on a broker's address keeps the cookie and runs passkeys on Windows and Linux. Result:
      parked 2026-12-11: no Windows or Ubuntu machine in the build (plan.md, S1). 2026-12-12, Windows part passed (run
      on Windows 11 24H2 at 9b44478c by the cloudpc session; UAC off): in WebView2 the Server page loads under the
      shell's CSP with no violation and navigates to `https://zeus.thinkmay.net`; the broker's origin cannot invoke
      `start` or `use_broker`. Linux still owed.
- [x] S2 Spike: `zoom` on the root keeps clicks on target in Chrome, Safari and Firefox. Result: 2026-12-11, clicks and
      LiveScreen's mapping on target in Chromium 159, WebKit 27.2 and Firefox 159 at every step; a menu placed at the
      pointer lands at the pointer times the zoom, so placement divides by it (plan.md, S2).
- [x] T.1 P1.1, e2e:web: New Thread from a thread's menu. `tests/threads/new-thread.spec.ts`. Result: 2026-12-11,
      passed locally (`pnpm --dir apps/pwa --filter e2e-web e2e tests/threads/`, 3 passed); CI waits for the push and the
      CI run.
- [x] T.2 P1.2, e2e:web: the Overview's plus and the empty New thread page, Mac and phone.
      `tests/threads/new-thread.spec.ts`, `new-thread.phone.spec.ts`. Result: 2026-12-11, passed locally at Mac and
      phone width (same run as T.1); CI waits for the push and the CI run.
- [x] T.3 P1, Vitest and check: refusals in `NewThreadSheet.test.tsx`; `mise run //apps/pwa:check`. Result:
      2026-12-11, `mise run //apps/pwa:check` passed (app 1645 tests, ui 223); Start off with an empty goal, a refused
      spawn keeps the sheet with the broker's words.
- [x] T.4 P2.1, Vitest: the step count on rows and cards. `ThreadsScreen.test.tsx`, `ThreadFace.test.tsx`. Result:
      2026-12-11, passed in `mise run //apps/pwa:check` (also `threadMenu.test.tsx` for the peek); CI waits for the push and the CI run.
- [x] T.5 P2.2, P2.3, e2e:web: the Screen grid with thumbnails, one watch per desktop.
      `tests/machines/screens.spec.ts`. Result: 2026-12-11, passed locally (`pnpm --dir apps/pwa --filter e2e-web e2e
      tests/machines/`, 23 passed); one thumbnail watch counted from the socket. CI waits for the push and the CI run.
- [x] T.6 P2.3, P2.4, e2e:web: a desktop's page, Open, Control, hand back. `tests/machines/screens.spec.ts`. Result:
      2026-12-11, passed locally (same run as T.5), the sandbox and an agent's desktop with the confirm. CI waits for the push and the CI run.
- [x] T.7 P2.4, e2e:web: Control at phone width (trackpad, key bar, background).
      `tests/machines/screens.phone.spec.ts`. Result: 2026-12-11, passed locally (same run as T.5); the trackpad is
      driven with CDP touches. CI waits for the push and the CI run.
- [x] T.8 P2.5, e2e:web: Show Real Screen with step-up. `tests/machines/screens.spec.ts`. Result: 2026-12-11, passed
      locally with a virtual passkey and the drawn test screen as the real one (same run as T.5). CI waits for the push and the CI run.
- [x] T.9 P2, Vitest and check: lost computer, cancelled step-up; `mise run //apps/pwa:check`. Result: 2026-12-11,
      `mise run //apps/pwa:check` passed (client 110 tests, ui 231, app 1730). CI waits for the push and the CI run.
- [x] T.10 P3.1, e2e:web: Recent, folders, Recently Deleted, live. `tests/files/files.spec.ts`. Result:
      2026-12-11, passed locally and with `CI=1` (`tests/files/`, 7 passed). CI waits for the push and the CI run.
- [x] T.11 P3.2, e2e:web: the viewer, Versions, Rename, Move. `tests/files/files.spec.ts`. Result: 2026-12-11,
      passed locally (same run as T.10), with the conflict copy and Ask in Chat. CI waits for the push and the CI run.
- [x] T.12 P3.3, e2e:web: delete with Undo, restore, Memory read only. `tests/files/files.spec.ts`. Result:
      2026-12-11, passed locally (same run as T.10). CI waits for the push and the CI run.
- [x] T.13 P3.4, e2e:web: search names and lines. `tests/files/files.spec.ts`. Result: 2026-12-11, passed locally
      (same run as T.10); with the token backspaced it asserts the `files.search` sent with no project, since the
      broker returns nothing from projects on computers (`gaps.md`). CI waits for the push and the CI run.
- [x] T.14 P3.5, e2e:web: Add File and composer uploads, Mac and phone. `tests/files/uploads.spec.ts`,
      `uploads.phone.spec.ts`. Result: 2026-12-11, passed locally (same run as T.10): Add File, Sending then sent,
      Project Files, a refused upload with retry, drop on the chat. CI waits for the push and the CI run.
- [x] T.15 P3, Vitest and check: a refused upload; `mise run //apps/pwa:check`. Result: 2026-12-11,
      `mise run //apps/pwa:check` passed (client 110 tests, ui 237, app 1783). CI waits for the push and the CI run.
- [x] T.16 P4.1, e2e:web: four tabs, no Search button. `tests/navigation/tabs.phone.spec.ts`. Result: 2026-12-11,
      passed locally with `CI=1` (the whole phone project, `pnpm --dir apps/pwa --filter e2e-web e2e --project phone`,
      13 passed, the shots skipped); `PhoneTabs.test.tsx`. CI waits for the push and the CI run.
- [x] T.17 P4.2, e2e:web: search on Projects. `tests/navigation/tabs.phone.spec.ts`. Result: 2026-12-11, passed
      locally (same run as T.16); `ProjectSearch.test.tsx`. CI waits for the push and the CI run.
- [x] T.18 P4.3, e2e:web: the Overview on the phone, the Library in Files, `/library`.
      `tests/navigation/tabs.phone.spec.ts`. Result: 2026-12-11, passed locally (same run as T.16); `Overview.test.tsx`
      and `phoneRoutes.test.tsx` (not `routes.test.tsx`). CI waits for the push and the CI run.
- [x] T.19 P4.4, e2e:web and check: Schedules, Machines rows, Settings without them; the phone shots
      (`tests/shots/shots.phone.spec.ts`); `mise run //apps/pwa:check`. Result: 2026-12-11, passed locally (same run as
      T.16; `phone.spec.ts` moved to the Machines tab and Projects' search); the shots taken with `SHOTS=` and looked at
      (Projects with its field, Machines with the rows, the Overview on Files, the agenda); `mise run //apps/pwa:check`
      passed (client 110 tests, ui 237, app 1820). CI waits for the push and the CI run.
- [x] T.20 P5.1, e2e:web: picture in picture. `tests/threads/pip.spec.ts` (the folder is `threads`). Result:
      2026-12-11, passed locally with `CI=1` (with T.21 to T.24, see T.27): floats on leaving for the Inbox, 306 wide,
      a drag to the bottom left settles there, a click opens the thread; `PipTile.test.tsx`, `pip.test.ts`,
      `ThreadScreen.pip.test.tsx`. CI waits for the push and the CI run.
- [x] T.21 P5.2, e2e:web: Text size. `tests/settings/text-size.spec.ts`. Result: 2026-12-11, passed locally with
      `CI=1`: five steps, the row grows by 1.47, a reload keeps it, and the project menu opens within 2 of the pointer at
      1.21; `textSize.test.ts`, `TextSize.test.tsx`, `zoom.test.ts`. CI waits for the push and the CI run.
- [x] T.22 P5.3, Vitest: the palette's four kinds. `components/search/hits.test.ts`, `Palette.test.tsx`. Result:
      2026-12-11, passed in `mise run //apps/pwa:check` (also `ProjectSearch.test.tsx` and `routes.test.tsx` for
      `/library`); `library.spec.ts` passed locally.
- [x] T.23 P5.4, e2e:web: Project Settings and the Mascot. `tests/projects/mascot.spec.ts`. Result: 2026-12-11,
      passed locally with `CI=1`, with `coordinator.spec.ts` and `backup.spec.ts` now reaching the Coordinator page
      through the sheet's row; `ProjectSettings.test.tsx`, `MascotPicker.test.tsx`. CI waits for the push and the CI run.
- [x] T.24 P5.5, e2e:web: no Always Allow; rules still in Settings. `tests/inbox.spec.ts`. Result: 2026-12-11,
      passed locally with `CI=1` (a shell step's page, then a rule an older app saved listed and deleted);
      `ApprovalDetail.test.tsx`, `Pages.test.tsx`. CI waits for the push and the CI run.
- [x] T.25 P5.6, cargo: the desktop's broker file and Server page. `cd apps/shared && cargo test -p desktop`. Result:
      2026-12-11, 7 passed on macOS (a real local HTTP answer and a closed port for the health check); `cargo clippy -p
      desktop --all-targets -- -D warnings` clean; `mise run //apps/pwa/desktop:build` and `pnpm --filter desktop build
      --no-bundle` built on macOS. The Linux build in CI waits for the push and the CI run.
- [ ] T.26 P5.6, by hand: the desktop signs in and opens a project on Windows and on Linux. Result: parked
      2026-12-11 with S1: no Windows or Ubuntu machine in the build. 2026-12-12: the Windows part passed with S1;
      Linux still owed.
- [ ] T.27 P5: `mise run //apps/pwa:check`, `mise run lint`, `mise run structure`, `mise run docs`, `desktop.yml`
      green. Result: 2026-12-11, locally `mise run //apps/pwa:check` passed (client 110 tests, ui 237, app 1849),
      `mise run lint`, `structure` and `docs` passed; the e2e:web specs of P5 and their neighbours passed with `CI=1`
      but `screen.spec.ts`'s LiveKit test, which needs `livekit-server` (not on this Mac). `desktop.yml` waits for the
      push and the CI run.
