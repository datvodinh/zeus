# Layout and elements

## Navigation

| Platform | Structure |
| --- | --- |
| iPhone | A floating tab bar with four icons, Projects, Inbox (with its count), Agenda and Machines, and a round search button beside it. One stack per tab. A project opens to its chat; the button at the top right opens its Threads, Files and Schedules. "You", your own clear Glass, stands at the top left of the four pages and opens Settings |
| iPad, Mac | The desk: a sidebar with a search button, Inbox, Agenda, Machines and the projects, a main column, and a pane beside it. An iPad in a compact width is the iPhone |
| Web, 700 px and wider | The Mac's window |
| Web under 700 px | The iPhone's pages, with the tab bar and the search button drawn by the web |

- Machines holds Machines and Agents as a segment in its title, on the desk Keys too. On a phone Keys is
  a row under the agents. A project holds Threads, Files and Schedules as a segment right under its bar, on a phone and
  in the pane alike. Settings on an iPad and the web is a row of tabs. Nowhere else has a page tabs.
- What waits for you is decided in the Inbox and in the chat or the thread that asked. A project's row shows its last
  news and a thread's row its state, never the question.
- Machine and agent names stay out of the conversation. A thread's bar says which machine it runs
  on, in one place: a small screen icon with a dot on a phone, white while it is connected and red while it is not, the
  name with the dot on the desk. The title gets the room that is left.

## The phone's page

- The nav row is 44 high under the clock: round glass buttons of 44 at the sides, the title between them. A tab page
  and a pushed page have a plain title. A chat and a thread have a glass capsule with the project's face (32) and its
  name, a thread's with how far its plan is behind it ("2/5"); pressing it opens the project's settings, in a thread its
  plan.
- Under a thread's title stands one line with how the thread is, and while it works on a screen a strip with the picture
  of it ([A thread's page](04_components_and_assets.md#a-threads-page)).
- The content runs up under the row and the clock and fades there. No band, no line.
- A document (a file, an artifact, a change) shows its name in the row only after 40 points of scrolling, because the
  page opens with it.
- The tab bar is 58 high and 24 from the bottom, its icons 25 on a lens of 50. Only the tab pages have it; every page
  you push has the whole screen.
- The main button of a page stands at the foot, 50 high, over a fade. A second button stands beside or under it.
- A sheet floats 8 from the edges with corners of 46: X at the top left (Back from its second page), the title in the
  middle, the main button at the foot. Drag it down to close it.

## The desk

The Mac's window and the web at 700 px and wider are used with a pointer and keys: the sizes are the pointer desk's
([Scale](01_foundations.md#scale)), and what the pointer and the keys do is in
[interaction](06_interaction_and_states.md#the-desks-pointer). An iPad has the same columns and pages at a finger's
sizes ([the iPad](#the-ipad)).

### The window

- Three columns: the sidebar, the main column, and the pane while it is open. The sidebar and the pane are panels with
  corners of 18, 8 from the window's edges; the main column is the page itself.
- The main column is never narrower than 400. Pages in it hold 640 of content, a conversation 776, a table and a
  picture page the whole width.
- Under 1000 wide with the pane open the sidebar tucks away. Its button stays at the top left with the Inbox's count.
- Each column's width is remembered, and whether it shows. The pane is remembered for each kind of place: a chat, the
  Agenda, Machines.
- A file, an artifact, a change and a live screen can stand in a window of their own on the Mac, over the window on an
  iPad, and in a browser tab on the web.

### The sidebar

- 240 wide, its edge drags between 200 and 320.
- Its bar holds Search and, last, the sidebar's own button, both at the right. On an iPad the word Zeus stands at the
  left of it, on the line the word Projects starts on. The Mac's window has its lights there and no name.
- Under it Inbox with its count, Agenda and Machines as 32 high rows with an icon (the web has Search as the first of
  them), the word Projects with a plus, then the projects: a face of 24 and the name, nothing else. Archived closes the
  list, and your own Glass with your name stands at the bottom and opens Settings.
- A project's name is bold while a question of it is open. Its face works, asks or rests
  ([mascot.md](../mascot.md#where-it-stands)).
- The open place is lit (`lens`), the row under the pointer has `hover`. No row has a chevron.

### Toolbar

- 56 high with no fill of its own. A chat's title is a glass capsule 40 high: the project's face (30), its name and one
  line under it: the repository, how many threads are working, or what is wrong. It stands in the middle of the chat's
  column and stays there while the pane comes, goes or is dragged. It gives way only to the buttons beside it. Pressing it
  opens the project's settings as a popover under it. The title of any other page stands at the left, without glass.
- **Every button in a bar is a round of glass**, `text` on it: 28 on the Mac, 44 on an iPad. The first and the last stand
  8 (iPad 12) from the edge of their panel, and 8 lie between two of them.
- **Everything in the bars stands on one line across the window**, the Mac's lights and the title as well: its middle is
  30 under the window's top, on an iPad 32 under the clock.
- **Each button is there once, also while a column comes or goes.** The pane's button stands still. The sidebar's goes
  along with the sidebar's edge and stops beside the window's lights. A title and the other buttons go with their column.
- The page's buttons stand at the right, the one that shows or hides the pane last. It is absent where there is
  nothing to show.
- What stands in the pane's bar is glass too, as high as the buttons. Threads, Files and Schedules are one capsule with
  a lens on the chosen one. An opened page has Back, its title on a capsule (34 high on the Mac) with one line under it, a
  "…" menu and the pane's button. A thread's title has how far its plan is beside the name, and its line says how the
  thread is.
- Icons in rows and in the content stay plain.
- The web and the desktop app for Windows and Linux still have the title at the left and plain buttons.

### The message box

- A glass box with corners of 26, at most 720 wide, 16 from the bottom: your words over a row of tools, the plus at the
  left, the model, dictation and Send at the right. It grows with your words. Send is there only when there are words;
  while a turn runs and the box is empty, Stop is. Two filled circles never touch: while you dictate, 8 stand between
  dictation and Send.
- On a phone it is one row at rest, 54 high: the plus, your words, dictation. While you write it is two: your words,
  and under them the plus, the model by its name, dictation and Send. The page's end rises with it, so the last message
  stays in sight over the box and the keyboard.
- While a question is open in a chat the box is the question ([Questions](04_components_and_assets.md#questions)).

### The pane

- 400 wide, 560 for a file, an artifact or a change; each of the two keeps the width you drag it to, never under 320.
- Its first page is the project's Threads, Files and Schedules. The threads that are done fill the column down to its
  foot, five at the least, and what is left is one line, "12 more" (the web shows five). What you open there goes one level deeper in the
  pane; Back returns.
- What the main column holds decides what stands in the pane: a machine beside Machines, a schedule beside the Agenda.

### Inbox

- A list of 304 beside the open item. The first item is open until you pick one; when one is answered or deleted the
  next opens. Under 620 of width it is the list, or the item with Back.
- With nothing waiting, Glass sleeps in the middle over "Nothing needs you".

### Settings

- On the Mac the system's Settings window, 632 wide, four tabs (You, General, Approvals, Backup), set as a form: the label in a column at
  the left, its control right after it. On the web a box over the dimmed window with the same tabs. On an iPad a sheet
  with the tabs in a row. On a phone a page: the look and Quiet
  hours on it, Accounts, Approvals and Backup behind a row each.

### Dialogs

- A sheet on the desk is a dialog of 420 with corners of 26. A question before a step is 360, a dialog that shows a
  command or a phrase 460.
- It is as high as what it holds, up to 560, and scrolls from there. Only beside an iPad's keyboard it may be lower.
- Its answer stands at the bottom right as a button of 28, Cancel beside it. Return is the answer, Escape is Cancel.
- What belongs to one control opens at it as a popover of 340: the project's settings under the title, the model over
  its pill.

### Search

Command K opens one panel over the dimmed window: 620 wide, a field of 44, rows of 36, grouped by projects, places,
threads, messages, files and what you can make. The field keeps its place while you type: only the list under it grows
and shrinks.

### The iPad

The Mac's columns at a finger's sizes: a sidebar of 288 that drags between 240 and 384, a pane of 400 (520 for a
document) that drags from 360 to what the main column leaves it, a toolbar of 60 and round glass buttons of 44. The strip that takes
the finger is 24 wide, half of it on each side of the edge, and shows nothing. Faces are 32 in the sidebar and 34 in the
title. There is no key hint and nothing under a pointer. Settings is a sheet, and the sidebar tucks away under 1100.

## Corners

A corner is the one inside it plus the gap between them, so nested shapes stay parallel. Every shape but a capsule uses
the continuous corner (`Theme.rounded` in Swift).

| Token | Phone | iPad | Mac, wide web | Use |
| --- | --- | --- | --- | --- |
| `radius-row` | 10 | 14 | 10 | A lit row, a small picture |
| `radius-in` | 18 | 18 | 14 | What lies in a card: a picture, a command, a choice |
| `radius-card` | 26 | 22 | 18 | A card, a group of rows, a message |
| `radius-ask` | 36 | 30 | 26 | The box that asks |
| `radius-sheet` | 46 | 26 | 26 | A sheet, a dialog |

Buttons, pills, segments and the capsules in the bars are capsules.

## Spacing

| | Phone | iPad's desk | Pointer desk |
| --- | --- | --- | --- |
| From the screen's or the pane's edge | 16 | 16 | 10 in the pane, 28 in the main column |
| Between messages | 12 | 14 | 14 |
| Inside a row, at the sides | 18 | 16 | 14 |
| Over a group's word | 22 | 16 | 16 |

A page stacks its groups and nothing else: no boxes around boxes. Words of an empty page and of a first step are
balanced over their lines (`.balanced()`, `text-wrap: balance`).

## Glass

- Glass is for what floats: the bars, the tabs, the message box, round buttons over content, menus and the Undo
  capsule. Content is never glass.
- On Apple it is the system's (`.glassEffect`), and controls that stand beside each other share one glass container.
- What floats over a page has a ground of its own under its words (`.floats(in:)` in Swift: `glass-solid` at 70%), so they
  stay readable over a white card or a bright picture. The titles, tabs and buttons at the top of an iPad and a Mac have it
  too, because white messages go through below them.
- Content fades out under glass at both ends of a page: the system's soft scroll edge on an iPhone, a drawn fade on the
  desk and the web (`TopFade` and `.lower` in Swift, `.edge` on the web).
- At the top of a chat and in the pane of an iPad and a Mac it blurs instead (`TopBlur`): most at the top edge, nothing at
  its foot, and with no shade and no tint, so a white message is still white under the bar. What is at rest below the bar
  is sharp.
- Words that float without glass, such as the line under a thread's title on a phone, stand on the page's ground, and
  what scrolls fades out under them too (`TopShade`). Nothing ever runs through words.

## Empty pages

One picture and one line. Glass at 128 to 150 with the mood that fits, the line under it in `name`, and at most one
button for the first thing to make. On a tab page it stands in the middle, on a page you opened it stands 132 under
the bar ([Screen states](06_interaction_and_states.md#screen-states)).

## Cards or lists

- **Cards** for what you know by sight: machines and live screens.
- **Lists** for everything else: projects, threads, files, artifacts, the Inbox, agents, keys, schedules, settings.
  A list on a page has no box around it; a group of settings is one card of rows.
