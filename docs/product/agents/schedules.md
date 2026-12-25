# Schedules and scripts

Work that runs on a timer, as an agent's goal or a script.

## Schedules

`project/schedules` (the service; it reaches the rest of the broker through its `Host` interface),
`project/cronexpr`. A schedule is a trigger, an action, where
it runs, a grant and a policy:

| Part | Fields |
| --- | --- |
| Trigger | `cron` (5 fields, in `tz`), `every` (`15m`, `6h`) or `at` (one RFC 3339 time) |
| Action | `kind: agent` with a `goal` (opens a thread labeled "Scheduled · Every day 08:00"), or `kind: script` with a command run in the repo, a `timeout_s` (default 600) and a `runtime` |
| Where | Any machine, or a `machine` it prefers: placed there first when it fits, elsewhere when it does not |
| Grant | `secrets`, `egress` hosts, `commands` |
| Policy | `overlap` (skip, queue, replace, allow), `catchup` (none, latest:1h, all:6h), `retries` on infrastructure failure (default 2), `notify` (always, on_failure, never; `digest`, from when there was a daily brief, reads as never) |

```mermaid
flowchart TD
  tick["The computer that holds the project looks every second"] --> due["A time has come: its run is recorded, with the schedule's next time"]
  due --> ov{A run of it still going?}
  ov -- "overlap: skip" --> sk[skipped]
  ov -- "queue, replace, allow, or none running" --> kind{Action}
  kind -- agent --> th["A thread labeled Scheduled, with the goal"]
  kind -- script --> sc["The script harness, in the sandbox or on the host"]
  th --> r1[succeeded or failed]
  sc --> r2["succeeded, failed, or timed_out (exit 124)"]
  kind -- "no machine could begin it" --> again["failed, and its next attempt is queued"]
  again --> kind
  missed["missed: a fire time the catch-up policy drops"]
```

- A schedule you make or change in an app is active at once. One the coordinator makes or changes stands in the Agenda
  and in its project's Schedules, where you can pause it, and is active at once when it is an agent schedule naming no
  connection; a script schedule, or one naming a connection, waits for you (`pending_approval`, no next run, `run_now`
  refused) with a card in the Inbox that says what it runs and which connections it uses
  ([single-writer](../../projects/finished/single-writer/README.md), D3). Allow and it is active (and its connections
  reach its runs, as you allowed them); Don’t Allow and it is paused. A decision counts only while the schedule still
  says what its card showed: a newer change has a card of its own, and the older one goes. Saving it in an app,
  pausing or deleting it takes its card away too. An update keeps a paused schedule paused. What it runs then, or what
  you did not allow, runs only once you resume the schedule, save it or run it yourself: the coordinator's
  `schedule_run_now` is refused (`allowed`). Only you can delete one.
- A schedule is a file in the project's repository, `.zeus/schedules/<name>.yaml`, following its row
  (`project/schedules/files.go`): a change made in an app or by the coordinator writes the file, and nothing is read
  back from git. A schedule file changed on the branch outside the app is held for you
  ([storage.md](../infrastructure/storage.md#one-writer)): kept, an edited file changes its schedule, which runs at
  its new time and keeps its history, a file added is a new schedule saved by you, and a file removed deletes its
  schedule; until then the schedule stays as it was. A kept file stays as it was written (`schedules.rendered`
  remembers what its row renders to), so the mirror rewrites it only after the row changes. The coordinator keeps its
  `schedule_*` tools, since it has no file tools; a thread asks the coordinator to change a schedule.
- The apps make and change one with `schedule.set`, run, pause, resume or delete it with `schedule.act`, and read its
  history with `schedule.runs` ([protocol](../infrastructure/protocol.md#requests)).
- The computer that holds the project looks every second (`Service.Tick`). What is still to be done for a run stands in
  the records alone, so a restart, a crash or an update at any moment neither forgets one nor begins it twice: a run is
  recorded together with the schedule's next time, gets its thread together with its link to it, and leaves its next
  attempt together with its end (`Service.GoOn`). Runs due on the hour wait up to a minute (`-schedule-jitter`), so that
  they do not all begin at once.
- A run is over once its thread is done, failed or between turns, also when you resolve the thread; one that is paused
  or waits for a machine keeps its run open. Of a schedule the oldest open run has its turn and the others wait for it,
  unless `overlap` is `allow`. With `replace` an older run fails as "replaced by a newer run", and what its thread is at
  ends wherever its machine is. A run that has not begun is skipped when the coordinator has changed what it runs
  meanwhile and you have not allowed that.
- Unattended runs never wait on you: a step that would confirm with you (the short list in
  [approvals.md](approvals.md#approvals-and-policy)) is refused at once, with a line in the run's log and no card.
- Run states: `queued`, `running`, `succeeded`, `failed`, `timed_out` (exit 124), `missed`, `skipped`. Script output
  is the run's log in the schedule's history; agent runs link to their thread. Events go on `schedules:<project>`.
- `schedule.list` with no project lists every project's schedules (the [Agenda](../apps.md#schedules)): the broker's
  own and those of each computer that holds projects (`Routed.everywhere`). Each listed schedule carries its last 14
  runs newest first, without logs (`recent`, for the Agenda and the marks on a schedule's page), and its fire times
  over the next two days, at most four (`upcoming_ms`); a paused schedule has none, and carries when it was paused
  (`paused_ms`, kept across edits, cleared on resume).

## Scripts

The `script` harness (`adapters/script`) runs one shell command for a schedule: its output is streamed as one
terminal tool call, its exit code decides the turn, and the time limit (default 600 s) ends it with exit 124
(`timed_out`). It runs beside the daemon as an agent does, so a restart or an update does not end it
([workers.md](../infrastructure/workers.md#agents-that-outlive-the-daemon)); after a restart of the computer the command
runs again from its beginning. Scripts run in the bubblewrap sandbox where the machine has one, or on the host where you allowed
`host_scripts` ([sandbox.md](../infrastructure/sandbox.md#sandboxing)). Switching a schedule to the `host` runtime
asks for no approval today ([gaps.md](../../engineering/gaps.md#machines-and-operations)). Script threads are hidden; their output is the schedule's
run history.
