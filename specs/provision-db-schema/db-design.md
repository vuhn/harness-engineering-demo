# DB design: provision-db-schema

## 1. Summary

The first Postgres schema of Knowledge Hub: users, tenants and custom roles, the document tree, uploads, search chunks, the assistant's chats, the outbox, plus demo seed data and `api` commands to migrate and seed. No code reads these tables yet. Next migration number: **00001**.

**Request** (`prds/provision-db-schema.md`, not committed): schema, seed data, `api` commands for migrating and seeding, goose in a clear and extendable layout, Postgres on a port other than 5432, and `docs/api/db-schema.md` with Mermaid diagrams.

**Decisions taken with the user after the first draft:** no teams; document tables are named `document_*`; no refresh tokens (login is a stateless JWT); tenants define custom roles (tenant-wide view or edit of content only), one role per member; no sharing, to keep the demo simple; documents are uploaded files only, without version history or editing in the app; no platform activity log; logs are written by the code to a cloud log platform (such as Datadog), so there are no log tables; the schema should absorb wide requirements. The OpenFGA model and the permission keys of custom roles are **out of scope** here.

## 2. Current schema touched

None. There is no database, migration or query in the repo today.

## 3. Access paths

No query exists yet. These are the paths the features imply. Row counts below are per request; table sizes are in section 6 "Volume and growth".

| # | Query (what, by whom) | Filter / sort | Rows | Frequency | R/W |
| --- | --- | --- | --- | --- | --- |
| Q1 | Login: user by username | `lower(username) =` | 1 | medium | read |
| Q2 | Per request: user status, tenant status, membership | PKs | 1 each | every request | read |
| Q3 | A user's tenants | `user_id =` | < 10 | medium | read |
| Q4 | Members of a tenant; last `tenant_admin` check; platform admins | `tenant_id =` | < 1000 | low | read |
| Q5 | A tenant's roles, a role's holders | `tenant_id =`, `tenant_role_id =` | < 100 | medium | read |
| Q6 | List a folder, folders first, keyset paging | `tenant_id, ancestor_id`, `depth = 1`, live / `(kind <> 'folder'), name, id` | page of 50 | hot | read |
| Q7 | Subtree of a folder (move, delete, narrowing) | `tenant_id, ancestor_id` | < 5000 | medium | read |
| Q8 | Ancestors of an item (inheritance, move cycle check) | `tenant_id, descendant_id` / `depth` | <= 33 | hot | read |
| Q9 | Narrowing: items a user created (all of the tenant for a role with tenant-wide view) | `tenant_id, created_by`, live | < 1000 | hot | read |
| Q10 | One item, role, tag, comment, conversation or upload by id | `tenant_id, id` | 1 | hot | both |
| Q11 | Orphan cleanup: does an item own this S3 object? | `path =` | 0 or 1 | low | read |
| Q12 | Comments of a document | `tenant_id, document_item_id` / `created_at, id` | page | medium | read |
| Q13 | Items with a tag | `tenant_id, document_tag_id` | page | low | read |
| Q14 | Title search | `name ILIKE` in one tenant | page | medium | read |
| Q16 | Similarity search | `ORDER BY embedding <=>`, `tenant_id` | top 50 | medium | read |
| Q17 | Chunks of one item (replace, purge) | `tenant_id, document_item_id` | < 500 | medium | write |
| Q18 | A user's conversations in a tenant | `tenant_id, user_id` / `updated_at DESC, id` | page | medium | read |
| Q19 | Messages of a conversation | `tenant_id, conversation_id` / `created_at, id` | < 200 | medium | read |
| Q22 | Outbox relay: claim due events, delete when sent | `available_at <= now()` | 10 | hot | both |
| Q24 | Upload complete; cleanup of expired uploads | PK; `expires_at` | 1; batch | low | both |
| Q25 | List tenants; list and search platform users | name | tens to hundreds | low | read |

## 4. ER diagram

Every table is new (`%% NEW`). Columns are in section 5.

```mermaid
erDiagram
    %% NEW: identity, tenancy, roles
    users ||--o| platform_admins : "may be"
    users ||--o{ tenant_memberships : joins
    tenants ||--o{ tenant_memberships : has
    tenants ||--o{ tenant_features : switches
    tenants ||--o{ tenant_roles : defines
    tenant_roles |o--o{ tenant_memberships : "held by"

    users { uuid id PK
            text username UK
            text status }
    platform_admins { uuid user_id PK, FK }
    tenants { uuid id PK
              text status }
    tenant_features { uuid tenant_id PK, FK
                      text feature PK
                      boolean enabled }
    tenant_roles { uuid id PK
                   uuid tenant_id FK
                   text name UK }
    tenant_memberships { uuid tenant_id PK, FK
                         uuid user_id PK, FK
                         text role
                         uuid tenant_role_id FK }
```

```mermaid
erDiagram
    %% NEW: documents
    tenants ||--o{ document_items : owns
    document_items ||--o{ document_item_paths : "ancestor or descendant"
    document_items ||--o{ document_item_comments : has
    document_items ||--o{ document_item_tags : tagged
    document_tags ||--o{ document_item_tags : used
    users ||--o{ temporary_uploads : uploads
    document_items ||--o{ document_item_chunks : "indexed as"

    document_items { uuid id PK
                     uuid tenant_id FK
                     text kind
                     text path UK }
    document_item_paths { uuid ancestor_id PK, FK
                          uuid descendant_id PK, FK
                          int depth }
    document_item_chunks { uuid document_item_id PK, FK
                           int ordinal PK
                           vector embedding }
    document_tags { uuid id PK
                    uuid tenant_id FK
                    text name UK }
    document_item_tags { uuid document_item_id PK, FK
                         uuid document_tag_id PK, FK }
    document_item_comments { uuid id PK
                             uuid document_item_id FK
                             uuid author_id FK }
    temporary_uploads { uuid id PK
                        uuid user_id FK
                        text path
                        timestamptz expires_at }
```

```mermaid
erDiagram
    %% NEW: assistant and operations
    tenants ||--o{ assistant_conversations : has
    users ||--o{ assistant_conversations : owns
    assistant_conversations ||--o{ assistant_messages : has
    tenants ||--o{ outbox_events : emits

    assistant_conversations { uuid id PK
                              uuid tenant_id FK
                              uuid user_id FK }
    assistant_messages { uuid id PK
                         uuid conversation_id FK
                         text role }
    outbox_events { uuid id PK
                    uuid tenant_id
                    timestamptz available_at }
```

## 5. Table schemas

Conventions:

- IDs are `uuid`, a UUIDv7 generated by `api` and never taken from a client: OpenFGA names an object by its id alone, so an id must be unique across tenants. Times are `timestamptz`; `api` sets `updated_at`.
- A tenant table has `tenant_id NOT NULL`, and a reference to another tenant row is a composite foreign key `(tenant_id, x_id)`, so the database rejects a link across tenants. Every query filters on `tenant_id`, so the primary key and indexes of a tenant table lead with it.
- An index exists for a query or a constraint, or for a delete that really happens. Items and tenants are only soft deleted, so their cascades get no index of their own; a purge feature must add those first.
- Tenants and users are only soft deleted or deactivated, so references to them are `NO ACTION`. Rows that exist only for a parent `CASCADE`.
- **State** and structure are closed sets with a `CHECK`. **Catalogs that grow with features** (permissions, feature names, event types) are plain `text` that `api` validates, so a new value needs no migration.

**Backward compatible because:** there is no earlier schema and no build reads a database.

### `00001_extensions.sql`

```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
-- lets one GIN index hold tenant_id together with the name trigrams
CREATE EXTENSION IF NOT EXISTS btree_gin;
```

### `00002_identity.sql`

```sql
CREATE TABLE users (
    id            uuid PRIMARY KEY,
    username      text NOT NULL CHECK (char_length(username) BETWEEN 3 AND 64),
    display_name  text NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 200),
    password_hash text NOT NULL,
    status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'deactivated')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username));

CREATE TABLE platform_admins (
    user_id    uuid PRIMARY KEY REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
```

### `00003_tenancy.sql`

```sql
CREATE TABLE tenants (
    id         uuid PRIMARY KEY,
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK ((status = 'deleted') = (deleted_at IS NOT NULL))
);

-- Big features switched per tenant by the platform admin. Today only 'assistant' (AI chat). No row means off.
CREATE TABLE tenant_features (
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    feature    text NOT NULL CHECK (char_length(feature) BETWEEN 1 AND 64),
    enabled    boolean NOT NULL DEFAULT false,
    updated_by uuid REFERENCES users (id),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, feature)
);

CREATE TABLE tenant_roles (
    id          uuid NOT NULL,
    tenant_id   uuid NOT NULL REFERENCES tenants (id),
    name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX tenant_roles_name_key ON tenant_roles (tenant_id, lower(name));

-- A member holds exactly one role: a built-in one, or 'custom' with tenant_role_id.
CREATE TABLE tenant_memberships (
    tenant_id      uuid NOT NULL REFERENCES tenants (id),
    user_id        uuid NOT NULL REFERENCES users (id),
    role           text NOT NULL CHECK (role IN ('tenant_admin', 'member', 'custom')),
    tenant_role_id uuid,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, user_id),
    -- NO ACTION: a role cannot be deleted while a member holds it
    FOREIGN KEY (tenant_id, tenant_role_id) REFERENCES tenant_roles (tenant_id, id),
    CHECK ((role = 'custom') = (tenant_role_id IS NOT NULL))
);
CREATE INDEX tenant_memberships_user_idx ON tenant_memberships (user_id);
CREATE INDEX tenant_memberships_role_idx ON tenant_memberships (tenant_id, tenant_role_id)
    WHERE tenant_role_id IS NOT NULL;
```

### `00004_documents.sql`

```sql
CREATE TABLE document_items (
    id                 uuid NOT NULL,
    tenant_id          uuid NOT NULL REFERENCES tenants (id),
    kind               text NOT NULL CHECK (kind IN ('root', 'folder', 'file')),
    name               text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 255),
    -- S3 key of the uploaded file, copied from the temporary upload
    path               text,
    content_type       text,
    size_bytes         bigint CHECK (size_bytes >= 0),
    metadata           jsonb NOT NULL DEFAULT '{}',
    index_status       text NOT NULL DEFAULT 'none'
                       CHECK (index_status IN ('none', 'pending', 'indexed', 'no_text', 'failed')),
    -- the owner
    created_by         uuid NOT NULL REFERENCES users (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    -- a file has its path, type and size; a folder has none of them
    CHECK (num_nonnulls(path, content_type, size_bytes) = CASE WHEN kind = 'file' THEN 3 ELSE 0 END),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX document_items_path_key ON document_items (path) WHERE path IS NOT NULL;
CREATE UNIQUE INDEX document_items_one_root_key ON document_items (tenant_id) WHERE kind = 'root';
CREATE INDEX document_items_owner_idx ON document_items (tenant_id, created_by) WHERE deleted_at IS NULL;
CREATE INDEX document_items_name_trgm_idx ON document_items USING gin (tenant_id, name gin_trgm_ops)
    WHERE deleted_at IS NULL;

-- Closure table: each item has one row for itself (depth 0) and one for each of its ancestors (depth 1 = parent).
-- Items on different branches have no row.
CREATE TABLE document_item_paths (
    tenant_id     uuid NOT NULL,
    ancestor_id   uuid NOT NULL,
    descendant_id uuid NOT NULL,
    depth         integer NOT NULL CHECK (depth BETWEEN 0 AND 32),
    PRIMARY KEY (tenant_id, ancestor_id, descendant_id),
    FOREIGN KEY (tenant_id, ancestor_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, descendant_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    CHECK ((depth = 0) = (ancestor_id = descendant_id))
);
CREATE INDEX document_item_paths_descendant_idx ON document_item_paths (tenant_id, descendant_id, depth);
-- the parent is the depth 1 row: an item has at most one
CREATE UNIQUE INDEX document_item_paths_parent_key ON document_item_paths (tenant_id, descendant_id) WHERE depth = 1;
CREATE INDEX document_item_paths_children_idx ON document_item_paths (tenant_id, ancestor_id) WHERE depth = 1;

CREATE TABLE document_tags (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX document_tags_name_key ON document_tags (tenant_id, lower(name));

CREATE TABLE document_item_tags (
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    document_tag_id  uuid NOT NULL,
    PRIMARY KEY (tenant_id, document_item_id, document_tag_id),
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, document_tag_id) REFERENCES document_tags (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX document_item_tags_tag_idx ON document_item_tags (tenant_id, document_tag_id);

CREATE TABLE document_item_comments (
    id               uuid NOT NULL,
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    author_id        uuid NOT NULL REFERENCES users (id),
    body             text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 10000),
    created_at       timestamptz NOT NULL DEFAULT now(),
    deleted_at       timestamptz,
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX document_item_comments_item_idx ON document_item_comments (tenant_id, document_item_id, created_at, id);
```

### `00005_uploads.sql`

```sql
-- A file waiting in the temporary S3 prefix. Completing the upload copies it, sets document_items.path
-- and deletes this row in the same transaction.
CREATE TABLE temporary_uploads (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    user_id    uuid NOT NULL REFERENCES users (id),
    path       text NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX temporary_uploads_expiry_idx ON temporary_uploads (expires_at);
```

### `00006_search.sql`

```sql
-- Derived data: rebuilt from the files by reindexing.
CREATE TABLE document_item_chunks (
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    ordinal          integer NOT NULL CHECK (ordinal >= 0),
    page             integer CHECK (page >= 1),
    content          text NOT NULL,
    content_hash     text NOT NULL,
    embedding        vector(1024) NOT NULL,
    embedding_model  text NOT NULL,
    PRIMARY KEY (tenant_id, document_item_id, ordinal),
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX document_item_chunks_embedding_idx ON document_item_chunks USING hnsw (embedding vector_cosine_ops);
```

### `00007_assistant.sql`

```sql
CREATE TABLE assistant_conversations (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    user_id    uuid NOT NULL REFERENCES users (id),
    title      text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX assistant_conversations_user_idx ON assistant_conversations (tenant_id, user_id, updated_at DESC, id);

CREATE TABLE assistant_messages (
    id                      uuid NOT NULL,
    tenant_id               uuid NOT NULL,
    conversation_id         uuid NOT NULL,
    role                    text NOT NULL CHECK (role IN ('user', 'assistant')),
    content                 text NOT NULL,
    cited_document_item_ids uuid[] NOT NULL DEFAULT '{}',
    -- web and outside-tool sources with their URLs, kept apart from internal citations
    external_sources        jsonb NOT NULL DEFAULT '[]',
    created_at              timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, conversation_id, created_at, id),
    FOREIGN KEY (tenant_id, conversation_id)
        REFERENCES assistant_conversations (tenant_id, id) ON DELETE CASCADE
);

```

### `00008_outbox.sql`

```sql
-- Work queue, events carry IDs only. The relay deletes a row once it is sent, so the table stays small.
CREATE TABLE outbox_events (
    id           uuid PRIMARY KEY,
    tenant_id    uuid NOT NULL,
    event_type   text NOT NULL CHECK (char_length(event_type) BETWEEN 1 AND 64),
    payload      jsonb NOT NULL,
    available_at timestamptz NOT NULL DEFAULT now(),
    attempts     integer NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now()
) WITH (autovacuum_vacuum_scale_factor = 0.01);
CREATE INDEX outbox_events_due_idx ON outbox_events (available_at, id);
```

### Column meanings that are not obvious

| Column | Meaning |
| --- | --- |
| `tenant_memberships.role`, `tenant_role_id` | Record of the role tuple. `custom` means the role in `tenant_role_id`. |
| `document_items.path` | S3 key of the file. A file is uploaded, never edited in the app. |
| `assistant_messages.created_at` | Equal for rows saved in one transaction; the order then comes from the UUIDv7 `id` |

### Rules the schema does not enforce

`api` enforces these; each needs more than one row, so no `CHECK` can express it:

- The last `tenant_admin` and the last platform admin cannot be removed or demoted (lock the rows in the same transaction).
- Every item except the root has exactly one parent, its depth 1 row: the database stops a second one, `api` makes sure there is one. Only folders sit directly under the root; a move never goes into the item's own subtree; depth <= 32; create and move take a per-tenant advisory lock.
- The upload size limit (20 MB today) is a product setting.

## 6. Design decisions

**How the schema absorbs new requirements**

| Change that may come | What it needs |
| --- | --- |
| A new permission a custom role can grant | An OpenFGA model change, no migration |
| A new big feature to switch or event type | A row value, no migration |
| More than one custom role per member | A join table filled from `tenant_role_id`, then the column is dropped in a later release |
| Sharing, later | A new `document_item_grants` table, purely additive |
| New data about a tenant, user or document | A nullable or defaulted column (document items also have `metadata`) |
| A new item kind | The `CHECK` is widened: add the new one `NOT VALID`, validate, drop the old one before any writer uses the value (`-- force-allow-breaking:`) |

No speculative columns or generic key-value tables are added: adding a column later is cheap, changing keys and relations is not.

**Volume and growth**

| Tables | Growth | Design |
| --- | --- | --- |
| `document_item_chunks`, `assistant_messages` | grow with content and use | one table each; every read is by key, apart from the vector search |
| `outbox_events` | high churn, short lived | a work queue: rows are deleted when sent, so the table stays small |
| everything else | grows with tenants, users and documents | one table, tenant-leading indexes |

- **No log or history tables.** `api` writes structured log events (who, what, target, tenant, request ID) and they are shipped to the log platform, which owns volume and retention.
- **No tuple queue:** `api` writes to OpenFGA inside the database transaction, before the commit, so a rejected write rolls the change back. A commit that fails, or a call that times out, can leave tuples Postgres does not record (`ARCHITECTURE.md` 5).
- **Not load tested.** Nothing is partitioned: no query needs it. If the vector index grows too large to build or search, partition `document_item_chunks` by tenant then; it can be rebuilt from the files.

**Other choices**

- **One `document_items` table with a closure table** (`document_item_paths`) for folders and documents. The parent is stored only in the closure table, so it cannot disagree with a `parent_id` column. Cost: listing a folder reads all its children and sorts them for each page, which slows down with many thousands in one folder (`ARCHITECTURE.md` 6.1).
- **A custom role is a `role = 'custom'` membership**, which keeps "one role per member" and lets the database check it. Built-in roles are not rows in `tenant_roles`.
- **No version history:** a document is one row; saving overwrites it. Uploaded files go to `temporary_uploads` first, and their attributes live on `document_items`.
- **Search is by similarity only** (`embedding`), plus file name search; there is no full-text column.
- **Files only:** documents are not written or edited in the app, so there is no content column.
- **A role's permissions are stored only in OpenFGA**, as tuples from `tenant_role:<id>#assignee`. `tenant_roles` keeps the name and description. `api` reads the tuples to show or delete a role; the Read call for this is not yet tested. The permissions cannot be rebuilt from Postgres, so the OpenFGA store needs its own backup.
- **No sharing:** the owner is `document_items.created_by`; a custom role adds tenant-wide view or edit.
- **No refresh tokens:** login issues a stateless JWT. It cannot be revoked before it expires, but `api` reads user and tenant status on every request, so deactivation and suspension still apply at once.
- **`tenant_features`** holds only big features the platform admin switches, today `assistant`. There are no tenant settings: the assistant's outside tools have no switch.
- **No duplicate-name rule** for tenants or items. Usernames, role names and tag names are unique ignoring case (per tenant for the last two).
- **Layout** (all under `src/services/go/api`):

| Path | Holds |
| --- | --- |
| `migrations/NNNNN_<name>.sql` | goose migrations, one concern per file |
| `migrations/integration_test.go` | tests of the SQL against a real Postgres |
| `seeds/NNNNN_<name>.sql` | demo data, idempotent (`ON CONFLICT DO NOTHING`), applied with goose `-no-versioning` |
| `Makefile` (service) | `migrate-up`, `migrate-down` (one step), `migrate-status`, `migrate-create`, `seed`, `db-test`, running the goose tool at a pinned version |

  Migration is not application code, so it sits beside the layers, as `api/migrations` does in `fga-demo`, and there is no migration program of our own. `migrations/` is plural, an exception to layer rule 8 in `layer-structure.md`.

- **Local Postgres:** `pgvector/pgvector:0.8.1-pg17` in `infra/compose.yaml`, on `127.0.0.1:5433`. The Makefile passes the URL (`DB_URL`). Driver: `pgx`.

## 7. Indexes

All indexes are built with their table, so none needs `CONCURRENTLY`. Every index, including those behind keys:

| Table | Index | Serves |
| --- | --- | --- |
| `users` | PK `(id)`; unique `(lower(username))` | Q2; Q1 |
| `platform_admins` | PK `(user_id)` | Q2, Q4 |
| `tenants` | PK `(id)` | Q2 |
| `tenant_features` | PK `(tenant_id, feature)` | Q2 |
| `tenant_roles` | PK `(tenant_id, id)`; unique `(tenant_id, lower(name))` | Q5, Q10; natural key |
| `tenant_memberships` | PK `(tenant_id, user_id)` | Q2, Q4 |
| | `(user_id)` | Q3 |
| | `(tenant_id, tenant_role_id)` where set | Q5, role delete |
| `document_items` | PK `(tenant_id, id)` | Q10 |
| | unique `(path)` where set | Q11; natural key |
| | unique `(tenant_id)` where root | one root per tenant |
| | `(tenant_id, created_by)` live | Q9 |
| | GIN `(tenant_id, name)` trigram, live | Q14 |
| `document_item_paths` | PK `(tenant_id, ancestor_id, descendant_id)` | Q7 |
| | `(tenant_id, ancestor_id)` where depth 1 | Q6 |
| | unique `(tenant_id, descendant_id)` where depth 1 | one parent per item |
| | `(tenant_id, descendant_id, depth)` | Q8 |
| `document_tags` | PK `(tenant_id, id)`; unique `(tenant_id, lower(name))` | Q10; natural key |
| `document_item_tags` | PK `(tenant_id, document_item_id, document_tag_id)` | tags of an item |
| | `(tenant_id, document_tag_id)` | Q13, tag delete |
| `document_item_comments` | PK `(tenant_id, id)` | Q10 |
| | `(tenant_id, document_item_id, created_at, id)` | Q12 |
| `temporary_uploads` | PK `(tenant_id, id)`; `(expires_at)` | Q24 |
| `document_item_chunks` | PK `(tenant_id, document_item_id, ordinal)` | Q17 |
| | HNSW cosine `(embedding)` | Q16 |
| `assistant_conversations` | PK `(tenant_id, id)`; `(tenant_id, user_id, updated_at DESC, id)` | Q10; Q18 |
| `assistant_messages` | PK `(tenant_id, conversation_id, created_at, id)` | Q19, conversation delete |
| `outbox_events` | PK `(id)`; `(available_at, id)` | delete when sent; Q22 |

No index for Q25: a scan of tens of tenants and a few hundred users is fine. No index on `created_by`, `author_id` and similar user references: users are never deleted and no query filters on them.

## 8. Query plans

Expected at design time. `make db-test` checks with `EXPLAIN` (seeded data plus bulk rows, `enable_seqscan = off`) that login, folder listing, subtree, ancestors, owned items, file name, similarity and outbox queries use their index.

| Path | SQL (shape) | Expected node |
| --- | --- | --- |
| Q6 | `SELECT i.id, i.kind, i.name, i.updated_at FROM document_item_paths p JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.descendant_id WHERE p.tenant_id = $1 AND p.ancestor_id = $2 AND p.depth = 1 AND i.deleted_at IS NULL AND ((i.kind <> 'folder'), i.name, i.id) > ($3,$4,$5) ORDER BY (i.kind <> 'folder'), i.name, i.id LIMIT $6` | `_children_idx`, then items by primary key, then Sort |
| Q7 / Q8 | `SELECT descendant_id, depth FROM document_item_paths WHERE tenant_id=$1 AND ancestor_id=$2` / `... AND descendant_id=$2 ORDER BY depth` | PK / `_descendant_idx` |
| Q9 | `SELECT id FROM document_items WHERE tenant_id=$1 AND created_by=$2 AND deleted_at IS NULL` | `_owner_idx` |
| Q14 | `SELECT id, name FROM document_items WHERE tenant_id=$1 AND name ILIKE $2 AND deleted_at IS NULL LIMIT 50` | bitmap scan `_name_trgm_idx` |
| Q16 | `SELECT document_item_id, ordinal FROM document_item_chunks WHERE tenant_id=$1 AND document_item_id=ANY($2) ORDER BY embedding <=> $3 LIMIT 50` | HNSW with `hnsw.iterative_scan = relaxed_order`, or the chunks primary key with an exact sort when the set is small |
| Q22 | `UPDATE outbox_events SET available_at = now() + interval '30 seconds', attempts = attempts + 1 WHERE id IN ( SELECT id FROM outbox_events WHERE available_at <= now() ORDER BY available_at, id LIMIT 10 FOR UPDATE SKIP LOCKED) RETURNING id, event_type, payload` | `outbox_events_due_idx` |

The other paths are equality on the columns of the index named in section 7. Every query on a tenant table also filters on `tenant_id`, except the two jobs that act for all tenants: the outbox relay (Q22) and the upload cleanup (Q24).

Q16 joins `document_items` and requires `deleted_at IS NULL`, so a deleted item drops out at once. `$2` is the set of items the user owns (Q9) and everything under the folders among them (Q7); for a user whose role grants tenant-wide view, that filter is left out and only `tenant_id` limits the search. OpenFGA still decides on the results.

## 9. Migration plan

1. **Expand:** `00001` to `00008`, Up as in section 5.
2. **Backfill:** none. 3. **Contract:** none.

Down, per file (extensions stay, other schemas may use them):

```sql
-- 00001_extensions.sql
-- nothing to drop: extensions stay
-- 00002_identity.sql
DROP TABLE platform_admins;
DROP TABLE users;
-- 00003_tenancy.sql
DROP TABLE tenant_memberships;
DROP TABLE tenant_roles;
DROP TABLE tenant_features;
DROP TABLE tenants;
-- 00004_documents.sql
DROP TABLE document_item_comments;
DROP TABLE document_item_tags;
DROP TABLE document_tags;
DROP TABLE document_item_paths;
DROP TABLE document_items;
-- 00005_uploads.sql
DROP TABLE temporary_uploads;
-- 00006_search.sql
DROP TABLE document_item_chunks;
-- 00007_assistant.sql
DROP TABLE assistant_messages;
DROP TABLE assistant_conversations;
-- 00008_outbox.sql
DROP TABLE outbox_events;
```

All Downs are reversible and lose the data in the dropped tables, so the Makefile targets point at the local database; `DB_URL` or goose run by hand can reach any other. Locks and rollback: the tables are new, so nothing is locked, and rolling `api` back is safe.

**Seed** (`make seed`, meant for the local database only, because it creates accounts with a published demo password): 3 tenants with `assistant` on and their roots, 12 users (2 in two tenants), 1 platform admin in no tenant, a custom role in each of two tenants, nested folders with their path rows, about 30 documents, tags and comments. Fixed UUIDs, so a second run changes nothing. Passwords are argon2id hashes. No chunks (they need the embedding model) and no OpenFGA tuples (there is no OpenFGA yet).

## 10. Checks

- [x] Nothing breaks the running system: no existing schema or reader
- [x] Data separation stated per table: `users`, `platform_admins`, `tenants` belong to the platform; all others carry `tenant_id`
- [x] FK `ON DELETE`, UNIQUE and CHECK chosen on purpose
- [x] Every access path maps to a PK, UNIQUE or named index, or says why a scan is fine
- [x] No N+1, no `SELECT *`, every list bounded (no query code yet)
- [x] Down migration works: the real files ran up, down, up on pgvector 0.8.1 / Postgres 17 (`make db-test`)
- [x] Seed data and schema docs updated: `seeds/`, `docs/api/db-schema.md`
- [ ] Previous build smoke-tested: not applicable, it has no database; restore point: not applicable, new database

## 11. Docs and seed changes

- Done with this design: `docs/features-list.md`, `docs/permissions-list.md`, `docs/ARCHITECTURE.md` (no teams, sharing, log tables, version history or content editing; table names; JWT login).
- At build: `docs/api/db-schema.md` (new), `src/services/go/api/ARCHITECTURE.md`, `CLAUDE.md` (commands, database), root `Makefile` (`db-up`), service `Makefile` (migration targets), `scripts/check.sh` (`MIGRATIONS_DIR`), `docs/harness/layer-structure.md` (the `migrations/` and `seeds/` folders).
- Integration tests (constraints, migrate up and down, seed twice) need the running Postgres: `make -C src/services/go/api db-test`, skipped by `scripts/check.sh` when no database is set.

## 12. `force-allow-breaking` exceptions

None.
