---- MODULE T2 ----
\* fga-load against a concurrent removal of access (revoke platform admin, T9).
\* row   = the platform_admins row committed in Postgres
\* tuple = the platform_admin tuple in OpenFGA
\* shared / exclusive = the holders of the "access" advisory lock
CONSTANT Locked \* TRUE: both sides take the lock (the design). FALSE: naive.

VARIABLES row, tuple, shared, exclusive, w, l, seen

vars == <<row, tuple, shared, exclusive, w, l, seen>>

Init ==
    /\ row = TRUE
    /\ tuple \in BOOLEAN   \* FALSE: an emptied store, the reason to load
    /\ shared = FALSE
    /\ exclusive = FALSE
    /\ w = "start"
    /\ l = "start"
    /\ seen = FALSE

\* The writer (the api): lock, delete the row (not yet visible), Write, commit.
WLock ==
    /\ w = "start"
    /\ Locked => ~exclusive
    /\ shared' = Locked
    /\ w' = "write"
    /\ UNCHANGED <<row, tuple, exclusive, l, seen>>

WWrite ==
    /\ w = "write"
    /\ tuple' = FALSE
    /\ w' = "commit"
    /\ UNCHANGED <<row, shared, exclusive, l, seen>>

WWriteFails ==  \* OpenFGA down: rollback
    /\ w = "write"
    /\ shared' = FALSE
    /\ w' = "done"
    /\ UNCHANGED <<row, tuple, exclusive, l, seen>>

WCommit ==
    /\ w = "commit"
    /\ row' = FALSE
    /\ shared' = FALSE
    /\ w' = "done"
    /\ UNCHANGED <<tuple, exclusive, l, seen>>

WCommitFails ==  \* the tuple is gone, the row stays: less access
    /\ w = "commit"
    /\ shared' = FALSE
    /\ w' = "done"
    /\ UNCHANGED <<row, tuple, exclusive, l, seen>>

\* The loader (fga-load): lock, read committed rows, Write, end the transaction.
LLock ==
    /\ l = "start"
    /\ Locked => ~shared
    /\ exclusive' = Locked
    /\ l' = "read"
    /\ UNCHANGED <<row, tuple, shared, w, seen>>

LRead ==
    /\ l = "read"
    /\ seen' = row
    /\ l' = "write"
    /\ UNCHANGED <<row, tuple, shared, exclusive, w>>

LWrite ==  \* only adds
    /\ l = "write"
    /\ tuple' = (tuple \/ seen)
    /\ exclusive' = FALSE
    /\ l' = "done"
    /\ UNCHANGED <<row, shared, w, seen>>

LFails ==  \* Postgres or OpenFGA down: nothing added, lock released
    /\ l \in {"read", "write"}
    /\ exclusive' = FALSE
    /\ l' = "done"
    /\ UNCHANGED <<row, tuple, shared, w, seen>>

Done == w = "done" /\ l = "done" /\ UNCHANGED vars

Next ==
    \/ WLock \/ WWrite \/ WWriteFails \/ WCommit \/ WCommitFails
    \/ LLock \/ LRead \/ LWrite \/ LFails
    \/ Done

Spec == Init /\ [][Next]_vars

\* Once both have finished, OpenFGA grants nothing Postgres does not record.
NoExtraAccess == (w = "done" /\ l = "done") => (tuple => row)

\* The loader never runs beside a writer.
Exclusion == ~(shared /\ exclusive)
====
