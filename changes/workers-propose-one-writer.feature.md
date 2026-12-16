### Everywhere

- A thread no longer changes a project's memory or files by itself: what it changes in its project files folder, and every memory entry it offers, is a proposal the coordinator accepts or rejects when the thread's turn ends. Until then only that thread sees it. A proposal made from a version the project has moved on from is never written over it.
- A change made to a project's `.zeus/` folder on GitHub, or pushed there, waits for you as a card in the Inbox: Approve keeps it, Deny puts back what the project had. Until you decide nothing reads it. A card nobody answers in 7 days is put back.
- The coordinator no longer merges a pull request that changes `.zeus/`: it reads what a pull request changes first, and asks the thread to propose those files instead.
- A schedule the coordinator makes or changes that runs a script, or uses a connection, waits for your approval in the Inbox. Its agent schedules that use no connection still start at once.
- When a computer comes back after its standby took a project over, a text file it wrote after the standby's last copy comes back with the rest of its late work, beside the report, or as an Inbox card when it had already committed it. It is the project's once merged or kept.

### Broker

- Every commit the project makes to `.zeus/` names the version of each file it was made from, and the broker refuses one when the branch has anything else there.

### Daemon

- Agents in a worktree propose a document for the project's files with `file_propose`, and leave `.zeus/` out of their commits.
- A computer back from away commits nothing to a project's repository until the broker has told it which projects it still holds.
- What waits to be committed to `.zeus/` now moves with a project to another computer, its standby's copy and its backup.
