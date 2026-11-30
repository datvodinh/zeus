----------------------------- MODULE Delivery -----------------------------
(* A run's events from the daemon's spool (services/internal/daemon/spool, runner/run.go send) into the thread's
   stream on the broker (threads/runs.go RunEvents, eventlog.AppendMany, AdvanceRunDseq).

   The daemon numbers events (dseq from 1), sends the unacknowledged ones as one batch and waits for the answer.
   When its socket drops it sends the same batch again on the next one. The broker handles every request in its
   own goroutine, and a handler outlives the socket it came from.

   Fixed = FALSE: RunEvents reads last_dseq, appends to the stream, then advances last_dseq: three steps, no lock.
   Fixed = TRUE:  the three are one step: one lock per run and one transaction. *)
EXTENDS Naturals, Sequences, FiniteSets

CONSTANTS N, MaxDrops, Fixed

VARIABLES produced,  \* events the harness made so far (1..produced)
          first,     \* spool: dseq of the first unacknowledged event
          waiting,   \* id of the request the daemon waits on, or 0
          handlers,  \* id -> [first, upto, stage, snap]  (broker goroutines)
          lastDseq,  \* runs.last_dseq
          log,       \* the thread stream, as the dseqs stored in order
          drops

vars == <<produced, first, waiting, handlers, lastDseq, log, drops>>

Init == produced = 0 /\ first = 1 /\ waiting = 0 /\ handlers = <<>>
        /\ lastDseq = 0 /\ log = <<>> /\ drops = 0

Range(a, b) == [i \in 1..(b - a + 1) |-> a + i - 1]
Max(a, b) == IF a > b THEN a ELSE b

Produce == produced < N /\ produced' = produced + 1
           /\ UNCHANGED <<first, waiting, handlers, lastDseq, log, drops>>

\* send(): one batch of everything pending, then wait for the answer.
Send == /\ waiting = 0 /\ first <= produced /\ Len(handlers) < N + MaxDrops + 2
        /\ handlers' = Append(handlers, [first |-> first, upto |-> produced, stage |-> "new", snap |-> 0, ack |-> 0])
        /\ waiting' = Len(handlers) + 1
        /\ UNCHANGED <<produced, first, lastDseq, log, drops>>

Store(h, snap) ==   \* what RunEvents appends given the last_dseq it read
  IF h.upto <= snap \/ snap + 1 < h.first THEN <<>> ELSE Range(snap + 1, h.upto)

HRead(i) == /\ ~Fixed /\ handlers[i].stage = "new"
            /\ handlers' = [handlers EXCEPT ![i].stage = "read", ![i].snap = lastDseq]
            /\ UNCHANGED <<produced, first, waiting, lastDseq, log, drops>>

HAppend(i) == /\ ~Fixed /\ handlers[i].stage = "read"
              /\ LET h == handlers[i]  add == Store(h, h.snap) IN
                 /\ log' = log \o add
                 /\ handlers' = [handlers EXCEPT ![i].stage = IF add = <<>> THEN "done" ELSE "appended",
                                                 ![i].ack = h.snap]
              /\ UNCHANGED <<produced, first, waiting, lastDseq, drops>>

HAdvance(i) == /\ ~Fixed /\ handlers[i].stage = "appended"
               /\ lastDseq' = Max(lastDseq, handlers[i].upto)
               /\ handlers' = [handlers EXCEPT ![i].stage = "done", ![i].ack = handlers[i].upto]
               /\ UNCHANGED <<produced, first, waiting, log, drops>>

HAtomic(i) == /\ Fixed /\ handlers[i].stage = "new"
              /\ LET h == handlers[i]  add == Store(h, lastDseq) IN
                 /\ log' = log \o add
                 /\ lastDseq' = IF add = <<>> THEN lastDseq ELSE h.upto
                 /\ handlers' = [handlers EXCEPT ![i].stage = "done", ![i].ack = IF add = <<>> THEN lastDseq ELSE h.upto]
              /\ UNCHANGED <<produced, first, waiting, drops>>

\* The answer reaches the daemon: Ack(upto).
Reply == /\ waiting # 0 /\ handlers[waiting].stage = "done"
         /\ first' = Max(first, handlers[waiting].ack + 1)
         /\ waiting' = 0
         /\ UNCHANGED <<produced, handlers, lastDseq, log, drops>>

\* The socket drops mid-call: the daemon will send again; the broker's handler keeps going.
Drop == /\ waiting # 0 /\ drops < MaxDrops
        /\ waiting' = 0 /\ drops' = drops + 1
        /\ UNCHANGED <<produced, first, handlers, lastDseq, log>>

\* The broker process dies: every handler stops where it is.
BrokerCrash == /\ drops < MaxDrops /\ drops' = drops + 1 /\ waiting' = 0
               /\ handlers' = [i \in DOMAIN handlers |-> [handlers[i] EXCEPT !.stage = "dead"]]
               /\ UNCHANGED <<produced, first, lastDseq, log>>

Next == Produce \/ Send \/ Reply \/ Drop \/ BrokerCrash
        \/ \E i \in DOMAIN handlers : HRead(i) \/ HAppend(i) \/ HAdvance(i) \/ HAtomic(i)

Spec == Init /\ [][Next]_vars /\ WF_vars(Next)

\* E1. The stream holds every event at most once, in the order the harness made them.
ExactlyOnceInOrder == log = Range(1, Len(log))
\* E2. The daemon never drops an event the broker has not stored.
NothingDroppedEarly == first <= Len(log) + 1 /\ first <= lastDseq + 1
\* E3. The broker's counter never runs ahead of what it stored.
CounterBehindLog == lastDseq <= Len(log)
\* E4. Everything the harness made ends up stored (with fair scheduling and finitely many drops).
AllStored == <>[](Len(log) = N)
=============================================================================
