### Daemon

- A thread in a project's repository works in a checkout of it on any computer. A computer paired without
  `-repo` used to start the agent in an empty folder; the daemon now clones the repository itself, under
  `work/repos/`, and the thread starts from the project's integration branch. A repository that cannot be cloned
  fails the run with the reason.
