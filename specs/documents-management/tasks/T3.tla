---- MODULE T3 ----
\* Tree changes of one tenant that run at once: move A into B, move B into A,
\* create N inside A, delete A.
\* parent = the depth 1 rows of document_item_paths, committed ("root": the hidden root)
\* live   = the items that exist with deleted_at IS NULL, committed
\* tuples = the items whose tenant, parent and owner tuples are in OpenFGA
\* lock   = who holds the row lock of the tenant
EXTENDS Naturals
CONSTANT Locked \* TRUE: every change holds the tenant lock (the design). FALSE: naive.

Items == {"A", "B", "N"}
Changes == {"moveA", "moveB", "create", "delete"}

VARIABLES parent, live, tuples, lock, pc, seen

vars == <<parent, live, tuples, lock, pc, seen>>

Init ==
    /\ parent = [i \in Items |-> "root"]
    /\ live = {"A", "B"}
    /\ tuples = {"A", "B"}
    /\ lock = "free"
    /\ pc = [c \in Changes |-> "start"]
    /\ seen = [c \in Changes |-> {}]

\* What is inside i, i included, as the committed rows say.
RECURSIVE Climb(_, _, _)
Climb(i, top, steps) ==
    IF i = top THEN TRUE
    ELSE IF i = "root" \/ steps = 0 THEN FALSE
    ELSE Climb(parent[i], top, steps - 1)
Inside(top) == {i \in live : Climb(i, top, 3)}

Node(c) == IF c = "moveB" THEN "B" ELSE "A"
Dest(c) == IF c = "moveA" THEN "B" ELSE "A"

\* What the change depends on, as read inside the transaction.
Ok(c) ==
    CASE c \in {"moveA", "moveB"} -> Node(c) \in live /\ Dest(c) \in live /\ Dest(c) \notin Inside(Node(c))
      [] OTHER -> "A" \in live

Free(c) == IF lock = c THEN "free" ELSE lock

\* Lock the tenant, then read again. Without the lock this is only a read.
Read(c) ==
    /\ pc[c] = "start"
    /\ Locked => lock = "free"
    /\ IF Ok(c)
       THEN /\ lock' = IF Locked THEN c ELSE lock
            /\ pc' = [pc EXCEPT ![c] = "write"]
            /\ seen' = [seen EXCEPT ![c] = Inside("A")]
       ELSE /\ pc' = [pc EXCEPT ![c] = "done"]   \* refused: roll back
            /\ UNCHANGED <<lock, seen>>
    /\ UNCHANGED <<parent, live, tuples>>

\* The one OpenFGA Write, before the commit. A move or delete changes no access.
Write(c) ==
    /\ pc[c] = "write"
    /\ tuples' = IF c = "create" THEN tuples \cup {"N"} ELSE tuples
    /\ pc' = [pc EXCEPT ![c] = "commit"]
    /\ UNCHANGED <<parent, live, lock, seen>>

WriteFails(c) ==  \* roll back
    /\ pc[c] = "write"
    /\ lock' = Free(c)
    /\ pc' = [pc EXCEPT ![c] = "done"]
    /\ UNCHANGED <<parent, live, tuples, seen>>

Commit(c) ==
    /\ pc[c] = "commit"
    /\ parent' = CASE c \in {"moveA", "moveB"} -> [parent EXCEPT ![Node(c)] = Dest(c)]
                   [] c = "create" -> [parent EXCEPT !["N"] = "A"]
                   [] OTHER -> parent
    /\ live' = CASE c = "create" -> live \cup {"N"}
                 [] c = "delete" -> live \ seen[c]
                 [] OTHER -> live
    /\ lock' = Free(c)
    /\ pc' = [pc EXCEPT ![c] = "done"]
    /\ UNCHANGED <<tuples, seen>>

CommitFails(c) ==  \* the tuples stay
    /\ pc[c] = "commit"
    /\ lock' = Free(c)
    /\ pc' = [pc EXCEPT ![c] = "done"]
    /\ UNCHANGED <<parent, live, tuples, seen>>

Done == (\A c \in Changes : pc[c] = "done") /\ UNCHANGED vars

Next ==
    \/ \E c \in Changes : Read(c) \/ Write(c) \/ WriteFails(c) \/ Commit(c) \/ CommitFails(c)
    \/ Done

Spec == Init /\ [][Next]_vars

\* Every item still hangs from the root.
NoCycle == \A i \in Items : Climb(i, "root", 3)

\* Nothing stays live inside a deleted folder.
NothingLiveInsideDeleted == \A i \in live : parent[i] = "root" \/ parent[i] \in live

\* A live item is one its owner can reach.
LiveHasTuples == live \subseteq tuples
====
