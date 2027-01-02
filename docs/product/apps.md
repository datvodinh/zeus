# Apps

Every app shows the same state from the same code: the Rust **client core** folds stream events into state and builds
each screen's view model. The platform shell owns the socket, navigation, sheets and toolbars
([one client core](infrastructure/README.md#one-client-core-for-every-app)). This page says what the apps are made of,
page by page, and where the code is. What a screen shows for each event is in the
[interaction contract](interaction-contract.md); how it looks and behaves is in the
[design system](design/design_system/README.md).

People use them in two modes ([users.md](users.md#two-modes-plan-at-the-desk-run-from-the-phone)): the Mac app and the
web app on a desktop for focus (defining a project, reading designs and diffs, deciding), and the iPhone for execution
(following progress, answering and approving in the Inbox).

| App | Code | Status |
| --- | --- | --- |
| iPhone and iPad | `apps/apple` (SwiftUI, Tuist), target `App`, plus `Widgets` | On TestFlight at the versions the owner has uploaded |
| Mac | `apps/apple`, target `AppMac`: the same `App` sources for macOS 26, with what only a Mac has in `App/Sources/App/Mac` | A DMG on each GitHub release ([Apple apps](#apple-apps)). Compiled by every run of `apple.yml`, and seen in the pictures a hosted Mac takes (`docs/engineering/ci.md`, The Mac app's pictures) |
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

## Two layouts

Each page is built once for the web (`apps/pwa/app/src/features`) and once in Swift (`App/Sources/Features`), with the
same parts and the same words. Both draw it in one of two layouts, and the room picks it, not the device:

| Layout | Where |
| --- | --- |
| The desk: a strip of icons, beside it the list of a place that has one, the page, and a pane at its other side | The Mac, an iPad with room for it, the web and the desktop app from 700 px |
| The phone: one page at a time under a tab bar | The iPhone, also on its side; an iPad in a narrow split; the web under 700 px |

`AppLayout` decides it in Swift (`SignedIn` in `App/Root.swift`), `useDesk` on the web. `Kit` and `sizes.css` hold the
sizes of each ([Scale](design/design_system/01_foundations.md#scale)). An iPad that changes its width carries its
pages over with the page on top (`DeskPane` in `AppRules`).

## The Mac window

The desk is one window: a strip of icons at its edge, a list beside it, the page, and a pane, laid out in
[the design system](design/design_system/03_layout_and_elements.md#the-desk). The Mac is the reference, and the web draws
the same window in the browser. An iPad has the same parts at a finger's sizes.

| Part | Swift, `App/Sources/App/Desk` | Web, `apps/pwa/app/src/app/mac` |
| --- | --- | --- |
| The columns and their widths | `DeskRoot.swift`. How wide each may be and where it stands is `DeskColumns` and `DeskPlaces` (`AppRules`), what you dragged `DeskWidths.swift`. The app lays them out itself, the Mac's in `App/Mac/MacColumns.swift` and the iPad's in `PadColumns.swift`: macOS 27 ends an app whose split view has an inspector too, and iPadOS puts the bars of both into one. Each column draws its own bar (`DeskBar`), and on the Mac the buttons that belong to no page stand over them (`DeskTools`). Every edge you drag is a `ColumnEdge.swift` | `MacShell.tsx`, `side.ts`, `pane.ts`, and in `edges/` what follows an edge you drag: `PaneEdge.tsx`, `windowWidth.ts`, `goals.ts` |
| The strip of icons | `DeskStrip.swift` | `MacStrip.tsx` |
| The list beside it: the projects, what waits in the Inbox, the agents or the keys | `DeskSidebar.swift`, `DeskProjects.swift`, `Features/Inbox/InboxColumn.swift`, `Features/Agents/AgentsDesk.swift`, `Features/Connections/KeysDesk.swift` | `MacSidebar.tsx`, `features/inbox/InboxColumn.tsx`, `features/agents/AgentsColumn.tsx`, `features/connections/ConnectionsColumn.tsx` |
| The main column | `DeskMain.swift` | `routes.tsx`. How one page takes over from another is `Swap.tsx`, and where each was scrolled to `tops.ts` |
| The pane | `Pane/PaneColumn.swift`, and `Pane/FloatingPane.swift` where it floats | `routes.tsx`, `paneMove.ts` |
| Search, over the window with Command K | `DeskPalette.swift` | `Palette.tsx` |
| Keys | `App/Commands`, `DeskSidebarKeys.swift`, `Feed/Keyboard` | `keys.ts`, `lib/window/arrowKeys.ts` |

- **The main column is a place**: the open project's chat, the Inbox, the Agenda, Machines, an agent, a key,
  or the archived projects.
  An icon of the strip opens each, and Projects goes back to the project you were in.
- **The projects stand beside the strip only in Projects**, and only there can you hide them (the button over the list, on
  the web in its title's row, where a press on the empty strip brings them back; Control-Command-S on the Mac). The Inbox has what waits there, Agents the agents and Keys the keys. The Inbox and
  Keys have no list while nothing is in it. The Agenda and Machines have the whole window (`DeskSide` in Swift, `sideOf` in `side.ts`).
- **The pane is that place's second page.** Beside a chat it is the project's [Overview](#threads-files-and-schedules)
  and whatever opens from it or from the chat: a thread, a file, a change. Beside the Agenda it is a schedule or a
  run, beside Machines a machine, and there it floats over the window as a card instead of standing
  in it as a column. The Inbox, Agents and Keys have none, since what is open
  of them stands in the main column. A button at the end of the bar shows
  and hides it ("Show Threads" in a chat, else "Show Details").
- **Every place keeps its own pane**: whether it is open, and the pages in it. A thread, a file or a change opened
  from anywhere lands on its project's chat with that page in the pane.
- **A narrow window with a project's pane open** (under 1,040 px, on an iPad under 1,100 pt) has no room for the projects,
  the page and the pane: the projects are away while the pane is open and come back as it closes, both in one movement
  (`DeskSide`). The strip stays, and with it the Inbox's count. On an iPad the button, and on the web the strip, brings the projects
  over the page, and a press beside them or a choice in them puts them away again. On the Mac it closes the pane. The
  Agenda's table leaves out Repeats and then the day as its column gets narrower, so the names keep their room.
- **What is remembered**: the last project, whether the pane was open, whether the projects were, and every width. The
  Apple apps keep it on the device, the web in the browser (each place's pane only for the visit).
- With no project yet the main column is the first step: "Start your first project", New Project and
  [Getting started](#first-run) (`DeskFirstRun`, `FirstRun.tsx`).

What only the Mac has is in `App/Sources/App/Mac`:

- **The chats and threads you were in** (`Kept/`), and the lists of each project: the last nine of each stay in memory as
  you left them (`LastPages`), each in a view of its own that leaves the window with everything it drew. So going back to
  one builds nothing, and it is there in the next picture, a chat or a thread at its end, with what came meanwhile.
- **Windows of their own** (`MacScenes.swift`): a file, an artifact, a change and a live screen (`MacPage`); picture
  in picture (`MacPip`), a small window over every app that settles in the nearest corner of the display after a drag
  and opens the screen's window with a double click; About; and Settings, the system's window with a tab for each
  page.
- **The menu bar** (`MacMenuBar.swift`): Mochi's head, which opens a panel with the newest question and its answers,
  the threads at work, and Open. The head changes while something needs you, and the Dock's badge carries the Inbox's
  count. "Show in menu bar" in Settings > General hides it.
- **Menus** (`App/Commands`): everything the window does has a menu item, and the common ones a key
  ([the desk's keys](design/design_system/06_interaction_and_states.md#the-desks-keys)). Help > Keyboard Shortcuts
  lists them (`KeysSheet.swift`).
- **Dragging**: files dropped on a chat join its box, and the chat has an outline while they are over it; a folder or
  a file over 25 MB is left out with a toast. A file in a message or in Files drags out to Finder as the file.
- **Find** (Command F): a bar over the chat or the thread you last typed in finds the loaded messages that hold the
  words, from the newest up, with "3 of 12"; Command G and Shift Command G move (`FindBar`, `Find` in `AppRules`).

An iPad shows what the Mac opens in a window as a cover over the app (`FullCover`), Settings as a sheet with its tabs
in a row (`SettingsSheet`), and picture in picture over its own pages (`PipScreen`). With a keyboard it has the Mac's
keys. On the web those pages open in a browser tab of their own, Settings is a box over the window, and the keys are
the ones a browser leaves free.

## The phone

Four tabs, Projects, Inbox, Agenda and Machines, and a round Search button beside them
([Navigation](design/design_system/03_layout_and_elements.md#navigation)). The tab bar shows icons only; each tab
keeps its name for VoiceOver and the tests.

- **iPhone** (`App/Sources/App/Phone`): the system's tab bar and one `NavigationStack` a tab. Only the tab pages have
  the bar, and every page reads that from one place (`Nav.barHidden`): it glides away as a page comes and glides back
  as soon as the last one goes. Each tab is built once behind a cover when the app opens, so its first visit draws at once (`Warm.swift`).
  What a list opens grows out of its row (`Nav.open(_:from:)`, `.zooms(from:)`), and the app asks for 120 frames a second
  (`CADisableMinimumFrameDurationOnPhone`).
  `TransitionTests` walks these moves with a probe that notes in every frame which bars are on screen
  (`Services/ChromeProbe.swift`), and fails on a bar that blinks, ends wrong or comes late, counted in the time the
  app drew: a test Mac that stands still is not the app's fault. The probe also follows the
  chat: how long it stood away from its end as it opened (`ChatGestureTests`), its way with the keyboard
  (`KeyboardRideTests`), how it makes room for steps you open and for a question's card (`StepsTests`,
  `QuestionTests`), and whether the ones you left are gone from memory (`ThreadOpenTests`).
- **Web** (`app/PhoneTabs.tsx`, `app/phoneRoutes.tsx`): the same tabs and pages, drawn by the web. Pages move with
  view transitions (`lib/router.ts`), and a swipe from the edge goes back (`useEdgeBack`).

**Search** finds projects by name, threads by title or goal, messages in the chats the app holds, and files by name
and by what is in them (`files.search`, once you stop typing). On a phone it is a page that is blank until you type;
on the desk the panel lists your projects and the places first, finds places too, and ends with "New thread" for the
words you typed. A message opens its chat, and the Apple apps scroll to it and light it for a moment. The rules are
`components/search/hits.ts` and `Features/Search/SearchHits.swift`.

## Client core

`apps/shared/client-core` is sans-IO. A shell hands every `event` frame's `StreamEvent` (protojson text) to
`Core::ingest`, which folds it into per-stream state (by `seq`, merged by `id`, `fold.rs`) and returns which stream
changed (or nothing for a duplicate). Views (`view/`, one file per screen; `screens.rs` builds them) are plain structs
per screen: chat, thread, inbox, fleet. Questions are `QuestionVm` (an `Item::Question` in chat and thread feeds, open
ones in `InboxView.questions`; a project's ask to use machines carries them as `machines`); an approval that has a
question (`ApprovalVm.question`) is not a feed item. The chat view carries the coordinator's live output like a thread
carries an agent's: `working` and `working_since_ms` come from the wake's `session_state`, and its thoughts, tool
calls and streamed reply are ordinary items
([agents/coordinator.md](agents/coordinator.md#live-output-in-the-project-chat)). After a reconnect the shell
resubscribes with `Core::cursors()`, so the broker replays only what was missed.

It is exposed as:

- **UniFFI** for Swift (`apps/shared/ffi`, built into `apps/apple/Shared/CoreFFI.xcframework` by `cargo xtask apple`);
- **wasm-bindgen** for the browser (`apps/shared/wasm`, loaded by `@app/client`);
- the desktop app (`apps/pwa/desktop/src-tauri`) links none of it: its window runs the broker's web build, wasm and
  all.

Golden streams in `proto/testdata` exercise the fold.

## Project rows

The Projects list is a list of chats (contract 18). `project.list` answers whole rows, pinned first and then by the
latest message (`project.list {archived: true}` lists the archived ones), and the `projects` stream carries
`project.changed` with the whole row (`p:<id>`) whenever it changes, at most once a second per project
(`project/projects/rows.go`; any event on a project's chat stream schedules it). A project's rows are read and sent
one at a time, so the last one on the stream is the newest. A row is:

- `avatar`: how the project's Mochi looks, `<hat>.<color>` or `<hat>.<color>.<item>` with the keys of
  `design/avatars.json` ([mascot.md](design/mascot.md)). `project.create` and `project.update` take one and refuse an
  unknown key. A project that never picked one gets a look from its id (FNV-1a), and the looks older versions stored
  are translated when a row is sent, so every app draws a project the same way.
- `last_message {text, from, thread, thread_title, at_ms}`: the latest chat post, with Markdown and link syntax
  removed, at most 140 characters ("2 files" for a post with only files). The apps add "You: " or the thread's title.
- `unread` (posts that are not yours after the read mark; `project.read {project, seq}` only moves it forward),
  `open_questions`, `active_threads`, and `pinned`, `muted`, `archived` (`project.flags`, each optional). A row shows
  no counts: its name is bold while a question is open, and its Mochi works while a thread does.
- `closed`: the cards in its chat you closed for good (`project.flags {close}`), which no app shows again.

## Conversations

### The chat

`features/chat` and `feed` on the web, `Features/Chat` and `Feed` in Swift. What each message and part looks like is
in [Chat and thread parts](design/design_system/04_components_and_assets.md#chat-and-thread-parts).

- **The title** is the project's face and name, and pressing it opens the [project's settings](#projects). Its second
  line says what matters most: "Its machine was removed", "Restoring on X", "Moving to X" or "X is offline"; else how
  many threads are working; else "On X until Y is back" while the standby runs the project; else the repository.
- **Under your last message** stands what holds it: "Sends when X is back", or "Sends after the restore".
- **The coordinator's work** is one quiet line that unfolds ("Read 2 files, ran 1 command"), without what the chat shows
  itself: a thread it started, a question, a message it passed on. While its turn runs, the last line is Mochi with what
  it does now; when the turn ends, both leave and the chat keeps its place.
- **A thread** is its name on a curve: under the coordinator's words that started it, and over its own words when it says or
  asks something. The coordinator starts a thread first and writes about it after, so which words a line hangs under is
  told from what came: the coordinator's right before it, or else its next ones, when only steps stand between and they are
  ten minutes apart at most (`FeedHang` in `AppRules`, `feed/hang.ts`). A line that stands alone keeps its place when the
  words come over it. Links to threads, pull requests, commits and files are links in the words.
- **A thread that failed** says so on its own page and in the lists. In the chat the coordinator says it, in its own words
  ([coordinator.md](agents/coordinator.md#live-output-in-the-project-chat)).
- **A new chat** has the project's Mochi and name over three first messages ("Look around the code", "Run the tests",
  "What changed this week?"). A project with no repository yet shows the search for one there ("Choose a repository"). Its
  x closes the card for good, on every device, and Code in the project's settings opens the same search
  (`ChooseRepository`, `Common/Repository`). All of it stands over the box and the keyboard, in one movement with
  them: Mochi gets smaller where the room is short and comes back with it (`Yields`, `--fit` on the web).
- **When the project's machine is away** and the app holds none of its messages, the page is Mochi asleep over "Its
  messages are on X, which is offline." A project lost with its machine (`lost_with`) can be read but not written to:
  the box gives way to what happened and "Archive P" (`Lost.tsx`, `Lost.swift`).
- **The box** ([The message box](design/design_system/04_components_and_assets.md#the-message-box)) keeps what you
  typed for each chat and thread. On a phone it has one row at rest and two while you write, the second with the model's
  name (`BarLayout`). Files upload at once (`POST /v1/files/{project}/upload`), a ring on each; a message
  sent while one still goes up waits as Sending, then goes out as `chat.send` with `attachments`. A file that did not
  go up says so and can be tried again.
- **The plus** on an iPhone and an iPad opens a sheet (`AttachSheet`): your latest photos, once you let the app see
  them (`RecentPhotos`), Camera, Photos, Files, Project Files, and New Schedule. On the Mac and the web it is a menu.
- **The model** in the box is what runs the project: a pick puts that agent first, and the one before it steps in while
  the new one is at its limit or not signed in. Somebody with nobody to step in keeps nobody (`coordinator_alone`). In a thread it is the thread's own (`thread.set_model`), in a new thread it goes
  with the first message. A script and a resolved thread have none. The list is `models.list`, by agent, with the
  names the agent gives them.

Opening a chat or a thread shows its end, and it stays there while you are there: when a message comes, when the box or
the keyboard rises, while a column opens beside it, or when the window changes its width (`useStickToBottom` on the
web). In Swift a feed of up to 24 rows is laid out whole, and a longer one is a single lazy stack, its end included
(`FeedLaying` in `AppRules`, `FeedStack`): what you read stands still on the way up and when a message comes in. The
rules of the rest are in `Feed/Scroll`: `FeedStand` knows where you are, `Rides` moves the rows, and `Glide` moves the
feed itself to its end from the round button. From far up it first looks for the end, behind a picture of the page you
leave: a lazy stack only guesses where its end is until the last rows are drawn. The button says New once there is more
to read than when you left the end: a message, a step, a thread. An agent that starts or stops working is nothing new
(`Turn.size`, `sizeOf` in `feed/rows.ts`).

What comes, goes or grows moves the rows of a conversation as one page (`FeedRide` in `AppRules`, `lib/window/rides.ts`
on the web). Each starts where it stood and what came starts right under the row above it, then all go the same way at
the same time: no gap opens between two rows and none lies over another. The line of what runs comes in with your message
as the last of the rows. Once there it keeps its place, and an answer shows only above it. What comes while the others are
still on their way joins them where they are. An answer longer than the page comes in as its last page, and the rest of
it takes its room above, where nobody sees it. A way of more than half a page takes 0.46 s, as from the round button, any
other settle; one of more than a page and a half is no movement any more, and all of it stands in place at once. In Swift
the rows wait until what came is laid out, 0.12 s at most (`FeedArrivals`), since a lazy stack makes room for a row a few
frames before it draws it.

In Swift the rows move only while the page stands at its very end. Up to 80 points above it, what comes takes the page
itself to its end instead. So does a question that comes or is answered: its card takes the place of the box under the
feed, and the page makes room in the same movement (`pages(with:)`).

When a column beside a conversation comes, goes or is dragged, on an iPad, a Mac and the wide web, the words of the
conversation take their new lines at once and stand still from then on. Only what they are drawn on goes to its new size
in step with the column, and the messages go with it as one page, with the same room between two of them all the way. At
the end of a conversation its last line keeps its place. Further up what you read keeps it: the message that covers the
middle of the page, or the next one above, with its first line, or with the line in the middle if it begins above the
page. The messages above that one keep their last line and those under it their first, so no word goes further than it
must. While nobody scrolls it stays the same message, so however often the pane comes and goes, the page ends where it
began (`FeedRead` in `AppRules`, `reads` and `turns` in `lib/window/rides.ts`). On the web a page that comes within 80 of
its end that way goes there in the same movement.

A bubble at the right is the exception: it has its new size at once, with its words in it, and only moves. Its middle goes
along with the middle of its place, so a line more lies in the room between two messages, half above and half below. Grown
on its way it would show a part of that line (`StandsStill(bubble:)`, `Bubbles` in `lib/window/bubbles.ts`).

Words that follow an edge you drag would break their lines at nearly every step. So they keep the lines they have until
those no longer fit by more than 8, or have 128 beside them. They break then for 64 less than there is, and for all of it
once the edge has rested for 150 ms or you let go of it (`FeedLines`, on the web `linesIn` in `app/mac/edges/goals.ts`).

On the web the edge of the browser's window is one of these edges. Its steps, like those of the list and the pane, only
write the widths of the columns: the window is rendered once it rests, or at once when it gets too narrow for all its
columns or wide enough again (`app/mac/edges/windowWidth.ts`). An edge rests only if no step waits behind a picture that
took long (`rest.ts` there). Three things keep a step cheap in a long chat. A step that breaks no line measures no message
(`Rows.stands`). When lines break, only the messages move that you see on their way (`onPage` in `rides.ts`). And each
column and each edge has the widths and places it is drawn from (`--side-w`, `--pane-w`, `--side-in`, `--room`,
`--pane-in`) as its own, so neither page is styled anew. They are registered as not inherited, and no element
takes one over with `inherit`: Safari goes on with the old value there, so the list and the edges stood still while the
chat moved.

A feed that gets wider or narrower keeps to its end, and nothing in it moves by itself until its width has been the same
for 0.7 s (`FeedWidth`, `FeedStand.holds`). For another width a lazy stack guesses the heights of all its rows anew and
puts them right a moment later. To the rows that looks like others that came or left, and they would lie over each other
on their way. The page counts its width in whole points and misses a first step of less than one, so the rows say how wide
the feed is as well.

On an iPhone and an iPad the system takes a feed along with the keyboard, in step with the box, as long as nothing else
about the feed changes in that step. So a feed is at least as high as the page over the box, and keeps that height while
the keyboard is up (`FeedLaying.least`, `FeedFloor`): a chat of two lines goes along like one of many screens, also one
that was made under the keyboard by its first message. A lower height it takes on only while its page stands still on
screen: in a page that still opens, the system leaves a feed that got lower past its end for a few frames.
`Glide.follows` takes a feed that stood a little above its end the rest of the way.

A page that opens with a movement moves as a whole: nothing inside its feed is animated until the feed has come to rest,
0.4 s after it opened at the earliest and once none of its rows has moved for 0.25 s. Both are counted on a clock that
runs only while the app has time to draw, so a slow device never gets ahead of its own page. The feed looks six times in
its first 0.7 s whether it stands at its end. One that still comes to rest away from it, with nobody having touched it,
goes there by itself after 0.6 s. A Mac shows a scroll bar for each of these steps, so it stays hidden until you scroll or
the feed has been open for 1.5 s (`FeedStand.bar`). A chat or a thread that Search or a report opens at a message stands
at that message, and nothing takes it on to its end until you go there (`RevealScroll`, `FeedLaying.stays`).

The rest of such a page is there from its first picture too. Mochi in its bar and in a new chat is drawn before you open
the page (`readiesPages`). On an iPhone the shade under the bar stays all the way in and out: the system lays it over the
feed only once a page stands still, and `TopDim` does it until then. It covers as much at each height as the system does
there, in the dark and in the light look, so the top of the screen does not change as the system takes over.

### Threads, files and schedules

The Overview (`app/Overview.tsx`, `Features/Overview`) is the project's second page: Threads, Files and Schedules,
with a plus that follows the tab (New Thread, Add File, New Schedule). On the desk it is the first page of the pane,
on a phone the button at the chat's top right opens it. Each tab keeps where you were in it. What a page shows is read
before you open it, so it is whole in its first frame: Files and Schedules with the Overview, the Agenda with the app.

Threads are in three groups, each with its number: Needs you (they ask, or failed), Working, and Done, of which five
show at first, on an iPad's and a Mac's desk as many as fill the column (`ThreadGroup` in `AppRules`,
`features/threads/groups.ts`). A row is a mark in front, the name, and in
two lines at most what happens or happened (`components/thread/ThreadRow.tsx`, `Common/Threads/ThreadRow.swift`). While
it works its plan's count ("2/4") stands before the step; one that asks says "Waits for you", or which sign-in it needs.
The groups are one list of lines (`ThreadGroup.lines`): a thread that goes from one to another stays the same row, and
its words go with it.
Under it stands what the thread made: the live picture of its screen, its artifacts and its files, as small boxes that
open them (`ThreadMade`).

### A thread

`features/thread`, `Features/Thread`. A page in the pane on the desk, a pushed page on a phone.

- **The title** has how far the plan is ("2/5"). Pressing it opens the plan over the page (`PlanPanel`, on a phone
  `PlanCard`). Under it one line says how the thread is: the step in hand, what it
  waits for, or how it ended (`ThreadStatus`, `ThreadIs` in `AppRules`).
- **The machine it runs on** stands beside the "…" menu (`OnMachine`): on a phone a small screen icon with a dot, white
  while the machine is connected and red while it is not, and one tap gives its name; on the iPad, the Mac and the web
  the name with the dot, which opens the machine. In a pane of its first width (414) or wider the name always stands, and
  the thread's name is cut if it must be. In a narrower one, and on an iPad, where both names don't fit it is the icon.
- **The screen it works on** stands in a strip under that line and opens the [live page](#live-screens) (`ScreenStrip`).
- **What it needs from you** is a card at the end of the conversation, with the box under it: the question, or why it
  failed with Run Again (`FailedCard`).
- **The conversation** starts with who started the thread, your own words if you did, and the brief. What the agent
  does between its words is one line that unfolds in place into its steps, and a step into its command, output, lines
  or picture (`feed/calls`, `Feed/Calls`; the words are `CallWords` in `AppRules`). What you opened stays open while the
  app runs, wherever you go in between. A computer thread's step shows the screen as it was (`Client.steps`, contract 15).
- **At the end** stands what waits: "Sign In" while the agent has no sign-in where it runs, "Mark as Done" when the
  work is ready for review.
- **The picture of its screen** can float over the app (`pip.ts`, `PipScreen`, on the Mac `MacPip`): from the live page's
  menu, on the web also by itself when you leave the thread. A press opens the thread, a drag puts it in a corner.
- **The "…" menu**: Pause or Resume, New Thread, Mark as Done or Reopen. The web adds Open VS Code on a desk, the iPhone
  and the iPad Follow on Lock Screen, the Mac Open Screen in New Window. A thread that was given its own answer to who may
  message it keeps it, and its menu has "Threads can message" to change it or go back to "As in Settings". Stopping a turn
  is the message box's button; pausing is the menu's.
- **A new thread** (`NewThreadPage`) is an empty page with "What should it do?", the machine and the model; the first
  message sends `thread.spawn`. Every plus and every New Thread opens it; from a thread's menu it carries that thread
  along (`from_thread`). A thread takes no files.

### Messages

Holding a message, or a right click, opens its menu; under a pointer React, Reply, Copy and More stand beside your own,
and in the gap over the corner of the coordinator's and an agent's, which fill the width (`feed/actions`,
`Feed/Actions`). It has five reactions, then Reply, Copy, Edit (yours), Forward and Delete. On the iPhone a swipe to the
right replies too. A reply, an edit and a line of a file stand in the box above your words.
Forward opens a sheet with the project's threads. Reactions, "Edited" and who it was forwarded to stand under the
message (`message.react`, `message.edit`, `message.forward`, `message.delete`, contract 19).

### Questions

One question looks the same wherever it is asked: in the chat, in its thread, in the [Inbox](#the-inbox) and in the
Mac's menu bar (`feed/question`, `Feed/Question`). In a chat it takes the place of the box, and Fold puts the box back;
on a thread's page it is a card at the end of the conversation. What each kind shows is in
[Questions](design/design_system/04_components_and_assets.md#questions); how an answer reaches the agent is in
[agents/approvals.md](agents/approvals.md#questions).

- An answer is held for five seconds with Undo, then sent as `question.answer`. Always Allow for a machine asks for
  your passkey first (`stepped`) and has no Undo.
- On the desk 1 to 9 pick a choice, Command Return allows and Command Delete does not.
- An answered question folds to one line, the question and what you said.

## The Inbox

`features/inbox`, `Features/Inbox`. Everything that waits for you, newest first: open questions, steps that ask to be
allowed, and sign-ins to finish. A step that asks with a question is one item. The same number stands on the tab, on
the Inbox's icon in the strip, on the app's icon and in the menu bar (`count.ts`, `InboxView.waiting`). It comes once the Inbox is read to
its end, so nothing that is long done counts while an app opens.

- **On the desk** the list stands in place of the projects, beside the strip (`InboxColumn`). The item fills the page: it
  is the thread or the chat itself with the question in its box, so what led to it is right above it (`InboxDesk`). A
  sign-in and a machine that wants to join belong to no chat, so they have a page of their own (`InboxAlone`): the
  machine's name in the header and its card in the middle. With nothing to list there is no list, and the page has the
  room and the title. A chat has "Show Threads" at the end of its header as in Projects, which opens the project.
- **Only what waits is listed.** What you decided is in the chat or the thread that asked, and nowhere in the Inbox.
- **A row on the desk names the one fact you decide about** (`aboutOf`, `InboxItem.About`): the first line of the
  command, or the code of a machine or a sign-in. A plain question has none.
- **On a phone** the newest item is an open card you answer in place, the others are rows under it.
- **Answering or deleting** opens the next item, and Undo brings the last one back. On the desk its capsule stands
  over the box of the item that is open now, with the face of the project that was answered (`useUndoSeat.ts`,
  `UndoCapsule`). Delete closes a question without an answer and does not allow a step.
- **What a step says** depends on it (`words.ts`, `StepWords` in `AppRules`): a command with its facts; a machine that
  wants to join with the code it prints ("Does linux-02 show this code?"); a thread that writes to another; a schedule
  that runs on its own; a change someone made to the project outside the app. "Ask Why" writes the question to the
  thread and opens it.
- **A sign-in** shows the code and opens the page it is typed on. An agent signs in on its machine; nothing here takes
  a key or a password. Its age counts from when it was last asked for, not from the first code. It goes when it is done or
  its code runs out, or when you close it, with the x on its card or Delete (`sign.in_close`): then it returns only when
  you press Sign In or a new run needs it ([infrastructure/harnesses.md](infrastructure/harnesses.md#device-sign-in-on-the-worker)).

What needs an answer is also a push, a line on the Lock Screen and in the widgets ([Apple apps](#apple-apps)). A
project's row and a thread's row say only that something waits.

## Projects

`features/projects`, `Features/Projects`.

- **The list** is the iPhone's first tab, and on the desk it stands beside the strip of icons. A row has the project's
  face, its name with the time, and the last words in it, on the desk in one line. Holding a row offers Pin, Mute,
  Settings and Archive, on a phone over a peek of the chat. The pinned ones come first, then the latest.
- **Archived** closes the list with its number when there are any, on the desk at the foot of the window. The page has the same rows; a press, a hold or a right
  click opens what a project can do there: be taken back ("P is back") or deleted.
- **Deleting a project** asks once, in a sheet that says what goes ("Its chat, threads, files, schedules and memory
  go, on X and its standby, and so does its backup.") and what stays (the repository). `project.delete` goes out when
  you press Delete, and your passkey is asked for only when the broker wants it. The core folds `project.removed`
  (`client-core/src/projects.rs`): its chat, threads and Inbox items leave every view, an app that shows one of its
  pages goes back to Projects, and an old removal the stream replays changes nothing
  ([hosts.md](infrastructure/hosts.md), Deleting a project).

**A project's settings** open under the title as a popover on the desk (Command I) and as a page on a phone
(`features/projects/settings`, `Features/Projects/Settings`). Every field saves when you leave it (`project.update`).

- Its face opens Appearance: a hat, a color, an item to keep (`components/look`, `Common/Look`).
- Its name, and "How should I work here?", what the coordinator reads before everything else.
- Code (the repository) with, on the web, how far its integration branch is ahead ("3 commits not in main yet") and "Open
  a pull request into main", or the pull request that is open.
- Also reads (on the web): other repositories the agents may read and never push to, those you allowed when the coordinator asked too.
- Machines, what threads can read ("Every thread" or "Only their own"), Mute, Archive.
- **Machines** is one page: a row for each of your machines. One of them says "Runs this project"; the others say what
  threads may do there, "Allowed" or "Ask me first", and the same menu moves the project there (`project.update` with
  `coordinator_machine`). Allowed asks for your passkey. A machine you allowed for one thread says "This thread".
  "If mac-studio is off" is its standby: "It waits", or "Use" another machine. While that machine is away and there is a
  backup, the menus have "Restore this project here", which asks for the backup phrase. What is not pushed yet stands under
  them. When the last backup was is in [Settings](#backup).

## New Project

`features/new-project`, `Features/NewProject`: a dialog on the desk, a page on the phone, the last step of the first
run. Four things: the face, the name, the code and where it runs.

- **Code** is a search over every repository the broker's GitHub App reaches (`repository.list`), by the words of
  owner and name in any order or by a GitHub address, those your machines have checked out first with the machine's
  name. One that belongs to another project is last and can't be picked. Or it is a new one, named after the project.
  Picking one fills an empty name and moves the project to a machine that has it.
- **Machine** is the first machine that can hold a project; with several it is a menu, with none it is Add a Machine.
- **Start Project** sends `project.create` and opens the new chat. A refusal stays on the page in words: "R belongs to
  another project", "R already exists. Pick it under Code, or use another name.", "This server has no GitHub App". Any other
  one says why in the broker’s words: "Couldn’t start the project: the GitHub App cannot push to R".
- With no GitHub App the page says so and shows whoever runs the broker the command
  (`mise run configure --github-app`); on the web the owner also has Create the GitHub App. An App that is not on an
  account yet offers Install on GitHub.

## Machines

`features/machines`, `Features/Machines`. On the desk it has the machines alone: [Agents](#agents) and [Keys](#keys) are
places of their own on the strip. On a phone Machines and Agents share one page with a switch in its title, and Keys is a row under the
agents.

- **A tile** is the machine's screen as it last looked, else the machine drawn in grays with Mochi on it, its name and
  one line: "Wants to join", "Offline since …", the thread at work there, "Runs 2 projects" for one that keeps projects and has no thread, "Nothing running". Over 12 machines
  there is a search.
- **The machine's page** ([infrastructure/workers.md](infrastructure/workers.md)) is one page, and everything about the
  machine is on it: its picture, what is left to [set up](#finish-setup), the threads there, its agents, its other
  [screens](#live-screens), and at the end its name, "What it does for you" and Remove. The foot opens its screen, or
  takes control of it. Its version and its system show nowhere while all is well.
- **Its agents** are the ones it uses, each with its plan or Sign In; the others it has are behind "Add an Agent". Which
  machines an agent uses is on the [agent's page](#agents), which projects a machine may work for is in each project's
  Machines.
- **"Run scripts without a sandbox"** stands only on a machine that has none, off until your passkey says otherwise.
- **On a desk** (the Mac, and the web on a computer) it also has VS Code and Code folders, the folders threads work in.
  They are kept on the broker and applied by its daemon ([infrastructure/workers.md](infrastructure/workers.md#settings)).
  VS Code and a new folder ask for your passkey, and VS Code says whose license you accept. A row shows what holds on the
  machine: dimmed while a change is on its way, "When it is back online", "Set on the machine itself" where a flag holds it,
  or the machine's own words in red. VS Code offers to install itself where the machine can do that, with the same
  passkey. Where it cannot, it says "Not installed", and without an address "Not set up on the server", and opens what to
  run there. A machine that takes no settings says "Locked on the machine itself", a daemon too old for them "After its
  next update". A phone and an iPad have neither row.
- **On the web** Remote desktop (`RemoteRow.tsx`) stands on the page too, on with your passkey; a machine without the
  capture helper has no such row.
- **Screen picture**: a machine keeps the newest picture of its own screen for you once you choose
  "Show Its Screen" in its tile's menu, until "Hide Its Screen" (`machine.decide` with `screen_snapshots`). The iPhone keeps only the newest of each machine, in a folder with
  complete file protection that is left out of backups (`ScreenPictureStore`), and deletes it when pictures go off,
  the machine is removed or you sign out.
- **A capability node** has its own page: the commands it offers ("Can change things" or "Only reads"), what it was
  last used by, and the projects that may use it.
- **Remove** asks once, then can be taken back for five seconds.

**Add a Machine** (`AddMachineSheet`, `Pairing.swift`) shows one command for Mac, Linux or Windows. When a machine
runs it, the same sheet becomes the machine: its name, its code to compare with what it printed, the agents it has,
each on until you switch it off. Everything else is allowed: it runs threads, gives an agent a screen of its own where it can,
and lends its real screen when the task needs it. Yes, Add It asks for your passkey (`machine.decide`); the machine
also stands in the Inbox until you decide.

## Agents

`features/agents`, `Features/Agents`: the agents that run on your machines
([infrastructure/harnesses.md](infrastructure/harnesses.md)). A phone lists those that run projects, then the others;
the desk has them as the list beside the strip, each with what it does now, and the open one fills the page
(`AgentsDesk`).

- **An agent's page**: its limits as meters with when they start again, its model, and its machines. Nothing else is on
  it.
- **Its machines** are all that have it, each a switch; one where it is not signed in has Sign In in the switch's place.
  The last one that is on cannot be switched off.
- **"API key today"** stands with the limits only when the agent uses a key, with "Most a day" ("No limit" until you set
  one).
- **Which agent runs a project** is picked in the project's message box. The one you had before steps in while the new one
  is at its limit, unless nobody was to step in, which stays so (`coordinator_alone`).
- **Sign in** happens on the machine. For Codex, OpenCode's ChatGPT and Grok Build the sheet starts it there
  (`sign.in_start`) and shows the code, the page to confirm it on and that it is done, in one sheet that keeps its size
  (`components/agents/signin`, `Common/Agents`; which step shows is `SignInStep` in `AppRules` and `step.ts`). It asks
  for a code as long as it is open: a code that ran out is replaced in its place, and one that did not start shows the
  CLI's own words, the command and Try Again. For Claude Code, and on a machine whose daemon is too old, it has the
  command to run there. The broker keeps nothing of the sign-in, and what changed on the machine itself shows here within
  a minute.
- **An agent installed on no machine** says how to get it: "Install X on a machine and it shows here within a minute."

## Keys

`features/connections`, `Features/Connections`, and "connection" in the code: the outside systems your agents use, each
with what it is for and its values ([infrastructure/secrets.md](infrastructure/secrets.md#secrets-the-vault-and-leases)). A key's page has
what it is for, its variables with the last characters of each value (press one to put in a new one), the websites that
get it, the threads using it, and the machines it may be used on. A thread asks you the first time it needs one and
keeps it until it is done; the page stops one thread using it, or every thread. On the desk the keys are the list beside
the strip and the open one fills the page (`ConnectionsDesk`, `KeysDesk`). A new one needs a name, what it is for and a value
(`credential.set`); its websites and machines are optional. No app is ever sent a value again.

## Schedules

`features/schedules`, `Features/Agenda` and `Features/Schedules`.

- **The Agenda** is every project's schedules in time (`schedule.list` with no project: the last 14 runs of each, and
  what is due within 48 hours): what ran today, a line for now, what is due, then the days after. A schedule that
  waits for you says "Not started". On the desk it is a table of days.
- **A schedule's page**: how its runs went, when it runs (every hour, every day, weekdays, every week, more often, or
  a cron line), when it notifies you, its words or its command, which you change where they stand, its name, machine and
  time limit as rows, what it may use, and its runs with their logs. It has no other place to edit it. Run Now, or
  Resume while it is paused, or Open Inbox while it waits.
- **New Schedule** asks what it should do and when; More has its name, who does it, its machine, and its time limit.

## Files

`features/files`, `Features/Files`. The tab in the Overview is the project's folder. It starts with Recent, the four
newest files of the whole project, then come its folders ("From agents", "From you", "Memory"), the [artifacts](#artifacts), five at first, the files that are
in no folder, the pull requests and the links the threads reported, and what was deleted (`FileOrder` in `AppRules`,
`components/files/order.ts`). Over eight things it has a search of its own on top. Each is a row with an icon for its
kind, its name, who made it and when (`FileKind` in `AppRules`, `components/files/kind.ts`); no list shows what is in a
file. A folder opens as a page of the same rows (`FolderList`), and one that has just come in is lit for two seconds.
Project Files in the message box's plus has the same groups.

- **A file's page** draws Markdown, code, text, PDF and pictures. Its title renames it and lists its versions; the "…"
  menu has Versions, Rename, Move, Download and Delete. On a phone a box at the foot asks about it, on the desk the
  chat's box does.
- **A conflict copy** offers Use This One and Delete This Copy.
- **Deleting** is held for five seconds with Undo. In a project with no repository what was deleted can be restored
  for 30 days; in one with a repository git is the history, so there are no versions here and a delete is for good.
- What the folder is and which requests serve it: [Project files](#project-files).

## Artifacts

What threads publish ([artifacts.md](artifacts.md)), drawn from the core's records: `ChatView.artifacts` (newest
first), a message's `artifacts`, and the thread's `artifact` item where it published. The page is `features/artifacts`
and `Features/Artifacts`, the words and icons `components/artifacts/words.ts` and `ArtifactWords` in `AppRules`.

- An artifact stands in a box under the message that made it, under its thread in the Overview, and in the project's
  Files.
- **Its page** shows it at once: a doc in the app's own Markdown, a chart, a table, a deck, or a page that runs in a
  frame at a signed address the app asks for (`/open`). The title lists its versions; the "…" menu has the thread that
  made it, Edit, and What This Page Can Access.
- **Comments** sit on the part they are about, and "Tell the agent" sends one to its thread.
- Which versions you opened is kept on the device, so what marks a new one is per device.

## Pull requests and changes

`features/git`, `Features/Git` ([infrastructure/git.md](infrastructure/git.md#pull-requests-and-changes)). One page
shows a pull request or what a thread changed: its title, where it goes and how it stands, its checks, then each file
with its lines. Dragging down the line numbers, or holding a line on a phone, quotes them in the thread's box. On the
desk the page is in the pane; alone in its own window or tab it has the files beside the lines and One Column or Side by Side.
Merge is one button at the foot that is off for a draft and while a check runs or failed
([Git](design/design_system/04_components_and_assets.md#git)). The app never leaves the pull request to do any of it.

An open page follows its pull request: a check that ends, another commit, the merge. Its title has the number from the
start. The files come 50 at a time and show as they come. Gray bars stand after them while an answer is on its way, and
only then. When one does not come, what is wrong stands there with Try Again, and the files that came stay
(`features/git/useChange.ts`; `ChangeRead` in `AppRules`).

## Settings

`features/settings`, `Features/Settings`. The few things that hold for all of it. On a phone the first page is your own
Mochi with the look, Quiet hours and, on the iPhone and the iPad, Notification Settings, then Accounts, Approvals and
Backup as rows. On the desk it is a window with four tabs: You, General, Approvals and Backup.

| Page | What it holds |
| --- | --- |
| You (Accounts) | Your email, GitHub and Apple; Repository access, the GitHub token of a broker without an App, with Remove; your passkeys; the server this app talks to; Sign Out |
| General (a phone's first page) | Light, dark or the system's; the accent; the text size ([Appearance](design/design_system/02_colors_and_typography.md#appearance)), on this device only. Quiet hours; on the iPhone the system's own settings, on the Mac "Show in menu bar" |
| Approvals | What agents ask before ([agents/approvals.md](agents/approvals.md)); whether this phone may answer; whether threads can message each other; what is allowed without asking, each to take back, while there is any; the websites that are always blocked, and "Block every website" but models, code and packages. A website is saved as you add it, and one that is not a host is refused with the line under it. Cloud metadata and link-local addresses are always blocked |
| Backup | "An encrypted copy of every project" and the backup phrase ([Backup](#backup)) |

What has no row keeps what it was: how many threads run at once, and after how long an idle session closes. The time zone
follows your device: the app that loads the settings writes it, and writes it again only when the device moves to another
one (`HomeZone` in `AppRules`, `lib/settings/zone.ts`). Quiet hours, the times a project goes by and new schedules follow it.

### Backup

The backup phrase and the keys it makes are in the shared core (`apps/shared/client-core/src/backup.rs`: twelve
words, the public key, the restore key), reached as `phrase` from `@app/client` and as `phraseNew`, `backupPublicKey`
and `backupRestoreKey` from `CoreFFI`; the shell supplies the random bytes. The words are shown once, when the backup
is turned on or a new phrase is made, and no screen keeps them; copied on an Apple device they stay on that device and
leave the clipboard after 2 minutes. A restore asks for them (`components/backup`, `RestoreSheet.swift`). The page also says when each project's
last backup was.

## First run

`features/onboarding`, `Features/Onboarding`, with `app/FirstSteps.tsx` and `OnboardingFlow.swift` for the steps after
signing in. Every page is Mochi, one line and at most one main button.

1. **Welcome**: "Hi, I’m Mochi", "I run your agents on your own machines." Continue with GitHub where the
   broker has it, then a passkey, email or Apple; a recovery code where there is neither email nor Apple. From the setup link (`#setup=`) this claims the broker and shows the
   recovery codes once. A browser with no WebAuthn leads with email. The passkey claim of the Apple apps needs a host
   with a verified association; on another broker the owner claims with email.
   The page is a window of glass that says how far you are: waiting for GitHub (with Cancel), signed in, or not and
   why. When it was a GitHub account that is not linked, the button offers another one. Signed in, it opens into the app,
   and Sign Out closes the app into it again ([the movement](design/design_system/06_interaction_and_states.md#motion)).
2. **No owner yet**: a broker nobody claimed, opened without its link, shows the command that prints it
   (`mise run setup-link`).
3. **A passkey**: an owner with none is asked for one, or gets the recovery codes ("Not on This Device"). Signing in
   on a new device with GitHub asks for nothing more; email and Apple ask for the passkey or a recovery code too. The owner's link (`#recover=`, web only) adds a new
   passkey.
4. **Add your first machine**, then **Who does the work?**, the agents found on it with where each signs in, then
   [New Project](#new-project). Not Now on the first page ends the first run with no project (`onboarded`).

**Getting started** (`features/getting-started`, `Features/GettingStarted`) lists five things until they are done:
Set up your server, Add a passkey, Add a machine, Add the GitHub App, Start a project. It stands over the projects on a
phone and under "Start your first project" on the desk. Each opens its one step. It goes when you close it, or on the
visit after the one that saw all five done; the device remembers that, not the account
([gaps.md](../engineering/gaps.md)).

## Web app

The packages are `apps/pwa/packages/protocol` (generated types), `packages/tokens` (CSS variables from
`design/tokens.json`), `packages/client` (the socket, auth helpers and the wasm core behind one TypeScript API) and
`packages/ui` (the shared React parts,
[named here](design/design_system/04_components_and_assets.md#the-component-set); it never imports `@app/client`, an
Oxlint rule). The app's own code is `apps/pwa/app/src`: `features/<name>` (one page or sheet a file), what several
pages share in `components`, `feed`, `hooks` and `lib`, and the two shells in `app`.

- **One connection.** The socket is `wss://<same origin>/v1/ws` with the session cookie: requests with ids, refcounted
  stream subscriptions, and reconnect with backoff from the core's cursors. Passkeys use the browser's WebAuthn
  against the broker's `/v1/auth/*` endpoints.
- **Signing in** (`features/onboarding/gate`). GitHub takes the whole tab and sends it back with `#auth=ok` or
  `#auth=error:<why>`, so the sign-in window shows again before the server has said who you are, then waits with its
  check until the app is there. `useDoor` says where the window stands (`rests`, `checks`, `enters`, `in`, `leaves`);
  `Doorway` holds the app, which stays on the page until it has faded after Sign Out, with its socket.
- **Addresses.** Every page has one, so a tab opens where it was: `/p/<id>` a chat, `/p/<id>/threads`, `/files` and
  `/schedules` its Overview, `/t/<id>` a thread, `/inbox`, `/schedules`, `/machines`, `/machines/agents`,
  `/machines/connections`, `/settings/<page>`, `/search`. A file, an artifact, a change and a live screen have one
  more that shows them alone (`…/full`, `…/files`). Old addresses open the page they named (`app/movedTo.ts`).
- **State.** What the broker knows is read from the core (`useView`), or asked for (`useLoad`; `kept` where a change
  shows before it is sent). What only this browser knows and several parts share, like the open menu, the toast or a
  quote waiting to be sent, is a `store` of its own (`lib/store.ts`). What you delete, answer or merge waits its five
  seconds in one place, `lib/later.ts`, which also sends what still waits when the page goes away.
- **Text size** (Settings > General, `lib/window/textSize.ts`) is one of five steps of the iPhone's Dynamic Type,
  set as `zoom` on `<html>`, so the whole app follows at once. It is kept in this browser, and `index.html` applies it
  before the first paint. The pointer's position comes on the screen's scale while a fixed element's place is zoomed,
  so menus, the box and the floating picture divide by it (`rootZoom`).
- **The editor** (`features/editor/EditorPage.tsx`, `/p/<id>/editor` and `/t/<id>/editor`) is VS Code on a machine, on
  the agents' own git trees, with the list beside the strip away. Open VS Code in Files opens every unfinished folder of the
  project on one machine; Open VS Code in a thread's menu opens that thread's tree (`editor.trees_get`, then
  `editor.open` with `threads`). A line says whether the tree's agent works, when it is read-only, or is idle. Beside
  it stands the list of trees or the thread itself, on a phone neither. The trees that were opened stay as they were,
  so a new thread never restarts the editor. When the project's machine runs a daemon from before `editor.trees`, the
  broker answers `unavailable` (reason `old_daemon`) and the page opens the folder instead. A machine's own page opens
  its work folder (`/machines/<id>/editor`). The editor is a frame from the broker's editor origin
  ([infrastructure/security.md](infrastructure/security.md#the-editor)), and opening it asks for your passkey when the
  broker wants one.
- **The web server.** The build is served by nginx in the stack's `web` container (`deploy/web/nginx.conf`), and the
  broker passes it every `GET` outside `/v1` (`-web-url`, `broker/internal/gateway/web`), so the app, the socket and
  sign-in stay on one origin. The session cookie is not passed on and the web server can set none; the security
  headers are the broker's. While the web server is away (a new build restarts it), a page load gets a page that loads
  again every 5 seconds (503) and a file request gets 502; the broker and its sockets are untouched.
- **What it caches.** Text files (HTML, JS, CSS, wasm, JSON, SVG) go out gzipped to any client that accepts it,
  compressed once when the image is built; pictures and video go as they are. Everything under `/assets/` (Vite names
  those files by content hash) is sent with `Cache-Control: public, max-age=31536000, immutable`, so a second visit
  downloads none of it, and a name that is gone is a 404; `index.html` and every app path that falls back to it is
  `no-cache`, so a new build shows on the next load. The broker serves no files itself.

## The desktop app

The Windows and Linux app (`apps/pwa/desktop/src-tauri`, Tauri 2) is the web app in a window of its own:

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
- **Windows.** A page that opens in a window of its own (a file, an artifact, a change, a live screen, "Open in a New
  Tab") gets a second window of the app, with the same session and the page's title. Any other address (a pull
  request, a link in a message, an editor, an agent's sign-in page) opens in the system's browser, and only `http`,
  `https` and `mailto` do. Only a window made in code can say where its links open, so the main one is made there too
  (`"create": false` in `tauri.conf.json`, `src/pages.rs`). Use Another Broker closes the other windows.
- The Server page runs under the shell's content security policy (`tauri.conf.json`: scripts only from the shell, no
  `eval`, no plugins or frames of its own); the broker's pages run under the headers their server sends.

## Apple apps

Structure, look and navigation are in `apps/apple/README.md`. The iPhone and iPad apps reach people through
TestFlight, at the versions the owner chooses to upload (`mise run testflight`); a release uploads none. The Mac app is
a DMG on each GitHub release: download it, open it and drag the app to Applications; it is signed with the team's
Developer ID and notarized, so Gatekeeper opens it with no warning (`apps/apple/mac-release.sh`, the `apple` job of
`release.yml`; not yet run: no Developer ID certificate in the repository secrets). A build for one Mac from a checkout
is `apps/apple/mac-install.sh`. The targets need iOS 26 and macOS 26, and bundle ids come from `product.json`
(`bundleIdPrefix`; the widgets add `.widgets`).

- **Transport:** `Shared/Sources/ClientKit/Client.swift` (with `Client*.swift` beside it for sign-ins, view models and
  live screens) owns one `URLSessionWebSocketTask` to `/v1/ws`. Frames are encoded and decoded with SwiftProtobuf
  types generated from `proto/` (`Shared/Sources/Wire/gen`, `mise run //apps/apple:gen`); every stream event is passed
  to the Rust core as JSON, and screens read the core's views, which are built again off the main thread when their
  stream changes. On returning to the foreground the app reconnects and resubscribes from the cursors.
- **Cache first:** the core can write its folded streams out (`snapshot`) and read them back (`restore`), so the app
  opens on the last screens from disk before the socket is up. It writes them at most every 15 seconds while things
  change, and when it leaves. Chat sends wait in an outbox while offline, and each try carries the message's own id so
  the chat posts it once. See "Screen states" in `apps/apple/README.md`.
- **Sign-in:** the same endpoints as the web. Provider sign-in runs in `ASWebAuthenticationSession`, and the callback
  hands the app a one-time redeem code on its URL scheme. From a signed-out app the sheet shares the browser's
  cookies, so GitHub or Apple knows the person from the last time; a sheet that carries the app's session (connecting
  an account, the passkey page) is private and leaves nothing behind. Passkeys run natively for the hosts listed at build time
  (`brokerHosts` in `Project.swift`, associated domains `webcredentials:` and `applinks:`); for any other broker the
  passkey step runs on the broker's passkey page in a browser sheet. The same happens when the system refuses the
  passkey because the host's association isn't verified yet (a tailnet name Apple's CDN can't fetch). The page
  normally carries the app's session in with a one-time ticket; "Continue with a Passkey" from a signed-out app has no
  session, so it opens the page without one, and the page hands the new session back as a one-time redeem code
  (`/v1/auth/native/handback`).
- **Confirming (step-up):** Face ID with this device's key first (`Services/DeviceKey.swift`): a Secure Enclave key
  per broker host, enrolled for the session right after sign-in, signing the broker's challenge. No browser sheet and
  no associated domain, so it works on a tailnet broker and on a phone that holds no passkey. A passkey is the
  fallback (a Mac build without a provisioning profile cannot keep the key). The simulator's key is a plain key in the
  app's defaults with no prompt (the tests build unsigned, so there is no keychain). See
  [infrastructure/identity.md](infrastructure/identity.md#owner-sign-in).
- **Push:** the app registers its APNs token per signed-in session (`device.register`); sign-out removes it. A push
  carries the project's name, a word for what waits ("Question", "Run a command") and the thread's title, never the
  question or the command. A step of a run has Don’t Allow and Allow, which need the device unlocked; everything else
  opens the app ([infrastructure/security.md](infrastructure/security.md#pushes-and-widgets)).
- **The Lock Screen, the Dynamic Island and widgets** (`Widgets`, `Services/Glances`, `Shared/Sources/Glance`): the
  app writes a snapshot (projects' looks, titles, questions and counts, never the cookie) to the App Group
  `group.<bundle prefix>.shared`. A Live Activity follows a thread that asks or works, or one you follow from its
  menu: its Mochi in the mood of the moment, the step and how far the plan is, or the question. A question or a step
  that is a yes or a no has its two answers there, which need the device unlocked and are sent at once
  (`AnswerIntent`); anything else opens the app. The Home Screen has a widget of threads and one of the Inbox.
- **Dictation:** the box's mic runs on-device speech recognition (`Services/Dictation.swift`); the microphone is on
  only while you dictate.

## Project files

In a project with a repository ([the git-as-source-of-truth design](../projects/git-source-of-truth/design.md)), every
text file under 5 MB with no secret is kept in git at `.zeus/files/<path>`, and binaries, big files and text with a
secret are assets in the project's bucket folder with a reference file in git. What a thread changes shows here once
the coordinator accepts its proposal (an asset a thread left in its staging folder too), a change made on the branch
outside the app once you keep it, and an object put in the bucket folder by hand within 2 minutes
([storage.md](infrastructure/storage.md#one-writer)). Git is such a project's history: `file.versions`, `file.restore`
and `conflict.resolve` are refused, and a delete removes the file for good. A project with no repository keeps the
folder as below, with kept versions, what was deleted and conflict copies. The apps' pages follow the project: in one
with a repository a file's menu has no Versions, its title only renames it, and Files has no Recently Deleted.

Each project's files (the folder every run gets, [agents/agents.md](agents/agents.md#worker-sessions)) are open to the
apps too. Code: `project/files` (`app.go`, `http.go`).

| Request or route | What it does |
| --- | --- |
| `files.list` | One folder (`prefix`), or everything under it (`recursive`); folders come with `child_count`, `.trash` shows at the root. `order: "modified_desc"` with a `limit` is the newest files. `memory/` and `README.md` are read-only |
| `files.search` | Names (every word) and lines (every word, at most 3 per file, with rune ranges to highlight). No `project` searches every project |
| `file.versions` | The current version and the kept ones (10 per file, for 30 days), each with who wrote it; refused in a project with a repository |
| `asset.list` | The objects in the project's bucket folder under `prefix`, with size, type and when each was written; a project with a repository on a broker with a bucket only |
| `file.move`, `file.delete`, `file.restore` | Rename or move a file or folder (versions move with it); delete moves to `.trash/` (kept 30 days); restore puts it back, as `name 2.ext` when the path is taken |
| `conflict.resolve` | For a conflict copy (`conflict_of` names the original): `keep: "copy"` makes it the file, `"original"` drops it; either way the copy goes to `.trash/` |
| `POST /v1/files/{project}/upload?name=` | Puts the body at `uploads/<date>/<name>` (your time zone; `name 2` when taken), returns `upload_id`, `path`, `size`, `mime` |
| `GET /v1/files/{project}/raw?path=[&v=]` | The bytes, with `Range` and `nosniff`; `v` reads a kept version |
| `GET /v1/files/{project}/thumb?path=` | A 132 px JPEG for PNG, GIF and JPEG images, cached as immutable per version |

Every change is a `file.changed` event on `files:<project>` (`created`, `updated`, `deleted`, `moved`, `restored`,
with `old_path`), id `file:<path>`, so the list folds like any stream, and each list of files in an app is live and
kept for offline. `chat.send` takes `attachments` (an `upload_id` or a path already in the folder) and may then have
no text: the message shows them as `files`, and the coordinator's wake lists their paths. Uploads start at once and
the message waits until they are done. The coordinator attaches files to a message with `post_message` `files`. A
thread's `report_output` is a pull request or a link; `Output.file` is set only on outputs from before files were
refused. A search with no project returns nothing from a project held on its coordinator's machine
([gaps.md](../engineering/gaps.md#memory-and-project-files)).

## Finish setup

A machine's page shows "Finish setup" while its daemon reports something left to finish (`Machine.setup`, v1.72): each
item's title ("It won't come back after a reboot"), what to do, and the command with Copy where there is one. Copy
only puts the command on the clipboard; nothing runs from the app. The daemon checks when the machine starts and every
hour after, and the group goes once the list is empty. The web draws it in `features/machines/page/Setup.tsx` and asks
for the list again when the fleet changes; the Apple apps in `Features/Machines/Page/MainPage.swift`, asking again
when the machine comes back. What the items are: [onboarding.md](infrastructure/onboarding.md#finish-setup).

## Live screens

1. The app sends `ScreenWatch { run, on: true }`.
2. The broker tells the daemon to send frames, and the app gets JPEG `ScreenFrame`s over the socket (about 3 per
   second, max width 1280; `thumb: true` gives 320 px once a second). Frames are never stored in the event log.
3. An agent's desktop is only watched: `ScreenControl` and `ScreenInput` on a `run:` desktop are refused (`forbidden`,
   reason `agent_desktop`), and no app offers to take it over. Driving a machine's whole screen is the
   [remote desktop](#the-remote-desktop-web).
4. **Control of the real screen:** `ScreenControl { take_over }` on `host:<machine>` makes you the driver (after the
   passkey step); an agent it is lent to waits until you hand back. Your input is
   `ScreenInput { click | double | move | drag | type | key | paste | scroll }` over the broker socket. A desktop is
   named by `desktop` (`run:<run>` for an agent's, `host:<machine>` for the real screen); `run` alone still works, and
   names the real screen while it is lent to that run.
5. **The page** (`features/desktops/ScreenPage.tsx`, `Features/Desktops/ScreenPage.swift`;
   `/machines/<id>/desktops/<d>`) is one page for watching and for driving. Its title is the machine, with what is
   done there under it, and "You have control" while you drive. It has one button at a time: Open Thread on an agent's
   desktop; on the real screen Turn On while it is locked (your passkey), Open while it is off, then Take Control, and
   End Control while you drive. Its "…" menu holds Full Screen, Picture in Picture, Open Thread, Pause Thread while you
   drive a screen lent to one, and on a phone Right Click and Paste. Leaving the page hands the screen back. A machine
   that went away says "X went offline", with Try Again.
6. **Driving on a phone:** the picture stands larger around the pointer and the whole page is a trackpad: one finger
   moves the pointer, a tap clicks, a double tap double-clicks, a long press right-clicks, two fingers scroll. Full
   Screen lays the app on its side whatever the rotation lock says. The keyboard button opens the key bar (esc, tab,
   ctrl, ⌥, ⌘, arrows, Paste): a modifier tapped once holds for the next key, tapped twice stays until tapped again.
   Only watching, a pinch or a double tap zooms.
7. **Driving on a desk:** the pointer and the keys go straight to the picture. On an iPad a touch lands where it is
   and the toolbar has Keyboard.
8. **In the background** the app sends `ScreenControl { background: true }`: the broker hands back after 2 minutes
   unless the app takes the screen again, and the app then says "Control ended after 2 min away".
9. The app keeps one watch per desktop on the broker: full frames when any view wants them (thumbnail tiles are fed
   from those too), otherwise thumbnails (`Client.desktopFrames` and `Client.screenFrames` in Swift,
   `packages/client/src/screens.ts` on the web, which steps down a second after the last full view leaves).

**Picture in picture** floats a thread's screen over the app in the corner you drag it to, with what the agent does
now; a tap opens the thread again. The web floats it when you leave the thread or its screen while the agent works on
it, the Apple apps from the screen's "…" menu, on the Mac as a small window of its own that stays above the others.
**A machine's tile** shows its newest picture, and the phone keeps only the newest one of each machine in its own
folder under Application Support (`ScreenPictureStore`: complete file protection, left out of backups, never in
settings or logs); it deletes it when pictures go off, when the machine is removed and when you sign out.

### The remote desktop (web)

A machine's own screen as video, with its sound, mouse and keyboard
([infrastructure/desktops.md](infrastructure/desktops.md#the-remote-desktop)). Only the web app has it so far.

- **On the machine's page** (`features/desktops/remote/RemoteGroup.tsx`): once Remote desktop is on, a tile
  shows the newest still and its age, and who has it ("Ready", "Open in 1 app", "You have control", "Offline"). It
  opens the page. Until the first still it says what the machine waits for: on a Mac, the two permissions to allow.
- **The page** (`/machines/<id>/remote`, `RemotePage.tsx`) is the live screen's page with video in it, and opens
  watching. On a desk the line under the name has the frames a second and the codec. Take Control asks for your
  passkey; End Control, or leaving, gives it back. The "…" menu has the sound, and Paste while you drive (typed on the
  machine). It also has the codec when the machine offers both and the browser decodes both: H.264 until you pick
  HEVC. Picking one opens the video again in it, watching, and is kept for that machine on this device
  (`remote/codec.ts`). The video is in HEVC only while every app that watches has it picked, and HEVC that gives no
  picture in 10 seconds becomes H.264 by itself, and the choice with it once that shows one.
- **Driving on a desk:** the picture takes the pointer and every key the browser gives, Escape too. Keys and buttons
  stay down for as long as you hold them, and all are let go when the picture loses the keyboard. In Full Screen the
  browser also hands over its own shortcuts, if it can.
- **Driving on a phone:** the whole page is the trackpad of the live screen, with the same key bar. A modifier tapped
  there is down on the machine until the next key.
- **When it does not show:** the page says why, with Try Again: the machine is offline, Remote desktop is off, no
  capture helper, no media process on the server, or no picture in 10 seconds (its media ports may be closed). A
  picture that stops for 5 seconds says so. A connection that ends opens again, watching: you take control anew.
- **Away:** a hidden tab lets go of what is held at once and hands back after 2 minutes.
- **Code:** `packages/client/src/remote` has the peer connection (`view.ts`) and the input (`controls.ts`, `keys.ts`:
  a key goes by its place on the keyboard, whatever the layout).

## Covers

A computer run sends a small still of its screen (640 wide) every 30 seconds, the first as soon as the screen is up,
whether or not anyone watches: a `ScreenFrame` with `cover: true`, which the broker keeps instead of relaying
(`project/threads/covers.go`). The newest still per thread is held in memory and in the project's sealed blob store,
so a restart keeps it, and `GET /v1/threads/{id}/cover` serves it with the app's session (JPEG, `Last-Modified`, 304
when unchanged, 404 until the first still). No app draws it: a thread is known by its project's Mochi, and its page
shows the live picture itself.

## Design system

The look and the rules every screen follows are in [design/](design/README.md): principles, colors and type, layout,
components, interaction and states, and the checklist. `design/tokens.json`, `design/avatars.json`,
`design/kinds.json` and `design/icons.json` generate the code side (`mise run gen`).
