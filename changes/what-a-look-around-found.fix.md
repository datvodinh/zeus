### Everywhere

- "What changed" lists only what the agent changed. It also counted files of the repository that look like secrets, such
  as `.env.example`, as deleted, and a thread that moved to another machine lost them there.
- Agents no longer ask you to connect more repositories to a project, which the app cannot do. They pass work in another
  repository to the project that has it, or tell you that it needs a project of its own.
- While your coordinator works for more than a minute, its line says how long: "Thinking, 8 min".
- A machine that keeps projects and has no thread says "Runs 1 project" instead of "Free".
- The Agenda no longer says that a machine you removed is offline.
- An agent whose use is not known says "No data yet" in the table of agents.
- "Threads see" is now "Threads can read", and "API keys, a day" is "Daily API key limit".

### Web and desktop

- "What Changed" shows gray blocks while it is read. It was empty for as long as the machine took to answer.

### Daemon

- What a thread changed is read faster in a big repository: only changed files are searched for secrets, not all.
