# Changelog

What changed in each version of Zeus, written for the people who use the apps and the people who run a broker. One
version covers every part: the iPhone, iPad and Mac apps, the web app, the broker and the daemon. Every push to
`main` that changes one of them is released as the next version, by itself, and what it says here comes from the
files in [`changes/`](changes/README.md) ([how versions work](docs/engineering/development.md#releases)).

## 1.38.1 (2026-12-29)

### Web and desktop

- Making the window narrower or wider is smooth, also in a long chat with a thread open: the messages keep their lines while
  you drag and what you read stays where it is.
- Dragging the edge of the projects or of the right panel, and showing and hiding them, no longer stutters in a long chat.
- In Safari the list of projects and the edges you drag stay together with the chat. They stood still while it moved.

## 1.38.0 (2026-12-29)

### Everywhere

- The sign-in page is a window of glass that opens into the app: it waits for GitHub with you, draws a check when you
  are in, and Mochi flies to your account button. Signing out goes the same way back.
- A sign-in that fails says why where Mochi greets you, and offers another GitHub account when yours is not linked.
  Cancel ends the wait and puts the page back as it was.

### iPhone, iPad and Mac

- What a refused sign-in says no longer has plus signs where its spaces belong.
- The iPhone's question before signing in with GitHub and the Mac's menu name the app Zeus, not App.

## 1.37.0 (2026-12-29)

### Everywhere

- Continue with GitHub is a whole sign-in: no passkey is asked for after it. Passkeys and recovery codes still work.
- The first page leads with Continue with GitHub where the server has it, and keeps the passkey and the recovery code
  beside it.
- A device stays signed in while you use it. A sign-in used to end after 30 days, however often you opened the app.
- Connecting a GitHub or Apple account in Settings asks for your passkey first.

### iPhone, iPad and Mac

- Signing in with GitHub or Apple uses the browser's own sign-in there, so GitHub remembers you.

### Broker

- `mise run configure --github-sign-in` turns GitHub sign-in on: open its link, press Create on GitHub, and your
  GitHub account opens the owner's account.

## 1.36.4 (2026-12-29)

### iPhone, iPad and Mac

- On the Mac and the iPad, going from one icon of the strip to another is smooth: the new page shows through the old one, the mark
  behind the icons slides along, and the edge of the list and the pane glide to their new places.
- On the Mac and the iPad, the Agenda, Machines, Agents, Keys and the lists beside the strip are where you had scrolled to when you
  come back.

### Web and desktop

- Going from one icon of the strip to another is smooth: the new page shows through the old one, the mark behind the icons slides
  along, and the edge of the list and the pane glide to their new places.
- Every page of the strip is whole as soon as you open it. Agents was empty until the server answered, each time.
- A page or a list you come back to is where you had scrolled to, also a conversation you were reading further up.

## 1.36.3 (2026-12-29)

### iPhone, iPad and Mac

- On the Mac, "Open Thread" in the window of a screen no longer ends the app.

### Web and desktop

- The end of a chat stays above the message box when the keyboard opens right after the box has changed its size.
- The sidebar begins at the top of a wide window: the app's name and the empty row it stood in are gone, and the button that
  hides the projects stands right of the plus.
- While the projects are hidden, the strip of icons brings them back: over its empty part the pointer is an arrow, and a
  click there opens the list. Each icon shows its name beside the strip.

## 1.36.2 (2026-12-28)

### Everywhere

- On the desktop only the strip of icons is round and ends above the window's edge. The list beside it goes down to the edge
  again.

### Web and desktop

- The app's name stands at the top left of a wide window while the list beside the icons is open.

## 1.36.1 (2026-12-28)

### Everywhere

- On the desktop the sidebar ends a little above the window's lower edge, level with the panel at the right, and is round at
  its foot also with the list open.

### iPhone, iPad and Mac

- On the iPad the sidebar is round like on the Mac: it begins below the clock and ends a little above the foot of the
  screen.

## 1.36.0 (2026-12-28)

### Everywhere

- On the desktop the header has no bar and no line anymore, as on the iPad: the name is a piece of glass over the
  middle of the page, every button is a round piece of glass, and what scrolls under them blurs. The tabs of the panel at
  the right are one glass pill.
- Agents and Keys have icons of their own at the edge of the window, after Machines, each with its list beside the
  icons and the open one filling the page. Machines has only the machines now. Old links still work, and a phone keeps
  them under Machines.
- The strip of icons looks the same whether the list beside it is open or away, is round at its foot as well, and has no
  Search icon anymore: Command K (Ctrl K) opens the search.
- What you open in the Agenda or Machines is a tidier card: its name stands in line with its rows and its buttons with
  all others, and in light it is gray with white cards, as every page.
- Every page starts at the same height, and an agent, a key and the archived projects are as wide as the chat.
- The panel names the machine a thread runs on also where the thread's own name is long.
- A chat opened from the Inbox has the button for its threads as well.

### iPhone, iPad and Mac

- On the Mac a file, a change, an artifact or a live screen in a window of its own has the same header as the main window.

### Web and desktop

- An empty Machines or Keys page says so in the middle of the page, as every other empty page.

## 1.35.0 (2026-12-28)

### Everywhere

- A thread has no card in the project's chat any more. Its name stands on a thin curve under the message that started it,
  and above what it says itself. A tap opens it.
- What the coordinator told a thread stands under its message too, and opens right there.
- That a thread failed no longer shows in the project's chat. The coordinator tells you in its own words what stopped and
  what happens next, and the thread's page has the reason.
- Files, artifacts, pull requests and links under a message stand in small boxes as wide as their names. A file you send
  looks the same.
- New icons for files, folders, artifacts, pull requests and links, in the chat and in every list.
- A message of the coordinator that fits in one row is only as wide as its words.

### iPhone, iPad and Mac

- The Inbox on an iPad and a Mac lists only what still waits, and each row shows what you decide about: the command to allow,
  the code to compare or the code to type.
- A sign-in and a machine that wants to join have a page of their own there, with the code in large letters.
- After an answer in the Inbox, Undo stands right over the next question with the face of the project you answered. It used
  to lie over the next question's buttons.
- With nothing waiting the Inbox has no list, and "Nothing needs you" has the whole page.
- On an iPhone the files under a message are one row that you scroll sideways.
- On an iPhone the project's name over a chat is easier to read when a bright message goes under it.
- On an iPad and a Mac your projects stand beside the icons only in Projects. The Inbox has its own list there, and the
  Agenda and Machines fill the window.
- The button that hides the projects stands over their list, beside the plus on an iPad, and only in Projects.
- What you open in the Agenda and in Machines, such as a machine's settings, floats at the right of the window again.
- On the Mac the words Projects and Inbox have a row of their own below the window's buttons, and the chosen tab over the
  pane stands in a box.

### Web and desktop

- The Inbox lists only what still waits, and each row shows what you decide about: the command to allow, the code to compare
  or the code to type.
- A sign-in and a machine that wants to join have a page of their own, with the code in large letters.
- After an answer in the Inbox, Undo stands right over the next question with the face of the project you answered.
- With nothing waiting the Inbox has no list, and "Nothing needs you" has the whole page.
- Your projects stand beside the icons only in Projects, with the button that hides them over their list. The Inbox has
  its own list there, and the Agenda and Machines fill the window.
- What you open in the Agenda and in Machines, such as a machine's settings, floats at the right of the window again.
- The words Projects and Inbox have a row of their own below the header, and the chosen tab over the pane stands in a box.

## 1.34.0 (2026-12-28)

### iPhone, iPad and Mac

- The iPad and the Mac have a new window. Projects, Inbox, Agenda, Machines, Search and you are icons on a narrow strip at
  the left edge that is always there, with the Inbox's count on it. Beside it stand your projects, each with the last
  message in it and its time. One thin line parts the strip, the projects, the chat and the pane, and no part floats in a
  panel of its own any more.
- On the Mac everything at the top stands in one header with a line under it: the project over its chat, and Threads, Files
  and Schedules over the pane. Pages end at that line, and nothing blurs there any more.
- On an iPad the top looks like the iPhone's: glass buttons and a glass title over the page, which fades out softly under
  them.
- In the Inbox on an iPad and a Mac what waits for you takes the place of the projects, and the one you open fills the rest of
  the window.
- In a window with no room for all of it the projects give way as the pane opens, both in one movement, and the strip stays.
- On an iPad and a Mac a thread in the pane shows its live screen or Mochi at the right while it works, and what it made in
  small boxes.
- A message of yours is no longer cut off for a moment as the pane opens or closes beside it.

### Web and desktop

- A wide window is the Mac's new one: the strip of icons, your projects with their last messages, one header with a line
  under it, and the pane on the page's own color.
- A message of yours is no longer cut off for a moment as the pane opens or closes beside it.

## 1.33.3 (2026-12-28)

### Everywhere

- Steps you opened in a thread or a chat stay open when you hide the pane or look at something else in between.

### iPhone, iPad and Mac

- Where a window has no room for the sidebar, a chat and the pane at once, which is so on every iPad held upright, a chat
  no longer jumps away for a moment when you show or hide the pane. The sidebar and the pane keep their width as they
  come and go.

## 1.33.2 (2026-12-28)

### iPhone, iPad and Mac

- On an iPad and a Mac a chat moves as one while you show, hide or drag the pane or the sidebar. Its words take their new
  lines once and stand still, where they used to break anew again and again on the way. Further up in a chat what you read
  keeps its place.

### Web and desktop

- On a wide window a chat moves as one while you show, hide or drag the pane or the sidebar. Its words take their new
  lines once and stand still, where they used to break anew again and again on the way. Further up in a chat what you read
  keeps its place.

## 1.33.1 (2026-12-28)

### iPhone, iPad and Mac

- On an iPad and a Mac the coordinator's messages fill the chat again, edge to edge with the message box, however short
  they are. The threads, files and pull requests under a message have the same width.
- The blur at the top of a chat and of a thread is smooth on an iPad. Words that went under it broke into blocks.

### Web and desktop

- On a wide window the coordinator's messages fill the chat, edge to edge with the message box, however short they are.
  The threads, files and pull requests under a message have the same width.

## 1.33.0 (2026-12-28)

### Everywhere

- A thread shows which machine it runs on. On a phone it is a small screen icon with a dot in the top bar, white while the
  machine is connected and red while it is not, and one tap gives its name. On an iPad, a Mac and the web the name stands
  beside the "…" button.
- A machine is one page: its screen, its threads, its agents with Sign In, its name and what it does for you. Details,
  Agents, Projects and the "…" menu are gone, and so are its processor, memory, disk and system.
- The machine switches Runs threads, Control its screen, Agents use it too and Agent desktops are gone. A machine you add
  may do all of it. An agent works on a screen of its own where the machine can give it one, and on the machine's real
  screen only when the task needs it. A machine that has one of the switches off today keeps it off until you remove the
  machine and add it again.
- An agent's page has its limits, its model and a switch for each machine. The agent you pick in a project's message box
  runs the project, and the one before it steps in while the new one can't answer. If nobody steps in for you today, it
  stays so.
- Settings are three pages in place of seven: Accounts, Approvals and Backup, with the look and Quiet hours in front of
  them. Network is part of Approvals. The time zone follows your device.
- A project has one Machines page: which machine runs it, what its threads may use, and what happens if that machine is off.
- A schedule's words, name, machine and time limit change where they stand.
- A thread's "…" menu no longer has Details and Stop. Stop is in the message box. Every New Thread opens the same page.
- Plainer words in 63 places, for example Mark as Done for Resolve, Keys for Connections, End Control for Hand Back, Needs
  you for Waits for you, and Nothing running for Free.
- At the daily limit of its API key an agent finishes its turn, and your next message waits until the next day or until you
  raise the limit. Before, an agent that had already begun kept working for as long as you wrote to it. The thread says
  what it waits for.
- The bars on an agent's page, for this session and this week, also move when only your coordinator uses the agent. Before,
  they waited for the next thread.

### iPhone, iPad and Mac

- VS Code and a machine's code folders are only on the Mac. The iPhone and the iPad no longer show them.
- VoiceOver no longer finds a piece without a name at the top of a thread on an iPhone.

### Web and desktop

- A project's settings show beside the code how many commits are not in main yet, with Open a pull request into main.
- On a phone the web no longer offers VS Code.

### Broker

- A machine's labels move into the words that say what it does for you, and the model that new threads used moves to its
  agent. Both happen by themselves with the update.
- A schedule's script always runs in the machine's sandbox where there is one, also when the schedule asked to run without
  it.

## 1.32.2 (2026-12-27)

### Everywhere

- The dictation button and Send no longer touch while you dictate.
- A press on an archived project opens what you can do with it.
- With the daily API key limit on None, an agent that uses a key keeps working. It stopped after its first run of the day.
- "API key today" shows what a key has cost as soon as a turn is over. Before, it was behind or missing until the agent next reported its limits.
- The amount is right for Claude Code. Each of its turns counted the earlier turns again, so a busy key seemed to cost several times as much and reached its daily limit too early.
- "API key today" starts again at $0 at midnight in your time zone. Before, yesterday's amount stayed, and an agent whose key had reached its daily limit could stay out for good.
- What a project's coordinator does on an API key counts in "API key today", and it keeps to your daily limit for keys. Once the limit is reached the next agent in your order answers, and the chat says why. When there is no other agent, the chat says that too.
- When projects on two of your machines use the same API key, "API key today" shows what both have spent, and your daily limit is for both together. Before, you saw the part of one machine only, and each machine had the whole limit for itself.
- A thread that waits for the daily limit goes on as soon as you raise it, and the agent's page shows the new limit at once.
- A large pull request shows its first files at once, and the others as they come. Its page stayed on gray bars until it
  had all of them, about a second for every 50 files.
- The page of a pull request says so when it cannot load the changes, with the reason and Try Again. It could stay on its
  gray bars.

### iPhone, iPad and Mac

- The small live picture under a thread in the list opens the thread.
- An open pull request is up to date again: its checks, new commits and the merge show at once. Since 1.32.0 it stayed as
  it was when you opened it.

## 1.32.1 (2026-12-27)

### Everywhere

- Your coordinator runs on Codex and Grok Build with the sign-in that your threads have. It did not find the one made in the
  app, so another agent took over.
- When another agent stands in for the one you picked, the chat says why: it is at its limit, it is not signed in, or it
  failed. It called all of that a limit, and lines that are already in a chat no longer do so for an error.
- The agent you picked is back as soon as it can work: with your next message once it is signed in, or five minutes after it
  failed. It was left out for an hour. The chat says that it is back once it has answered.
- An agent that you pick for your coordinator answers your next message, also while another one stands in.

### iPhone, iPad and Mac

- In full screen on a Mac the project's name and the buttons at the top stay there when the menu bar comes in.
- A chat on a Mac still stands at its end after you go to full screen with the sidebar hidden.

## 1.32.0 (2026-12-27)

### Everywhere

- A machine without an editor installs VS Code itself: choose Install VS Code on its page and confirm with your passkey.
  Nothing has to be typed on the machine, and on Windows you no longer sign out and in again.
- A worker that is older than its broker gets no new agents until it has updated itself. What runs on it goes on, and its
  page says which version it needs and how to install it by hand.
- A project's files are drawn again only when one of them has changed. The apps had got them in another order each time.
- A thread that you resolved, paused or stopped in the moment in which its agent wrote a line is shown so in the lists. It
  could stay under Working, with its old words.
- A late answer reaches an agent on Codex. It could sleep until the answer came, and never hear it.
- A project's agent knows that you can move a thread to another agent, and where. It said that a thread keeps the one it
  started with.
- When something fails, the app says why instead of only that it failed: starting or deleting a project, loading the
  repositories, opening a file or an artifact, and sending a message.
- A machine whose daemon is too old for a request says so, with both versions.
- "What changed" lists only what the agent changed. It also counted files of the repository that look like secrets, such
  as `.env.example`, as deleted, and a thread that moved to another machine lost them there.
- Agents no longer ask you to connect more repositories to a project, which the app cannot do. They pass work in another
  repository to the project that has it, or tell you that it needs a project of its own.
- While your coordinator works for more than a minute, its line says how long: "Thinking, 8 min".
- A machine that keeps projects and has no thread says "Runs 1 project" instead of "Free".
- The Agenda no longer says that a machine you removed is offline.
- An agent whose use is not known says "No data yet" in the table of agents.
- "Threads see" is now "Threads can read", and "API keys, a day" is "Daily API key limit".
- A thread's line in the lists is all of the first line of what its agent said last. It was often cut after a word or
  two, such as "Red is", also when the thread was done. Threads that are done already get their whole line too.
- Your coordinator hears all of a thread's long answer. Of one that took more than 40 seconds to write it heard only the
  end.

### iPhone, iPad and Mac

- On an iPad and a Mac every button at the top is a round of glass. They have the same size and the same distance from
  their edge, and everything up there stands on one line.
- The project's name stands in the middle of its chat and stays there when the threads beside it open or close.
- Search is a button beside the one that hides the sidebar. The list of your projects starts higher for it.
- On an iPad the sidebar says Zeus at its top.
- Threads, Files and Schedules and the name of an open thread stand on glass.
- The list of threads fills its column. Five of the done ones showed before, over an empty space.
- On an iPad and a Mac a chat blurs softly as it goes under the bar, and nothing gets darker there.
- Known in this version: on a Mac in full screen, while the menu bar is out, an empty grey band covers the project's
  name and the buttons at the top. The next version repairs it.
- On an iPad you make the sidebar and the pane wider or narrower by their edge, as on a Mac. They keep the width you gave
  them, and two taps on the edge set it back.
- On a Mac the messages go along with the edge of the sidebar or of the pane while you drag it. They had stuttered behind.
- The messages of a chat stay in place when it gets wider, as when you go back from a file beside it. For a moment they
  could lie over each other.
- The app opens the project you were in last. After a start it could show the first one of the list.
- On a Mac a chat scrolls without a stutter, down to the last bit of a swipe. With pointer colors of your own it had lost
  every second frame.
- On a Mac a chat that you go back to is there at once, at its end, as you left it, and so is the thread beside it. Both
  were built again each time, which took almost half a second.
- On a Mac a project opens as you press its row, not only as you let go.
- On a Mac the pointer has the right shape for what lies under it when a page has stopped.
- A project with many threads is quicker. At every change in its chat the app had worked out the short line of each of
  its threads anew.
- A chat no longer stops for a moment half a second after you open it.

### Web and desktop

- The remote desktop has its video codec in the "…" menu when the machine and the browser have both: H.264, or HEVC if
  you pick it. The choice is kept for that machine on this device. HEVC that shows no picture becomes H.264 by itself.
- The page goes along more smoothly while you drag the edge of the sidebar or of the pane. Each step takes about half the
  work it did.
- A search that failed says so instead of showing nothing.
- "What Changed" shows gray blocks while it is read. It was empty for as long as the machine took to answer.

### Broker

- An upgraded broker fetches the signed daemons of its own version and has every worker update to them. You no longer copy
  them into the downloads folder. `RELEASE_URL` in `.env` names another place to fetch them from, or `off`.
- `mise run doctor` says when the workers cannot follow the broker's version yet.
- The log has a line for each app request that failed, with its method and the reason.
- A database that does not answer is no longer reported as "no such project" or "no such thread".

### Daemon

- A machine with the capture helper offers its screen in HEVC as well as H.264. The machine's daemon has to be of this
  version.
- `-editor-downloads off` (`DAEMON_EDITOR_DOWNLOADS`) keeps a machine from installing VS Code. `-lock-settings` and
  `-editor` do too.
- An update that found no broker, or that was stopped, is tried again. The version was refused on that worker for good.
- A machine whose database ended just as it connected to the broker goes on by itself. Its daemon could crash instead.
- The projects' files come back within seconds when the program that mounts them was killed. They were gone until somebody
  took the old mount away by hand.
- What a thread changed is read faster in a big repository: only changed files are searched for secrets, not all.

### Other changes

- The first answer to an agent's call counts (#329)

## 1.31.0 (2026-12-26)

### Everywhere

- A card that suggests something has an x in its corner: "Choose a repository" in a project's chat, and a sign-in in the
  Inbox. Once you close it, it stays closed on all your devices.
- A project without a repository can still get one in its settings, under Code. A sign-in you closed comes back when you
  press Sign In, or when an agent that starts later needs it.
- Mochi stands at the end of a conversation, in a thread's row and in a plan only while an agent works. When the work is
  done, only the words stay ("Done in 4 min").
- Mochi keeps its shape when it sleeps, with calm, closed eyes. It was squashed flat.
- Sign In for Codex, OpenCode and Grok Build starts the sign-in on that machine and shows its code right there, with the
  page to open, until it is done. It showed a command to run on the machine yourself, which Claude Code still needs. The
  machine's daemon has to be of this version.
- A sign-in that is asked for again in the Inbox counts from now. It could say "29 d" when it was new.
- When you open the app while your server starts again, or while its database is away for a moment, it tries again until
  the server is back. The iPhone and Mac apps asked for the server's address or showed the sign-in page, and the web app
  stayed empty.
- When an agent asks to do a step while your Inbox is open, the card for it comes once. It was drawn as the step first
  and as its question a moment later.
- A thread that you resolved before its agent had begun, and opened again, waits for what you say next. It began with
  what it was for by itself, or did that along with your next message when its machine had been away meanwhile.
- A thread that waits for you to sign in still says so after you write to it. It said that it was working.
- Quiet hours and the times a coordinator goes by follow the time zone of your device until you pick one in Settings,
  Advanced. They went by UTC, which nobody had picked.

### iPhone, iPad and Mac

- The message box on the iPhone has two rows while you type, as before 1.30: your words, and under them the plus, the
  model by its name, and Send. It is one row again once you are done.
- The last message moves up with the keyboard, and a new one slides in. The page stood still behind the keyboard.
- A message you send has its full color from the start. It came in pale and changed in one step once it was sent.
- The messages of a chat move as one page. An answer comes out from under the line that says what the agent does and
  takes the others up with it; one of more than a few lines pushed them away in a jump and lay over that line. A message
  you delete, Undo and a line you unfold move the rest in one go.
- When an agent asks you something, the messages make room for its card in one move. They jumped.
- A long chat opens at its last message. On the iPhone it opened a little above it and jumped there.
- The button to the newest message takes you there in one smooth move, also from far up. It says New for something new
  alone, and no longer when an agent only stops working.
- A chat that Search opens at a message stays there. It could go on to its end a moment later.
- The top of an iPhone's screen stays dark while a chat opens and closes. A white message lit it up for a moment.
- A new chat opens with its Mochi, which came a moment later. When the keyboard comes, Mochi gets smaller, and grows back
  when it goes. It was cut away.
- A thread's page is laid out as it was before 1.30, in the new look: how far its plan is beside its name, where it
  stands under it, a strip with the screen it works on, and a question or a failure as a card in the talk.
- A project's threads stand in groups with their number: Needs you, Working and Done. Each has a mark in front and two
  lines for what it does, one at work says how far its plan is, and what each one made is right under it.
- A thread that waited for you and went on says so in the list. Its row could keep its old words under Done.
- The number of threads at work leaves out one that waits for your answer.
- Files are plain rows with an icon for their kind, everywhere, with no picture of what is in them. The Files tab starts
  with the four newest, as before 1.30, then the folders, the artifacts and the other files. "All Files" is gone, since
  it is all there.
- On the iPhone a project, a thread, a file and a live screen open out of what you press and close back into it.
- On the Mac and the iPad the page you leave fades into the one that comes. For a moment nothing stood there.
- The Agenda, Files and Schedules are there at once when you open them. They came a moment after their page.
- Tabs, folds, sheets and lists move from one state to the next. Many of them cut.
- Sheets on the iPad show what is in them. Some showed only their title and their buttons.
- On the iPad the search card keeps its place while you type, and its whole list can be reached over the keyboard.
- A conversation on the Mac scrolls more smoothly: the messages that pass under the pointer no longer cost anything.
  React, Reply, Copy and More come when the pointer rests on a message. They stand beside it, no longer over its words,
  and a thread's own words have them again.
- Long messages with links, lists and tables scroll by more easily on the iPhone, the iPad and the Mac.
- The iPhone app draws at the full speed of the display, up to 120 frames a second, and Mochi no longer keeps the
  processor busy while it moves.
- Pages no longer stand still for a moment while the app saves what it holds, or while an answer is written in a long
  chat. The more projects and threads the app had open, the longer it took.
- The + on the iPhone shows your latest photos and New Schedule again.
- Steps of the same kind that follow each other are one line ("Ran 4 commands") that opens into them.
- A thread that failed no longer says its last sentence twice.
- The Mac's File menu has Add a File and Open in New Window, for the file, artifact or change that is open.
- The number on the Inbox comes once the app has read all of it. It could show a "1" for a moment as the app opened, for
  something that was long done.
- The Mac app no longer ends when a sign-in in the browser is finished or canceled.
- The choices in the Mac's menus can be picked: an agent's model, a machine, the time zone and others were all gray.
- A row that opens a choice shows an up and down mark, and Sign In stands out on the agent that is selected.
- What goes on in a sheet fades above its button. It was cut off.

### Web and desktop

- In a browser you can open a machine's remote desktop: its own screen as video with sound, and with Take Control your
  mouse and keyboard on it, on a phone too. Turn it on with your passkey in the machine's Details. It needs a machine
  whose daemon runs a capture helper, which no daemon release includes yet, and a server on a domain.
- A thread's page is laid out as it was before 1.30, in the new look: how far its plan is beside its name, where it
  stands under it, a strip with the screen it works on, and a question or a failure as a card in the talk.
- A project's threads stand in groups with their number: Needs you, Working and Done. Each has a mark in front and two
  lines for what it does, one at work says how far its plan is, and what each one made is right under it.
- The number of threads at work leaves out one that waits for your answer.
- Files are plain rows with an icon for their kind, with no picture of what is in them. The Files tab starts with the
  four newest, then the folders, the artifacts and the other files.
- In a phone's browser the message box works as on the iPhone: two rows with the model's name while you type.
- In an empty chat Mochi and the first messages stand above the message box while you type in a phone's browser. The
  box lay over the project's name.
- The messages of a chat move as one page: a new one takes the others up with it, one you delete lets them come down, and
  an answer comes out from under the line that says what the agent does. In a short chat all of that jumped.
- A message you send has its full color from the start. It came in pale until it was sent.
- In a phone's browser the messages keep their distance to the message box while the keyboard comes and goes.
- The button to the newest message takes you there in one smooth move, and tabs, lists and folds move from one state to
  the next. Many of them jumped.
- The button to the newest message says New for something new alone, and no longer when an agent only stops working or a
  message of yours arrives.
- React, Reply, Copy and More are back for a thread's own words and for every message in the pane beside a chat.
- A page is whole from the first moment. The mascots came after it when you changed the tab, a question's card stayed for
  a moment over the next page, and in a wide window a thread's page came in twice.
- The page you leave fades into the one that comes: another project, a tab, another page of the settings. For a moment
  nothing stood there.
- The Agenda, Files and Schedules are there at once when you open them. They came a moment after their page.
- Steps of the same kind that follow each other are one line that opens into them.
- A thread that failed no longer says its last sentence twice.
- A row that opens a choice shows an up and down mark, and Sign In stands out on the agent that is selected.
- What goes on in a sheet fades above its button. It was cut off.

### Broker

- Taking control of a remote desktop asks for your passkey, and only the app in control can hand it back.
- A project whose machine you removed is no longer listed as lost because the server's database was away for the moment
  in which the server looked for the project's backup. It keeps Restore To.
- When an app no longer wants a file or picture that it has just asked for, the project's machine lets go of it too.
  Before, the machine could keep it in memory until its connection to the broker ended.
- In the moment between a restart of the broker and the return of a project's machine, what you send to a thread is
  refused because that machine is offline. The app said that there was no such thread.
- When a machine is back just as the broker gives up waiting for it, its threads stay there. They were moved all the
  same, and a command that was running was cut off and started again.
- A project that you restored on another machine stays there when its first machine is back. What that machine still said
  of the project could have it carried back.
- A machine that you remove loses its keys to the S3 bucket also when the S3 server is away at that moment: the broker
  asks it again until they are gone.
- When a project's standby has taken it over, and its own machine is back, the project returns once it has what that
  machine still did before it went away. A machine that went away again too soon could lose that.
- While Postgres starts again, or has no connection to give, whoever asks for something waits a moment for it. In that
  moment your settings could look like those of a new server, and what you then changed or always allowed could replace
  what you had set before.
- Two changes of your agents or saved rules in the same moment are both kept.
- Recovery codes are shown only once they are kept.
- Letting scripts run outside the sandbox asks for your passkey also when the machine cannot be looked up at that moment.
- A thread whose machine cannot be looked up at that moment waits for its secrets instead of starting without them.

### Daemon

- A machine with a version older than 1.30 runs no agents until it has updated itself. Its threads wait for it, say why,
  and then go on with all that was said and done in them.
- A message that the coordinator has answered is done, also when something that it began by itself fails right after that.
  Its chat could say minutes later that the coordinator ran out of time, and your next message waited until then.
- A machine that you have just answered about is not asked for again in the same moment, and threads that start together
  and need the same machine ask for it once.
- An Allow Once that you gave before there was a thread goes to one thread, also when two start in the same moment.
- When the database fails just as you allow a machine, your answer counts as a whole or you can give it again.
- When another agent, or a new session, goes on with a thread in the middle of a command, it is told that nothing of the
  command runs any more. Before, it could look for the command and wait for it.
- When a machine's own database ends while the daemon runs, for example because the memory ran out, the daemon starts it
  again and the projects on that machine go on. They failed until the daemon was restarted.
- When the database of a project fails for a moment, for example because Docker or Postgres is updated, the agents at work
  go on. Those of a machine that reported in at that moment were cut off and began again.
- When a new version of the daemon cannot connect and its machine goes back to the last one, the projects on that machine
  are there at once. They were gone until the daemon was started again.
- An update or a restart of the daemon no longer waits, for up to half an hour, when one of the machine's projects is
  being copied, backed up or moved at that moment.
- An agent that takes over a very long thread looks up what it was not told, in the file that has all of it. A small
  model could guess instead.
- Another agent that takes over as the coordinator is told four times as much of what was done before it.
- What you write, edit, delete or answer just as a project's machine stops or updates always reaches the coordinator or
  the thread. It could stand in the chat although nobody had heard it, or a step that you had allowed waited on.
- A question that waits for your answer while its machine is started again stays one question. Its agent asked it a second
  time, and an answer in that moment could get lost.
- A message that an app sends again after a lost answer is in the chat once also when the machine was started again.
- A coordinator that reaches its usage limit after your message ran out of time answers your next ones, if need be with
  the next model. It let them run out of time too.
- A scheduled run is no longer forgotten when a restart, a crash or an update comes just as it is due, or before its
  next attempt after a failure.
- Resolving a scheduled thread while it works no longer keeps its schedule from ever running again.
- A scheduled run that is refused a thread says so in the chat, like any other that fails.
- A run that a newer one replaces ends also when its machine is away at that moment.
- The coordinator can run a paused schedule only with a script and connections that you allowed.
- Threads of one project that start in the same moment on one machine all start, and from the newest code. Some failed
  with "could not start: git worktree", and in a checkout of your own some started from old code without saying so.
- When a machine loses its power just as a thread's worktree is made, the next threads of that repository start from the
  newest code again. They started from old code, and in a checkout of your own `git fetch` failed.
- A thread whose machine's program ended while its folder was made could fail to start again.
- A machine whose line drops now and then is back after a second. The wait grew with every drop, up to half a minute, also
  when the connection had worked in between, and its projects were offline for as long.
- A project that is to move to another machine and waits until its agents are done no longer keeps the database busy.
- A machine whose thread goes on elsewhere no longer asks its project for it hundreds of times a second until its own agent
  has ended.
- A coordinator stays on the machine that you chose when the database fails for a moment.
- A thread that goes on on another machine starts there only once its saved work can be looked up, and a scheduled script
  once it is known whether it has to stay in the sandbox.
- A model that you pick while the database fails is refused instead of never reaching the agent.
- A thread no longer stays "working" with nobody at work when its machine comes back while the database fails.
- A machine whose settings change all the time looks for new commits on a project's branch as often as any other, and
  tries again to push what it could not push.

### Upgrading

- Put this version's signed daemons in the broker's downloads folder when you upgrade the broker. Each machine takes its
  own within a minute.
- Going back to 1.30.0 takes one step by hand in the records of each machine that has projects
  (`docs/projects/finished/durable-core/deployment-checklist.md`, Back to 1.30.0).

## 1.30.0 (2026-12-24)

### Everywhere

- Agents and coordinators go on through a restart, an update and a crash of the daemon on their machine: a command that
  runs is not cut off, and nothing starts again from a summary. After a power cut they go on where they stopped.
- An agent that takes over, on another machine or with another harness, knows the whole talk of its thread: every word
  and every step, and what came of it. It got the last message and the checklist. That holds for the threads you have, too.
- What an agent does in a long turn is saved every five minutes. When its machine is gone for good, the next one goes on
  from there. It went on from the end of the turn before.
- A coordinator answers sooner while you talk with it: its program stays open between your messages, for as long as you
  let a machine keep idle sessions.
- An agent whose program hangs is started again and goes on. Its thread said that it was working until you noticed.
- An agent that ends its turn without a word and without a step is asked once more, and then its thread fails, with
  Retry. It looked done.
- A coordinator knows how your machines and threads stand when you write to it: which machines the project may use, whether
  each is connected or since when it is away, what runs there, and of each thread whether its agent is alive and when it
  last did something.
- A coordinator hears when a machine is gone, and which threads were at work there and go on elsewhere.
- Every app has a new look, made from the ground up: black, gray and white, floating glass, calmer sizes, JetBrains
  Mono for code, and one way of moving on every page. The web, Windows and Linux follow the Mac.
- Mochi is a cat's head of clear glass with two pixel eyes, and says everything with them. The eyes and the tool it
  holds show whether an agent thinks, reads, searches, writes, runs a command, uses a screen, waits for you, is done
  or sleeps.
- Every project has a Mochi of its own, in one of six colors, with a hat and a thing beside it that you pick. The
  avatar a project had is carried over.
- What needs an answer is listed in the Inbox and nowhere else. In a chat or a thread it stands where you write: press
  an answer or say it in your own words, and take it back within five seconds.
- What an agent did between its words is one line that opens in place, and the last line says what it does now.
- An agent's page shows how much of its limit for this session and for this week is used.
- The pages say "machine" for every computer you add, and "Allow" and "Don't Allow" for every step an agent asks about.
- An empty chat offers three first messages.
- Times follow your device: 24 hours, or AM and PM.
- While an app is offline, answers wait until it is back, and what you typed stays.
- A coordinator answers you before it turns to news of its threads that waits. It took things in the order they came.
- A coordinator hears of every thread that is done or has failed. It could miss one when the project's machine stopped
  in that moment.
- An agent's desktop is shown again after a connection was lost or the broker was restarted. It could be missing for as
  long as the agent worked, or say "booting" for good.
- Whoever watches an agent's desktop goes on seeing it when the daemon there is started again. The picture stood still.
- A thread for an agent that does not exist is refused at once, and says which agents there are. It waited for good.
- A thread that you write to, pause, resolve or give to another agent in the moment its machine goes away does what you
  said. It could stay "working" with nobody at work, or go on after you had resolved it.
- When a project's machine stops in the middle of something, the project's threads go on once it is back: one that was
  being moved, one that waits for a usage limit, and one whose card still showed how it stood before.
- A thread whose machine is gone for good goes on elsewhere, also when the broker or the project's machine was restarted
  in that minute. It could wait for that machine for good.
- A thread that moves goes on from its newest work. It could go back to older work when a machine saved late, and begin
  again from the base branch when the connection broke while its work was on the way.
- The list of OpenCode's models is there again with the newest versions of OpenCode. It was empty.
- The Details of a thread that waited for a usage limit say when the run before the wait ended. They said "now".

### iPhone, iPad and Mac

- The Lock Screen and the Dynamic Island show the thread at work, or a thread's question with its two answers. The Home
  Screen has a widget of threads and one of the Inbox.
- The app icon is Mochi, on the Mac too, which showed a blank one.
- The iPad has the Mac's sidebar and a pane beside the chat. A file, a change, an artifact or a live screen can fill
  the screen.
- On the Mac a file, a change and an artifact open in a window of their own too, as a live screen does.

### Web and desktop

- A wide window has the sidebar, the chat and a pane beside it, and a narrow one the iPhone's pages and tab bar.
- A file, a change, an artifact or a live screen can open in a tab of its own, and in the Windows and Linux app in a
  window of its own. A link there opens in your browser.
- A setting you change right after its page opens stays changed. A slow answer could put the old one back.
- A tab left open, or an app not updated yet, reads what a newer broker sends and passes over what it does not know. It
  lost the whole message.

### Broker

- What you send is done even when the app closes right after. A connection that ended in that moment could undo it.
- Adding a passkey leaves you signed in where you are. It opened a second session. The activity log has a line for it.
- Changing a machine's description and its labels at the same time keeps both.
- Two devices that set up the same agent no longer make it twice.
- An upload whose connection breaks is not kept. A part of a file could be kept as if it were all of it.

### Daemon

- An update no longer waits until no agent works. Scheduled scripts, the computer-use agent and the desktops that agents
  use go on through it too.
- `AGENT_CORE=0` in a daemon's environment brings back how agents ran before, for the threads on that machine.
- An agent that you install on a machine, or remove from it, shows in the apps within a minute. It took a restart of the
  daemon.
- Stricter checks of approvals, of the values of connections and of the project's files.
- A thread's folder is saved also while its files change, as a log does. It was not saved at all then.
- A thread starts much sooner when your broker is far away: everything it needs is asked for at the same time, over one
  connection. Files that another thread on the machine already has are taken from there.
- A project file that changed while a thread fetched it no longer comes back as that thread's change, and one that could
  not be fetched is no longer proposed for deletion.
- What a thread wrote to a file stays when the project's version changes twice in a row.
- A thread whose saved work cannot be restored starts from the project's integration branch, as it is told.
- On Windows a machine takes an update also when a program still runs from the version before the last one.
- A thread that works in a git repository starts on a Windows machine again. It has not since 1.24.4.

## 1.29.0 (2026-12-24)

### iPhone, iPad and Mac

- A Windows worker with VS Code installed offers it as its editor.

### Web and desktop

- A Windows worker with VS Code installed offers it as its editor, and one without says how to install it.

### Daemon

- The editor runs on Windows, with VS Code's own server.

## 1.28.1 (2026-12-24)

### Everywhere

- A thread that you resolve or pause in the moment its agent says something stays resolved or paused. It could go back
  to working.

### Daemon

- A thread that you start in the moment its machine comes online starts there at once. It could stay paused with "No
  computer is online".

## 1.28.0 (2026-12-24)

### iPhone, iPad and Mac

- A worker's Details set its editor, agent desktops, the time after which idle sessions close, and its checkouts.

## 1.27.0 (2026-12-24)

### Web and desktop

- A worker's page turns agent desktops on and off, and lists the checkouts its threads work in: add a folder with your
  passkey, or remove one.

### Daemon

- A worker with the sandbox sidecar installed and Docker or Podman running offers agents desktops without `-sidecar`.
  Turn them off on its page, or start the daemon with `-sidecar ""`.

## 1.26.0 (2026-12-24)

### Web and desktop

- A worker's page has a Settings group: choose the editor it offers, one of those installed on it, and how long an
  idle session stays open. Turning the editor on asks for your passkey.

## 1.25.0 (2026-12-24)

### iPhone, iPad and Mac

- Run Outside the Sandbox asks for Face ID or your passkey when you turn it on. An older version of the app cannot turn it on any more.

### Web and desktop

- Run Outside the Sandbox asks for your passkey when you turn it on.

### Broker

- It keeps a worker's editor and idle time as settings and sends them to the worker. No app shows them yet.

### Daemon

- It finds the editors installed on the computer and takes which one to offer, and when to close idle sessions, from the broker. The `-editor` and `-idle` flags still win, and `-lock-settings` takes nothing from the broker.

## 1.24.12 (2026-12-23)

### Daemon

- A command that prints a NUL, as `find -print0` does, no longer leaves its thread working for ever.

## 1.24.11 (2026-12-23)

### Daemon

- A thread you paused, resolved or moved while its agent was still starting left that agent working on its computer, where
  nobody saw it. It ends at once now.

## 1.24.10 (2026-12-23)

### Daemon

- A connection's value that is renewed while an agent works stays hidden in the thread's steps, the former one too.
- On Windows, a connection that you allow while its thread works reaches the agent. The file with its values could be
  written only once, before the agent began.

## 1.24.9 (2026-12-23)

### Daemon

- An agent that works for more than an hour keeps the connections you allowed it. Their values went away after the
  first hour, and its commands failed.
- When an agent types a connection's value on a desktop, the thread's steps show the name of its variable instead.

## 1.24.8 (2026-12-23)

### Daemon

- What you answer late now reaches an agent on OpenCode and Codex. OpenCode gave up on a question after one minute and
  Codex on a step that asks first after five, and your answer was lost.
- A step of a coordinator on Claude Code can wait longer than a minute, as when the connection to the broker is away.
- A Codex agent that ends while a message waits for it no longer takes the other agents of its computer down with it.

## 1.24.7 (2026-12-23)

### Daemon

- Stopping a thread that runs Claude Code leaves it ready for your next message again. It was shown as failed, and the
  coordinator was told so.

## 1.24.6 (2026-12-23)

### Other changes

- The new core of an agent, part 1: its journal, its next step and its loop (#301)

## 1.24.5 (2026-12-23)

### Broker

- A broker that hangs starts itself again. It looks at itself every 10 seconds, and after a minute with something
  every request needs missing it writes what it was stuck on to its log and starts over; apps and computers connect
  again by themselves. The new setting `BROKER_STUCK_AFTER` changes the minute, and `0` turns it off.
- The container's health check ends a broker that takes connections and answers none for a minute, so Docker starts it
  again. A broker run by systemd can use its watchdog for the same (Run a broker, A stuck broker).

## 1.24.4 (2026-12-23)

### Everywhere

- What you write to a thread is no longer lost when its computer goes away before the agent has begun on it. The agent
  gets your words when the computer is back, or on the computer the thread moves to. Until now it was given the
  thread's goal again.
- A thread that starts again after a restart, a pause, a failure or a change of agent is told its checklist too.

### Daemon

- A thread whose computer stopped while its folder was being made has every file when it goes on: the folder is made
  again, with the work it brought from another computer. Until now it could go on with most files missing.
- A checkout that a stopped git left locked is unlocked by the next thread that needs it.

## 1.24.3 (2026-12-23)

### Everywhere

- The coordinator no longer goes silent when its computer's connection to the broker drops while it answers, also for an
  update of the broker. It works on, and what it wrote and started reaches the chat once the connection is back. Until
  now the chat could stay at the three dots and every later message waited behind it.
- A message or a tap sent in the moment a computer comes back is answered at once. It could take 15 seconds before.

### Daemon

- A connection that was lost without a word (another Wi-Fi, a router started again) is noticed within half a minute and
  made again.

## 1.24.2 (2026-12-22)

### Everywhere

- Agents keep working when their computer's connection to the broker drops, also for an update of the broker. Until now
  an agent that was already running lost its tools: Claude Code had every command refused and Codex lost its agent
  tools until its process closed. A command asked while the broker is away waits for it now.
- An approval that waits in the Inbox while the broker restarts still counts: allowed afterwards, the step runs.

### Daemon

- A question an agent had asked just before the connection dropped could get the answer to another one.
- Claude Code on Linux and Mac could run a step whose approval nobody answered for 30 minutes. It is refused now.

## 1.24.1 (2026-12-22)

### iPhone, iPad and Mac

- On the iPhone and iPad a thread's brief sits on the right like everything else the thread is told, with "Coordinator" under it.
- On the iPhone and iPad a thread the coordinator started without naming it is a small line, "Check the receipts · Failed ›", with no box.

## 1.24.0 (2026-12-22)

### iPhone, iPad and Mac

- On the iPhone and iPad the coordinator's message is one full-width bubble, and a thread's report becomes a line "From \<thread\> ›" under its answer; tapping it opens the thread at that message. What the coordinator sends a thread is a line "Sent to \<thread\> ›".
- On the iPhone and iPad a thread's own words are plain text, and what it was told sits in bubbles on the right.
- On the iPhone and iPad "Ran 14 steps" unfolds in place: one card of steps, alike steps merged ("Read 5 files"), and a tapped step opens to its screen, its files or its result. Full Output opens the call's page.
- On the iPhone and iPad chat text is larger (18) and small text is at least 14.
- On the iPhone and iPad each machine is one tile: the last picture of its desktop, its name, and Working, Ready or Offline. Its page shows the picture, its threads, CPU, memory and free disk, and its agents; everything else is in its ••• menu.
- A machine's page on the iPhone and iPad can show pictures of that computer's own screen once you turn them on with your passkey. Only the newest picture is kept, and only on that phone or iPad.

### Broker

- Pictures of a computer's own screen have their own switch, off by default; turning it on needs your passkey and never turns on the remote desktop. The broker keeps only the newest picture, in memory, and drops it everywhere when the switch goes off.
- One computer reconnecting no longer holds up the others for up to 15 seconds.

### Daemon

- The daemon takes a picture of its computer's screen every 30 seconds while that switch is on, only while someone uses the screen and never while it is locked. Linux takes them under X11; it says plainly when it cannot (no display, Wayland, or a Mac waiting for Screen Recording).
- The coordinator tells you what a thread reported, short and complete, instead of leaving it to the thread's post.

## 1.23.0 (2026-12-22)

### Web and desktop

- A worker's page has a Name field: rename a worker after it joined. Agents' "Runs on" lists and connections that
  name the worker follow the new name.

### Broker

- `machine.decide` with `update` takes `name`. A daemon that is connected takes the new name at once, so its next
  runs carry it.

## 1.22.1 (2026-12-22)

### Other changes

- CI: faster iPhone tests, a fresh Go cache, more parts side by side (#292)

## 1.22.0 (2026-12-22)

### Web and desktop

- New Project starts with a search for its repository: type part of its name, paste a GitHub link, or keep to one
  owner. What your computers already have comes first, and a repository another project uses says which.
- A new repository can have a name of its own; until you give it one it follows the project's name.
- A project from before chooses its repository with the same search.

## 1.21.0 (2026-12-22)

### iPhone, iPad and Mac

- On iPhone and iPad the coordinator's answers have no bubble: they read on the page in a rounded font, with its
  Mochi and name only where a run of its messages starts. The Mac keeps its gray bubbles for now.
- On iPhone and iPad what the coordinator sends threads is one "Sent to" row of capsules under its answer; tap one to
  read the message and open the thread. In a thread, its own message to the coordinator is a capsule with its first
  words.
- Chat text on iPhone is smaller by default: 17 points instead of 21, with thread and pull request pills to match.
  Text size still makes it larger or smaller.
- The arrow that scrolls a chat back to its end works while the chat is still gliding from a flick.

## 1.20.0 (2026-12-22)

### iPhone, iPad and Mac

- On iPhone, Machines has a new look: the machine doing the most work fills the top with its live screen, its
  running threads sit under it as chips, every machine is a card in a row you swipe, and Connections is one card.
- On iPhone, Machines and Agents switch on a glass capsule in the bar, next to the coordinator's usage ring, the plus
  and your Mochi. Agents shows the coordinator big with its usage, a card for each agent that is signed in, and the
  rest to sign in, each with its logo.
- On iPhone and iPad, Account opens on your Mochi, which you can change, then a Look card with the three modes drawn
  as small phones, the accents and Text size, then the rest of Settings with a glyph on each row.
- On iPhone, the tab bar shows its icons alone.
- On iPhone and iPad, dark mode has a true black background, and light mode a soft gray page under white cards.

## 1.19.3 (2026-12-21)

### iPhone, iPad and Mac

- The Overview's Threads, Files and Schedules tabs sit on a solid track with a clearer chosen tab, and the page no longer shows through them while it scrolls.
- The Overview's Threads tab no longer shows Recent files; the project's files are on the Files tab.
- The Projects tab's icon is a pair of chat bubbles instead of a grid of squares.

### Web and desktop

- On a phone-sized window, the Overview's tabs have the same clearer chosen tab, and the Projects tab's icon is a pair of chat bubbles.

## 1.19.2 (2026-12-21)

### iPhone, iPad and Mac

- In a project kept in a repository, a file no longer offers Versions, and deleting one no longer offers an Undo that could not work: git keeps the history, as on the web.

## 1.19.1 (2026-12-21)

### Everywhere

- Showing a computer's real screen no longer leaves the apps on "Booting" when the screen came up quickly.

## 1.19.0 (2026-12-21)

### Everywhere

- A project asks before it uses a machine. It starts with the computer its coordinator runs on; for any other, the
  thread, the chat and the Inbox ask, with Allow Once (that thread only), Always Allow (every thread of the project,
  confirmed with Face ID, Touch ID or your passkey) and Don't Allow. The Inbox has a page for it.
- A project's settings list its machines, and a computer's page lists the projects that can use it. Each is Always,
  This thread or Ask, and you can change it there.
- An answered question folds to one line: the question in small and your answer under it. A tap shows the options
  again.
- The coordinator sees a machine's name, system and whether it is online until you allow it, and can ask you for one
  with a prompt in the chat.

### Broker

- A project you already have keeps every machine its threads have run on, so nothing that works today starts to ask.
- Letting a project use a machine, and taking it back, are in the audit log (`project.machine.once`, `always`, `deny`,
  `revoke`).

### Daemon

- A thread that fits only a machine its project may not use waits for your answer instead of running there. A
  schedule's thread never asks: it pauses and says which machine to allow.

## 1.18.0 (2026-12-21)

### iPhone, iPad and Mac

- The Mac's window is drawn for a pointer and a keyboard: text at 13 with the chat at 15, rows at 32, and every row
  filled under the pointer.
- The Mac's sidebar is 240 wide, drags between 200 and 320, and hides with its button, View > Hide Sidebar or
  Control Command S. A project is a two-line row.
- The chat's title leads the Mac's toolbar with the status as its second line, and toolbar buttons show their name
  and key when the pointer rests on them.
- A message under the Mac's pointer shows React, Reply, Copy and More.
- The Mac's message box always has room to write over a row of its tools, and Command Period stops a running turn.
- Inbox on the Mac is a list beside the item you select.
- The Mac's Settings window has a tab for each group and reopens on the one you left.
- New Project and Add a Machine on the Mac are dialogs with Cancel and the main button at the trailing end.
- New menu bar commands: New Thread (Command T), Inbox (Command Shift I), Machines (Command Shift M), Back
  (Command [), Next and Previous Project (Command Option Down and Up), Project Settings (Command I), Resolve
  (Command Shift R), and Bigger, Smaller and Actual Size for the text.
- The Mac's window can be as small as 800 by 520, and the pane beside the chat opens 400 wide.
- Project Settings on the Mac opens as a popover under the chat's title, and the model picker as a popover over its
  capsule.
- All files in the Mac's pane are dense rows, and a thread's Details open in the pane, over the thread.
- After a click in the Mac's sidebar, Up and Down open the place a row away.
- More menu bar commands: Pin, Mute and Archive for the open project, Reload (Command R), and Stop for the thread in
  the pane. Command Delete deletes the Inbox item beside the list.
- Getting Started on the Mac is a card under the welcome and over an empty Inbox, and no longer squeezes into the
  Inbox's list beside an open item.

### Web and desktop

- A wide window is drawn for a pointer and a keyboard, at the Mac's sizes: text at 13 with the chat at 15, rows at
  32, and every row filled under the pointer.
- The sidebar is 240 wide, drags between 200 and 320, and hides with its button or Control Command S (Control Alt
  S on Windows and Linux). The browser remembers both.
- The chat's title leads the toolbar with the status as its second line.
- A message under the pointer shows React, Reply, Copy and More.
- The message box always has room to write over a row of its tools.
- Inbox is a list beside the item you select, and the arrow keys move through it and through the sidebar.
- Settings is a window of tabs that reopens on the one you left.
- Sheets on a wide window are dialogs with Cancel and the main button at the trailing end.
- New keys: Inbox (Command or Control Shift I), Machines (Shift M), the next and previous project (Option Down and
  Up), Project Settings (I) and Undo for a toast (Z).
- Files in the pane are dense rows with who made each file and how big it is.
- Project Settings on a wide window opens as a popover under the chat's title.
- The arrow keys move through the pane's lists of threads, files and schedules, and Delete deletes the Inbox row
  that has the focus.
- The window or tab is named after the open project.
- Getting Started on a wide window is a card under the welcome and over Inbox, and no longer sits in the sidebar.

## 1.17.0 (2026-12-21)

### Broker

- A computer whose daemon has the capture helper lists a remote desktop. You turn it on with your passkey; the
  broker then keeps the newest still of its screen, every 30 seconds, in memory only, and shows it to your apps.
- The broker opens a computer's remote desktop as video through its media process, with a TURN password for each
  watch, and lets the app that watches it take it over and hand it back. No app opens it yet.

## 1.16.0 (2026-12-20)

### Daemon

- `-remote-helper` and `-remote-sunshine` give a computer a remote desktop: the daemon runs the capture helper when
  the broker turns it on, sends its stills, and links it to the broker's media process while someone watches. No
  broker turns it on yet.

## 1.15.0 (2026-12-20)

### Broker

- The remote desktop's requests are on the wire: until the broker can open one, asking a computer for its remote
  desktop or turning it on says it is not on this broker yet, rather than an unknown request.

## 1.14.2 (2026-12-20)

### Broker

- The remote desktop's media process finds its public address from the broker's name, and looks it up again each
  minute, so a broker whose address changes keeps its remote desktop with no new setting and no restart.
  `MEDIA_PUBLIC_HOST` names another host name, and `MEDIA_PUBLIC_IP` still fixes the address.
- `mise run configure` no longer writes `MEDIA_PUBLIC_IP`, and empties one it wrote before while the name still
  gives that address. `mise run doctor` says when a fixed `MEDIA_PUBLIC_IP` is not where the name points.

## 1.14.1 (2026-12-20)

### Daemon

- A thread in a project's repository works in a checkout of it on any computer. A computer paired without
  `-repo` used to start the agent in an empty folder; the daemon now clones the repository itself, under
  `work/repos/`, and the thread starts from the project's integration branch. A repository that cannot be cloned
  fails the run with the reason.

## 1.14.0 (2026-12-20)

### Web and desktop

- The broker's owner creates the GitHub App and installs it from Getting started or New Project, with no terminal. Create GitHub App asks for a passkey, takes you to GitHub and back, and then Install on GitHub; "Add the GitHub App" is ticked only once the App can reach a repository, and an empty repository list in New Project links to the install page.

### Broker

- A broker's owner can make its GitHub App from the app (`GET /v1/github/app`, `POST /v1/github/app/begin`). The broker keeps the App's id and key in OpenBao (`BROKER_GITHUB_APP_KEY_B64`) and starts over with them; `mise run configure --github-app` still works. The App's manifest now has a setup address, so GitHub brings the browser back to the app after the install.
- A new connection's name is letters, digits, `.`, `_` and `-`, with `/` between parts, like `stripe/deploy-key`. A connection named before keeps its name, and a name holding `?`, `#` or `%` no longer reads or overwrites another connection's values.
- Two saves of one connection at the same moment no longer lose a value: the second is refused with "changed while you saved it", to open it again and save.
- A save or a delete that OpenBao refuses leaves nothing half done: the connection is not made, or stays listed so you can delete it again.
- A run whose thread is allowed a connection OpenBao cannot read fails at its start with "the connection … could not be read from OpenBao", rather than start without its values.
- `broker workspace remove` deletes the workspace's connection values and GitHub token from OpenBao; only its Transit keys are left for you to delete.

### Daemon

- A connection allowed during a run whose values the broker cannot give tells the agent so, instead of leaving its variables missing without a word.

### Upgrading

- The stack's OpenBao policy for the broker now allows `patch` on `secret/broker`: `mise run up` writes it. A broker whose root token was removed keeps the old policy and the app answers that it cannot make the App; use `mise run configure --github-app` there.

## 1.13.1 (2026-12-20)

### Broker

- Computers mount the projects' assets from the stack's SeaweedFS. The broker gave them SeaweedFS's address on the
  stack's own network, which no computer reaches, so the mount never worked. The broker now relays each computer's
  signed requests for the bucket from its own address, over its HTTPS. A stack that runs SeaweedFS gets this from
  `mise run configure`, which sets `S3_PUBLIC_ENDPOINT` to the broker's address; run it once after upgrading.

## 1.13.0 (2026-12-18)

### Everywhere

- The coordinator's messages show the project's cat and "Coordinator" on top, in the chat and in a thread, so they
  read apart from a thread's posts and from yours.

## 1.12.5 (2026-12-18)

### Daemon

- A Codex thread can use its own tools again: it updates its checklist, publishes an artifact and messages the coordinator. Codex asks before each tool runs, and the daemon refused the question, so every call came back "user rejected MCP tool call".

## 1.12.4 (2026-12-18)

### Everywhere

- In a thread, a long message from the coordinator shows its first six lines with Show more, and opens in place.

### Broker

- A broker restart no longer stops an agent that is working. An agent's computer that came back before the computer that holds its project had its run cancelled, and the thread went idle in the middle of its task.

## 1.12.3 (2026-12-18)

### Everywhere

- Editing or deleting a message now reaches every thread that got it: the thread the coordinator started for it, every thread it was forwarded to and a thread you started by forwarding it. Before, only the thread it was last forwarded to was told.
- A thread started for a message shows the edited words on its page, and a thread that has not started yet begins from the words as they read now.
- An edit never starts a paused or resolved thread again. The coordinator is told which threads got the change and which were left alone, so it does not repeat it.
- Forwarding a message as a new thread works: it was refused before.

### Web and desktop

- A page's Copy button works: the page may write the clipboard after a click, and still never reads it.

### Broker

- A message sent to a thread that has never run starts it with its goal first, then the message.

### Daemon

- `artifact_publish` tells the agent that a page's download never starts, so the page shows what it exports as text to copy.

## 1.12.2 (2026-12-18)

### Everywhere

- The coordinator no longer answers twice when it shows an artifact or a file a thread made.
- The coordinator can show an artifact by its title, and a name the project does not have is refused with the names it
  has.
- On a page an agent made, a form's button now works: its submit handler runs. A form is still sent nowhere.
- Agents are told a page has no dialogs and no storage of its own, so they stop writing pages that need them.
- When the coordinator's turn fails, the chat says so instead of "every host is at its limit".

### iPhone, iPad and Mac

- On the Mac, VoiceOver opens an artifact from its preview.

### Web and desktop

- At phone width the viewer's bar keeps Comment, Edit and the version on one line.

### Daemon

- A coordinator turn that fails leaves a line in the daemon's log, with how it ended and the error.

## 1.12.1 (2026-12-17)

### iPhone, iPad and Mac

- A thread's icon starts and stops its pulse with the turn. An icon that was already on screen when a turn began
  stayed still.

## 1.12.0 (2026-12-17)

### Everywhere

- Threads publish five more kinds of artifact, each drawn by the app itself: a deck of slides, a table, a chart, a diagram and media (pictures, video and sound). A doc reads by its sections.
- Comment on a slide, a row, a box, a section, an item or the whole artifact. Just Comment keeps a note for people; Send to the Agent also wakes the thread that made it, which publishes the change and answers on the comment, naming the version that addressed it.
- Every artifact lists its versions, and an older one opens with the way back to the newest.
- A thread's version of another thread's artifact is a proposal the coordinator reviews: accepted, it is the next version; rejected, the thread hears why. The coordinator takes an artifact off every app when you ask, and the repository's history keeps it.
- A page can load a few common libraries (Chart.js, D3, three.js, Mermaid, marked, Papa Parse and Tailwind) from its own host, each file checked against the copy pinned in the broker.
- A page an agent made can keep data the people using it change, such as a checklist, votes or a board's cards. A change made in one app shows at once on every app that has the page open, and the thread that made the page can read and change the same data. The page never holds a token: the app answers it, for that page's data alone.
- Edit an artifact's file in the viewer, for every kind but media, and Save makes its next version in your name. When a newer version came in while you edited, the app says so and keeps your text.
- A schedule's runs share their artifacts: a later run publishes the next version of what an earlier run made, so a daily report stays one artifact with a version a day.
- Artifacts stay in their project: nothing links to one from outside.
- Threads publish artifacts: a doc in Markdown, or a page in HTML with its own scripts, styles and pictures, for you to read or click through. Each publish is a version that never changes, and the coordinator shows one a thread published on a card under its message. Only a thread makes an artifact, never the coordinator.
- Nothing in an artifact can reach the network or your session. The thread's computer, the broker and the project's computer each refuse a version that holds a connection's value or a secret, naming the file and line, and a page runs only in a sandbox on the content host, with no network and nothing of the app's.

### iPhone, iPad and Mac

- On the iPhone the viewer's bottom bar holds Comment and the version; on the iPad and the Mac the title opens the versions. Pins on each part count its comments and turn to a check once the agent answered them.
- A project's Overview leads with "Artifacts · N": a row of live previews, newest first, with a dot on a version you have not opened. See all opens every artifact as a grid, and a thread's row carries a chip for each one it made.
- The viewer draws a doc with the app's own Markdown and runs a page offline in a web view that keeps nothing. On the iPad and the Mac it opens beside the chat and can fill the window; Escape gives it back to the pane.

### Web and desktop

- The same kinds, comments, pins and versions. In a narrow window the comment box opens as a sheet over the page.
- A sheet opened from the pane, such as the editor, now takes its clicks over the pane's edge.
- The same Overview row, See all, cards and viewer. A page runs in a sandboxed frame at an address signed for that one version.

### Broker

- A new setting, `BROKER_LIB_SOURCE` (`-lib-source`), names where the pinned libraries are fetched from, once each, into `lib/` in the data folder. By default it is the npm registry's CDN.
- A new setting, `BROKER_CONTENT_URL` (`-content-url`, or `CONTENT_HOST` in the stack's `.env`), gives artifacts' pages a host name of their own. Without it they run under `/c/` on the app's address, still sandboxed. The broker refuses to start when it is the app's own name.

### Daemon

- Agents read the comments on their artifacts with `artifact_comments` and answer one with `artifact_reply`. The coordinator decides proposals with `artifact_review` and retracts with `artifact_retract`.
- A run's scripts publish and read artifacts with `"$DAEMON_BIN" artifact publish|list|get|rows`, the same calls its agent makes. Agents read and change a page's data with `artifact_rows`.
- Every agent can draft under `artifacts/<name>/` and publish with `artifact_publish`, and read with `artifact_get` and `artifact_list`. Git leaves those drafts out of a worktree's commits. Claude Code's own artifact tools are off in every run, so nothing is published to claude.ai on the account a computer signed in with.

## 1.11.0 (2026-12-17)

### Everywhere

- A thread's plan opens under its capsule: the capsule stays where it is and the steps drop from it as one card,
  with the step in hand marked by a dot. The capsule, a touch outside or Escape closes it, and the thread under it
  no longer moves.
- Everything that moves uses one of four motions, so two things that move together move alike.
- Long text that folds (a brief, a message sent on) opens and closes smoothly instead of jumping.

### iPhone, iPad and Mac

- The message box keeps its buttons while it changes between one row and two: the plus, the mic and Send slide to
  their places with the keyboard, and the model's name fades in.

### Web and desktop

- The plan is no longer pinned over a thread's conversation, so opening a thread shifts nothing.
- On a phone the message box grows and its buttons slide when you start writing, and the model's name is shown in
  full.

## 1.10.0 (2026-12-17)

### Everywhere

- A thread has an icon wherever it is named: a plain message icon, which pulses while the thread is working.
- In a chat, a thread's post is a gray bubble like the coordinator's, with the thread's icon, name and time on top.
- A thread the coordinator started is a white pill that says its state in words: "Step 2 of 5", "Needs you",
  "Done · 12:10".
- A message sent on to a thread is a gray bubble labelled "To" with the thread's name: two lines of it, then Show
  more.
- Threads, pull requests, commits and files you can open are white pills with a thin outline, in a sentence and
  under a message.

## 1.9.2 (2026-12-17)

### Web and desktop

- Typing in a long thread no longer redraws the whole conversation on every letter.

## 1.9.1 (2026-12-17)

### Everywhere

- Two changes to a project at the same moment, such as a new standby chosen as the coordinator ends its reply, no
  longer leave the older one showing until the next change. A standby chosen at such a moment gets its copy.

### Broker

- A project no longer drops out of the list of projects for an instant when its computer is removed or loses its
  connection. It stays, marked away.

## 1.9.0 (2026-12-17)

### Everywhere

- A memory file changed on the project's branch outside the app no longer asks you in the Inbox: the coordinator
  looks at the change and keeps it as memory or puts back the version before. A change to a rule is kept only once
  you say so in the chat, and a change the coordinator leaves for a week is put back.

### Daemon

- A checkpoint no longer fails now and then when the agent rewrites a file named like a secret, such as `.env`, at the
  moment the checkpoint is made.

## 1.8.1 (2026-12-17)

### Other changes

- Tests: remove the ones that repeat a flow (about a third) (#252)

## 1.8.0 (2026-12-17)

### Everywhere

- In a thread, a long brief from the coordinator shows its first six lines with Show more, and opens in place.

## 1.7.2 (2026-12-17)

### iPhone, iPad and Mac

- New Project on the iPhone no longer gets stuck under the keyboard: Done, a touch outside the name or a scroll puts
  the keyboard away, and the form scrolls while it is up.

## 1.7.1 (2026-12-16)

### iPhone, iPad and Mac

- The arrow back to the latest message no longer shows when a long chat opens already at its end.

## 1.7.0 (2026-12-16)

### Everywhere

- An agent's computer no longer writes a project's assets in the bucket. A run reads them through a mount that is now read only and leaves a new or changed asset in its staging folder (`$PROJECT_STAGING`): when its turn ends the file goes to its computer's own staging folder in the bucket and is proposed, and once the coordinator accepts it the broker copies it into the project's folder. A run removes an asset with `file_propose` and `delete`.
- The coordinator accepts only the version of a thread's file it was shown: a newer version from the thread is a proposal with an id of its own, and accepting the old id answers that it was replaced.

### Broker

- A computer's keys to the bucket read the workspace's assets and write only its own staging folder, `<workspace>/staging/<machine>/`. The broker sets every computer's keys to that when it starts, so keys made before take it too.
- The broker writes a project's assets only for the computer that holds the project, and checks a staged file against the hash its proposal named before it copies it in.
- The daemon listener takes a run's staged file at `POST /v1/files/{run}/staged`.
- With one key for every computer (`BROKER_S3_WORKER_ACCESS_KEY`, for a server with no IAM API) the broker cannot scope the key: only the read-only mount keeps a computer from writing the assets.

### Daemon

- The bucket mount is read only, and a run in a worktree gets a staging folder, sent when its turn ends.
- A computer with keys of its own mounts a workspace's assets before the first one is there: the mount used to fail until then.

### Upgrading

- Offer this version's daemon as soon as the broker runs it (sign it into the broker's downloads folder, as `docs/product/infrastructure/updates.md` says under Self-update). A computer whose daemon is older can no longer write the assets: its runs' writes through the mount fail, and a project it holds takes no binary until it updates.

## 1.6.0 (2026-12-16)

### Everywhere

- An agent's computer no longer holds a GitHub key that can write. A thread's pushes go through the broker, which takes only the thread's own branch, `thread/<id>`: a push to the integration branch, the default branch or another thread's branch is refused.
- A thread works only in its project's repository: the coordinator can no longer start one in another project's.
- A repository belongs to one project across every workspace of a broker. New Project refuses a repository another workspace's project has, without saying whose it is.

### Broker

- The daemon listener has a push gate (`/v1/push/{owner}/{name}`). The GitHub App's token that writes never leaves the broker: computers get tokens that only read.
- The broker changes a project's repository (a commit, a branch, a pull request, a merge) only for the computer that holds the project.

### Daemon

- Git in a thread's run and in an editor session reads with a token that cannot push, and pushes through the broker's gate with a permit for the thread's branch.

### Upgrading

- Offer this version's daemon as soon as the broker runs it (sign it into the broker's downloads folder, as `docs/product/infrastructure/updates.md` says under Self-update). A computer whose daemon is older gets a token that cannot push, so its threads' pushes are refused until it updates.

## 1.5.1 (2026-12-16)

### iPhone, iPad and Mac

- A chat runs up under the title and the buttons at the top, with only a light blur behind them, instead of stopping
  at a solid band.
- The line under a chat's title shows only when there is something to say (threads working, one that needs you, a
  computer that is off), as a small glass capsule, so a quiet chat has that row for messages.

## 1.5.0 (2026-12-16)

### Everywhere

- A thread no longer changes a project's memory or files by itself: what it changes in its project files folder, and every memory entry it offers, is a proposal the coordinator accepts or rejects when the thread's turn ends. Until then only that thread sees it. A proposal made from a version the project has moved on from is never written over it.
- A change made to a project's `.zeus/` folder on GitHub, or pushed there, waits for you as a card in the Inbox: Approve keeps it, Deny puts back what the project had. Until you decide nothing reads it. A card nobody answers in 7 days is put back.
- The coordinator no longer merges a pull request that changes `.zeus/`: it reads what a pull request changes first, and asks the thread to propose those files instead.
- A schedule the coordinator makes or changes that runs a script, or uses a connection, waits for your approval in the Inbox. Its agent schedules that use no connection still start at once.
- When a computer comes back after its standby took a project over, a text file it wrote after the standby's last copy comes back with the rest of its late work, beside the report, or as an Inbox card when it had already committed it. It is the project's once merged or kept.

### Broker

- Every commit the project makes to `.zeus/` names the version of each file it was made from, and the broker refuses one when the branch has anything else there.

### Daemon

- Agents in a worktree propose a document for the project's files with `file_propose`, and leave `.zeus/` out of their commits.
- A computer back from away commits nothing to a project's repository until the broker has told it which projects it still holds.
- What waits to be committed to `.zeus/` now moves with a project to another computer, its standby's copy and its backup.

## 1.4.1 (2026-12-16)

### iPhone, iPad and Mac

- The wide blurred band at the top of a chat is gone: messages fade into the page over a short step under the status line.

## 1.4.0 (2026-12-16)

### Everywhere

- A thread shows how it started: your own message with its pictures and files at the top, then the brief the coordinator gave the agent. A thread you started or a schedule started says so. Threads started before this version show the brief alone.
- The coordinator's messages are gray bubbles as wide as their text, and a thread it started hangs under the bubble that started it. A note the coordinator sends a thread later is a bubble in that thread, not a folded line.
- A thread whose work has ended reads "Done" and the time everywhere: on its line in the chat, on its page and in the Overview. The chat no longer counts it as working.
- The agent looking up its own tools ("ToolSearch") is no longer a line in a thread.

### iPhone, iPad and Mac

- A touch outside the message box closes the keyboard and folds the box back to one row, with your draft kept. On the conversation that touch does nothing else; the next one acts as usual.
- A thread you have opened before no longer lands with its last lines behind the message box, and a thread still loading shows its placeholder from the first frame.
- A thread opens on its newest lines. A thread with a long answer used to open on an empty page until you scrolled.

### Web and desktop

- At phone width the message box is one row at rest and two while you write, and a touch outside folds it.
- At phone width a new page is solid as it slides in, and the Back button plays the same move in reverse.
- On a wide window the thread pane slides in and out in one move while the chat column follows it.
- Messages fade out above the message box instead of showing around and under it.

### Daemon

- The coordinator's `start_thread` can name the chat messages a thread is for (`messages`).

## 1.3.0 (2026-12-16)

### iPhone, iPad and Mac

- An iPad in full screen draws the Mac's window at the Mac's sizes: chat text, the input bar and buttons are a tenth
  smaller than before, and buttons still take a touch across their old size.
- Text size has its own step on an iPad in full screen, which starts at the default.
- A thread open beside the chat on an iPad keeps the toolbar, with its ··· menu and the threads button.

## 1.2.0 (2026-12-15)

### Everywhere

- A thread shows each run of an agent's calls as one line ("Ran 2 commands, edited 1 file"). The line opens the
  calls: a sheet on a phone, a popover on a Mac, a wide iPad or a wide browser window, with a page for each call's
  command, output, diff or file.
- The screen strip at the top of a thread is only for a computer's screen. Terminal work no longer has one, and
  the New thread page has none.
- Messages have more air between paragraphs, list items and headings, and a block of code has Copy.
- When a computer comes back after its thread was moved on, the report it leaves names its text files in the
  project's repository instead of copying them into Files.
- A thread's chat shows the line again when its model changes, such as "Model: haiku from now on".

### iPhone, iPad and Mac

- On the Mac, the pane beside the chat is resized by dragging its edge.

### Web and desktop

- The pane beside the chat is resized by dragging its edge, or with the arrow keys; a double click sets it back.

### Broker

- When a computer reconnects while it is still sending Inbox events, the broker no longer takes an older event of
  it a second time.

## 1.1.2 (2026-12-15)

### iPhone, iPad and Mac

- A version's build reaches TestFlight when Xcode Cloud queues its own build of that version and cancels it. The
  upload was skipped before, so 1.1.1 has no build.

## 1.1.1 (2026-12-15)

### iPhone, iPad and Mac

- Every version that changes the app is uploaded to TestFlight by its release, and the build carries the
  version's number.

## 1.1.0 (2026-12-15)

### Everywhere

- A project's schedules and policy are files in its repository (`.zeus/schedules/`, `.zeus/policy.yaml`). A pull
  request that changes the policy waits for you in the Inbox before the coordinator may merge it.
- In a project with a repository, text files live in the repository and every other file is an asset in the
  project's bucket folder. Git's history replaces versions, Recently Deleted and conflict copies there.
- A thread hands over a result as a pull request or a link, never as a file. The Library filters are All, PRs and
  Links.
- A chat message is posted once. When the answer to a send is lost and the app tries again, the chat no longer
  shows the message twice.

### iPhone, iPad and Mac

- A computer's page loads its Sign-ins, Hardware and Finish Setup parts, and Getting Started loads. They stayed
  empty before.
- Open Sign In is back under a thread's line in the chat when its agent waits for a sign-in.

### Web and desktop

- The thread in the editor's Thread panel is laid out for the panel's width, so the conversation is no longer a
  sliver beside Details, and a step's time stays on one line.
- The editor opens on a project whose computer runs an older daemon: the page says to update the daemon and offers
  the project's folder, where it waited forever before.

### Daemon

- A standby computer keeps a clone of the project's repository.
- Workers mount the workspace's assets with keys of their own.

### Other changes

- One version for every app, and a changelog of what each version changed (#227)

## 1.0.4 (2026-12-14)

The starting point of this file: what Zeus does on the day versions began. Nothing before it was a numbered release.
The iPhone app went to TestFlight as 1.0 with a build number, and the daemon was built by hand as 1.0.0 to 1.0.4.

### Everywhere

- One chat per project with its coordinator, which answers short questions itself and turns the rest into threads.
- The broker places each thread on a computer that has the repository, the agent and the room for it. You never
  pick a machine.
- Threads show their plan, steps and output live, and can start more threads and message each other.
- The agents you already use: Claude Code, Codex, OpenCode, Gemini CLI and Grok Build, plus computer use on a
  desktop of its own. Pick the agent and model from the input bar, or leave it to the coordinator.
- Agents work on their own. A question, or one of the few steps that always confirm, shows in one Inbox and inline
  in the chat it came from.
- Schedules, project files and memory, and pull requests with their checks in the chat.
- Connections hold the secrets for outside systems and say which computers may use them.
- One environment: no split into dev, staging and production.

### iPhone, iPad and Mac

- Native SwiftUI apps: projects as a chat list, the Inbox as one mail-style list, Schedules, Machines, a project's
  Overview and Files, and threads as full pages.
- Sign in with a passkey, an email code or a recovery code, and pair a computer from the app.
- The app opens on its last screens before it is connected, and messages written offline are sent later.
- Push notifications, Widgets and a Live Activity.
- Watch an agent's desktop live, and drive a computer's real screen from the phone.

### Web and desktop

- The web app draws the Mac app's three-column window from 700 px wide and the iPhone layout below that.
- The editor: VS Code on a worker, with every agent's tree of the project.
- A desktop shell for Windows and Linux around the web app.

### Broker

- The control plane you host: sign-in, pairing, placement, policy, the vault and the relay between the apps and
  your computers. A project's coordinator, its records and your agent sign-ins stay on your own machines.
- Several workspaces on one broker, each with its own data, keys and owner.
- One stack for a laptop and a server: `mise run configure` writes the settings and starts it, with OpenBao for
  the keys and, when you turn it on, a daily encrypted backup.

### Daemon

- Runs on Linux, macOS and Windows, keeps one outbound connection to the broker, starts the agents and runs the
  project's coordinator.
- Updates itself from releases signed with a key that never leaves the signer.
- A thread moves to another computer between turns without losing its work.
- Each computer keeps its own agent sign-ins and reports its models.
