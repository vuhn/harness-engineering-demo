# Task T2: Foundation: OpenFGA, database, access data

Feature: platform-admin | Plan row: T2 (steps T2.1-T2.5) | Deployables: infra, api | Endpoint: CLI `fga-setup`, `fga-load` (no RPC) | Est: 16 h
Status: implemented (2026-12-14); review: authz Accept; task review Revise in round 2 (deletes-first untested), test added afterwards and not re-reviewed
Parent docs read: requirements AC7, AC9; system-design "Model", "Writes across Postgres and OpenFGA", "Configuration"; db-design sections 3 (Q13), 6, 7, 9, 11; plan T2 and "DB design coverage"

## 1. Task
An operator can start OpenFGA, create the store and model, and load the access data Postgres implies. `api` gets its Postgres and OpenFGA adapters; the running server does not use them yet.

Done when:
- `make seed fga-setup fga-load` succeeds on a migrated database, twice.
- `make live-test` passes.
- The project check passes.
- `make migrate-down` then `make migrate-up` works.
- `api` still starts and answers `SayHello` with no database and no OpenFGA.

Baseline (2026-12-14, `main` at `9841f7a`): `scripts/check.sh` passed, with a temporary npm cache.

## 2. Business logic

### T2.1 OpenFGA in the local environment
- S1: `infra/compose.yaml` gains two one-shot services and `openfga` (`openfga/openfga:v1.23.1`). The first one-shot creates the `openfga` database in the existing Postgres if it is absent (so it works on an existing volume). The second runs `openfga migrate`.
- S2: `openfga` listens on `127.0.0.1:8081` only, requires a preshared key (a local value in the compose file), has the playground off and stores tuples in Postgres.
- S3: root `make fga-up` starts Postgres, the one-shots and OpenFGA. `make up` and `db-up` are unchanged.

### T2.2 Permission model and `fga-setup`
- S4: `src/services/go/api/openfga/model.fga` holds `user`, `platform` and `tenant` as in design "Model": the 19 `platform.*` keys on `platform`, and the 8 keys listed on `tenant` (`profile.view`, `member.list`, `member.invite`, `member.edit`, `member.remove`, `folder.create`, `tool.web_search.use`, `tool.rest.use`). Every `tenant.*` key needs `active`; the two tool keys also need `assistant_on`.
- S5: `cmd/fga-setup` finds the store by name (`knowledge-hub`) or creates it; with more than one of that name it fails. It writes the model and takes the new model ID.
- S6: it writes `src/services/go/api/.env.local` (git-ignored, mode 0600): `DATABASE_URL`, `FGA_API_URL`, `FGA_API_TOKEN`, `FGA_STORE_ID`, `FGA_MODEL_ID`, `AUTH_TOKEN_SECRET`. A token secret already in the file is kept; otherwise 32 random bytes. Running twice is safe (one store; a new, identical model version).
- S7: `make fga-setup` runs `fga-up` first. `make live-test` starts Postgres and OpenFGA and runs the module's tests with the live settings.

### T2.3 Indexes
- S8: `00009_platform_admin_indexes.sql` exactly as `db-design.md` section 9. `db-schema.md` lists both indexes; `api/ARCHITECTURE.md` says how to recover a failed build (drop what exists, run `up` again, never `down`).

### T2.4 Postgres adapter and unit of work
- S9: `domain/gateway.UnitOfWork` runs a function in one transaction (READ COMMITTED). It takes the named locks first, then passes the transaction's repositories as an argument.
- S10: locks, always in this order: the `access` advisory lock (shared or exclusive), then either the tenant row (`FOR NO KEY UPDATE`) or the `platform_admins` advisory lock. A missing tenant row is `ErrNotFound` and the function does not run. The two advisory keys are named constants in `infrastructure/postgres`.
- S11: the function's error rolls back and is returned. A failed begin, lock or commit is `ErrUnavailable`. Rollback runs even when the context is cancelled.

### T2.5 `fga-load`
- S12: `cmd/fga-load` needs `DATABASE_URL` and the four `FGA_*` values; it exits with an error naming the missing one, before connecting.
- S13: `usecase.AccessLoader` (`service`) runs one unit of work holding the exclusive `access` lock, and reads in keyset batches of 1,000: platform admins, tenants with their assistant switch, memberships.
- S14: records become tuples in `service/helper`:

  | Record | Tuple |
  | --- | --- |
  | `platform_admins` row (deactivated users too) | `user:<id>` `platform_admin` `platform:main` |
  | tenant with status `active` | `user:*` `active` `tenant:<id>` |
  | tenant `suspended` or `deleted` | no `active` tuple |
  | assistant switch on (any tenant status) | `user:*` `assistant_on` `tenant:<id>` |
  | membership `tenant_admin` | `tenant_admin` on the tenant |
  | membership `member` or `custom` | `member` on the tenant |

- S15: `domain/gateway.AccessWriter` sends them with `on_duplicate: ignore` (and `on_missing: ignore` for deletes), at most 100 per `Write`, 3 s timeout each. It reads nothing from OpenFGA; the loader deletes nothing.
- S16: the lock is released only after the last `Write`. A failure stops the load with `ErrUnavailable` and a non-zero exit; batches already written stay, and a second run completes it.
- S17: on success it prints counts only (no token, no password, no connection string).
- S18: `permissions-list.md` drops "The OpenFGA commands are not built yet."

```mermaid
flowchart TD
  A[make fga-load] --> B{settings present}
  B -- no --> X[exit with error]
  B -- yes --> C[begin, exclusive access lock]
  C --> D[read a batch of rows]
  D --> E[map to tuples]
  E --> F{Write ok}
  F -- no --> R[rollback, exit with error]
  F -- yes --> G{more rows}
  G -- yes --> D
  G -- no --> H[end transaction, print counts]
```

### TLA+ model
`T2.tla` + `T2.cfg`; model-checked: yes (TLC, 2026-12-14). It models the loader against a removal of access (revoke, built in T9 on the locks of this task).
Variables -> repo: `row` = `platform_admins` row, `tuple` = OpenFGA tuple, `shared` / `exclusive` = the `access` advisory lock, `seen` = what the loader read.

Naive model (`Locked = FALSE`): `NoExtraAccess` is violated. The writer deletes the tuple; the loader reads the still committed row; the writer commits; the loader writes the tuple back. A revoked admin keeps full access. The control: writers take `access` shared and the loader takes it exclusive, both in the unit of work, until after their last `Write`. With it, TLC reports no error (34 distinct states).

Atomicity map:
| Action | Code unit that makes it atomic | Step |
| --- | --- | --- |
| `WLock`, `LLock` | one `pg_advisory_xact_lock[_shared]` statement, held to the end of the transaction | S10 |
| `WWrite` | one external `Write` call (T9; here a test writer) | S15 |
| `WCommit` / `WCommitFails` | the transaction commit | S11 |
| `LRead` | several `SELECT`s, not atomic; safe because no writer holds the lock | S13 |
| `LWrite` | several `Write` calls, not atomic; only adds, so a partial load is repeatable | S15, S16 |

Guard map:
| Action | Guard and where it lives |
| --- | --- |
| `WLock` | no exclusive holder: Postgres, `infrastructure/postgres` |
| `LLock` | no shared holder: same |
| `LWrite` | only tuples for rows read under the lock: `service` and `service/helper` |

Invariant map:
| Invariant | Test (name) |
| --- | --- |
| `NoExtraAccess` | `TestIntegrationLoadDoesNotRestoreARevokedTuple` (real Postgres and OpenFGA, concurrent writer). Run once without the loader's lock to see it fail |
| `Exclusion` | `TestIntegrationExclusiveAccessLockWaitsForShared` |
| failure `LFails` | unit: `TestAccessLoader` (a failing read or write stops the load); live: rerun after a failed batch completes |
| failures `WWriteFails`, `WCommitFails` | `TestIntegrationUnitOfWork` (the function's error rolls back; a failed commit is `ErrUnavailable`) |
| two writers of one tenant serialize (not in the model) | `TestIntegrationTenantWritersSerialize` |

Outside the model, accepted: an OpenFGA `Write` that times out, or a loader that dies mid-call, can still apply later. Added at review: if the loader's database session drops while it is writing a batch, the lock is freed and the rest of that batch is still sent, so it could undo a revoke made meanwhile; look at this again when revoke is built (T9).

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `cmd/fga-setup` | none: operator command (permissions-list "Rules for every check") | holder of the OpenFGA key | S2, OpenFGA | wrong key: fails, writes no env file |
| `cmd/fga-load` (reads every tenant, user ID and membership) | none: operator command | holder of the database password and the OpenFGA key | S12, Postgres, OpenFGA | wrong key: fails; missing setting: exits before connecting |
| OpenFGA HTTP on `127.0.0.1:8081` | none: infrastructure | holder of the preshared key, from this machine | S2 | live test: a request without the key is `401` |
| `AccessLoader` usecase | none: not exposed by any handler or RPC (design "The one authorizer") | `cmd/fga-load` only | - | review: no handler or `cmd/api` refers to it |
| `UnitOfWork`, `AccessWriter` | none: no caller from a request yet | - | - | `cmd/api` wiring unchanged |

The model itself (who holds which key), tested live on a temporary store (`openfga/model_integration_test.go`):

| Case | Expected |
| --- | --- |
| platform admin | every `platform.*` allowed; every `tenant.*` denied |
| tenant admin, active tenant, assistant on | all 8 `tenant.*` allowed; every `platform.*` denied |
| member | `profile.view`, `member.list`, `folder.create`, tool keys allowed; `member.invite`, `edit`, `remove` denied |
| member of another tenant, outsider | every key of this tenant denied |
| suspended tenant (no `active`) | every `tenant.*` denied, `platform.*` still allowed (AC7) |
| assistant off | tool keys denied, the other six as before (AC9) |

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `GreetingService.SayHello`, health | none | none; `cmd/api` wiring untouched | starts with no database or OpenFGA | existing `TestSayHelloEndToEnd` |
| `gateway`, `admin`, `proto` | - | none | - | project check |
| Local environment | `infra/compose.yaml`, root `Makefile` | new services and `fga-up` | `up`, `db-up`, `down`, Terraform targets | run `make up`, `db-up` |
| `users`, `tenants` | migration `00009` | two indexes | query results | index, up/down and seed tests |
| All access tables | `fga-load` reads | read only | rows unchanged | seeded counts in the live test |
| Docs | `CLAUDE.md`, `docs/ARCHITECTURE.md` sections 5 and 12, `api/ARCHITECTURE.md`, `db-schema.md`, `permissions-list.md`, `decisions.md` | describe what exists | - | review |

## 5. Risk
- Merge safety: additive. New commands and indexes; the running server is unchanged.
- Rollback: `make migrate-down`, then `docker compose -f infra/compose.yaml rm -sf openfga`, then revert. The `openfga` database stays in the volume, unused.
- Authorization: the model is the authorization rule for every later task; a wrong `define` is wrong access, so every key has an allowed and a denied case. `fga-load` only adds, so a stray tuple stays (accepted in design).
- Data: no table change. A failed `CONCURRENTLY` build is recovered by hand (S8).
- Concurrency: see the model. `fga-load` holds the exclusive lock while it calls OpenFGA, so later writes wait for it; fine at demo size.
- Compatibility: an old build ignores the indexes and OpenFGA.
- Out of scope: any RPC or web page, the authorizer (T4.1), the access write guard (T6.1), removing stray tuples.

## 6. Tests
- Unit (in the project check): `TestAccessLoader` (gomock, paging, errors), `TestAccessTuples` (the S14 table), settings and env file handling of both commands, the model holds exactly the listed `platform` and `tenant` keys.
- Integration (`make live-test`): the model cases of section 3; unit of work locks and rollback; `AccessWriter` repeat, delete of a missing tuple and more than 100 tuples; index tests Q3, Q6, Q8 (many users, a rare term) with the real `ORDER BY` and keyset.
- E2E through the real entry point: the `run` function of `cmd/fga-setup` (twice) and `cmd/fga-load` (seeded throwaway database, temporary store, small batch size, twice), then OpenFGA checks for the seed users (`david` custom is a `member`). By hand: `make seed fga-setup fga-load`.
- Commands: `scripts/check.sh`, `make -C src/services/go/api live-test`, `migrate-down` / `migrate-up`.

New dependencies: `github.com/openfga/go-sdk`, `github.com/openfga/language/pkg/go` (only in `infrastructure/`, `cmd/` and tests).

## Questions answered (only what the parent docs did not)
Defaults chosen here, to confirm at approval:
- The env file is `src/services/go/api/.env.local`; the store is named `knowledge-hub`.
- Each `fga-setup` run writes a new model version instead of comparing with the last one.
- `assistant_on` and memberships are loaded for suspended and deleted tenants too; without `active` they grant nothing.

## Blockers / Next step
Implemented and committed on `feat/platform-admin-T2`; next: push and PR. For T9: see the dropped-session risk under the TLA+ model.
