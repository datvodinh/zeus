# Components and assets

## The component set

`design/components.json` freezes each component's name, props and states, and `mise run gen` writes the contract
for React (`apps/pwa/packages/ui/src/contract.gen.ts`) and Swift. A new shared component is added there first. Navigation,
sheets, the tab bar, the sidebar and toolbars are not in the set: they stay the platform's own.

| Group | Components |
| --- | --- |
| Lists and forms | `Section`, `Cell`, `AccessCell`, `Segmented`, `Toggle`, `Radio`, `Sheet`, `StepDots` |
| Actions | `Button`, `Pill`, `GlassButton`, `GlassCapsule`, `Toast` |
| Projects | `ProjectRow`, `ProjectAvatar`, `CountBadge`, `StatusLine`, `JumpCapsule` |
| Chat and threads | `CoordinatorMessage`, `Composer`, `ThreadCard`, `ThreadIcon`, `ThreadTag`, `ThreadPill`, `ThreadLabel`, `QuestionPanel`, `MachineAsk`, `ChecklistPin`, `QuietLine`, `Presence`, `FileChip`, `CodeBlock`, `LiveScreen`, `StatusMark` |
| Inbox | `InboxRow`, `InboxItem`, `SwipeDelete`, `LeaseBar` |
| Schedules | `ScheduleRow`, `ScheduleDetail`, `RunRow`, `RunLog` |
| Machines and Library | `MachineCard`, `LibraryTile` |

States that are part of the contract: `Cell` (default, pressed, disabled), `InboxRow` (default, pressed, selected, removed),
`SwipeDelete` (rest, open), `ProjectRow` (default, question, unread, working, muted, skeleton) and
`QuestionPanel` (open, answering, held, folded, peek, confirmation).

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

### A thread's icon

A thread has an icon of its own wherever it is named (design system 68): the message icon alone, with no disc
behind it and no hue, in the color of the words it stands beside (Dat, 2026-12-17, on seeing it as a coloured disc:
"just icon, not icon inside round circle", "also no color", "just theme color"). It is 20 in a pill, in the thread's
capsule and in a row of the Overview, and 16 in a label and a status line (18 and 14 on the Mac). On Apple it is the
`bubble.left` symbol, on the web the kit's `chat` icon.

The icon does not say the thread's state: the words beside it do, and the interface stays monochrome. The icon
pulses slowly while a turn runs, and holds still under Reduce Motion.

| State | Words beside the icon |
| --- | --- |
| Working (waiting for a computer too) | "Step 2 of 5", "Working" |
| Needs you | "Needs you", in semibold |
| Done (resolved, ready for review, or at rest) | "Done · 12:10" |
| Failed | "Failed" |
| Paused, or a thread this place does not know | "Paused" |

On a card that needs you, which is the accent, the icon is the accent's ink. The rule for the words is `ThreadLook`
in the shared rules (`AppRules/Threads/ThreadLook.swift`) and `lookOf` on the web
(`components/thread/ThreadIcon.tsx`, which also names the state for a screen reader); the views are
`Feed/Threads/ThreadIcon.swift` and `.tic` in `thread-links.css`. Everything that is not a thread (a schedule, a
computer, the chat's count line) keeps the glyphs above.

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
- **Coordinator voice** (design system 73, Dat, 2026-12-21: "use font B", on the design page
  "Coordinator chat: who is it talking to"). In the project chat it must be clear at a glance whether the coordinator
  is answering you or sending a thread a message. Its answers to you, and its notes where they arrive in a thread,
  have no bubble: they are words on the page in SF Pro Rounded (`.rounded` design) in medium, at the one chat size
  (`Theme.chatSize`), with bold runs and headings in bold. Only the words are rounded: thread and pull request pills,
  code in a line (Geist Mono), code blocks and tables keep their fonts, and everything else in the chat stays SF
  (your accent bubble, the capsules, a thread's post, chrome). The project's Mochi and "Coordinator" sit above the
  first message of a run of them, not on every one; a row drawn between (your message, a "Sent to" row, a question,
  a time mark) starts a new run, and rows that draw nothing are passed over (`Runs` in the shared rules). A long note
  in a thread keeps its six-line fold, now fading out on the page itself. Light and dark, theme tokens only. Swift:
  `Feed/Bubbles/CoordinatorVoice.swift` sets `voice` in the environment and `Font.prose` (`Feed/Prose.swift`) picks
  the font, read by `ProseText`, `StreamingText` and `MarkdownStack`. **iPhone and iPad first** (Dat, 2026-12-21:
  "Implement only for phone first, when i am happy then desktop app"): `Voices.on` is true only on iOS, so the Mac
  and the web keep the gray bubble below until he has tried it.
- **Sent to** (design system 62, the new look of relays on iPhone and iPad). What the coordinator sends threads is
  interface, not conversation: never a card. A turn's messages to threads gather in one row under the turn's last
  answer, or, in a turn that answered nothing, where its first message was sent (`SentTo` in the shared rules): "Sent
  to" in 12 pt `text-3`, then one capsule per thread, 28 tall, filled `bg-2`, with a 19 pt round mark in `bg-3`
  holding an arrow up and right in `text-2`, and the thread's name in 13 pt semibold `text-2` (the design page's
  15 and 30 at the 21 pt chat, scaled to the 17 pt one). A name is never cut;
  the capsules wrap. A tap on a capsule opens a panel under the row (and steps the capsule up to `bg-3`): `bg-2`,
  radius 18, "To *thread* · 17:24" in 12 pt `text-3`, the whole message as Markdown in `text-2` at 14, then "Open
  thread ›", which opens the thread; a second tap closes it, and nothing above the row moves. No accent and no badge.
  In a thread, its own message to the coordinator is the same capsule ("Coordinator") followed by its first words in
  `text-3` on one line, and a tap opens the same panel (`RelayLine`). A thread's post in the chat keeps its card
  with the thread's name. Swift: `Feed/Relay.swift`, rows placed by `FeedEntry.list` and `FeedView`.
- **Relays on the Mac and the web** (design system 68, contract 19; the iPhone and iPad draw Sent to, above). A
  message the coordinator or a thread sent the other is a gray bubble
  on the sender's side, like every other message. Its label says where it went, an arrow up and right and "To
  **Fix currency**" in the chat or "To **the coordinator**" in a thread, in 13 pt semibold `text-2`; in the chat the
  label opens the thread. Under it the message is Markdown in the second text tone, since it is quoted: two lines of
  it, then Show more, which opens it in place and reads Show less (the brief's fold, `BriefFold.relayLines`; a
  message a line or two over stays whole). Where the coordinator's message arrives, in the thread, it is a gray
  bubble labelled Coordinator, folded to six lines when it is long (How a thread starts, below). An open bubble stays open when it
  scrolls away and back. Swift: `Feed/RelayBubble.swift` over `Feed/Bubbles/BriefText.swift`; web: `feed/Relay.tsx` over
  `feed/Fold.tsx`, and `.relay-to` in `thread-links.css`.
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
  no more than a third over, is whole with no button. A note the coordinator sends the thread later, the bubble
  labelled "Coordinator", folds by the same rule with the same button (Dat, 2026-12-18: "We should have a show more
  button and truncate to a specific height"); its Swift is the same `BriefText`, its web `GrayBubble` in
  `feed/Started.tsx` over `feed/Fold.tsx`. A thread you started yourself shows only your words: they
  are the brief. A thread started before this was recorded shows the brief alone. Swift:
  `Feed/Bubbles/ThreadStart.swift`, `Feed/Bubbles/BriefText.swift`, and `StartLine` and `BriefFold` in the shared
  rules; web: `feed/Started.tsx`, `feed/Brief.tsx`.
- **Every message is a bubble** (design system 67 and 68; on iPhone and iPad the coordinator talking to you has
  none, Coordinator voice above, Dat, 2026-12-15: "I also want the coordinator message to
  be rendered like a message like this", and 2026-12-17: "the message from worker should also in a bubble").
  Anything someone says to you is a bubble of the page's second gray (`bg-2`), never a color: on the leading side,
  the bubble radius, 16 by 11 inside, as wide as its widest part and never wider than the column. Tables and code
  inside keep their own blocks. Every bubble says who it is from on top, so the coordinator, a thread and you never
  read as one voice (design system 70, Dat, 2026-12-18: "something that separate coordinator from thread from user
  message"; he picked the avatar and name over a tinted or an outlined bubble). The coordinator's bubble has the
  project's Mochi at 20 on the page color (`bg`, so the circle shows on the gray) and "Coordinator" in 13 pt
  semibold `text`, 6 above the words; bubbles that follow each other from the coordinator carry it once. In a
  thread the same label is on its note ("Coordinator") and on the start ("Coordinator's brief"); a schedule's task
  keeps a plain label. A thread's post has the thread's
  label on top, inside the bubble: its icon at 16, its name in 13 pt semibold `text-2`, the time of the post (or
  "step 2 of 5" while it works through a plan) in `text-3` and a chevron at the far end; the label opens the thread,
  and posts that follow each other from one thread carry it once. A peer's message is labelled with who sent it. In
  a thread a label names a message from outside it. An agent's own writing in its thread stays flat on the page, so
  a thread reads as a document and only messages are bubbles. Nothing hangs from a bubble: the connector line and
  its curve are gone. Swift: `Feed/Bubbles/GrayBubble.swift` (its column is `HugColumn`, so a label reaches the far
  edge without widening the bubble), `Feed/Bubbles/CoordinatorLabel.swift` and `Feed/Threads/ThreadLabel.swift`;
  web: `.cbub`, `feed/CoordinatorLabel.tsx`, `feed/ThreadLabel.tsx`.
- **Anything you can open is a pill** (design system 68). A thread named in a sentence, a thread the coordinator
  started, a pull request, a commit, a file and an output are white (`bg`) with a hairline (`sep`), so they stand out
  on the page and inside a gray bubble alike. A thread named in a sentence is its icon and its name on one pill 26
  tall that never breaks across lines; a name longer than the line is cut at its end (`ThreadLook.letters` on the
  Apple apps, an ellipsis on the web). A thread the coordinator started or moved is a row of its own, 44 tall (38 on
  the Mac): the icon, the name in semibold, the state in words at the far end ("Step 2 of 5", "Needs you" in
  semibold, "Failed", "Done · 12:10") and a chevron. A thread whose question is open has no row: the label over its
  question, its name and "asks", stands for it. Swift: `NamedText` and `TagRenderer` in
  `Feed/Prose.swift`, `Feed/Threads/ThreadPill.swift`, `GitChips.swift`, `Chip(opens:)`; web: `.ttag`, `.tpill` and
  `.chip.opens` in `thread-links.css`, `.gchip` in `git.css`.
- **A thread at rest reads Done** (design system 67). One wording everywhere a thread is named: once it is resolved,
  ready for review, or its turn has ended with something done and nothing waiting, its pill in the chat, its status
  line, its row in the Overview and its Details all read "Done" and the time, whatever its plan says,
  and the chat's status line no longer counts it as working. The rule is `ThreadVm.rested` in the client core. A
  thread still waiting for its first turn is not at rest.
- **The pane's edge drags** (design system 66). On the Mac and the wide web window the pane beside the chat is 400
  wide until you drag its left edge: never under 320, and the main column never under 400. An iPad's is 450 and
  stops at 360.
- **No daily brief.** The broker posts none, Settings has no row for it and a chat draws none: a `brief.posted`
  event in an old chat's history is skipped. The wire keeps the event and the two settings fields so old history
  and old apps still read.

Also in a chat: inline thread cards with a live thumbnail, question panels that answer inline (a confirmation
included), quiet lines (a move, a host switch, a model change), and a failure line with a Log chip. In a thread: the
plan in its capsule, each run of tool calls as one line that opens them (design system 66), and for a thread that
drives a screen the screen strip at the top. There are no sub-thread cards: every thread is top-level.

### Questions

Design system 71 (Dat, 2026-12-20: a choice should collapse "into a single choice after choose"). One panel (`QuestionPanel`) in the chat, the thread and the Inbox: a `bg-2` card, radius 22, 8 inside.

| State | What it shows |
| --- | --- |
| Open | The prompt in `text-2`, then the options as rows 56 tall. The recommended one is the accent row with "Recommended"; a confirmation and a machine ask have no accent row. Several questions show one at a time with "1 of 2" at the top right. The footer, 52 tall, is there only for Answer in your own words or a failed send with Retry |
| Held | One tap answers. The card folds at once and Undo stands at its right for five seconds, then the app sends the answer |
| Folded | One line a question: the header (else the prompt) in small `text-2` on one line, and under it a check and the answer in semibold `text`: the labels you chose, your own words last. A confirmation reads the command and "Allowed" or, with a cross, "Not allowed". A question closed without an answer reads "Closed", "Deleted" or "Deleted in the Inbox" in `text-2`. A chevron at the right |
| Peek | A tap on the folded card shows every question with its options again, read only: your answer on a fill with its check, the rest in `text-3`. The chevron, now up, folds it back |

There is no dimmed list of options, no summary of several questions and no "Answered" footer: the fold replaced all
three. The fold and the peek use the move motion. The words of the fold are one rule on each side: `answers.ts` on
the web and `QuestionFold` in the Apple apps' `AppRules`.

### A project asks to use a machine

Design system 72 (Dat, 2026-12-20: "shown as a dialog or permission prompt").

- **In the chat and the thread** (`MachineAsk`): the question panel with the machine on top: a `desktopcomputer`
  glyph on a 44 circle, the machine's name in semibold, and its system with Online or Offline in `text-2`. The prompt
  is "Use linux-02 for this project?". Three fixed rows: Allow Once ("This thread only", or "The next thread only"
  when the coordinator asks before a thread exists), Always Allow ("Every thread in Billing web") and Don't Allow. No
  accent row, no own words. Folded it reads the machine and its system in small, then "Allowed once", "Always
  allowed" or, with a cross, "Not allowed".
- **Always Allow is confirmed** with Face ID, Touch ID or a passkey before it folds; cancelled, the card is as it
  was. It has no Undo: the confirmation is the second look.
- **Several machines** in one ask are answered one at a time ("1 of 2"), and the answers are sent together.
- **In settings** (`AccessCell`): a cell whose value is a menu of Always, This thread and Ask. This thread shows only
  while it is the value, and cannot be picked: it comes from an Allow Once. A project's settings list every computer
  under Machines, the coordinator's own as plain words ("The coordinator runs here"); a computer's page lists the
  projects under Projects That Can Use It. A capability node is open to every project and has no cell.

### The plan

A thread's plan lives in its capsule (design system 69, Dat, 2026-12-17: "the plan has no top padding" and "zoom in
/ out transition on the plan is not smooth"). The capsule shows the thread's icon, its title and the count "2/5",
and a tap opens the plan under it:

- The capsule stays where it is, still showing the title and the count, and the steps drop from under it in the
  Panel motion as one glass card 10 below the nav row. There is no second header and no close button: the capsule
  closes it, and so does a touch outside, a drag up on the card (Apple) or Escape (web). The thread does not move;
  it dims to a third under the card, and the status line under the capsule steps aside while the plan is open.
- A step is one row, 17 pt (15 on the Mac and the web), two lines at most, at least 44 tall (40 on the web). Done is a check in
  `text-2` with the words in `text-2`; the step in hand is a dot in the accent with a soft ring and the words in
  `text`, heavier; to do is an empty ring; a failed step is a red cross. Nothing pulses. The rows fade in one after
  the other, 30 ms apart.
- The card is as tall as its steps up to eight (440 on the web), then it scrolls.
- A thread at rest shows every step done and counts "5/5", whatever its last plan said (`PlanCount` in AppRules,
  `planCount.ts` on the web).
- Apple: `Features/Thread/ThreadHead.swift` (the nav row, `PlanShown`, `PlanScrim`) and `PlanSteps.swift`. Web:
  `features/thread/PlanCapsule.tsx` around the kit's `ChecklistPin` (`styles/thread/plan.css`); the web no longer pins the
  plan over the conversation, so opening a thread shifts nothing.

## Inbox parts

Design system 65 (Dat, 2026-12-09: "UI looks very bad, maybe have a completely redesign of the inbox pages",
"especially in mobile"). The Inbox reads like a mail list: one row for each thing that waits for you, newest first,
and each row opens its own page, where you answer.

**The list.** One plain list on every app: no group headers, no cards, no buttons in a row. Questions, confirmations,
messages from threads, machine asks, setup steps and sign-ins are all rows, newest first. A step that asks has one row, its
question's. Empty, it is Mochi's idle scene and "Nothing needs you". Pull to refresh on iPhone and iPad.

| Part of a row (`InboxRow`) | iPhone, an iPad in a compact width, the web under 700 px | An iPad's desk (x 0.9) | Mac, the web at 700 px and wider |
| --- | --- | --- | --- |
| Avatar | The project's Mochi, 44. A sign-in, a computer that asks to join, or a machine a project asks to use, has its glyph on a `bg-3` circle | 40 | 28 |
| First line | The project, 17 semibold `text`; the age at the end, 15 `text-3`, tabular digits | 15 and 13 | 13 and 11 |
| Second line | The ask, 17 `text`, at most two lines: the question, the step in words ("Push the branch"), or "Use linux-02?" for a machine a project asks to use | 15 | 13 |
| Third line | Where it comes from, 15 `text-2`, one line: the thread's title or "Coordinator"; a command in mono | 13 | 11 |
| Space | 12 above and below, the screen's edge at the sides, 12 between the avatar and the text; the hairline `sep` between rows starts at the text | the same | On the web 6 above and below, 8 at the sides and between the avatar and the text, no hairline. On the Mac 8, 12 and 10, with the hairline |

A row has no fill. Pressed, it takes `fill`. On the Mac and the wide web the selected one is white 10% and the one
under the pointer white 5%, rounded 8.

**The item page** (`InboxItem`). Pushed on iPhone, iPad and the web under 700 px; beside the list on the Mac and the
wide web ([Inbox](03_layout_and_elements.md#inbox)). Its content is at most 560 wide.

- The bar: back, and Delete (`trash`) at the trailing end.
- The head: the avatar at 36, the project in 15 semibold and the thread or "Coordinator" in 15 `text-2` under it, the
  age at the end.
- The title: the ask, 28 semibold, up to four lines.
- A question: its options as rows under the title (the question panel without its card, `page` style), then Answer in
  your own words. One tap answers; Undo for five seconds, as everywhere.
- A machine ask (design system 72): the head's avatar is the computer's glyph, the title is "Let Billing web use
  linux-02?", then "Its agents will run commands and change files there." in 17 `text-2`, and one group of facts:
  Machine, System, Status and, when a thread asked, For with the thread. Allow Once is the main button, Always Allow
  second, Don't Allow in `danger` words: a column pinned to the bottom on iPhone, a row on the Mac and the wide web,
  where 1, 2 and 3 answer. Allow Once and Don't Allow leave the page with the toast's Undo; Always Allow confirms
  with Face ID and has none. Several machines step one at a time ("1 of 2"). Beside the Mac's Inbox list the row
  trails, as a dialog's buttons do, and the page stays with its buttons off while Undo is offered.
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

- Icons appear only on tabs, toolbar buttons, disclosure chevrons, status marks, the rows of the iPhone's Account
  card (a plain glyph before each name), a chip that opens a thread, and an agent's logo beside its name. Any other
  row or button with a label has no icon.
- An icon is drawn plain: the glyph alone, in the color of the words beside it. Never on a filled tile, square, disc
  or circle, and never inside a bordered or outlined shape (Dat, 2026-12-21: "ban the use of icon with outer
  background border", "Icon should be used plainly"). An agent's logo follows the same rule. The system's own glass
  toolbar buttons and the tab bar are chrome, drawn by the platform, and are not covered.
- Apple platforms use SF Symbols; the web uses Lucide (`apps/pwa/packages/ui/src/icons.ts`).
- A project icon is a neutral key on the wire (`design/icons.json`): database, table, globe, box, bolt, pin, timer,
  gift, doc, chart, each mapped to one SF Symbol and one Lucide icon, in one of seven colors.

## Avatars and the mascot

A project's avatar is a Mochi bust on a gray circle (`design/avatars.json`: twelve looks, three tones). Mochi itself
appears only at a few moments. Both are in [mascot.md](../mascot.md).
