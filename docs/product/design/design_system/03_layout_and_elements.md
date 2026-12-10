# Layout and elements

## Navigation

| Platform | Structure |
| --- | --- |
| iPhone, and the web under 700 px | A floating glass tab bar: Projects, Inbox, Library, plus search. One stack per tab. Settings opens from the avatar. Add flows open as bottom sheets |
| Mac and iPad | A sidebar: the projects, each with Chat, Threads, Schedules and Library; then New Project; then Inbox (with its badge), Machines, Agents and Credentials; the avatar at the bottom opens Settings. The content is list and detail (Inbox, Machines, Agents, Credentials, Schedules) or a chat with an inspector (project chat, thread) |
| The web at 700 px and wider | A sidebar: Search and Inbox (with its badge), then three headed sections: Projects (each with its icon, opening to Chat, Artifacts and Schedules), Workers and Connections; the fullest usage meter and the account at the bottom open Settings. A project's chat and its threads have the list of the project's agents on their left. See [apps.md](../../apps.md#web-app) |

- Window chrome comes from the platform. Never draw traffic lights or a menu bar.
- Titles sit centered in the nav row. There are no large titles.
- No tabs inside a screen. Page sections are grouped rows that push their pages. A segmented control appears only
  as a form field, and as the one switch of a project's Overview (Threads, Files, Schedules), which is the pane the
  Mac and the web keep beside the chat. Mac and iPad filters are a toolbar menu whose icon fills while a filter is on.
- Every scroll view gets the system's soft scroll edge, and a bar over content (the composer, an approval's
  buttons) lets the content fade under it.
- A thread is a pushed full page. Machine and harness names appear only in a thread's Details and in Settings.
  Approvals appear only in the Inbox.

## Cards or lists

- **Cards** only for things you recognize by sight: projects with live strips, threads, machines, Library previews.
- **Lists** for uniform things: Inbox, Agents, Credentials, Settings, Schedules.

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
| `screen`, `face`, `tool`, `code`, `inner` | 14 | A live screen, a thumbnail, a tool row, a code block, anything inside a card |
| `composer` | 30 | The composer |
| `sheet` | 48 | A sheet, which also has a grabber |
| `mac-group`, `mac-row`, `mac-card` | 14, 12, 20 | The Mac |

Buttons are pill-shaped.

## Glass

- Glass is for chrome: toolbar groups, the tab bar, the floating sidebar, menus and floating panels. On Apple
  platforms it is the system's Liquid Glass (`Theme.glass`); on the web it is a backdrop blur (`--glass`).
- Clear glass appears only over a live screen, for Pause and Take Over. Neighbouring glass controls share one glass
  container.
- In light, glass carries 5% gray so it has an edge on the white page, and shadows are a third as strong (halved on
  the web). In dark it carries nothing.

## Covers

A project's cover is its latest thread's live screen, a terminal thread's last lines once it has three, or
otherwise generated art: one of six monochrome compositions picked by a hash of the id, so it never changes. Never a
letter or a symbol. On iPhone covers are 132 pt tall in two columns, and one column from the `.xxxLarge` text step.
