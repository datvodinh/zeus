### Broker

- When a project's standby has taken it over, and its own machine is back, the project returns once it has what that
  machine still did before it went away. A machine that went away again too soon could lose that.

### Daemon

- A machine whose line drops now and then is back after a second. The wait grew with every drop, up to half a minute, also
  when the connection had worked in between, and its projects were offline for as long.
- A project that is to move to another machine and waits until its agents are done no longer keeps the database busy.
- A machine whose thread goes on elsewhere no longer asks its project for it hundreds of times a second until its own agent
  has ended.
