# DB design: platform-admin

## 1. Summary
**No table or column changes.** The platform admin features read and write the existing identity and tenancy tables. Two indexes are added: the tenant list by name, and user search by part of a name. One migration file holds both: **00009**.

## 2. Current schema touched
| Table | Migration | Use |
| --- | --- | --- |
| `users`, `platform_admins` | `00002_identity.sql` | sign-in, PA4, PA5, PA7 |
| `tenants`, `tenant_features`, `tenant_memberships` | `00003_tenancy.sql` | PA1-PA3, PA6, PA9 |
| `tenant_roles` | `00003_tenancy.sql` | not read; PA6 only clears `tenant_memberships.tenant_role_id` |
| `document_items`, `document_item_paths` | `00004_documents.sql` | PA1 inserts the tenant's hidden root |

## 3. Access paths
"Small" means bounded by a handful of rows. Sizes assumed: 100,000 users, 5,000 tenants, up to 1,000 members in a tenant.

| # | Query (what, by whom) | Filter / sort | Rows | Frequency | R/W |
| --- | --- | --- | --- | --- | --- |
| Q1 | Sign-in: user by username | `lower(username) =` | 1 | medium | read |
| Q2 | Authorizer: caller's status | `users.id =` | 1 | every request | read |
| Q3 | Tenant list | live, optional `status`; `(lower(name), id)` keyset | 51 | medium | read |
| Q4 | Member and admin counts for one page of tenants | `tenant_id = ANY(page)`, grouped | page x members | medium | read |
| Q5 | One tenant, its assistant switch | `tenants.id`; `tenant_features (tenant_id, feature)` | 1 | medium | read |
| Q6 | Members of a tenant | `tenant_id =`; `lower(username)` keyset | 51 | medium | read |
| Q7 | User list, all users | `lower(username)` keyset | 51 | medium | read |
| Q8 | User search (`query`), with or without the admin filter | `username ILIKE` or `display_name ILIKE`; `lower(username)` keyset | 51 | medium | read |
| Q9 | `platform_admin=true` (admin screen) or `false` | admin membership; `lower(username)` keyset | 51 | low | read |
| Q10 | One user, admin flag, memberships with tenant names | PK; `tenant_memberships.user_id =` | small | medium | read |
| Q11 | Active `tenant_admin`s of a tenant (last-admin rule) | `tenant_id =`, role, user status | small | low | read |
| Q12 | Count of **active** platform admins (last-admin rule) | join from `platform_admins`, user status | few | low | read |
| Q13 | `fga-load`: every admin, tenant, switch and membership | PK keyset, 1,000 per batch | all | by hand | read |
| Q14 | Create tenant: tenant, root item, its closure row, first membership | inserts | 4 | low | write |
| Q15 | Create or change a user, tenant, membership, admin, switch | by PK; username uniqueness | 1 | low | write |

## 4. ER diagram
Unchanged tables; only the two indexes are new.

```mermaid
erDiagram
    %% NEW: indexes users_search_trgm_idx, tenants_name_idx. No new table or column.
    users ||--o| platform_admins : "may be"
    users ||--o{ tenant_memberships : joins
    tenants ||--o{ tenant_memberships : has
    tenants ||--o{ tenant_features : switches
    users |o--o{ tenant_features : "last changed"
    tenants ||--o{ document_items : owns

    users {
        uuid id PK
        text username UK "NEW index: trigram search"
        text display_name "NEW index: trigram search"
        text password_hash
        text status
    }
    platform_admins {
        uuid user_id PK, FK
    }
    tenants {
        uuid id PK
        text name "NEW index: list order"
        text status
        timestamptz deleted_at
    }
    tenant_memberships {
        uuid tenant_id PK, FK
        uuid user_id PK, FK
        text role
        uuid tenant_role_id FK
    }
    tenant_features {
        uuid tenant_id PK, FK
        text feature PK
        boolean enabled
        uuid updated_by FK
    }
    document_items {
        uuid id PK
        uuid tenant_id PK, FK
        text kind
    }
```

## 5. Table schemas
No new table and no `ALTER`. The index DDL is in section 7.

**Backward compatible because:** only indexes are added. No current build reads any table.

## 6. Design decisions
- **Input limits follow the constraints:** `username` 3-64, `display_name` 1-200, tenant `name` 1-200. The API validates the same limits, so a bad value is a `400`, not a database error.
- **Delete** (PA3) sets `status = 'deleted'` and `deleted_at`, which an existing `CHECK` ties together. No row is removed.
- **The hidden root** (PA1) is a `document_items` row with `kind = 'root'`, `name = 'root'` and `created_by` = the first `tenant_admin`, as in the seed data, plus its depth-0 closure row.
- **Assistant switch** (PA9): upsert of `tenant_features` with `feature = 'assistant'` and `updated_by` = the caller. No row means off.
- **IDs** are UUIDv7 made by `api`. `updated_at` is set by the `UPDATE` statements.
- **Locks.** A transaction that writes tuples or counts admins takes them in this order:

  | Operation | `access` advisory lock | Then |
  | --- | --- | --- |
  | create, suspend, reactivate, delete tenant; assistant switch; add, change, remove member | shared | the tenant row: `SELECT ... FROM tenants WHERE id = $1 FOR NO KEY UPDATE` (create inserts it instead) |
  | grant, revoke platform admin; deactivate, reactivate user | shared | `pg_advisory_xact_lock(<platform_admins>)` |
  | `fga-load` | exclusive | nothing else |
  | rename tenant; create, edit user | none | row locks of the statement only |

  Deactivate writes no tuple but must take the `platform_admins` lock, so that it cannot race a revoke. Reactivate takes it too (changed in T9, 2026-12-17): all four check their caller again under it. `NO KEY UPDATE`, not `UPDATE`, lets inserts that only reference the tenant (documents, later) go on while `api` waits for OpenFGA. The two advisory keys are named constants in `infrastructure/postgres/`.
- **Not added:** a `last_login_at` or failed-attempt column (the limit is in memory), a unique tenant name, an index on `status` (three values; filtered while walking the name index), a member-count column (counted per page).

## 7. Indexes

| Index | Table (columns) | Serves | Unique? | Cost note |
| --- | --- | --- | --- | --- |
| `tenants_name_idx` **new** | `tenants (lower(name), id) WHERE deleted_at IS NULL` | Q3 | no | written only on tenant create, rename, delete |
| `users_search_trgm_idx` **new** | `users` GIN `(username, display_name)` `gin_trgm_ops` | Q8 | no | written on user create and name change; rare |
| `users_username_key` | `users (lower(username))` | Q1, Q7, Q8 order, Q9 `false`, Q15 uniqueness | yes | existing |
| `users_pkey`, `tenants_pkey`, `platform_admins_pkey` | PK | Q2, Q5, Q6 join, Q9, Q10, Q12, Q13, Q15 | yes | existing |
| `tenant_memberships_pkey` | `(tenant_id, user_id)` | Q4, Q6, Q11, Q13, Q15 | yes | existing |
| `tenant_memberships_user_idx` | `(user_id)` | Q10 | no | existing |
| `tenant_features_pkey` | `(tenant_id, feature)` | Q5, Q13, Q15 | yes | existing |

`platform_admins` needs no other index: it holds a few rows. Q14 is inserts only.

```sql
CREATE INDEX CONCURRENTLY tenants_name_idx ON tenants (lower(name), id) WHERE deleted_at IS NULL;
CREATE INDEX CONCURRENTLY users_search_trgm_idx ON users USING gin (username gin_trgm_ops, display_name gin_trgm_ops);
```

## 8. Query plans
Measured 2026-12-14 on a throwaway `pgvector/pgvector:0.8.1-pg17` with migrations 1-8, both indexes, the seeds, 100,000 users, 5,000 tenants and 1,000 members per loaded tenant. `$q` has `%`, `_` and `\` escaped.

```sql
-- Q3
SELECT id, name, status, created_at FROM tenants
WHERE deleted_at IS NULL AND (lower(name), id) > ($1, $2)   -- plus status = $3 when filtering
ORDER BY lower(name), id LIMIT $4;
--> Index Scan using tenants_name_idx, 53 buffers, 0.09 ms

-- Q4: one query for the whole page, no query per tenant
SELECT tenant_id, count(*), count(*) FILTER (WHERE role = 'tenant_admin')
FROM tenant_memberships WHERE tenant_id = ANY ($1) GROUP BY tenant_id;
-- the counts include deactivated users (they are still members); only the Q11 rule counts active ones
--> Bitmap Index Scan on tenant_memberships_pkey, 0.29 ms

-- Q6: OFFSET 0 keeps the planner on the tenant's members
SELECT u.id, u.username, u.display_name, u.status, m.role
FROM tenant_memberships m
CROSS JOIN LATERAL (SELECT id, username, display_name, status FROM users WHERE id = m.user_id OFFSET 0) u
WHERE m.tenant_id = $1 AND lower(u.username) > $2
ORDER BY lower(u.username) LIMIT $3;
--> tenant_memberships_pkey, users_pkey per member, top-N sort; 3.3 ms for 1,000 members
--  (the plain join walked users_username_key: 31 ms)

-- Q7
SELECT u.id, u.username, u.display_name, u.status, u.created_at, pa.user_id IS NOT NULL AS platform_admin
FROM users u LEFT JOIN platform_admins pa ON pa.user_id = u.id
WHERE lower(u.username) > $1 ORDER BY lower(u.username) LIMIT $2;
--> Index Scan using users_username_key, 0.05 ms

-- Q8: query given. With platform_admin=true or false, the Q9 condition is added.
SELECT u.id, u.username, u.display_name, u.status, u.created_at, pa.user_id IS NOT NULL AS platform_admin
FROM users u LEFT JOIN platform_admins pa ON pa.user_id = u.id
WHERE (u.username ILIKE $q OR u.display_name ILIKE $q) AND lower(u.username) > $1
ORDER BY lower(u.username) LIMIT $2;
--> rare term: BitmapOr on users_search_trgm_idx, 0.13 ms
--> common term: walks users_username_key and filters, 0.06 ms
--> 1 or 2 characters: trigrams cannot help; full scan, 49 ms (accepted: an admin screen)
--  Run it as an unnamed statement (pgx QueryExecModeExec), so it is planned with the real term:
--  a cached generic plan would not use the trigram index for a rare term.

-- Q9, platform_admin=true: driven from the few admins
SELECT u.id, u.username, u.display_name, u.status, u.created_at, true AS platform_admin
FROM platform_admins pa JOIN users u ON u.id = pa.user_id
WHERE lower(u.username) > $1          -- AND the Q8 condition when query is given
ORDER BY lower(u.username) LIMIT $2;
--> platform_admins scan, users_pkey, top-N sort; 0.21 ms with 112 admins and a search term

-- Q9, platform_admin=false
SELECT u.id, u.username, u.display_name, u.status, u.created_at, false AS platform_admin
FROM users u
WHERE NOT EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = u.id)
  AND lower(u.username) > $1          -- AND the Q8 condition when query is given
ORDER BY lower(u.username) LIMIT $2;
--> walks users_username_key, anti-join on platform_admins_pkey, 0.05 ms

-- Q12: active admins only
SELECT count(*) FROM platform_admins pa JOIN users u ON u.id = pa.user_id WHERE u.status = 'active';
--> platform_admins scan, users_pkey, 0.10 ms with 112 admins

-- Q10
SELECT t.id, t.name, t.status, m.role
FROM tenant_memberships m JOIN tenants t ON t.id = m.tenant_id
WHERE m.user_id = $1 AND t.deleted_at IS NULL ORDER BY lower(t.name), t.id;
--> tenant_memberships_user_idx, tenants_pkey

-- Q11
SELECT count(*) FROM tenant_memberships m JOIN users u ON u.id = m.user_id
WHERE m.tenant_id = $1 AND m.role = 'tenant_admin' AND u.status = 'active';
--> tenant_memberships_pkey, users_pkey, 8 buffers
```

Lists ask for one row more than the page size to know whether there is a next page. Page size is at most 100.

## 9. Migration plan
Expand only; no backfill, no contract step.

One file for the feature (the user's choice, 2026-12-14): `00009_platform_admin_indexes.sql`

```sql
-- +goose NO TRANSACTION
-- +goose Up
-- The platform admin's tenant list, by name.
CREATE INDEX CONCURRENTLY tenants_name_idx ON tenants (lower(name), id) WHERE deleted_at IS NULL;
-- The platform admin's user search, by part of the username or display name.
CREATE INDEX CONCURRENTLY users_search_trgm_idx ON users USING gin (username gin_trgm_ops, display_name gin_trgm_ops);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS users_search_trgm_idx;
DROP INDEX CONCURRENTLY IF EXISTS tenants_name_idx;
```

**Locks:** `CONCURRENTLY` does not block reads or writes. **A failed build:** the file runs outside a transaction, so the migration stays pending and may leave the first index built and the second missing or invalid. Drop whichever of the two exists (`DROP INDEX CONCURRENTLY <name>`), then run `up` again. `IF NOT EXISTS` is left out on purpose: it would skip an invalid index and mark the migration applied. **Rollback:** an older build ignores the indexes; `Down` removes both.

## 10. Checks
- [x] Nothing breaks the running system: two indexes in one file; `check-migrations.py` says `migrations: ok`
- [x] Data separation: `tenant_memberships`, `tenant_features` and `document_items` are read and written by `tenant_id`. Reading across tenants (Q3, Q4, Q10, Q13) happens only in platform operations, behind a `platform.*` check, or in the operator load. `users` and `tenants` belong to the platform.
- [x] `ON DELETE`, UNIQUE, CHECK: unchanged
- [x] Every access path maps to a PK, UNIQUE or named index; neither new index duplicates one
- [x] No N+1 (Q4, Q7-Q10), no `SELECT *`, every list paged or a handful of rows (Q10)
- [x] Down migration works, on the seeded throwaway database:

  ```text
  $ goose up     OK 00009_platform_admin_indexes.sql, version 9
  $ goose down   OK 00009_platform_admin_indexes.sql
  $ goose up     OK 00009_platform_admin_indexes.sql, version 9 (both indexes valid)
  ```
- [x] Seed data needs no change; schema docs are updated in the build task
- [ ] Previous build smoke test: not applicable, the current `api` reads no table. No restore point: local database only

## 11. Docs and seed changes
- `docs/api/db-schema.md`: the two indexes.
- `migrations/integration_test.go` (`TestIntegrationQueriesUseIndexes`): cases for Q3, Q6 and Q8, each with the real shape (`ORDER BY` and keyset).
- Seeds: none. `make fga-load` loads them into OpenFGA (after `make fga-setup`).

## 12. `force-allow-breaking` exceptions
None.
