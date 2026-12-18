### Everywhere

- Editing or deleting a message now reaches every thread that got it: the thread the coordinator started for it, every thread it was forwarded to and a thread you started by forwarding it. Before, only the thread it was last forwarded to was told.
- A thread started for a message shows the edited words on its page, and a thread that has not started yet begins from the words as they read now.
- An edit never starts a paused or resolved thread again. The coordinator is told which threads got the change and which were left alone, so it does not repeat it.
- Forwarding a message as a new thread works: it was refused before.

### Broker

- A message sent to a thread that has never run starts it with its goal first, then the message.
