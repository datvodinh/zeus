### iPhone, iPad and Mac

- Run Outside the Sandbox asks for Face ID or your passkey when you turn it on. An older version of the app cannot turn it on any more.

### Web and desktop

- Run Outside the Sandbox asks for your passkey when you turn it on.

### Broker

- It keeps a worker's editor and idle time as settings and sends them to the worker. No app shows them yet.

### Daemon

- It finds the editors installed on the computer and takes which one to offer, and when to close idle sessions, from the broker. The `-editor` and `-idle` flags still win, and `-lock-settings` takes nothing from the broker.
