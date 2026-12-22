# Layout and elements

## Navigation

| Platform | Structure |
| --- | --- |
| The web under 700 px | The iPhone's, copied (`app/PhoneTabs.tsx`): a floating glass tab bar with Projects, Inbox (with its count), Schedules (the agenda) and Machines, and no Search button. Search is the Projects page's field under its title (`/search` opens it focused). A project opens to its chat, and the chat's threads button pushes its Overview (Back, "Overview", the plus that follows the tab, Threads, Files and Schedules), whose Files tab holds the Library. Machines opens with Agents and Connections rows over the machines. Settings opens from the avatar and has no Machines, Agents or Connections rows |
| iPhone | A floating glass tab bar with four tabs: Projects, Inbox, Schedules, Machines. One stack per tab. A project opens to its chat, and the chat's top-right button pushes its Overview (Threads, Files, Schedules). The tab bar draws its four tabs as icons alone, with their names for VoiceOver. Machines has no title: its bar holds the coordinator's session ring, Machines and Agents on one glass capsule, the plus and your Mochi, which opens Account. Settings opens from the avatar. Add flows open as bottom sheets |
| Mac and iPad | The desk. A sidebar: New Project, search, Inbox (with its count), Schedules and Machines, then the projects as a chat list, and the account with Settings at the bottom (the Settings window on the Mac, the Account sheet on the iPad). The main column is the open project's chat, or Inbox, Schedules or Machines; a pane beside the chat holds the project's Overview or the page pushed onto it (a thread, a pull request). The Mac draws it for a pointer and the iPad for a finger ([The desk](#the-desk)). An iPad in a compact width (Slide Over, a narrow split) is the iPhone. See [apps.md](../../apps.md#the-mac-window) |
| The web at 700 px and wider | The Mac's window, copied: the same sidebar, main column and pane. See [apps.md](../../apps.md#web-app) |

- Window chrome comes from the platform. Never draw traffic lights or a menu bar.
- Titles sit centered in the nav row. There are no large titles. On the Mac and the wide web a title leads its
  toolbar line instead ([Toolbar](#toolbar)).
- No tabs inside a screen. Page sections are grouped rows that push their pages. A segmented control appears as a
  form field, and in two places as a page's sections: a project's Overview (Threads, Files, Schedules), the pane the
  Mac, the iPad and the web keep beside the chat; and Machines (Machines, Agents, Connections; on the iPhone, Machines
  and Agents on a glass capsule in the bar, with Connections as a card under the machines). The Overview's tabs
  sit over scrolling content, so on the iPhone, the iPad and the phone-sized web they are opaque (`PageSegments`,
  `.pseg .seg`): a bg2 track with the chosen tab in `Theme.segmentOn` (white 28% in dark, black 14% in light), its
  words in text and the others in text2, on a band of the page's color. Mac and iPad filters
  are a toolbar menu whose icon fills while a filter is on.
- Every scroll view gets the system's soft scroll edge, and a bar over content (the composer, an approval's
  buttons) lets the content fade under it. The top of a chat has no fill of its own: the conversation runs up under
  the title capsule, the round buttons and the clock, and only the system's edge covers it there, gone right under
  the buttons. The status line is a glass capsule under the title while it has something to say (32 tall, the glass
  of a control over content) and takes no room when all is quiet. On the Mac and the wide web it is the title's
  second line, in plain words.
- A thread is a pushed full page. Machine and harness names appear only in a thread's Details and in Settings.
  A question or a confirmation is answered in the chat, in its thread or in the Inbox; a setup step (a computer
  asking to join, a sign-in) only in the Inbox.

## The desk

The Mac's window and the web at 700 px and wider are a desk used with a pointer and a keyboard (Dat, 2026-12-20).
They draw the pointer desk's sizes ([Scale](01_foundations.md#scale)), and what the pointer and the keys do there is
in [interaction](06_interaction_and_states.md#the-desks-pointer). An iPad's desk has the same columns and pages at
touch sizes: where a part below differs on the iPad, it says so.

### The Mac's window

- Three columns: the sidebar, the main column, and the pane while it is open. The main column is never narrower
  than 400, and a page keeps to the reading column inside it, `min(720, width - 86)`.
- The Mac's window is at least 800 by 520. The sidebar and the pane each remember their width, and the window
  remembers whether each is shown.
- Under 1000 wide with the pane open the sidebar tucks away, so the chat keeps its width; the sidebar's button
  brings it back over the chat. On an iPad that happens under 1100, since its columns are wider.

### The sidebar

- 240 wide. Its edge drags between 200 and 320. It hides and comes back from its button, from View, Hide Sidebar,
  and with Control Command S (Control Alt S in a browser on Windows and Linux). An iPad's is 306 and fixed.
- From the top: New Project, the search field (28 tall), then Inbox, Schedules and Machines as 32 rows with a 16
  glyph, Inbox with its count. Under the small "Projects" label, every project is a 44 row on two lines: a 28
  Mochi, the name in 13 medium with the time at the trailing edge, and one line of its latest words in 11 with the
  unread count. The account sits at the bottom.
- A row is filled white 10% while it is the open place and 5% under the pointer, with corners of 8. No row has a
  chevron.
- When the list is longer than the window, the scroll bar shows as the Mac's own setting says.

### Toolbar

- One line, 52 tall, with no fill of its own. The page's title leads it in 15 semibold. In a chat that is the
  project's Mochi (28), its name, and the status as a second line in 11 while there is one; a click on it opens
  Project Settings as a popover under it.
- The page's buttons trail it. Two or more share one glass group; one alone is a 36 glass circle. Each says its
  name, and its key if it has one, when the pointer rests on it.
- A thread in the pane has one header row: a plain 28 Back, the thread's title in 13 semibold over where it stands,
  and its count and menu at the trailing end.
- Tabs on a toolbar line (Machines, the Overview) are the regular segmented control, 28 tall.

### The message box

- Always two rows: room to write over a row of its tools, the plus leading and the model capsule, the mic and Send
  trailing. Its corners are 16 and its buttons 28. It opens two lines tall and grows to ten.
- Return sends, Shift Return adds a line. While a turn runs, Command Period stops it on the Mac.
- On an iPad the box is the iPhone's: one row at rest and two while you write.

### The pane

- 400 wide until you drag its edge, never under 320, and never so wide that the main column is under 400. An
  iPad's opens at 450 and stops at 360.
- A thread row is 44 on two lines and a file row is 28 on one, with a glyph, the name, then who made it and how big
  it is at the trailing end (in columns on the web). Rows fill under the pointer and have no chevrons, and a group
  of files is a small label over its rows with no card and no lines. The Mac's Files tab opens on the newest
  files as cards, and its All files row opens these rows.
- A thread's Details open over the thread, in the pane, under a title and a plain Close. Nothing is dimmed and the
  chat stays in reach.

### Inbox

- A list beside its item, as in Mail: the list is 340 wide with 28 avatars, and the item you select opens in the
  rest of the column with the list still there. The first item is selected until you pick one, and when the one
  you picked is answered or deleted the first of what is left takes its place.
- Deny and Approve are a dialog's buttons, 30 tall at the trailing end, with Approve last.
- With nothing waiting, the page is its empty scene alone.
- An iPad keeps the list that pushes the item's page.

### Settings

- A window of tabs, 640 wide, as a Mac's Settings window: General, Appearance, Approvals, Notifications, Network,
  Account, then Backup and Advanced on the Mac and Usage on the web, which keeps Backup under Account and
  Advanced's limits under Usage. Each tab is a glyph over its name, and the window reopens on the tab you left.
- On the Mac it is the system's Settings window. On the web it is a dialog over the dimmed window, closed by its
  button or Escape.
- A tab's rows are the system's form on the Mac: the label leading, its control trailing, at the form's own inset.
- An iPad keeps the Account sheet, and a phone the Account page.

### Dialogs

- A sheet on the desk is a dialog: corners of 14, the title leading in 15 semibold, fields 28 tall, grouped rows
  32 with corners of 10.
- Its buttons are 30 tall at the trailing end of the foot, as wide as their words and never under 88: Cancel, then
  the main button last in the accent. Escape cancels and Return presses the main button. There is no round Close
  at the top.
- A dialog with steps (Add a Machine) shows a plain Back chevron beside the title from its second step.
- New Project is 520 wide. On the web it opens on its repository search, a 36 field whose panel runs over the
  dialog's edge: rows of 36, at most 420 tall, its foot (a new repository, access on GitHub) always in view.
- What belongs to one control opens at that control as a popover, with an arrow and nothing dimmed. Project
  Settings is 380 wide under the chat's title, at most 600 tall on the web and 560 on the Mac, with Cancel and Save
  at its foot; a click outside or Escape closes it, and Save closes it too. Its Coordinator row closes it and opens
  the Coordinator page (in the pane on the web, a sheet on the Mac). The Mac's model capsule opens the model picker
  as a popover over it, 360 by 460; the web's opens its menu there.

### Search

- Command K opens one glass panel over the dimmed window, 620 wide with corners of 16 and a 44 field in 17.
- A result is one 36 row: its kind's glyph, its words, and where it is at the trailing end. Group labels are 11
  semibold. Up to eight rows show before the list scrolls.
- On an iPad the rows stay on two lines at touch size.

## Cards or lists

- **Cards** only for things you recognize by sight: projects with live strips, threads, machines, Library previews.
- **Lists** for uniform things: Inbox, Agents, Connections, Settings, Schedules.

## Spacing

From `native.space` in `design/tokens.json` (`Theme.S` in Swift).

| Token | Value | Use |
| --- | --- | --- |
| `edge` | 16 | Screen edge to content |
| `cell` | 16 | Padding inside a row |
| `cell-height` | 56 | A row |
| `section` | 22 | Between groups |
| `header` | 7 | Group header to its group |
| `card-gap` | 12 | Between cards |
| `button` | 52 | Large button height slot |
| `cta-side`, `cta-bottom` | 20, 50 | The main button at the foot of a screen |
| `mac-cell`, `mac-cell-height`, `mac-button` | 12, 38, 36 | The Mac's row and button |

Buttons are 50 pt tall when large and 40 pt when small.

## Radius

From `native.radius` (`Theme.R`).

| Token | Value | Use |
| --- | --- | --- |
| `group`, `card`, `thread-card`, `bubble` | 22 | Grouped rows, cards, message bubbles |
| `screen`, `face`, `tool`, `code`, `inner` | 14 | A live screen, a thumbnail, a line of calls, a code block, anything inside a card |
| `composer` | 30 | The composer |
| `sheet` | 48 | A sheet, which also has a grabber |
| `mac-group`, `mac-row`, `mac-card` | 14, 12, 20 | The Mac |

Buttons are pill-shaped.

## Glass

- Glass is for chrome: toolbar groups, the tab bar, the floating sidebar, menus and floating panels. On Apple
  platforms it is the system's Liquid Glass (`Theme.glass`); on the web it is a backdrop blur (`--glass`).
- Clear glass appears only over a live screen, for Pause. Neighbouring glass controls share one glass
  container.
- In light, glass carries 5% gray so it has an edge on the white page, and shadows are a third as strong (halved on
  the web). In dark it carries nothing.

## Covers

A project's cover is its latest thread's live screen, a terminal thread's last lines once it has three, or
otherwise generated art: one of six monochrome compositions picked by a hash of the id, so it never changes. Never a
letter or a symbol. On iPhone covers are 132 pt tall in two columns, and one column from the `.xxxLarge` text step.
