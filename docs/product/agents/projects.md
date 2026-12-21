# Projects

A project is the unit people think in, and its repository is its core and lasting memory.

## The project and its repository

A project is the unit you think in: what you are working on and who works on it. Its git repository is its core
and its lasting memory, the agents' included; it is hosted on GitHub today, and the host is an adapter that GitLab
or another can fill. Work lands there as pull requests; the coordinator merges them into the project's
integration branch, and only you merge into the default branch. Project memory is files in `.zeus/memory/`, one
entry a file ([coordinator.md](coordinator.md#project-memory)). `.zeus/` has one writer: threads propose, the
coordinator or you decide, and a change made there outside the app waits for you, or for the coordinator when it
is memory ([storage.md](../infrastructure/storage.md#one-writer)). How far the rest of `.zeus/` is built is in
[gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06).

A project runs threads on the computer its coordinator runs on and on the machines you allowed it; any other
computer asks first, once for a thread or always for the project
([approvals.md](approvals.md#a-project-asks-to-use-a-machine)). Its settings list every computer under Machines.

```mermaid
flowchart TB
  p[Project] --- repo[(Its one git repository)]
  p --- c[Coordinator]
  p --- th[Threads]
  repo --- def["Default branch: only you merge into it"]
  repo --- int["zeus/integration: the coordinator merges threads' pull requests"]
  repo --- z[".zeus/: instructions, memory entries, thread summaries, committed by one writer"]
```
