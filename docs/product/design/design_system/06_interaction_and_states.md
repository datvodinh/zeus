# Interaction and states

What a screen does while it loads, when it has nothing, when the network is gone and when something fails; how
actions feel; and what keeps the apps usable for everyone.

## Screen states

| State | What the screen shows |
| --- | --- |
| Cached | The last content at once, from the device, while the session is checked in the background. Keys are never cached; signing out wipes the cache |
| Loading | Nothing for 300 ms, then gray blocks where the words will be, then the content fades in. No shimmer. A page that is pushed whole shows the blocks from its first frame |
| Empty | Mochi and one line, and one button for the first thing to make |
| Offline | The page's title says "Connecting" in place of its name, on the desk in the words beside or under it. What is cached stays readable, a little quieter |
| Failed | Mochi with the mood `error` (`offline` when the server is away), what could not be read in one line, and Try Again |
| Away | What stays on a machine that is off can't be read: the page says "Its messages are on X, which is offline." with Mochi asleep |
| Gone | "This thread is gone", for an address that leads nowhere |

The buttons in the bars stay where they are in every state.

## Work and waiting

- Nothing spins. What runs is told by Mochi's mood and tool and by the words beside it
  ([Mochi in a line](04_components_and_assets.md#mochi-in-a-line)).
- A pressed button stays in place while its request runs and says what came of it. A value on its way is half as
  strong after 300 ms.
- A finished turn says how long it took in its line. A failed one says why in red words, with Try Again where that
  helps.

## Sending

- Your message has its full color from its first picture, while it is still on its way.
- While offline it waits in its bubble, dimmed, and goes out in order when the connection is back.
- After three refused tries it stays with "Not sent" and Retry; holding it offers Edit and Delete.

## Undo

What can be taken back happens at once and waits five seconds before the app sends it. One capsule at the bottom says
what happened ("Deleted", "Allowed once", "Archived") with Undo; several of a kind are counted ("3 deleted"). Leaving
the app sends what waits. A refusal brings the thing back and says so for 4 seconds with Retry.

| What | How it is taken back |
| --- | --- |
| An answer in the Inbox; a message, a file, a schedule or a key deleted; a project archived | The Undo capsule |
| An answer in a chat or a thread | Undo under the answer |
| Merging a pull request | The button itself: Merge, Undo, Merging, Merged |

- **In the Inbox on the desk** the capsule stands in the middle of the page, 10 over the box of the item that is open now, so
  it never covers the next answer; a page without a box has it 20 from the bottom (24 on an iPad). In front of its words is
  the face of the project that was answered (24, 30 on an iPad), since another project's question stands beside it.
  Several of a kind have no face.
- **Some steps ask instead**, in a small sheet with one question: removing a machine, deleting a project with its
  data, a new backup phrase, turning the backup off.
- **Some ask for your passkey** (Face ID, Touch ID or a security key): a new machine, Always Allow for a machine,
  deleting a project, and what opens a machine further: scripts outside the sandbox, its real screen and pictures of
  it, its editor, a folder to work in. The sheet says what happens and its button is "Continue with Passkey". These
  have no Undo.
- Approvals never wait in a queue: offline, their buttons are off.

## Holding, swiping and scrolling

| Gesture | Where | What happens |
| --- | --- | --- |
| Hold | A message, a project, a thread, an Inbox item, a schedule, a file, lines of a change | Its menu. On Apple the system's, with the thing lifted; on the web's phone pages the same is drawn: the thing on a card, the page dimmed, the menu 10 under it or above it. A message has five reactions over its menu; a project shows a peek of its chat |
| Swipe left | An Inbox item, a project, a file that was deleted | Delete; Archive and Mute; Restore |
| Swipe from the edge | Any pushed page; on an iPad also a quick flick from the pane's edge while its page has a Back | Back |
| Drag the edge of a column | The list beside the strip and the pane, on an iPad as with a pointer | It gets wider or narrower and keeps that width. The page beside it goes along, and its words seldom break their lines on the way. Two taps give it its own width back |
| Scroll up in a conversation | Chat and thread | A round glass button over the message box brings you back to the end in one press, also while the page still glides |
| Touch the conversation | While the keyboard is up | The keyboard goes, and nothing else happens |
| Pull down | A list | It asks the server again |

What you typed stays in the box of each chat and thread while you move around the app.

## The desk's pointer

On the Mac and the wide web a pointer gets an answer before it clicks. An iPad has none of this.

| Under the pointer | What shows |
| --- | --- |
| A row | It fills with `hover`. The open row is `lens` |
| A message | React, Reply, Copy and More once the pointer rests on it, never while the conversation moves under it: beside your own, and over the upper right corner of what fills the width, the coordinator's cards and an agent's words. There they stand in the gap above it and cover no words. They take no room. From then on its words can be selected |
| A button with only an icon | Its name, and its key if it has one, after the system's pause |
| The edge of the list or the pane | The resize pointer. A double click sets the width back |
| Right-click | The menu of a hold, at the pointer, while what it is about stays lit |

## The desk's keys

Everything the window does has a command, and the common ones a key. On the Mac they are the menu bar
(`App/Commands`), with all of them listed under Help, Keyboard Shortcuts. The web answers the same keys with Command
or Control, less the ones a browser keeps for itself (`app/mac/keys.ts`).

| Command | Key | Mac, iPad | Web |
| --- | --- | --- | --- |
| New Project, New Thread, New Message | Command N, T, Shift N | Yes | The browser's own keys |
| Search | Command K | Yes | Yes |
| Hide or Show Sidebar | Control Command S | Yes | Yes, and Control Alt S where there is no Command key |
| Hide or Show the pane | Option Command I | Yes | |
| Threads, Files, Schedules | Command 1 to 3 | Yes | |
| Bigger, Smaller, Actual Size | Command Plus, Minus, 0 | Yes | The browser's zoom |
| Inbox, Agenda, Machines | Shift Command I, A, M | Yes | Yes |
| Back | Command [ | Yes | The browser's Back |
| Next Project, Previous Project | Option Command Down, Up | Yes | Yes |
| Project Settings | Command I | Yes | Yes, while not typing |
| Settings | Command Comma | Yes | |
| Undo | Command Z | Yes: your typing first, then what the capsule offers | Yes, while not typing |
| Find in Chat, Next, Previous | Command F, G, Shift G | Yes | The browser's Find |
| Allow, Don’t Allow | Command Return, Command Delete | Yes, for the question on screen | Yes; Control on Windows and Linux |
| A choice of a question | 1 to 9 | Yes | Yes |
| Stop the running turn | Command Period | Yes | |
| Mark as Done or Reopen the thread | Shift Command R | Yes | |
| Reload | Command R | Yes | The browser's own key |
| Keyboard Shortcuts | Command / | Yes | |

- Up and Down move through the icons of the strip, the projects, the Inbox, search, menus and the lists; Return opens,
  Delete deletes an Inbox item. Arrows typed in a field stay in the field.
- Escape closes one layer at a time: a menu, a popover, a dialog, search. On the Mac and the iPad it then closes the pane.
- The window is named after the open project, for the Window menu, Mission Control and a browser's tabs.

## Motion

Three springs and a fade, the `native.motion` tokens. Two things that move at the same moment move alike, because
both read the same one.

| Motion | What uses it | Length | Swift, web |
| --- | --- | --- | --- |
| Travel | Something goes from one place to another: a page, a segment's lens, a picture that opens | 0.44 s, a little bounce | `.travel`, `--travel` |
| Settle | Something changes its size where it is: the message box, words that unfold, a row that leaves | 0.36 s, no bounce | `.settle`, `--settle` |
| Snap | A control answers a finger: a press, a switch, a badge | 0.28 s, bounces | `.snap`, `--snap` |
| Fade | Something appears or changes in place | 0.18 s, ease out | `.fade`, `--fade` |
| Place | On the desk another place takes over: its page, the mark in the strip, the edge of the list, the pane | 0.2 s, ease out | `.place`, `--place` |

A pointer gets each spring a quarter faster.

- **What stays, stays.** From page to page the bars, the message box and the search button keep their place and
  change; a project's face goes from its row to the title. What only one of the two pages has, such as a question's
  card, goes with its page.
- **On a phone** a project, a thread, a file, an artifact and a live screen open out of the row you pressed and close
  back into it (`.zooms(from:)`). Any other page comes in from the right over the one it leaves, which moves back by 28%
  and dims. Tabs change at once, with every face on them.
- **A segment** turns its page: the new one comes from its side (64 on a phone, 28 on the desk), the old one leaves the
  other way as it fades, and each keeps where you were in it (`Turning`).
- **Nothing cuts.** A line of words that changes, a row that comes or goes, a sheet's next step, a button that becomes
  another: each moves with settle or fades. A list that changes keeps its other rows in one piece (`.geometryGroup()`).
- **Signing in opens the window.** The sign-in page is one pane of glass over two slow, soft lights (no pane on a
  phone). Mochi comes first, then its words, then the ways in. While GitHub has the word, the button turns to glass
  with a light round its edge (1.9 s a turn) and only Cancel stands under it. Once you are in it shrinks to a circle
  and draws a check; after 0.8 s the pane grows over the window as it fades, the app comes out of the depth (on Apple
  devices from behind a blur that clears, for scaling the app would move its bars), and Mochi flies to its seat on the
  account button (0.72 s). Signing out is the same way back. What fails is said where Mochi greets, and it shakes its
  head once; Cancel says nothing. A page opened while signed in shows none of it. Under Reduce Motion all of it only
  fades (`features/onboarding/gate`, `Features/Onboarding/SignIn`).
- **On the desk another place shows through the old one.** Its page is whole and at its last width in the first picture, where
  you left it, and nothing in it moves. The old page lies over it, keeps its own width and fades away in 0.2 s, so the window is
  never empty between them, nor darker (`Takeover`, `Swap`). In the same time the mark behind the icon goes to the new
  one, the edge of the list glides over the page to where it belongs, and a pane goes out with what it had in it. The time
  begins once the new page is drawn. The place you press last wins at once, and nothing waits in a line. The old page
  stays as it was when you left: one you delete does not say that it is gone while it fades (`StillContext`).
- **From one project to another** the new page comes from 10 below or above, as it lies in the list. In the pane a level deeper comes 24 from the right, a tab 28 from its side.
- **On a Mac** a place opens as you press its icon or its row in the sidebar, not as you let go. A chat you were in lately needs no
  movement: it is there in the next picture, at its end, as you left it.
- **The box and the question** are one shape: it grows from its old height with its bottom in place while the words
  change by a fade. The conversation over it makes room in the same movement, also when you answer and it is the box
  again.
- **What unfolds** opens under your finger: its first line stays where it is, and what is under it makes room. A
  conversation that fits on the page stands at its end, so there the lines above make room, in the same movement.
- **The keyboard leads.** What moves because of it uses its curve (`Animation.keyboard`, `lib/window/keyboard.ts`): the
  box grows to two rows and the end of the conversation rises with it, in one movement. The words keep their distance to
  the box in every frame, in a chat of one line as in one of many screens (`FeedLaying.least`). What has to make room,
  as Mochi over a new chat, gets smaller with the keyboard and is never cut away (`Yields`).
- **A conversation moves as one page.** A new message slides in from under the box, and the line of what runs with it,
  while the others rise to make room. What is above a message you delete comes down into its place. An answer comes out
  from behind the line of what runs, which stands still, and a long one comes in as its last page. All of it starts where
  it stood and goes the same way at the same time, so no gap opens and nothing lies over anything (`Rides`,
  `lib/window/rows.ts`). The button to the end glides there in one movement of 0.46 s, from however far up (`Glide`).
- **What you read stands still.** When the pane or the sidebar comes, goes or is dragged, or you drag the edge of the
  window, the words of a conversation take their new lines once and keep their place on the page. Only what they are drawn
  on gets its new size, in one movement with the column and the message box ([the rules](../../apps.md#the-chat)).
- **The strip and the header stand still** while a list or a pane comes and goes beside them.
- **Every frame counts.** The iPhone app asks for 120 frames a second where the display has them. Pictures are decoded
  away from the main thread, and Mochi's movement is played by the system from pictures drawn once
  ([mascot.md](../mascot.md)).
- Under Reduce Motion nothing travels: what would move is in its place at once, and Mochi holds a picture. The springs
  do that themselves (`Theme/Motion.swift`, `base.css`), so no screen asks. Another place still fades in.

## Feedback on iPhone

A haptic goes with something you did or waited for, and never with scrolling: sending and stopping, an answer
(allowed: success, not allowed: a firm tap), a merge, a machine added, a passkey confirmed, a copied code, a turn that
ended while you watch, a failure.

## Accessibility

- **Contrast** is kept by `tools/lint/colors.mjs` ([Checks](02_colors_and_typography.md#checks)).
- **Text size.** Five steps for the whole app ([Text size](02_colors_and_typography.md#text-size)). At the two
  largest a pair of answers stacks and tiles stand in one column.
- **State is never color alone.** Red words say what failed.
- **Mochi is silent.** A face is hidden from VoiceOver where words beside it say the same; where it stands alone it
  has a label.
- **VoiceOver says each thing once.** A control with only an icon has its name; a chosen row says it is selected; a
  value that is on its way says so.
- **What is covered is out of reach.** While the plan lies over a thread, VoiceOver finds the plan and not the page under it.
  In Swift that is `accessibilityHidden(true, isEnabled: covered)`. With `accessibilityHidden(covered)` a page that nothing
  covers says `false`, which takes back the `true` of a shade inside it: VoiceOver finds the shade, and it has no name.
  SwiftLint refuses that form.
- **Identifiers** for tests go on the control itself. A place that only holds others uses `.region("id")` in Swift, a
  point that exists in Debug builds only.

## Words in the interface

- A label, a value, a button. No description under a control unless a consequence can't be seen from it.
- A button says its action in a few words: Run Now, End Control, Try Again.
- A question is a sentence with a question mark, and its answers are "Don’t Allow" and "Allow" or the choices
  themselves. Nothing is marked as recommended.
- What failed is one line ("Couldn’t load the Inbox"), said with what helps.
- What was refused is said with why: "Couldn’t start the project: Mini is offline". An app words a refusal itself only
  when its words say as much as the broker’s; every other one shows the broker’s message. No refusal is only "failed".
- A computer that runs agents is a **machine**. An agent is named by its product, a model by its name.
- Apostrophes are curly. An ellipsis ends the name of a command that asks for more before it is done (Move…,
  Forward…, New Thread…, Remove…); one that acts at once has none.
- In the Mac's menu bar a command keeps its place and is gray when it can't be used, and says what it will do now
  (Show Plan, Hide Plan). In the menu of a thing it is left out.
- The product's name comes from `product.json`, never a string in a screen.
