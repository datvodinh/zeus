# Components and assets

## The component set

`design/components.json` freezes each component's name, props and states, and `mise run gen` writes the contract
for React (`apps/pwa/packages/ui/src/contract.gen.ts`) and Swift. A new shared component is added there first. Navigation,
sheets, the tab bar, the sidebar and toolbars are not in the set: they stay the platform's own.

| Group | Components |
| --- | --- |
| Lists and forms | `Section`, `Cell`, `Segmented`, `Toggle`, `Radio`, `Sheet`, `StepDots` |
| Actions | `Button`, `Pill`, `GlassButton`, `GlassCapsule`, `Toast` |
| Projects | `ProjectRow`, `ProjectAvatar`, `CountBadge`, `StatusLine`, `JumpCapsule` |
| Chat and threads | `CoordinatorMessage`, `Composer`, `ThreadCard`, `ThreadTag`, `Connector`, `QuestionPanel`, `ChecklistPin`, `QuietLine`, `Presence`, `FileChip`, `CodeBlock`, `LiveScreen`, `StatusMark` |
| Inbox | `InboxRow`, `InboxItem`, `SwipeDelete`, `LeaseBar` |
| Schedules | `ScheduleRow`, `ScheduleDetail`, `RunRow`, `RunLog` |
| Machines and Library | `MachineCard`, `LibraryTile` |

States that are part of the contract: `Cell` (default, pressed, disabled), `InboxRow` (default, pressed, selected, removed),
`SwipeDelete` (rest, open), `ProjectRow` (default, question, unread, working, muted, skeleton) and
`QuestionPanel` (open, answering, held, answered, summary, confirmation).

## Buttons

| Kind | Look | Use | Swift | Web |
| --- | --- | --- | --- | --- |
| Main | The accent, flat, no glass, 50 pt | The one main button of a screen or sheet: Run Now, Create, Continue, Resume, Open Thread | `.pillPrimaryLarge` | `.btnl.pri`, `.mbtn.pri` |
| Secondary | Plain glass | Second actions, and Deny | `.pill` | |
| Small | Tinted glass, 40 pt | Undo, Open, Retry | `.pillPrimary` | |
| Allow | Tinted glass | A confirmation's Allow. Never the accent | `.approve` | |
| Over a live screen | Clear glass | Pause | `ClearGlass` | |

One screen or sheet has one main button. Destructive actions are red text, not a red button.

## Status

Status is a glyph plus a word, the same everywhere (`Mark`, `MarkGlyph` and `StatusWords` in the Apple apps):

| State | Glyph |
| --- | --- |
| Running | A pulsing 8 pt dot |
| Needs you | A rounded square, white in dark and near-black in light (`needs-you`) |
| Scheduled | A clock |
| Done | A check |
| Paused | Its own mark |
| Offline | A ring |
| Failed | The red × |
| Idle | Nothing |

The count badge is the accent with ink digits for questions, and a raised gray for unread. It appears on the Inbox
and on a project row.

## Chat and thread parts

- **Markdown in chat** (design system 58). A message from the coordinator or an agent, a question and a run's
  summary are drawn in blocks when they have any: headings (three sizes), bullet and numbered lists with nesting,
  tasks, fenced code (mono, its own lines, scrolls sideways), quotes, tables (a semibold header, a hairline between
  rows, scrolls sideways when wide) and rules. Blocks are 14 apart, list items 8, and a heading has 22 above it
  (design system 66; the web keeps the same share of its own text size: 0.667em, 0.38em and 1.05em). A block of code has a head with its language and Copy, which reads Copied for a second and a
  half. Inline: bold, italic, strike, code and underlined links.
  Threads, pull requests and commits named in a line stay live tags. Plain prose keeps its single text. Swift:
  `Feed/Markdown/MarkdownBlocks.swift` (parser) and `MarkdownView.swift`; web: `feed/markdownBlocks.ts` and
  `feed/Markdown.tsx`. It reads the Markdown agents write, line by line, not all of CommonMark (no nested quotes
  in lists, no HTML, no images).
- **Code in a line is a chip** (design system 61). Code between backticks is Geist Mono, three points under the
  words around it (two on the Mac), in `text-2` on a faint chip (the overlay at 11%, 7 at the corners). A chip
  wraps like the words: on each line it is on it has its own round ends, and its height is the same on every line.
  An address typed bare (`https://…`) becomes code that opens it, so a URL reads as one chip and the mark that ends
  the sentence stays outside it; a link written as a link stays underlined words. Swift: `Feed/Markdown/InlineCode.swift`
  (the pieces carry a `CodeStyle` and `TagRenderer` fills the chips); web: `code` in `markdown.css`
  (`box-decoration-break: clone`) and the bare address in `feed/Markdown.tsx`.
- **Relays** (design system 62 and 67, contract 19). A message the coordinator or a thread sent the other is one
  quiet line on the sender's side: a round mark with an arrow up and right, "Sent to **Fix currency**" in the chat
  and "Sent to **the coordinator**" in a thread, then the message's first words and a chevron, 16 on iPhone and
  iPad, 13 on the Mac and the web. Where the coordinator's message arrives, in the thread, it is a gray bubble
  labelled Coordinator with its words whole (How a thread starts, below). A tap opens the whole
  message under the line, as Markdown at the line's size (with 2 between lines on iPhone, 4 on the Mac, 18 px lines
  on the web), hanging from a rail under the mark: it is quoted, so it never stands as tall as the chat around it.
  "Open thread" ends it in the chat, at the same size in semibold. In the apps the Text size setting scales the line
  and the message together. The line itself never moves when it opens, and an open row stays open when it scrolls
  away and back (`RelayFolds`). Swift: `Feed/Relay.swift` (`Relay.size`); web: `feed/Relay.tsx` (a native
  `details`) and `.relay-body` in `markdown.css`.
- **Presence** (design system 63). Nothing in the apps spins and nothing says "Thinking". What an agent is doing is
  three dots in a soft capsule at the end of its turn, the same height and place in every state, so the feed never
  moves. Thinking is the dots alone, lifting one after another. Words join them only when they say something the dots
  cannot: the running step where the feed draws no calls ("Run the checkout tests"), "To Fix currency" with the
  dots drifting while a message is on its way, and after 30 s without output the computer and the time beside dots
  that breathe. A feed that stops on an open question ends on "Waiting for you", the one bubble that takes the
  accent. Reconnecting is rings that fill in turn. The same dots, smaller, mark work everywhere else: a project's
  avatar and sidebar row, a line of calls with one running, a card with no screen yet, a busy button. They hold still under
  Reduce Motion. Apple: `PresenceBubble` and `Dots` in `Shared/Sources/DesignSystem/Presence.swift`, placed by
  `ActivityLine` and `WaitingBubble` (`Feed/Activity.swift`). Web: `Presence` and `Dots` in `@app/ui`
  (`styles/presence.css`), placed by `feed/Tail.tsx`.
- **Calls** (design system 66, Dat, 2026-12-15: "toolcode should be grouped, open up panel"). A thread never lists
  its tool calls one a row. Calls that follow each other, with the thoughts between them, are one gray line in the
  conversation, in the words of what they did: "Ran 2 commands, edited 1 file", "Looked at the screen, clicked 1
  time". While one runs the line names it in the text color with the three dots ("Running the checkout tests"); a
  failure is counted in red after the words ("1 failed"). The line is 44 tall, 17 pt in `text-2`, with a chevron, and
  lights a faint ground (the overlay at 9%) while its calls are open. Housekeeping calls are left out: the agent's
  own `mcp__agent__` tools (but not its computer actions) and `ToolSearch`, which is the agent looking up its own
  tools (design system 67; `Housekeeping` in the shared rules, `bookkeeping` in `feed/calls/group.ts`).
  The line opens its calls. On iPhone and a narrow web window that is a sheet from the bottom, at half height until
  pulled up; on the Mac, a wide iPad and the web from 700 px a popover beside the line, 420 wide on the list and 640
  on a page of code. The list is a rail of rows: a glyph, what the call did over what it acted on in mono, and its
  result at the far end (the exit's last word, a diff's "+12 −3", a clock while it runs, "failed" in red). A row
  opens the call's page under the same head (back, the title over its time and how long it took, close on the sheet):
  the command with Copy, what it printed, a diff with green and red rows, a file's lines with their numbers, the
  hosts it reached and why. One call alone opens straight to its page. A computer action's row shows the screen as it
  was instead. Swift: `Feed/Calls/` and the wording in `AppRules/Calls/`; web: `feed/calls/` and `styles/calls/`.
- **The screen strip is for screens** (design system 66). The 72 pt strip above a thread's conversation, and the
  live frame it opens, show a computer's screen and nothing else: a thread has them once it has a screen, and a
  computer thread while it waits for one. Terminal work has no strip; its calls are the lines above. A thread's card
  in a list keeps its terminal face.
- **How a thread starts** (design system 67, Dat, 2026-12-15: "I don't see the start of each thread like the
  coordinator message or my message being forwarded to them"). The first row of a thread's page says how it
  started. A centered line, 13 pt medium in `text-3`: "Started from the project chat · 11:58", "Started by you ·
  14:20" or "Scheduled · daily 8 AM" (a schedule's own words already say when). Under it your own messages, word
  for word in your accent bubble, each with the pictures and files you attached above it (a tap opens them), oldest
  first when several led to the thread. Then the brief the agent got, in a gray bubble labelled "Coordinator's
  brief" ("The schedule's task" for a schedule). A brief runs much longer than your message, so a long one is
  folded (Dat, 2026-12-17: "the brief from the coordinator to the thread should be able to truncate"): six lines of
  it, the last fading into the bubble, and under them "Show more" in `text-2` (15 pt medium, 13 on the Mac and the
  web), which opens the whole brief in place and turns into "Show less". A brief that fits in six lines, or runs
  no more than a third over, is whole with no button. A thread you started yourself shows only your words: they
  are the brief. A thread started before this was recorded shows the brief alone. Swift:
  `Feed/Bubbles/ThreadStart.swift`, `Feed/Bubbles/BriefText.swift`, and `StartLine` and `BriefFold` in the shared
  rules; web: `feed/Started.tsx`, `feed/Brief.tsx`.
- **The coordinator's bubble** (design system 67, Dat, 2026-12-15: "I also want the coordinator message to be
  rendered like a message like this"). Each message from the coordinator is a bubble of the page's second gray
  (`bg-2`), never a color: on the leading side, the bubble radius, 16 by 11 inside, as wide as its words and never
  wider than the column. Tables and code inside keep their own blocks. In the chat it has no label, since every gray
  bubble there is the coordinator's; in a thread a 13 pt semibold label in `text-2` names it ("Coordinator" on a
  note it sent later, "Coordinator's brief" on the start). An agent's own writing in a thread stays flat on the
  page, so a thread reads as a document and only messages are bubbles. A thread the coordinator started hangs under
  its bubble: the connector's curve comes down out of the bubble into the line, the thread's state mark leads its
  title, and "Done · 12:02" (or the three dots while it works) sits at the far edge. Swift:
  `Feed/Bubbles/GrayBubble.swift`, `Connector(hung:)` and `FeedEntry.hung`; web: `.cbub`, `feed/hung.ts` and
  `.connector.hung`.
- **A thread at rest reads Done** (design system 67). One wording everywhere a thread is named: once it is resolved,
  ready for review, or its turn has ended with something done and nothing waiting, its line in the chat, its status
  line, its row in the Overview and its Details all read "Done" with the check and the time, whatever its plan says,
  and the chat's status line no longer counts it as working. The rule is `ThreadVm.rested` in the client core. A
  thread still waiting for its first turn is not at rest.
- **The pane's edge drags** (design system 66). On the Mac and the wide web window the pane beside the chat is 450
  wide until you drag its left edge: never under 360, and the main column never under 400.
- **No daily brief.** The broker posts none, Settings has no row for it and a chat draws none: a `brief.posted`
  event in an old chat's history is skipped. The wire keeps the event and the two settings fields so old history
  and old apps still read.

Also in a chat: inline thread cards with a live thumbnail, question panels that answer inline (a confirmation
included), quiet lines (a move, a host switch, a model change), and a failure line with a Log chip. In a thread: the
plan in its capsule, each run of tool calls as one line that opens them (design system 66), and for a thread that
drives a screen the screen strip at the top. There are no sub-thread cards: every thread is top-level.

## Inbox parts

Design system 65 (Dat, 2026-12-09: "UI looks very bad, maybe have a completely redesign of the inbox pages",
"especially in mobile"). The Inbox reads like a mail list: one row for each thing that waits for you, newest first,
and each row opens its own page, where you answer.

**The list.** One plain list on every app: no group headers, no cards, no buttons in a row. Questions, confirmations,
messages from threads, setup steps and sign-ins are all rows, newest first. A step that asks has one row, its
question's. Empty, it is Mochi's idle scene and "Nothing needs you". Pull to refresh on iPhone and iPad.

| Part of a row (`InboxRow`) | iPhone, an iPad in a compact width, the web under 700 px | Mac and an iPad's desk (x 0.9), the web at 700 px and wider |
| --- | --- | --- |
| Avatar | The project's Mochi, 44. A sign-in, or a computer that asks to join, has its glyph on a `bg-3` circle | 40 |
| First line | The project, 17 semibold `text`; the age at the end, 15 `text-3`, tabular digits | 15 and 13 |
| Second line | The ask, 17 `text`, at most two lines: the question, or the step in words ("Push the branch") | 15 |
| Third line | Where it comes from, 15 `text-2`, one line: the thread's title or "Coordinator"; a command in mono | 13 |
| Space | 12 above and below, the screen's edge at the sides, 12 between the avatar and the text; the hairline `sep` between rows starts at the text | the same |

A row has no fill. Pressed, it takes `fill`; the open one on the Mac and the wide web is `bg-2`, rounded 12.

**The item page** (`InboxItem`). Pushed on iPhone and the web under 700 px; the detail on iPad, the Mac and the wide
web, its content at most 560 wide.

- The bar: back, and Delete (`trash`) at the trailing end.
- The head: the avatar at 36, the project in 15 semibold and the thread or "Coordinator" in 15 `text-2` under it, the
  age at the end.
- The title: the ask, 28 semibold, up to four lines.
- A question: its options as rows under the title (the question panel without its card, `page` style), then Answer in
  your own words. One tap answers; Undo for five seconds, as everywhere.
- A step or a confirmation: what it does in 17 `text-2`, the command in a code block, its facts, Thread and Machine in
  one group, then Deny and Approve at 50 (pinned to the bottom on iPhone) and Ask Why, quiet, under them.
- A message from a thread: the message in a block, From and To, then Deny, Allow and Allow This Conversation.
- A sign-in: the computer, "Sign in to Codex", the code in mono 28 and Open.

**Delete** (design system 64, Dat, 2026-12-09: "like swiping, like how Gmail does"). Every row but a sign-in, which
ends by itself.

| Where | How |
| --- | --- |
| iPhone and iPad | Swipe the row left: one action, Delete, a white `trash` and its word on `danger`. A full swipe deletes, as in Mail |
| Mac | The same two-finger swipe, and Delete in the right-click menu |
| Web, touch | Drag the row left: it follows the finger over the `danger` well. Let go past 40% of its width, or with a quick flick, and it deletes; past 72 px it rests open on Delete; less snaps back |
| Web, pointer | A 32 round trash button over the age, shown while the pointer is over the row or it holds the focus |
| The item page | Delete in the bar: back to the list |

The row closes at once (0.25 s) and the toast says "Deleted" with Undo; deleting more within the five seconds
counts them ("3 Deleted") and Undo brings them all back where they were. After five seconds the app sends the delete.
The Inbox count drops at once. A refused delete brings the row back. No confirm.

What a delete does: a question closes without an answer for everyone, its panel in the chat and the thread reads
"Deleted in the Inbox", and whoever asked goes on with its own judgement; a confirmation counts as Don't allow. A
setup step is denied. Haptic `.impact(.light)` on the iPhone.

## Icons

- Icons appear only on tabs, toolbar buttons, disclosure chevrons and status marks. A row or a button with a label
  has no icon.
- Apple platforms use SF Symbols; the web uses Lucide (`apps/pwa/packages/ui/src/icons.ts`).
- A project icon is a neutral key on the wire (`design/icons.json`): database, table, globe, box, bolt, pin, timer,
  gift, doc, chart, each mapped to one SF Symbol and one Lucide icon, in one of seven colors.

## Avatars and the mascot

A project's avatar is a Mochi bust on a gray circle (`design/avatars.json`: twelve looks, three tones). Mochi itself
appears only at a few moments. Both are in [mascot.md](../mascot.md).
