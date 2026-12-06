# Apps

Every app shows the same state from the same code: the Rust **client core** folds stream events into state and builds
each screen's view model. The platform shell owns the socket, navigation, sheets and toolbars (ADR 0004). Screens
follow `contract/interaction-contract.md` sections 5 and 6, the design tokens in `design/tokens.json` and the
component contracts in `design/components.json`.

| App | Code | Status |
| --- | --- | --- |
| iPhone and iPad | `apps/apple` (SwiftUI, Tuist), target `App`, plus `Widgets` | Current priority; TestFlight on every merge to `main` |
| Mac | `apps/apple`, the same `App` sources for macOS 26, with its own window in `App/Sources/App/Mac` | Being built to `mac-spec.md` v1.0 ([The Mac window](#the-mac-window)); compiled on the Mac runner and seen only in background pictures (`docs/engineering/ci.md`, The Mac app's pictures) |
| Web | `apps/client` (Vite + React), served by the broker at `/` | Full flows; also the desktop frontend |
| Windows and Linux desktop | `apps/desktop/src-tauri` (Tauri 2) | A thin shell around the web build; paused |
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
| Network graph | `src/network/` | The canvas graph: a seeded layout (the same on every visit), packets on the links, and the marks of the systems and agent tools. Given a `map`, it draws a business in place of computers: a team's name under each hub, and a tool's mark on each tile |
| Business page | `src/business/` | What only the business page has: its sections (the departments with their message bar, the night's timeline, the row of systems, the trust diagram), their effects and stylesheets, its words (`content.ts`) and the marks of the tools on its map (`tools.ts`). Its stylesheets load after `src/styles/`, so the look stays the same; where they change a shared section they hang on the `business` class the page puts on the document, so they never reach the main page |
| Media | `public/img/`, `public/films/`, `public/business/` | The screens (WebP) and screen recordings (MP4) the pages show. They are rendered from the design system's boards outside the repo and committed as files. The business page has its own set, recorded with business wording, in `public/business/`; the mascot art in `public/img/` is shared |

The page has its own look, the app's neutral dark gray with the soft white accent, written in its own stylesheets: it
does not import `@app/tokens` or `@app/ui`, and the color check (`tools/lint/colors.mjs`) does not cover it. The
product name comes from `product.json`, as in the web app. With "reduce motion" on, nothing animates: the graph is
drawn once, films get controls, and the pinned scenes lie flat.

It has no end-to-end test: there are no flows to drive. A change is checked by building it and looking at every
section of both pages at phone and desktop widths (`docs/engineering/ci.md`). A change to a shared section shows on both pages.

## The Mac window

One window (`App/Mac/MacRoot.swift`, design in `zeus/design-system/mac/mac-spec.md` v1.1): a `NavigationSplitView` with the
sidebar and the main column, and the pane as its trailing inspector, all as the system draws them (the spec's
"System window chrome": no hand-built panels). It is the iPhone app laid side by side, not a
second set of screens:

- `Nav` runs in the iPhone's mode on the Mac (`compact`, with `desk` true). `nav.tab` picks the main column: the open
  project's chat, Inbox, Schedules or Machines. What the iPhone pushes over the chat (the Overview, a thread, a
  folder) goes on `nav.projectsPath`, which the Mac shows in the pane beside the chat, with the project's Overview at
  its root. `nav.pane` says whether the pane is open; the chat's threads button opens and closes it, a thread tag in
  the chat opens it on that thread, and Escape closes it.
- The pane (`MacPane`) lays its pages out itself: the Overview, and over it the page on top of `nav.projectsPath`,
  with a thread's own back button calling `nav.back()`. It has no navigation stack of its own, because a stack
  inside the inspector pushes over the whole main column on macOS 27 and the chat disappears.
- The chat's toolbar is one block (`Features/Chat/ChatBar.swift`) so that its order holds: the project capsule in the
  center, and on the right the pane's one action (plus while the pane shows the Overview, the thread's ··· menu,
  `Features/Thread/ThreadMore.swift`, while it shows a thread), a fixed space, then the threads button as the
  window's last item. The plus counts on `nav.overviewPlus` and the Overview acts on its open tab. The pane is
  painted one step lighter than the window by a faint white wash over all of it. Its content is inset 16, and its
  first row (the Overview's tabs, or a page's back button and capsule) is centered 78 from the window's top.
- Every toolbar button on the Mac is a plain button the system draws (New Project, plus, the thread's menu, threads,
  the Schedules and Machines buttons), so they share one look and dim together in an inactive window. Two actions
  side by side are two circles with a fixed toolbar spacer between them. The threads button is the system's
  prominent button in white 20% while the pane is open. The system clips a button's label to its 36 circle, so the
  threads button's needs-you dot is placed from the glyph's center (+8, -10.5) and sits whole inside the circle,
  clear of the glyph.
- A thread's last item rests clear of the fade above the input bar (`BottomFade`, shared with the iPhone): the fade
  starts under it and is solid by the bar's top edge, so content dims only while it scrolls under.
- Machines (`MacMachines`) is Machines, Agents and Credentials as a segmented control centered in the toolbar: the
  tiles four across in a column up to 1062 wide, Agents and Credentials as the same grouped list in the reading
  column (`Features/Machines/CredentialGroups.swift` gives Credentials the Agents page's groups on the Mac). Agents
  has no plus, so a hidden one holds its place in the toolbar and the tabs do not move between the three pages.
- Two things the system does not do on macOS 27 are done by hand. `MacSidebarPin` sets the sidebar's 306 on the
  split view's own item, since `navigationSplitViewColumnWidth` does not reach it and a first launch opens 144
  wide. The toolbar's background is hidden and root pages draw their own soft edge under it (`macPage`), since the
  system's scroll edge is a lighter band as wide as the reading column.
- The sidebar (`MacSidebar`): New Project by the traffic lights, the search field, Inbox (with the needs-you count),
  Schedules and Machines, then the projects as a chat list (the iPhone's `ProjectRowView` at the sidebar's sizes;
  right-click pins, mutes or archives), and the account with Settings and Sign Out pinned to the bottom.
- Search is the Command K palette (`MacPalette`, shown while `nav.searching`): one glass panel over the dimmed
  window listing projects, threads, messages and files by kind, up to eight rows with their labels before it
  scrolls (it never ends on a label). It has one highlight, on the first row until the arrows or a moving pointer
  take it; Return opens it, Escape closes. A thread opens in the pane beside its own project's chat (`nav.showThread`).
- The live screen leaves the window (`MacScenes`, `MacScreenWindow`): Full Screen on the live frame opens the thread's
  screen in a window of its own (title, screen, current step, x/y, the picture in picture button). Picture in picture
  is a 306 tile in a plain window at floating level, so it stays over every app; a drag settles it in the nearest
  corner of the display (`MacCornerSettle`), a double click opens the full window, and the pointer over it fades in
  close and full size. Both only watch.
- Mochi sits in the menu bar (`MacMenuBar`, a `MenuBarExtra` in window style): the open questions, answerable there,
  then the working threads with their x/y and step, and Open. The icon is Mochi's template glyph (`MenuBar` in the
  asset catalog, drawn in `zeus/design-system/mac/menubar`), swapped for the one with a dot while something needs
  you, and the Dock icon's badge carries the same count. Settings > Show in menu bar hides
  it.
- A pull request or a thread's changes (`MacChangePane`) is a page of the pane: the same head, checks, file rows and
  stacked diff as the iPhone's page, with Merge pinned at the end. Expand opens `MacDiffWindow`, a window of its own per
  change (`MacScenes`, id `diff`, 1196 by 640): files on the left, Unified or Split, and Merge.
- Settings is the system Settings window, 558 wide, holding the iPhone Account sheet's groups (`PhoneSettings`) with
  the Mac's rows: Agents Ask Before, Touch ID for production and
  Show in menu bar. It leaves out General and Advanced.
- With no projects, the main column is the first run board (`MacFirstRun`): Mochi, "Welcome to" the app and New
  Project. The sidebar keeps its three places.
- Pages keep to the reading column, `min(720, width - 86)` (`MacColumn`). The input bar is the iPhone's (plus, field,
  mic, send) at 50 tall, and the composer itself keeps its bottom edge 20 above the window's in both columns. Under 1100 wide with the pane open, the sidebar hides and its button shows by the
  traffic lights.
- Sizes are the iPhone's at 0.9: `TextScale` multiplies text, `.grown` metrics and `.kit` sizes by 0.9 on macOS, and
  the Text size setting steps from there. Sizes that only the Mac has are written in Mac points (`Font.mac`,
  `MacMetrics`).
- The window reopens the last project and remembers whether its pane was open. The account is the `Settings` scene.

Not built yet on the Mac: the right-click message menu, the Mac layouts of Machines and the sheets, and the keyboard
and drag extras ([gaps.md](../engineering/gaps.md)).

## Client core

`crates/client-core` is sans-IO. A shell hands every `event` frame's `StreamEvent` (protojson text) to
`Core::ingest`, which folds it into per-stream state (by `seq`, merged by `id`, `fold.rs`) and returns which stream
changed (or nothing for a duplicate). Views (`view/`, one file per screen; `screens.rs` builds them) are plain structs per screen: chat, thread, inbox, fleet.
Questions are `QuestionVm` (an `Item::Question` in chat and thread feeds, open ones in `InboxView.questions`); an
approval that has a question (`ApprovalVm.question`) is not a feed item. The
chat view carries the coordinator's live output like a thread carries an agent's: `working` and `working_since_ms`
come from the wake's `session_state`, and its thoughts, tool calls and streamed reply are ordinary items
([coordinator.md](coordinator.md#live-output-in-the-project-chat)). After
a reconnect the shell resubscribes with `Core::cursors()`, so the broker replays only what was missed.

It is exposed as:

- **UniFFI** for Swift (`crates/ffi`, built into `apps/apple/Shared/CoreFFI.xcframework` by `cargo xtask apple`);
- **wasm-bindgen** for the browser (`crates/wasm`, loaded by `@app/client`);
- Tauri commands (`apps/desktop/src-tauri`): only `core_version` today; the desktop uses the wasm build like the web.

Golden streams in `proto/testdata` exercise the fold.

## Project rows

The Projects list is a list of chats (contract 18). `project.list` answers whole rows, pinned first and then by the
latest message (`project.list {archived: true}` lists the archived ones), and the `projects` stream carries
`project.changed` with the whole row (`p:<id>`) whenever it changes, at most once a second per project
(`project/projects/rows.go`; any event on a project's chat stream schedules it). A row is:

- `avatar`: `<look>-<tone>` from `design/avatars.json` (twelve Mochi busts, three circle tones). The broker picks the
  first look no other project uses, starting at FNV-1a of the project id, and gives older projects theirs on start.
  `project.create` and `project.update` take a key; an unknown one is refused.
- `last_message {text, from, thread, thread_title, at_ms}`: the latest chat post or question, with Markdown and link
  syntax removed, at most 140 characters ("2 files" for a post with only files). The apps add "You: " or the thread's
  title.
- `unread` (posts that are not yours after the read mark; `project.read {project, seq}` only moves it forward),
  `open_questions`, `active_threads`, and `pinned`, `muted`, `archived` (`project.flags`, each optional).

## Web app

- `packages/protocol` (generated types), `packages/tokens` (CSS variables from `design/tokens.json`),
  `packages/client` (the socket, auth helpers and the wasm core behind one TypeScript API), `packages/ui` (React
  components generated against `design/components.json`). `@app/ui` never imports `@app/client`
  (Oxlint rule).
- `apps/client/src/features/<name>/` (one screen, detail or sheet per file): onboarding, projects, chat, threads, thread, inbox, library, schedules, machines,
  agents, credentials, settings, search.
- The socket is `wss://<same origin>/v1/ws` with the session cookie, one connection, requests with ids, refcounted
  stream subscriptions, and reconnect with backoff from the core's cursors.
- Passkeys use the browser's WebAuthn against the broker's `/v1/auth/*` endpoints.
- The broker serves the build (`services/internal/broker/web`): text files (HTML, JS, CSS, wasm, JSON, SVG) go out
  gzipped to any client that accepts it, compressed once and kept in memory until the file changes; pictures and
  video go as they are. Everything under `/assets/` (Vite names those files by content hash) is sent with
  `Cache-Control: public, max-age=31536000, immutable`, so a second visit downloads none of it; `index.html` and
  every app path that falls back to it is `no-cache`, so a new build shows on the next load.
- Questions ([threads.md](threads.md#questions)): `feed/QuestionPanel.tsx` draws one panel for the chat, the thread and the
  Inbox (the core's `Item::Question` and `InboxView.questions`): the prompt, options with their detail and
  "Recommended", multiple choice with Done, "Answer in your own words", one item at a time with "2 of 3", then
  "Answered" with Undo for 5 s before `question.answer` is sent (a production confirmation asks for the passkey
  first). Several questions fold into summary rows once answered. A confirmation (`from: policy`) also keeps its
  Inbox approval row; the core drops the approval's chat and thread pointers, since the panel stands for them.
- Inline thread tags: the coordinator's `[title](thread:<id>)` links become tags with the thread's live state that
  open the thread; a post from a thread shows under the thread's name.
- Git ([threads.md](threads.md#pull-requests-and-changes)): `components/git/` has the chips (`PullChip`, `ChangesChip`,
  `CommitChip`, `QuoteChip`), `features/git/` the page. A chip opens `ChangePage` in the pane beside the chat (checks,
  files, the stacked diff, Merge); Expand opens `DiffWindow` over the app with the files beside the diff and Unified or
  Split. Dragging down the line numbers selects lines, and Ask the Thread puts them on the thread's composer.

## Apple apps

Structure, look and navigation are in `apps/apple/README.md`. How they talk to the broker:

- **Transport:** `Shared/Sources/ClientKit/Client.swift` (with `Client*.swift` beside it for sign-ins, view models
  and live screens) owns one `URLSessionWebSocketTask` to `/v1/ws`. Frames are
  encoded and decoded with SwiftProtobuf types generated from `proto/` (`Shared/Sources/Wire/gen`,
  `mise run //apps/apple:gen`); every stream event is passed to the Rust core as JSON, and screens read the core's
  views. On returning to the foreground the app reconnects and resubscribes from the cursors.
- **Cache first:** the core can write its folded streams out (`snapshot`) and read them back (`restore`), so the app
  opens on the last screens from disk before the socket is up. Chat sends wait in an outbox while offline. See
  "Screen states" in `apps/apple/README.md`.
- **Sign-in:** the same endpoints as the web. Provider sign-in runs in `ASWebAuthenticationSession`, and the callback
  hands the app a one-time redeem code on its URL scheme. Passkeys run natively for the hosts listed at build time
  (`brokerHosts` in `Project.swift`, associated domains `webcredentials:` and `applinks:`); for any other broker the
  passkey step runs on the broker's passkey page in a browser sheet. The same happens when the system refuses the
  passkey because the host's association isn't verified yet (a tailnet name Apple's CDN can't fetch). The page
  normally carries the app's session in with a one-time ticket; "Sign In with Passkey" from a signed-out app has no
  session, so it opens the page without one, and the page hands the new session back as a one-time redeem code
  (`/v1/auth/native/handback`).
- **Confirming (step-up):** Face ID with this device's key first (`Services/DeviceKey.swift`): a Secure Enclave key
  per broker host, enrolled for the session right after sign-in, signing the broker's challenge. No browser sheet and
  no associated domain, so it works on a tailnet broker and on a phone that holds no passkey. A passkey is the
  fallback (a Mac build without a provisioning profile cannot keep the key). The simulator's key is a plain key in the
  app's defaults with no prompt (the tests build unsigned, so there is no keychain). See [security.md](security.md#owner-sign-in).
- **Push:** the app registers its APNs token per signed-in session (`device.register`); sign-out removes it. A push
  carries the project name, an action word and the thread title. Approve and Deny on the notification appear only for
  non-production approvals that need no step-up; production and secret approvals open the app.
- **Agenda:** the Schedules tab asks `schedule.list` with no project, so every schedule comes back with its last 14
  runs (`recent`) and its next runs within 48 hours (`upcoming_ms`).
- **Moving between screens (iPhone):** four tabs in the system tab bar, one `NavigationStack` each. An iPhone always
  gets this layout, also a large one on its side, where the width reads as regular (`SignedIn.compact`). The tab bar hides
  while a page that owns the screen (chat, Overview, thread, New thread, take-over, control, approval) is anywhere in
  the tab's stack, so a page pushed over one keeps it hidden. Every screen in the stack reads that one state
  (`Nav.barHidden`, `App/Chrome.swift`), so a pop brings the bar back as it starts, not after the zoom has ended. The
  thread pages draw their own back button and keep the edge swipe back; the control page has a back button (it hands
  the desktop back) but no edge swipe, since a drag there belongs to the screen you drive (`EdgeSwipe`). Every tab is built once behind a cover in the launch screen's
  color when the tabs first appear, so a tab's first visit draws at once (`App/Warm.swift`). The cover lifts when the
  tab bar is still, and a page's entrance waits for its first real visit (`OnVisit`). `TransitionTests` walks these
  moves with the DEBUG chrome probe (`Services/ChromeProbe.swift`, which notes per frame whether the tab bar and a
  navigation bar are on screen) and fails on a bar that ends wrong, blinks, takes longer than the push or pop to
  settle, shows during a swipe that is let go, or moves after launch.
- **Projects as chats (design system v1.8):** the Projects tab is a `List` of `ProjectRowView`s (`Features/Projects/ProjectRows.swift`):
  the Mochi avatar (asset catalog `Avatars/mochi-<look>`, on the tone's gray circle), the name and time, two lines of
  `last_message`, the count badge (white for open questions, gray for unread) and the working dot (only while a thread runs, not while it waits on you). The app keeps the
  `projects` stream subscribed while signed in and reloads the list when a row changes; rows hold their order while
  the list is touched. Trailing swipe and touch-and-hold give Pin, Mute and Archive (`project.flags`); the held row's
  menu sits over a read-only preview of the chat (`ChatPreview`), which SwiftUI draws outside the screen, so the row
  hands it the client, the model and the navigation itself (`ProjectHoldTests` holds a row); opening a chat
  sends `project.read` with the chat's cursor. Project Settings has the Mascot picker; New Project has the Mochi row
  (the twelve in a grid on the Mac). Until a project has a message its second line is its repositories.
- **The chat (design system v1.8):** a status line under the avatar title capsule ("● 1 working · ■ 1 needs you",
  "✓ All quiet", or "Offline · …" with the wifi.slash glyph while the connection is down; the feed is fully faded by
  the line's bottom edge),
  coordinator prose at 21 pt where
  `[title](thread:<id>)` links are drawn as thread tags (`Feed/Prose.swift`: a `TextRenderer` paints a rounded shape behind
  the tag's runs on each line; the title is whole and wraps like the words around it, never cut; a tap opens the thread). A thread's own post sits under its
  connector, and a thread the coordinator started without naming it shows as a connector line; a thread that asks
  shows only its "asks" connector above the panel. The coordinator's tool calls are not shown in the chat. Files are
  chips. A message that couldn't go out reads "Not sent · Retry" under its bubble (the failed glyph and "Not sent" in red).
  Questions are `QuestionPanel`s (`Feed/QuestionPanel.swift`): one tap answers, the footer holds "Answer in your own
  words" (it puts the composer in answer mode) and then Answered with Undo for 5 s (`HeldAnswers`) before
  `question.answer` is sent; a production Allow asks for Face ID first. If the broker refuses the answer, the chosen
  row keeps its fill without the check, the other rows stay as they were, and the footer reads "Couldn't answer" after
  the red failed glyph, with Retry. A question off screen shows the white jump
  capsule above the composer. The Inbox lists the same panels under "Needs you", then setup tasks (pairing,
  sign-ins) as rows; its badge counts each question once. Approve and Deny, the approval sheet from the chat, Always
  Allow and the Undo toast are gone from the iPhone (pairing a computer still opens its approval). The chat's
  top-right `checklist` button (a 44 glass circle like Back, with a white dot when a thread asks) pushes the project's
  **Overview** (`Features/Overview/`, design system 43), a full page with back, "Overview" and a glass plus
  that follows the tab (New thread, Add file, New schedule), and the system segmented control pinned under the nav
  row. Threads lists Needs you (asking, waiting on a sign-in or failed), Working (queued and waiting for a computer
  too), Recent files (no count; the newest eight as 148 pt cards that scroll sideways; on a card the time never truncates, the thread name gives way) and Done (finished threads, the latest
  five then "N more"), as rows on the page with no wells: the state glyph, the title and the time of the last
  activity, the latest line (the plan count in Geist Mono; for Needs you the question as asked, "Allow “Push the branch”?" for a confirmation, the command staying in the panel), and for a working computer thread its live picture and the files it made, joined to the
  glyph by the connector curve. Files is a two-column grid of cards, then All files for the folders; Schedules lists
  the project's schedules in the same row shape. New thread pushes an empty thread page ("New thread", the strip
  waiting for a computer, the keyboard up) whose first message starts the thread in the project (`thread.spawn` with
  `project`); the thread's own page then takes its place, and back with nothing typed leaves nothing. The project's Settings open from
  the chat's title capsule as their own sheet with an xmark (`ProjectSettingsSheet`). On tab pages the connection capsule sits 12 pt above the tab bar; nothing floats over the top of a page.
  Account has Questions (Agents Ask Before, Face ID for production) and Notifications, whose page holds quiet hours and whose subtitle shows them.
- **Agent sign-ins and models (iPhone, design system 35 to 38):** Machines › Agents lists a row per harness with
  its plan and use, the key in use, "Not signed in", or "Sign in again" (`Features/SignIn/Harnesses.swift`), then the
  Coordinator; the list is fixed, so there is no Add button. Agents and a harness's page are grouped lists like
  Machines (component 13). A harness's page has the sign-in ("✓ Signed in", the plan's Used meter with its reset
  time, or "\<vendor\> signed you out" with the threads waiting on it), Model and API key, and Sign Out. Sign In opens
  one 548 pt sheet driven by `login.step` (`Client.loginSteps`): how to sign in (the methods from `login.list`;
  OpenCode as one row per provider, OpenAI's ChatGPT sign-in and key behind one row that asks which), then the code
  to confirm or the page to open and the code to paste, or a key field; Signed in, or No computer is online with Try
  Again. The CLI's command sits under the title at every step ("codex login" while you pick), the status line stays
  empty until "Waiting for \<vendor\>", and closing the sheet mid-sign-in sends `login.cancel`. Connect AI in
  onboarding uses the same sheet, with Skip as plain words, GitHub in its own group with Connect, and Continue at 40%
  until one sign-in works. Sign In, Pair a Computer and Connect AI carry their title inline (17 semibold, centred
  between back and Skip), with the list starting just under it as on Agents. Paste is always at full strength (only
  Continue and Save wait at 40%), the paste-back's first step names the host only, OpenCode's model groups use the
  provider's name ("OpenAI · ChatGPT Pro" on the ChatGPT sign-in). A shared sign-in that ended is one
  Inbox panel under "Needs you" (its meta line names the harness, the threads waiting and the age) and a panel above a waiting thread's composer; a computer's own sign-in
  stays a Setup row. Every
  model menu (a harness, an agent, a coordinator host, a thread's Details, the default for new threads) opens the
  model picker, filled from `models.list`: Default first, the CLI's names and descriptions, its Default tag, OpenCode
  grouped by provider, skeleton rows on the first load, updated in place on `models.updated`, and a retry after a
  failed probe. A thread whose model left the list shows the fallback with "\<model\> was retired".
- **Model capsule and Agent row (design system 59 and 60):** the composer carries the model capsule
  (`Features/SignIn/ModelCapsule.swift`, `ModelPick`; `components/form/ModelCapsule.tsx` on the web): the name of the
  model that will answer, in words only, at most 124 wide. On iPhone the bar is one row at rest, with no capsule, and
  two rows while you write (the field has the cursor, words or dictation; `Feed/Composer.swift`, `tall`): your words
  on top at the full width, and under them the plus, the capsule, then the mic and Send at the right. On the Mac, the
  iPad and the wide web the bar stays one row and the capsule ends the field; on the web under 700 wide a bar with a
  capsule is always two rows (`model-capsule.css`). A tap opens the model
  picker with one more group on top, the Agent row (`AgentRow.swift`): a system menu of the agents with what each is
  signed in to; one that reads "Not signed in" can still be chosen. Choosing an agent only changes the list under it; a tap on a
  model (or Default) saves the agent and the model together and closes the sheet. On the web the capsule opens a
  popover with the Agent menu and the same rows (`ModelList.tsx`). It means three things by place: in the project chat
  it is the coordinator's first choice (the agents that can coordinate: Claude Code, Codex, OpenCode), and a pick puts
  that agent's entry first in the coordinator's order with the others behind it as the fallbacks; in a thread it is
  the thread's own agent and model (`thread.set_model`, [agents.md](agents.md)), with the five agents; on the New
  thread page it starts as "Automatic" and what you pick rides with the first message (`thread.spawn`). A script, a
  computer-use thread and a resolved thread have no capsule.
- **The coordinator's computer (component 54, contract 20):** New Project has a Coordinator row
  (`Features/NewProject/CoordinatorRow.swift`, `features/onboarding/CoordinatorRow.tsx` on the web): the first
  computer that can host (`MachineVm.canHost`), a menu with two or more (an offline one can't be chosen), and "Add a
  Machine" with Create off when there is none. Project settings have a Coordinator row that opens the Coordinator
  page (`Features/Projects/CoordinatorPage.swift`; `/p/<project>/coordinator` on the web, from the cpu button in the
  chat's toolbar): the computer with Online or Offline under it, then Move To. While the coordinator's computer is
  off the chat's status line reads "linux-01 is offline" and your last message shows "Sends when linux-01 is back".
  While the project is restored from its backup (`coordinator_state` `restoring`, `restoring_on`) both read
  "Restoring on mac-studio" and the message shows "Sends after the restore".
  Add a Machine and the computer's page have a "Runs Threads" switch; off dims Environment and Agents and approves
  the computer in the `coordinator` role. Such a computer's tile shows the busts of the projects it hosts (at most
  four, then three and "+N"; the web shows the count) and "3 projects" under its name.
- **Backup (component 56, contract 20):** the recovery phrase and the keys it makes are in the shared core
  (`crates/client-core/src/backup.rs`: twelve words, the public key, the restore key), reached as `phrase` from
  `@app/client` and as `phraseNew`, `backupPublicKey`, `backupRestoreKey` from `CoreFFI`; the shell supplies the
  random bytes. Settings has the Backup page (`features/settings/Backup.tsx`, `Features/Settings/BackupPage.swift`)
  with the phrase sheet shown once (`components/backup/PhraseSheet.tsx`, `Features/Settings/PhraseSheet.swift`).
  The Coordinator page has the Backup row and, when the project's computer is away and a backup exists, Restore To
  with the phrase (`components/backup/RestoreSheet.tsx`, `Features/Projects/RestoreSheet.swift`). No screen keeps
  the words. Tests: `e2e/web/tests/machines/backup.spec.ts`, `e2e/apple/Tests/Projects/BackupTests.swift`.
- **New Project (component 54, contract 20):** `Features/NewProject/`, one form in a full-height sheet, on a page in
  first run and in a 576 sheet on the Mac. `ProjectDraft` holds what it collects: a Mochi no other project uses, the
  name, the coordinator's computer and the repositories. `MochiRow` is the iPhone's row (native scrolling that snaps,
  twelve looks nine times over, put back in the middle copy when it rests); `MochiGrid` is the Mac's. A repository row
  names its computers (`Repos.items`) and picking one fills an empty name. Create is pinned under the form with a line
  over it for a failure. Only the repositories scroll; with no room for the whole Coordinator row (the keyboard) the row
  goes, and at a Text size where the form itself has no room the form scrolls. The chat of a project with no message is `Features/Chat/NewChat.swift`: the bust, the name,
  the repositories and the coordinator's computer, and the first messages (a panel on the iPhone, capsules on the
  Mac). On the web the sheet has no Mochi and keeps Machines and Environment, which have no settings page there.
- **Add a Machine (component 52):** pairing a computer, from Machines › + and in first run. The sheet has the sign-in
  sheet's shape, 548 tall at both steps (taller by one button where the two buttons stack; 468 wide on the Mac): Mac, Linux or Windows and the command, with Copy
  Command and "Waiting for your computer" at the bottom, then the computer that asks to join. That step is one screen:
  the computer, Environment as Dev, Staging and Prod, and one Agents row with a count ("All", "5 of 6", "None") that
  opens a page of switches (all on but Codex). Reject and Approve and Add belong to the sheet, the first-run page or
  the waiting machine's page, never to what scrolls, and stay on the Agents page; errors take the status line above
  them. First run has Skip as plain words in the nav row, and one row of buttons: Copy Command, then Reject and
  Approve and Add, then Continue under the approved computers alone. The web and desktop client has the same steps in `StepSheet`.
- **The thread (iPhone, design system v2.1):** a thread is a pushed full page (component 51), zooming out of its
  Overview row, from a chat tag or the Inbox a plain push; opening it puts the chat's keyboard away. Its nav row is
  the back circle, the capsule (state glyph, title and the plan count "2/5" from `plan_now`/`plan_total`) and the ···
  menu (Take Over and Pause; New Thread, Details, Follow on Lock Screen; Resolve and a red Stop). New Thread and Details
  open as sheets over the page; the inspector column is for Mac and iPad only. Tapping the capsule grows it into the
  plan panel (`PlanPanel`, one plain glass morph with the capsule, back and ··· in one container: done, now and to-do
  rows, closed with its X, a tap outside or a drag up); the thread under it does not move. Under the nav row: the
  status line, which is the current step (`plan_step`; "✓ Done · 10:48" once the thread has finished, which includes a
  working thread whose plan is complete and whose turn has ended; "Waiting for a computer" before one is placed; the
  reason when it needs you; "Failed · machine · model"), then the 72 pt screen strip (`ScreenStrip`, component 50):
  the latest picture, the computer (or "Terminal · machine"), what it does now with the pulse dot, and an open circle.
  It keeps its height from the first moment: "Waiting for a computer" on a plain block, "Starting the screen" on a
  shimmering block, "Waiting" or "Stopped at step 2 of 4" over a 35% picture, the last call when done. Tapping it
  opens the live frame (`LiveFrame`, component 18) over the conversation: a 48 pt top bar with the computer
  ("Terminal" for a code thread) in a capsule, the screen, the terminal's last lines or a shimmer, and a 48 pt bottom
  bar with what it does now, then picture in picture (while it works), full screen and close; a tap outside or a
  scroll closes it. Full screen (`FullPicture`, component 27) lays the app on its side on iPhone whatever the
  rotation lock says (`Rotation`), and the picture zooms with a pinch up to 5x, pans while zoomed and zooms in and
  back on a double tap (`ZoomPan`); closing it stands the app up again. Leaving the page with the frame open while the thread works turns it into picture in picture.
  The conversation is anchored at the bottom like the chat, with one step row per tool call (design system 24: time,
  glyph, words, the running one with the pulse dot; tap for what the call showed), fading in under the strip and out
  under a "Message thread" composer (the bar's height plus 56). A message sent mid-step reads "Sends after this step"
  where its mark line goes until the agent takes it. The coordinator's notes in a thread fold into "2 messages from
  the coordinator ›"; a finished thought folds the same way into "Thought for 1s ›". The iPhone conversation has no
  "Done in" line: the status line and the strip already say it. While the agent thinks it ends on the presence bubble
  (design system 63): three dots in a soft capsule, never a spinner or the word "Thinking". A failed thread ends on the
  reason card, which starts with the reason (no "Failed" header: the capsule and status line say it), then Open Log and
  Run Again. A done or failed strip names the last tool call as written ("Write refunds.md").
- **Message actions (iPhone, design system v2.0, contract 19):** hold any message in the chat or a thread
  (`Feed/HoldMenu.swift`): the keyboard goes away, it lifts over one dim (black 45%, no blur) that covers the
  whole window (nav row and input bar too, `holdLayer`), and a Liquid Glass
  menu (no fill, tint or shadow of its own; the chat shows through) opens beside it with the five reactions, Reply, Forward, Copy, Edit (yours) and Delete. An agent's text lifts on a platter
  that hugs it with 12 around. Reactions show as chips (on your bubble's lower edge, or in a row under an agent's
  text); Edited, Forwarded to/from and a quoted reply are lines around the message; a delete holds "Deleted · Undo"
  in place for five seconds before `message.delete` goes out, then the message leaves the feed. Edit and Reply use the input bar's chip row ("Editing", "Reply" for the coordinator, "Reply to \<thread\>"; the quote
  in your bubble is one line, the thread's name in semibold then the excerpt, or just the excerpt for the coordinator); Forward
  opens a sheet of the project's threads. A post is always shown whole: nothing folds it and there is no More. A
  thread's posts that follow each other share one connector, and a time mark separates groups ten minutes apart (it names the day when that is not today). The time mark is the text font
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
- **Live screens:** LiveKit Swift SDK, with the same JPEG fallback as the web; stopped in the background.
- **Desktops (iPhone):** the core folds `desktop.changed` on `fleet` into `FleetView.desktops` (each computer that runs
  desktops also lists its standing sandbox, off until opened, and its real screen where it can show it; agents'
  desktops show while their run has one). A
  computer's page shows its busiest desktop live, then Screen, Threads here, Agents and Details (Screen again, environment,
  leases, scripts, Remove; its picture also opens Screen). Screen is a two-column grid of thumbnails (`ScreenWatch { desktop, thumb }`) with who
  drives each. Opening one watches it at its own shape (`DesktopScreen`): the latest steps of the thread on it sit
  under the picture, Open Thread and Control are pinned at the bottom (with a thread on the desktop Open Thread leads
  and Control is narrow beside it; Open boots the sandbox), and the Full Screen
  button in the nav row or a tap on the picture opens it full screen with zoom and pan; taking it from an agent asks
  first. See [Live screens](#live-screens) for the Control view.
- **Real screen (iPhone):** under the grid, a Real screen group has Show Real Screen and Let Agents Use It (the second
  is off and disabled until the first is on). Turning either on opens a sheet ("Turn on the real screen of X?",
  Continue with Face ID, Cancel); the app sends `machine.decide` and, when the broker answers with reason `passkey`,
  confirms with the passkey and sends again. The real screen's tile shows a lock until it is on, and its page offers
  Turn On instead of Open. Control of the real screen does the same passkey step first.
- **New Thread:** a thread's menu opens a sheet (goal, a title filled from the goal's first sentence, "Runs on" with
  Coordinator picks or a computer as `needs.prefer`); Start sends `thread.spawn` and opens the new thread.
- Targets need iOS 26 / macOS 26. Bundle ids come from `product.json` (`bundleIdPrefix`), the widgets add `.widgets`.

## Project files

Each project's files (the folder every run gets, [agents.md](agents.md#worker-sessions)) are open to the apps too.
Code: `services/internal/project/files` (`app.go`, `http.go`).

| Request or route | What it does |
| --- | --- |
| `files.list` | One folder (`prefix`), or everything under it (`recursive`); folders come with `child_count`, `.trash` shows at the root. `order: "modified_desc"` with a `limit` is the Recent list. `memory/` and `README.md` are read-only |
| `files.search` | Names (every word) and lines (every word, at most 3 per file, with rune ranges to highlight). No `project` searches every project |
| `file.versions` | The current version and the kept ones (10 per file, for 30 days), each with who wrote it |
| `file.move`, `file.delete`, `file.restore` | Rename or move a file or folder (versions move with it); delete moves to `.trash/` (kept 30 days); restore puts it back, as `name 2.ext` when the path is taken |
| `conflict.resolve` | For a conflict copy (`conflict_of` names the original): `keep: "copy"` makes it the file, `"original"` drops it; either way the copy goes to `.trash/` |
| `POST /v1/files/{project}/upload?name=` | Puts the body at `uploads/<date>/<name>` (your time zone; `name 2` when taken), returns `upload_id`, `path`, `size`, `mime` |
| `GET /v1/files/{project}/raw?path=[&v=]` | The bytes, with `Range` and `nosniff`; `v` reads a kept version |
| `GET /v1/files/{project}/thumb?path=` | A 132 px JPEG for PNG, GIF and JPEG images, cached as immutable per version |

Every change is a `file.changed` event on `files:<project>` (`created`, `updated`, `deleted`, `moved`, `restored`,
with `old_path`), id `file:<path>`, so the list folds like any stream. `chat.send` takes `attachments` (an
`upload_id` or a path already in the folder) and may then have no text: the message shows them as `files`, and the
coordinator's wake lists their paths. The coordinator attaches files to a message with `post_message` `files`, and a
`report_output` with a `project:` url carries the file (`Output.file`). The iPhone's Files (All files on the project's
Overview) follow the approved design (`zeus/ux/files/` in the project files): Recent, the folders
(Outputs, Uploads, yours, Memory read only) and Recently Deleted (swipe to restore), each list live from
`files:<project>` and cached for offline. A file opens full screen (Markdown, text and code, PDF, images; Versions,
Rename, Move, Delete; conflict copies offer Delete Copy and Use This One); Ask in Chat puts it in the composer as a
path attachment. The search button opens the one search with the project as a token (backspace it to search every
project): "File names" and "Inside files" (tapping a line opens the file there). The composer's + offers recent
photos, Camera, Photos, Files and Project Files; uploads start at once (the tray shows a ring, a red × retries) and
the message waits as Sending until they are done. Chat messages show your files above your bubble and the
coordinator's as file cards.

## Live screens

1. The app sends `ScreenWatch { run, on: true }`.
2. With LiveKit configured, the broker answers `ScreenLive { url, token, room: "screen-<run>" }` with a
   subscribe-only token, and tells the daemon to publish with a publish-only token. The sidecar publishes a VP8
   screen-share track (10 fps, max width 1280).
3. If the room or the video is not up within 10 seconds, the app re-sends `ScreenWatch { on: true, frames: true }`
   and gets JPEG `ScreenFrame`s over the socket (about 3 per second). The daemon also falls back to frames when it
   cannot reach LiveKit. Frames are never stored in the event log.
4. **Take over:** `ScreenControl { take_over }` makes you the driver; the agent's computer actions wait until you hand
   back. Your input is `ScreenInput { click | double | move | drag | type | key | paste | scroll }` over the broker
   socket, never over LiveKit. A desktop is named by `desktop` (`run:<run>` for an agent's, `sandbox:<machine>` for
   the standing one, `host:<machine>` for the real screen); `run` alone still works, and names the real screen while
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

## Covers

A computer run sends a small still of its screen (640 wide) every 30 seconds, the first as soon as the screen is up,
whether or not anyone watches: a `ScreenFrame` with `cover: true`, which the broker keeps instead of relaying
(`services/internal/project/threads/covers.go`). The newest still per thread is held in memory and in the project's sealed blob
store, so a restart keeps it. Apps fetch it with their session from `GET /v1/threads/{id}/cover` (JPEG,
`Last-Modified`, 304 when unchanged, 404 until the first still) and draw it on project covers, thread cards and
machine tiles (`Common/Covers.swift` refetches every 30 s while a running thread is on screen). A code thread has no
screen; its cover is its last terminal lines once it has three, and anything without a picture shows its generated art: one of six
monochrome compositions, picked and placed by FNV-1a of the project (or thread, or machine) id, so it never changes.

## Design system

`design/tokens.json` (DTCG) generates CSS variables, Swift `Tokens` and the native theme;
`design/components.json` generates component contracts for React and Swift; `design/icons.json` maps project icon
keys to SF Symbols and Lucide icons. `design/boards` and `design/prototype` are the reference boards every screen is
checked against. Rules for the owner's apps: flat gray (never pure black, never pure white), monochrome, no borders,
contrast-driven hierarchy, glass only on chrome, no helper text, layout stable under updates.

### Colors, modes and the accent

Every color is a token with a dark and a light value, and no screen writes a color.

```mermaid
flowchart LR
  T["design/tokens.json<br/>native.color (dark), native.light, native.accent"] -->|mise run gen| S["Tokens.gen.swift"]
  T -->|mise run gen| C["tokens.gen.css"]
  S --> P["Tokens/Palette.swift<br/>Color(light:dark:), AccentChoice, AppearanceStore"]
  P --> TH["DesignSystem/Theme.swift<br/>Theme.bg, Theme.accent, Theme.overlay(n)"]
  P --> W["Widgets and the Live Activity"]
  TH --> SC["iPhone, iPad and Mac screens"]
  C --> TC["packages/ui/src/styles/theme.css<br/>data-theme and data-accent on html"]
  TC --> WS["web and desktop screens"]
  L["tools/lint/colors.mjs and SwiftLint theme_colors_only"] -.->|refuse a color written anywhere else| SC
  L -.-> WS
```

- **Tokens.** `native.color` holds the dark values, `native.light` the light value of the same name and
  `native.accent` the five accent choices in both modes. Swift pairs them in `Theme` with `Color(light:dark:)`, so a
  view reads `Theme.bg` and the mode on screen picks. The web maps them to variables in `styles/theme.css` under
  `[data-theme="dark"]` and `[data-theme="light"]`. A faint fill is `Theme.overlay(n)` or
  `rgb(var(--ov) / calc(N% * var(--ovk)))`: white at N in dark, black at half of N in light.
- **Light is bright.** In light the page (`bg`) is white, raised surfaces step down in pale grays (`bg-2` to
  `bg-4`), and text keeps WCAG AA on all of them: `text-2` and even the quiet `text-3` are at least 4.5 to 1 on
  `bg`, `bg-2` and `bg-3`. `tools/lint/colors.mjs` checks it, and `AppearanceTests` checks on the iPhone that
  Projects and a chat are bright in light.
- **Glass, fades and shadows in light.** Bars, menus and floating panels use `Theme.glass`: the system's Liquid
  Glass, with 5% gray in light so it has an edge on the white page (nothing in dark). Scroll-edge fades are made
  from `Theme.bg`, so they fade to white. `Theme.shadow` is a third as strong in light. On the web the glass is the
  page's white at 72% and shadows are halved (`--glass`, `--shk`).
- **Markdown in chat** (design system 58). A message from the coordinator or an agent, a question and a run's
  summary are drawn in blocks when they have any: headings (three sizes), bullet and numbered lists with nesting,
  tasks, fenced code (mono, its own lines, scrolls sideways), quotes, tables (a semibold header, a hairline between
  rows, scrolls sideways when wide) and rules, 10 apart. Inline: bold, italic, strike, code and underlined links.
  Threads, pull requests and commits named in a line stay live tags. Plain prose keeps its single text. Swift:
  `Feed/Markdown/MarkdownBlocks.swift` (parser) and `MarkdownView.swift`; web: `feed/markdownBlocks.ts` and
  `feed/Markdown.tsx`. It reads the Markdown agents write, line by line, not all of CommonMark (no nested quotes
  in lists, no HTML, no images).
- **Code in a line is a chip** (design system 61). Code between backticks is Geist Mono, three points under the
  words around it (two on the Mac), in `text-2` on a faint chip (the overlay at 11%, 7 at the corners). A chip
  wraps like the words: on each line it is on it has its own round ends, and its height is the same on every line.
  An address typed bare (`https://…`) becomes code that opens it, so a URL reads as one chip and the mark that ends
  the sentence stays outside it; a link written as a link stays underlined words. Swift: `Feed/Markdown/InlineCode.swift`
  (the pieces carry a `CodeStyle` and `TagRenderer` fills the chips); web: `code` in `markdown.css`
  (`box-decoration-break: clone`) and the bare address in `feed/Markdown.tsx`.
- **Relays** (design system 62, contract 19). A message between the coordinator and a thread is one quiet line on
  each side: a round mark with an arrow (up and right for sent, down and left for received), "Sent to **Fix
  currency**" in the chat, "From **the coordinator**" and "Sent to **the coordinator**" in a thread, then the
  message's first words and a chevron. A tap opens the whole message under the line, as Markdown, hanging from a
  rail under the mark; in the chat it ends with "Open thread". The line itself never moves when it opens, and an
  open row stays open when it scrolls away and back (`RelayFolds`). Swift: `Feed/Relay.swift`; web:
  `feed/Relay.tsx` (a native `details`).
- **Presence** (design system 63). Nothing in the apps spins and nothing says "Thinking". What an agent is doing is
  three dots in a soft capsule at the end of its turn, the same height and place in every state, so the feed never
  moves. Thinking is the dots alone, lifting one after another. Words join them only when they say something the dots
  cannot: the running step where the feed draws no tool rows ("Run the checkout tests"), "To Fix currency" with the
  dots drifting while a message is on its way, and after 30 s without output the computer and the time beside dots
  that breathe. A feed that stops on an open question ends on "Waiting for you", the one bubble that takes the
  accent. Reconnecting is rings that fill in turn. The same dots, smaller, mark work everywhere else: a project's
  avatar and sidebar row, a running tool row, a card with no screen yet, a busy button. They hold still under
  Reduce Motion. Apple: `PresenceBubble` and `Dots` in `Shared/Sources/DesignSystem/Presence.swift`, placed by
  `ActivityLine` and `WaitingBubble` (`Feed/Activity.swift`). Web: `Presence` and `Dots` in `@app/ui`
  (`styles/presence.css`), placed by `feed/Tail.tsx`.
- **Chat text sits close.** A message is read like a message, not a page: on iPhone chat text is one size, 21
  with 2 between lines (`Theme.chatSize`; on the Mac it draws at 17 with 4 between lines, and the desktop web
  layout is 17/24 too): the coordinator's and an agent's words, your message and
  the composer. Code in a line is Geist Mono three points under the words around it (two on the Mac), so it stands
  no taller than them.
- **Your message is the accent.** Your bubble is the accent with its ink words (white with dark words in dark,
  near-black with white words in light, or the accent you picked), on iPhone, Mac and web; a quoted reply in it is
  the ink at 85%.
- **No daily brief.** The broker posts none, Settings has no row for it and a chat draws none: a `brief.posted`
  event in an old chat's history is skipped. The wire keeps the event and the two settings fields so old history
  and old apps still read.
- **The accent** (`Theme.accent` with `Theme.onAccent` on it; `--accent` and `--on-accent`) colors what waits for you
  (the needs-you tag, counts, the jump capsule, the agenda block) and the one main action: the main button of a
  screen or sheet (`.pillPrimaryLarge`, `.btnl.pri`, `.mbtn.pri`), Send when there is something to send, and the
  recommended row of a question until it is answered. It is never a confirmation's Allow, a state, a toggle, a small
  or second button, or anything destructive. Default is white in dark and near-black in light; Mint, Sage, Rose and
  Sand are the only other choices.
- **Appearance** is a group under Text size in the Account sheet (`Features/Settings/AppearanceRows.swift`), in the
  Mac's Settings window, and in the web's Settings (General, and the phone Settings page;
  `features/settings/Appearance.tsx`): System, Dark or Light in a segmented control (System by default), then five
  swatches. A choice applies at once with a 0.2 s cross-fade and moves nothing.
- **Kept on the device, like Text size.** The Apple apps keep `appearance` and `accent` in `UserDefaults` (the App
  Group on iPhone and iPad, so the widgets and the Live Activity read the accent; they follow the system's mode). The
  web keeps them in `localStorage`, and a script in `index.html` puts them on `<html>` before the first paint.
  Nothing is sent to the broker, nothing is in the contract, and nothing is shared between people, workspaces or
  devices.
- **Always dark:** Full Screen and Control on its side (`.alwaysDark()`), because a desktop picture is content.
- **Checks.** `tools/lint/colors.mjs` (lane `colors` of `mise run lint`) keeps the token table's contrast in both
  modes (text 12 to 1 and text-2 4.5 to 1 on the three grounds; every accent 5 to 1 on the page and its label 5.7 to
  1 on it) and refuses a hex value, `rgb(...)`, `.white`, `.black` or `Color(red:)` outside `Theme.swift`,
  `Palette.swift`, `theme.css` and generated files. SwiftLint's `theme_colors_only` says the same on the Mac.
  `e2e/apple/Tests/Appearance` and `e2e/web/tests/appearance.spec.ts` check that a change moves no frame and is kept,
  and take the review pictures in dark and light.
