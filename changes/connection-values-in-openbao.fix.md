### Broker

- A new connection's name is letters, digits, `.`, `_` and `-`, with `/` between parts, like `stripe/deploy-key`. A connection named before keeps its name, and a name holding `?`, `#` or `%` no longer reads or overwrites another connection's values.
- Two saves of one connection at the same moment no longer lose a value: the second is refused with "changed while you saved it", to open it again and save.
- A save or a delete that OpenBao refuses leaves nothing half done: the connection is not made, or stays listed so you can delete it again.
- A run whose thread is allowed a connection OpenBao cannot read fails at its start with "the connection … could not be read from OpenBao", rather than start without its values.
- `broker workspace remove` deletes the workspace's connection values and GitHub token from OpenBao; only its Transit keys are left for you to delete.

### Daemon

- A connection allowed during a run whose values the broker cannot give tells the agent so, instead of leaving its variables missing without a word.
