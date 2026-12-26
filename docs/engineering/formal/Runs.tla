------------------------------- MODULE Runs -------------------------------
(* One thread, the runs of its agent, and the computers they run on, as the project side's threads hub drives them
   (project/threads: journal.go, state.go, place.go, moves.go, runs.go, lost.go).

   What is said to the agent waits in its mail until the agent has it, whichever run that is in (agent_mail). A run
   goes on when its daemon ends. It is gone when its agent leaves it, or when its computer lost what it kept of it.

   Fixed = FALSE is the code as it was on main at bc73ffa. Fixed = TRUE is the code with the fixes:
     - a message for a thread that has a run is for that run, also while its computer is away: never for one more
     - Place refuses to create a run while the thread has an active one (and a unique index backs it)
     - a run only ever leaves a terminal state by nothing: every write to a run's state is guarded
     - a heartbeat that does not list a run the project has as running ends that run and places the thread again
     - one that does not list a run the project has as starting has it sent once more *)
EXTENDS Naturals, FiniteSets, Sequences

CONSTANTS Machines, MaxRuns, Fixed

VARIABLES runs,     \* sequence of [m |-> machine, st |-> state]
          tstate,   \* thread state: "working" | "paused" | "done"
          byYou,    \* paused by the person (stays paused until they resume)
          inTurn,   \* threads.in_turn
          online,   \* machine -> the broker holds its socket
          procs,    \* machine -> run ids with a live agent there
          hbDone,   \* machine -> a heartbeat was reconciled since it last connected
          moving,   \* run ids MoveRunsOff has read as active and not yet moved
          mail      \* something was said to the agent that it does not have yet

vars == <<runs, tstate, byYou, inTurn, online, procs, hbDone, moving, mail>>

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
        /\ hbDone = [m \in Machines |-> FALSE] /\ moving = {} /\ mail = FALSE

(* Place (place.go): pick an online computer outside `avoid`, create the run and assign it; or pause the thread.
   rs, ps are the runs and agents after whatever the caller already did. *)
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

(* say (journal.go): a message waits in the mail, for the run that the thread has or for a new one. *)
Say ==
  /\ Len(runs) < MaxRuns
  /\ mail' = TRUE
  /\ IF Active # {} /\ (Fixed \/ (online[runs[Latest].m] /\ runs[Latest].st \in {"running", "starting"}))
     THEN tstate' = "working" /\ inTurn' = TRUE /\ byYou' = FALSE /\ UNCHANGED <<runs, procs>>
     ELSE Place(runs, procs, {})
  /\ UNCHANGED <<online, hbDone, moving>>

\* The run's first lines are here: its agent has all that waited.
Accept(m) == \E r \in procs[m] :
  /\ online[m] /\ runs[r].m = m /\ runs[r].st \notin Terminal
  /\ runs' = SetSt(runs, r, "running")
  /\ mail' = FALSE
  /\ UNCHANGED <<tstate, byYou, inTurn, online, procs, hbDone, moving>>

\* The socket drops, or the daemon ends: its agents go on.
Disconnect(m) ==
  /\ online[m]
  /\ online' = [online EXCEPT ![m] = FALSE] /\ hbDone' = [hbDone EXCEPT ![m] = FALSE]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, procs, moving, mail>>

\* hello: the socket is back; ResumeRunsOn re-sends queued and starting runs (the daemon ignores ones it has), unless
\* the database fails in that moment.
Reconnect(m) ==
  /\ ~online[m]
  /\ online' = [online EXCEPT ![m] = TRUE]
  /\ \E sent \in SUBSET {r \in Ids : runs[r].m = m /\ runs[r].st \in {"queued", "starting"}} :
       procs' = [procs EXCEPT ![m] = @ \cup sent]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, hbDone, moving, mail>>

ReplacePaused ==
  /\ tstate = "paused" /\ ~byYou /\ Active = {} /\ Len(runs) < MaxRuns
  /\ Place(runs, procs, {})
  /\ UNCHANGED <<online, hbDone, moving, mail>>

(* Heartbeat -> ReconcileRuns: the daemon's list against the project's. Runs the project ended or moved are cancelled,
   and a run that is alive gets what waits.
   Fixed: a run the project has as running that the daemon does not have is lost; it fails and the thread is placed
   again when it was mid-turn or something waits. One it has as starting is sent once more. *)
Heartbeat(m) ==
  /\ online[m] /\ Len(runs) < MaxRuns
  /\ hbDone' = [hbDone EXCEPT ![m] = TRUE]
  /\ LET keep == {r \in procs[m] : runs[r].m = m /\ runs[r].st \notin Terminal}
         lost == {r \in Ids : runs[r].m = m /\ runs[r].st = "running" /\ r \notin procs[m]}
         live == {r \in keep : runs[r].st = "running"}
         sent == {r \in Ids : Fixed /\ runs[r].m = m /\ runs[r].st = "starting"}
         ps   == [procs EXCEPT ![m] = keep \cup sent]
     IN IF Fixed /\ lost # {}
        THEN LET rs == [r \in Ids |-> IF r \in lost THEN [runs[r] EXCEPT !.st = "failed"] ELSE runs[r]] IN
             /\ IF inTurn \/ mail THEN Place(rs, ps, {})
                ELSE runs' = rs /\ procs' = ps /\ UNCHANGED <<tstate, byYou, inTurn>>
             /\ UNCHANGED mail
        ELSE /\ procs' = ps /\ UNCHANGED <<runs, tstate, byYou, inTurn>>
             /\ mail' = (mail /\ live = {})
  /\ UNCHANGED <<online, moving>>

\* MoveRunsOff, first half: the computer stayed away (or was removed); its active runs are read.
MoveRead(m) ==
  /\ ~online[m]
  /\ moving' = moving \cup {r \in Active : runs[r].m = m}
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, online, procs, hbDone, mail>>

\* MoveRun, second half: finished (between turns) or failed and placed elsewhere.
MoveDo == \E r \in moving :
  /\ Len(runs) < MaxRuns
  /\ moving' = moving \ {r}
  /\ IF Fixed /\ runs[r].st \in Terminal
     THEN UNCHANGED <<runs, tstate, byYou, inTurn, procs>>
     ELSE IF ~inTurn /\ ~mail
     THEN runs' = SetSt(runs, r, "finished") /\ UNCHANGED <<tstate, byYou, inTurn, procs>>
     ELSE Place(SetSt(runs, r, "failed"), procs, {runs[r].m})
  /\ UNCHANGED <<online, hbDone, mail>>

\* The computer lost what it kept of its agents, as with a new disk. It is away then.
Forget(m) ==
  /\ procs[m] # {}
  /\ procs' = [procs EXCEPT ![m] = {}] /\ online' = [online EXCEPT ![m] = FALSE]
  /\ hbDone' = [hbDone EXCEPT ![m] = FALSE]
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, moving, mail>>

\* The agent has done all that it was given, and its lines say so (RunLines -> turnDone).
TurnEnd(m) == \E r \in procs[m] :
  /\ online[m] /\ runs[r].m = m /\ runs[r].st = "running" /\ tstate = "working" /\ inTurn /\ ~mail
  /\ inTurn' = FALSE
  /\ UNCHANGED <<runs, tstate, byYou, online, procs, hbDone, moving, mail>>

\* The agent leaves its run (idle for long, or its program came to nothing): RunFinish. What waits starts the next run.
RunExit(m) == \E r \in procs[m] :
  /\ online[m] /\ Len(runs) < MaxRuns
  /\ LET ps == [procs EXCEPT ![m] = @ \ {r}] IN
     IF runs[r].m = m /\ runs[r].st \notin Terminal
     THEN IF Fixed /\ mail
          THEN Place(SetSt(runs, r, "finished"), ps, {})
          ELSE /\ runs' = SetSt(runs, r, "finished") /\ procs' = ps
               /\ inTurn' = IF tstate = "working" THEN FALSE ELSE inTurn
               /\ UNCHANGED <<tstate, byYou>>
     ELSE procs' = ps /\ UNCHANGED <<runs, inTurn, tstate, byYou>>
  /\ UNCHANGED <<online, hbDone, moving, mail>>

\* closeRun: the latest active run finishes; its agent is cancelled when the computer is here.
Close(st, you) ==
  /\ tstate' = st /\ byYou' = you /\ inTurn' = FALSE
  /\ IF Active = {} THEN UNCHANGED <<runs, procs>>
     ELSE LET r == Latest  m == runs[Latest].m IN
          /\ runs' = SetSt(runs, r, "finished")
          /\ procs' = IF online[m] THEN [procs EXCEPT ![m] = @ \ {r}] ELSE procs
  /\ UNCHANGED <<online, hbDone, moving>>

\* A pause keeps what waits. Nothing that was said before a thread was resolved goes on.
Pause   == tstate = "working" /\ Close("paused", TRUE) /\ UNCHANGED mail
Resolve == tstate # "done" /\ Close("done", FALSE) /\ mail' = FALSE

Resume ==
  /\ tstate = "paused" /\ Len(runs) < MaxRuns
  /\ IF Active # {} THEN UNCHANGED <<runs, tstate, byYou, inTurn, procs>>
     ELSE Place(runs, procs, {})
  /\ UNCHANGED <<online, hbDone, moving, mail>>

(* The project side restarts: what it kept in memory is gone. The runs, the thread and the mail are records, and
   MoveRunsOff reads again. *)
Restart ==
  /\ moving' = {}
  /\ UNCHANGED <<runs, tstate, byYou, inTurn, online, procs, hbDone, mail>>

Next == \/ Say \/ ReplacePaused \/ MoveDo \/ Pause \/ Resolve \/ Resume \/ Restart
        \/ \E m \in Machines : \/ Accept(m) \/ Disconnect(m) \/ Reconnect(m) \/ Heartbeat(m)
                               \/ MoveRead(m) \/ Forget(m) \/ TurnEnd(m) \/ RunExit(m)

Spec == Init /\ [][Next]_vars

--------------------------------------------------------------------------
\* I1. A thread has at most one active run.
OneActiveRun == Cardinality(Active) <= 1

\* I2. At most one live agent works for the thread's active runs.
OneLiveAgent == Cardinality({<<m, r>> \in Machines \X Ids : r \in procs[m] /\ r \in Active}) <= 1

\* I3. A paused or resolved thread has no active run.
StoppedHasNoRun == tstate \in {"paused", "done"} => Active = {}

\* I4. Once a connected computer's heartbeat was reconciled, every run the project shows as starting or running there is
\* alive.
NoLostRun == \A m \in Machines : (online[m] /\ hbDone[m]) =>
               \A r \in Ids : (runs[r].m = m /\ runs[r].st \in {"starting", "running"}) => r \in procs[m]

\* I6. What is said to a thread that is not paused or resolved has a run that brings it to the agent.
MailHasRun == (mail /\ tstate = "working") => Active # {}

\* I5. A finished or failed run never changes state again.
TerminalStays == [][\A r \in Ids : runs[r].st \in Terminal => runs'[r].st = runs[r].st]_vars
=============================================================================
