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
