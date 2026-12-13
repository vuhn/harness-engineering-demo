# Task T1: database schema, seed data and migration commands

Feature: provision-db-schema | Plan row: T1 (no plan, one task) | Deployable: `api` | Endpoint: `Makefile` targets running goose | Est: 6h
Status: reviewed
Parent docs read: request `prds/provision-db-schema.md`, `docs/ARCHITECTURE.md` sections 6 and 12, `db-design.md` (approved 2026-12-13)

Changed during the build on the user's instruction: the approved `cmd/db` program and its Go code are gone; the goose tool runs the SQL files.

## 1. Task

Turn the approved DB design into goose migrations and demo seed data, with `make` commands in the service to run them against a local Postgres on port 5433. No running service reads the database yet.

Done when:
- `make -C src/services/go/api migrate-up migrate-status seed` works.
- Up, down, up works with the real files, and seeding twice changes nothing.
- `docs/api/db-schema.md` holds Mermaid diagrams of the 16 tables.
- The project check passes and the migration lint covers the new folder.

## 2. Business logic

No program of our own. The service `Makefile` runs `goose` v3.30.2 with `go run`:

- S1: `migrate-up`, `migrate-down` (one step) and `migrate-status` start Postgres, then run goose on `migrations/`.
- S2: `migrate-create name=<name>` writes the next numbered file (`goose -s create`).
- S3: `seed` runs goose on `seeds/` with `-no-versioning`; fixed IDs and `ON CONFLICT DO NOTHING` make a second run a no-op.
- S4: the database URL is `DB_URL`, the local one unless given on the command line.

```mermaid
flowchart TD
  A[make target] --> B[start Postgres on 5433]
  B --> C[goose at a pinned version]
  C --> D[migrations or seeds]
```

### TLA+ model
`n/a`: one-shot operator commands.

## 3. Access

No request path is added. The targets are operator commands: whoever holds the database URL may run them. The seed creates accounts, one of them a platform admin, with a demo password that is in the repo. Nothing stops `DB_URL`, or goose run by hand, from pointing at another database.

## 4. Impact

| Feature / file | Change | Must stay the same | Proof |
| --- | --- | --- | --- |
| `src/services/go/api` | new `migrations/` (SQL and tests) and `seeds/`, both outside the layers; `Makefile` targets; `go.mod` gains goose and pgx for the tests | `cmd/api` behavior | existing tests, e2e included |
| `infra/compose.yaml` | adds `postgres` (`pgvector/pgvector:0.8.1-pg17`, `127.0.0.1:5433`, named volume, healthcheck) | Floci | `make up`, `make tf-check` |
| root `Makefile` | `db-up`; `up` now names `floci` only | `make up` and `tf-*` start only the emulator | read, `tf-check` |
| `scripts/check.sh` | sets `MIGRATIONS_DIR` to the new folder | every other check | the lint reports the real files; the existing hook already matches `migrations/` |
| `docs/harness/layer-structure.md` (changed first) | `migrations/` and `seeds/` beside the layers; `migrations/` is an exception to rule 8 (singular names) | the layer rules | review |
| `docs/permissions-list.md`, `docs/features-list.md`, `docs/ARCHITECTURE.md` | scope cuts decided during the DB design; no runtime code reads them yet | | `authz-reviewer` |
| Docs | `docs/api/db-schema.md`, service `ARCHITECTURE.md`, `CLAUDE.md` (commands, database), `docs/harness/decisions.md` | | review |

## 5. Risk

- Merge safety: additive; nothing at runtime reads the database. Rollback: revert the commit.
- Data: `down` drops tables and their data, and nothing limits them to the local database.
- Once the migrations are committed they are never edited; a change is a new file.
- Port 5432 is in use by another Postgres and is not touched.
- Out of scope: repositories and queries, the OpenFGA model and tuples, login, seed chunks (they need the embedding model), uploaded files in S3 (seeded `path` values point to nothing).

## 6. Tests

- Integration (`make db-test`, skipped without a database): up, down to zero, up; seed twice with equal row counts; constraints reject rows that cross tenants, a second parent, a second root and a file without a path; `EXPLAIN` of the design's queries.
- E2E: `make migrate-up migrate-status seed` against the real container.
- Commands: `scripts/check.sh`, `make -C src/services/go/api db-test`.

## Questions answered (only what the parent docs did not)

- `migrate-down` reverts one step.
- `cmd/api` does not migrate on start.

## Blockers / Next step

task-reviewer round 2: Revise, no code or test change required. authz-reviewer round 2: Revise, no Block; the user decided its open points (create is owner only, platform admins assign no custom role, 1 hour token lifetime). Those last rule changes were not reviewed: both reviewers used their two rounds.
