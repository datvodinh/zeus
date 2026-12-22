### Everywhere

- Agents keep working when their computer's connection to the broker drops, also for an update of the broker. Until now
  an agent that was already running lost its tools: Claude Code had every command refused and Codex lost its agent
  tools until its process closed. A command asked while the broker is away waits for it now.
- An approval that waits in the Inbox while the broker restarts still counts: allowed afterwards, the step runs.

### Daemon

- A question an agent had asked just before the connection dropped could get the answer to another one.
- Claude Code on Linux and Mac could run a step whose approval nobody answered for 30 minutes. It is refused now.
