### Daemon

- Threads of one project that start in the same moment on one machine all start, and from the newest code. Some failed
  with "could not start: git worktree", and in a checkout of your own some started from old code without saying so.
- When a machine loses its power just as a thread's worktree is made, the next threads of that repository start from the
  newest code again. They started from old code, and in a checkout of your own `git fetch` failed.
- A thread whose machine's program ended while its folder was made could fail to start again.
