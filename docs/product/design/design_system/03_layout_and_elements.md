# Layout and elements

## Navigation

| Platform | Structure |
| --- | --- |
| iPhone | A floating tab bar with four icons, Projects, Inbox (with its count), Agenda and Machines, and a round search button beside it. One stack per tab. A project opens to its chat; the button at the top right opens its Threads, Files and Schedules. "You", your own clear Glass, stands at the top left of the four pages and opens Settings |
| iPad, Mac | The desk: a strip of icons at the edge of the window (Projects, Inbox with its count, Agenda, Machines, Agents, Keys, and you at the foot), the page, and a pane at the other side. Projects, the Inbox, Agents and Keys have their list beside the strip. An iPad in a compact width is the iPhone |
| Web, 700 px and wider | The Mac's window |
| Web under 700 px | The iPhone's pages, with the tab bar and the search button drawn by the web |

- On the desk Agents and Keys are places of their own, and Machines has no tabs. On a phone Machines holds Machines and
  Agents as a segment in its title, and Keys is a row under the agents. A project holds Threads, Files and Schedules as
  a segment right under its bar, on a phone and in the pane alike. Settings on an iPad and the web is a row of tabs.
  Nowhere else has a page tabs.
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
[interaction](06_interaction_and_states.md#the-desks-pointer). An iPad has the same parts and pages, drawn at a finger's
sizes ([the iPad](#the-ipad)).

### The window

- From the left: the strip of icons, the list of a place that has one, the page, and the pane while it is open. The strip
  and the list are the sidebar: one gray (`panel`) from the window's top to its foot. The page and the pane stand on the
  page's own color.
- **The projects stand beside the strip only in Projects.** The Inbox has the list of what waits there, while
  something does, Agents the agents, and Keys the keys, once there is one. The Agenda and Machines have no list and fill
  the window. How one place takes over from another is in [the rules of motion](06_interaction_and_states.md).
- **One quiet line parts them, and nothing else does**: no gap between two columns, no frame. It is 1 wide in `line` and
  stands at each edge of a column. Only the strip's goes round its corners and along its foot
  ([The strip of icons](#the-strip-of-icons)), and there is none under the header. One thing floats: what you open in the
  Agenda and in Machines ([The pane](#the-pane)).
- The strip and the header never move. The list and the pane come and go beside the page.
- The page is never narrower than 400. **What it holds is 720 wide in its middle**: a conversation, a document, an agent, a
  key, the archived projects. The Agenda, Machines and a picture have the whole width, and the files of a
  change 1080.
- **The first thing on a page or in a pane begins 12 under the header**, 72 under the window's top. A group's
  label that comes first begins there with the top of its letters. A group's label is in line with the words in the
  cards.
- Under 1040 wide the projects give way for the pane: they are away while the pane is open and there again once it closes.
  The strip stays, with the Inbox's count on it.
- Each column's width is remembered, and whether the projects show. The pane is remembered for each kind of place: a
  chat, the Agenda, Machines.
- A file, an artifact, a change and a live screen can stand in a window of their own on the Mac, over the window on an
  iPad, and in a browser tab on the web.

### The strip of icons

- 52 wide, no wider than its icons need, and there in every state. On it stand Projects, Inbox, Agenda, Machines, Agents
  and Keys, an icon of 20 each, 44 from one to the next. Your own Glass (28) stands at the foot and opens Settings.
- The chosen place lies on a tile of 34 (`lens`, corners of 10) and is `text`, the others are `text-2`. An icon says its
  name under the pointer, and always to VoiceOver.
- The Inbox's count stands up right of its icon, in a ring of the strip's own gray.
- On the Mac the gray begins 60 under the window's top, below the window's own buttons. A browser's window has no such
  buttons, so **on the web the gray begins 5 under the window's top**, as far from it as its foot is from the window's, and
  the first icon stands on the header's middle line, level with the list's title. **It is round at its right side, above and below**: a corner of 16 at its top
  and at its foot. Its left side is straight and lies at the window's edge. One thin line goes all along, over the top,
  down and under the foot. **Its foot stands 5 above the window's**, level with a pane that floats, and below it shows the
  page's color, or the list's gray while the list is there. The list's gray is square and goes on behind the strip, from
  the top of the window to its foot. The strip is the same whether the list is there or away, so no icon on it moves
  as the list goes.
- **On the web the strip itself brings hidden projects back**, and there is no button to see. Over all of it that has no icon,
  from Keys down to your own Glass, the pointer is an arrow to the right (28, in `text` with a thin edge of the other
  color), and a press or a tap opens the list. For the keyboard and a screen reader that room is one button, Show Sidebar. A
  place without the projects has no arrow, and a press does nothing there.
- **On the web an icon's name stands beside the strip while there is no list**, under the pointer or with the keyboard on it:
  12 in a glass box 28 high with corners of 9, 8 from the strip. Your own Glass says Settings. With a list open the browser
  shows the name.

### The list beside it

- 260 wide, its edge drags between 220 and 340. **Its title has a row of its own**: Projects, Inbox,
  Agents or Keys, in line with the strip's first icon and with the names below, and at the end of the row the plus for a new
  project or a new key.
- On the Mac that row is 50 high and stands under the header, which holds the window's own buttons and, over the projects,
  the button that hides them, right above the plus.
- **On the web that row is the header**, 60 high at the window's top, with nothing over it. The button that hides the
  projects ends it, right of the plus, and goes away with the list.
- Only the projects can be hidden. In another place there is nothing the button could hide, so it is not there.
- A project is a row of 56 with corners of 12: its face (38), its name with the time of the last message, and under it the
  last words in one line, in `text` while it asks or has something new, else in `text-2`. A muted one is dimmed and says
  Muted in place of the time. Its face works, asks or rests ([mascot.md](../mascot.md#where-it-stands)).
- Archived stands at the foot with how many there are.
- In the Inbox what waits for you stands in place of the projects ([Inbox](#inbox)).
- Agents and Keys have rows of 56 as well, of two lines. In Agents a row has the agent's mark, its name and what it does
  now, or Sign In; how much is used stands on the agent's page. In Keys a row has the name and the websites that get it,
  or what it is for; with more than 12 a search field stands on top. What is chosen fills the page beside, the first one
  until you choose. With no key there is no list: the page says "No keys yet" in its middle, over Add a Key, and has the
  title and the plus in its header, as the Agenda and Machines have.
- The open row is marked (`lens`), the one under the pointer has `hover`. No row has a chevron, and the app's name stands
  nowhere.

### The header

- 60 high, with no ground, no color and no line of its own: each button and each title is a piece of
  [glass](#glass) over the page. What scrolls under it blurs toward the top and goes under a veil of the page's color, down
  to 70 on a list and 84 over a feed.
- **Everything in it stands on one line**, the window's own buttons as well: its middle is 30 under the window's top.
- **All glass in it is 40 high**, the title, the tabs, the buttons and a machine's name: 10 from the window's top and from the
  column's edge, 8 from one to the next.
- **The title is a glass capsule in the middle of the page**, the name over one small line. Over a chat it has the
  project's face (30) and says how many threads are working, the repository, or what is wrong; pressing it opens the
  project's settings as a popover. It moves aside only for a button it would touch. The name is 13 in every title, alone or
  over a line.
- In the pane the title stands at the start, behind Back, and a "…" menu at the end. A thread's title has how far its plan
  is beside the name, and its line says how the thread is.
- **Tabs are words in one glass pill**, the chosen one on `lens`, 4 inside the pill, with 14 beside each word and 7 where
  the pane has no more room: Threads, Files and Schedules over the pane, with the plus at the end.
- A button is a round glass with its icon (15) in `text`.
- **Each button is there once, also while a column comes or goes.** The pane's stands still at the window's edge, and
  is absent where there is nothing to show. The one that hides the projects goes along with the edge of their list. While
  they are away it stands at the head of the page, beside the window's own buttons, and on the web
  there is none: [the strip](#the-strip-of-icons) opens them. A title
  and the other buttons go with their column.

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

- 414 wide, 560 for a file, an artifact or a change; each of the two keeps the width you drag it to, never under 320.
- **Beside a project it is a column of the window**: the page's own color, and its cards and fields are the page's. A
  marked row in it is `picked`, which looks like the marked row on the sidebar's gray.
- **In the Agenda and in Machines it floats**: what you open there is a card with corners of 25, a rim and a shadow, 5 from
  the window's edge at the top, the side and the foot. The page gives it room as it does a column. In dark it has the sidebar's gray (`panel`), in light the page's, with white cards on it as everywhere.
- **On that card the title is plain words**, one line without glass, 20 from the side in line with the rows. The buttons
  are glass, 5 from its top and its side, so they stay on the line of all bars. What scrolls ends under the title.
- **Where a title has too little room**, what stands behind the name (a thread's count, the project on that card) goes
  before the name is cut.
- Its first page is the project's Threads, Files and Schedules. The threads that are done fill the column down to its
  foot, five at the least, and what is left is one line, "12 more" (the web shows five). What you open there goes one level
  deeper in the pane; Back returns.
- What the main column holds decides what stands in the pane: a machine beside Machines, a schedule beside the Agenda.

### Inbox

- What waits stands in place of the projects, and nothing else: no list of what you decided. Each item has who asks, its age,
  the question in two lines at most, and under it the command or the code it is about. What is open of it fills the page,
  under the chat's own header. There is no pane, and no button that hides the list. A chat has the pane's button at the end
  here too, after its "…": it opens the project with its threads.
- A sign-in and a machine that wants to join have no chat. Their card stands in the middle of the page, 420 wide on the Mac
  and the web and 460 on an iPad, 22 under the machine's Glass (84 and 96). The header is the machine's, where a chat's
  header stands.
- The first item is open until you pick one; when one is answered or deleted the next opens.
- With nothing waiting there is no list. The page has all the room beside the strip, Glass sleeps in its middle over "Nothing
  needs you", and "Inbox" is the title in its header. The list goes and comes as the projects do.

### Settings

- On the Mac the system's Settings window, 632 wide, four tabs (You, General, Approvals, Backup), set as a form: the label
  in a column at the left, its control right after it. On the web a box over the dimmed window with the same tabs. On an
  iPad a sheet with the tabs in a row. On a phone a page: the look and Quiet hours on it, Accounts, Approvals and Backup
  behind a row each.

### Dialogs

- A sheet on the desk is a dialog of 420 with corners of 26. A question before a step is 360, a dialog that shows a
  command or a phrase 460.
- It is as high as what it holds, up to 560, and scrolls from there. Only beside an iPad's keyboard it may be lower.
- Its answer stands at the bottom right as a button of 28, Cancel beside it. Return is the answer, Escape is Cancel.
- What belongs to one control opens at it as a popover of 340: the project's settings under the title, the model over
  its pill.

### Search

Command K, and no icon, opens one panel over the dimmed window: 620 wide, a field of 44, rows of 36, grouped by projects, places,
threads, messages, files and what you can make. The field keeps its place while you type: only the list under it grows
and shrinks.

### The iPad

The same parts at a finger's sizes. The strip's gray is round as on the Mac. It begins below the clock, level with the top
of a pane that floats (29 from the top, 8 in a window without a clock), and ends 8 above the foot of the screen, with
corners of 20 at its right side. The list's gray is square and goes from the top of the screen,
behind the clock, to its foot.

- **Glass at the top.** Each title is a capsule and each button a round of glass, 44 high, under the clock (37 from the top,
  16 in a window without one) and 16 from the edge. A page's title stands in the middle of its column and gives way only to
  the buttons beside it. A chat's has the project's face (34) and its line under the name. Threads, Files and Schedules
  are one capsule with a lens on the chosen one.
- **What scrolls goes on under the glass** and fades there as on an iPhone ([Glass](#glass)).
- The first thing on a page begins 17 under the header. The strip is 66 wide: icons of 24 on tiles of 42, 50 from one to
  the next, your Glass 34. Its first icon is in line with the titles. The list is 262 wide and drags between 232 and
  360. Projects is written large (20) on the line of the titles, with the plus and the button that hides the list at its
  end, over rows of 68 with faces of 46. While the projects are away that button stands at the head of the page, 16 from
  the strip.
- The pane is 394 (520 for a document) and drags from 360 to what the page leaves it. What takes the finger at an edge is
  24 wide, half of it on each side, and shows nothing. In the Agenda and in Machines it floats with corners of 26, 8 from the
  window's edges and 8 over the line of its buttons, so it begins under the clock.
- The projects give way for the pane under 1100. Asked for there they come over the page, and a press beside them puts
  them away.
- There is no key hint and nothing under a pointer. Settings is a sheet.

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
| From the screen's or a column's edge | 16 | 16 | 20, beside a conversation 28 |
| Between messages | 12 | 14 | 14 |
| Inside a row, at the sides | 18 | 16 | 14 |
| Over a group's word | 22 | 16 | 16 |

A page stacks its groups and nothing else: no boxes around boxes. Words of an empty page and of a first step are
balanced over their lines (`.balanced()`, `text-wrap: balance`).

## Glass

- Glass is for what floats: the message box, round buttons over content, menus, the Undo capsule, the bars and the tabs.
  Content is never glass.
- On Apple it is the system's (`.glassEffect`), and controls that stand beside each other share one glass container.
- What floats over a page has a ground of its own under its words (`.floats(in:)` in Swift: `glass-solid` at 70%), so they
  stay readable over a white card or a bright picture. The titles, tabs and buttons at the top of the desk have it too,
  because white messages go through below them. A title has small words, so its ground is 86% (`firm`), over a chat and
  a thread on an iPhone too.
- Content fades out under what floats: at both ends of an iPhone's page with the system's soft scroll edge, under the
  message box and a page's foot on the desk with a drawn fade (`.lower` in Swift, `.edge` on the web).
- At the top of the desk's columns the app draws the iPhone's edge itself (`SoftTop`, `.edge.top` on the web): what
  scrolls there blurs toward the top edge under a veil of the ground's own color (`SoftEdge.pad`), never darker than
  that. It ends where a list begins, and over a chat it comes only once something lies above the page, so what is at
  rest below the glass is sharp.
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
