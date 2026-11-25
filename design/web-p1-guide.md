# Web app P1: UI guide (from the UI thread, canvas v28)

## 1. Layout and reference
- Web/Tauri at 700 px and wider: copy the Mac boards (D*.dc.html) and `design/native-sidebar-spec.md` v2.1. The sidebar is flat: a toggle at the top right, then actions with icons (New Project, Search, Inbox with its badge, Machines, Agents, Credentials), then "Projects" with one row per project (its Lucide icon in its palette color from `projectLook()` in `@app/ui`, the name, and a small spinner while `activeThreads > 0`), then the account row pinned at the bottom whose menu holds Settings, Machines and Sign Out. No sub-items, counts or thread list. A project's Chat, Threads, Schedules and Library are a segmented control centered in the toolbar (`ProjectTabs` in `apps/client/src/kit.tsx`); the toolbar title is the project name. Threads and Library add a filter menu and search, Schedules a + and search. Shortcuts (Ctrl on Windows and Linux): ⌘N New Project, ⌘K Search, ⌘1–⌘4 the project tabs, ⌃⌘S (Ctrl+Shift+S) the sidebar; browsers keep some of these, the Tauri app gets all. Content area is list + detail (Inbox, Machines, Agents, Credentials, Schedules), or chat with an inspector (project chat and thread).
- Below 700 px: the iPhone layout (P*.dc.html). Tabs are Projects, Inbox and Library, plus search. Settings opens from the avatar. Add flows open as bottom sheets.
- Use window chrome from the platform, never the drawn macOS traffic lights or menu bar.
- Final reference: only the top-level files in /mnt/project-files/zeus/canvas/ (canvas.json, *.dc.html, native.css). Anything in v0.x/ or archive-pre-v0.6/ is old and wrong; current boards are exactly the 81 listed in canvas.json. Generators: canvas-gen/ios.py, mac.py and nat.py.

## 2. Tokens
- native.css is the source; there is no newer list. Dark first; light comes later.
- Background: bg #161618 · bg2 #232326 · bg3 #2f2f33 · bg4 #3d3d42
- Mac only: desk #2a2a2d · inspector #1d1d20 · code block #1e1e21
- Text: l1 #fff · l2 rgb(235 235 245/60%) · l3 30% · l4 18%
- Separator: rgb(84 84 88/55%)
- Red for deny and errors only. White is the primary button and the needs-you inversion.
- No borders, no gradients, no pure black.
- Fonts: system UI (SF / Inter fallback) for text; mono for commands.
- Radii: iOS group 26, card ~20, Mac group 14, buttons pill-shaped.
- Glass (backdrop blur) only on chrome: toolbar groups, tab bar, floating sidebar.

## 3. P1 screens and boards (Mac board / iPhone board)
| Screen | Boards | Must not miss |
|---|---|---|
| Sign in | DWelcome, DSignIn / PWelcome, PSignIn | Apple, GitHub, Email |
| Connect AI | DConnect / PConnect | Subscriptions first (Claude token; ChatGPT is per machine). API key is a skippable fallback. GitHub. No Google sign-in |
| Pair a computer | DPair / PPair | One command with its code, a waiting spinner, Pair Later |
| New project + first chat | DNewProject, DFirstChat / PNewProject, PFirstChat | — |
| Project chat | DChat, DChatSent / PChat, PChatSent | See note A |
| Threads | DThreads / PThreads | Card grid with live faces, state, "Scheduled · daily 8 AM" label |
| Thread | DThread, DThreadWork, DSubagent, DTakeover / PThread, PThreadWork, PSubagent, PTakeover, PDetails | See note B |
| Inbox | DApprovals, DApprovalDetail, DApprovalDev, DRule, DApproved, DScheduleApproval / P equivalents | See note C |
| Settings | DSettings, DComputers…DAddDone, DAgents…DAgentSaved, DCredentials…DCredSaved / PSettings, PComputers…, PAgents…, PCredentials… | See note D |

Notes for the rows above:
- **A. Project chat:** morning brief pinned (with usage and digest lines); inline thread cards with a live thumbnail; question chips answer inline; read-only approval pointer that links to the Inbox; quiet lines (moves, host switch); failure line with a Log chip; composer.
- **B. Thread:**
  - Checklist pin.
  - Collapsed tool calls that expand to a diff or terminal.
  - Live screen in the inspector (iPhone: top of the thread), with Take Over and Pause. The Takeover board has Hand Back.
  - Sub-thread cards.
  - Quiet lines: moved, model changed, API key fallback.
  - Details: machine and agent appear only here. The Model menu offers the same provider only, with no provider picker.
- **C. Inbox:**
  - Mail-style rows: a meta line (project · thread, age), the exact action as the hero, a consequence line.
  - Groups: Production, Sign In (code + Open), Dev with Approve All.
  - Detail: ActionHero, a code block with the exact call or grant, Hold to Approve (hold fill, then Face ID / Touch ID) for prod, plain Approve for dev, Deny, Ask Why, Always Allow on Dev with a rule sheet, and an Undo toast after approving.
- **D. Settings:**
  - Agents: Coordinator host list (drag to reorder, two failover toggles), subscription usage meters, and a login per agent.
  - Credentials: grouped by environment, with lease bars.
  - Settings window: daily brief and approval settings.

## 4. Rules that apply everywhere
- Cards only for visual items: projects with live strips, threads, machines, library previews.
- Lists for uniform items: Inbox, Agents, Credentials, Settings, Schedules.
- No helper or description text.
- Icons only on tabs, toolbar buttons, chevrons and status marks.
- Machine and harness names only in Details and Settings.
- Approvals only in the Inbox.
- Layout must be stable, with no shift as live data arrives.
- Components and names: design/components.json v0.2.
