# Checked models

Small TLA+ models of the parts of the system where the order of events decides whether it is right. Each `.tla` file
names the code it models at the top and ends with the rules it checks. The TLC model checker tries every order of
events within the bounds in the `.cfg` file and either finds none that breaks a rule or prints the shortest one that
does.

A model is not the code. It proves the design; the end-to-end test named beside each rule checks that the code
follows it.

| Model | What it covers | Rules | Test |
| --- | --- | --- | --- |
| `Runs.tla` | One thread, its runs and the computers they run on: messages, placement, moves, pause and resolve, sockets that drop, daemons that die, restarts of the project side | One active run per thread; a paused or resolved thread has none; a run shown as running is alive after a heartbeat; an ended run stays ended; a held message is never forgotten, a restart included | `e2e/go/threads/invariants_test.go`; `e2e/go/onhost` `TestAHeldMessageSurvivesARestart` |
| `Delivery.tla` | A run's events from the daemon's spool into the thread's stream: batches, acknowledgements, a socket that drops mid-call, a store that dies mid-batch (the project side on the project's computer, which the broker passes the batches to; the broker itself before project-host-resilience P8) | Every event stored once, in order; the daemon never drops one the store has not stored; everything ends up stored | `e2e/go/threads/events_test.go` `TestSameBatchAtOnceIsStoredOnce` |
| `Subscribe.tla` | One app's subscription to one stream: replay, live events, a live buffer that overflows | Events reach the app in seq order with no gap; once the stream is quiet the app has all of it | `e2e/go/threads/events_test.go` `TestBurstLargerThanTheLiveBufferStillArrives` |
| `Hosts.tla` | One project on the computer that holds its records, its standby with a copy, and the broker between them: the computer going and coming back, the takeover, the aside, the return, the computer removed, broker restarts, the report of what the first computer wrote after the copy (lost answers, an old daemon) | Only the computer that holds the project is routed anything; the first computer sets the project aside before anything is routed to it; a restart does not start the standby's wait again (taken over within `-standby-after` of a broker running, one pass and the first minute after each start); the late records of a take become at most one thread, and the aside file never goes while late work in it became none; a removed computer's project is taken over before any time passes, and the removed computer is never routed anything | `e2e/go/chat` `TestAStandbyTakesOverAfterABrokerRestart`, `TestTheStandbyTakesOverAndGivesBack`, `TestLateWorkBecomesAThread`, `TestRemovingAComputerHandsItsProjectToTheStandby` |

Every model has a `Fixed` switch. `<Model>.cfg` checks the code as it is and must pass. `<Model>.before.cfg` checks
the code as it was before the fix that came with the model and must fail: it is the counterexample, kept so the
reason for the code is on record. `Runs.tla` has a second switch, `Kept`: held messages in the records (`TRUE`, as
`Runs.cfg` checks) or in the project side's memory, as before project-host-resilience P3. With `Fixed = TRUE` and
`Kept = FALSE`, `HeldSurvivesRestart` fails in five steps: a run starts, its computer drops, a message is held, the
project side restarts. `Hosts.tla` has a second switch, `Once`: the computer that holds the project drops a late
report of a take it has (`TRUE`, as both its configs set) or makes another thread. With `Once = FALSE`, `LateOnce` fails
in eleven states: A goes off, the standby takes over, A comes back and sets its rows aside, and the report is sent
twice because the answer to the first commit was lost. A third switch, `AtOnce`, is project-host-resilience P6: a
removed computer's project is taken over at once (`TRUE`, as both configs set) or after the standby's wait as for any
computer away; with `AtOnce = FALSE`, `RemovedAtOnce` fails as soon as time passes after the removal.

## Running them

```sh
mise run formal   # every model: each .cfg must pass, each .before.cfg must fail with a violation
```

`tools/formal/check.sh` runs TLC over every `.tla` file here with the Java the `formal` task pins in `mise.toml` (installed on its first run, not by `mise install`) and `tla2tools.jar` 1.7.4
from the [TLA+ releases](https://github.com/tlaplus/tlaplus/releases) (the latest fixed one: 1.8.0 is a rolling release whose jar is
replaced in place, so no checksum holds), fetched once into `~/.cache/tla2tools/` and
refused when its SHA-256 is not the one in the script (`TLA2TOOLS_JAR` names another jar to use as it is). A
`.before.cfg` passes only when TLC ends in an invariant or property violation (exit 12 or 13): a config that no
longer parses, or names a rule the model lacks, fails the check, and so does a model without both files. On a
failure it prints the end of TLC's output. The four models take about half a minute together.

The `formal` job of `ci.yml` runs it every week and on a dispatch ([ci.md](../ci.md)), not on pull requests: no lane
tracks the code a model describes, so whoever changes that code runs `mise run formal` (When to change one).

One model by hand, to read a counterexample in full:

```sh
cd docs/engineering/formal
mise exec java@temurin-25.0.5.1+2.0.LTS -- java -cp ~/.cache/tla2tools/1.7.4/tla2tools.jar tlc2.TLC -deadlock -config Runs.before.cfg Runs.tla
```

## When to change one

Change the model in the same pull request as the code it models when the change adds a state, a transition or a
new way for two things to happen at once (a new run state, a new place that starts a run, a new retry). Run
`mise run formal` before the end-to-end tests: it takes seconds and covers orders of events no test reaches.
