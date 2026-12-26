### Daemon

- A scheduled run is no longer forgotten when a restart, a crash or an update comes just as it is due, or before its
  next attempt after a failure.
- Resolving a scheduled thread while it works no longer keeps its schedule from ever running again.
- A scheduled run that is refused a thread says so in the chat, like any other that fails.
- A run that a newer one replaces ends also when its machine is away at that moment.
- The coordinator can run a paused schedule only with a script and connections that you allowed.
