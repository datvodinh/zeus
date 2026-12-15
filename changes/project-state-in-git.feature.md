### Everywhere

- A project's schedules and policy are files in its repository (`.zeus/schedules/`, `.zeus/policy.yaml`). A pull
  request that changes the policy waits for you in the Inbox before the coordinator may merge it.
- In a project with a repository, text files live in the repository and every other file is an asset in the
  project's bucket folder. Git's history replaces versions, Recently Deleted and conflict copies there.
- A thread hands over a result as a pull request or a link, never as a file. The Library filters are All, PRs and
  Links.

### Daemon

- A standby computer keeps a clone of the project's repository.
- Workers mount the workspace's assets with keys of their own.
