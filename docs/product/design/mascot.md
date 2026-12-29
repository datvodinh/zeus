# Mochi

Mochi is the cat of the product: a head of clear liquid glass with pixel eyes and no mouth. Each project has its own
Mochi in one color with a hat, and you have one that is clear and bare. It is the only thing in the apps that has a
color, and the only thing that says what is going on. The artwork is not part of the code's license (`NOTICE`).

## What it says

A mood is said with the eyes alone: no mouth, no sparkles, no signs around the head. The eyes are one flat color, white
in dark and near-black in light.

| Mood | When |
| --- | --- |
| `ready` | Nothing to do: it looks around |
| `hello` | A first meeting: the sign-in page, a new project, a new thread |
| `think`, `read`, `search`, `write`, `work`, `screen` | An agent works, by what it does right now |
| `ship` | Something is on its way out: a push, a message to a thread |
| `queue` | An agent at work waits for something that is not you |
| `ask` | It waits for your answer |
| `listen` | You dictate while it works; GitHub or another provider has the word at sign-in |
| `done`, `thanks` | A turn ended well, you are signed in; you answered |
| `error` | Something failed, also a sign-in |
| `offline` | Its machine or the network is away |
| `sleep` | Nothing waits, nothing runs |

- **Work is a mood and a tool.** What an agent does is one of nine kinds, each with a mood, a tool in the hand and a
  word: thinking, reading (books), searching (magnifier), running a command (laptop), writing (pencil), using an app
  (controller), using a tool (wrench), sending, waiting (mug). The kind comes from the tool the agent calls, else from
  the first word of its own sentence (`components/glass/work.ts`, `Mochi/Work.swift`).
- **Color never means a state.** It says which project.
- **Asleep it keeps its shape.** The body settles a little and breathes slowly, the hat goes with it, and the eyes are
  two thin, calm lines.
- **A head without a mood is still.** It costs nothing. One with a mood moves at its own slow pace, stops off screen
  and in the background, and when the mood goes it finishes and comes to rest. Under Reduce Motion it holds the mood's
  picture.

## Where it stands

A small head sits a little below the middle of its place, so its ears and a tall hat have room. `large` draws it bigger
with its item beside it.

| Place | Mood | Size: phone, pointer desk |
| --- | --- | --- |
| A project's row, search | `ask` while a question is open, `work` while anything runs, else none | 62 and 24, 38 and 24 |
| The title of a chat | The same | 32, 26 |
| "You": the four pages, the foot of the strip of icons | None, clear | 34, 28 |
| The last line of a conversation | Only while an agent works: what the work does, with the tool in its hand | 40, 34 |
| A thread's row in a list | Only while it works: what it does. Else the time, and on a phone a plain bubble in front in a project's Threads | 28 in front in a project's Threads, 32 at the end on a machine's page; 25 and 26 at the end |
| The step in hand of a plan | Only while the thread works: what it does. Else a plain mark | 30, 24 |
| A question's first line, an Inbox row | None | 26 and 44, 26 and 38 |
| An empty page, a page that failed | What fits: `sleep`, `search`, `offline`, `error` | 128 to 150 |
| The sign-in page | `hello`, `listen`, `done`, `error`, by how far you are; it follows the pointer | 270, 210 |
| The first run after it | `hello`, `offline`, by the step; it follows the pointer | 270, 250 |
| A machine without a picture | Clear, whole tile high; `offline` when it is off, `ask` when it wants to join | |
| Lock Screen, Dynamic Island, widgets | The mood of the thread it shows | 42 and 24 to 46 |
| The menu bar | A one-color glyph, a second one while something waits | 18 |
| The app icon, the browser's tab | The clear head on `#232326` | |

Lists show the hat and the color. The item shows only where Mochi is large.

**Beside a conversation Mochi means work.** At the end of a chat, in a thread's row and in a plan it comes when an agent
starts and leaves when it stops. A thread that waits for you, is paused, failed or is done says so in words alone. A
project's face, an empty page and a first meeting have theirs all the time.

## A project's look

A look is a hat, a color and an item to keep, picked in the project's settings (Appearance). The wire carries
`<hat>.<color>` or `<hat>.<color>.<item>` ([contract](../interaction-contract.md), section 18).

- **22 hats**, `classic` being none; **six colors**: honey, coral, rose, grape, sky, mint; **14 items**, or none.
  Names and the place of each on the head are in `design/avatars.json`, the colors in `design/tokens.json`
  (`native.project`).
- The broker gives a new project a hat no other project wears, in the color and with the item the fewest have, so two
  projects are told apart at a glance. `classic` and `santa` are only ever picked by a person.
- A color is strong at the edge of the glass and leaves the middle clear.
- Shades and goggles sit on the forehead: the eyes are never covered.

## Files

| What | Where |
| --- | --- |
| Hats, colors, items, how a head is drawn | `design/avatars.json`; `mise run gen` writes `looks.gen.ts` and `places.gen.ts` for the web, `Look.gen.swift` and `Places.gen.swift` for Swift, and the broker's list |
| The pictures: seven bodies, 21 hats, 14 items, in dark and light, two sizes each (`-s` is the small one) | `apps/pwa/app/src/assets/glass`, `apps/apple/Shared/Sources/Mochi/Pictures` |
| The head on the web: eyes, moods, pace | `apps/pwa/app/src/components/glass`; the component is `Face` |
| The head on Apple | `apps/apple/Shared/Sources/Mochi`; the view is `Face`, for a widget `GlassFace` |
| The app icon, the menu bar's glyphs | `apps/apple/App/Resources/Assets.xcassets`: `AppIcon`, `MenuBar` |

The eyes and the movement are drawn by code from the same moods on the web and in Swift; the body, the hats and the
items are pictures. Both sides draw the eyes on whole pixels.

## How it moves

- **On the web** one clock draws every head that is on screen into its own canvas (`clock.ts`, `draw.ts`).
- **On Apple** the system plays it. A head is up to nine small pictures on top of each other (the body, the eyes, the
  hat, the item, their glow and shade), drawn once, away from the main thread, and kept (`Drawn/Pictures.swift`).
  `Moves/Film.swift` works out where each is in every frame of a mood's loop, and `Stage.swift` hands that to Core
  Animation. From then on the app does
  nothing: a head that moves costs its process no time, in a list as on an empty page. Every mood is a loop of 1 to 7
  seconds whose waves are whole, so it ends where it began. A change of mood is a take of its own that leads into the
  next loop (`Moves/Take.swift`).
- **A widget** gets one still picture (`GlassFace`).
- With `E2E_CALM=1` a head holds its mood's picture, as under Reduce Motion: XCUITest waits for every movement to end
  before each touch.
