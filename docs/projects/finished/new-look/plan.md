# New look: plan and state

[The spec](README.md). One branch, one pull request, one release: every app changes at once, so that no two of them
look different to the same person.

## Constraints

- Today's features stay: a page may move or join another, and nothing a person can do is lost.
- An older app keeps working against the new broker, and a new app against an older one: looks are read in both forms,
  and a limit no broker sends is simply not drawn.
- The [durable core](../../durable-core/README.md) is built beside this. Its flows do not change, the Go code of the
  broker's core is its own, and either of the two merges first.
- No flow test is lost: each one is kept with the new page's names, or its behavior is written down as gone.

## Parts

- [x] 1. The design, on one page, reviewed by the owner.
- [x] 2. Tokens, components and looks in `design/`, for the web and Swift from one source.
- [x] 3. The data: a project's look (`<hat>.<color>.<item>`), an agent's limit for this session and this week, an
  agent that is installed or removed while its machine is connected.
- [x] 4. Glass: moods, eyes and springs, the same numbers in TypeScript and in Swift.
- [x] 5. The web, and with it Windows and Linux: every page, wide and phone wide.
- [x] 6. iPhone, iPad and Mac: every page, sheet, menu and window; the Lock Screen, the Dynamic Island, the widgets,
  the app's icon.
- [x] 7. "Machine" for every computer, in the words of the apps, the broker and the daemon.
- [x] 8. The docs of all of it.
- [x] 9. The release (1.30.0) and the trial broker, 2026-12-25.
- [ ] 10. The Mac app on the owner's own Mac (`apps/apple/mac-install.sh`), installed and looked at in the background.

## Tests

| What | Where |
| --- | --- |
| Every page of the web, wide and phone wide | `apps/pwa/e2e` (both projects of Playwright), unit tests beside the code |
| Every page of the iPhone app | `e2e/apple/Tests`, all classes, on GitHub's Macs (`apple.yml` with `full`) |
| The same words, moods and rules in Swift | `apps/apple/Shared` (`AppRules`, `Mochi`), `mise run //apps/apple:test` |
| The looks, the limits, a machine's facts | `project/projects`, `broker/pkg/fleet`, `e2e/go` |
| How each page looks | Pictures of the iPhone, the iPad and the Mac (`docs/engineering/ci.md`), compared with the design by eye |
