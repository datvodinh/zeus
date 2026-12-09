# Interaction and states

What a screen does while it loads, when it has nothing, when the network is gone and when something fails; how
actions feel; and what keeps the apps usable for everyone. The Apple apps implement all of it
(`apps/apple/README.md`, Screen states); the web follows the same rules where it has the screen.

## Screen states

| State | What the screen shows |
| --- | --- |
| Cached | The last content at once, from the device, while the session is checked in the background. Credentials are never cached; sign-out wipes the cache |
| Loading | Nothing for 300 ms, then a skeleton for at least 400 ms, then a 200 ms cross-fade to the content. Skeletons are bars and blocks with one shared sweep; thumbnails show ghost window chrome. Chat and thread skeletons sit at the bottom, like the feed |
| Empty | The page's own scene (240 x 160 pt, monochrome with one white accent and one slow motion), then one line (24 pt semibold) and at most one tinted-glass button: New Project, New Schedule, Add Machine, Add Credential. Inbox, threads and files show the line only. Search shows `No results for "…"` |
| Offline | A glass capsule under the title: Offline, Reconnecting, then Can't reach server after 30 s. A tap retries. Cached content stays readable |
| Load error | Only its line ("Couldn't load Inbox") and a glass Try Again. It replaces the offline capsule: the two never show together |
| Cold start, no network, nothing cached | Mochi asleep; it retries when the network path changes |

The nav buttons stay where they are in every state.

## Progress and presence

- Nothing spins. Progress is the three dots: at the end of a running turn, in a busy button, on a running tool
  row, on a project's avatar and its sidebar row, on a card with no screen yet.
- The dots are the same height and in the same place in every state, so the feed never moves. Words join them only
  when they say something the dots cannot ([Presence](04_components_and_assets.md#chat-and-thread-parts)).
- Shimmer is drawn by hand, not by a system progress view.
- A finished turn says how long it took ("Done in 6m 12s"). A failed one ends on the failure block: the red ×,
  Open Log and Run Again. While a turn runs, an empty composer offers Stop.

## Sending

- While offline, your message waits in its bubble at 50% ("Sends when online") and goes out in order on reconnect.
- After three refused tries it stays with a red ! ("Not sent · Tap to retry"); a long press deletes it.

## Approvals

- Approvals never queue: offline, their buttons dim to 30%.
- A production approval is Hold to Approve: the button fills while held, then Face ID or Touch ID. A dev approval
  is a plain Approve.
- Approving shows an Undo toast. A refused approve or deny brings the row back and shows the failure with Retry
  for 4 s.
- Approvals are answered only in the Inbox. A chat shows a read-only pointer to one.

## Deleting

- Deleting acts at once and waits out five seconds of Undo in the item's own place before the app sends it: a
  message ("Deleted · Undo" under where it was) and an Inbox item (the same line where the item was;
  [Delete from the Inbox](04_components_and_assets.md#inbox-parts)). No toast and no confirm.
- An Inbox item is swiped left on iPhone, iPad and the Mac's trackpad, right-clicked on the Mac, dragged on a touch
  screen on the web, or deleted with the trash button that shows on hover on the web.

## Feedback

| What | How |
| --- | --- |
| Press | A card presses to 0.97 |
| Counts | A badge counts with a numeric transition |
| Copy | "Copy Command" turns into "Copied" for 1.5 s |
| Refresh | Pull to refresh on Projects, Inbox, Schedules, Files, Machines, Agents, Credentials and Threads |
| Haptics (iPhone only) | A picker change ticks, Approve plays success, Deny a rigid impact, a failed run a warning. Also on send, stop, needs you in an open thread, turn done, copy and machine paired |

## Motion

- Motion is small and slow: a 0.2 s cross-fade for an appearance change, 0.25 s between Mochi's states, one slow
  motion in an empty scene.
- Nothing moves the layout. A row that opens does not move its own line, and an open row stays open when it
  scrolls away and back.
- Under Reduce Motion everything holds still: the dots, the shimmer, the empty scenes, and Mochi shows its poster.
  Low Power Mode also stops Mochi's loops. The landing page animates nothing with "reduce motion" on.

## Accessibility

- **Contrast.** `tools/lint/colors.mjs` keeps the token table at WCAG AA in both modes: text 12 to 1 and `text-2`
  4.5 to 1 on the three grounds; in light even the quiet `text-3` is at least 4.5 to 1; every accent is 5 to 1 on
  the page and its label 5.7 to 1 on it.
- **Text size.** Five steps up to an accessibility size, applied to the whole app
  ([Text size](02_colors_and_typography.md#text-size)). Rows, covers and columns grow with it, and at the largest
  steps covers become one column and Deny and Approve stack.
- **State is never color alone.** A status is a glyph plus a word.
- **Identifiers** go on the control itself, never on a container.

## Words in the interface

- No helper or description text. A label, a value, a button.
- A button says its action in a few words: Run Now, Open Thread, Take Over, Hand Back, Try Again, Pair Later.
- A status is a short word beside its glyph. Never "Thinking"; a waiting feed says "Waiting for you".
- An error names what failed in one line ("Couldn't load Inbox", "Not sent · Tap to retry").
- Machine and harness names stay out of chats and lists; they appear in a thread's Details and in Settings.
- The product's name comes from `product.json`, never a string in a screen.
