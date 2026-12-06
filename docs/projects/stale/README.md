# Stale projects

Projects that stopped moving before they finished. A project lands here when its folder has had no real commit for 14
days or more and its work is neither shipped nor driven. A commit that only renamed paths across the tree does not
count as activity. Nothing here is deleted and nothing here is frozen: a stale folder is still a project folder, kept
apart so that [projects/](../README.md) lists only the work someone is driving.

A stale project leaves this folder in one of two ways:

- **Revived.** `git mv docs/projects/stale/<name> docs/projects/<name>`, restore its row in
  [projects/README.md](../README.md), and refresh the status header before new work starts.
- **Finished.** Stage 6 of the [framework](../framework.md#stage-6-finish): current-state pages written, what is left
  open named, then `git mv` into [finished/](../finished/README.md).

| Project | What it is | Last activity | State when shelved | What would revive it |
| --- | --- | --- | --- | --- |

None yet.
