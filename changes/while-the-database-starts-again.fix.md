### Broker

- While Postgres starts again, or has no connection to give, whoever asks for something waits a moment for it. In that
  moment your settings could look like those of a new server, and what you then changed or always allowed could replace
  what you had set before.
- Two changes of your agents or saved rules in the same moment are both kept.
- Recovery codes are shown only once they are kept.
- Letting scripts run outside the sandbox asks for your passkey also when the machine cannot be looked up at that moment.
- A thread whose machine cannot be looked up at that moment waits for its secrets instead of starting without them.

### Daemon

- A coordinator stays on the machine that you chose when the database fails for a moment.
- A thread that goes on on another machine starts there only once its saved work can be looked up, and a scheduled script
  once it is known whether it has to stay in the sandbox.
- A model that you pick while the database fails is refused instead of never reaching the agent.
- A thread no longer stays "working" with nobody at work when its machine comes back while the database fails.
- A machine whose settings change all the time looks for new commits on a project's branch as often as any other, and
  tries again to push what it could not push.
