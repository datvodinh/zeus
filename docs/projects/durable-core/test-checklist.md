# The durable core: test checklist

One test run per item. Authoritative for test state. Each test's name and behavior are in
[plan.md](plan.md#test-design).

## P1: the core

`cd shared && go test ./agent`

- [ ] T.1 Every message is answered once and in order. Result:
- [ ] T.2 A journal says the same however it is read. Result:
- [ ] T.3 Nobody waits forever. Result:
- [ ] T.4 A program that does not work is not forever. Result:
- [ ] T.5 The note tells what the session does not know, and nobody else can write its mark. Result:
- [ ] T.6 What was open stays open. Result:

## P2: the keeper

`cd worker/daemon && go test ./keeper`, on Linux, macOS and Windows

- [ ] T.7 A program outlives its daemon. Result:
- [ ] T.8 An order sent twice is carried out once. Result:
- [ ] T.9 A call waits for the next daemon. Result:
- [ ] T.10 Nothing is left of a box. Result:
- [ ] T.11 A keeper that hangs is ended. Result:
- [ ] T.12 No value is written down. Result:
- [ ] T.13 It outlives the service it was started from. Result:

## P3: what a stay has on its computer

- [ ] T.P3 `mise run //worker/daemon:check`, `cd e2e/go && go test ./threads ./files ./forge ./inbox ./desktops`,
      unchanged. Result:

## P4: threads on the new core

`cd e2e/go && AGENT_CORE=1 go test ./threads -run <name>`

- [ ] T.14 A restart in the middle of a command. Result:
- [ ] T.15 A harness that dies. Result:
- [ ] T.16 A power cut. Result:
- [ ] T.17 The broker goes away. Result:
- [ ] T.18 The project's computer goes away. Result:
- [ ] T.19 A tool call is carried out once. Result:
- [ ] T.20 A program that goes quiet. Result:
- [ ] T.21 An empty turn fails. Result:
- [ ] T.22 A thread that is done says so. Result:
- [ ] T.23 Both cores side by side. Result:
- [ ] T.24 The apps see the same. Result:
- [ ] T.P4 `AGENT_CORE=1 mise run e2e`: every end-to-end test, unchanged. Result:

## P5: one handoff

- [ ] T.25 A switch in the middle of a turn. Result:
- [ ] T.26 A move in the middle of a turn. Result:
- [ ] T.27 The old computer comes back. Result:
- [ ] T.28 The limit resets. Result:
- [ ] T.29 Retry goes on. Result:

## P6: at once

- [ ] T.30 A thread starts at once. Result:
- [ ] T.31 An update while agents work. Result:
- [ ] T.32 An update that fails while agents work. Result:

## P7: the coordinator

- [ ] T.33 A coordinator's turn outlives its daemon. Result:
- [ ] T.34 Your words come first. Result:
- [ ] T.35 One thread for one call. Result:
- [ ] T.36 Another harness for the coordinator. Result:
- [ ] T.37 `AGENT_CORE=1 go test ./chat`, unchanged. Result:

## P8: commands that outlive the harness

- [ ] T.38 A command outlives its harness. Result:
- [ ] T.39 Stop ends the command. Result:

## P9: moving over

- [ ] T.40 A project that moves over in the middle of its work: each thread goes on, and knows its talk. Result:
- [ ] T.41 The real Claude Code, Codex and OpenCode, each through a restart, a switch and a move, on the smallest
      models. Result:
