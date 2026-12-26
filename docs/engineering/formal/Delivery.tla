----------------------------- MODULE Delivery -----------------------------
(* The lines of an agent's journal from its computer (worker/daemon/agents, the journal in agents.db) into the copy that
   the project has and the thread's stream (threads/journal.go RunLines, journals.Store, AdvanceJournal).

   The daemon numbers lines (n from 1), sends those after the last one it was told is stored as one batch and waits
   for the answer. When its socket drops it sends them again on the next one. The project side handles every request
   in its own goroutine, and a handler outlives the socket it came from.

   Fixed = FALSE: a handler reads how far the copy is, appends to the stream, then says how far it is: three steps, no
   lock, as the events of a run were stored on main at bc73ffa.
   Fixed = TRUE:  the three are one step: one lock per agent and one transaction. *)
EXTENDS Naturals, Sequences, FiniteSets

CONSTANTS N, MaxDrops, Fixed

VARIABLES produced,  \* lines the journal has so far (1..produced)
          first,     \* the line after the last one that the daemon was told is stored
          waiting,   \* id of the request the daemon waits on, or 0
          handlers,  \* id -> [first, upto, stage, snap]  (goroutines of the project side)
          stored,    \* agent_journals.n
          log,       \* the thread's stream, as the numbers of the lines stored in order
          drops

vars == <<produced, first, waiting, handlers, stored, log, drops>>

Init == produced = 0 /\ first = 1 /\ waiting = 0 /\ handlers = <<>>
        /\ stored = 0 /\ log = <<>> /\ drops = 0

Range(a, b) == [i \in 1..(b - a + 1) |-> a + i - 1]
Max(a, b) == IF a > b THEN a ELSE b

Produce == produced < N /\ produced' = produced + 1
           /\ UNCHANGED <<first, waiting, handlers, stored, log, drops>>

\* send(): one batch of everything pending, then wait for the answer.
Send == /\ waiting = 0 /\ first <= produced /\ Len(handlers) < N + MaxDrops + 2
        /\ handlers' = Append(handlers, [first |-> first, upto |-> produced, stage |-> "new", snap |-> 0, ack |-> 0])
        /\ waiting' = Len(handlers) + 1
        /\ UNCHANGED <<produced, first, stored, log, drops>>

Store(h, snap) ==   \* what a handler appends given how far it read that the copy is (News)
  IF h.upto <= snap \/ snap + 1 < h.first THEN <<>> ELSE Range(snap + 1, h.upto)

HRead(i) == /\ ~Fixed /\ handlers[i].stage = "new"
            /\ handlers' = [handlers EXCEPT ![i].stage = "read", ![i].snap = stored]
            /\ UNCHANGED <<produced, first, waiting, stored, log, drops>>

HAppend(i) == /\ ~Fixed /\ handlers[i].stage = "read"
              /\ LET h == handlers[i]  add == Store(h, h.snap) IN
                 /\ log' = log \o add
                 /\ handlers' = [handlers EXCEPT ![i].stage = IF add = <<>> THEN "done" ELSE "appended",
                                                 ![i].ack = h.snap]
              /\ UNCHANGED <<produced, first, waiting, stored, drops>>

HAdvance(i) == /\ ~Fixed /\ handlers[i].stage = "appended"
               /\ stored' = Max(stored, handlers[i].upto)
               /\ handlers' = [handlers EXCEPT ![i].stage = "done", ![i].ack = handlers[i].upto]
               /\ UNCHANGED <<produced, first, waiting, log, drops>>

HAtomic(i) == /\ Fixed /\ handlers[i].stage = "new"
              /\ LET h == handlers[i]  add == Store(h, stored) IN
                 /\ log' = log \o add
                 /\ stored' = IF add = <<>> THEN stored ELSE h.upto
                 /\ handlers' = [handlers EXCEPT ![i].stage = "done", ![i].ack = IF add = <<>> THEN stored ELSE h.upto]
              /\ UNCHANGED <<produced, first, waiting, drops>>

\* The answer reaches the daemon: RunLinesAck.upto.
Reply == /\ waiting # 0 /\ handlers[waiting].stage = "done"
         /\ first' = Max(first, handlers[waiting].ack + 1)
         /\ waiting' = 0
         /\ UNCHANGED <<produced, handlers, stored, log, drops>>

\* The socket drops mid-call: the daemon will send again; the handler keeps going.
Drop == /\ waiting # 0 /\ drops < MaxDrops
        /\ waiting' = 0 /\ drops' = drops + 1
        /\ UNCHANGED <<produced, first, handlers, stored, log>>

\* The project side dies: every handler stops where it is.
Crash == /\ drops < MaxDrops /\ drops' = drops + 1 /\ waiting' = 0
         /\ handlers' = [i \in DOMAIN handlers |-> [handlers[i] EXCEPT !.stage = "dead"]]
         /\ UNCHANGED <<produced, first, stored, log>>

Next == Produce \/ Send \/ Reply \/ Drop \/ Crash
        \/ \E i \in DOMAIN handlers : HRead(i) \/ HAppend(i) \/ HAdvance(i) \/ HAtomic(i)

Spec == Init /\ [][Next]_vars /\ WF_vars(Next)

\* E1. The stream holds every line at most once, in the order of the journal.
ExactlyOnceInOrder == log = Range(1, Len(log))
\* E2. The daemon never passes over a line that is not stored.
NothingPassedOver == first <= Len(log) + 1 /\ first <= stored + 1
\* E3. The copy never says that it has more than was stored.
CounterBehindLog == stored <= Len(log)
\* E4. Every line ends up stored (with fair scheduling and finitely many drops).
AllStored == <>[](Len(log) = N)
=============================================================================
