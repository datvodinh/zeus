### Daemon

- A thread starts much sooner when your broker is far away: everything it needs is asked for at the same time, over one
  connection. Files that another thread on the machine already has are taken from there.
- A project file that changed while a thread fetched it no longer comes back as that thread's change, and one that could
  not be fetched is no longer proposed for deletion.
- What a thread wrote to a file stays when the project's version changes twice in a row.
- A thread whose saved work cannot be restored starts from the project's integration branch, as it is told.
- On Windows a machine takes an update also when a program still runs from the version before the last one.
