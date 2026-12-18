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
