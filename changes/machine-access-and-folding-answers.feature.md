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
