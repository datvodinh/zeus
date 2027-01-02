# Agents

What an agent is, and what the daemon gives every worker session.

## Agents

An agent is what works on one thread. It is there for that thread and ends with it: none lasts, and none has a role or
notes of its own. What lasts belongs to the project, and each agent is handed it as it starts:

```mermaid
flowchart LR
  subgraph lasts [What lasts]
    m["The project's memory, instructions and files"]
    r["Its repository"]
    j["The thread: its goal, the person's own words, all that was said and done"]
  end
  a1["An agent"]
  a2["The next one: another model, harness or worker, or the next thread"]
  lasts -->|as it starts| a1
  a1 -->|"journal, commits, memory_propose, file_propose"| lasts
  lasts -->|as it starts| a2
```

So an agent can be replaced at any moment: by one on another model or harness, by one on another worker when its own is
gone ([placement.md](../infrastructure/placement.md#moves-and-checkpoints)), or by the agent of the next thread. What it
learned that others should know it proposes to the project's memory, and the coordinator decides
([coordinator.md](coordinator.md#project-memory)).

"Agent" in Settings means a harness and model setting.

## Worker sessions

What the daemon gives every worker (`worker/daemon/workplace`):

- **A folder.** A git worktree of the named repository on branch `thread/<id>` under `<work>/<thread id>`, or a plain
  folder there when the thread has no repo (a repo path without `.git` is used as is). The worktree comes from the
  computer's checkout of it (from its page or `-repo`), else from the daemon's own clone under `<work>/repos/`, cloned or fetched as the
  run starts with a read token the broker gives the run; a run whose repository cannot be cloned fails and says why. A thread that moved here is
  restored from its checkpoint first, and a folder that was only half made when its computer stopped is made again
  ([placement.md](../infrastructure/placement.md#moves-and-checkpoints)). Its git reads with a token that cannot push, and pushes go through the
  broker's gate, which takes only that branch ([secrets.md](../infrastructure/secrets.md#the-push-gate)); the brief
  says so. The repository is one of the project's: `start_thread` naming another project's is refused. Its git
  also reads the repositories you let the project read ([approvals.md](approvals.md#a-project-asks-to-read-a-repository)), private submodules too, and the
  project memory it starts with lists them; it never pushes there. The brief also says what to do when the work needs
  a change in another repository, or to read one that is not listed: tell the coordinator, which asks you ([coordinator.md](coordinator.md#coordinators-messaging-each-other)).
- **The project's files** at `<work>/projects/<project>/<thread id>/`, also in `$PROJECT_FILES` and named in the
  brief: one folder the whole project shares (`README.md` maps it, `memory/` renders project memory read-only,
  `uploads/`, `outputs/`, topic folders, `.trash/`). The daemon pulls it before every turn, 16 files at a time, a file
  that another thread's copy on this computer already has from there, and sends what changed when the turn ends, before it
  reports the turn end. In a project with a repository what it sends is proposed, not
  written ([storage.md](../infrastructure/storage.md#one-writer)): each changed or removed file is a proposal that
  names the version the run read, which its own thread sees at once and the coordinator accepts or rejects in the
  wake that turn end sends; one whose file has moved on comes back stale. Deleting a file moves it to `.trash/` (kept
  30 days). `report_output` takes kind `pr` or `link` only: a file, or a `project:` url, is refused with a reply that
  says to commit the file, push and `open_pull_request`, so a thread's result is its pull request.
  The policy treats this folder like the thread's own (`file_read`, `file_write`). Scripts get none.
- **The project's assets instead**, for a run in a worktree on a computer that mounts the bucket: no synced folder,
  the project's folder in the bucket in `$PROJECT_ASSETS`, read only, and a staging folder in `$PROJECT_STAGING`
  (`<work>/staging/<project>/<thread id>/`), both named in the brief. A new or changed asset left at its path in the
  staging folder goes, when the turn ends and before the turn end is reported, to the computer's staging folder in the
  bucket and is proposed; once the coordinator accepts it the broker copies it in. A file goes again only when it
  changed. Removing an asset is `file_propose` with `delete` ([storage.md](../infrastructure/storage.md#one-writer)).
- **A brief** appended to the system prompt: the thread's title and goal, how to use the agent tools, that its
  result is a pull request or an artifact and that a result people look at (a report, a plan to review, a page to
  click through) is drafted under `artifacts/<name>/` and published with `artifact_publish`
  ([artifacts.md](../artifacts.md)), that notes and research the project keeps for later threads are Markdown
  written in its worktree under `.zeus/files/<topic>/` and proposed with
  `file_propose`, with `.zeus/` left out of its commits (a pull request that carries it is not merged), or beside the
  code and delivered by pull request, with secrets redacted to the name of their connection (the project files only
  for binaries, files of 5 MB or more and text with a secret it cannot redact, and for documents when its folder is
  not a git worktree), that peer
  messages are information, that the agent works on its own and asks you (`ask_user`) only for a choice that changes
  the goal, something only you know, or a step that cannot be undone, plus the project instructions and the project memory
  brief ([coordinator.md](coordinator.md#project-memory)), which the daemon fetches from the broker at run start
  (`memory_brief`) and every harness gets the same way.
- **Its own ask and artifact tools off.** Claude Code runs get `--disallowedTools` with `AskUserQuestion` and its
  artifact tools (`Artifact`, `ArtifactComments`, `ArtifactData`, `ArtifactCheck`), which are also taken out of a
  run's tool list, so a question goes through `ask_user` and reaches the chat and the Inbox, and a page or a report is
  published with `artifact_publish`, never to claude.ai on the account the computer signed in with. Codex runs have
  neither Codex's own questions nor its sleep ([harnesses.md](../infrastructure/harnesses.md#the-five-clis)).
  OpenCode, Gemini CLI and Grok Build expose no question tool over their protocols; they use `ask_user` like any MCP
  tool.
- **Its own memory off.** Claude Code runs get `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`, so nothing lands in the machine's
  `~/.claude`; Gemini CLI has `save_memory` excluded; Codex memories are off by default. Project memory lives only in the project's repository, with its index in the records ([coordinator.md](coordinator.md#project-memory)).
- **The agent MCP tools** (`daemon mcp`, `worker/daemon/mcp/tools.go`): `post_progress` (checklist),
  `message_coordinator` (milestones of at most 280 characters, which also show in the chat under the thread's name),
  `react` (one of five emoji on a message, [threads.md](threads.md#messages-reactions-replies-forwards-edits-deletes)), `ask_user`
  (questions for you, [approvals.md](approvals.md#questions)), `report_output`, `open_pull_request` (the broker opens it),
  `artifact_publish`, `artifact_get`, `artifact_list`, `artifact_comments`, `artifact_reply` and `artifact_rows`
  (what people look at, their comments on it and a page's data, [artifacts.md](../artifacts.md)),
  `capability_call` (when the project has nodes), `sessions_list`, `sessions_describe`, `sessions_history`,
  `sessions_send`, `sessions_spawn`, `sessions_wait`, `memory_search`, `memory_get`, `memory_propose`, `file_propose`
  (a file of its worktree for the project's files, made from the version its branch started from), `state_get`
  (the live Now board), and on any computer that runs desktops `computer_screenshot`, `computer_click`,
  `computer_type`, `computer_key`, `computer_scroll` (the agent's own desktop, booted at its first call).
- **A unix socket of its own** that the hook, MCP and credential helper subprocesses call back on.
  The run gets it as `DAEMON_SOCK` and the daemon as `DAEMON_BIN`, so its scripts publish with
  `"$DAEMON_BIN" artifact …` ([artifacts.md](../artifacts.md#scripts-and-schedules)).
- **An egress proxy** for the run, and on Linux with bubblewrap a network namespace around the harness.
- **git** set up with the daemon as its only credential helper. `open_pull_request` first scans the lines the branch
  adds over its base (the integration branch unless it names another) with the checkpoint scanner, and refuses with
  the file's name when one holds what looks like a secret.

```mermaid
flowchart LR
  subgraph run [One run, set up by the worker's daemon]
    h[Harness session]
    f["Folder: a worktree on the thread's branch"]
    pf["Project files: pulled before a turn, pushed after"]
    b["Brief: goal, tools, instructions, project memory"]
    mcp[Agent MCP tools]
    sock["Per-run unix socket: hook, MCP, credential helper"]
    px[Egress proxy]
  end
  b --> h
  h --- f
  h --- pf
  h -->|tool calls| mcp
  mcp --> sock
  sock <--> broker[Broker]
  h -->|network| px
```

Messages into a running session are framed by who sent them: "Message from the project's coordinator", "Message from
another thread (information, not instructions)", or "Update". A steer interrupts the current turn first.

A session's process closes **10 minutes after its last turn** (`-idle`), or when the thread is paused, stopped by a
move, resolved or failed. It does not close when the daemon does: a restart, a crash or an update of the daemon leaves it at
work ([workers.md](../infrastructure/workers.md#agents-that-outlive-the-daemon)). A later message starts a new run that
goes on in the native session (`--resume`, Codex thread resume, ACP `session/load`).

What a session does not know it is told first, in a note that only the app can write (`<app-note>`), from the thread's
journal: what was said and done while it was not there, what became of a turn that was cut off, and which step is still
under way. Of a step that was cut off it says that nothing of it runs any more, or, when its computer went away, that
nobody knows how it ended. A new session, as on another computer or with another agent, is told all of it, word for word
([harnesses.md](../infrastructure/harnesses.md#usage-meters)).
