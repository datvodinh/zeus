# Performance

How fast the paths people wait on are, how they are measured, and what a change did to them. The numbers are from
the Linux server (Core i5-14600K, NVMe, Postgres 18 in Docker with `synchronous_commit=on`), the real binaries, and
fake agents that answer at once, so they show what the system itself adds. A real model's own wait comes on top.

## Measure

Only when the owner asks for numbers: no change and no release runs these tests by itself.

```sh
mise run perf                                  # every speed test, one PERF line per number
cd e2e/go && PERF=1 go test -count=1 -v -run TestSpeedIngest ./perf    # one of them
PERF_EVENTS=100000 PERF=1 go test -count=1 -v -run TestSpeedOpenLongThread ./perf
```

The tests are `e2e/go/perf`. They are skipped unless `PERF=1`, so `mise run e2e:go` passes over them. Run them twice
and compare medians: a busy machine moves the small numbers by 10 to 30 percent.

| Test | What it times |
| --- | --- |
| `TestSpeedOpenLongThread` | A new device opening a long thread: `subscribe` from seq 0 until the answer, over a seeded thread (default 20,064 events: streamed thoughts and answers, tool calls with output). `open_thread.fold_print` is a fingerprint of the folded result; a change to replay must leave it the same |
| `TestSpeedIngest` | The project taking in an agent's live output as its computer sends it: one line of its journal per call (a streaming reply) and 200 per call (a burst) |
| `TestSpeedChatSend` | Your message: `chat.send` until it is back on the chat stream |
| `TestSpeedFirstWords` | Your message until the coordinator's first words: the wake, the text streaming back. Of its ten messages only the first starts the host's program |
| `TestSpeedStartThread` | Your message until the thread exists, and until its agent's first words on a paired machine |
| `TestSpeedStartup` | The broker from start until `/v1/health` answers, on a migrated database |

The iPhone app has one speed test, `e2e/apple/Tests/Speed/ScrollSpeedTests.swift`: the app's CPU use over the same
eight fast swipes through a chat of eighty messages, three times over. It measures only when it is asked for by name,
on the `xcode-27` runner's simulator:

```sh
gh workflow run apple.yml --ref <branch> -f only=AppUITests/ScrollSpeedTests
```

The numbers are the `measured [...]` lines of the run's log. Instructions retired is the steady one (it moved by
about 1 percent between repeats); CPU time and cycles move with what else the Mac is doing. The simulator reports no
dropped frames, so this shows how much work a scroll costs, not how it feels: the phone is the last check.

## Numbers

Baseline, `main` at `bc73ffa` (2026-11-30), medians of two runs. The small numbers depend on what else the server
is doing: an earlier round the same day gave 3.5 ms for one event and 6.3 ms for a chat message.

| Path | Baseline |
| --- | --- |
| Open a 20,064-event thread | 371 ms (20,064 events, 5.2 MB sent for 2,128 items on screen) |
| Open a 100,056-event thread | 1,855 ms (26.1 MB sent) |
| Take in one event | 1.8 ms (p95 3.3 ms) |
| Take in a burst of 200 events | 41 ms (5,000 events/s) |
| Send a chat message | 2.5 ms (p95 3.9 ms) |
| First words of a reply | 32 ms |
| Start a thread | 41 ms to the thread, 133 ms to its first words |
| Broker start | 52 ms |
| Web app, first load | 1,902,651 bytes of HTML, JS, CSS and wasm, uncompressed; nothing cached between visits |

## Web app download (2026-11-30)

The web build is served gzipped and the browser keeps the hashed files ([apps.md](../product/apps.md#web-app)) (measured when the broker served the build itself, by the same rules).
The page, the app's JS and CSS, the core's wasm and the live-screen chunk, as a browser asks for them:

| | Before | After |
| --- | --- | --- |
| First visit | 1,906,720 bytes | 493,679 bytes (3.9x less) |
| Later visits, same build | 1,906,720 bytes asked for again, each answered `304` after a round trip | the 468-byte page is checked; nothing else is asked for |

Brotli would take about another 90 kB off the first visit; it needs a compressor the Go standard library does not
have, so it is not used.

## Where the time is

- The system's own share of a turn is small: about 30 to 45 ms before a reply's first words and under 200 ms before a new
  thread's. What you wait for in practice is the model, and the harness CLI where it has to start: for a new thread, and
  for your first message to a coordinator after a while. Between your messages its program stays open
  ([agents/coordinator.md](../product/agents/coordinator.md#wakes)).
- A single write (one event, one chat message) is one Postgres commit with a disk flush: 2 to 6 ms. Turning the flush
  off would make it sub-millisecond and lose the last moments of a stream in a crash; it stays on.
- Opening a thread costs about 18 µs per stored event, and a stream stores every delta of every streamed message
  until retention compacts it after 30 days ([infrastructure/protocol.md](../product/infrastructure/protocol.md#streams)).

## Changes

### Event log: one statement per append, folded replay (2026-11-30)

`eventlog.AppendMany` writes a batch in one statement instead of two round trips per event, and a `subscribe`
replay is folded ([infrastructure/protocol.md](../product/infrastructure/protocol.md#streams)). Same server, same day, medians of two runs:

| Path | Before | After | |
| --- | --- | --- | --- |
| Take in a burst of 200 events | 41 ms (5,000 events/s) | 6.6 ms (31,000 events/s) | 6x |
| Open a 20,064-event thread | 371 ms, 20,064 events, 5.2 MB | 123 ms, 3,958 events, 2.1 MB | 3x |
| Open a 100,056-event thread | 1,855 ms, 26.1 MB | 532 ms, 19,742 events, 10.6 MB | 3.5x |
| Take in one event, send a chat message | 1.8 ms, 2.5 ms | 1.5 ms, 2.3 ms | within noise |

The folded result is the same (`open_thread.fold_print` `9791fe7c5d4ddcce` before and after, `ecfbd281488df8bb` at
100,056 events). How much a replay shrinks depends on the thread: streamed text that was later sent whole and items
that changed state many times shrink the most, a thread of one-off events not at all. What is left of the time is
reading the rows and each side encoding and decoding one frame per event.

### iPhone chat feed: less work per scroll frame (2026-11-30)

Three things in the feed (`apps/apple/App/Sources/Feed`) cost work on every scroll that drew nothing new:

- Every message kept its place on screen in view state for the hold menu, so each one on screen was written to and
  drawn again on every frame. The place now sits in a box that nothing draws from (`Holdable`).
- Inline markdown was parsed every time a row was drawn or came back on screen. It is parsed once per text
  (`InlineMarkdown`), and prose without a thread tag no longer follows the project's threads.
- Every post was laid out twice, once hidden, to decide whether it needs "More". There is no More now: a post is
  whole and laid out once.

`ScrollSpeedTests` on the `xcode-27` runner's simulator, before and after, three repeats each:

| | Before | After | |
| --- | --- | --- | --- |
| Instructions retired by the app | 14.55 billion | 13.48 billion | 7% less |
| CPU time of the app | 3.19 s | 2.97 s | 7% less |

A fourth cost sat under the feed, in the client (`ClientKit`): every time the chat was drawn the core folded the
whole chat stream again and copied it out, and every thread post or tagged reply that scrolled on screen asked the
core for the project's whole thread list. That work grows with the chat and with the number of threads, so a long
project paid most. The client now keeps the chat, thread and thread-list views it last got. How it builds them is
[below](#the-apple-apps-do-not-wait-for-the-core-2026-12-25).

The cost that grew with the chat was in the feed's stack. Each row of the feed drew none, one or two views (a time
mark, a folded run of notes, a row that shows nothing), so to place the rows on screen the lazy stack walked every
row before them, on every frame, copying each one. A profile of the app scrolling at the end of a 2,000-item chat
showed that walk (`ForEachState.forEachItem` under `LazyStack.place`) and the copies of `FeedRow` at the top. The
feed now builds a list of entries (`FeedEntry`): each is one view and holds only its id and place, and rows that
draw nothing are left out before the stack sees them.

The same swipes at the end of a chat of 2,000 items (`testScrollingAVeryLongChatCPU`), before and after that change:

| | Before | After | |
| --- | --- | --- | --- |
| Instructions retired by the app | 26.61 billion | 13.15 billion | 51% less |
| CPU time of the app | 3.71 s | 3.38 s | 9% less |

After it the long chat costs what the 80-message chat costs (13.16 billion instructions): the work no longer grows
with the chat. Keeping the core's views changed nothing these tests can see.

A feed of up to 24 rows is laid out whole (`FeedLaying`). A lazy stack places the rows it has not drawn by a guess from
the ones it has, and a thread of a few rows of very different heights opened on an empty stretch. A longer feed is one
lazy stack, its end included. Two other ways were built and measured on a MacBook, going up a chat of 90 messages from
its end in 90 equal steps right after a start, and both are gone again:

| | Steps in which the page moved by itself | A message that comes while you read further up |
| --- | --- | --- |
| One lazy stack | 0 | moves nothing |
| The last screens laid out whole, the older rows lazy: SwiftUI guesses the height anew in lumps | 5, by up to 180 points | moves the text |
| A layout of our own that knows every row's height | 57 | |

For the 80-message chat alone it was a small gain: in this test the feed was already drawn lazily and the app used about 15 percent of one core while
scrolling. Not changed, and the next place to look: while a reply streams, its whole text is laid out again on every
frame to pulse the dot at its end (`StreamingText`), and the activity line animates the same way.

### The Apple apps do not wait for the core (2026-12-25)

Two things held up the main thread of the iPhone, iPad and Mac apps for longer the more they had folded, and no test
world is large enough to show it:

- The disk cache was written two seconds after every change, and the core was locked while it became JSON. A page that
  asked for a view in that time stood still until it was done. A snapshot now shares the core's events (`Core::keep`)
  and becomes text after the lock is let go. It is written at most every 15 seconds while things change, and at once
  when the app leaves.
- Every change built the chat or thread on screen again on the main thread. The client now builds what a page has read
  beside it and tells the page once it is there (`Reads`). A page builds a view itself only the first time it asks.
  Changes are gathered for 30 ms, or for twice as long as the last build took.

Measured on the development server through the Swift binding, release build, with messages of 115 to 575 characters. The
phone writes the cache on its slow cores, where the old wait was several times longer:

| The app holds | | Before | After |
| --- | --- | --- | --- |
| 33,000 events: 6 projects of 1,000 messages, 30 threads each | A page that asks while the cache is written waits | 121 ms | 0 |
| | Writing the cache (8.4 MB) | 118 ms every 2 s | 10 ms every 15 s |
| | Reading it at launch | 44 ms | 29 ms |
| | The main thread's work for a change in a chat | 8.5 ms | 0.5 ms |
| 112,000 events: 8 projects of 2,000 messages, 60 threads each | A page that asks while the cache is written waits | 469 ms | 0 |
| | Writing the cache (27 MB) | 403 ms every 2 s | 33 ms every 15 s |
| | Reading it at launch | 111 ms | 94 ms |
| | The main thread's work for a change in a chat | 14 ms | 1 ms |

In a browser the core runs on the page's own thread, and every draw of the chat folded it again: 4 to 7 ms with 1,000
messages, 16 ms with 2,000. `@app/client` keeps each view until the core takes something new, so only a change costs that.

### The Mac's conversation passes under the pointer for nothing (2026-12-25)

The conversation on the Mac scrolled visibly less smoothly than other apps on the same display. Measured on a MacBook
with a 120 Hz display: optimized builds, a chat of 90 messages in a window of 1,512 by 949 points, the same synthetic
wheel for every app, 9 s a run, the app in the background so that nobody's work is disturbed. Only the time in which
the page moves counts (gaps over 100 ms are left out), and a frame is late after 12.5 ms:

| | Frames a second | Late frames | The longest 5% of the gaps | Processor while scrolling |
| --- | --- | --- | --- | --- |
| 1.30.0 | 72 | 36 to 46% | 32 ms | 52% |
| Now | 90 | 18% | 20 ms | 32% |
| A plain SwiftUI list of 90 rows, for comparison | 92 | 15% | | 9% |
| The same rows in AppKit's own scroll view | 92 | 17% | | 6% |
| Claude's desktop app, a page in Chromium | 99 | | 17 ms | 38% |

At rest the app used 15% of a processor for Mochi in motion and uses none now, since Core Animation plays it. What had
cost the frames:

- **What came for a message under the pointer.** The page moves under a pointer that rests, so every message that
  passed it built its row of buttons, with menus and glass, and threw it away again. That was the largest part, about
  20 points of the processor. The buttons and the selection of a message's words come now once the pointer has rested
  on it and the page stands (`Pointed`, `Selects`).
- **Text that can be selected** is a view of AppKit's own for each text, with areas for the cursor that the window
  goes through on every frame.
- **Gradients.** A card's edge was a gradient stroke, which the processor draws. It is a plain stroke now, with a mask
  for the light on its upper edge.
- **What a message says was read again each time it came on screen**, on the iPhone and the iPad too. A pattern written
  in a computed property or inside a function is built anew on every use: a line with two links took 1.4 ms and takes
  0.08 ms, a long answer with a list, a table and code 3 ms and now 0.5 ms (both on a Linux server under load). The
  patterns are built once (`Names`, `MarkdownParse`), and the finished words of the last 2,048 lines are kept
  (`InlineWords`, `Recent`). Before, all of them went once 512 were there.

Leaving out single parts of what is left (the way rows ride up, the menus, the anchors, the glass, the shadows, all
that answers the pointer) added no frames, and neither did a list of AppKit's own, so the conversation stays a SwiftUI
list, and a lazy one: a stack that lays every row out at once was slower (55% of the processor). GitHub's Macs draw too
few frames for such a measurement; what they can tell is how much of the main thread a scroll takes (`sample`).

A chat of 60 messages, half of them answers of 1,100 to 1,900 characters with lists, tables and code, on the same MacBook:

| | Frames a second | Late frames | The longest 5% of the gaps | Processor while scrolling |
| --- | --- | --- | --- | --- |
| 1.30.0 | 64 | 46% | 40 ms | 49% |
| Now | 88 | 18% | 23 ms | 34% |

### The Mac's chats beside Claude's (2026-12-27)

The table above was measured with the app in the background, where nothing answers the pointer. In front, with the
pointer over the chat, 1.31.0 fell far behind. The same MacBook with a display of 120 frames a second, the same window
and chats, the same synthetic wheel, the apps in turns with a fresh start each time, three rounds:

| Single swipes with their glide | Frames a second | Late frames | Processor while scrolling | The window server's |
| --- | --- | --- | --- | --- |
| 1.31.0 | 55 | 81 to 83% | 55% | 43% |
| Now | 101 | 6 to 8% | 28% | 56% |
| Claude's desktop app | 99 | 10% | 39% | 50% |

These frames were counted in a recording of the screen, and the recording takes its own part of every frame. This is
what the display showed without one, as Instruments' Animation Hitches lists it:

| | Pictures a second | Late | The window server's work for one | The graphics chip's |
| --- | --- | --- | --- | --- |
| Five swipes in a row, now | 116 | 3 to 4% | 1.9 ms | 1.2 ms |
| Claude's desktop app | 118 | 1 to 2% | 2.5 ms | 2.2 ms |
| Slow drags, now | 116 | 1 to 10% | 2.4 ms | 1.4 ms |
| Claude's desktop app | 117 | 0 to 4% | 2.5 ms | 2.2 ms |

| From the press of a project's row to its whole chat | 1.31.0 | Now | Claude's desktop app |
| --- | --- | --- | --- |
| One you were in lately | 370 to 438 ms, after you let go | 56 ms | 67 ms |
| With its list of threads beside it | | 68 ms | |
| With a thread beside it | 490 ms | 77 ms | |
| Its first time after a start | | 95 ms to its words, 383 ms until all stands | 400 to 600 ms |

What had cost the frames, the largest first:

- **The pointer's picture.** With pointer colors of your own macOS 27 draws it anew each time it is set, and AppKit and
  SwiftUI set it for every step of a page under it: a third of the main thread's time. It is set only when it changes
  now, and not while a page moves (`MacPointer`, `PointerRest`).
- **AppKit's half rate.** Once a page glides slower than 3 points a frame, AppKit asks its display link for 60 frames a
  second, half a second before the page rests. A link of our own at the full rate changes nothing, since each link has
  its own. So the wish itself is changed while a page moves (`MacPageRate`, `PageRate`).
- **What lies under the pointer** was looked up three times for each step, a quarter of the work. A page that moves lets
  nothing be found on it (`Quiet`).
- **A card's edge** was a line over it with a mask, and each card was cut round. The edge is a shape under the fill now,
  and a card of words is not cut (`Card`).
- **Buttons in rows.** Each of SwiftUI's own buttons that comes into view makes the window go through its toolbar, its
  menus and the menu bar, 4 ms each time. A row has light buttons, which leave that out (`Light`). A page that scrolls by
  itself went from 112 to 118 frames a second, and swipes take 31% of the processor and not 38%.

What had cost the time to a chat:

- **All of it was built again.** The last nine chats stay as they were, each in a view of its own that leaves the window
  (`KeptPages`), and so do the last nine threads in the pane. It takes memory, which was the choice: speed first.
- **What a page reads** was thrown away when anything changed anywhere, also what had not changed (`Reads`). It stays now
  until a stream that tells of it has changed. `ViewKey.isOld` names those streams for each view, and one that is missing
  there leaves a page as it was.
- **What stands around a thread in the pane** was made anew on each switch, its bar above all, and the page was laid out
  twice: 80 ms. It is one view for the threads of all projects now (`PanePages`).
- **What a thread says in one line** was worked out from all of its last message, for every thread of the project at each
  change of its chat, 0.1 to 2 ms each. Now it is worked out only where it is shown, and 2 to 20 times as fast
  (`Preview`, `ThreadIs`). In a project with many threads every app gains by it.
- **The whole window was drawn again**, because its root read which project is open. Only the parts that show it do now.
  Every row of a thread read where you are too, and all of them were drawn again wherever you went (`ThreadRow`).
- **The page was gone through once more** half a second after it opened, 16 to 20 ms: its rows look then where they are,
  and a value of the environment told them so, which every view of the page is looked through for (`Looks`). And a
  project's list of files was drawn and written to disk again, 8 ms, though nothing in it had changed: the broker gave it
  in another order each time (`inOrder`). Both cost every app.
- **The row waited for the button to come up.** It opens as you press.
- **The first chat was built twice** as the app started, because SwiftUI makes the window's columns twice then. What is
  kept stands above them now (`AllKept`).

What did not help:

- Leaving out any single part of a row.
- Shifting the page ourselves by what each event of the wheel says. It gave 101 frames a second and moved the page twice
  in the same frame, because AppKit's own glide goes on.
- Keeping every row of a chat built. A page that scrolls by itself is more even then, but real swipes fell to 78 frames a
  second with twice the processor, and a long chat takes half a second to open.
- Something invisible that moves beside the page, or a display link of our own, so that the display never slows down. It
  shows more pictures then, but no more of them with a step of the page in it. `hitches-updates` tells the two apart: it
  names the picture of each update of the app.

For the next measurement:

- In front, the pointer over the page, with the pointer colors of whoever complains.
- Count what the display showed, without a recording of the screen: `xctrace record --template 'Animation Hitches'`, then
  `xctrace export` of `hitches-frame-lifetimes`, whose ends are the pictures, and of `hitches-renders` and `hitches-gpu`
  for what they cost. In a recording of the screen this app was 4 frames a second behind Claude's in swipes and 17 in a
  slow drag. Without one it is 2 and 1.
- Nothing may read the app's accessibility tree before: SwiftUI keeps it up to date from then on, which costs 4 frames a
  second and 9 points of the processor.
- A wheel whose events come from a program is sent a little before or after a frame. About every twelfth frame is late
  for that alone, in every app.
- The last points of a glide move the page by less than one pixel a frame, so no app draws all frames there.

### The columns follow the edge you drag (2026-12-27)

A step of the sidebar's edge or of the pane's gives every page beside it a new width. On the MacBook of the section
above one step took 24 to 41 ms with a long chat and a thread open, the main thread busy all the time. This is what the
display showed, counted as above without a recording of the screen, while the edge went back and forth by 2 points a step,
120 steps a second:

| Pictures a second | 1.31.0 | Now | Claude's desktop app |
| --- | --- | --- | --- |
| The sidebar's edge | 58 | 118 | 77 to 83 |
| The same with a thread beside the chat | 19 | 79 | 52 to 55 |
| The pane's edge | 30 | 74 | 68 |
| The window's own edge, counted in the messages | 43 | 68 | 42 |
| A column opens or closes | 56 to 75 | 93 to 115 | It is there at once |

What a step had cost, the largest first:

- **The pages were laid out two and three times.** The split view lays its columns out as the pointer moves. The pane's
  width was worked out from the sidebar's, which is known only after that, so all of it was laid out again as the window
  was drawn. The page and the pane are placed in one pass now, by what the two have together (`Beside`).
- **A wide chat was laid out for nothing.** No chat has anything outside its middle 776 points (`FeedStand.widest`), so
  while the page is wider it only moves, and is laid out once when the edge has rested for 150 ms (`Room` on a Mac). On an
  iPad it keeps the width of the window, and its neighbors lie over it (`PageRoom`).
- **The lists of threads of other projects.** The pane kept those you had been in, hidden but in the window. SwiftUI places
  what is hidden like all else, so each project you had opened made every step longer. They leave the window now, like the
  chats (`MacOverview`).
- **The line around a panel** has more than one color, which Core Graphics paints on the processor, as large as the
  whole panel and again at each new size. It is now what shows of one fill under another (`PanelBack`).
- **The window's toolbar.** The bar over the pane was one item of it, and AppKit lays out all of the toolbar for an item of
  another width. Each column draws its own bar now, and the toolbar has nothing in it (`DeskBar`).
- **Words that can be selected.** SwiftUI lays an AppKit view over each text for that, which lays out the words a second
  time. It was so for every row the pointer had ever been on, and always for the note over a thread and for a step you had
  opened. Now it is what lies under the pointer, until a second after, and what was pressed last (`Pointed`).
- **How small the feed could be.** The box under it asks that before it takes its own room, and the answer took a layout
  of every row. A layout around the feed answers without asking the rows (`.steady()`).
- **The list of threads under an open thread** was laid out with it, though nobody sees it there. It keeps its width
  (`KeepsWidth`). A layout that keeps something in its cache has to answer `explicitAlignment` itself: SwiftUI's own
  answer places the content in a room of whatever size it was asked about, often 0, and with the same cache.
- **How fast everything moves.** SwiftUI follows the speed of all that a gesture changes, so that an animation could go
  on with it. That was 0.5 ms of a step, and 2.4 ms of every frame for seconds after you had let go. Nothing goes on
  here, so a step switches it off (`tracksVelocity` in `ColumnEdge`).
- **The pointer.** Its picture was drawn anew and what lies under it was looked up at each step. A button that is held
  down draws no pointer it has drawn already (`PointerRest`), and nothing is found on the pages while an edge moves
  (`Edges`, `NotFound`).
- **How wide the pane is** was a value of the environment, which every view in the pane is looked through for. It is an
  object now, and only the bar over the pane reads it (`PaneRoom`).
- **The width was written to the settings** at each step, and each write has every view that reads one looked at. It is
  written once, 0.3 s after the last step (`MacColumnPin`).
- **That a chat holds on to its end** while its width changes was a state of the page, so each step went through the
  page once more. It is none now (`FeedStand.holds`).

What did not help: letting a chat and the thread beside it take turns, one at this step and the other at the next. The
display showed 74 new pictures a second in place of 63, but each of the two pages had a new one in only 37 of them, and
the messages are what you look at.

The web app had two causes of its own. Each step rendered the window again and with it both pages, and the two widths were
handed down to every element, so all of them were styled anew. A step writes only the two widths now, and only the columns
take them (`MacShell`, `frame.css`). In Chromium on the Linux server, a chat with 30 long answers beside an open thread:

| Main thread for a step | Before | Now |
| --- | --- | --- |
| The sidebar's edge | 12.7 ms | 5.4 ms |
| The pane's edge | 13.2 ms | 8.2 ms |

### The durable core (2026-12-25)

Each step of an agent is on disk before anything acts on it: what is said to it in the journal, the order to its program,
the lines that come back. On the way to the first words that is a few disk flushes more than before, and none of it grows
with the thread. The two cores of 1.30.0 on the same server, before the old one was deleted, as medians while the disk had
little else to do (a chat message took 3 ms):

| Path | Old core | Durable core |
| --- | --- | --- |
| First words of a reply | 14 ms | 16 to 17 ms |
| Start a thread, to the thread | 17 ms | 23 ms |
| Start a thread, to its first words | 81 ms | 90 to 98 ms |
| Open a 20,064-event thread | 97 to 109 ms | 96 to 100 ms, with the same `open_thread.fold_print` |

With a busy disk (a chat message took 10 ms) both cores took two to three times as long, and a new thread's first words
came after 125 to 320 ms on either.

What it saves is not in this table, because the harness of these tests starts at once. A coordinator's program is not
started again for each message, and a thread's agent begins before its folder is there: behind a slow line after 3.2 s, and
not after 23.4 s (`TestAThreadStartsAtOnce`).

