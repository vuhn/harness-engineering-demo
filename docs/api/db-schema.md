# Database schema

PostgreSQL 17 with pgvector, `pg_trgm` and `btree_gin`. The source is the goose migrations in `src/services/go/api/migrations/`; change them by adding a file, then update this page. Why the schema looks like this: `specs/provision-db-schema/db-design.md`.

Every tenant table has `tenant_id`, and references between tenant rows include it, so a link cannot cross tenants. A column marked `UK` is unique among the rows that have a value (`users.username` ignoring case).

## Identity and tenants

A member holds one role: `tenant_admin`, `member`, or `custom` with `tenant_role_id`. A custom role's permissions are stored in OpenFGA, not here.

```mermaid
erDiagram
    users ||--o| platform_admins : "may be"
    users ||--o{ tenant_memberships : joins
    tenants ||--o{ tenant_memberships : has
    tenants ||--o{ tenant_features : switches
    users |o--o{ tenant_features : "last changed"
    tenants ||--o{ tenant_roles : defines
    tenant_roles |o--o{ tenant_memberships : "held by"

    users {
        uuid id PK
        text username UK
        text display_name
        text password_hash
        text status
        timestamptz created_at
        timestamptz updated_at
    }
    platform_admins {
        uuid user_id PK, FK
        timestamptz created_at
    }
    tenants {
        uuid id PK
        text name
        text status
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    tenant_features {
        uuid tenant_id PK, FK
        text feature PK
        boolean enabled
        uuid updated_by FK
        timestamptz updated_at
    }
    tenant_roles {
        uuid id PK
        uuid tenant_id PK, FK
        text name
        text description
        timestamptz created_at
        timestamptz updated_at
    }
    tenant_memberships {
        uuid tenant_id PK, FK
        uuid user_id PK, FK
        text role
        uuid tenant_role_id FK
        timestamptz created_at
        timestamptz updated_at
    }
```

| Index | On | Serves |
| --- | --- | --- |
| `tenants_name_idx` | `(lower(name), id)`, live tenants only | the platform admin's tenant list, by name |
| `users_search_trgm_idx` | GIN trigrams of `username`, `display_name` | the platform admin's user search, by part of a name |

## Folders and files

`document_item_paths` is the closure table and the only record of the tree: depth 0 is the item itself, depth 1 its parent. `temporary_uploads` holds a file until it is copied to `document_items.path`. Every table here also has `tenant_id`, and `users` owns `created_by`, `author_id` and `user_id`.

```mermaid
erDiagram
    document_items ||--o{ document_item_paths : "ancestor of"
    document_items ||--o{ document_item_paths : "descendant in"
    document_items ||--o{ document_item_comments : has
    document_items ||--o{ document_item_tags : tagged
    document_tags ||--o{ document_item_tags : used

    document_items {
        uuid id PK
        uuid tenant_id PK, FK
        text kind
        text name
        text path UK
        text content_type
        bigint size_bytes
        jsonb metadata
        text index_status
        uuid created_by FK
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    document_item_paths {
        uuid tenant_id PK, FK
        uuid ancestor_id PK, FK
        uuid descendant_id PK, FK
        integer depth
    }
    document_tags {
        uuid id PK
        uuid tenant_id PK, FK
        text name
        timestamptz created_at
    }
    document_item_tags {
        uuid tenant_id PK, FK
        uuid document_item_id PK, FK
        uuid document_tag_id PK, FK
    }
    document_item_comments {
        uuid id PK
        uuid tenant_id PK, FK
        uuid document_item_id FK
        uuid author_id FK
        text body
        timestamptz created_at
        timestamptz deleted_at
    }
    temporary_uploads {
        uuid id PK
        uuid tenant_id PK, FK
        uuid user_id FK
        text path
        timestamptz expires_at
        timestamptz created_at
    }
```

## Search, assistant and events

`document_item_chunks` references `document_items` by `(tenant_id, document_item_id)` and is rebuilt by reindexing. `outbox_events` rows are deleted once sent to SQS.

```mermaid
erDiagram
    assistant_conversations ||--o{ assistant_messages : has

    document_item_chunks {
        uuid tenant_id PK, FK
        uuid document_item_id PK, FK
        integer ordinal PK
        integer page
        text content
        text content_hash
        vector embedding
        text embedding_model
    }
    assistant_conversations {
        uuid id PK
        uuid tenant_id PK, FK
        uuid user_id FK
        text title
        timestamptz created_at
        timestamptz updated_at
    }
    assistant_messages {
        uuid id PK
        uuid tenant_id PK, FK
        uuid conversation_id PK, FK
        text role
        text content
        uuid[] cited_document_item_ids
        jsonb external_sources
        timestamptz created_at PK
    }
    outbox_events {
        uuid id PK
        uuid tenant_id
        text event_type
        jsonb payload
        timestamptz available_at
        integer attempts
        timestamptz created_at
    }
```

## Local database

```bash
cd src/services/go/api
make migrate-up                    # start Postgres on 127.0.0.1:5433 and apply pending migrations
make migrate-status                # applied or pending, per file
make migrate-down                  # revert the last one; drops its data
make migrate-create name=<name>    # new numbered migration
make seed                          # demo data; safe to repeat
make db-test                       # integration tests, each in a throwaway database
```

Demo users: `admin` (platform admin), `alice`, `bob`, `carol`, `david`, `emma` and others, all with the password `demo-password`. They sign in to the web apps: `admin` to the admin app, the others to the tenant app.
