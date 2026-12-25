### Broker

- When an app no longer wants a file or picture that it has just asked for, the project's machine lets go of it too.
  Before, the machine could keep it in memory until its connection to the broker ended.
- In the moment between a restart of the broker and the return of a project's machine, what you send to a thread is
  refused because that machine is offline. The app said that there was no such thread.
