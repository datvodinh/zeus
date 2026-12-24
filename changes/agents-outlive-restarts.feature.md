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

### Daemon

- An update no longer waits until no agent works. Scheduled scripts, the computer-use agent and the desktops that agents
  use go on through it too.
- `AGENT_CORE=0` in a daemon's environment brings back how agents ran before, for the threads on that machine.
