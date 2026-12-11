------------------------------- MODULE Runs -------------------------------
(* One thread, its runs, and the computers they run on, as the broker's threads hub drives them
   (project/threads: state.go, place.go, moves.go, runs.go; gateway/daemon.go).

   Fixed = FALSE is the code as it was on main at bc73ffa. Fixed = TRUE is the code with the fixes:
     - a message for a thread whose run is on a computer that is away is held for that run, never placed again
     - Place refuses to create a run while the thread has an active one (and a unique index backs it)
     - a run only ever leaves a terminal state by nothing: every write to a run's state is guarded
     - a heartbeat that does not list a run the broker has as running ends that run and places the thread again
   Kept = FALSE is the held message in the project side's memory, as it was before project-host-resilience P3: a
   restart of the project side (Restart) forgets it. Kept = TRUE keeps it in the records (held_inputs). *)
EXTENDS Naturals, FiniteSets, Sequences

CONSTANTS Machines, MaxRuns, Fixed, Kept

VARIABLES runs,     \* sequence of [m |-> machine, st |-> state]
          tstate,   \* thread state: "working" | "paused" | "done"
          byYou,    \* paused by the person (stays paused until they resume)
          inTurn,   \* threads.in_turn
          online,   \* machine -> the broker holds its socket
          procs,    \* machine -> run ids with a live process in its daemon
          hbDone,   \* machine -> a heartbeat was reconciled since it last connected
          moving,   \* run ids MoveRunsOff has read as active and not yet moved
          held,     \* a message is held for the active run (Fixed only)
          owed      \* a message was held and has not gone in: what held should say, whatever restarts

vars == <<runs, tstate, byYou, inTurn, online, procs, hbDone, moving, held, owed>>

Terminal == {"finished", "failed"}
ActiveSt == {"queued", "starting", "running", "handing_off"}
Ids      == DOMAIN runs
Active   == {r \in Ids : runs[r].st \in ActiveSt}
Max(S)   == CHOOSE x \in S : \A y \in S : y <= x
Latest   == Max(Active)   \* ActiveRunForThread: ORDER BY created_at DESC LIMIT 1

SetSt(rs, r, st) == [rs EXCEPT ![r].st = st]
\* Fixed: UPDATE runs SET state = .. WHERE state NOT IN ('finished','failed')
Guarded(rs, r, st) == IF Fixed /\ rs[r].st \in Terminal THEN rs ELSE SetSt(rs, r, st)

Init == /\ runs = <<>> /\ tstate = "working" /\ byYou = FALSE /\ inTurn = FALSE
        /\ online = [m \in Machines |-> TRUE] /\ procs = [m \in Machines |-> {}]
        /\ hbDone = [m \in Machines |-> FALSE] /\ moving = {} /\ held = FALSE /\ owed = FALSE

(* Place (place.go): pick an online computer outside `avoid`, create the run and assign it; or pause the thread.
   rs, ps are the runs and processes after whatever the caller already did. *)
Place(rs, ps, avoid) ==
  LET cands == {m \in Machines : online[m] /\ m \notin avoid} IN
  IF Fixed /\ \E r \in DOMAIN rs : rs[r].st \in ActiveSt
  THEN /\ runs' = rs /\ procs' = ps /\ UNCHANGED <<tstate, byYou, inTurn>>
  ELSE IF cands = {}
  THEN /\ runs' = rs /\ procs' = ps /\ tstate' = "paused" /\ byYou' = FALSE /\ inTurn' = FALSE
  ELSE \E m \in cands :
       /\ runs' = Append(rs, [m |-> m, st |-> "starting"])
       /\ procs' = [ps EXCEPT ![m] = @ \cup {Len(rs) + 1}]
       /\ tstate' = "working" /\ byYou' = FALSE /\ inTurn' = TRUE

(* Deliver (state.go): a message goes into the live process, else a new run is placed. *)
Deliver ==
  /\ Len(runs) < MaxRuns
  /\ IF Active # {} /\ online[runs[Latest].m] /\ runs[Latest].st \in {"running", "starting"}
     THEN /\ tstate' = "working" /\ inTurn' = TRUE /\ byYou' = FALSE
          /\ UNCHANGED <<runs, procs, held>>
     ELSE IF Fixed /\ Active # {}
     THEN /\ held' = TRUE /\ tstate' = "working" /\ inTurn' = TRUE /\ byYou' = FALSE
          /\ UNCHANGED <<runs, procs>>
     ELSE /\ Place(runs, procs, {}) /\ UNCHANGED held
  /\ UNCHANGED <<online, hbDone, moving>>

Accept(m) == \E r \in procs[m] :
  /\ online[m] /\ runs[r].m = m /\ runs[r].st \notin Terminal
  /\ runs' = SetSt(runs, r, "running")
  /\ held' = FALSE   \* a held message goes in once the run is live
  /\ UNCHANGED <<tstate, byYou, inTurn, online, procs, hbDone, moving>>

Disconnect(m) ==
  /\ online[m]
  /\ online' = [online EXCEPT ![m] = FALSE] /\ hbDone' = [hbDone EXCEPT ![m] = FALSE]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, procs, moving, held>>

\* hello: the socket is back; ResumeRunsOn re-sends queued and starting runs (the daemon ignores ones it has).
Reconnect(m) ==
  /\ ~online[m]
  /\ online' = [online EXCEPT ![m] = TRUE]
  /\ procs' = [procs EXCEPT ![m] = @ \cup {r \in Ids : runs[r].m = m /\ runs[r].st \in {"queued", "starting"}}]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, hbDone, moving, held>>

ReplacePaused ==
  /\ tstate = "paused" /\ ~byYou /\ Active = {} /\ Len(runs) < MaxRuns
  /\ Place(runs, procs, {})
  /\ UNCHANGED <<online, hbDone, moving, held>>

(* Heartbeat -> ReconcileRuns: the daemon's list against the broker's. Runs the broker ended or moved are cancelled.
   Fixed: a run the broker has as running that the daemon no longer has is lost; it fails and the thread is placed
   again when it was mid-turn. *)
Heartbeat(m) ==
  /\ online[m] /\ Len(runs) < MaxRuns
  /\ hbDone' = [hbDone EXCEPT ![m] = TRUE]
  /\ LET keep == {r \in procs[m] : runs[r].m = m /\ runs[r].st \notin Terminal}
         lost == {r \in Ids : runs[r].m = m /\ runs[r].st = "running" /\ r \notin procs[m]}
         live == {r \in keep : runs[r].st = "running"}
         ps   == [procs EXCEPT ![m] = keep]
     IN IF Fixed /\ lost # {}
        THEN LET rs == [r \in Ids |-> IF r \in lost THEN [runs[r] EXCEPT !.st = "failed"] ELSE runs[r]] IN
             IF inTurn \/ held
             THEN Place(rs, ps, {}) /\ held' = FALSE
             ELSE /\ runs' = rs /\ procs' = ps /\ UNCHANGED <<tstate, byYou, inTurn, held>>
        ELSE /\ procs' = ps /\ UNCHANGED <<runs, tstate, byYou, inTurn>>
             /\ held' = IF live # {} THEN FALSE ELSE held   \* held messages go in once the run is known alive
  /\ UNCHANGED <<online, moving>>

\* MoveRunsOff, first half: the computer stayed away (or was removed); its active runs are read.
MoveRead(m) ==
  /\ ~online[m]
  /\ moving' = moving \cup {r \in Active : runs[r].m = m}
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, online, procs, hbDone, held>>

\* MoveRun, second half: handing_off, then finished (between turns) or failed and placed elsewhere.
MoveDo == \E r \in moving :
  /\ Len(runs) < MaxRuns
  /\ moving' = moving \ {r}
  /\ IF Fixed /\ runs[r].st \in Terminal
     THEN UNCHANGED <<runs, tstate, byYou, inTurn, procs, held>>
     ELSE IF ~inTurn /\ ~held
     THEN /\ runs' = SetSt(runs, r, "finished") /\ UNCHANGED <<tstate, byYou, inTurn, procs, held>>
     ELSE /\ Place(SetSt(runs, r, "failed"), procs, {runs[r].m}) /\ held' = FALSE
  /\ UNCHANGED <<online, hbDone>>

\* The daemon process dies (crash, kill, reboot): its harness processes die with it.
DaemonCrash(m) ==
  /\ procs[m] # {}
  /\ procs' = [procs EXCEPT ![m] = {}] /\ online' = [online EXCEPT ![m] = FALSE]
  /\ hbDone' = [hbDone EXCEPT ![m] = FALSE]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, moving, held>>

\* A turn_end event from a live run (RunEvents -> turnDone).
TurnEnd(m) == \E r \in procs[m] :
  /\ online[m] /\ runs[r].m = m /\ runs[r].st = "running" /\ tstate = "working" /\ inTurn /\ ~held
  /\ inTurn' = FALSE
  /\ UNCHANGED <<runs, tstate, byYou, online, procs, hbDone, moving, held>>

\* The harness process exits (idle timeout, crash): RunFinish.
RunExit(m) == \E r \in procs[m] :
  /\ online[m] /\ Len(runs) < MaxRuns
  /\ LET ps == [procs EXCEPT ![m] = @ \ {r}] IN
     IF runs[r].m = m /\ runs[r].st \notin Terminal
     THEN IF Fixed /\ held
          THEN Place(SetSt(runs, r, "finished"), ps, {}) /\ held' = FALSE   \* the held message starts the next run
          ELSE /\ runs' = SetSt(runs, r, "finished") /\ procs' = ps
               /\ inTurn' = IF tstate = "working" THEN FALSE ELSE inTurn
               /\ UNCHANGED <<tstate, byYou, held>>
     ELSE procs' = ps /\ UNCHANGED <<runs, inTurn, tstate, byYou, held>>
  /\ UNCHANGED <<online, hbDone, moving>>

\* CloseRun: the latest active run finishes; its process is cancelled when the computer is here.
Close(st, you) ==
  /\ tstate' = st /\ byYou' = you /\ inTurn' = FALSE /\ held' = FALSE
  /\ IF Active = {} THEN UNCHANGED <<runs, procs>>
     ELSE LET r == Latest  m == runs[Latest].m IN
          /\ runs' = SetSt(runs, r, "finished")
          /\ procs' = IF online[m] THEN [procs EXCEPT ![m] = @ \ {r}] ELSE procs
  /\ UNCHANGED <<online, hbDone, moving>>

Pause   == tstate = "working" /\ Close("paused", TRUE)
Resolve == tstate # "done" /\ Close("done", FALSE)

Resume ==
  /\ tstate = "paused" /\ Len(runs) < MaxRuns
  /\ IF Active # {} THEN UNCHANGED <<runs, tstate, byYou, inTurn, procs>>
     ELSE Place(runs, procs, {})
  /\ UNCHANGED <<online, hbDone, moving, held>>

(* The project side restarts (the broker, or the daemon of the computer that holds the project): what it kept in
   memory is gone. The runs, the thread and the sockets are records or the computers' own; MoveRunsOff reads again. *)
Restart ==
  /\ held' = IF Kept THEN held ELSE FALSE
  /\ moving' = {}
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, online, procs, hbDone, owed>>

Steps == \/ Deliver \/ ReplacePaused \/ MoveDo \/ Pause \/ Resolve \/ Resume
         \/ \E m \in Machines : \/ Accept(m) \/ Disconnect(m) \/ Reconnect(m) \/ Heartbeat(m)
                                \/ MoveRead(m) \/ DaemonCrash(m) \/ TurnEnd(m) \/ RunExit(m)

\* Every step but a restart sends, takes or drops a held message on purpose, so what is owed follows it.
Next == \/ (Steps /\ owed' = held')
        \/ Restart

Spec == Init /\ [][Next]_vars

--------------------------------------------------------------------------
\* I1. A thread has at most one active run.
OneActiveRun == Cardinality(Active) <= 1

\* I2. At most one live harness process works for the thread's active runs.
OneLiveProcess == Cardinality({<<m, r>> \in Machines \X Ids : r \in procs[m] /\ r \in Active}) <= 1

\* I3. A paused or resolved thread has no active run.
StoppedHasNoRun == tstate \in {"paused", "done"} => Active = {}

\* I4. Once a connected computer's heartbeat was reconciled, every run the broker shows as running there is alive.
NoLostRun == \A m \in Machines : (online[m] /\ hbDone[m]) =>
               \A r \in Ids : (runs[r].m = m /\ runs[r].st = "running") => r \in procs[m]

\* I6. A held message always has an active run it waits for (it is never forgotten).
HeldHasRun == held => Active # {}

\* I7. A restart of the project side forgets no held message.
HeldSurvivesRestart == owed => held

\* I5. A finished or failed run never changes state again.
TerminalStays == [][\A r \in Ids : runs[r].st \in Terminal => runs'[r].st = runs[r].st]_vars
=============================================================================
