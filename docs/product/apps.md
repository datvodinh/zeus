# Apps

Every app shows the same state from the same code: the Rust **client core** folds stream events into state and builds
each screen's view model. The platform shell owns the socket, navigation, sheets and toolbars ([one client core](infrastructure/README.md#one-client-core-for-every-app)). Screens
follow `docs/product/interaction-contract.md` sections 5 and 6, the design tokens in `design/tokens.json` and the
component contracts in `design/components.json`.

People use them in two modes ([users.md](users.md#two-modes-plan-at-the-desk-run-from-the-phone)): the Mac app and
the web app on a desktop for focus (defining a project, reading designs and diffs, deciding), and the iPhone for
execution (following progress, answering and approving in the Inbox).

| App | Code | Status |
| --- | --- | --- |
| iPhone and iPad | `apps/apple` (SwiftUI, Tuist), target `App`, plus `Widgets` | Current priority, for following work and answering the Inbox while it runs; on TestFlight at every version that changes the app |
| Mac | `apps/apple`, the same `App` sources for macOS 26, with its own window in `App/Sources/App/Mac` | Being built to `mac-spec.md` v1.1 ([The Mac window](#the-mac-window)); compiled by `apple.yml` on every pull request that touches it and seen only in background pictures (`docs/engineering/ci.md`, The Mac app's pictures) |
| Web | `apps/pwa/app` (Vite + React), on a web server of its own behind the broker's `/` | Full flows; the desktop app runs it from the broker it chose |
| Windows and Linux desktop | `apps/pwa/desktop/src-tauri` (Tauri 2) | A shell with one page of its own, Server: it opens the broker you choose and runs the web build that broker serves ([The desktop app](#the-desktop-app)); built, no installer released with it yet |
| Landing page | `apps/landing` (Vite + React) | A static site, one app with two routes that show the product: the main page at `/` and the page for business readers at `/team` ([The landing page](#the-landing-page)); not served by the broker; deployed to Cloudflare by hand ([Deploying the landing page](#deploying-the-landing-page)) |

## The landing page

`apps/landing` is the public site that shows the product: long pages of real screens and screen recordings. It is
a static site with no sign-in, no client core and no call to the broker, so it shares no code with the apps.

It is one React app with two routes. `src/router.ts` picks the page from the last part of the address, so the
site works from any folder of a host; there is no router dependency. The main page is in the first bundle, and the
business page's code and stylesheets load only when its route is shown (`src/Site.tsx`).

| Route | Page | Code | For |
| --- | --- | --- | --- |
| `/` | Main | `src/App.tsx` | Someone who runs agents: machines, brokers, the fleet |
| `/team` | Business | `src/business/App.tsx` | Someone who runs a business. It presents the product as their agent team: outcomes first, no machines or setup, and every example a plain business task (marketing, sales, support, finance) |

```sh
pnpm --filter landing dev       # http://localhost:5174 and http://localhost:5174/team
pnpm --filter landing build     # apps/landing/dist: plain files with relative URLs, for any static host
```

A host that can rewrite addresses sends every path to `index.html`. For one that cannot, the build also writes the
app as `team.html`, with that page's title, so `/team` and `/team.html` still open the business page.

### Deploying the landing page

The site runs on Cloudflare as a Worker that only serves the built files: no script, no server code
(`apps/landing/wrangler.jsonc`). Deploying is one command, run by hand from a machine that holds a Cloudflare login;
no workflow deploys it.

```sh
mise run //apps/landing:deploy   # builds, then uploads apps/landing/dist with wrangler
```

```mermaid
flowchart LR
  build["pnpm build<br/>apps/landing/dist"] --> wrangler["wrangler deploy"]
  wrangler --> worker["Cloudflare Worker<br/>static files only"]
  worker --> root["/ : index.html"]
  worker --> team["/team : team.html"]
  worker --> other["any other path : index.html"]
```

| Thing | Value |
| --- | --- |
| Worker name | The product name from `product.json` in lower case, then `-landing`. The task passes it with `--name`, so the config file carries no product name |
| Address | `https://<worker name>.<account subdomain>.workers.dev`, plus any custom domain added to the Worker in the Cloudflare dashboard |
| Sign-in | `wrangler login` once on the machine, or `CLOUDFLARE_API_TOKEN` (Workers Scripts: Edit) and `CLOUDFLARE_ACCOUNT_ID` in the environment. Never in the repo |
| Routes | `/team` is served from `team.html` and `/team/` goes to `/team`, so the page's relative URLs resolve; every unknown path gets `index.html` and the app picks its page (`src/router.ts`) |

After a deploy, open `/` and `/team` on the live address at phone and desktop widths.

| Part | Where | What it holds |
| --- | --- | --- |
| Sections | `src/sections/` | One component per section, in reading order in `src/App.tsx`: navigation, hero, the marquee of agent tools, the network graph, how it works, the phone that turns, the feature reel, privacy, the closing and the footer. The ones both pages use (navigation, hero, marquee, graph, how it works, closing, footer) take their words, links and media as props, and each page's `App.tsx` holds its own |
| Styles | `src/styles/` | One stylesheet per section; `index.css` imports them in the order the cascade needs |
| Effects | `src/effects/` | What moves: the scroll reveal, the films (loaded and played only near the viewport), the scroll-driven hero and turning phone, the lit step of the story. `startEffects` starts them once the page is mounted |
| Network graph | `src/network/` | The canvas graph: a seeded layout (the same on every visit), packets on the links, and the marks of the systems and agent tools. Every broker is a living Mochi (`hubs.ts`): the first is clear, the others each have a color, and it perks up when one of its computers asks the phone or the pointer is on it. Given a `map`, it draws a business in place of computers: at each hub a team's name and its own Mochi, with a color and a hat, and a tool's mark on each tile |
| Mascot | `src/glass/`, `public/glass/` | Mochi, the clear glass cat with pixel eyes. `Glass.tsx` puts one on the page: the navigation, the closing, the footer, and on the business page the message bar, the morning note and the trust diagram. The rest draws it live on a canvas from one still picture of the body, plus a hat or an item: the pictures are in `public/glass/`, and only the ones these pages use. It stands on the page itself, never on a disc or in a ring. With "reduce motion" on it rests in one pose |
| Business page | `src/business/` | What only the business page has: its sections (the departments with their message bar, the night's timeline, the row of systems, the trust diagram), their effects and stylesheets, its words (`content.ts`) and the marks of the tools on its map (`tools.ts`). Its stylesheets load after `src/styles/`, so the look stays the same; where they change a shared section they hang on the `business` class the page puts on the document, so they never reach the main page |
| Media | `public/img/`, `public/films/`, `public/business/` | The screens (WebP) and screen recordings (MP4) the pages show. They show the new design of the apps and are recorded from its clickable prototypes outside the repo, on a clock that moves one frame at a time, then committed as files. An iPhone picture is 804 × 1748 and the Mac film 1920 × 1200. `img/f-<film>.webp` (`m-mac.webp` for the Mac) is a film's first frame, shown until it plays, and a film fades back to that frame so it loops without a jump. `img/p-<name>.webp` is a screen that stands still. The business page has its own set, told as a small shop's own work with its teams in the colors and hats of the page's map, in `public/business/` |

The page has the colors of the apps' new design in the dark: a black page, soft gray cards and glass, and white for
what is yours. They are tokens at the top of `src/styles/base.css`, written in the page's own stylesheets: it does not import `@app/tokens` or `@app/ui`, and the color check (`tools/lint/colors.mjs`) does not cover it. The
product name comes from `product.json`, as in the web app. With "reduce motion" on, nothing animates: the graph is
drawn once, films get controls, and the pinned scenes lie flat.

It has no end-to-end test: there are no flows to drive. A change is checked by building it and looking at every
section of both pages at phone and desktop widths (`docs/engineering/ci.md`). A change to a shared section shows on both pages.

## The Mac window

One window, the desk (`App/Desk/DeskRoot.swift`, design in `zeus/design-system/mac/mac-spec.md` v1.1): a
`NavigationSplitView` with the sidebar and the main column, and the pane as its trailing inspector, all as the system
draws them (the spec's "System window chrome": no hand-built panels). It is the iPhone app's pages laid side by
side, not a second set of screens, drawn for a pointer and a keyboard at the Mac's own sizes
([design system, Scale](design/design_system/01_foundations.md#scale) and
[The desk](design/design_system/03_layout_and_elements.md#the-desk)). An iPad in a regular width draws the same desk
at touch sizes; what only the Mac has stays in `App/Mac` (the iPad's differences are at the end of this section):

- A part that differs between the two desks picks in one place: `DeskLook.pointer` (`DesignSystem/DeskLook.swift`)
  is true on the Mac only, and `DeskLook` holds the pointer's sizes from the `native.desk` tokens with the row
  fills (`deskRowFill`: white 10% selected, 5% under the pointer; `deskHover`; `deskPaneRow`). The columns' widths
  are `DeskColumns.mac` and `DeskColumns.pad` in `AppRules` (`Desk.swift`), read through `DeskMetrics.columns`.

- `Nav` moves the iPhone's stacks on the desk too, with `desk` true. `nav.tab` picks the main column: the open
  project's chat, Inbox, Schedules or Machines. What the iPhone pushes over the chat (the Overview, a thread, a
  folder) goes on `nav.projectsPath`, which the Mac shows in the pane beside the chat, with the project's Overview at
  its root. `nav.pane` says whether the pane is open; the chat's threads button opens and closes it, a thread tag in
  the chat opens it on that thread, and Escape closes it (after the palette, a filled page and the live frame, below).
- The pane (`DeskPaneColumn`) lays its pages out itself: the Overview, and over it the page on top of `nav.projectsPath`,
  with a thread's own back button calling `nav.back()`. It has no navigation stack of its own, because a stack
  inside the inspector pushes over the whole main column on macOS 27 and the chat disappears.
- The chat's toolbar is one block (`Features/Chat/ChatBar.swift`) so that its order holds: on the Mac the project's
  title leading (its Mochi, its name, and the status as a second line: `ChatStatusLine(inline:)`), which opens
  Project Settings as a popover (`ProjectSettingsPopover`; its Coordinator row opens `CoordinatorSheet`); on an iPad the project capsule in the center with the status capsule under the bar. On the right
  sits the pane's one action (plus while the pane shows the Overview, the thread's ··· menu,
  `Features/Thread/ThreadMore.swift`, while it shows a thread), then the threads button as the window's last item;
  on the Mac the two share the system's group, on an iPad a fixed space parts them. With the Mac's title leading,
  an empty centered item (`DeskBarCenter` in `App/Desk/DeskBar.swift`), declared first in the block that holds a
  page's buttons, keeps them at the trailing end: without it the system lays them out right after the title. The plus counts on `nav.overviewPlus` and the Overview acts on its open tab. The pane is
  painted one step lighter than the window by a faint white wash over all of it. It is 400 wide until you drag its
  edge, between 320 and what leaves the main column 400 (`DeskColumns.paneMax`); an iPad's is 450 and stops at 360. Its content is inset 16, and its
  first row (the Overview's tabs, or a page's back button and capsule) is centered 78 from the window's top.
- Every toolbar button on the Mac is a plain button the system draws (New Project, plus, the thread's menu, threads,
  the Schedules and Machines buttons), so they share one look and dim together in an inactive window, and each has
  a tooltip with its name and key (`.help`). The threads button is the system's
  prominent button in white 20% while the pane is open. The system clips a button's label to its 36 circle, so the
  threads button's needs-you dot is placed from the glyph's center (+8, -10.5) and sits whole inside the circle,
  clear of the glyph.
- A thread's last item rests clear of the fade above the input bar (`BottomFade`, shared with the iPhone): the fade
  starts under it and is solid by the bar's top edge, so content dims only while it scrolls under.
- Machines (`DeskMachines`) is Machines, Agents and Connections as a segmented control centered in the toolbar
  (the regular control, 300 wide, on the Mac): the
  tiles four across in a column up to 1062 wide, Agents and Connections as the same grouped list in the reading
  column (`Features/Machines/ConnectionList.swift` gives Connections the Agents page's look on the Mac). Agents
  has no plus, so a hidden one holds its place in the toolbar and the tabs do not move between the three pages.
- Two things the system does not do on macOS 27 are done by hand. `MacSidebarPin` sets the sidebar's range, 200 to
  320, on the split view's own item and puts its edge at 240 on a first launch, since
  `navigationSplitViewColumnWidth` does not reach it and a first launch opens 144 wide; after that the edge is where
  you dragged it. The toolbar's background is hidden and root pages draw their own soft edge under it (`deskPage`), since the
  system's scroll edge is a lighter band as wide as the reading column. The iPad's split view needs neither.
- The sidebar (`DeskSidebar`): New Project at its top, the search field, Inbox (with the needs-you count),
  Schedules and Machines, then the projects as a chat list (the iPhone's `ProjectRowView`; right-click pins, mutes
  or archives), and the account with Settings and Sign Out pinned to the bottom. On the Mac the rows are the
  pointer's (32, a project on two lines at 44: `ProjectRowView(line:)`), and the sidebar hides with the system's own
  button and View, Hide Sidebar (`SidebarCommands`). After a click in it, Up and Down open the place a row away
  (`DeskSidebarKeys`). An iPad's is 306 and fixed, with its rows at touch size.
- Inbox on the Mac is a list beside its item (`DeskInbox`): `InboxScreen(selected:pick:)` in a 340 column and
  `InboxItemScreen(split:)` in the rest, the first item shown until you pick one. Up and Down move through the
  list. Beside the list Deny and Approve are a dialog's buttons, 30 tall at the trailing end (`deskDialog`). With nothing waiting it is the empty page alone. An iPad's list pushes the item's page.
- A message under the Mac's pointer shows React, Reply, Copy and More at its top trailing corner
  (`Feed/Actions/HoverActions.swift`, on every bubble and the agent's text). They are the right-click menu's own
  items (`MessageMenuItems`), so the two never differ.
- A thread in the Mac's pane has one header row (`Features/Thread/ThreadHead.swift`): a plain Back, the title over
  where it stands, and the count. The iPad and the iPhone keep the stacked header.
- Search is the Command K palette (`DeskPalette`, shown while `nav.searching`): one glass panel over the dimmed
  window listing projects, threads, messages and files by kind, up to eight rows with their labels before it
  scrolls (it never ends on a label). On the Mac a row is one 36 line with its kind's glyph; on an iPad two lines. It has one highlight, on the first row until the arrows or a moving pointer
  take it; Return opens it, Escape closes. A thread opens in the pane beside its own project's chat (`nav.showThread`).
  A message opens its project's chat scrolled to the message, in the middle (`nav.reveal`, `FoundMessage` in
  `AppRules`), and its row shows the found-message fill, white at 13% as a selected sidebar row, fading out over 1.5 s
  (`Features/Chat/Found.swift`). Find in chat's current match has the same fill, held.
- The live screen leaves the window (`MacScenes`, `MacScreenWindow`): Full Screen on the live frame opens the thread's
  screen in a window of its own (title, screen, current step, x/y, the picture in picture button), dark in both modes
  as Full Screen is (its title bar follows the app). Picture in picture
  is a 306 tile in a plain window at floating level, so it stays over every app; a drag settles it in the nearest
  corner of the display (`MacCornerSettle`), a double click opens the full window, and the pointer over it fades in
  close and full size. Both only watch. While the screen is live, Open in New Window, first in the thread's ··· menu,
  opens the same screen window.
- Whether the live frame is open over a thread is `nav.frame`, not the thread page's own state, so the window's Escape
  reaches it: Escape closes the palette, then a page filling the window, then the live frame, then the pane, and with
  none open does nothing (`EscapeStep` in `AppRules`).
- Mochi sits in the menu bar (`MacMenuBar`, a `MenuBarExtra` in window style): the open questions, answerable there,
  then the working threads with their x/y and step, and Open. The icon is Mochi's template glyph (`MenuBar` in the
  asset catalog, drawn in `zeus/design-system/mac/menubar`), swapped for the one with a dot while something needs
  you, and the Dock icon's badge carries the same count. Settings > Show in menu bar hides
  it. A Debug build started with `E2E_MENU_BAR_WINDOW=1` also opens the panel's content in a plain window, for the
  pictures (`TestLaunch` in `AppRules`).
- A pull request or a thread's changes (`MacChangePane`) is a page of the pane: the same head, checks, file rows and
  stacked diff as the iPhone's page, with Merge pinned at the end. Expand opens `MacDiffWindow`, a window of its own per
  change (`MacScenes`, id `diff`, 1196 by 640): files on the left, Unified or Split, and Merge.
- Settings is the system Settings window as tabs (`App/Mac/MacSettings.swift`, 640 wide): General, Appearance,
  Approvals, Notifications, Network, Account, Backup and Advanced, each the page the iPhone pushes for that group,
  and the window reopens on the tab you left (`settingsTab`). A cell in General's form takes the form's inset
  (`deskForm`).
- What the iPhone opens as a sheet opens at its control or in the pane on the Mac: the model capsule's picker is a
  popover over the capsule (`ModelCapsule`), a thread's Details cover the thread in the pane (`ThreadDetailsHost`;
  a Debug build started with `E2E_THREAD_DETAILS=1` opens them with the thread, for the pictures),
  and the pane's All files (behind the Files tab's cards) are dense rows under small labels (`Features/Files/FileDense.swift`: `FileDenseRow`,
  `FileGroup`).
- With no projects, the main column is the first run board (`DeskFirstRun`): Mochi, "Welcome to" the app, New
  Project and, while it lasts, Getting started as a card under it. The sidebar keeps its three places.
- Pages keep to the reading column, `min(720, width - 86)` (`DeskColumn`). The Mac's input bar is always two rows
  (`ComposerLayout(tall:capsuleTrails:)`): room to write, two lines to ten, over the plus, the model capsule, the mic
  and Send at 28, and Command Period presses Stop. An iPad's is the iPhone's bar at 50 tall. The composer keeps its
  bottom edge 20 above the window's in both columns. Under 1000 wide with the pane open (1100 on an iPad), the
  sidebar hides and its button shows at the toolbar's leading edge (`DeskColumns.sidebarHidden`).
- Sizes come in three sets (`Sizes` in `AppRules`): the iPhone's, an iPad's desk at 0.9, and the Mac's at 0.8 with
  nothing under 10 points and the chat's text at 15. `TextScale` multiplies text, `.grown` metrics and `.kit` sizes
  by the set's factor, and the Text size setting steps from there (View, Bigger and Smaller on the Mac). Sizes that
  only the desk has are written in Mac points (`Font.mac`, `DeskMetrics`, `DeskLook`).
- A sheet on the Mac is a dialog: the title leads, and Cancel and the main button sit at the trailing end of the
  foot at 30 tall (`PillButtonStyle` inside a sheet, `CreateButton`). New Project (520 wide) and Add a Machine are
  drawn this way; a sheet that has not been redrawn keeps the iPhone's layout with these buttons.
- The window is at least 800 by 520, reopens the last project and remembers whether its pane was open. The account
  is the `Settings` scene.
- The Go menu's Command 1 to 4 are Chat, Threads, Files and Schedules (`GoPage`): the open project's chat, then its
  Overview in the pane on that tab.
- The iPad (an iPad in a compact width, Slide Over or a narrow split, is the iPhone; `AppLayout`): the account row's
  Settings opens the Account sheet, as the iPhone's avatar does. The live screen keeps the iPhone's Full Screen cover,
  and picture in picture floats over the app (`PipScreen`) and closes the thread in the pane, since there is no
  second window. Changing width carries the Projects stack across, keeping the page on top (`DeskPane`). A project's
  pages have no segmented control. The palette's rows take a tap; arrows, Return and Escape work from a keyboard.
  Escape gives a filled page back to the pane, then closes the live frame, then the pane, from a hardware keyboard
  too: a key command, off while it would close nothing.
- The iPad's sizes follow its layout (`SizesFollowLayout`): its desk is the Mac's window at touch sizes, the
  iPhone's at 0.9 (chat text 19, the input bar 50 tall, round buttons 40), and its compact width is the iPhone at
  the iPhone's. Each
  layout keeps its own Text size step (`textSizeDesk` and `textSize`), so the desk opens on the Mac's sizes whatever
  the iPhone layout was left on. A round button drawn at 40 still takes a touch across 44 (`kitTouch`), and the
  system's own text (menus, alerts) is one Dynamic Type step under the chosen one. A thread or New thread in the
  pane leaves the navigation bar shown, since on an iPad that bar is the desk's toolbar: the thread's ··· menu is
  the system's button there, as on the Mac, and the iPhone's own glass circle only in the iPhone's header row.

- The keyboard (`AppCommands`; the iPad's too with a hardware keyboard): Command N New Project, Command T a new
  thread, Command Shift N a new message, Command K search, Command 1 to 4 the project's pages, Command Option I the
  threads, Command Shift I Inbox, Command Shift M Machines, Command [ Back, Command Option Down and Up the next and
  previous project (`Desk.neighbor`), Command I Project Settings, Command R Reload, Command Shift R Resolve, and
  Command Plus, Minus and 0 the Text size; the Project menu also has Pin, Mute and Archive for the open project and
  the Thread menu Stop ([the desk's keys](design/design_system/06_interaction_and_states.md#the-desks-keys)). In the composer
  Return sends on the Mac, Shift Return adds a line and Command Return sends; Up in an empty composer puts your last
  message of that chat or thread in it to edit, as Edit in its menu does, and Escape drops the edit.
- The web composer keeps a sent message's words until the broker has it, so a refused send leaves them to send again;
  words typed in the meantime stay when it lands.
- Command F opens the find bar at the top of the chat, or of the thread in the pane when you last typed there
  (`FindBar`, `FindPlace`): the loaded messages that hold the words, case ignored, starting on the newest, with
  "3 of 12". Return or Command G goes to the next match, Shift Return or Command Shift G to the previous one; the
  match is scrolled to the middle with the found-message fill behind its row. Escape or Done closes the bar.
- Keys 1 to 9 answer the newest open question on screen, as a tap on that option does, while the focus is not in a
  text field; its options show their numbers at the trailing edge (`AnswerKeys`). In the composer the key types the
  digit.
- Files dropped on a chat join its composer's tray, as the plus's Files does, with a dashed outline and "Drop to
  attach" while the drag is over it (`fileDrop`); over 25 MB or a folder is left out with a toast. A thread takes no
  drop: its messages carry no files. A sent attachment, a file chip and a row in Files drag out to Finder or another
  app as the file, downloaded when it is dropped (`fileDrag`).

Not built yet on the Mac: the Mac layout of Machines, and the dialogs other than New Project and Add a Machine
([gaps.md](../engineering/gaps.md)).

## Client core

`apps/shared/client-core` is sans-IO. A shell hands every `event` frame's `StreamEvent` (protojson text) to
`Core::ingest`, which folds it into per-stream state (by `seq`, merged by `id`, `fold.rs`) and returns which stream
changed (or nothing for a duplicate). Views (`view/`, one file per screen; `screens.rs` builds them) are plain structs per screen: chat, thread, inbox, fleet.
Questions are `QuestionVm` (an `Item::Question` in chat and thread feeds, open ones in `InboxView.questions`; a
project's ask to use machines carries them as `machines`); an
approval that has a question (`ApprovalVm.question`) is not a feed item. The
chat view carries the coordinator's live output like a thread carries an agent's: `working` and `working_since_ms`
come from the wake's `session_state`, and its thoughts, tool calls and streamed reply are ordinary items
([agents/coordinator.md](agents/coordinator.md#live-output-in-the-project-chat)). After
a reconnect the shell resubscribes with `Core::cursors()`, so the broker replays only what was missed.

It is exposed as:

- **UniFFI** for Swift (`apps/shared/ffi`, built into `apps/apple/Shared/CoreFFI.xcframework` by `cargo xtask apple`);
- **wasm-bindgen** for the browser (`apps/shared/wasm`, loaded by `@app/client`);
- the desktop app (`apps/pwa/desktop/src-tauri`) links none of it: its window runs the broker's web build, wasm and all.

Golden streams in `proto/testdata` exercise the fold.

## Project rows

The Projects list is a list of chats (contract 18). `project.list` answers whole rows, pinned first and then by the
latest message (`project.list {archived: true}` lists the archived ones), and the `projects` stream carries
`project.changed` with the whole row (`p:<id>`) whenever it changes, at most once a second per project
(`project/projects/rows.go`; any event on a project's chat stream schedules it). A project's rows are read and sent
one at a time, so the last one on the stream is the newest. A row is:

- `avatar`: `<look>-<tone>` from `design/avatars.json` (twelve Mochi busts, three circle tones). The broker picks the
  first look no other project uses, starting at FNV-1a of the project id, and gives older projects theirs on start.
  `project.create` and `project.update` take a key; an unknown one is refused.
- `last_message {text, from, thread, thread_title, at_ms}`: the latest chat post or question, with Markdown and link
  syntax removed, at most 140 characters ("2 files" for a post with only files). The apps add "You: " or the thread's
  title.
- `unread` (posts that are not yours after the read mark; `project.read {project, seq}` only moves it forward),
  `open_questions`, `active_threads`, and `pinned`, `muted`, `archived` (`project.flags`, each optional).

**Archived and deleting a project.** Projects on the iPhone, the iPad sidebar and the Mac and web sidebars end with
"Archived" and the count, shown only when there are archived projects; every app reads `project.list {archived:
true}` with the list and again whenever the `projects` stream moves. Archived opens the list, newest first, with
the rows of Projects (a sheet on the Apple apps, `/archived` on the web, `features/projects/archived/`). Swipe or
hold a row (right-click on the Mac and web) for Unarchive and Delete Project (red). Delete opens a sheet (a dialog on
the web) that says what goes and what stays, then Cancel and Delete; Delete sends `project.delete` and asks for the
passkey (Face ID with the device key on Apple) only when the broker answers `passkey`, then sends again; a refusal
shows its line over the buttons ("Update linux-01 to delete this project"). The core folds `project.removed`
(`client-core/src/projects.rs`): the project's chat, threads and Inbox rows leave every view and a late event of
it is not taken; `removed_projects` names the projects that went. An app that listed one drops its rows, closes any
page of it to Projects and says "Storefront was deleted"; an old removal the stream replays changes nothing
(`hosts.md`, Deleting a project).

## Web app

- `apps/pwa/packages/protocol` (generated types), `apps/pwa/packages/tokens` (CSS variables from `design/tokens.json`),
  `apps/pwa/packages/client` (the socket, auth helpers and the wasm core behind one TypeScript API), `apps/pwa/packages/ui` (React
  components generated against `design/components.json`). `@app/ui` never imports `@app/client`
  (Oxlint rule).
- `apps/pwa/app/src/features/<name>/` (one screen, detail or sheet per file): onboarding, projects, chat, threads, thread, inbox, library, schedules, machines,
  credentials, settings, files, git.
- **The wide window is the Mac app's window** (`app/mac/`, owner's choice 2026-12-07: "exact Mac copy"). At 700 px
  and wider the web draws the Mac's three columns at the pointer desk's sizes
  ([The desk](design/design_system/03_layout_and_elements.md#the-desk); the styles are `app/mac/styles/`, with
  sheets and menus drawn beside the window scoped by `[data-desk]`): the sidebar (`MacSidebar.tsx`: 240 until you
  drag its right edge, between 200 and 320; Hide Sidebar at its top or Control Command S hides it, Show Sidebar at
  the main column's leading edge brings it back, and the browser keeps both, `side.ts`), the main column and the pane
  (`MacShell.tsx`: 400 until you drag its left edge, `PaneEdge.tsx`; never under 320, the main column never under
  400; the arrow keys move the focused edge, a double click sets 400 again, and the browser keeps the width). The sidebar has New Project (the plus at its top), the search field (⌘K opens the palette,
  `Palette.tsx`: with nothing typed the newest threads and every project; typed, the Mac's four groups from
  `components/search/hits.ts`: Projects (4), Threads (6, by title or goal), Messages (6, from the chats the app holds;
  one opens its project's chat) and Files (6, `files.search` over every project once typing pauses; one opens the
  viewer)), the 32 rows Inbox (with its count), Schedules
  and Machines, the projects as the Mac's chat list (a Mochi avatar, the name and time, one line of the latest
  message, the question or unread count, a working dot) and the account row, whose menu has Settings… and Sign Out.
  The arrow keys move through its rows, and through the rows of the pane's lists (`lib/arrowKeys.ts`). The window
  is named after the open project (`app/mac/title.ts`).
  The main column is the project's chat under a toolbar line whose title leads (avatar and name; it opens
  Project Settings, see below) with the status as its second line ("All quiet", "2 working · 1 needs
  you", the coordinator's computer off or restoring), and the threads button at its trailing end. The pane is the project's Overview (Threads, Files, Outputs,
  Schedules under the native segmented control, `Overview.tsx`) or a page pushed onto it: a thread, a pull request, a schedule,
  the Coordinator page. Under 1000 px with the pane open the sidebar tucks away behind a show-sidebar button.
  Inbox, Schedules (the agenda) and Machines (Machines, Agents and Connections tabs, `MachinesPage.tsx`) open in the
  main column; `/library` opens the last project's Overview on Outputs, where its Library is. Settings opens over the app as a window of tabs, 640 wide (`features/settings/SettingsTabs.tsx`): General, Appearance, Approvals, Notifications, Network, Account (with Backup) and Usage (with Advanced's limits; the Mac's Settings window has no Usage). It reopens on the tab you left, and Escape closes it unless a sheet or a menu is open over it. Under 700 px Settings is the Account page, one list (`features/settings/SettingsList.tsx`). A sheet (New Schedule, Add a Machine, Add a Connection) covers the whole window, wherever the page that opens it sits, and on a wide window it is a dialog: the title leading, Cancel and the main button at the trailing end of the foot (`components/form/StepSheet.tsx`, `app/mac/styles/dialogs.css`).
  The window's keys are `app/mac/keys.ts` ([the desk's keys](design/design_system/06_interaction_and_states.md#the-desks-keys)), and a message under the pointer shows React, Reply, Copy and More (`feed/actions/HoverActions.tsx`). Old
  addresses (`/workers`, `/connections`, `/credentials`, `/machines/credentials`, `/settings/agents`, `/p/<id>/library`)
  open the page they named (`movedTo`, `useMacRoute` in `app/mac/routes.tsx`). Under 700 px the web copies the iPhone (`app/PhoneTabs.tsx`,
  `app/phoneRoutes.tsx`): the floating glass tab bar has Projects, Inbox (with its count), Schedules (the agenda, at
  `/schedules`) and Machines, with no Search button. Search is the Projects page's field, always under its title
  (`features/projects/ProjectSearch.tsx`: projects by name, threads by title or goal, then the palette's Messages and
  Files); `/search` opens it focused. The
  chat's threads button pushes the project's Overview, the same `app/Overview.tsx` as the pane, with Back, "Overview",
  the plus that follows the tab (New thread, Add File, New Schedule) and the segmented control; its Outputs tab holds the
  Library, and `/library` opens the Projects list. Machines opens with Agents and Connections as rows that push their
  pages, then a Machines label over the tiles; Settings has no Machines, Agents or Connections rows. A page inside the
  pane or the Overview draws its iPhone layout (`usePlace`, `useWide`).
- **Project Settings** (`features/projects/ProjectSettings.tsx`, copied from `ProjectSettingsScreens.swift`): the
  chat's title on a wide window (or Command I) opens it as a popover under the title, and the gear on a phone's chat
  bar as a sheet (`SettingsFrame.tsx`): Name, Instructions, Threads
  See (own thread tree or the whole project), Repositories, a Coordinator row that opens the Coordinator page,
  Machines (`ProjectMachines.tsx`: every computer that runs threads with an `AccessCell`, Always, This thread or Ask;
  the coordinator's own reads "The coordinator runs here"; the changes go with Save as `allow_machines` and
  `revoke_machines` through `stepped`, so Always asks for the passkey), and the
  Mascot (`MascotPicker.tsx`: the twelve busts in four columns, then the three fills). Save sends `project.update` with
  `avatar` as `<look>-<tone>`, and the row, the chat's title and the Inbox show the new Mochi. The row menus stay Pin,
  Mute and Archive.
- **Picture in picture** (`components/pip/PipTile.tsx`, `lib/pip.ts`, copied from `PipScreen`): leaving a working
  thread while its screen is open big floats that screen in a tile over the app, inside the tab: the picture, what it
  does now and the plan count. It is 306 wide on a wide window and 176 on a phone; a drag settles it in the nearest
  corner, a click opens the thread again, and Close shows on hover (always on a phone). The thread's own page and its
  Control page hide it.
- **Text size** (`features/settings/TextSize.tsx`, `lib/textSize.ts`): Settings has the iPhone's row above
  Appearance, a small A, five steps and a large A. A step is the iPhone's Dynamic Type size over its default (0.89, 1,
  1.1, 1.21, 1.47) set as `zoom` on `<html>`, so the whole app follows at once; it is kept in this browser's
  localStorage and `index.html` applies it before the first paint. Pointer and box positions come on the screen's
  scale while a fixed element's left and top are zoomed, so the glass menu, the composer's dock and the tile's drag
  divide by the zoom (`rootZoom`).
- **The chat** (`features/chat/`, `feed/`): your message is the accent bubble; the coordinator's words are a gray
  bubble as wide as their text (`.cbub`, design system 67);
  a thread's post is a gray bubble too, with the thread's icon, title and time as a label on top
  (`feed/ThreadLabel.tsx`), one per run of posts; a thread the coordinator starts is a white pill of its own
  (`feed/ThreadPill.tsx`, design system 68) with the thread's icon, which reads "Step 2 of 5"
  while it works and "Done · 12:02" once the thread is at rest; a thread whose question is open shows "asks" over
  the question instead;
  tool runs show only inside a thread. The composer is the Mac's one glass row: plus, field, mic (the browser's speech
  recognition where it has one) and Send, which stays in place and is dimmed while the field is empty.
- **Message actions, menus and motion** (`feed/actions/`, `components/menu/`, owner, 2026-12-10: the web as seamless
  as the iPhone): right-click a message on a wide window, or hold it at phone width, for the glass menu
  (`ContextMenu.tsx`, opened by `useHold`): the five reactions, Reply, Copy, Forward, Edit (yours) and Delete. The
  marks show as on the iPhone (`Marks.tsx`): reaction chips (hanging off your bubble), Edited, Forwarded to or from,
  the quoted reply in your bubble, and "Deleted · Undo" for five seconds before `message.delete` goes out. Reply and
  Edit put a card in the box (`MessageBox.tsx`, which also keeps the words you type, so a letter redraws the box and
  not the screen around it); Forward opens the sheet of the project's threads (`ForwardSheet.tsx`).
  Project rows (Pin, Mute, Archive), Inbox rows (Delete), schedule and agenda rows (Run Now, Pause or Resume) and
  thread links (a peek, Open, Resolve or Reopen, Stop) have the same menu. The chat and a thread have the
  scroll-to-bottom button over the box (`ScrollDown.tsx`), keep a draft per box (`lib/drafts.ts`), and float Resolve
  and the button above the box however tall it grows (`useDock`); the same measure sizes the shade the
  conversation fades out under above the box (`.cshade`). Pages move with view transitions (`lib/router.ts`,
  [design system 06](design/design_system/06_interaction_and_states.md#holding-swiping-and-scrolling)): a page's
  own Back button goes back in the move too (`navigate(to, false, true)`), and the wide window opens and closes its
  pane in one move of its own (`app/mac/paneMove.ts`, `data-moving`), which the router leaves to it.
- **A thread** (`features/thread/ThreadBar.tsx`): in the pane, the toolbar has the ··· menu (New Thread, Details,
  Resolve or Reopen, Pause or Resume) and the threads button; under it Back and the
  thread's glass capsule (its icon, title and the plan count "2/5"; a click drops the plan's steps from under it,
  `PlanCapsule.tsx`, [design system 04](design/design_system/04_components_and_assets.md#the-plan)), then the status line, which reads "Done · 12:02" once the
  thread is at rest. On a wide window that header is one row: a plain Back, the title over the status, and the
  plan count at the trailing end. The conversation's first row is how the thread started (`feed/Started.tsx`, design system 67):
  who started it and when, your own messages with their files, then the coordinator's brief in a gray bubble,
  folded to six lines with Show more when it is long (`feed/Brief.tsx`, `briefFold.ts`); a
  note the coordinator sends later is a gray bubble labelled Coordinator where it arrived, folded the same way
  (`GrayBubble` in `feed/Started.tsx`). The coordinator's bubbles, here and in the chat, carry the project's Mochi
  and "Coordinator" on top (`feed/CoordinatorLabel.tsx`, design system 70). Only a thread that drives a screen has the
  72 px strip above the conversation, which opens the screen big (a computer thread has it while it waits for its
  screen too); terminal work has none. In the conversation each run of calls is one gray line (`feed/calls/`, design
  system 66): "Ran 2 commands, edited 1 file", the call still running by name with the dots, failures counted in red.
  The line opens its calls (`CallsPanel.tsx`): a popover beside the line from 700 px (420 wide on the list, 640 on a
  page of code; the arrow keys, Return and Escape work it) and a sheet from the bottom under 700 px (half height,
  dragged up to full). The list is one row a call on a rail, with what it did, what it acted on and its result; a row
  opens the call's page (the command with Copy and what it printed, a diff with its counts, a file's lines, the hosts
  it reached), and one call alone opens straight to its page. A computer step's row shows the screen as it was in the
  screen's place (`StepPicture`: the picture, label, why, time and Back to Live, contract 15); a picture that is gone
  leaves the words. Details (model, runs) open from the menu in place of the conversation.
  New Thread opens the Apple apps' sheet over the window (`NewThreadSheet.tsx`): "What should it do?", Title filled
  from the goal's first sentence until you edit it, and Runs on (Coordinator picks, or an approved computer); Start
  sends `thread.spawn` with `from_thread` and opens the new thread, and a refusal stays on the sheet in the broker's
  words.
- **The Overview's plus** (`app/Overview.tsx`) follows its tab: New thread on Threads, New Schedule on Schedules,
  Add File on Files; at phone width the pushed Overview has the same plus. New thread opens the empty thread page at
  `/p/<id>/threads/new` (`NewThreadPage.tsx`, copied from the Apple apps'): Back, the capsule "New thread"
  and the "Message thread" box focused with the model capsule ("Automatic" until you pick).
  The first message sends `thread.spawn` with the project, and the thread's page replaces the empty one; Back with
  nothing typed leaves nothing.
- **Inbox** (`features/inbox/InboxScreen.tsx`, design system 65): one mail-style list of everything that waits for
  you, newest first (`items.ts`): open questions, steps that wait without a question, and sign-ins to finish; a step
  that asks is one row, its question's. A row is the project's Mochi avatar (a computer for what has no project), the
  project and the age, the ask in up to two lines, and where it comes from (`InboxRow` in `@app/ui`). Nothing waiting
  is Mochi's empty scene. On a wide window the list stays, 340 wide, beside the page of the row you selected, the
  first one until you pick, and Up and Down move through it; on a phone a row pushes its page. A row opens its page
  at `/inbox/<id>`: a question's page (`QuestionPage.tsx`: the head,
  the question as the title, its options as rows), a step's (`ApprovalDetail.tsx`: the head, the ask, the command and
  facts, Thread and Machine, Deny and Approve pinned to the bottom on a phone, and Ask Why for a schedule, a pairing, a
  credential, a branch push or a write through a capability; there is no Always Allow or Allow This Host, as on the
  Apple apps, and rules saved before stay listed and deletable in Settings > Agents Ask Before), a message between threads
  (`MessageDetail.tsx`) or a sign-in (`SignInPage.tsx`: the code and Open). A project's ask to use a machine has
  its own page (`MachinePage.tsx`, design system 72): "Let Billing web use linux-02?", the machine's facts, and Allow
  Once, Always Allow and Don't Allow, a column pinned to the bottom on a phone and a row on a wide window, where 1, 2
  and 3 answer; Allow Once and Don't Allow leave with the toast's Undo, Always Allow goes at once through `stepped`,
  and several machines step one at a time. A pairing's page shows the computer's
  fingerprint in the command's mono block ("Fingerprint K7QF 2MXD 9RTA", "Approve only if the computer you set up
  prints the same"), and its Approve sends at once through `stepped` (the broker asks for the passkey), with no
  undo hold: a cancelled passkey leaves the card with the broker's words. A question or a step is deleted (design
  system 64) by dragging its row left on a touch screen, with the trash that shows over its age under a pointer
  (`SwipeDelete` in `@app/ui`), or with the trash in its page's bar; the row leaves at once, the toast says "Deleted"
  with Undo for every delete still waiting, and `deletes.ts` sends `question.answer` with `dismiss`, or denies the
  step, five seconds later. The Mac sidebar and the phone's tab bar take one count (`useInboxCount` in `count.ts`: a
  step and its confirmation once), and leave an item out as soon as it is deleted.
- **Projects That Can Use It** (`features/machines/MachineProjects.tsx`): a computer's page lists every project
  with the same `AccessCell`; a change is saved at once and says so in a toast. A node's page reads "All projects".
- **A worker's page** (`features/machines/MachineAbout.tsx`) adds what the worker says of itself and what you say of
  it: Hardware (processor and cores, graphics, and meters for processor load, memory and disk while it is online),
  System (operating system, architecture, daemon version, the fingerprint it paired with, last seen), Name (one
  line, saved with Save or Return, never empty), Description (free text, saved with Save) and
  Labels (`key=value`, added with Return and removed with the ×). The page asks the broker again every 15 seconds
  for the load. Add Worker has a line for the description; it is set on the worker once you approve it
  ([infrastructure/workers.md](infrastructure/workers.md#what-it-reports)).
- **A worker's settings** (`features/machines/settings/WorkerSettings.tsx`): the Settings group on a worker's page, in
  place of its daemon's flags ([infrastructure/workers.md](infrastructure/workers.md#settings)). Editor is a menu of
  Off and the editors the worker found; on asks for your passkey, and for VS Code says that you accept Microsoft's
  license. Agent Desktops is a switch, or "Not installed". Remote Desktop (`RemoteRow.tsx`) is a switch, on with your passkey, and
  is not there for a worker without the capture helper. Close Idle Sessions is after 5, 10 or 30 minutes or 1 hour.
  Under it, **Checkouts** (`Checkouts.tsx`) lists the folders threads work in, each with the repository the worker found
  there or its reason for refusing it, and Remove; Add Checkout takes a path and your passkey. A row shows what the worker says holds: dots
  while a change is on its way, "When it is back online" for a worker that is away, "Set on this computer" where a flag
  holds it, the worker's words when it failed. Editor says "Not installed" or "Not set up on the server" and opens what
  to run there, and "Not available on Windows". A worker that takes no settings adds "Locked on this computer", and a
  daemon too old for them shows "After its next update".
- **Signed in** (`features/machines/MachineSignIns.tsx`): a worker's page lists each agent it has and whether it
  is signed in there (subscription with its account, API key, not signed in, or not known until it runs). Usage
  lists, for each agent, the workers it is signed in on. Nothing of a sign-in is shown, because the broker has none.
- **Where an agent is signed in** (`features/settings/agents/SignedInOn.tsx`): Add an Agent and an agent's page show
  a read-only line (`agent-signed-in`) from the workers' sign-in rows: "Signed in on linux-02, linux-03", "May be
  signed in on linux-02" (only `unknown` rows), or "Not signed in on any worker yet: sign in on the worker itself".
  An agent limited to some computers counts only those. Nothing in the app signs an agent in or out
  ([infrastructure/harnesses.md](infrastructure/harnesses.md#sign-ins-and-limits)).
- **Onboarding's connect step** (`features/onboarding/ConnectScreen.tsx`) is "Agents sign in on your workers": "After
  you add a worker, sign each agent in on that computer: run its own sign-in there, for example `claude` or `codex
  login`. You can also set the agent's key in the environment the worker's daemon runs in." and "The worker's page
  then shows the agent under Signed in. A sign-in stays on its worker.", then the GitHub row and one Continue.
  The row reads `repository.list` and stores nothing: with the broker's App reaching repositories, "GitHub App" and
  "Connected · 12 repositories"; with an App that reaches none, "The GitHub App reaches no repository." and, for the
  broker's owner, Install on GitHub; without an App, "This broker has no GitHub App.", Create GitHub App for the
  owner and the command whoever runs the broker runs (`mise run configure --github-app`, with Copy), as New Project
  says it. There is no Connect, no token and no GitHub sign-in here.
- **Connections** (Machines > Connections, `/machines/connections/<name>`, `features/connections/`,
  `components/connections/`; connectors P8): the list holds connections only, never the GitHub token. A row is the
  name, the first line of What it is for, and where it is allowed ("Allowed in 2 threads · 1 schedule", or "Not
  allowed anywhere yet"); the search matches the name and what it is for. With none: "No connections yet", "A
  connection is an outside system your agents use: what it is for, and its values." and Add Connection. A
  connection's page (`ConnectionDetail.tsx`) has Edit Connection in its head, then What it is for, Values, Where it is
  used (its hosts, when it has any), **Allowed in** (`AllowedIn.tsx`: each thread as its title with "\<project\> ·
  thread · allowed 2h ago", Running while a run holds it, and Revoke; then each schedule, which opens it; with none,
  how a connection comes to be allowed), Computers ("May be used on"), then Revoke Everywhere (when a thread has it)
  and Delete Connection. Revoke, Revoke Everywhere and Delete each ask once in place (`Confirm.tsx`, the words in
  `words.ts`), with toasts "Connection revoked" and "Connection deleted". There are no leases or lease bars.
  Settings > Accounts' GitHub row shows "\<login\> · Repository access" while the broker has the GitHub token, with
  Remove Access (`features/settings/Accounts.tsx`). Add a Connection offers no type (one kind,
  contract v1.77): its first step has Name,
  "What it is for" (`conn-description`) and rows of variable and value (`conn-key`, `conn-secret`, Add a Value) with
  "A variable is capitals, digits and _, like STRIPE_API_KEY.", then "Where it is used (optional)" (`conn-hosts`, hosts split
  on spaces and commas: "The hosts agents call with it. Once it is allowed in a thread, runs reach them without
  asking."); Continue needs no hosts (contract v1.79). The second step is the computers it may be used on (no
  agents and no lease length), and Save Connection ends with the toast "Connection saved".
  Its page's `ConnectionAbout.tsx` shows "What it is
  for", "Values" (each variable with ••••hint), "Where it is used" with the hosts when it has any
  (`conn-where`), and Edit Connection opens a sheet with the same fields, where an empty value says "Kept (••••1111)" and
  keeps it, and rows can be removed or added. The Apple apps show the hosts, when there are any, in "Where It
  Is Used"
  ([infrastructure/secrets.md](infrastructure/secrets.md#secrets-the-vault-and-leases)).
- **Inbox sign-ins.** A device sign-in on a worker is a Setup row with its code and page ("Sign in to ChatGPT on
  linux-02", or "… for the coordinator"); there is no field to paste a code into.
- **The editor** (`features/editor/EditorPage.tsx`, `/p/<id>/editor` and `/t/<id>/editor`): VS Code on a worker, on
  the agents' own git trees, full width with the sidebar narrowed to its icons. Open in Editor on the Overview's
  Files (when a worker offers an editor and is on) opens every unfinished tree of the project on one computer; Open
  VS Code in a thread's ··· menu opens that thread's tree (`editor.trees_get`, then `editor.open` with `threads`). The
  top bar has Back, the project and "VS Code on \<worker\>", a Computer menu when several computers hold trees, Open
  in New Tab (the session's own address) and the Trees and Thread toggles. Under it a line says whether the focused
  tree's agent is working ("Claude Code is working in … : it is read-only until the turn ends") or idle. The Trees
  panel (`TreesPanel.tsx`) lists this computer's trees with their branch and turn, the others greyed under On Other
  Computers (one tap moves the editor there), and Show Finished; the Thread panel shows the focused tree's
  conversation, which the shell hands in, as the pane beside the chat shows a thread: its iPhone layout, Details
  behind the thread's menu. The trees opened stay as they were until you switch computer or show the
  finished ones, so a new thread never restarts the editor. On a phone the page is the editor alone, with its top bar
  and no panels. A daemon too old to open trees opens its folder, and a line says to update it. When the project's own computer runs a daemon from before `editor.trees`, the broker answers it with `unavailable` (reason `old_daemon`) and the page shows that line in place of the trees: from a thread it still opens that thread's folder on its latest run's computer, and from Files it offers Open the Project Folder. A worker's page
  still has Open VS Code on its work folder (`/machines/<id>/editor`). The editor is a frame from the broker's editor
  origin ([infrastructure/security.md](infrastructure/security.md#the-editor)); opening it asks for your passkey when
  the broker wants one (`stepped`), and opening it again gives the one you have.
- **The step count** (`components/thread/PlanLine.tsx`): a working thread with a plan leads its row, its card and its
  link's peek with the count in mono and the step ("2/5 · Run the tests"; the peek says "Working · step 2 of 5").
- **Screens** (`features/desktops/`, the iPhone's pages at every width): a computer's page shows Screen under its
  picture (`DesktopGrid.tsx`): a tile per desktop (`DesktopTile` in `@app/ui`) with a live thumbnail and who drives it
  ("Claude Code driving", "You’re in control", "Nobody · ready", Off, Booting), the real screen first; then Real
  screen (`RealScreenGroup.tsx`), Show Real Screen and Let Agents Use It, where the computer can show its own screen.
  Turning either on asks "Turn on the real screen of desk?" (or "Let agents use the real screen of desk?") with
  Continue with Passkey, which steps up with your passkey when the broker asks for it (`stepped` in `@app/client`);
  turning one off needs nothing. A tile opens the desktop's page (`/machines/<id>/desktops/<desktop>`,
  `DesktopPage.tsx`): who drives it and the computer, the picture at its own shape, the agent's latest steps, and Open
  Thread pinned at the bottom; on the real screen also Control (Open while it is off, Turn On while it is locked). An
  agent's own desktop has no Control: it is only watched. Control on the real screen while an agent drives it asks
  "Take control from Claude Code?" first. Control (`ControlPage.tsx`, at `…/control`, the real screen only) is
  described in [Live screens](#live-screens).
- **Files** (the Overview's Files tab, `features/files`, copying the iPhone's Files): Recent (the four newest), the
  folders (Outputs and Uploads first, yours A to Z, Memory last and read only), the root's files and Recently Deleted,
  each live from `files:<project>`. A folder opens in place with Up and its path; it lists folders, then files newest
  first, each conflict copy under its original. A row (`components/files/FileRow.tsx`, `FileIcon` in `@app/ui`) has
  the thumbnail or the kind's glyph and "who · when · size". A file opens over the window (`FileViewer.tsx`):
  Markdown, text and code in wrapped mono (a search hit opens at its line), a PDF in the browser's viewer, an image;
  More has Versions, Rename, Move, Download and Delete (with Undo; no Versions and no Undo in a project with a
  repository); a conflict copy offers Delete Copy and Use This
  One; Ask in Chat puts the file on the composer. Recently Deleted restores by swipe at phone width or the hold and
  right-click menu (Restore, Delete Now), with the days left. Search sits in the tab with the project as a token
  (backspace it to search every project): File names and Inside files. Add File (the Overview's plus on Files, at
  every width) uploads with the browser's picker. Open in Editor opens the editor page. The Outputs tab
  (`/p/<id>/outputs`, `features/library`) is the project's Library: what its threads reported, with All, PRs and Links
  (the files threads reported before results became pull requests list there) and a search field. A pull request several threads recorded is one tile (`PullTile.tsx`), merged by its link, with
  its state and `head → base` from the code host (`pr.get`) and "From N threads".
- **Attachments** (`components/upload/`): the composer's plus offers Upload File and Project Files, and files dropped
  on the chat upload too. Uploads start at once; the tray over the composer shows a ring on each and a red × that
  retries or removes (a file over 25 MB is refused with "Files are up to 25 MB"). Send with an upload still going
  shows the message as Sending until it is done, then sends `chat.send` with `attachments`; Send with a failed one is
  refused and keeps the words. Your files show above your bubble, the coordinator's as file cards.
- **Network** (Settings > Network, `features/settings/network/NetworkPage.tsx`, `Features/Settings/NetworkSettings.swift`;
  on the iPhone and iPad a row of its own in the Account sheet, on the Mac and the web under Agents Ask Before): the
  blocked hosts, each with Remove, and an "Add a Host" field that takes a host name, an address or a `*.` pattern;
  "Cloud metadata and link-local addresses are always blocked."; then the Only Listed Hosts switch, off by default.
  Every change saves at once with `settings.set`; the broker keeps an entry lowercased and without a port, and
  refuses one that is not a host (`bad_request`, reason `host`, "ftp://x is not a host"), which the field keeps with
  the line under it.
- **Usage** (Settings > Usage, `features/settings/Usage.tsx`): one meter per subscription or key from the `fleet`
  stream's usage (a subscription's window and reset, a key's spend today against the cap, how many run on it), then
  the two limits (threads at once, API key spend a day), then "Signed in on": each agent with the workers whose row
  says `yes` ("No worker says it is signed in" when none does).
- **Agents** (Machines > Agents, `features/settings/agents/`): the coordinator's hosts in order (drag or the arrow
  keys reorder, a row opens its sheet, Add Host), then a row per agent and Add Agent. Failover has no switches: it follows the host order and comes back after the reset.
  A coordinator host has Agent and Model only; a host the broker flags `noLogin` reads "No worker is signed in to
  \<agent\>". An agent's row opens its page at `/machines/agents/<id>`: model, where it is signed in, the computers it
  runs on, threads at once, its meters and the three "Without asking" switches (allow rules that matter when Settings > Approvals asks for more than the short list). It is the Agents tab of Machines,
  as on the Mac; there is no `/agents` address.
- The socket is `wss://<same origin>/v1/ws` with the session cookie, one connection, requests with ids, refcounted
  stream subscriptions, and reconnect with backoff from the core's cursors.
- Passkeys use the browser's WebAuthn against the broker's `/v1/auth/*` endpoints.
- **First run** (`features/onboarding`): a broker with no owner, opened from its setup link (`#setup=`, kept in
  `sessionStorage`), shows Welcome (`WelcomeScreen.tsx`): what the product is, Create a Passkey first, which claims
  the broker and then shows the 8 recovery codes once (`RecoveryCodes.tsx`), then Continue with Email and GitHub or
  Apple when the broker offers them. A broker with no mail (`providers.email` false) shows no email on Welcome or Sign
  In. A browser with no WebAuthn leads with email and says why, or, with no email, says to open the page in a browser
  that offers to keep the passkey on a phone with a QR code. `#recover=` (the link `mise run owner-link` prints) opens
  Add a New Passkey (`RecoverScreen.tsx`), which adds a passkey for the owner and signs in. Opened without the
  link, `NoOwnerScreen.tsx` says "This Broker Has No Owner Yet", shows `mise run setup-link` with Copy, and offers
  no sign-in. On a broker with an owner, Sign In offers Sign In with Passkey above the other ways. After sign-in, an
  owner with no passkey and no recovery codes meets Add a Passkey (`AddPasskeyStep.tsx`) before Connect: Add Passkey,
  or Not on This Device (the recovery codes, once). Each onboarding page shows "Step N of 5" over five bars (`Onb.tsx`,
  from the `OnbStep` context the shell sets: Add a Passkey 2, Connect 3, Pair 4, New Project 5). Skip on Pair, and
  on New Project, finishes onboarding with no project (`onboarded` set) into the app.
- **Getting started** (`features/getting-started`, guided-onboarding D4): after onboarding, the first run's five
  items are a card in a wide window's main column (360 wide: under New Project on the welcome page, `FirstRun`, and
  over Inbox while its list stands alone, never in the sidebar or beside an open item) and, under 700 wide, head the
  Projects page: Claim the broker
  (done once signed in), Add a passkey (`passkeys` in the auth state), Pair a computer (an approved computer in the
  fleet view), Add the GitHub App (done when `repository.list` says `app` and lists at least one repository, asked
  again when the socket comes back, as it does after the broker restarts to take the App) and Create a project
  (dimmed until a computer and a reachable repository are there). The head reads "Getting Started · N of 5". An
  undone item is a button to its one step: Settings > Accounts, Add a Machine (`/machines/new`), for the broker's
  owner Create GitHub App (`githubApp.begin`: a passkey, then GitHub's page) or, once the App is made, Install on
  GitHub (the link `GET /v1/github/app` gives), with the command `mise run configure --github-app` and Copy
  below for whoever runs the broker, New Project. The list goes when the owner dismisses it, or on the visit after the one that saw every item ticked;
  both are kept in this browser (`localStorage` `gettingStarted`), not with the owner's settings
  ([gaps.md](../engineering/gaps.md)).
- The build is served by a web server of its own (nginx in the stack's `web` container, `deploy/web/nginx.conf`),
  and the broker passes it every `GET` outside `/v1` (`-web-url`, `broker/internal/gateway/web`), so the app, the
  socket and sign-in stay on one origin. The session cookie is not passed on and the web server can set none; the
  security headers are the broker's. While the web server is away (a new build restarts it), a page load gets a
  page that loads again every 5 seconds (503) and a file request gets 502; the broker and its sockets are untouched.
- The web server's rules: text files (HTML, JS, CSS, wasm, JSON, SVG) go out gzipped to any client that accepts
  it, compressed once when the image is built; pictures and video go as they are. Everything under `/assets/`
  (Vite names those files by content hash) is sent with `Cache-Control: public, max-age=31536000, immutable`, so a
  second visit downloads none of it, and a name that is gone is a 404; `index.html` and every app path that falls
  back to it is `no-cache`, so a new build shows on the next load. The broker serves no files itself.
- Questions ([agents/approvals.md](agents/approvals.md#questions)): `feed/QuestionPanel.tsx` draws one panel for the chat, the thread and the
  Inbox (the core's `Item::Question` and `InboxView.questions`): the prompt, options with their detail and
  "Recommended", multiple choice with Done, "Answer in your own words", one item at a time with "2 of 3". Answered,
  the card folds to one line a question (`QuestionFold.tsx`, design system 71; the words are `answers.ts`): the
  question in small and the answer under it, with Undo for 5 s before `question.answer` is sent and then a chevron
  that shows the options again, read only. A project's ask to use a machine is the same panel with the machine on
  top (`MachineHead.tsx`) and three fixed answers; Always Allow is sent at once through `stepped`. A confirmation (`from: policy`) also keeps its
  Inbox approval row; the core drops the approval's chat and thread pointers, since the panel stands for them.
- Inline thread tags: the coordinator's `[title](thread:<id>)` links become white pills with the thread's icon in
  the color of its live state that open the thread; a post from a thread is a bubble under the thread's label.
- Git ([infrastructure/git.md](infrastructure/git.md#pull-requests-and-changes)): `components/git/` has the chips (`PullChip`, `ChangesChip`,
  `CommitChip`, `QuoteChip`), `features/git/` the page. A chip opens `ChangePage` in the pane beside the chat (checks,
  files, the stacked diff, Merge); Expand opens `DiffWindow` over the app with the files beside the diff and Unified or
  Split. Dragging down the line numbers selects lines, and Ask the Thread puts them on the thread's composer.

## The desktop app

The Windows and Linux app (`apps/pwa/desktop/src-tauri`, Tauri 2) copies the Apple apps' Server page and Account's Use
Another Broker:

- The shell bundles one page of its own, Server (`server/index.html`, its `frontendDist`): a field (`https://`), the
  error line and Continue. Continue calls the command `use_broker`, which takes the address's origin (`https://` when
  none is typed), asks `GET /v1/health` there and, when it answers, keeps it in `broker.json` in the app's config
  folder and loads it in the window (`src/broker.rs`).
- The window then runs the web build that broker serves, on the broker's own origin, so the wasm core, the socket, the
  session cookie, passkeys and file routes work as in a browser, and the app always matches its broker. The broker's
  pages get no command: only the local page calls `start` and `use_broker`.
- On start the Server page asks `start`: a stored broker that answers opens at once; none, or one that does not
  answer, leaves Server with the address filled in and the reason. The window's Broker menu has Use Another Broker,
  which forgets `broker.json` and shows Server.
- The web build is no longer bundled. The Server page runs under the shell's content security policy
  (`tauri.conf.json`: scripts only from the shell, no `eval`, no plugins or frames of its own); the broker's pages
  run under the headers their server sends.

## Apple apps

Structure, look and navigation are in `apps/apple/README.md`. The iPhone and iPad apps reach people through
TestFlight, uploaded by each release that changes them. The Mac app is a DMG on each GitHub release: download it, open it and drag the
app to Applications; it is signed with the team's Developer ID and notarized, so Gatekeeper opens it with no warning
(`apps/apple/mac-release.sh`, the `apple` job of `release.yml`; not yet run: no Developer ID certificate in the
repository secrets). A build for one Mac from a checkout is `apps/apple/mac-install.sh`. How they talk to the broker:

- **Transport:** `Shared/Sources/ClientKit/Client.swift` (with `Client*.swift` beside it for sign-ins, view models
  and live screens) owns one `URLSessionWebSocketTask` to `/v1/ws`. Frames are
  encoded and decoded with SwiftProtobuf types generated from `proto/` (`Shared/Sources/Wire/gen`,
  `mise run //apps/apple:gen`); every stream event is passed to the Rust core as JSON, and screens read the core's
  views. On returning to the foreground the app reconnects and resubscribes from the cursors.
- **Cache first:** the core can write its folded streams out (`snapshot`) and read them back (`restore`), so the app
  opens on the last screens from disk before the socket is up. Chat sends wait in an outbox while offline, and each
  try carries the message's own id so the chat posts it once. See "Screen states" in `apps/apple/README.md`.
- **Sign-in:** the same endpoints as the web. Provider sign-in runs in `ASWebAuthenticationSession`, and the callback
  hands the app a one-time redeem code on its URL scheme. Passkeys run natively for the hosts listed at build time
  (`brokerHosts` in `Project.swift`, associated domains `webcredentials:` and `applinks:`); for any other broker the
  passkey step runs on the broker's passkey page in a browser sheet. The same happens when the system refuses the
  passkey because the host's association isn't verified yet (a tailnet name Apple's CDN can't fetch). The page
  normally carries the app's session in with a one-time ticket; "Sign In with Passkey" from a signed-out app has no
  session, so it opens the page without one, and the page hands the new session back as a one-time redeem code
  (`/v1/auth/native/handback`).
- **First run:** the same screens as the web (`App/Welcome.swift`, `Features/Onboarding/AddPasskeyScreen.swift`):
  Welcome with the setup link leads with Create a Passkey (a native registration with the token, then the recovery
  codes), Continue with Email below (Other Ways to Sign In on a broker with no mail, nothing when there is no other
  way); Sign In hides email on a broker with no mail; without the link, "This Broker Has No Owner Yet" and the command; Add a Passkey
  with Not on This Device before Connect; "Step N of 5" over each onboarding page (`OnboardingStep.swift`). The
  passkey claim runs natively only, so on a broker whose host has no verified association it fails and the owner
  claims with email instead. The owner link (`#recover=`) is web only. The Mac runs the same onboarding on a new
  workspace (`Root.swift`, before `DeskRoot`); its pages whose buttons are pinned get Back and Skip as pills over them
  (`MacStepNav`). Skip on Pair or New Project finishes onboarding into the app, as on the web. Getting started
  (`Features/GettingStarted/GettingStarted.swift`) heads the Inbox on the iPhone, the iPad and the Mac, and on a
  desk also stands under New Project on the welcome page (`DeskFirstRun`); on the Mac it is a 360 card, and it
  leaves the Inbox's 340 list column once an item is open beside it. It has the web's
  five items and actions (Add a passkey opens the account, Settings on the Mac; Pair a computer opens Add a Machine);
  dismissal is kept on the device (`gettingStarted`).
- **Confirming (step-up):** Face ID with this device's key first (`Services/DeviceKey.swift`): a Secure Enclave key
  per broker host, enrolled for the session right after sign-in, signing the broker's challenge. No browser sheet and
  no associated domain, so it works on a tailnet broker and on a phone that holds no passkey. A passkey is the
  fallback (a Mac build without a provisioning profile cannot keep the key). The simulator's key is a plain key in the
  app's defaults with no prompt (the tests build unsigned, so there is no keychain). See [infrastructure/identity.md](infrastructure/identity.md#owner-sign-in).
- **Push:** the app registers its APNs token per signed-in session (`device.register`); sign-out removes it. A push
  carries the project name, an action word and the thread title. Approve and Deny on the notification appear for
  every approval but a capability node's call, which opens the app.
- **Agenda:** the Schedules tab asks `schedule.list` with no project, so every schedule comes back with its last 14
  runs (`recent`) and its next runs within 48 hours (`upcoming_ms`).
- **Moving between screens (iPhone):** four tabs in the system tab bar, drawn as icons alone (Dat, 2026-12-21: "remove
  all the text in the bottom bar"); each `Tab` keeps its name as its accessibility label, which VoiceOver reads and the
  UI tests tap. One `NavigationStack` each. An iPhone always
  gets this layout, also a large one on its side, where the width reads as regular (`SignedIn.compact`). The tab bar hides
  while a page that owns the screen (chat, Overview, thread, New thread, control, approval) is anywhere in
  the tab's stack, so a page pushed over one keeps it hidden. Every screen in the stack reads that one state
  (`Nav.barHidden`, `App/Chrome.swift`), so a pop brings the bar back as it starts. A project's chat opens as a plain push, as in Messages (no zoom, so
  pulling a short chat down never closes it); only a thread card zooms into its page. The
  thread pages draw their own back button and keep the edge swipe back; the control page has a back button (it hands
  the desktop back) but no edge swipe, since a drag there belongs to the screen you drive (`EdgeSwipe`). Every tab is built once behind a cover in the launch screen's
  color when the tabs first appear, so a tab's first visit draws at once (`App/Warm.swift`). The cover lifts when the
  tab bar is still, and a page's entrance waits for its first real visit (`OnVisit`). `TransitionTests` walks these
  moves with the DEBUG chrome probe (`Services/ChromeProbe.swift`, which notes per frame whether the tab bar and a
  navigation bar are on screen) and fails on a bar that ends wrong, blinks, takes longer than the push or pop to
  settle, shows during a swipe that is let go, or moves after launch.
- **Projects as chats (design system v1.8):** the Projects tab (its tab bar glyph is two chat bubbles, `bubble.left.and.bubble.right`; the web's `chats` icon) is a `List` of `ProjectRowView`s (`Features/Projects/ProjectRows.swift`):
  the Mochi avatar (asset catalog `Avatars/mochi-<look>`, on the tone's gray circle), the name and time, two lines of
  `last_message`, the count badge (white for open questions, gray for unread) and the working dot (only while a thread runs, not while it waits on you). The app keeps the
  `projects` stream subscribed while signed in and reloads the list when a row changes; rows hold their order while
  the list is touched. Trailing swipe and touch-and-hold give Pin, Mute and Archive (the hold is the benchmark for every other hold menu,
  design system Holding, swiping and scrolling) (`project.flags`); the held row's
  menu sits over a read-only preview of the chat (`ChatPreview`), which SwiftUI draws outside the screen, so the row
  hands it the client, the model and the navigation itself (`ProjectHoldTests` holds a row); opening a chat
  sends `project.read` with the chat's cursor. Project Settings has the Mascot picker; New Project has the Mochi row
  (the twelve in a grid on the Mac). Until a project has a message its second line is its repositories.
- **The chat (design system v1.8):** a status line under the avatar title capsule, in a glass capsule of its own
  ("● 1 working · ■ 1 needs you", or "Offline · …" with the wifi.slash glyph while the connection is down; with
  nothing to say it is gone and the chat has the row). The feed runs up under the capsules and the buttons with only
  the system's soft edge over it,
  the coordinator's answers at the one chat size (18 on iPhone, `Theme.chatSize`), each one bubble in the card color as
  wide as the column, in SF Pro Rounded semibold with no name and no face on iPhone and iPad (`CoordinatorVoice`,
  design system 73; the Mac keeps its gray bubble, `GrayBubble`, design system 67, until Dat has tried the new look on
  his phone). What a thread reported and what the coordinator sent threads are small lines under its next answer,
  "From \<thread\> ›" and "Sent to \<thread\> ›" (`ThreadLine`; placed by `ReportFold` and `SentTo` in the shared rules,
  design system 62), and a tap opens that thread on that message (`ThreadTarget`). `[title](thread:<id>)` links
  are drawn as thread tags (`Feed/Prose.swift`): in the coordinator's words on iPhone and iPad the whole name on a
  soft fill that wraps like the words, elsewhere a `TextRenderer` paints a white capsule with a hairline behind the
  tag's runs, the message icon in the text's color, a tag never breaking across lines and a name longer than the line
  cut at its end; a tap opens the thread. On the Mac a thread's own post is a gray bubble with the thread's
  label on top (`ThreadLabel`), and a thread the coordinator started without naming it shows as a row of its own
  (`ThreadPill`, design system 68: a small line on the iPhone and iPad, a pill on the Mac); a thread that asks shows only its "asks" label above the panel. The coordinator's tool calls are not shown in the chat. Files are
  chips. A message that couldn't go out reads "Not sent · Retry" under its bubble (the failed glyph and "Not sent" in red).
  Questions are `QuestionPanel`s (`Feed/Question/QuestionPanel.swift`): one tap answers, the footer holds "Answer in
  your own words" (it puts the composer in answer mode), and the card folds to one line a question
  (`FoldedQuestion.swift`, design system 71; the words are `QuestionFold` in `AppRules`) with Undo for 5 s
  (`HeldAnswers`) before `question.answer` is sent, then a chevron that shows the options again, read only. A
  project's ask to use a machine is the same panel with the machine on top (`QuestionMachine.swift`) and three fixed
  answers; Always Allow confirms with Face ID or the passkey before it folds. If the broker refuses the answer, the chosen
  row keeps its fill without the check, the other rows stay as they were, and the footer reads "Couldn't answer" after
  the red failed glyph, with Retry. A question off screen shows the white jump
  capsule above the composer. The Inbox (design system 65) is one mail-style native `List` on the iPhone, the
  iPad and the Mac, newest first (`Features/Inbox/InboxItems.swift`): a row is the project's Mochi avatar, the
  project and the age, the ask in up to two lines and where it comes from (`InboxRow.swift`); its badge counts each
  question once. A row pushes its page (`InboxItemScreen.swift`, route `inboxItem`): a step's page with Deny and
  Approve pinned to the bottom on the iPhone, a question's with its options as rows, a machine ask's
  (`MachineAskPage.swift`, design system 72: the facts, then Allow Once, Always Allow and Don't Allow, with 1, 2 and 3
  on the Mac, where it stands beside the list and its buttons are off while Undo is offered), or a sign-in's. A question or a
  step swipes left to a red Delete (a full swipe deletes; Delete is also in the Mac's right-click menu and in the
  item page's bar); the row leaves at once, the toast says "Deleted" with Undo, and the delete is sent five seconds
  later (`InboxDeletes.swift`, design system 64). Sign-ins have no Delete. Approve and Deny live only on a step's page; the chat
  answers a confirmation in its panel, and a step or a confirmation has no Always Allow on the iPhone (only a
  machine a project asks to use has one). The chat's
  top-right `checklist` button (a 44 glass circle like Back, with a white dot when a thread asks) pushes the project's
  **Overview** (`Features/Overview/`, design system 43), a full page with back, "Overview" and a glass plus
  that follows the tab (New thread, Add file, New schedule), and the tabs pinned under the nav row on a band of the
  page's color (`PageSegments`: the native segmented control on an opaque bg2 track, the chosen tab in
  `Theme.segmentOn` with its words in text and the others in text2, so nothing scrolling under them shows through). Threads leads with the project's artifacts when it has any ("Artifacts · N", a row of live previews and See
  all, [artifacts.md](artifacts.md#in-the-apps)), then lists Needs you (asking, waiting on a sign-in or failed), Working (queued and waiting for a computer
  too) and Done (finished threads, the latest
  five then "N more"), as rows on the page with no wells: the thread's icon, the title and the time of the last
  activity, the latest line (the plan count in Geist Mono; for Needs you the question as asked, "Allow “Push the branch”?" for a confirmation, the command staying in the panel), and for a working computer thread its live picture, then a chip for each artifact the thread published and the files it made (the chips that fit
  the width, then "+N"), joined to the icon by a curve. Files is a two-column grid of cards (the only place the Overview shows the project's files as cards; on a card the time never truncates, the thread name gives way), then All files for the folders; Schedules lists
  the project's schedules in the same row shape. New thread pushes an empty thread page ("New thread", the
  keyboard up) whose first message starts the thread in the project (`thread.spawn` with
  `project`); the thread's own page then takes its place, and back with nothing typed leaves nothing. The project's Settings open from
  the chat's title capsule as their own sheet with an xmark (`ProjectSettingsSheet`). On tab pages the connection capsule sits 12 pt above the tab bar; nothing floats over the top of a page.
  Account has Notifications, whose page holds quiet hours and whose subtitle shows them.
- **Machines, Agents and Account (iPhone, Dat 2026-12-21, approved from the canvas "Machines, Agents and Account
  redesign"; Machines redone 2026-12-22, "Chat and Machines, redone"):** the Machines tab has no title. Its bar
  (`Features/Machines/MachinesBar.swift`) holds Machines and Agents on one glass capsule (`MachinesSwitch`,
  `open-machines` and `open-agents`), the plus and your Mochi, which opens Account. The plus is a menu: Add Machine and
  Connections (the all-connections page, `open-credentials`); the coordinator's session ring is on Agents only. Machines
  (`MachinesScreen`, `Features/Machines/Phone/`) is every machine as one tile and nothing else: no load, logos, threads,
  Connections card or Add tile. A tile is a 16:10 picture (radius 18), the name (17 semibold) and one word, Working,
  Ready or Offline (15 medium), two across 13 apart and 20 between rows, in the order of the names so a state change never
  moves one; a single machine fills the width, its picture 26 round, its name 20 (`MachineTileGrid`, `PhoneMachineTile`).
  Working counts only threads in a turn (`ThreadVm.inTurn`; `PhoneMachines.working`, not the Mac's `workByMachine`,
  which also counts stopped ones). The picture is the whole desktop as last seen (`MachinePicture`): the newer of your
  own screen's picture and the cover of the desktop an agent used last on that machine (`GET /v1/threads/{id}/cover`,
  `Covers`); a small dark capsule at its lower left says Live while the picture is under a minute old and the machine is
  online, else how long ago ("2h ago"); offline it is gray and faded; with no picture yet, Mochi (working, idle or
  offline). A tap opens the machine page (`MachinePage`): the picture large (a tap opens the live screen), a line
  ("Working on 2 threads", "Ready" or "Offline"), its threads (the step each is on while it works, else the last three
  with their age), CPU, memory and free disk as three numbers in SF Rounded, its agents two across, and Finish Setup
  while there is something to finish. Its ••• menu holds the rest: Details (settings, sign-ins, hardware, projects, Unpair),
  Screens, Threads Here, Agents, Connections, Turn Off Screen Picture, Unpair. While pictures of the computer's own screen
  are off and it can take them, the page offers them in a card ("Show this Mac's screen?", "Only the newest picture is
  kept, and only on your iPhone.", Turn On, which asks for Face ID or the passkey as the real screen's switch does);
  when it cannot, the card says why in one line (no screen attached, Wayland, waiting for Screen Recording with where to
  allow it, away). The phone keeps only the newest picture of each computer in its own folder under Application Support
  (`ScreenPictureStore`: complete file protection, left out of backups, never in settings or logs) and deletes it when
  pictures go off, when the machine is unpaired and when you sign out. The iPad's desk and the Mac keep their own
  Machines (`DeskMachines`, tiles four across). Agents (`Features/Agents/AgentCards.swift`, also the page a
  machine's Agents row pushes; the desk keeps its grouped list) is the coordinator's card (its agent's logo and name
  big, the session ring with its reset time, then its model as a chip that opens the model list and its backup), a
  card for each agent signed in on a worker (usage of the session and the week, and the workers as chips, a dot on
  the ones running it), then the rest two across, each with Sign in. Agents' logos are plain template images in
  `Assets.xcassets/Agents`, drawn in the words' color. Account (`Features/Settings/AccountPage.swift`, the iPhone's
  and the iPad's sheet; the Mac keeps `PhoneSettings`) is your Mochi (any of the twelve looks, kept on this device,
  `AccountMochi.swift`; it is also the avatar on Projects and Machines), your name, "github · 3 machines · 8
  projects", Change Mochi and Accounts; then the Look card (`AccountLook.swift`: System, Light and Dark as three small
  phones drawn in that mode, the accents and Text size), a card of Notifications, Network, Backup, General and
  Advanced, each with a plain glyph, and Sign Out on its own card.
- **Agent sign-ins and models (iPhone, iPad, Mac, design system 35 to 38):** Machines › Agents lists a row per
  harness (on the iPhone a card, above) with where it is signed in, from the workers' sign-in rows (`Features/SignIn/Harnesses.swift`,
  `SignedInOn.swift`: the web's words, "Signed in on linux-02, linux-03"), then the Coordinator; the list is fixed,
  so there is no Add button. Agents and a harness's page are grouped lists like Machines (component 13). A harness's
  page has a "Signed in" group with that line and the plan's Used meter with its reset time, then Model. There is no
  Sign In, Sign Out or API key in the app: a sign-in is made on the worker itself. Add Agent and an agent's page show
  the same line (`agent-signed-in`). A coordinator host shows "No worker is signed in to \<agent\>" when the broker
  flags it `noLogin`. A machine's details page has the Settings and Checkouts groups of the web's worker page
  (`Features/Machines/Settings/`): a change that needs it asks for Face ID or the passkey at once, VS Code's license
  is a dialog, and Add Checkout an alert with the path. Then a "Signed in" group (`Features/Machines/MachineSignIns.swift`):
  each agent with "Subscription · account · plan", "API key", "Not signed in" or "Not known until it runs". After
  it, a Hardware group (`Features/Machines/MachineHardware.swift`, the web's): Processor with its cores, Graphics,
  then Processor Load, Memory and Disk as meters while the machine is online ("61% of 64 GB", "600 GB free of
  1 TB") and as plain values when it is not; none for a daemon too old to say. The load is asked again every 15
  seconds. The
  first-run connect step is "Agents sign in on your workers" with the web's words, the GitHub row
  (`Features/Onboarding/GitHubRow.swift`: the App's state from `repository.list`, as on the web; nothing stored) and Continue. A device sign-in on a worker is a Setup row in the Inbox with
  its code ("Sign in to ChatGPT", "… for the coordinator"), and a thread that waits on one shows "Open Sign In",
  which opens that Inbox item. The workers behind these lines follow the `fleet` stream while a page shows them
  (`Client.watchingWorkers`): each `computer.*` event reads `machine.list` again, at most once a second
  (`AppRules/Pace.swift`), so a sign-in made on a worker shows on the open page. Machines > Connections
  (`Features/Connections/`) lists connections only, each row with the first line of What It Is For and where it is
  allowed, as the web does (`AppRules/ConnectionWords.swift` holds the words); a connection's page
  (`ConnectionPage.swift`) shows What It Is For, its variables with their hints, Where It Is Used, Allowed In
  (`AllowedIn.swift`: threads with Revoke and Running, schedules that open), Computers, then Edit Connection, Revoke
  Everywhere and Delete Connection, each asking once; Settings > Accounts shows the GitHub token as Repository
  Access with Remove Access (`Features/Settings/GitHubAccess.swift`). Add Connection
  (`Features/Connections/ConnectionSheets.swift`) takes a name, What It Is For, values as rows of variable and value
  (Add a Value) and Where It Is Used (Optional), the hosts. Edit Connection on its page
  changes the description, the rows and the hosts; a value field says "Keep ••••4242" and, left empty, keeps the
  stored value. Add and Save stay off until the broker would take the form (`AppRules/ConnectionForm.swift`, the
  web's `connectionReady`), and a refusal shows the broker's words. Connections have no API key type.
  Every
  model menu (a harness, an agent, a coordinator host, a thread's Details, the default for new threads) opens the
  model picker, filled from `models.list`: Default first, the CLI's names and descriptions, its Default tag, OpenCode
  grouped by provider, skeleton rows on the first load, updated in place on `models.updated`, and a retry after a
  failed probe. A thread whose model left the list shows the fallback with "\<model\> was retired".
- **Model capsule and Agent row (design system 59 and 60):** the composer carries the model capsule
  (`Features/SignIn/ModelCapsule.swift`, `ModelPick`; `components/form/ModelCapsule.tsx` on the web): the name of the
  model that will answer, in words only: at most 200 wide where it ends a one-row bar (180 on the web), and as wide
  as its words need where it has the second row to itself. On iPhone the bar is one row at rest, with no capsule,
  draft or not, and two rows while you write (the field has the cursor, or dictation is on; `Feed/Composer.swift`,
  `tall`): your words on top at the full width, and under them the plus, the capsule, then the mic and Send at the
  right. Both shapes are one layout (`Feed/Keyboard/ComposerLayout.swift`), so the buttons slide between them with
  the keyboard and the capsule fades in. A touch outside the bar closes the keyboard and folds it back to one row with the draft in it
  (`TouchClosesKeyboard`, design system 67). On an iPad's desk the bar stays one row and the capsule ends the
  field. On the Mac and the wide web the bar is always two rows, the capsule beside the mic
  ([The message box](design/design_system/03_layout_and_elements.md#the-message-box)); on the web under 700 wide a bar with a capsule follows the iPhone, one row at rest and two
  while you write (`.composer.writing`, `useWriting` in `@app/ui`, `model-capsule.css`). A tap opens the model
  picker with one more group on top, the Agent row (`AgentRow.swift`): a system menu of the agents with the workers each is
  signed in on; one signed in nowhere can still be chosen. Choosing an agent only changes the list under it; a tap on a
  model (or Default) saves the agent and the model together and closes the sheet. On the web the capsule opens a
  popover with the Agent menu and the same rows (`ModelList.tsx`). It means three things by place: in the project chat
  it is the coordinator's first choice (the agents that can coordinate: Claude Code, Codex, OpenCode), and a pick puts
  that agent's entry first in the coordinator's order with the others behind it as the fallbacks; in a thread it is
  the thread's own agent and model (`thread.set_model`, [infrastructure/harnesses.md](infrastructure/harnesses.md)), with the five agents; on the New
  thread page it starts as "Automatic" and what you pick rides with the first message (`thread.spawn`). A script, a
  computer-use thread and a resolved thread have no capsule.
- **The coordinator's computer (component 54, contract 20):** New Project has a Coordinator row
  (`Features/NewProject/CoordinatorRow.swift`, `features/onboarding/CoordinatorRow.tsx` on the web): the first
  computer that can host (`MachineVm.canHost`), a menu with two or more (an offline one can't be chosen), and with
  none, why ("No computer yet" or none that can run a coordinator) and Pair a Computer, with Create off. Project settings have a Coordinator row that opens the Coordinator
  page (`Features/Projects/CoordinatorPage.swift`; `/p/<project>/coordinator` on the web, from the cpu button in the
  chat's toolbar): the computer with Online or Offline under it, then Move To. While the coordinator's computer is
  off the chat's status line reads "linux-01 is offline" and your last message shows "Sends when linux-01 is back".
  Under it, Machines (`Features/Projects/ProjectMachines.swift`) lists every computer that runs threads with its
  access (`AccessCell`: Always, This thread, Ask), saved with the sheet; a computer's page has Projects That Can Use
  It (`Features/Machines/MachineProjects.swift`), saved at once. Always confirms with Face ID or the passkey.
  While the project is restored from its backup (`coordinator_state` `restoring`, `restoring_on`) both read
  "Restoring on mac-studio" and the message shows "Sends after the restore". While it is carried to the computer
  chosen for it (`coordinator_state` `moving`) both read "Moving to mac-studio", the chat with its counts beside it,
  and Move To is off. A project lost with its removed computer (`lost_with`) is read only: the chat's status line
  reads "Its computer was removed" and the composer gives way to "linux-02 was removed and kept no copy of
  Storefront. What is here is all that is left; nothing can run in it." with Archive Storefront
  (`features/chat/Lost.tsx`, `Features/Chat/LostSheet.swift`); the Coordinator page names linux-02 as Removed, with
  no Move To or Restore To.
  Add a Machine and the computer's page have a "Runs Threads" switch; off dims Agents and approves
  the computer in the `coordinator` role. Such a computer's tile shows the busts of the projects it hosts (at most
  four, then three and "+N"; the web shows the count) and "3 projects" under its name.
- **Backup (component 56, contract 20):** the recovery phrase and the keys it makes are in the shared core
  (`apps/shared/client-core/src/backup.rs`: twelve words, the public key, the restore key), reached as `phrase` from
  `@app/client` and as `phraseNew`, `backupPublicKey`, `backupRestoreKey` from `CoreFFI`; the shell supplies the
  random bytes. Settings has the Backup page (`features/settings/Backup.tsx`, `Features/Settings/BackupPage.swift`)
  with the phrase sheet shown once (`components/backup/PhraseSheet.tsx`, `Features/Settings/PhraseSheet.swift`).
  The Coordinator page has the Backup row and, when the project's computer is away and a backup exists, Restore To
  with the phrase (`components/backup/RestoreSheet.tsx`, `Features/Projects/RestoreSheet.swift`). No screen keeps
  the words. Tests: `apps/pwa/e2e/tests/machines/backup.spec.ts`, `e2e/apple/Tests/Projects/BackupTests.swift`.
- **New Project (component 54, contract 20):** `Features/NewProject/`, one form in a full-height sheet, on a page in
  first run and in a 576 sheet on the Mac. `ProjectDraft` holds what it collects: a Mochi no other project uses, the
  name, the coordinator's computer and the repositories. `MochiRow` is the iPhone's row (native scrolling that snaps,
  twelve looks nine times over, put back in the middle copy when it rests); `MochiGrid` is the Mac's. A repository row
  names its computers (`Repos.items`) and picking one fills an empty name. Create is pinned under the form with a line
  over it for a failure. Only the repositories scroll while they have at least 120 of height; when the keyboard or a
  large Text size leaves less, the whole form scrolls (`FormLaying`). On the iPhone the keyboard never holds the
  sheet: the name's Return key is Done and puts it away (and creates, once the project has all it needs), and so does
  a touch anywhere but the name (which still acts: a repository touched is chosen) and the start of a scroll. The chat of a project with no message is `Features/Chat/NewChat.swift`: the bust, the name,
  the repositories and the coordinator's computer, and the first messages (a panel on the iPhone, capsules on the
  Mac). The web's sheet is the Mac's board (`features/onboarding/NewProjectSheet.tsx`, `ProjectFace.tsx`): a round close,
  the name field, twelve Mochis six across and three fills, the Coordinator row and the repository, and one Create.
  It has no Machines row.
  Its repository comes first (`components/repository/RepositoryPicker.tsx`, from `repository.list`), a search over
  every repository the broker's GitHub App reaches (`search.ts`): by the words of owner/name in any order, by a GitHub
  address, and kept to one owner when there are several. With nothing typed, what your computers have checked out is
  first, with their names; a repository another project of the workspace has is last, dimmed, under that project's name
  (one a project of another workspace has is not marked, and Create is refused for it). On the desk the list is a panel
  under the field, moved through with the arrow keys and Return, and Escape clears the words, then closes it; on a phone
  it is a page. Once chosen it is one line with Change, and a line under it says when the coordinator moved to a computer
  that has it. "Make a new repository" at the list's foot, there when the App is on an organization, takes the words
  searched for, else follows the project's name, and can be renamed (`features/onboarding/useRepositoryChoice.ts`).
  The banner of a project from before opens the same search, with no new repository.
  Create stays off until one is chosen. With an App that reaches none the sentence stays and the broker's owner gets
  Install on GitHub. With no GitHub App the group says so, gives the owner Create GitHub App and shows the command
  (`mise run configure --github-app`, with Copy on the web), and Create stays off.
- **Add a Machine (component 52):** pairing a computer, from Machines › + and in first run. The sheet has the sign-in
  sheet's shape, 548 tall at both steps (taller by one button where the two buttons stack; 468 wide on the Mac): Mac, Linux or Windows and the command, with Copy
  Command and "Waiting for your computer" at the bottom, then the computer that asks to join. That step is one screen:
  the computer (with its fingerprint and "Approve only if the computer you set up prints the same" when the broker
  sends one) and one Agents row with a count ("All", "5 of 6", "None") that
  opens a page of switches (all on but Codex). Reject and Approve and Add belong to the sheet, the first-run page or
  the waiting machine's page, never to what scrolls, and stay on the Agents page; errors take the status line above
  them. First run has Skip as plain words in the nav row, and one row of buttons: Copy Command, then Reject and
  Approve and Add, then Continue under the approved computers alone. Approve and Add, and the Inbox's pairing card,
  confirm with Face ID or the passkey when the broker asks (`ApproveDraft.stepped`; the web's `stepped`); for an owner
  with a passkey the button reads Approve with Passkey (one with none passes step-up, so it keeps Approve and Add).
  Once approved, the card's System group keeps the fingerprint under the system until the computer Is Ready. The
  Inbox's card sends at once, with no undo hold, and an approved computer's Details list its fingerprint. The web and desktop client has the same steps in `StepSheet`.
- **The thread (iPhone, design system v2.1):** a thread is a pushed full page (component 51), zooming out of its
  Overview row, from a chat tag or the Inbox a plain push; opening it puts the chat's keyboard away. Its nav row is
  the back circle, the capsule (the thread's icon, title and the plan count "2/5" from `plan_now`/`plan_total`) and the ···
  menu (Pause; New Thread, Details, Follow on Lock Screen; Resolve and a red Stop). New Thread and Details
  open as sheets over the page (on the Mac, Details open over the thread in the pane); the inspector column is for
  Mac and iPad only. Tapping the capsule drops the
  plan's steps from under it (`ThreadHead`, `PlanSteps`: the capsule stays, one glass card of done, now and to-do
  rows, closed by the capsule, a tap outside or a drag up,
  [design system 04](design/design_system/04_components_and_assets.md#the-plan)); the thread under it does not move. Under the nav row: the
  status line, which is the current step (`plan_step`; "✓ Done · 10:48" once the thread is at rest, `ThreadVm.rested`:
  resolved, ready for review, or working with its turn ended and something done, whatever its plan says; "Waiting for
  a computer" before one is placed; the
  reason when it needs you; "Failed · machine · model"), then, only on a thread that drives a screen
  (`ScreenStrip.shows`: it has a screen, or it is a computer thread still working toward one), the 72 pt screen strip
  (`ScreenStrip`, component 50): the latest picture, the computer, what it does now with the pulse dot, and an open
  circle. Terminal work has no strip. The strip keeps its height from the first moment: "Waiting for a computer" on a plain block, "Starting the screen" on a
  shimmering block, "Waiting" or "Stopped at step 2 of 4" over a 35% picture, the last call when done. Tapping it
  opens the live frame (`LiveFrame`, component 18) over the conversation: a 48 pt top bar with the computer
  in a capsule, the screen or a shimmer, and a 48 pt bottom
  bar with what it does now, then picture in picture (while it works), full screen and close; a tap outside or a
  scroll closes it. Full screen (`FullPicture`, component 27) lays the app on its side on iPhone whatever the
  rotation lock says (`Rotation`), and the picture zooms with a pinch up to 5x, pans while zoomed and zooms in and
  back on a double tap (`ZoomPan`); closing it stands the app up again. Leaving the page with the frame open while the thread works turns it into picture in picture.
  The conversation is anchored at the bottom like the chat. A feed opens on its end: one of 24 rows or fewer is laid
  out whole (`FeedStack`, the rule is `FeedLaying` in the shared rules), because a lazy stack guesses the heights of
  the rows it has not drawn, and among a thread's few rows, a one-line run of calls beside an answer many screens
  long, that guess opened the page on an empty stretch. A longer feed is lazy, turns lazy past 48 rows if it grew
  while open. For its first second and a half any feed moves to its end again whenever its height, the room it has
  above the message box or its distance from its end changes, and looks three more times on its own (120, 350 and
  700 ms), until you touch it (`FeedScroll`): a thread already loaded is laid out before the message box has taken
  its room, and without this its last lines sat behind the box. A feed at rest that finds none of itself on screen
  moves to its end (`FeedLaying.adrift`), so a page can never stay empty until you scroll. Whether a feed is at its
  end (new activity keeps it there) and whether it is far enough away for the arrow back are read from those same
  numbers each time they change (`FeedLaying.near`, `FeedLaying.far`). The page shows its
  skeleton from the first frame and cross-fades into the thread (`Loading(eager:)`). Its first row is how the thread
  started (`ThreadStart`, design system 67): who started it and when, your own messages with their files, then the
  coordinator's brief: on the iPhone and iPad a bubble on the right with "Coordinator" under it (`ToldBubble`), on the
  Mac a gray bubble on the left. A long brief is folded to six lines with Show more (`BriefText`; the rule
  is `BriefFold` in the shared rules, and `BriefFolds` keeps which are open so a row that scrolls away comes back
  the size it was left). Each run of calls in it is one line (`CallsLine` in `Feed/Calls/`, design system 66; the
  words are `CallWords` and `StepRows` in the shared rules). On iPhone and iPad it reads "Ran 14 steps ›" (and " · 1
  failed"), the running step by its own name with the dots, and unfolds in place under itself into one card of rows
  (`StepsCard`, `StepRowView`): steps of one kind in a row are one row ("Read 5 files", "Edited 3 files +38 −12"), a
  tap on a row opens it in place, one at a time (a computer step's screen with why it was taken, an edit's files, a
  command's result in words, a read's file names), and "Full Output ›" pushes the step's page (`Route.call`,
  `CallScreen`, `CallPage`). On the Mac the line is the group's summary ("Ran 2 commands, edited 1 file", failures
  counted in red) and opens a popover beside it (`CallsPanel`, 420 wide on the list, 640 on a page of code, the arrow
  keys and Return to move): one row a call on a rail, with what it did, what it acted on and its result; a row opens
  the call's page, and one call alone opens straight to its page. A computer step's row there (from the core's steps
  list, `Client.steps`, contract 15) shows the screen as it was
  in the strip's place (`StepLookCard`: the picture, the step's label, why and time, and the Live capsule back), and a
  picture that is gone leaves its words. The conversation fades in under the nav row and out
  under a "Message thread" composer (the bar's height plus 56). A message sent mid-step reads "Sends after this step"
  where its mark line goes until the agent takes it. A note the coordinator sends a thread later is in the
  coordinator's voice where it arrived, on iPhone and iPad a bubble on the right in the fourth gray with a small
  "Coordinator" under it (`ToldBubble`; a gray bubble on the Mac), six lines of a long one and then Show more
  (`BriefText`, as the brief); the thread's own words are plain full-width text, and its own message to the
  coordinator is those plain words with "Sent to the coordinator" under them (`SentUpLine`, design system 62). On the
  Mac the coordinator's messages carry the project's Mochi and "Coordinator" where a run of them starts
  (`CoordinatorLabel`, design system 70, the run read by `Runs` in the shared rules); a finished thought folds into "Thought for 1s ›". The iPhone conversation has no
  "Done in" line: the status line and the strip already say it. While the agent thinks it ends on the presence bubble
  (design system 63): three dots in a soft capsule, never a spinner or the word "Thinking". A failed thread ends on the
  reason card, which starts with the reason (no "Failed" header: the capsule and status line say it), then Open Log and
  Run Again. A done or failed strip names the last tool call as written ("Write refunds.md").
- **Message actions (iPhone, design system v2.0, contract 19):** hold any message in the chat or a thread for the
  system's menu (`Feed/Actions/MessageMenu.swift`): the message lifts in place over the system's dim and a Liquid
  Glass menu opens with the five reactions in one row (a palette), then Reply, Copy, Forward, Edit (yours) and Delete.
  Your bubble lifts as itself; an agent's text lifts on a plate of the page's gray
  10 past its words. Swiping a message right replies to it (`Feed/Actions/SwipeReply.swift`). Holding a thread link lifts a peek of the
  thread with Open, Resolve or Reopen, and Stop (`Feed/Actions/ThreadLinkMenu.swift`). Reactions show as chips (on your bubble's lower edge, or in a row under an agent's
  text); Edited, Forwarded to/from and a quoted reply are lines around the message; a delete holds "Deleted · Undo"
  in place for five seconds before `message.delete` goes out, then the message leaves the feed. Edit uses the input bar's "Editing" chip; Reply puts a card in the input bar (`Feed/Actions/ReplyCard.swift`): a reply arrow, the message's first line and an ×, the same for your own messages, the coordinator's and a thread's (the quote
  in your bubble is one line, the thread's name in semibold then the excerpt, or just the excerpt for the coordinator); Forward
  opens a sheet of the project's threads. A post is always shown whole: nothing folds it and there is no More. A
  thread's posts that follow each other share one label, and a time mark separates groups ten minutes apart (it names the day when that is not today). The time mark is the text font
  with even digits, not mono.
- **Git (iPhone, design system v2.5, contract 21):** `Features/Git`. `Prose` finds `pr:` and `commit:` links and
  draws them as a mark and a number (`GitChips`, states folded by the core into `ChatView.pulls` and
  `ThreadView.pulls`); a thread's last message carries its changes chip (`GitRow`). A chip pushes `ChangePage`
  (`Nav.change`), a file pushes its `DiffPage`, with the previous and next file at the bottom. `ChangeModel` is one per
  change, kept while it is open and shared by the page, its diffs and the Mac's window; it reads again when the core's
  copy of the pull request changes. Holding lines in a diff (`DiffWell`) offers Ask the Thread, which returns to the
  thread with a `QuoteChip` on its composer.
- **Picture in picture:** floats a thread's screen over the app in a corner you drag it to, with what it does now and
  the plan count; a tap opens the thread page again.
- **Dictation:** the composer's mic runs on-device speech recognition (`Services/Dictation.swift`); the microphone is on
  only while you dictate.
- **Widgets and Live Activity:** the app writes a snapshot (counts and titles, never the cookie) to the App Group
  `group.<bundle prefix>.shared` (`Services/GlanceWriter.swift`, `Shared/Sources/Glance`). The Live Activity shows a
  thread's title, current step and progress.
- **Live screens:** JPEG frames over the socket, as on the web; stopped in the background. An agent's screen is only
  watched: no Take Over on a thread.
- **Desktops (iPhone):** the core folds `desktop.changed` on `fleet` into `FleetView.desktops` (each computer that runs
  desktops lists its real screen where it can show it; agents' desktops show while their run has one, and a computer
  with neither says so). A
  computer's page shows its busiest desktop live, then Screen, Threads here, Agents and Details (Screen again,
  leases, scripts, Remove; its picture also opens Screen). Screen is a two-column grid of thumbnails (`ScreenWatch { desktop, thumb }`) with who
  drives each. Opening one watches it at its own shape (`DesktopScreen`): the latest steps of the thread on it sit
  under the picture, Open Thread is pinned at the bottom, and on the real screen Open (or Turn On) and Control beside
  it (with a thread on the desktop Open Thread leads and Control is narrow beside it); an agent's own desktop has no
  Control. The Full Screen button in the nav row or a tap on the picture opens it full screen with zoom and pan;
  taking the real screen from an agent it is lent to asks first. See [Live screens](#live-screens) for the Control view.
- **Real screen (iPhone):** under the grid, a Real screen group has Show Real Screen and Let Agents Use It (the second
  is off and disabled until the first is on). Turning either on opens a sheet ("Turn on the real screen of X?",
  Continue with Face ID, Cancel); the app sends `machine.decide` and, when the broker answers with reason `passkey`,
  confirms with the passkey and sends again. The real screen's tile shows a lock until it is on, and its page offers
  Turn On instead of Open. Control of the real screen does the same passkey step first.
- **New Thread:** a thread's menu opens a sheet (goal, a title filled from the goal's first sentence, "Runs on" with
  Coordinator picks or a computer as `needs.prefer`); Start sends `thread.spawn` and opens the new thread.
- Targets need iOS 26 / macOS 26. Bundle ids come from `product.json` (`bundleIdPrefix`), the widgets add `.widgets`.

## Project files

In a project with a repository ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md)),
every text file under 5 MB with no secret is kept in git at `.zeus/files/<path>`, and binaries, big files and text
with a secret are assets in the project's bucket folder with a reference file in git. What a thread changes shows
here once the coordinator accepts its proposal (an asset a thread left in its staging folder too), a change made on
the branch outside the app once you keep it, and an object put in the bucket folder by hand within 2 minutes
([storage.md](infrastructure/storage.md#one-writer)). Git is such a
project's history: `file.versions`, `file.restore` and `conflict.resolve` are refused, and a delete removes the file
for good. A project with no repository keeps the folder as below, with kept versions, Recently Deleted and conflict
copies. The apps' screens follow the project: in one with a repository a file's More has no Versions, a delete shows
"Deleted" with no Undo, and there is no Recently Deleted.

Each project's files (the folder every run gets, [agents/agents.md](agents/agents.md#worker-sessions)) are open to the apps too.
Code: `project/files` (`app.go`, `http.go`).

| Request or route | What it does |
| --- | --- |
| `files.list` | One folder (`prefix`), or everything under it (`recursive`); folders come with `child_count`, `.trash` shows at the root. `order: "modified_desc"` with a `limit` is the Recent list. `memory/` and `README.md` are read-only |
| `files.search` | Names (every word) and lines (every word, at most 3 per file, with rune ranges to highlight). No `project` searches every project |
| `file.versions` | The current version and the kept ones (10 per file, for 30 days), each with who wrote it; refused in a project with a repository |
| `asset.list` | The objects in the project's bucket folder under `prefix`, with size, type and when each was written; a project with a repository on a broker with a bucket only |
| `file.move`, `file.delete`, `file.restore` | Rename or move a file or folder (versions move with it); delete moves to `.trash/` (kept 30 days); restore puts it back, as `name 2.ext` when the path is taken |
| `conflict.resolve` | For a conflict copy (`conflict_of` names the original): `keep: "copy"` makes it the file, `"original"` drops it; either way the copy goes to `.trash/` |
| `POST /v1/files/{project}/upload?name=` | Puts the body at `uploads/<date>/<name>` (your time zone; `name 2` when taken), returns `upload_id`, `path`, `size`, `mime` |
| `GET /v1/files/{project}/raw?path=[&v=]` | The bytes, with `Range` and `nosniff`; `v` reads a kept version |
| `GET /v1/files/{project}/thumb?path=` | A 132 px JPEG for PNG, GIF and JPEG images, cached as immutable per version |

Every change is a `file.changed` event on `files:<project>` (`created`, `updated`, `deleted`, `moved`, `restored`,
with `old_path`), id `file:<path>`, so the list folds like any stream. `chat.send` takes `attachments` (an
`upload_id` or a path already in the folder) and may then have no text: the message shows them as `files`, and the
coordinator's wake lists their paths. The coordinator attaches files to a message with `post_message` `files`. A thread's
`report_output` is a pull request or a link; `Output.file` is set only on outputs from before files were refused. The iPhone's Files (All files on the project's
Overview) follow the approved design (`zeus/ux/files/` in the project files): Recent, the folders
(Outputs, Uploads, yours, Memory read only) and Recently Deleted (swipe to restore), each list live from
`files:<project>` and cached for offline. A file opens full screen (Markdown, text and code, PDF, images; Versions,
Rename, Move, Delete with Undo, but no Versions and no Undo in a project with a repository; conflict copies offer
Delete Copy and Use This One); Ask in Chat puts it in the composer as a
path attachment. The search button opens the one search with the project as a token (backspace it to search every
project): "File names" and "Inside files" (tapping a line opens the file there). The composer's + offers recent
photos, Camera, Photos, Files and Project Files; uploads start at once (the tray shows a ring, a red × retries) and
the message waits as Sending until they are done. Chat messages show your files above your bubble and the
coordinator's as file cards. The web app copies all of it ([Web app](#web-app), Files and Attachments), with Upload
File and Project Files on its plus and drop on the chat; search with no project returns nothing from a project held
on its coordinator's computer ([gaps.md](../engineering/gaps.md#memory-and-project-files)).

## Artifacts

What worker threads publish ([artifacts.md](artifacts.md)), drawn from the core's records: `ChatView.artifacts`
(newest first), a message's `artifacts` cards, and the thread's `artifact` item where it published. The web app's
row, previews, cards and chips are in `components/artifacts` and the viewer and See all in `features/artifacts`
(`/p/:project/artifacts` and `/p/:project/artifacts/:name`, in the pane on a wide window); the Apple apps' are in
`Features/Artifacts` (`Route.artifacts`, `Route.artifact`), with `ArtifactWords` in `AppRules`.

- The Overview's Threads tab opens with "Artifacts · N" and its row of previews when there are any; the heading folds
  it (kept per device), See all opens the grid. A thread row carries a chip per artifact it made.
- A doc is drawn with the app's own Markdown at 17 points in a reading column, its pictures only from its own files;
  a page runs in a frame at a signed address the app asks for (`/open`) and shares between the row and the viewer
  for a minute.
- Which versions you opened is kept on the device (the browser's storage on the web, the app's defaults on Apple), so
  the dot is per device.
- On the desk (the Mac, the iPad and a wide web window) the viewer opens in the pane; Fill the Window lays it over
  the sidebar and the chat, and Escape or the button gives it back to the pane. On the Mac the window's toolbar is
  hidden while it fills, and the sandbox's sheet has Done.

## Finish setup

A computer's page in Machines (web, Mac and iPad; Machines > the computer on the iPhone, and its Details) shows
Finish Setup under the computer's name while its daemon reports something left to finish (`Machine.setup`, v1.72):
each item's title ("It won't come back after a reboot"), what to do, and the command with Copy where there is one.
Copy only puts the command on the clipboard; nothing runs from the app. "Checked when the computer starts and every
hour after." sits under the group, and the group goes once the list is empty. The web draws it in
`features/machines/MachineSetup.tsx` and asks for the list again when the fleet changes; the Apple apps in
`Features/Machines/MachineSetup.swift`, asking again when the computer comes back. What the items are:
[onboarding.md](infrastructure/onboarding.md#finish-setup).

## Live screens

1. The app sends `ScreenWatch { run, on: true }`.
2. The broker tells the daemon to send frames, and the app gets JPEG `ScreenFrame`s over the socket (about 3 per
   second, max width 1280; `thumb: true` gives 320 px once a second). Frames are never stored in the event log.
3. An agent's desktop is only watched: `ScreenControl` and `ScreenInput` on a `run:` desktop are refused
   (`forbidden`, reason `agent_desktop`), and no app offers Take Over on a thread. Driving a worker's whole screen
   is the [remote desktop](#the-remote-desktop-web).
4. **Control of the real screen:** `ScreenControl { take_over }` on `host:<machine>` makes you the driver (after the
   passkey step); an agent it is lent to waits until you hand back. Your input is `ScreenInput { click | double |
   move | drag | type | key | paste | scroll }` over the broker socket. A desktop is named by `desktop` (`run:<run>`
   for an agent's, `host:<machine>` for the real screen); `run` alone still works, and names the real screen while
   it is lent to that run.
5. **Control view (iPhone, `Features/Desktops/ControlScreen.swift`):** the back button in the nav row hands the
   desktop back and leaves. Upright, the picture takes touch (tap clicks, double tap double-clicks, a long press
   right-clicks, one finger drags, two fingers scroll) and the room under it is a trackpad: one finger moves the
   cursor drawn on the picture, tap clicks there (`ControlSurface`, `ControlPointer`). The glass bar has Full Screen,
   Keyboard and More (Paste from iPhone, Right Click) in one capsule (`ControlBar`): an item has no fill of its own
   and only one that is on (Keyboard with the keys up) is tinted. The bar, the rail and the key bar keep their size
   at every Text size, like the tab bar. With the keys up the trackpad is hidden and the picture keeps its width and
   place. Full Screen lays the app on its side whatever the rotation
   lock says, so the picture fills the display; there the back button sits top left and a rail on the right has Exit
   Full Screen, the input mode (Touch or Trackpad on the whole picture, remembered per computer), the keyboard and
   More; the home indicator is hidden there and while a watched screen is full screen. Turning the phone gives the
   same layout. The key bar (`KeyBar`) has esc, tab, ctrl, option, cmd (Super on
   Linux), arrows and Paste; a modifier tapped once holds for the next key, tapped twice stays on (a dot) until tapped
   again. Going to the background sends `ScreenControl { background: true }`: the broker hands back after 2 minutes
   unless the app takes it again, and the app then says "Handed back after 2 min away". A lost computer shows
   "Lost \<computer\>" with Try Again. While you drive an agent's desktop its thread reads "Waiting for you to hand
   back".
6. The app keeps one watch per desktop on the broker: full frames when any view wants them (thumbnail tiles are fed
   from those too), otherwise thumbnails (`Client.desktopFrames`, `Client.screenFrames`).
7. **Control view (web, `apps/pwa/app/src/features/desktops/ControlPage.tsx`):** opening it takes the real screen
   (`ScreenControl { desktop, take_over }`, after your passkey) and leaving hands it back; an agent's own desktop is
   never taken there. Wide, the toolbar has the computer's name, Pause when a thread had it lent and Hand Back, and the picture takes the pointer
   and keys (right-click is a right click). At phone width it is the iPhone's: "You’re in control" (with the held
   keys, or which agent waits), the picture with the cursor drawn on it, a trackpad under it, and the glass bar with
   Full Screen (the picture over the whole page with the bar on its side), Keyboard and More (Paste, Right Click).
   The key bar has esc, tab, ctrl, ⌥ and ⌘ (tap holds for one key, double tap locks), arrows and Paste; typing goes
   through a hidden field that keeps the phone's keyboard up. A hidden tab sends `ScreenControl { background: true }`;
   back in front it takes the desktop again, or says "Handed back after 2 min away" if the broker already did. A
   lost computer shows "Lost \<computer\>" with Try Again. The client (`packages/client/src/screens.ts`) keeps one
   watch per desktop with the strongest mode any view wants and steps down a second after the last full view
   leaves; every view is JPEG frames.

### The remote desktop (web)

A computer's own screen as video, with its sound, mouse and keyboard
([infrastructure/desktops.md](infrastructure/desktops.md#the-remote-desktop)). Only the web app has it so far.

- **On the computer's page** (`features/desktops/remote/RemoteGroup.tsx`): once Remote Desktop is on in the worker's
  settings, a group shows the newest still and its age, who has it ("Ready", "Open in 1 app", "You’re in control",
  "Offline") and Open. Until the first still it says what the computer waits for: on a Mac, the two permissions to allow.
- **The page** (`/machines/<id>/remote`, `RemotePage.tsx`): opens watching. The line under the name has the frames a
  second and the codec. Take Control asks for your passkey; Hand Back, or leaving, gives it back. While you control it
  the picture takes the pointer and every key the browser gives, Escape too; keys and buttons stay down for as long as
  you hold them, and all are let go when the picture loses the keyboard. Beside it: Paste (typed on the computer), the
  sound, and Full Screen, where the browser also hands over its own shortcuts if it can. Watching, Escape leaves.
- **On a phone** (`PhoneRemote.tsx`): the Control view's layout. The picture takes taps, the trackpad moves the cursor,
  the glass bar has Full Screen, Keyboard, the sound and More, and a modifier tapped on the key bar is down on the
  computer until the next key.
- **When it does not show:** the page says why, with Try Again: the computer is offline, Remote Desktop is off, no
  capture helper, no media process on the server, or no picture in 10 seconds (its media ports may be closed). A
  picture that stops for 5 seconds says so. A connection that ends opens again, watching: you take control anew.
- **Away:** a hidden tab lets go of what is held at once and hands back after 2 minutes.
- **Code:** `packages/client/src/remote` has the peer connection (`view.ts`) and the input (`controls.ts`, `keys.ts`:
  a key goes by its place on the keyboard, whatever the layout).

## Covers

A computer run sends a small still of its screen (640 wide) every 30 seconds, the first as soon as the screen is up,
whether or not anyone watches: a `ScreenFrame` with `cover: true`, which the broker keeps instead of relaying
(`project/threads/covers.go`). The newest still per thread is held in memory and in the project's sealed blob
store, so a restart keeps it. Apps fetch it with their session from `GET /v1/threads/{id}/cover` (JPEG,
`Last-Modified`, 304 when unchanged, 404 until the first still) and draw it on project covers, thread cards and
machine tiles (`Common/Covers.swift` refetches every 30 s while a running thread is on screen). A code thread has no
screen; its cover is its last terminal lines once it has three, and anything without a picture shows its generated art: one of six
monochrome compositions, picked and placed by FNV-1a of the project (or thread, or machine) id, so it never changes.

## Design system

The look and the rules every screen follows are in [design/](design/README.md): principles, colors and type, layout,
components, interaction and states, and the checklist. `design/tokens.json`, `design/components.json` and
`design/icons.json` generate the code side (`mise run gen`).
