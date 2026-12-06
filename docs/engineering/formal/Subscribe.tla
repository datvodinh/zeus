----------------------------- MODULE Subscribe -----------------------------
(* One app's subscription to one stream (eventlog.publish, gateway/app.go pump).
   The log publishes each stored event to the subscriber's bounded channel and drops it when the channel is full.
   The pump replays from the log, then forwards live events, replaying again when it sees a gap.

   Fixed = FALSE: a drop is only noticed when a later event arrives.
   Fixed = TRUE:  a drop marks the subscriber as behind, and the pump replays from the log. *)
EXTENDS Naturals, Sequences

CONSTANTS N, K, Fixed

VARIABLES head,      \* the stream's last seq
          ch,        \* the subscriber's channel
          behind,    \* Fixed: a publish was dropped since the last replay
          mode,      \* "replay" | "live"
          last,      \* last seq pushed to the app
          sent       \* what the app received, in order

vars == <<head, ch, behind, mode, last, sent>>

Init == head = 0 /\ ch = <<>> /\ behind = FALSE /\ mode = "replay" /\ last = 0 /\ sent = <<>>

Range(a, b) == [i \in 1..(b - a + 1) |-> a + i - 1]

Publish ==
          /\ head < N /\ head' = head + 1
          /\ IF Len(ch) < K THEN (ch' = ch \o <<head + 1>> /\ UNCHANGED behind)
             ELSE (ch' = ch /\ behind' = TRUE)
          /\ UNCHANGED <<mode, last, sent>>

Replay == /\ mode = "replay"
          /\ sent' = sent \o Range(last + 1, head) /\ last' = head /\ mode' = "live"
          /\ behind' = FALSE
          /\ UNCHANGED <<head, ch>>

Live == /\ mode = "live" /\ ch # <<>>
        /\ LET ev == Head(ch) IN
           /\ ch' = Tail(ch)
           /\ IF ev <= last THEN UNCHANGED <<mode, last, sent>>
              ELSE IF ev # last + 1 THEN (mode' = "replay" /\ UNCHANGED <<last, sent>>)
              ELSE (sent' = sent \o <<ev>> /\ last' = ev /\ UNCHANGED mode)
        /\ UNCHANGED <<head, behind>>

CatchUp == /\ Fixed /\ mode = "live" /\ behind
           /\ mode' = "replay" /\ UNCHANGED <<head, ch, behind, last, sent>>

Next == Publish \/ Replay \/ Live \/ CatchUp
Spec == Init /\ [][Next]_vars /\ WF_vars(Replay) /\ WF_vars(Live) /\ WF_vars(CatchUp)

\* U1. The app receives events in seq order, each once, with no gap.
InOrderNoGap == sent = Range(1, last)
\* U2. Once the stream is quiet the app has all of it.
CaughtUp == <>[](head = N) => <>[](last = head)
=============================================================================
