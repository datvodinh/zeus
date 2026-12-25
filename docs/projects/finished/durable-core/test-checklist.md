# The durable core: test checklist

One test run per item. Authoritative for test state. Each test's name and behavior are in
[plan.md](plan.md#test-design).

## P1: the core

`cd worker/daemon && go test ./agents/agent`

- [x] T.1 Every message is answered once and in order. Result: 2026-12-23, 9,800,000 stories; 100 on every run. With
      programs that are slow to go on by themselves, 800,000 more.
- [x] T.2 A journal says the same however it is read. Result: 2026-12-23, passes.
- [x] T.3 Nobody waits forever. Result: 2026-12-23, passes.
- [x] T.4 A program that does not work is not forever. Result: 2026-12-23, passes.
- [x] T.5 The note tells what the session does not know, and nobody else can write its mark. Result: 2026-12-23, passes.
- [x] T.6 What was open stays open. Result: 2026-12-23, passes.
- [x] T.42 The project side gets every line. Result: 2026-12-23, passes.
- [x] T.43 The next daemon goes on. Result: 2026-12-23, passes.
- [x] T.44 A stay begins with one journal. Result: 2026-12-23, passes.
- [x] T.45 What a program does by itself. Result: 2026-12-23, passes.
- [x] T.46 The apps hear of every end. Result: 2026-12-23, passes.
- [x] T.47 What a stop ends. Result: 2026-12-23, passes.
- [x] Each rule taken out once: 141 rules, each noticed by one of these at the size of every run. 2026-12-23.

## P2: the keeper

`cd worker/daemon && go test ./keeper/...`, on Linux, macOS and Windows (`native.yml`)

- [x] T.7 A program outlives its daemon. Result: 2026-12-23, 24,000 cases; 100 on every run.
- [x] T.8 An order sent twice is carried out once. Result: 2026-12-23, passes.
- [x] T.9 A call waits for the next daemon. Result: 2026-12-23, passes.
- [x] T.10 Nothing is left of a box. Result: 2026-12-24, passes, with systemd, without it, and where it fails; on macOS
      and on Windows too.
- [x] T.11 A keeper that hangs is ended. Result: 2026-12-23, passes (not on Windows, where nothing can be made to hang).
- [x] T.12 No value is written down. Result: 2026-12-23, passes.
- [x] T.13 It outlives the service it was started from. Result: 2026-12-24, passes with systemd, launchd and Windows'
      task scheduler, and fails with systemd without the scope.
- [x] T.48 The core on a real keeper. Result: 2026-12-23, 12,000 stories; 100 on every run. They found that a text could
      be done twice (T.1).
- [x] Each rule taken out once: about 190 rules of the keeper and of what changed around it, each noticed by a test but
      two that none can see: that the records are synced to the disk itself, and that ending a process waits until it is
      gone. 2026-12-24. The 43 of what finds and ends processes only in a container: without one of them, a test ends
      everything on the computer it runs on.
- [x] Eight runs at once on one computer, eight times: passes. 2026-12-24.

## P3: what a stay has on its computer

- [x] T.P3 `mise run //worker/daemon:check`, `cd e2e/go && go test ./threads ./files ./forge ./inbox ./desktops ./logins
      ./connections ./artifacts`, unchanged. Result: 2026-12-24, passes.

## P4: threads on the new core

`cd e2e/go && go test ./agents`, which turns the new core on for itself

- [x] T.14 A restart in the middle of a command. Result: 2026-12-24, passes.
- [x] T.15 A harness that dies. Result: 2026-12-24, passes.
- [x] T.16 A power cut. Result: 2026-12-24, passes.
- [x] T.17 The broker goes away. Result: 2026-12-24, passes.
- [x] T.18 The project's computer goes away. Result: 2026-12-24, passes.
- [x] T.19 A tool call is carried out once. Result: 2026-12-24, passes.
- [x] T.20 A program that goes quiet. Result: 2026-12-24, passes.
- [x] T.21 An empty turn fails. Result: 2026-12-24, passes.
- [x] T.22 A thread that is done says so. Result: 2026-12-24, passes.
- [x] T.23 Both cores side by side. Result: 2026-12-24, passes.
- [x] T.24 The apps see the same. Result: 2026-12-24, twelve flows are equal on both cores, 20 times each.
- [x] T.P4 `AGENT_CORE=1 mise run e2e`: every end-to-end test. Result: 2026-12-24, 300 Go tests and 146 of the web app
      pass. What they check is as it was, but some twenty had to change how: a program outlives its daemon here, so what
      loses everything is a power cut (`PowerCut`), and a program that goes on is told the whole talk, so the fakes'
      rules for a later message stand before those for an earlier one. `codehost.TestGitHubAppFromTheApp`, which has no
      agent in it, needs a newer OpenBao than the server has; GitHub runs it.

## P5: one handoff

- [x] T.25 A switch in the middle of a turn. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.26 A move in the middle of a turn. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.27 The old computer comes back. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.28 The limit resets. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.29 Retry goes on. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.49 Saved work is fetched again. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.50 The newest work is what goes on. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.51 A thread takes its newest work along. Result: 2026-12-24, three rounds on four processors, as on GitHub.
- [x] T.52 A thread is where its agent is. Result: 2026-12-24, 39,000 stories of one thing after the other, 6,000 of
      a person and a computer at once, 45,000 short ones of any two things at once.
- [x] T.53 The project side is stopped in the middle. Result: 2026-12-24, 10,000 stories.
- [x] T.54 A computer that is gone for good is missed. Result: 2026-12-24, on both cores.
- [x] T.62 A long turn is saved on its way. Result: 2026-12-25, passes, also with 3,000 made-up stories (T.1) in which
      every third saves after 2 ms.

## P6: at once

- [x] T.30 A thread starts at once. Result: 2026-12-24, 3.2 seconds behind a line of one second each way (23.4 before), 0.4
      without one (0.5 before).
- [x] T.31 An update while agents work. Result: 2026-12-24, passes by itself and under a service manager (Linux). Before,
      the update was not taken until the agents were done.
- [x] T.32 An update that fails while agents work. Result: 2026-12-24, passes.

## P7: the coordinator

- [x] T.33 A coordinator's turn outlives its daemon. Result: 2026-12-24, passes.
- [x] T.34 Your words come first. Result: 2026-12-24, on both cores.
- [x] T.35 One thread for one call. Result: 2026-12-24, passes.
- [x] T.36 Another harness for the coordinator. Result: 2026-12-24, passes.
- [x] T.55 A coordinator is done with each thing once. Result: 2026-12-24, 1,000 stories; two faults were found with them.
- [x] T.56 The coordinator hears once of a thread that is done. Result: 2026-12-24. Before, it did not in 30 of the 139
      places where the project side was stopped.
- [x] T.37 `AGENT_CORE=1 go test ./chat`, unchanged. Result: 2026-12-24, on both cores. What the tests check is as it was;
      the older daemon of the schema tests now runs with the core of its time.

- [x] T.61 What the coordinator sees, and a computer that is gone. Result: 2026-12-25, passes, with a computer that is cut
      off in the middle of a thread.

## P9: moving over

- [x] T.40 A project that moves over in the middle of its work: each thread goes on, and knows its talk. Result:
      2026-12-24, passes, with an older version first and today's after it.
- [x] T.57 What an agent from before the journal is told. Result: 2026-12-24, passes, and 25,000 made-up stories (T.1), of
      which half begin with such an agent. They found that a program which was never given a turn made its session count
      as one with words that nobody has read.
- [x] T.58 A script and a restart. Result: 2026-12-24, passes: before, the script started again from its beginning.
- [x] T.59 The computer-use agent, over a restart and a power cut. Result: 2026-12-24, passes.
- [x] T.60 An agent's desktop, over a restart, a crash, a power cut and a time without a connection. Result: 2026-12-24,
      passes. Two faults of today were found: after a dropped connection the desktop was shown nowhere, and after a restart
      of its daemon the picture stood still.
- [x] T.63 The agents, their folders and their saves on each system. Result: 2026-12-25, passes on Windows 11. It found
      that no thread in a git repository could start there since 1.24.4. On macOS they run for the first time with the
      release's own run.
- [x] T.64 From the old core to the only one that is left. Result: 2026-12-25, passes. By hand, with the released
      programs of 1.29.0 and 1.30.0 changed for these in the middle of a turn, the broker first and the daemons at once
      or after a while: an agent with a journal worked on in the same program, one without went on in its session, and
      each knew what had been said, also to another harness. It found that a message was lost which an agent without a
      journal had been given and had not read yet; it is told again now. Back to 1.30.0 in the middle of a turn: the same
      program worked on through both changes. Twelve flows of a person with a thread, played on 1.30.0 and on this: the
      apps are sent the same, event by event.
- [x] T.P9 `mise run e2e`, and once more with `AGENT_CORE=0`: every end-to-end test. Result: 2026-12-25, with the new
      design in: 327 Go tests and 152 of the web app pass on each core.
- [x] T.41 The real Claude Code, Codex and OpenCode, each through a restart, a switch and a move, on the smallest
      models. Result: 2026-12-24, on Linux. Claude Code 2.1.336, OpenCode 1.19.6 and Codex 0.179.0 (which ran with a
      scripted model, as it was not signed in): a command goes on through a restart and runs once, and after a power
      cut the agent does only what is missing. After each switch and each move the agent knew what the one before it had
      been told and what its commands had printed. Claude Code as the coordinator went through a restart, a power cut
      and a switch to OpenCode and back. Two things were found: with this OpenCode the list of models was empty, and
      Claude Code writes an answer of its own into the session of a turn that was cut off, of which an agent once spoke
      to the person. Gemini CLI and Grok Build were not tried.
