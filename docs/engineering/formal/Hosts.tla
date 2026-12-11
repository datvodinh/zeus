------------------------------- MODULE Hosts -------------------------------
(* One project on the computer that holds its records (A), its standby (S) with a copy, and the broker between
   them, with broker restarts (broker/internal/worker/standby: standby.go, takeover.go, away.go;
   homes/clock; homes: aside.go, mirror.go).

   Time passes in ticks, and not while a takeover is due and the broker runs: the standby pass runs every tick.
   The broker writes its last tick (broker_clock) and when it last heard A (machines.last_seen) on every tick.
   project_homes (owner) and project_asides (aside) are stored, so they survive a restart.

   Fixed = FALSE is the code before project-host-resilience P2: the time A was away is a map in the broker's memory,
   started at the pass that first sees A away, and a restart starts it again. Fixed = TRUE reads it from last_seen
   and the last tick before the restart, and in the first Settle ticks after a start takes over nothing whose
   computer was last heard before it. *)
EXTENDS Naturals

CONSTANTS After,        \* -standby-after, in ticks
          Settle,       \* how long after a start nothing is taken over
          MaxTime, MaxRestarts, Fixed

VARIABLES now, up, started, before, aliveAt, lastSeen,
          aOn, aConn, owner, aside, aRows, routedTo,
          timing, timer,  \* the memory timer (Fixed = FALSE): whether it runs, and since when
          awayUp,         \* ghost: ticks a broker ran since A was last heard
          restarts

vars == <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer,
          awayUp, restarts>>

(* away.go awayFor: time away counts only while a broker ran. *)
Away == IF lastSeen >= started THEN now - lastSeen
        ELSE (IF before > lastSeen THEN before - lastSeen ELSE 0) + (now - started)

Due == /\ up /\ owner = "A" /\ ~aConn
       /\ IF Fixed THEN (lastSeen >= started \/ now - started >= Settle) /\ Away >= After
                   ELSE timing /\ now - timer >= After

Init == /\ now = 0 /\ up = TRUE /\ started = 0 /\ before = 0 /\ aliveAt = 0 /\ lastSeen = 0
        /\ aOn = TRUE /\ aConn = TRUE /\ owner = "A" /\ aside = FALSE /\ aRows = "live" /\ routedTo = "none"
        /\ timing = FALSE /\ timer = 0 /\ awayUp = 0 /\ restarts = 0

Tick == /\ now < MaxTime /\ ~Due
        /\ now' = now + 1
        /\ aliveAt' = IF up THEN now + 1 ELSE aliveAt
        /\ lastSeen' = IF aConn THEN now + 1 ELSE lastSeen
        /\ awayUp' = IF aConn THEN 0 ELSE IF up /\ owner = "A" THEN awayUp + 1 ELSE awayUp
        /\ timing' = (up /\ ~aConn)
        /\ timer' = IF up /\ ~aConn /\ ~timing THEN now + 1 ELSE timer
        /\ UNCHANGED <<up, started, before, aOn, aConn, owner, aside, aRows, routedTo, restarts>>

(* A's computer goes off, or comes back on (it connects in Connect). *)
AOff == /\ aOn /\ aOn' = FALSE /\ aConn' = FALSE
        /\ routedTo' = IF routedTo = "A" THEN "none" ELSE routedTo
        /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, owner, aside, aRows, timing, timer, awayUp, restarts>>
AOn == /\ ~aOn /\ aOn' = TRUE /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts>>

Connect == /\ up /\ aOn /\ ~aConn
           /\ aConn' = TRUE /\ lastSeen' = now /\ awayUp' = 0 /\ timing' = FALSE
           /\ UNCHANGED <<now, up, started, before, aliveAt, aOn, owner, aside, aRows, routedTo, timer, restarts>>

(* mirror.go Sync: a computer told to set a project aside does so before its first mirror. *)
SetAside == /\ aConn /\ aside /\ aRows' = "none" /\ aside' = FALSE
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, routedTo, timing, timer, awayUp, restarts>>

(* The broker stops (or dies): every socket ends and its memory goes. *)
Stop == /\ up /\ restarts < MaxRestarts
        /\ up' = FALSE /\ aConn' = FALSE /\ timing' = FALSE /\ routedTo' = "none" /\ restarts' = restarts + 1
        /\ UNCHANGED <<now, started, before, aliveAt, lastSeen, aOn, owner, aside, aRows, timer, awayUp>>

(* clock.Start reads the last tick before it and writes its own. *)
Start == /\ ~up /\ up' = TRUE /\ started' = now /\ before' = aliveAt /\ aliveAt' = now
         /\ UNCHANGED <<now, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts>>

(* takeover.go TakeOver: the aside is written down first, then the standby runs the project. *)
TakeOver == /\ Due
            /\ owner' = "S" /\ aside' = TRUE /\ aRows' = IF aRows = "live" THEN "stale" ELSE aRows
            /\ routedTo' = "none"
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, timing, timer, awayUp, restarts>>

(* copy.return: the standby gives the project back once A set its old rows aside. *)
GiveBack == /\ up /\ owner = "S" /\ aConn /\ ~aside
            /\ owner' = "A" /\ aRows' = "live" /\ routedTo' = "none"
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, aside, timing, timer, awayUp, restarts>>

(* A request about the project goes to the computer that holds it; to A only once it took its mirror. *)
Route == /\ up /\ routedTo # owner
         /\ owner = "A" => aConn /\ ~aside
         /\ routedTo' = owner
         /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, timing, timer, awayUp, restarts>>

Next == Tick \/ AOff \/ AOn \/ Connect \/ SetAside \/ Stop \/ Start \/ TakeOver \/ GiveBack \/ Route

Spec == Init /\ [][Next]_vars

(* Rules *)
TypeOK == /\ owner \in {"A", "S"} /\ aRows \in {"live", "stale", "none"} /\ routedTo \in {"none", "A", "S"}

\* At most one computer runs the project: only the one that holds it is routed anything.
OneRunner == routedTo \in {"none", owner}

\* The first computer sets the project aside before anything is routed to it.
AsideFirst == routedTo = "A" => aRows = "live"

\* A restart does not start the wait again: A is taken over within After ticks of a broker running and one pass,
\* plus Settle for each restart.
BoundedWait == (owner = "A" /\ ~aConn) => awayUp <= After + 1 + restarts * Settle
=============================================================================
