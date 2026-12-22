# Interaction and states

What a screen does while it loads, when it has nothing, when the network is gone and when something fails; how
actions feel; and what keeps the apps usable for everyone. The Apple apps implement all of it
(`apps/apple/README.md`, Screen states); the web follows the same rules where it has the screen.

## Screen states

| State | What the screen shows |
| --- | --- |
| Cached | The last content at once, from the device, while the session is checked in the background. Connections are never cached; sign-out wipes the cache |
| Loading | Nothing for 300 ms, then a skeleton for at least 400 ms, then a 200 ms cross-fade to the content. A thread's page, which is pushed whole, shows its skeleton from the first frame and cross-fades as soon as the thread is ready (design system 67), so the push never lands on an empty page. Skeletons are bars and blocks with one shared sweep; thumbnails show ghost window chrome. Chat and thread skeletons sit at the bottom, like the feed |
| Empty | The page's own scene (240 x 160 pt, monochrome with one white accent and one slow motion), then one line (24 pt semibold) and at most one tinted-glass button: New Project, New Schedule, Add Machine, Add Connection. Inbox, threads and files show the line only. Search shows `No results for "…"` |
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
- After three refused tries it stays with a red ! ("Not sent · Retry"); a long press deletes it.

## Approvals

- Approvals never queue: offline, their buttons dim to 30%.
- An approval is a plain Approve; it asks for no passkey.
- Approving shows an Undo toast. A refused approve or deny brings the row back and shows the failure with Retry
  for 4 s.
- A setup step (a computer asking to join) is approved only in the Inbox. A confirmation is a question: its panel
  answers it in the chat, in the thread or in the Inbox ([apps.md](../../apps.md#web-app)).

## Deleting

- Deleting acts at once and waits out five seconds of Undo before the app sends it: a message reads "Deleted ·
  Undo" under where it was; an Inbox row closes and the toast says "Deleted" with Undo
  ([Delete from the Inbox](04_components_and_assets.md#inbox-parts)). No confirm.
- An Inbox row is swiped left on iPhone, iPad and the Mac's trackpad, right-clicked on the Mac, dragged on a touch
  screen on the web, or deleted with the trash button that shows on hover on the web, or with Delete on its page.

## Holding, swiping and scrolling

Every gesture does what the same gesture does in Apple's own apps, so nothing has to be learned
(owner, 2026-12-09: the project row's hold is the benchmark).

| Gesture | Where | What happens |
| --- | --- | --- |
| Hold | Any message, a thread link, a project row, an Inbox row, a schedule row | The system's menu: the item lifts in place, the rest dims (no blur), and the menu is Liquid Glass with no fill of its own. A message's menu starts with the five reactions in one row, then Reply, Copy, Forward, Edit (yours) and Delete in red. A project row shows its chat as the preview with Pin, Mute and Archive. A thread link lifts into a peek of the thread (title, where it stands, its latest words) with Open, Resolve or Reopen, and Stop while it runs. An Inbox row offers Delete; a schedule row Run Now and Pause or Resume. Never a hand-drawn menu or dim |
| Swipe right | A message | Reply: the message follows the finger up to 56, the reply arrow fills in beside it, a tick, and letting go puts the reply card in the composer: a reply arrow, the message's first line and an × (no bar, no "Replying to" words), for your own messages as for anyone's. Starts only from a sideways swipe away from the screen's edge, so the back swipe and scrolling are untouched |
| Swipe left | A project row, an Inbox row | The row's actions (Pin, Mute, Archive; Delete in red, a full swipe deletes) |
| Swipe from the edge | Any pushed page | Back. A project's chat is a plain push, as in Messages: pulling the chat down scrolls it and never closes it. Only a card that is recognized by sight (a thread card) zooms into its page |
| Scroll up in a feed | Chat and thread | More than 60% of a screen from the end, a 44 Liquid Glass circle (tinted with the page at 55%, so its arrow reads over a white bubble) with a down arrow sits centred 12 above the composer, and one tap takes you all the way back in about a quarter of a second. It takes the tap while the feed still glides from a flick too: the tap stops the glide and lands on the end at once (`FeedScroll.toBottom`; Dat, 2026-12-21: it "only works when I completely stop"). New activity while you are up turns it into the New activity capsule; an open question off screen into the accent question capsule. The three share one place, so only one shows |
| Tap the feed | Chat and thread | Hides the keyboard, as does dragging the feed down |
| Tap outside the name | New Project | Hides the keyboard, as do the start of a scroll and Done on the keyboard. What was touched still acts, and with the keyboard up the form scrolls when the repositories have no room |

The web app and the desktop app do the same, with a pointer's gestures where a finger's are missing
(`apps/pwa/app/src/components/menu/`, owner, 2026-12-10: as seamless as the iPhone):

| Gesture | Wide window (700 px and up) | Phone width |
| --- | --- | --- |
| Right-click (Control-click, the menu key) | The same menus as the hold, as one glass panel at the pointer with no dim, as on the Mac: a message's reactions in a row, Reply, Copy, Forward, Edit, a line, Delete in red; a project row's Pin, Mute, Archive; an Inbox row's Delete; a schedule's Run Now and Pause or Resume; a thread link's peek, Open, Resolve or Reopen, Stop. The arrow keys move through it, Escape or a click outside closes it | |
| Hold (450 ms, a finger that moves is a scroll) | | The page dims (no blur) except what was held, and the menu grows out under it (over it when there is no room), 0.22 s; the finger lifting does not tap it |
| Reply, Edit | The card in the box: a reply arrow (a pencil and "Editing" for an edit), the first line, an ×; Escape drops it | The same |
| Scroll up in a feed | The 44 glass circle, centred 12 above the box (12 above Resolve when it shows), fading in; one click goes to the end as it is when the scroll settles | The same |
| Swipe from the edge | | Back, in the installed app only (a browser tab's own swipe already goes back) |

What you typed stays in each chat's and thread's box while you move around the app.

## The desk's pointer

On the Mac and the wide web a pointer gets an answer before it clicks (Dat, 2026-12-20; the sizes are in
[Scale](01_foundations.md#scale)). An iPad's desk is touched, so none of this shows there.

| Under the pointer | What shows |
| --- | --- |
| A row: in the sidebar, the pane's lists, Inbox, search, a menu | The row fills white 5% with corners of 8. The open or selected row is white 10%. Rows have no chevron: the fill says a click will open it |
| A message | Its menu's first actions at its top corner, one click away: React (the five reactions), Reply, Copy and More, which opens the rest of the menu. The bar fades in, takes no room, and stays while the focus is in it. Right-click still opens the whole menu |
| A thread named in the chat | The 32 row fills. It has no chevron |
| A toolbar button, a button with only a glyph | Its name, and its key if it has one, after the system's pause |
| A column's edge (the sidebar's, the pane's) | The resize pointer, and a line on the edge while you point at it or drag it |
| A long list | The scroll bar, as the Mac's own setting says; never hidden |

## The desk's keys

Everything the window does has a command, and the common ones a key (Apple, The menu bar: "it's important to list
them in the menu bar"). On the Mac they are the menu bar (`AppCommands`); the web answers the same keys with
Command or Control, less the ones a browser keeps for itself (`app/mac/keys.ts`).

| Command | Key | Mac | Web |
| --- | --- | --- | --- |
| New Project | Command N | Yes | The browser's own key |
| New Thread | Command T | Yes | The browser's own key |
| New Message | Command Shift N | Yes | |
| Search | Command K | Yes | Yes |
| Hide or Show Sidebar | Control Command S | Yes | Yes, and Control Alt S where there is no Command key |
| Bigger, Smaller, Actual Size (the Text size steps) | Command Plus, Minus, 0 | Yes | The browser's zoom |
| Chat, Threads, Files, Schedules | Command 1 to 4 | Yes | |
| Inbox | Command Shift I | Yes | Yes |
| Machines | Command Shift M | Yes | Yes |
| Back | Command [ | Yes | The browser's Back |
| Next Project, Previous Project | Command Option Down, Up | Yes | Yes |
| Project Settings | Command I | Yes | Yes, while not typing |
| Pin or Unpin, Mute or Unmute, Archive the open project | | Yes, in the Project menu | The row's right-click menu |
| Reload | Command R | Yes | The browser's own key |
| Resolve the thread in the pane | Command Shift R | Yes | |
| Stop the running turn | Command Period | Yes, from the message box | |
| Stop the thread in the pane | | Yes, in the Thread menu | The thread's menu |
| Delete the Inbox item | Command Delete | Yes, the item beside the list | Delete or Backspace on the row that has the focus |
| Undo what a toast offers to undo | Command Z | | Yes, while not typing |
| Find in Chat, Find Next, Find Previous | Command F, G, Shift G | Yes | The browser's Find |

- Next Project and Previous Project follow the sidebar's order and stop at its ends. With no project open, Next
  opens the first.
- Up and Down move through Inbox's list, search's results and the sidebar, and on the web through the pane's lists
  too (threads, files, schedules); Return opens the row as a click does. The Mac's sidebar takes the arrows after a
  click in it and opens each place as it goes. Arrows typed in a field stay in the field.
- Escape closes one layer at a time: a menu, a dialog, search, then the pane. In a dialog Escape is Cancel and
  Return is the main button.
- Details and New Thread from Here are in the Mac's Thread menu without a key.
- The window is named after the open project, for the Window menu, Mission Control and a browser's tabs; with no
  project open it has the app's name.

## Feedback

| What | How |
| --- | --- |
| Press | A card presses to 0.97 |
| Counts | A badge counts with a numeric transition |
| Copy | "Copy Command" turns into "Copied" for 1.5 s |
| Refresh | Pull to refresh on Projects, Inbox, Schedules, Files, Machines, Agents, Connections and Threads |
| Haptics (iPhone only) | A picker change ticks, Approve plays success, Deny a rigid impact, a failed run a warning. Also on send, stop, needs you in an open thread, turn done, copy and machine paired |

## Motion

- There are four motions and nothing else (design system 69, Dat, 2026-12-17: "audit everything for maximum
  smoothness"). Two things that move at the same moment move alike, because both read the same motion, never a
  timing of their own:

  | Motion | What uses it | Length and curve |
  | --- | --- | --- |
  | Fade | Something that appears or changes in place: a mark, a count, a label, a pressed state, a row of the plan | 0.18 s, ease out |
  | Move | Something that changes size or place: a message unfolding, a row arriving or leaving, the message box growing a row | 0.3 s spring with no bounce |
  | Panel | A surface that opens over the page (the plan, a sheet, a menu), and the same surface leaving, which is quicker | 0.36 s in, 0.22 s out |
  | Page | One page to the next | The system's push and zoom on Apple; on the web the moves below |

  The lengths are the `native.motion` tokens. On Apple they are `Animation.fade`, `.move`, `.panelIn`, `.panelOut`
  and `.panel(opening:)` (`DesignSystem/Motion.swift`); on the web `--fade`, `--move`, `--panel-in` and
  `--panel-out` (`packages/ui/src/styles/motion.css`). A loop that only shows life (the working pulse, the
  shimmer, Mochi) keeps its own pace.
- The keyboard leads. What moves because the keyboard moves (the message box changing between its two shapes) uses
  the keyboard's own curve, `Animation.keyboard`, so the box and the keyboard arrive together.
- One slow motion in an empty scene, and 0.25 s between Mochi's states.
- Nothing moves the layout. A row that opens does not move its own line, and an open row stays open when it
  scrolls away and back. The plan opens over the thread, which holds still under it. Folded text (a brief, a
  relay) and a group of steps opened under its line open and close in the Move motion.
- On the web (`app/styles/interaction/motion.css`, view transitions; design system 67): at phone width a pushed page
  is solid and slides in from the right over the one it leaves, which shifts a third left and dims, 0.3 s. Going
  back is the same move in reverse, from the browser's Back and from the page's own Back button alike, and both
  pages stay on screen until it ends; moving between the tab bar's pages has no motion. On a wide window a change
  inside the main column or the pane cross-fades, 0.15 s. The pane opening or closing is one move of the window's
  own, 0.25 s: the pane slides in whole from the right while the chat column narrows with it, and slides back out
  while the column widens (`usePaneMove`, `--pane-shown`); under 1000 px the sidebar tucks away in the same move.
  The browser draws no cross-fade over it. A sheet rises from the bottom on a phone, and on a wide window fades in
  growing from 96%. Under Reduce Motion all of it fades, and the pane opens and closes at once.
- A touch outside the message box closes it (design system 67, Dat, 2026-12-15: "when I click outside the input box,
  it should minimize"). On iPhone and iPad any touch outside the box while the keyboard is up, on a message, a line of
  calls, the header or the status line, puts the keyboard away, and so does the start of a scroll; the box folds back
  to one row with the keyboard, your draft in it and Send still lit. The two shapes are one bar
  (`Feed/Keyboard/ComposerLayout.swift`): the plus, the mic and Send slide between their places and the capsule
  fades, and nothing is taken out and put back. A touch on the conversation does
  nothing else: it opens no menu, link or thread, and the next touch acts as usual (`TouchClosesKeyboard`). On the
  web at phone width the box is one row at rest, with the model capsule put away, and two rows while you write; a
  touch or click outside puts it at rest and drops the focus (`useWriting`). Between the two the bar grows or
  shrinks and its parts slide in the Move motion while the capsule fades (`useSlide`). On the Mac and the wide web the box is
  always two rows ([The message box](03_layout_and_elements.md#the-message-box)).
- On the web the conversation fades out from 12 above the message box and never shows around or under it
  (`.cshade`, sized by `--ctop`), as the iPhone's does (`BottomFade`).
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
- **VoiceOver says each thing once.** A glyph beside its word is hidden from VoiceOver; a glyph that stands alone
  (a thread chip's state, a round Close or More button) says its word. A view with a tap says it is a button, and
  a chosen row says it is selected. In the Apple apps SwiftLint checks the glyphs and the taps
  (`accessibility_label_for_image`, `accessibility_trait_for_button`).
- **Identifiers** go on the control itself, never on a container.

## Words in the interface

- No helper or description text. A label, a value, a button.
- A button says its action in a few words: Run Now, Open Thread, Take Control, Hand Back, Try Again, Pair Later.
- A status is a short word beside its glyph. Never "Thinking"; a waiting feed says "Waiting for you".
- An error names what failed in one line ("Couldn't load Inbox", "Not sent · Retry").
- Machine and harness names stay out of chats and lists; they appear in a thread's Details and in Settings.
- The product's name comes from `product.json`, never a string in a screen.
