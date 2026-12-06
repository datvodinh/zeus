# Checked models

Small TLA+ models of the parts of the system where the order of events decides whether it is right. Each `.tla` file
names the code it models at the top and ends with the rules it checks. The TLC model checker tries every order of
events within the bounds in the `.cfg` file and either finds none that breaks a rule or prints the shortest one that
does.

A model is not the code. It proves the design; the end-to-end test named beside each rule checks that the code
follows it.

| Model | What it covers | Rules | Test |
| --- | --- | --- | --- |
| `Runs.tla` | One thread, its runs and the computers they run on: messages, placement, moves, pause and resolve, sockets that drop, daemons that die | One active run per thread; a paused or resolved thread has none; a run shown as running is alive after a heartbeat; an ended run stays ended; a held message is never forgotten | `e2e/go/threads/invariants_test.go` |
| `Delivery.tla` | A run's events from the daemon's spool into the thread's stream: batches, acknowledgements, a socket that drops mid-call, a broker that dies mid-batch | Every event stored once, in order; the daemon never drops one the broker has not stored; everything ends up stored | `e2e/go/threads/events_test.go` `TestSameBatchAtOnceIsStoredOnce` |
| `Subscribe.tla` | One app's subscription to one stream: replay, live events, a live buffer that overflows | Events reach the app in seq order with no gap; once the stream is quiet the app has all of it | `e2e/go/threads/events_test.go` `TestBurstLargerThanTheLiveBufferStillArrives` |

Every model has a `Fixed` switch. `<Model>.cfg` checks the code as it is and must pass. `<Model>.before.cfg` checks
the code as it was before the fix that came with the model and must fail: it is the counterexample, kept so the
reason for the code is on record.

## Running one

TLC needs Java 11 or later and `tla2tools.jar` from the [TLA+ releases](https://github.com/tlaplus/tlaplus/releases).

```sh
cd docs/engineering/formal
java -cp tla2tools.jar tlc2.TLC -deadlock -config Runs.cfg Runs.tla          # no error
java -cp tla2tools.jar tlc2.TLC -deadlock -config Runs.before.cfg Runs.tla   # prints the counterexample
```

## When to change one

Change the model in the same pull request as the code it models when the change adds a state, a transition or a
new way for two things to happen at once (a new run state, a new place that starts a run, a new retry). Run it before
the end-to-end tests: it takes seconds and covers orders of events no test reaches.
