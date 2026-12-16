# Layout and elements

## Navigation

| Platform | Structure |
| --- | --- |
| The web under 700 px | The iPhone's, copied (`app/PhoneTabs.tsx`): a floating glass tab bar with Projects, Inbox (with its count), Schedules (the agenda) and Machines, and no Search button. Search is the Projects page's field under its title (`/search` opens it focused). A project opens to its chat, and the chat's threads button pushes its Overview (Back, "Overview", the plus that follows the tab, Threads, Files and Schedules), whose Files tab holds the Library. Machines opens with Agents and Connections rows over the machines. Settings opens from the avatar and has no Machines, Agents or Connections rows |
| iPhone | A floating glass tab bar with four tabs: Projects, Inbox, Schedules, Machines. One stack per tab. A project opens to its chat, and the chat's top-right button pushes its Overview (Threads, Files, Schedules). Machines holds Machines, Agents and Connections. Settings opens from the avatar. Add flows open as bottom sheets |
| Mac and iPad | The desk. A sidebar: New Project, search, Inbox (with its count), Schedules and Machines, then the projects as a chat list, and the account with Settings at the bottom (the Settings window on the Mac, the Account sheet on the iPad). The main column is the open project's chat, or Inbox, Schedules or Machines; a pane beside the chat holds the project's Overview or the page pushed onto it (a thread, a pull request). An iPad in a compact width (Slide Over, a narrow split) is the iPhone. See [apps.md](../../apps.md#the-mac-window) |
| The web at 700 px and wider | The Mac's window, copied: the same sidebar, main column and pane. See [apps.md](../../apps.md#web-app) |

- Window chrome comes from the platform. Never draw traffic lights or a menu bar.
- Titles sit centered in the nav row. There are no large titles.
- No tabs inside a screen. Page sections are grouped rows that push their pages. A segmented control appears as a
  form field, and in two places as a page's sections: a project's Overview (Threads, Files, Schedules), the pane the
  Mac, the iPad and the web keep beside the chat; and Machines (Machines, Agents, Connections). Mac and iPad filters
  are a toolbar menu whose icon fills while a filter is on.
- Every scroll view gets the system's soft scroll edge, and a bar over content (the composer, an approval's
  buttons) lets the content fade under it. The top of a chat has no fill of its own: the conversation runs up under
  the title capsule, the round buttons and the clock, and only the system's edge covers it there, gone right under
  the buttons. The status line is a glass capsule under the title while it has something to say (32 tall, the glass
  of a control over content) and takes no room when all is quiet.
- A thread is a pushed full page. Machine and harness names appear only in a thread's Details and in Settings.
  A question or a confirmation is answered in the chat, in its thread or in the Inbox; a setup step (a computer
  asking to join, a sign-in) only in the Inbox.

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
