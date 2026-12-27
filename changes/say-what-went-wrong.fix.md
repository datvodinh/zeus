### Everywhere

- When something fails, the app says why instead of only that it failed: starting or deleting a project, loading the
  repositories, opening a file or an artifact, and sending a message.
- A machine whose daemon is too old for a request says so, with both versions.

### Web and desktop

- A search that failed says so instead of showing nothing.

### Broker

- The log has a line for each app request that failed, with its method and the reason.
- A database that does not answer is no longer reported as "no such project" or "no such thread".
