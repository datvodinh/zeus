# Components and assets

## The component set

This table is the list of shared parts, with the name of each in Swift and on the web. A new shared part adds its row.
The kit is `@app/ui` on the web and `DesignSystem` on Apple; parts that know the product (a thread's row, a file's
tile) are in `apps/pwa/app/src/components` and `feed`, and in `App/Sources/Common` and `Feed`. A part that is not here
has the same name on both sides.

| Part | Swift | Web |
| --- | --- | --- |
| A group of rows, its word above, its note below | `Rows(_:note:)`, `Head`, `Note` | `Rows`, `.sec`, `.note` |
| A row | `Cell` | `Row` |
| A row with a switch, a choice, a tick, a time | `ToggleCell`, `PickCell` over `PickMenu`, `TickCell`, `TimeCell` | `Row` with `Toggle`, with a menu, `PickRow`, `TimeRow` |
| The word over a part of a list, with how many are in it | `ListHead` | `Listed` |
| Buttons | `.quiet`, `.main`, `.bare`, `.danger` (`Capsules`) with `.wide`, `.small` | `Button`, `.btn` |
| A round button | `RoundButton` | `IconButton`, `.ib` |
| Segments, and the tabs of the pointer desk with a box around the chosen one | `Segments` | `Segmented`, `.seg`, `.tabs-in` |
| A field | `.field()` | `.field` |
| A count | `Badge` | `Badge` |
| A sheet or dialog | `SheetPage`, `ConfirmSheet`, `PasskeySheet` | `Sheet`, `Confirm`, `PasskeySheet` |
| A page's bar | `.bar(BarName(...))`, `SegmentBar` | `Page`, `PageTitle` |
| A list beside the strip of icons, under its title | `SideColumn` | `SideList` |
| The line between the parts of a window | `Seam` | `--line` in `window/frame.css` |
| A pane that floats | `FloatingPane` over `PanelBack` | `.pane.panel`, `.rim` |
| An empty page, a page that failed | `Nothing`, `Trouble` | `Nothing`, `Gone` |
| Mochi | `Face` | `Face` |
| The Undo capsule | `UndoCapsule` over `Later` | `Light` over `lib/later.ts` |
| A command to copy | `CommandBox` | `Command` |
| A menu | The system's, `MoreMenu`, `MenuTick` | `ContextMenu`, `MoreMenu` |
| Gray where words will be | `Bone`, `RowBones`, `ThreadBones` | `.bone` |
| The message box, the model in it | `MessageBox` in `Dock`, `ModelPill` | `Composer` in `Dock`, `ModelPopup` |
| Your message | `Mine`, `MineBubble` | `Mine`, `YouMessage` |
| What an agent says, a long one folded | `Says`, `SaysCard`, `FoldLine` | `Says`, `Folded` |
| A file, a folder or an artifact in a list, and small under the thread that made it | `FileRow`, `FileChip` | `FileRow`, `FileChip` |
| What a message brings along: a file, an artifact, a pull request, a link | `FileBox` in `FileBoxes` | `FileBox` in `.fboxes` |
| What something is, drawn in two grays | `KindMark` | `KindIcon` |
| A line on a curve, and the name of a thread on it | `Curved` over `Curve`, `ThreadName` | `.curved` over `Curve`, `ThreadName` |
| A question, and the box that becomes it | `Ask`, `AskOr` | `Ask`, `AskOr` |
| The button in a card's corner that puts it away | `Corner` | `Corner` |
| A card that leaves when it is closed | `FadesOut` | `Unfold` with `still` |
| An agent's sign-in, with its code | `SignInSheet`, `SignInCode` | `SignInSheet`, `SignInCode` |
| What a sheet waits for, in one line | `WaitLine` | `WaitLine` |
| A machine that joins, until you allow it | `PairCode`, `PairStep`, `PairSays` | `PairWaiting`, `PairProgress`, `PairFailed` |
| A live screen | `ScreenView` | `LiveScreen` |

## Rows

- A row is words: the label, what it is worth at the right in `text-2`, a second line under the label if it needs one.
  On a phone it is at least 54 high, on the pointer desk 34.
- A group on a page is one card, its hairlines starting at the text. A list of things (projects, threads, keys)
  lies on the page without a card.
- A row of settings that opens more ends in a chevron, one that opens a choice in a small up and down mark after its
  value. A row of a list (a project, a thread, a file) has neither.
- A refusal stands in the row, in red, in place of the second line. A value on its way is half as strong until the
  other side has it.
- In the Mac's Settings window the same rows draw as a form: label column, control, no cards (`\.asForm`).

## Buttons

| Kind | Look | Use |
| --- | --- | --- |
| Main | The accent, words 600 | The one main button of a page, a sheet or a question |
| Quiet | A gray capsule: `raised` on the page, `fill` on a surface | Every other button |
| Bare | Words alone | Cancel, a third way out |
| Danger | A gray capsule with red words | What removes or stops |

- A button is a capsule with words, 50 high on a phone, 44 on an iPad, 28 on the pointer desk; small ones are 36 and
  24. Pressed, it shrinks to 0.965. It has no icon.
- A button says its action ("Run Now", "End Control"), and after it what it did ("Copied", "Allowed").
- **A round button** is an icon in a circle of 44, 40 on the pointer desk: glass over content, plain on a surface. In the
  header of a window for a pointer it is a plain icon on a place of 28
  ([The header](03_layout_and_elements.md#the-header)).

## Sheets, menus and popovers

- A sheet asks for one thing. X at the top left, the title in the middle, the answer at the foot. What removes
  something asks in a small sheet with the question in the round face.
- What does not fit in a sheet scrolls between its title and its foot, and fades at the end where it goes on.
- **A menu holds words.** What removes comes last, in red, after a line. On the web a menu is one glass panel: on the
  desk at the pointer, on a phone under what you hold, with the rest of the page dimmed. On Apple it is the system's.
- **A choice** opens at its value as a list with a tick on what holds.

## Mochi in a line

While an agent works the end of the conversation is one line: Mochi with the mood and the tool of what happens now, and
beside it the words of the step ("Running the checkout tests"), in a chat with how long the coordinator has been at it
once that is a minute ("Thinking, 8 min"). When the work ends Mochi leaves. In a thread the words
that say how it stands remain ("Done in 4 min", "Paused"); in a chat the line goes. The conversation above it keeps its
place while it comes and goes. Its look and moods are in [mascot.md](../mascot.md).

## The message box

One box in the chat, a thread and a new thread: glass, your words, the plus, the model, dictation, Send.

- The plus opens what you can add. On an iPhone and an iPad it is a sheet: your latest photos in a row to tick, once you
  let the app see them, then Camera, Photos, Files and Project Files, and New Schedule. On the pointer desk it is a menu
  with Files and Project Files.
- What you add stands over the words as a tray, a photo as its picture and a file with its icon and name, with an x each;
  one that did not go up says so and can be tried again. Files and pictures can be dropped on the page or pasted.
- While you write on a phone the model stands in the box by its name, as on the desk; pressing it opens the list.
- A reply, a line of a file or a message being edited stands in the box above the words, with an x.
- The words stay in the box of each chat and thread while you move around the app.
- In a thread the box has no plus. Beside a file it asks about the file.

## Chat and thread parts

**Who speaks is told by the side and the ground.**

| Who | Look |
| --- | --- |
| You | A bubble in the accent at the right, at most 312 or 88% of a phone, 72% on the desk |
| The coordinator, in the chat | A card in the page's card gray, no name and no face. One whose words fit in one row is as wide as they are and as high as a message of yours. Any other goes across the whole conversation on every device, its edges the message box's |
| A thread, in the chat | The same card, with the thread's name on a curve above it |
| An agent, in its thread | Plain words on the page: a thread reads as a document |
| What a thread is told | A `bubble` gray bubble at the right with the project's name small under it |
| How a thread started | A quiet line in the middle, your own message if you started it, then the brief |

- **Markdown** is drawn in blocks: headings, lists, tasks, quotes, code with a head and Copy, tables that scroll
  sideways, pictures. Code in a sentence is a faint chip. A thread, a pull request, a commit and a file named in a
  sentence are links in the words, not boxes.
- **Long words fold.** A brief or a note over six lines, and a relay, show their start with "More" under them, and
  open in place at their first line. "Less" folds them.
- **A thread in the chat is its name on a curve**, a thin line in `text-3`. Above what a thread says or asks the curve goes
  up to its name, 8 over the card. Under the words of the coordinator it goes down to each thread they started, 9 under
  them and 7 apart, and one line leads from curve to curve. The coordinator starts a thread first and writes about it
  after: until the words come the name stands alone at the left, and the words come over it. One that a schedule started
  stays alone. A tap opens the thread, a hold has its menu, and on the desk the name of the thread that is open beside the
  chat is in the color of text. How it goes and the picture of its screen are in the project's Threads, not here.
- **What the coordinator told a thread** is "Told Fix currency" on such a curve. It opens in place to the words that were
  sent, in `text-2`, with Open Thread under them. On the thread's own page what it sent is a quiet button, "Sent to the
  project".
- **That a thread failed** never stands in the chat. The coordinator says in its own words what it means for you; the reason
  and Run Again are on the thread's page, and the thread stands under Needs you in Threads.
- **What a message brings along** (a file, an artifact, a pull request, a link, a run of a schedule) stands 8 under its words,
  each in a box as wide as its own words: what it is as an icon, its name, and one line under it ("Table, 140 B",
  "Slides", "#128, open, +41 −3"). A box is 50 high on a phone, 48 on an iPad and 40 on the pointer desk, its corners 0.32
  of that, and at most 280 wide, `raised` with a hairline around it. On a phone files and artifacts are one row that
  scrolls to the edges of the screen; pull requests and links there, and everything on the desk, go on in the next line.
- **A file you send** is the same box at your side, above your words. A photo you send stands as the photo.
- **Under a message**: "Not sent" with Retry, "Edited", who it was forwarded to, the reactions.
- **Actions on a message** are Reply, Copy, Edit (yours), Forward and Delete under five reactions
  ([holding](06_interaction_and_states.md#holding-swiping-and-scrolling)).

### Cards that suggest

A card that asks for something you did not start has an x in its corner: "Choose a repository" in the chat of a project
without one, a sign-in in the Inbox. One press closes it, and the page closes the gap in one movement.

- **Closed is closed.** It goes from every device and does not come back by itself. A sign-in's card returns when you press
  Sign In, or when an agent that started after you closed it needs the sign-in.
- **What it offered stays where you would look for it**: the repository under Code in the project's settings, the sign-in on
  the agent's and the machine's page.
- An agent's question and a step to allow are not such cards: they are answered, or closed with Delete in the Inbox.

### A thread's page

From the top: the title with how far the plan is ("2/5"), one line with how the thread is (the step in hand, "Needs
you", "Ready for review"), and while it works on a screen the strip: the picture of it, the machine, and what it does
there. The strip opens the screen. Then the conversation. What it needs from you is a card at the end of the
conversation: a question, or why it failed with Run Again. The message box stays under it.

The page is the same on a phone and on the desk. On the desk the line stands in the title, under the name, and the strip
is at most 480 wide: glass over the conversation on an iPad, under the header's line in a window for a pointer.

### Steps

- What an agent does between its words is one quiet line that says what happened ("Ran 2 commands, edited 1 file").
  It unfolds in place into a list of steps; a step unfolds into its command, its result, its lines or its picture.
- A step says what it did, with a file's name in code and at the far end what came of it ("+12 −3", "4 s", "failed" in
  red). Steps of one kind that follow each other are one ("Read 5 files").
- The agent's own bookkeeping is left out, and in the chat what has a line of its own there, such as a thread that was
  started or told something. While work runs, only the last line of the conversation moves.

### Questions

A question grows out of the message box: the box widens its corners, the message slides away and the question stands
in it, in the round face, with who asks above it. The box comes back when it is answered. On a thread's page it is a
card at the end of the conversation instead, and the box stays ([A thread's page](#a-threads-page)).

| Kind | What it shows |
| --- | --- |
| Yes or no | The question, the command or facts in a sunken line, and a pair: "Don’t Allow", "Allow" |
| A choice | The options as rows of one press, then "Answer in your own words". Several questions come one after the other |
| A machine for a project | "Use linux-02 for this project?": Allow Once, Always Allow, Don’t Allow. Always Allow asks for your passkey |
| A sign-in, a machine that wants to join | In the Inbox only |

- One press answers. The answer stands in the conversation as one line with Undo for five seconds, then it is sent.
- In a chat the question can be folded to write a message instead.
- In the Inbox the first item is open as such a card, the others are rows. On the desk the item is the chat or the thread
  itself, with the question in its box.
- The Lock Screen and the Dynamic Island show the same question with the same pair, for yes or no only
  ([apps.md](../../apps.md)).

### The plan

A thread with a plan says how far it is in its title ("2/5"). Pressing the title opens the plan over the page, which
dims behind it: one glass card with a line for each step. Done has a tick and quieter words, the step in hand has the
project's Mochi at it while the thread works, what is to come has an empty ring. A thread at rest shows every step done.

## Inbox parts

- **An item** is the project's face (a machine's picture for a machine that wants to join), the question in two lines
  at most, the project and the thread, and the time. On the desk who asks and the time stand over the question, and the
  one fact it is about under it, in one line of code (`text-2`, half a point under the small words): the command that
  would run, the code to compare or the code to type. A plain question has no such line.
- **The open item** adds what it is about: the command, the facts, the words of the message, a code to compare, and
  its answer. "Ask Why" writes the question into the chat's box. On a page of its own a code is 30 high on the Mac and the
  web and 34 on an iPad, and its two buttons share the width of the card.
- What you answered leaves the list at once and the next item opens; Undo brings it back open. Delete is a swipe on a
  phone, a key and a menu on the desk: a question closes without an answer, a step counts as Don’t Allow, a sign-in's card
  is put away as with its x.

## Lists

| Row | What it says |
| --- | --- |
| Project | Face, name, the time, and under them the last words in it or its repository, brighter while it asks or has something new |
| Thread | Name and what is happening or happened, the plan's count ("2/4") before the step while it works, "Needs you" while it asks. In a project's Threads on a phone its Mochi stands in front while it works, else a plain bubble, and the time at the end. On the desk nothing stands in front: the live picture of its screen or its Mochi stands at the end while it works, else the time. A failed thread's line is red |
| Machine | A tile: the live picture or the machine drawn in grays with Mochi on it, the name, what it does |
| Agent | Its own mark, name, what it is for ("Runs your projects", "On 2 machines"), and its limits as two lines on its page. The desk's table shows what is used, "No data yet" while nothing says |
| Key | Its mark or first letters, name, the websites that get it, how many threads use it |
| Schedule | Name, when it runs in words, how the last run went |
| Agenda | Today by time with what ran, a line for now, what is due; then the days |

**A project's threads** stand in three groups, each with its number: Needs you (those that ask or failed), Working, and
Done, of which five show until you ask for the others. A thread has two lines of words. What it made is right under it,
small: its artifacts and its files, as many as fit and then "+3". On a phone the live picture of its screen is the
first of them, and a thin line leads from its mark to them. Each stands in a small box of its own, 36 high on a phone, 34
on an iPad and 26 on the pointer desk, `raised` with a hairline around it.

## Files and artifacts

- A file, a folder and an artifact are plain rows: an icon for the kind, the name, who made it or how much is in it, and
  when. There is no picture of what is inside, anywhere in the app: you see that when you open it.
- The icon is drawn in two grays, its main part in `chart-2` and the rest in `chart-4`, with no tile behind it: a folder, a
  sheet of paper, a table, a picture, a chart, code, an archive, and so on. It is 24 on a phone, 23 on an iPad and 19 on
  the pointer desk. The drawings are in `design/kinds.json`, one for every app; which file has which, and the word for it
  ("Table", "TypeScript", "Archive"), say `FileKind` in `AppRules` and `components/files/kind.ts`.
- A project's Files starts with Recent, the four newest files wherever they are, then its folders, its artifacts and the
  files that are in no folder. A folder is a page of the same rows.
- A comment on an artifact sits on the part it is about. On a phone it opens a sheet, on the desk a popover at the part.

## Git

Git has no color of its own. A pull request is its title over a line of words, in a box under a message and in a row of a
list: its number, "open", "merged", "a check failed", and its counts "+41 −3"; a side without lines is left out. A changed line stands on a pale ground
with its sign, an old one on a paler one. Checks are words with how long they took. Merge is one button that says
Merge, Undo, Merging, Merged.

## Live screens

A live screen is the picture itself with thin edges: small under a thread's name in a list, in the strip of a thread's
page, wide at a machine, whole on its own page. Nothing lies on the picture but the pointer. It can float over the app
while you do something else: from its page's menu (Picture in Picture), on the web by itself when you leave its thread.
Taking control is one button under it, and handing back the same one.

## Signing an agent in

One sheet, "Sign In to Codex", that keeps its size from the first word to the last. It asks the machine for a code and
says so in one line. Then it is one card: "Confirm this code at", the address, the code in large letters, and until when
it holds. The button copies the code and opens the page; after that the line under the card says what it waits for
("Waiting for ChatGPT") and the button is Open Again. A code that ran out is replaced in its place. At the end Mochi is
there with "Signed in to ChatGPT Pro" and Done. Where an app can't start the sign-in, the sheet shows the command to
run on the machine.

## Loading

Gray blocks (`Bone`, `.bone`) stand where the words will be, without a shimmer. A list shows three to five rows of
them, a chat two bubbles and two answers.

## Icons

- Icons stand on the tabs, the strip at a window's edge, the buttons of a bar, a menu's tick, and a file's kind. An agent has its own mark, and
  so has a service. No other row, button or menu item has one.
- An icon is drawn plain, in the color of its words: never on a tile, a disc or a circle of its own, never inside a
  bordered shape. A round glass button is chrome, not a disc.
- What something is (a file, an artifact, a pull request, a link, a run of a schedule) has a drawing of its own in two
  grays, the same in every app ([Files and artifacts](#files-and-artifacts)).
- For the rest Apple uses SF Symbols and four drawn icons for the places (`Assets.xcassets/Tabs`), 25 on a phone's tabs, 24 and 20 on
  the strip of an iPad and a Mac. The web has its own set of lines (`apps/pwa/packages/ui/src/icons.ts`), 22 on a phone
  and 17 on the desk, 20 on the strip and 18 in the header.
