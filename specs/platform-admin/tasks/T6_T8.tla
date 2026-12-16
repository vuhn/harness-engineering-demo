---- MODULE T6_T8 ----
\* One tenant under concurrent platform actions that change its access data.
\* role    = tenant_memberships.role per user (Postgres)
\* status  = tenants.status (Postgres)
\* tuple   = the tenant_admin / member tuple per user (OpenFGA)
\* active  = the tenant's active tuple (OpenFGA)
\* lock    = the tenant row lock (SELECT ... FOR NO KEY UPDATE)
\* seen    = a request passed the last-admin rule and may write
\* drift   = a commit failed after the OpenFGA Write (known, repaired by hand)
\* All users are active: deactivation is T9.
EXTENDS Naturals, FiniteSets, TLC

CONSTANTS Requests, Users,
          Op,       \* request -> "demote" | "remove" | "suspend" | "reactivate"
          Target,   \* request -> the user of a demote or remove
          Locked    \* FALSE: no tenant row lock (naive)

VARIABLES role, status, tuple, active, lock, pc, drift

vars == <<role, status, tuple, active, lock, pc, drift>>

CONSTANTS r1, r2, r3, r4, u1, u2
OpDef == (r1 :> "demote") @@ (r2 :> "remove") @@ (r3 :> "suspend") @@ (r4 :> "reactivate")
TargetDef == (r1 :> u1) @@ (r2 :> u2) @@ (r3 :> u1) @@ (r4 :> u1)

Level(x) == CASE x = "admin" -> 2 [] x = "member" -> 1 [] x = "none" -> 0

Init == /\ role = [u \in Users |-> "admin"]
        /\ tuple = [u \in Users |-> "admin"]
        /\ status = "active"
        /\ active = TRUE
        /\ lock = "free"
        /\ pc = [r \in Requests |-> "start"]
        /\ drift = FALSE

Unlock == lock' = IF Locked THEN "free" ELSE lock

\* S-lock
Lock(r) ==
    /\ pc[r] = "start"
    /\ Locked => lock = "free"
    /\ lock' = IF Locked THEN r ELSE lock
    /\ pc' = [pc EXCEPT ![r] = "locked"]
    /\ UNCHANGED <<role, status, tuple, active, drift>>

Member(r) == Op[r] \in {"demote", "remove"}

LastAdmin(r) == /\ role[Target[r]] = "admin"
                /\ ~\E u \in Users \ {Target[r]} : role[u] = "admin"

\* the read and the decision; the write is a later step
Check(r) ==
    /\ pc[r] = "locked"
    /\ IF Member(r) /\ LastAdmin(r)
         THEN /\ pc' = [pc EXCEPT ![r] = "refused"]
              /\ Unlock
         ELSE /\ pc' = [pc EXCEPT ![r] = "checked"]
              /\ UNCHANGED lock
    /\ UNCHANGED <<role, status, tuple, active, drift>>

\* one OpenFGA Write: applied whole
Write(r) ==
    /\ pc[r] = "checked"
    /\ tuple' = CASE Op[r] = "demote" /\ role[Target[r]] # "none" -> [tuple EXCEPT ![Target[r]] = "member"]
                  [] Op[r] = "remove" -> [tuple EXCEPT ![Target[r]] = "none"]
                  [] OTHER -> tuple
    /\ active' = CASE Op[r] = "suspend" -> FALSE
                   [] Op[r] = "reactivate" -> TRUE
                   [] OTHER -> active
    /\ pc' = [pc EXCEPT ![r] = "written"]
    /\ UNCHANGED <<role, status, lock, drift>>

WriteFail(r) ==
    /\ pc[r] = "checked"
    /\ pc' = [pc EXCEPT ![r] = "failed"]
    /\ Unlock
    /\ UNCHANGED <<role, status, tuple, active, drift>>

Commit(r) ==
    /\ pc[r] = "written"
    /\ role' = CASE Op[r] = "demote" /\ role[Target[r]] # "none" -> [role EXCEPT ![Target[r]] = "member"]
                 [] Op[r] = "remove" -> [role EXCEPT ![Target[r]] = "none"]
                 [] OTHER -> role
    /\ status' = CASE Op[r] = "suspend" -> "suspended"
                   [] Op[r] = "reactivate" -> "active"
                   [] OTHER -> status
    /\ pc' = [pc EXCEPT ![r] = "done"]
    /\ Unlock
    /\ UNCHANGED <<tuple, active, drift>>

CommitFail(r) ==
    /\ pc[r] = "written"
    /\ drift' = TRUE
    /\ pc' = [pc EXCEPT ![r] = "failed"]
    /\ Unlock
    /\ UNCHANGED <<role, status, tuple, active>>

Finished == \A r \in Requests : pc[r] \in {"done", "refused", "failed"}

Next == \/ \E r \in Requests : \/ Lock(r) \/ Check(r) \/ Write(r)
                               \/ WriteFail(r) \/ Commit(r) \/ CommitFail(r)
        \/ (Finished /\ UNCHANGED vars)

Spec == Init /\ [][Next]_vars

\* a tenant never loses its last admin
KeepsAdmin == \E u \in Users : role[u] = "admin"
\* without a failed commit, the two stores agree once all requests are over
Agree == (Finished /\ ~drift) => /\ \A u \in Users : tuple[u] = role[u]
                                 /\ active = (status = "active")
\* a member change never leaves a user with more than Postgres says, even after a failure
NoExtraRole == Finished => \A u \in Users : Level(tuple[u]) <= Level(role[u])
====
