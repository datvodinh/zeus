# The agent layer

What is done, by whom, and what each piece of work needs of a computer. A project groups work around its
repository; the coordinator is the agent you talk to by default, and the work itself is threads. Where the work runs
is [the infrastructure layer](../infrastructure/README.md)'s concern ([model.md](../model.md#two-layers)).

```mermaid
flowchart LR
  you([You])
  subgraph project [A project]
    coord[Coordinator]
    t1[Thread]
    t2[Thread]
    subgraph repo [Its repository]
      tb[Thread branches]
      int[zeus/integration]
      def[Default branch]
    end
  end
  you <-->|chat| coord
  coord -->|start_thread, message_thread| t1
  coord --> t2
  t1 <-->|"sessions_*: notify, ask, steer"| t2
  t1 -->|message_coordinator| coord
  t1 -->|"ask_user: a question in chat, thread and Inbox"| you
  t1 -->|"artifact_publish: a doc or a page every app shows"| you
  t1 -->|open_pull_request| tb
  tb -->|"pull request, merged by the coordinator"| int
  int -->|"pull request, merged by you"| def
```

| Page | What it covers |
| --- | --- |
| [projects.md](projects.md) | The project and its one repository, where all that lasts is kept |
| [agents.md](agents.md) | What an agent is and what it is handed as it starts, and what the daemon gives every worker session: its folder, the project's files, its brief and tools |
| [coordinator.md](coordinator.md) | The coordinator: what it does and cannot do, wakes, one wake step by step with its context pack, its tools, project memory |
| [threads.md](threads.md) | Threads and runs: states, messages, steps, threads that start threads |
| [approvals.md](approvals.md) | Approvals and policy, and questions: what asks a person and how it is answered |
| [communication.md](communication.md) | How agents talk: notices, sessions talking to each other, what they may say |
| [schedules.md](schedules.md) | Schedules, and the scripts they run |
