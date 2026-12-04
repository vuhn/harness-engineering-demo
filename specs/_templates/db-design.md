# DB design: <feature>

Must not break the running system. See `.agents/skills/db-design/SKILL.md` for the rules. Write "none" with a reason rather than dropping a heading.

## 1. Summary
<what data the feature stores and why, 3 lines>. Next migration number: <n>.

## 2. Current schema touched
<existing tables and migrations this feature reads, alters or references>

## 3. Access paths
| # | Query (what, by whom) | Filter / sort | Rows | Frequency | Read / write |
| --- | --- | --- | --- | --- | --- |

## 4. ER diagram
```mermaid
erDiagram
    PARENT ||--o{ CHILD : has
```

## 5. Table schemas
Full DDL of each new table; exact `ALTER` statements for changed ones.

| Column | Type | Null | Default | Meaning |
| --- | --- | --- | --- | --- |

**Backward compatible because:** <why the previous build keeps working>

## 6. Design decisions
<keys, FK actions, types, what was deliberately not added>

## 7. Indexes
| Index | Table (columns) | Serves query # | Unique? | Cost note |
| --- | --- | --- | --- | --- |

## 8. Query plans
<SQL of each non-PK query path and its EXPLAIN node>

## 9. Migration plan
1. Expand: <migration file, Up / Down>
2. Backfill: <separate step, in batches>
3. Contract (later release): <drop / rename>

Locks and rollback: <notes>

## 10. Checks
- [ ] Nothing breaks the running system
- [ ] Data separation stated per table
- [ ] FK `ON DELETE`, UNIQUE and CHECK chosen on purpose
- [ ] Every access path maps to a PK, UNIQUE or named index; no redundant index
- [ ] No N+1, no `SELECT *`, every list bounded
- [ ] Down migration works (or irreversibility stated)
- [ ] Seed data and schema docs updated
- [ ] Dry run done; previous build smoke-tested; restore point noted

## 11. Docs and seed changes
-

## 12. `force-allow-breaking` exceptions
<none, or each one with its reason and the release order that makes it safe>
