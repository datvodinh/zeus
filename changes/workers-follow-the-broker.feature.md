### Everywhere

- A worker that is older than its broker gets no new agents until it has updated itself. What runs on it goes on, and its
  page says which version it needs and how to install it by hand.

### Broker

- An upgraded broker fetches the signed daemons of its own version and has every worker update to them. You no longer copy
  them into the downloads folder. `RELEASE_URL` in `.env` names another place to fetch them from, or `off`.
- `mise run doctor` says when the workers cannot follow the broker's version yet.
