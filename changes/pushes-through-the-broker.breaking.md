### Everywhere

- An agent's computer no longer holds a GitHub key that can write. A thread's pushes go through the broker, which takes only the thread's own branch, `thread/<id>`: a push to the integration branch, the default branch or another thread's branch is refused.
- A thread works only in its project's repository: the coordinator can no longer start one in another project's.
- A repository belongs to one project across every workspace of a broker. New Project refuses a repository another workspace's project has, without saying whose it is.

### Broker

- The daemon listener has a push gate (`/v1/push/{owner}/{name}`). The GitHub App's token that writes never leaves the broker: computers get tokens that only read.
- The broker changes a project's repository (a commit, a branch, a pull request, a merge) only for the computer that holds the project.

### Daemon

- Git in a thread's run and in an editor session reads with a token that cannot push, and pushes through the broker's gate with a permit for the thread's branch.

### Upgrading

- Offer this version's daemon as soon as the broker runs it (sign it into the broker's downloads folder, as `docs/product/infrastructure/updates.md` says under Self-update). A computer whose daemon is older gets a token that cannot push, so its threads' pushes are refused until it updates.
