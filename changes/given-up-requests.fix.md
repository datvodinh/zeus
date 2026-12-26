### Broker

- When an app no longer wants a file or picture that it has just asked for, the project's machine lets go of it too.
  Before, the machine could keep it in memory until its connection to the broker ended.
- In the moment between a restart of the broker and the return of a project's machine, what you send to a thread is
  refused because that machine is offline. The app said that there was no such thread.
- When a machine is back just as the broker gives up waiting for it, its threads stay there. They were moved all the
  same, and a command that was running was cut off and started again.
- A project that you restored on another machine stays there when its first machine is back. What that machine still said
  of the project could have it carried back.
