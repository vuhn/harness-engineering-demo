---- MODULE T3 ----
\* Sign-in attempts of ONE (lower-case username, client address) key, inside one
\* 15-minute window. Expiry of old failures is not modelled.
\* fails    = failures the limiter remembers for the key (memory)
\* reserved = attempts admitted and not yet finished (memory)
\* pc       = where each request is; "verifying" holds one of the Slots
EXTENDS Naturals, FiniteSets

CONSTANTS Requests, Limit, Slots,
          Reserve  \* FALSE: check the failures now, record later (naive)

VARIABLES fails, reserved, pc

vars == <<fails, reserved, pc>>

Verifying == {r \in Requests : pc[r] = "verifying"}

Release == IF Reserve THEN reserved - 1 ELSE reserved

Init == /\ fails = 0
        /\ reserved = 0
        /\ pc = [r \in Requests |-> "start"]

\* S3: admit or refuse
Admit(r) ==
    /\ pc[r] = "start"
    /\ IF fails + reserved < Limit
         THEN /\ pc' = [pc EXCEPT ![r] = "admitted"]
              /\ reserved' = IF Reserve THEN reserved + 1 ELSE reserved
         ELSE /\ pc' = [pc EXCEPT ![r] = "refused"]
              /\ UNCHANGED reserved
    /\ UNCHANGED fails

\* S5: take a verification slot, or give the reservation back
TakeSlot(r) ==
    /\ pc[r] = "admitted"
    /\ Cardinality(Verifying) < Slots
    /\ pc' = [pc EXCEPT ![r] = "verifying"]
    /\ UNCHANGED <<fails, reserved>>

NoSlot(r) ==
    /\ pc[r] = "admitted"
    /\ Cardinality(Verifying) >= Slots
    /\ pc' = [pc EXCEPT ![r] = "refused"]
    /\ reserved' = Release
    /\ UNCHANGED fails

\* S7: unknown user, wrong password or deactivated user
Wrong(r) ==
    /\ pc[r] = "verifying"
    /\ fails' = fails + 1
    /\ reserved' = Release
    /\ pc' = [pc EXCEPT ![r] = "done"]

\* S8: right password of an active user
Right(r) ==
    /\ pc[r] = "verifying"
    /\ fails' = 0
    /\ reserved' = Release
    /\ pc' = [pc EXCEPT ![r] = "done"]

\* S9: Postgres down, request cancelled, or the token cannot be signed
Abort(r) ==
    /\ pc[r] \in {"admitted", "verifying"}
    /\ reserved' = Release
    /\ pc' = [pc EXCEPT ![r] = "done"]
    /\ UNCHANGED fails

Finished == \A r \in Requests : pc[r] \in {"done", "refused"}

Next == \/ \E r \in Requests : \/ Admit(r) \/ TakeSlot(r) \/ NoSlot(r)
                               \/ Wrong(r) \/ Right(r) \/ Abort(r)
        \/ (Finished /\ UNCHANGED vars)

Spec == Init /\ [][Next]_vars

BoundedFailures == fails <= Limit
BoundedSlots == Cardinality(Verifying) <= Slots
NoLeak == Finished => reserved = 0
====
