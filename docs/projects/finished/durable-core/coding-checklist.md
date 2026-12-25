# The durable core: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner (D1 to D6). 2026-12-23: all of it, core architecture only.
- [x] G.2 Prototypes: none, because no screen changes. 2026-12-23.
- [x] G.3 Plan and checklists. 2026-12-23: approved with the spec; the owner wants no stop between parts or stages.

## P0: three faults of today's core

- [x] P0.1 A coordinator's turn outlives its connection. 2026-12-23,
      [pull request 297](https://github.com/datvodinh/zeus/pull/297), contract v1.93.
- [x] P0.2 A broker that hangs starts itself again. 2026-12-23,
      [pull request 298](https://github.com/datvodinh/zeus/pull/298).
- [x] P0.3 A thread's folder is whole or made again, and what you wrote waits for an agent. 2026-12-23,
      [pull request 299](https://github.com/datvodinh/zeus/pull/299).

## P1: the core

- [x] P1.1 Lines, items and `Read`. Tests: T.2. 2026-12-23. In `worker/daemon/agents/agent`, not in `shared/`: the
      project side needs only what stands outside a line's body.
- [x] P1.2 `Next`. Tests: T.1, T.3, T.4, T.6. 2026-12-23. The limits are 5 minutes to start, 30 without a word and 3
      hours in a step; the first plan had 5 and 45, and a model can think for longer than 5.
- [x] P1.3 The note to the next program. Tests: T.5. 2026-12-23.
- [x] P1.4 The world of the made-up stories: computers, keepers, harnesses, a project side, connections. Tests: T.1.
      2026-12-23.
- [x] P1.5 The loop around `Next`, and how a stay begins. Tests: T.1, T.42 to T.47. 2026-12-23. Planned for P4, moved
      here so that the stories run what the daemon will run.

## P2: the keeper

- [x] P2.0 The adapters: a session opens without a message, Claude Code says which messages it has read
      (`harness.Reader`), an interrupt right behind a message is not lost, and every CLI that can be told waits long
      enough for our tools. Tests: the adapters' own. 2026-12-23. Checked against the real Claude Code, Codex and
      OpenCode.
- [x] P2.1 The process: programs, records, orders (`keeper/keeper.go`, `program.go`, `records.go`, `serve.go`), the
      daemon's side of it (`box.go`, `line.go`) and the command, `daemon keep`. Tests: T.7, T.8. 2026-12-24.
- [x] P2.2 Calls that wait: tools, hooks, approvals, hosts, credentials (`keeper/ask.go`). A call that a program gives
      up is over for whoever works on it too (`toolsock`, `mcpstdio`). Tests: T.9. 2026-12-24.
- [x] P2.3a What a program talks to is one package, `worker/daemon/doors`: tool socket and hooks, git's credentials,
      way out, SSH agent, the file of values. The runs of today's core use it. Tests: its own, and the ones there
      were. 2026-12-23.
- [x] P2.3 The keeper holds them, and the push gate's bytes go through the daemon. A value that was renewed stays hidden
      (`runenv.Redactor.And`), and the arguments of a call have a mark in its place that only this call can turn back
      (`doors/veil.go`). Tests: T.9, T.12. 2026-12-24.
- [x] P2.4 The box: a control group, a session, a job; found and ended after any stop (`keeper/apart`). Every harness
      starts in the group it is given (`harness.Spec.Group`). Tests: T.10, T.11, T.13. 2026-12-24.
- [x] P2.5 Its tests on GitHub's macOS and Windows machines (`native.yml`). macOS says who started a process also when
      that one is gone, so what is ended there is found by the system's own ids and nobody is stopped first. 2026-12-24.

## P3: what a stay has on its computer

- [x] P3.1 Folder, lease, env file, project files, briefs and checkpoints out of `runner`, into
      `worker/daemon/workplace`. Tests: the ones there are, moved with it. 2026-12-24.
- [x] P3.2 Tools, desktops and sign-in out of `runner`, into the same package. The hooks came out with the doors
      (P2.3a). Tests: the ones there are, moved with it. 2026-12-24.

## P4: threads on the new core

- [x] P4.1 Wire: `AgentLine`, `AgentItem`, `RunLines`, `JournalGet`, ids on calls, the daemon's fact. Contract v1.96.
      2026-12-24.
- [x] P4.2 The journal (`agents/disk`): `agents.db`, one file, on the disk first. SQLite written in Go, so there is
      nothing to install and it builds for all six platforms; the daemon grows from 33 to 38 MB. Tests: T.14, T.16, and
      `TestAJournalIsWhatWasWritten`. 2026-12-24.
- [x] P4.3 The loop (`worker/daemon/agents`): journal, keeper and project side of each agent that is here. Tests: T.14,
      T.15, T.20, T.21, and random stories, `TestAnAgentGoesOn`. 2026-12-24.
- [x] P4.4 The project side: `agent_journals`, `agent_mail`, `agent_lines`, `agent_calls`, `projects.core`
      (`project/journals`, `project/threads/journal.go`, `project/inbox/wait.go`). Tests: T.17 to T.19, T.22. Two faults
      of today's core were found by its tests and are fixed for both: a thread that was put to rest while its agent said
      something went back to work, and one that started as its computer came online did not run. 2026-12-24.
- [x] P4.5 Both cores side by side, and `AGENT_CORE` for test stacks. Tests: T.23, T.24, the whole suite. 2026-12-24.

## P5: one handoff

- [x] P5.1 A switch of harness is a stay, a switch of model an item. An agent that takes over reads each earlier step
      the way it was written. Tests: T.25. 2026-12-24.
- [x] P5.2 A move carries the journal: a thread's next run waits for the computer that had the agent, at most a minute
      (`Hub.give`, `Hub.letGo`). Tests: T.26, T.27, T.51. 2026-12-24.
- [x] P5.3 A limit and a retry go on with what was open. Tests: T.28, T.29. 2026-12-24: P4 had built it.
- [x] P5.4 A folder goes on from its newest work (`agents/saves.go`, `workplace/checkpoints.go`,
      `project/threads/checkpoints.go`). Found while P4 was built, and the same in today's core: saved work that could
      not be fetched because a connection broke was given up, and the folder started from the base branch; an upload
      that ended late could become the newest one, and one that broke off was kept as whole; a save that was under way
      when its daemon ended was not made again; a folder that changed while it was saved was not saved. Today's core
      still makes a save once, at each turn's end. Tests: T.49, T.50. 2026-12-24.
- [x] P5.5 One at a time says where a thread runs, a run's begin and end are one step with its thread's state, and a
      thread that was left behind is picked up again. Not planned: the random stories found it, in today's core too.
      Tests: T.52, T.53, T.54. 2026-12-24.
- [x] P5.6 A long turn is saved on its way (`agents/saves.go`, `Limits.Save`, `Meta.Midway`). Not planned: without it a
      computer that is gone took the work of the whole turn with it. Tests: T.62. 2026-12-25.

## P6: at once

- [x] P6.1 A stay asks for the lease, the files, the brief and the repository at the same time, over one connection
      (`Place.Ready`, `link.HTTPClient`, `workplace/bring.go`, `gitclone.Shared`). Four faults of today's copy of the
      project's files, and one of a thread whose saved work cannot be restored, were found on the way and are fixed for
      both cores. Tests: T.30, `TestTheCopyIsTheProjectsButForWhatTheAgentChanged`,
      `TestThoseWhoNeedACloneAtTheSameTimeShareAFetch`, `TestAThreadStartsFromItsBaseBranch`. 2026-12-24.
- [x] P6.2 An update does not wait for agents of the new core: a daemon counts what would end with it, not who works.
      A trial that cannot open the journals ends at once, and a file that a program still runs from is put aside. Tests:
      T.31, T.32, `TestAnUpdateWaitsForARun` for today's core. 2026-12-24.

## P7: the coordinator

- [x] P7.1 Wakes are items; its turns are turns of the new core (`chat/stay.go`, `chat/journal.go`,
      `workplace/coordinator.go`). What becomes of a wake is decided in one place for both cores (`judge`). A thread's
      end is stored with the wake that tells of it, and a person's words come before news, on both too. Tests: T.33,
      T.34, T.37, T.55, T.56, `TestWhatBecomesOfAWake`. 2026-12-24.
- [x] P7.2 Its tools are carried out once, and what it said before a call is in the chat before what comes of that
      (`keeper/steps.go`). Tests: T.35. 2026-12-24.
- [x] P7.3 Its handoff, with 40,000 tokens of the talk at most. Tests: T.36. 2026-12-24.
- [x] P7.4 It sees how its computers and threads stand, and hears when a computer is gone (`chat/now.go`,
      `AgentItem.context`, `last_seen` in the mirror). Not planned: the owner asked for it (D10). Tests: T.61. 2026-12-25.

## P8: commands that outlive the harness

Left out, for the reasons in [plan.md](plan.md#p8-commands-that-outlive-the-harness).

## P9: moving over

- [x] P9.1 Scripts and the computer-use loop on the new core (`Options.Script`, `Opening.Offers`, `Spec.Call`). A
      daemon says so with `all_agents`; one that says only `agents`, as those of 1.28 and 1.29, gets the old core.
      Tests: T.58, T.59, `TestOnlyADaemonOfNowKeepsJournals`. 2026-12-25.
- [x] P9.2 A desktop is found again after its daemon was replaced (`desktops/holder`, `desktops/left.go`,
      `keeper/apart/box.go`), and the broker knows of each one that is up (`project/desktops`). An update waits for
      none. Tests: T.60. 2026-12-25.
- [x] P9.3 On for new projects (`side.Config.Core`), with `AGENT_CORE=0` as the way back for a computer. The tests of
      the project side and every end-to-end suite run on it. Tests: T.23, T.P9. 2026-12-24.
- [x] P9.4 The others move, with their talk so far: `00064_durable_core_on.sql`, `threads/talk.go`, the item `talk` and
      `AgentStay.session`. Not planned: an agent whose computer still has its session goes on in that, and is not told
      the talk. The apps' way of putting a stream's events together (`eventlog.Fold`) lost what a tool call had said
      before its end; the talk needed it whole. Tests: T.40, T.57. 2026-12-24.
- [x] P9.5 The old parts deleted, by the list in [plan.md](plan.md#p9-moving-over), on the day of the release and on the
      owner's word: no project needed them. The messages of the contract that only they used are marked `deprecated` and
      stay, since the check of the contract lets nothing go. What was found on the way: a thread that was resolved before
      its agent had begun, and opened again, began by itself; and after an update that could not connect, the last version
      had no database for its projects. Tests: T.64. 2026-12-25.
- [x] P9.6 An audit of the whole: what was written twice is written once, and what nothing ran any more is gone (160
      lines less, without tests and generated code). 2026-12-25.

## Finish

- [x] F.1 Current-state pages updated: `docs/product/agents/{agents,threads,coordinator,communication}.md`,
      `docs/product/infrastructure/{README,harnesses,hosts,workers,placement,updates,protocol,storage}.md`,
      `docs/product/interaction-contract.md`, `docs/engineering/{structure,property-tests,gaps}.md`, `e2e/README.md`.
      2026-12-24. For scripts, the computer-use loop, desktops and what the coordinator sees:
      `docs/product/agents/{coordinator,schedules,desktops}.md`,
      `docs/product/infrastructure/{protocol,workers,updates,placement}.md` and the rest. 2026-12-25.
- [x] F.2 What is left open is named, and in `gaps.md` where it is a gap: why a turn of OpenCode or Codex failed. The one
      stage after this that is not dropped, apps with a copy of their own, is not decided. 2026-12-25.
- [x] F.3 Moved to `finished/`, row added. 2026-12-25.
