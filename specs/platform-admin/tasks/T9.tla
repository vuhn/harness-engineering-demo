---- MODULE T9 ----
\* The platform admins under concurrent platform actions.
\* row     = a platform_admins row per user (Postgres)
\* status  = users.status (Postgres)
\* tuple   = the platform_admin tuple per user (OpenFGA)
\* lock    = pg_advisory_xact_lock(platform_admins)
\* drift   = a commit failed after the OpenFGA Write (known, repaired by hand)
\* stale   = a request changed something although its caller was no longer an
\*           active admin
EXTENDS Naturals, FiniteSets, TLC

CONSTANTS Requests, Users,
          Op,       \* request -> "grant" | "revoke" | "deactivate" | "reactivate"
          Target,   \* request -> the user it acts on
          Actor,    \* request -> the admin who sends it
          Locked,   \* FALSE: no platform admins lock (naive)
          Recheck   \* FALSE: the permission is checked only before the lock

VARIABLES row, status, tuple, lock, pc, seen, drift, stale

vars == <<row, status, tuple, lock, pc, seen, drift, stale>>

CONSTANTS r1, r2, r3, r4, r5, u1, u2, u3
OpDef == (r1 :> "revoke") @@ (r2 :> "deactivate") @@ (r3 :> "grant") @@ (r4 :> "revoke") @@ (r5 :> "reactivate")
TargetDef == (r1 :> u1) @@ (r2 :> u2) @@ (r3 :> u3) @@ (r4 :> u3) @@ (r5 :> u2)
\* r5 is a user who reactivates themselves while being deactivated
ActorDef == (r1 :> u2) @@ (r2 :> u1) @@ (r3 :> u1) @@ (r4 :> u2) @@ (r5 :> u2)

\* u1 and u2 are platform admins, u3 is a deactivated non-admin
Init == /\ row = [u \in Users |-> u # u3]
        /\ tuple = [u \in Users |-> u # u3]
        /\ status \in {[u \in Users |-> "active"],
                       [u \in Users |-> IF u = u3 THEN "deactivated" ELSE "active"]}
        /\ lock = "free"
        /\ pc = [r \in Requests |-> "start"]
        /\ seen = [r \in Requests |-> FALSE]
        /\ drift = FALSE
        /\ stale = FALSE

Unlock(r) == lock' = IF Locked /\ lock = r THEN "free" ELSE lock

\* what the authorizer answers: an active user with the tuple
MayAct(u) == tuple[u] /\ status[u] = "active"

\* the permission check before anything else, outside the lock
Authorize(r) ==
    /\ pc[r] = "start"
    /\ pc' = [pc EXCEPT ![r] = IF MayAct(Actor[r]) THEN "authorized" ELSE "refused"]
    /\ UNCHANGED <<row, status, tuple, lock, seen, drift, stale>>

Lock(r) ==
    /\ pc[r] = "authorized"
    /\ Locked => lock = "free"
    /\ lock' = IF Locked THEN r ELSE lock
    /\ pc' = [pc EXCEPT ![r] = "locked"]
    /\ UNCHANGED <<row, status, tuple, seen, drift, stale>>

LastAdmin(u) == /\ row[u] /\ status[u] = "active"
                /\ ~\E v \in Users \ {u} : row[v] /\ status[v] = "active"

Refused(r) == \/ Recheck /\ ~MayAct(Actor[r])
              \/ Op[r] \in {"revoke", "deactivate"} /\ LastAdmin(Target[r])
              \/ Op[r] = "grant" /\ status[Target[r]] # "active"

\* the reads and the decision; what they saw is kept for the later steps
Check(r) ==
    /\ pc[r] = "locked"
    /\ IF Refused(r)
         THEN /\ pc' = [pc EXCEPT ![r] = "refused"]
              /\ Unlock(r)
              /\ UNCHANGED seen
         ELSE /\ pc' = [pc EXCEPT ![r] = IF Op[r] \in {"deactivate", "reactivate"} THEN "written" ELSE "checked"]
              /\ seen' = [seen EXCEPT ![r] = TRUE]
              /\ UNCHANGED lock
    /\ UNCHANGED <<row, status, tuple, drift, stale>>

\* one OpenFGA Write; deactivate has none
Write(r) ==
    /\ pc[r] = "checked"
    /\ tuple' = [tuple EXCEPT ![Target[r]] = (Op[r] = "grant")]
    /\ stale' = (stale \/ ~MayAct(Actor[r]))
    /\ pc' = [pc EXCEPT ![r] = "written"]
    /\ UNCHANGED <<row, status, lock, seen, drift>>

WriteFail(r) ==
    /\ pc[r] = "checked"
    /\ pc' = [pc EXCEPT ![r] = "failed"]
    /\ Unlock(r)
    /\ UNCHANGED <<row, status, tuple, seen, drift, stale>>

Commit(r) ==
    /\ pc[r] = "written"
    /\ row' = CASE Op[r] = "grant" -> [row EXCEPT ![Target[r]] = TRUE]
                [] Op[r] = "revoke" -> [row EXCEPT ![Target[r]] = FALSE]
                [] OTHER -> row
    /\ status' = CASE Op[r] = "deactivate" -> [status EXCEPT ![Target[r]] = "deactivated"]
                   [] Op[r] = "reactivate" -> [status EXCEPT ![Target[r]] = "active"]
                   [] OTHER -> status
    /\ stale' = (stale \/ (Op[r] \in {"deactivate", "reactivate"} /\ ~MayAct(Actor[r])))
    /\ pc' = [pc EXCEPT ![r] = "done"]
    /\ Unlock(r)
    /\ UNCHANGED <<tuple, seen, drift>>

CommitFail(r) ==
    /\ pc[r] = "written"
    /\ drift' = (drift \/ Op[r] \in {"grant", "revoke"})
    /\ pc' = [pc EXCEPT ![r] = "failed"]
    /\ Unlock(r)
    /\ UNCHANGED <<row, status, tuple, seen, stale>>

Finished == \A r \in Requests : pc[r] \in {"done", "refused", "failed"}

Next == \/ \E r \in Requests : \/ Authorize(r) \/ Lock(r) \/ Check(r) \/ Write(r)
                               \/ WriteFail(r) \/ Commit(r) \/ CommitFail(r)
        \/ (Finished /\ UNCHANGED vars)

Spec == Init /\ [][Next]_vars

\* there is always an active platform admin
KeepsAdmin == \E u \in Users : row[u] /\ status[u] = "active"
\* nobody changes anything after losing the right to
NoStaleActor == ~stale
\* without a failed commit, the two stores agree once all requests are over
Agree == (Finished /\ ~drift) => \A u \in Users : tuple[u] = row[u]
====
