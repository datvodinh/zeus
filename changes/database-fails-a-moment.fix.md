### Everywhere

- When you open the app while your server starts again, or while its database is away for a moment, it tries again until
  the server is back. The iPhone and Mac apps asked for the server's address or showed the sign-in page, and the web app
  stayed empty.

### Daemon

- When the database of a project fails for a moment, for example because Docker or Postgres is updated, the agents at work
  go on. Those of a machine that reported in at that moment were cut off and began again.
