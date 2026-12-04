---
name: db-design
description: Stage 3 of the feature SDLC. Design production-safe Postgres schema changes (goose migrations) that never break the running system; writes specs/<feature>/db-design.md with full table schemas, a scoped ER diagram, indexes tied to query paths, and expand/backfill/contract steps. Use whenever a feature adds or changes tables, columns, indexes, constraints, or data.
---

# DB design

Input: approved `system-design.md`; when that stage is skipped or there is no feature, the approved requirements or the user's request. Output: `specs/<feature>/db-design.md` (template below), then migration SQL during build.
The document is the thing a reviewer approves, so it must show the schema itself: a prose summary of a table is a failure. If no table or column changes, say so in one line and still list the query paths the feature adds and the index (existing or new) that serves each.

## Read first
The project's schema docs, the newest migrations (the next number follows the highest) and the code that runs the queries. Copy the style of a nearby migration rather than inventing one.

## Method (in this order)
1. **List the access paths first.** From the system design, write every query the feature will run: who calls it, the filter columns, the sort, the expected row count, read or write, and how hot it is. Tables and indexes come from this list, never the other way round.
2. **Model the data.** Entities, owner (which domain), cardinality (1:1, 1:N, N:M), lifecycle (immutable, append-only, mutable, cache), who deletes it.
3. **Write the DDL** for every new or changed table in full (see schema rules).
4. **Choose indexes** from the access paths (see indexing rules); say which path each one serves, and which tables need none.
5. **Plan the rollout** (expand -> backfill -> contract) and the rollback.
6. **Prove it**: dry run and EXPLAIN (see verification).

## Schema rules
Follow the project's own conventions for keys, tenancy and names first. Otherwise:
- **Keys**: one clear primary key per table. A 1:1 child is keyed by the parent id. Do not add a surrogate id nobody references.
- **Types**: `text`, `boolean`, `integer`/`bigint`, `timestamptz` (never `timestamp`), `numeric` for money (never float).
- **Constraints do the validation the app would otherwise forget**: `NOT NULL` by default; `CHECK` for ranges and closed value sets; `UNIQUE` for every natural key; `FOREIGN KEY` for every reference, with `ON DELETE` chosen on purpose. A new FK or UNIQUE on a table with data must not be violated by existing rows.
- **JSONB only for data the SQL never filters, sorts or joins on.**
- **No duplicated facts** (3NF). Denormalize only for a measured read problem, and say who keeps the copy right.
- **No generic tables** (EAV, `kind`-discriminated shared tables).
- **Data separation**: if the system has tenants or owners, state per table how a row is limited to them.

## Indexing rules
- Every access path is served by the PK, a UNIQUE or a named index. Write the mapping in the doc: `query -> index -> why it is enough`. A path with none must say why a scan is fine.
- Composite index order: equality columns first, then the range or sort column.
- A composite PK already indexes its leading columns. A FK column that cascades or is joined on needs an index that leads with it.
- Each index costs writes and storage: justify it by a query.
- Create indexes on existing tables `CONCURRENTLY` (`-- +goose NO TRANSACTION`).

## Query rules
- No N+1; select named columns, never `SELECT *`; list queries do not load large columns they do not show.
- Bound every list (parent, limit or pagination) and say the expected maximum.
- Writes that must be atomic are one transaction; guard concurrent writes with a constraint or a version, not with read-then-write.
- Check `EXPLAIN (ANALYZE, BUFFERS)` for every new query path that is not a PK lookup.

## Never break the running system
Old and new code both run against the schema during a rollout. Forbidden in one step: drop or rename a column or table in use, change enum or CHECK value sets, NOT NULL -> NULL, new NOT NULL column without DEFAULT, narrowing a type, adding a UNIQUE or FK that existing rows violate.
- **Expand -> backfill -> contract.** Release N: add nullable or defaulted columns, tables, indexes. Between: backfill in batches, outside the schema transaction. Release N+1 or later: add constraints (`NOT VALID`, then `VALIDATE CONSTRAINT`) and drop the old shape once no code reads it.
- Say which statements take heavy locks and why they are quick. Set `lock_timeout` for DDL on a hot table.
- A rollback of the app must still work on the new schema. The Down migration must work, or say why it is irreversible.
- Mark an unavoidable exception `-- force-allow-breaking: <reason>` and justify it in the doc; `.agents/scripts/check-migrations.sh` rejects the rest. The flag applies to the one statement it sits on or precedes.
- Never edit a committed migration; add a new one (a hook blocks it). One concern per migration file.
- Update seed data and schema docs in the same change.

## Verification (evidence, not claims)
- Dry run Up and Down on a copy with data; paste the result.
- Run `.agents/scripts/check-migrations.sh`, then start the previous build against the migrated database and smoke-test it.
- Take a restore point before applying to a database that matters.

## Output template (`specs/<feature>/db-design.md`)
Every heading below is required; write "none" with a reason rather than dropping one.

1. **Summary**: what data the feature stores and why, in 3 lines. Next migration number.
2. **Current schema touched**: the existing tables and migrations this feature reads, alters or references.
3. **Access paths**: table `# | query (what, by whom) | filter / sort | rows | frequency | read/write`.
4. **ER diagram**: a Mermaid `erDiagram` of the new and changed tables plus the tables they relate to, with column types and PK/FK/UK. Mark new items (`%% NEW`).
5. **Table schemas**: the full DDL of each new table, the exact `ALTER` statements of each changed one, and a column table `column | type | null | default | meaning`. Each change has a **Backward compatible because** line.
6. **Design decisions**: why these keys, FK actions and types, and what was deliberately not added.
7. **Indexes**: table `index | table (columns) | serves query # | unique? | cost note`, with the index DDL.
8. **Query plans**: the SQL of each non-PK query path and its `EXPLAIN` node (expected at design time, real at build time).
9. **Migration plan**: file names, Up/Down SQL, expand/backfill/contract steps by release, lock notes, rollback behavior.
10. **Checks**: the checklist below, each tick with evidence.
11. **Docs and seed changes**.
12. **`force-allow-breaking` exceptions**: none, or each one justified.

Checklist:
- [ ] Nothing breaks the running system (see the forbidden list)
- [ ] Data separation stated per table
- [ ] FK `ON DELETE` chosen on purpose; UNIQUE for each natural key; CHECK for each closed set or range
- [ ] Every access path maps to a PK, UNIQUE or named index; no redundant index
- [ ] No N+1, no `SELECT *`, every list bounded
- [ ] Down migration works (or irreversibility stated)
- [ ] Seed data and schema docs updated
- [ ] Dry run done; previous build smoke-tested; restore point noted

Run `db-design-reviewer`, then gate: the user approves. A db-design.md with no DDL, no ER diagram or no index mapping is not ready for review.
