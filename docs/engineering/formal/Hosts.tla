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
   computer was last heard before it.

   The late records (P5): A may have written after the copy the standby took (lateWork). Setting the project aside
   keeps those rows in A's aside file; the broker carries a report of them to the computer that holds the project,
   which makes it a thread, and only then has A delete the file. The answer to the commit may be lost, and the
   broker sends the report again. Once = TRUE is the code: the receiver drops a report of a take it has (the take's
   reported_thread). An old daemon (aNew = FALSE) gets no report frame until it updates.

   ReportFirst = TRUE is the code: the standby gives the project back once A has no aside file of it. With FALSE it
   does so while A still keeps one, and the rows A sets aside after the next takeover take its place.

   A removed (P6): A is removed and never connects again. AtOnce = TRUE is the code (standby/removed.go): the
   standby takes the project over at once, without the wait, and the asides written down for A are cleared
   (homes.ForgetRemoved). AtOnce = FALSE is the code before P6, which waited for After as for any computer away. *)
EXTENDS Naturals

CONSTANTS After,        \* -standby-after, in ticks
          Settle,       \* how long after a start nothing is taken over
          MaxTime, MaxRestarts, Fixed, Once, AtOnce, ReportFirst

VARIABLES now, up, started, before, aliveAt, lastSeen,
          aOn, aConn, owner, aside, aRows, routedTo,
          timing, timer,  \* the memory timer (Fixed = FALSE): whether it runs, and since when
          awayUp,         \* ghost: ticks a broker ran since A was last heard
          restarts,
          lateWork,       \* A wrote after the copy the standby took
          asideFile,      \* A's aside file: "none" or "kept"
          aNew,           \* A's daemon knows the late.* frames
          made,           \* threads made of the current take's late records
          reported,       \* the holder's take says its report arrived
          lost,           \* ghost: an aside file went, or was written over, with late work in no thread
          removed,        \* A was removed
          removedUp       \* ghost: ticks a broker ran while A was removed and still held the project

late == <<lateWork, asideFile, aNew, made, reported, lost>>
rm == <<removed, removedUp>>
vars == <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer,
          awayUp, restarts, late, rm>>

(* away.go awayFor: time away counts only while a broker ran. *)
Away == IF lastSeen >= started THEN now - lastSeen
        ELSE (IF before > lastSeen THEN before - lastSeen ELSE 0) + (now - started)

Due == /\ up /\ owner = "A" /\ ~aConn
       /\ \/ AtOnce /\ removed
          \/ IF Fixed THEN (lastSeen >= started \/ now - started >= Settle) /\ Away >= After
                      ELSE timing /\ now - timer >= After

Init == /\ now = 0 /\ up = TRUE /\ started = 0 /\ before = 0 /\ aliveAt = 0 /\ lastSeen = 0
        /\ aOn = TRUE /\ aConn = TRUE /\ owner = "A" /\ aside = FALSE /\ aRows = "live" /\ routedTo = "none"
        /\ timing = FALSE /\ timer = 0 /\ awayUp = 0 /\ restarts = 0
        /\ lateWork = FALSE /\ asideFile = "none" /\ aNew \in BOOLEAN /\ made = 0 /\ reported = FALSE /\ lost = FALSE
        /\ removed = FALSE /\ removedUp = 0

Tick == /\ now < MaxTime /\ ~Due
        /\ now' = now + 1
        /\ aliveAt' = IF up THEN now + 1 ELSE aliveAt
        /\ lastSeen' = IF aConn THEN now + 1 ELSE lastSeen
        /\ awayUp' = IF aConn THEN 0 ELSE IF up /\ owner = "A" THEN awayUp + 1 ELSE awayUp
        /\ timing' = (up /\ ~aConn)
        /\ timer' = IF up /\ ~aConn /\ ~timing THEN now + 1 ELSE timer
        /\ removedUp' = IF up /\ removed /\ owner = "A" THEN removedUp + 1 ELSE removedUp
        /\ UNCHANGED <<up, started, before, aOn, aConn, owner, aside, aRows, routedTo, restarts, late, removed>>

(* A's computer goes off, or comes back on (it connects in Connect). *)
AOff == /\ aOn /\ aOn' = FALSE /\ aConn' = FALSE
        /\ routedTo' = IF routedTo = "A" THEN "none" ELSE routedTo
        /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, owner, aside, aRows, timing, timer, awayUp, restarts, late, rm>>
AOn == /\ ~aOn /\ aOn' = TRUE /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts, late, rm>>

Connect == /\ up /\ aOn /\ ~aConn /\ ~removed
           /\ aConn' = TRUE /\ lastSeen' = now /\ awayUp' = 0 /\ timing' = FALSE
           /\ UNCHANGED <<now, up, started, before, aliveAt, aOn, owner, aside, aRows, routedTo, timer, restarts, late, rm>>

(* mirror.go Sync: a computer told to set a project aside does so before its first mirror. *)
SetAside == /\ aConn /\ aside /\ aRows' = "none" /\ aside' = FALSE /\ asideFile' = "kept"
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, routedTo, timing, timer, awayUp, restarts>>
            /\ UNCHANGED <<lateWork, aNew, made, reported, lost, removed, removedUp>>

(* The broker stops (or dies): every socket ends and its memory goes. *)
Stop == /\ up /\ restarts < MaxRestarts
        /\ up' = FALSE /\ aConn' = FALSE /\ timing' = FALSE /\ routedTo' = "none" /\ restarts' = restarts + 1
        /\ UNCHANGED <<now, started, before, aliveAt, lastSeen, aOn, owner, aside, aRows, timer, awayUp, late, rm>>

(* clock.Start reads the last tick before it and writes its own. *)
Start == /\ ~up /\ up' = TRUE /\ started' = now /\ before' = aliveAt /\ aliveAt' = now
         /\ UNCHANGED <<now, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts, late, rm>>

(* takeover.go TakeOver: the aside is written down first, then the standby runs the project. *)
TakeOver == /\ Due
            /\ owner' = "S" /\ aside' = TRUE /\ aRows' = IF aRows = "live" THEN "stale" ELSE aRows
            /\ routedTo' = "none"
            /\ lateWork' \in BOOLEAN /\ made' = 0 /\ reported' = FALSE
            /\ lost' = (lost \/ (asideFile = "kept" /\ lateWork /\ made = 0))
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, timing, timer, awayUp, restarts>>
            /\ UNCHANGED <<asideFile, aNew, removed, removedUp>>

(* copy.return: the standby gives the project back once A set its old rows aside and what was late in them is
   reported. *)
GiveBack == /\ up /\ owner = "S" /\ aConn /\ ~aside /\ (ReportFirst => asideFile = "none")
            /\ owner' = "A" /\ aRows' = "live" /\ routedTo' = "none"
            /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, aside, timing, timer, awayUp, restarts, late, rm>>

(* A request about the project goes to the computer that holds it; to A only once it took its mirror. *)
Route == /\ up /\ routedTo # owner
         /\ owner = "A" => aConn /\ ~aside
         /\ routedTo' = owner
         /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, timing, timer, awayUp, restarts, late, rm>>

(* worker/late Pass: the broker asks A for the report of its aside file and carries it to the holder, which makes
   it a thread unless its take says it has one (Once); A deletes the file only when the commit was answered. With
   nothing late, the file goes and nothing is sent. *)
Report == /\ up /\ aConn /\ aNew /\ asideFile = "kept"
          /\ \E answered \in BOOLEAN :
               /\ made' = IF lateWork /\ ~(Once /\ reported) THEN made + 1 ELSE made
               /\ reported' = (reported \/ lateWork)
               /\ asideFile' = IF answered \/ ~lateWork THEN "none" ELSE "kept"
               /\ lost' = (lost \/ (asideFile' = "none" /\ lateWork /\ made' = 0))
          /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts>>
          /\ UNCHANGED <<lateWork, aNew, removed, removedUp>>

(* A's daemon updates itself to one that knows the late.* frames. *)
Update == /\ ~aNew /\ aNew' = TRUE
          /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aside, aRows, routedTo, timing, timer, awayUp, restarts>>
          /\ UNCHANGED <<lateWork, asideFile, made, reported, lost, removed, removedUp>>

(* Machines.Decide revoke: A's socket is closed at once and it never connects again. *)
Remove == /\ up /\ ~removed /\ removed' = TRUE /\ aConn' = FALSE
          /\ routedTo' = IF routedTo = "A" THEN "none" ELSE routedTo
          /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, owner, aside, aRows, timing, timer, awayUp, restarts, late, removedUp>>

(* homes.ForgetRemoved: the aside written down for a removed computer is cleared; it would read it only at a hello. *)
Forget == /\ up /\ removed /\ aside /\ aside' = FALSE
          /\ UNCHANGED <<now, up, started, before, aliveAt, lastSeen, aOn, aConn, owner, aRows, routedTo, timing, timer, awayUp, restarts, late, rm>>

Next == Tick \/ AOff \/ AOn \/ Connect \/ SetAside \/ Stop \/ Start \/ TakeOver \/ GiveBack \/ Route \/ Report \/ Update
        \/ Remove \/ Forget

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

\* The late records of a take become at most one thread, whatever answers are lost (LateOnce), and the aside file
\* never goes while late work in it became no thread (LateKept).
LateOnce == made <= 1
LateKept == ~lost

\* A removed computer's project is taken over before any time passes, and A is never routed anything again.
RemovedAtOnce == removedUp = 0
RemovedNeverRouted == removed => routedTo # "A"
=============================================================================
