# Knowledge Hub — System Architecture

First system overview. It describes the **target**; today only the `api` gRPC service with sign-in, the platform admin's management of tenants, memberships, users (their status included) and platform admins, the `gateway` REST edge (`POST /v1/auth/login`, `/v1/platform/...` and `/v1/tenants...`, of which `api` serves `GET /v1/tenants` and the folder routes; no SSE or CORS yet), the platform admin web app (sign-in, sign-out, the tenant, user and platform admin pages), the tenant web app (sign-in, sign-out, the tenant choice, folders), the `api` database schema (`api/db-schema.md`), the local OpenFGA with the whole access model (the admin RPCs check its platform part, the folder RPCs its folders) and its operator commands (`fga-setup`, `fga-load`), and the local Postgres, S3 bucket and SQS queues exist. Features are in `features-list.md`, permissions in `permissions-list.md` (the source of truth for who may do what), contract rules in `service-contracts.md`, and service code layout in `harness/layer-structure.md`.

Contents: [Decisions](#1-decisions) · [Components](#2-components) · [API and streaming](#3-api-and-streaming) · [Identity](#4-identity) · [Authorization](#5-authorization-openfga) · [Data model](#6-data-model) · [File upload](#7-file-upload-and-s3) · [Indexing](#8-indexing-for-ai-when-where-how) · [The agent](#9-the-agent) · [Retrieval and chat](#10-retrieval-and-chat) · [Events](#11-events-sqs) · [Environments](#12-environments) · [Limits and risks](#13-limits-assumptions-and-risks) · [Open questions](#14-open-questions)

## 1. Decisions

| Area | Choice |
| --- | --- |
| Database | PostgreSQL (Amazon RDS in AWS) with `pgvector` |
| Cloud | AWS: RDS, S3, SQS. Compute is **not decided**. |
| Authorization | OpenFGA, checked only by `api` |
| Edge | Go gateway: REST (JSON) to gRPC, SSE for streaming |
| AI | `agent` service (Python): one LangGraph agent with tools. The same codebase runs the index worker. |
| LLM | Ollama, `qwen3.5:4b`. Local demo only; production hosting is **not decided**. |
| Embeddings | Ollama `bge-m3` (multilingual, 1024 dimensions) |
| Languages | Many; no language-specific stemming |
| Login | Username and password, handled by `api` |
| IDs | UUIDv7 |
| Tree | One `document_items` table with a closure table (`document_item_paths`); one hidden root per tenant |
| Scale | Schema designed for production volume; the local demo runs small. Files up to 20 MB, no OCR |
| Logs | Structured application logs, shipped to a cloud log platform such as Datadog. No log tables. |

## 2. Components

```mermaid
flowchart LR
    client["Client (browser)"]
    gateway["gateway (Go)<br/>REST + SSE"]
    api["api (Go)<br/>business rules, permissions, data"]
    subgraph agentsvc["agent (Python)"]
        agent["agent server<br/>LLM + tool loop"]
        worker["index worker<br/>fixed pipeline"]
    end
    pg[("PostgreSQL + pgvector")]
    fga["OpenFGA"]
    s3[("S3")]
    sqs["SQS queues + DLQs"]
    ollama["Ollama<br/>qwen3.5:4b, bge-m3"]
    ext["Web search, REST tools"]

    client -->|"REST / SSE"| gateway
    gateway -->|gRPC| api
    api -->|"gRPC stream: run"| agent
    agent -->|"gRPC: tool calls"| api
    worker -->|"gRPC: index source and writes"| api
    api --> pg
    api --> fga
    api --> s3
    client -->|"presigned upload / download"| s3
    api -->|outbox relay| sqs --> worker
    agent --> ollama
    worker --> ollama
    agent --> ext
```

| Component | Folder | Owns | Must not |
| --- | --- | --- | --- |
| `admin` | `src/services/frontend/admin` | The platform admin web app (React) | Decide access, or call anything but `gateway` |
| `app` | `src/services/frontend/app` | The web app of tenant users (React) | Decide access, or call anything but `gateway`, and S3 with presigned URLs |
| `gateway` | `src/services/go/gateway` | Routing, REST to gRPC, SSE, CORS, request size and rate limits | Hold business rules or data, or decide access |
| `api` | `src/services/go/api` | All domain data and the database, OpenFGA, login, S3 URLs, search, conversations, outbox | Call an LLM |
| `agent` | `src/services/python/agent` | The agent (prompts, tool loop, external tools), and the index worker (extraction, chunking, embeddings) | Access Postgres or OpenFGA, decide access, or write anything other than the index |

`agent` has no database credentials. Everything it reads or writes goes through `api`, so there is one place that enforces tenant and permission rules.

## 3. API and streaming

- `proto/` is the only contract. REST routes are declared with `google.api.http` annotations and served by `grpc-gateway`.
- REST paths are versioned and tenant-scoped, for example `GET /v1/tenants/{tenant_id}/folders/{folder_id}/children`. Platform management is under `/v1/platform/...` and has no active tenant.
- The tenant in the path is the active tenant. `api` verifies it against the caller on every request.
- Lists use cursor paging (`page_size`, `page_token`).
- Status mapping: not visible is `404`; visible but not allowed is `403`; a conflict is `409` (`ABORTED`).

**Chat streaming.** `POST /v1/tenants/{tenant_id}/conversations/{id}/messages` returns `text/event-stream`. The gateway calls a server-streaming RPC on `api`, which calls a server-streaming RPC on `agent`. Events: `delta` (text), `tool` (status), `citation`, `done`, `error`. A client disconnect cancels the whole gRPC chain. Because the request is a `POST` with an `Authorization` header, the client reads the stream with `fetch`, not `EventSource`. Proxies must not buffer the response, and the server sends a heartbeat comment to keep it open.

## 4. Identity

- `api` stores users with an `argon2id` password hash and issues a stateless JWT access token that expires after 1 hour. There are no refresh tokens: the user logs in again when it expires.
- The gateway forwards the token; `api` verifies it. No service trusts a user ID sent in a request body.
- On every request `api` reads the user status from Postgres, without cache, so deactivation (PA5) applies at once. Requests inside a tenant read the tenant status the same way.
- Login is rate limited and gives the same answer for an unknown user and a wrong password. The token is HS256; the limit is 5 failures in 15 minutes per username and client address, held in the memory of one `api` instance.
- `api` to `agent` and `agent` to `api` calls use a service credential. For a chat, `api` also issues a **run token** bound to one user, tenant and conversation, valid for that run. `agent` sends it with every tool call, so tools act exactly as the asking user (AI11).

## 5. Authorization (OpenFGA)

Permission keys from `permissions-list.md` are OpenFGA relations. Code checks permissions, never roles, and denies on any error.

The whole model is built (`src/services/go/api/openfga/model.fga`), and tuples exist for the `platform`, `tenant`, `folder` and `document` types; those of roles come with the custom roles. The main rules, showing only the `view` keys:

```text
type role
    define assignee: [user]

type tenant
    define tenant_admin: [user]
    define member: [user] or tenant_admin
    define active: [user:*]            # tuple removed while suspended or deleted
    define active_member: member and active
    define content_editor: [role#assignee]
    define content_viewer: [role#assignee] or content_editor
    define role_view: content_viewer and active_member

type folder                            # document is alike
    define tenant: [tenant]
    define parent: [folder]
    define owner: [user] or owner from parent
    define member_owner: owner and active_member from tenant
    define tenant.folder.view: member_owner or role_view from tenant
```

- A custom role's access level is one tuple: `role:<id>#assignee` is `content_viewer` or `content_editor` of its tenant. It is stored nowhere else.
- The author of a comment is not stored either. `api` names them in the check (`comment_author`, a contextual tuple), so OpenFGA still decides.

**Order of checks inside a tenant** (the tenant authorizer of `api`). Token, user status, tenant status, permission key. A refused caller then gets `403` when they hold the `view` key of the object, else `404`. An unknown caller is `401`, a suspended, deleted or unknown tenant `404`, and a store that cannot answer `503`. A folder or document is looked up in its tenant before its key is checked. Listing one's own tenants checks only the token and the user status.

- There is no sharing. The only direct grant on a folder or document is its creator's `owner`; owning a folder covers everything inside it.
- Ownership counts only while the user is still a tenant member, so removing a member denies the next request even before their old tuples are cleaned up (P8). Every other permission needs the same `member` and `active` conditions.
- A document is an uploaded file, and its OpenFGA type is `document`.
- The hidden tenant root has **no** OpenFGA object. It grants nothing. A top-level folder is linked to its tenant only.
- Checks use `HIGHER_CONSISTENCY`. There is no permission cache in any service (P8).

**Writes across Postgres and OpenFGA** (built for tenant, membership, platform admin and folder changes, through one write helper). `api` calls OpenFGA inside the database transaction, before the commit:

1. Start the transaction, lock the rows being changed and save the change.
2. Send all its tuple writes and deletes in one OpenFGA `Write` call, with a short timeout. If it fails, roll back and return the error.
3. Commit.

There is no queue and no retry job. The accepted risk: OpenFGA can keep a change that Postgres does not have. That happens when the commit fails, when `api` crashes after the call, or when the call times out after OpenFGA applied it.

- For a new item the tuples point to nothing. For a revoke the result is less access.
- Extra access can remain after a move, a new member or role assignment, a granted `tenant_admin` or `platform_admin`, or a permission added to a custom role, which Postgres never records at all. A reactivated tenant is still refused by the status read in section 4.
- Nothing repairs it automatically. Repeating the action, or its reverse, does; `fga-load` adds tuples that Postgres implies and are missing, and removes none. OpenFGA by default also rejects a write that adds an existing tuple or deletes a missing one, and one such tuple rejects the whole call. `api` must use the `Write` options that skip them tuple by tuple (`on_duplicate`, `on_missing`; tried against OpenFGA v1.23.1), or read first and send only the difference. A rejected call is never treated as success.

**Filtering lists and search (P10).** OpenFGA `ListObjects` returns a bounded result (by count or deadline, depending on server settings), so it is not used to build search filters. Instead:

1. **Narrow** in SQL. A user whose role gives tenant-wide view gets the whole tenant. Others get the items they created (`created_by`, never the root): everything inside a folder has the owner of the folder. Until custom roles are built (T7 of `specs/documents-management`) every list is narrowed this way.
2. **Decide** with OpenFGA `BatchCheck` on the candidates (50 per call by default).

SQL only narrows; step 2 removes anything the user may no longer see.

## 6. Data model

```mermaid
erDiagram
    TENANTS ||--o{ TENANT_MEMBERSHIPS : has
    USERS ||--o{ TENANT_MEMBERSHIPS : joins
    TENANTS ||--o{ TENANT_ROLES : defines
    TENANTS ||--o{ DOCUMENT_ITEMS : owns
    DOCUMENT_ITEMS ||--o{ DOCUMENT_ITEM_PATHS : "ancestor or descendant"
    DOCUMENT_ITEMS ||--o{ DOCUMENT_ITEM_CHUNKS : "indexed as"
    DOCUMENT_ITEMS ||--o{ DOCUMENT_ITEM_COMMENTS : has
    TENANTS ||--o{ ASSISTANT_CONVERSATIONS : has
    ASSISTANT_CONVERSATIONS ||--o{ ASSISTANT_MESSAGES : has
```

Other tables: `users`, `platform_admins`, `tenant_features`, `document_tags`, `document_item_tags`, `temporary_uploads`, `outbox_events`.

Every tenant table has `tenant_id`, and every query filters on it.

### 6.1 Files and folders

Folders and files share one table, so one query lists both, as in Google Drive.

| `document_items` column | Notes |
| --- | --- |
| `id` | UUIDv7, generated by `api` |
| `tenant_id` | Composite FKs on `(tenant_id, id)` keep parents and children in the same tenant |
| `kind` | `root`, `folder`, `file` |
| `name` | Duplicate names are allowed; identity is the ID |
| `path` | S3 key of an uploaded file |
| `content_type`, `size_bytes` | The file's attributes. There is no version history, and no editing in the app. |
| `metadata` | `jsonb` |
| `index_status` | See section 8 |
| `created_by`, `created_at`, `updated_at`, `deleted_at` | Soft delete |

| `document_item_paths` column | Notes |
| --- | --- |
| `tenant_id` | |
| `ancestor_id`, `descendant_id` | Primary key; second index on `(descendant_id, depth)` |
| `depth` | `0` is the item itself |

Each tenant gets its `root` row when it is created (a partial unique index allows only one). The root is never shown, renamed or moved. Top-level folders are its children.

This follows the [closure table pattern](https://www.databasestar.com/hierarchical-data-sql/). The parent is not stored on the item: it is the row with `depth = 1`, so there is one source of truth for the tree. A unique index allows at most one such row per item.

```sql
-- Create: self row plus one row per ancestor of the parent
INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth)
SELECT tenant_id, ancestor_id, :id, depth + 1 FROM document_item_paths WHERE tenant_id = :tenant AND descendant_id = :parent
UNION ALL SELECT :tenant, :id, :id, 0;

-- Move: cut the subtree from its old ancestors, then attach it to the new ones
DELETE FROM document_item_paths
WHERE tenant_id = :tenant
  AND descendant_id IN (SELECT descendant_id FROM document_item_paths WHERE tenant_id = :tenant AND ancestor_id = :node)
  AND ancestor_id NOT IN (SELECT descendant_id FROM document_item_paths WHERE tenant_id = :tenant AND ancestor_id = :node);

INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth)
SELECT s.tenant_id, p.ancestor_id, s.descendant_id, p.depth + s.depth + 1
FROM document_item_paths p CROSS JOIN document_item_paths s
WHERE p.tenant_id = :tenant AND s.tenant_id = :tenant
  AND p.descendant_id = :new_parent AND s.ancestor_id = :node;
```

Rules: reject a move into the item's own subtree; lock the tenant row for create, move and delete, and read what the change depends on again under it, so concurrent changes cannot corrupt the paths or leave a live item in a deleted folder; limit depth to 32 (the root is level 0, a top-level folder level 1). Deleting a folder sets `deleted_at` on the whole subtree and keeps its paths and tuples.

**Listing a folder** (folders first, then by name; keyset paging):

```sql
SELECT i.id, i.kind, i.name, i.updated_at
FROM document_item_paths p
JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.descendant_id
WHERE p.tenant_id = :tenant AND p.ancestor_id = :folder AND p.depth = 1 AND i.deleted_at IS NULL
  AND ((i.kind <> 'folder'), i.name, i.id) > (:after_is_file, :after_name, :after_id)
ORDER BY (i.kind <> 'folder'), i.name, i.id
LIMIT :n;
```

An index on `(tenant_id, ancestor_id)` for `depth = 1` rows finds the children. They are read by primary key and sorted for each page, which is fine for hundreds or a few thousand in one folder.

`api` first checks `tenant.folder.view` on the folder, then `BatchCheck`s the returned children and reads further until the page is full. Hidden items are not counted.

## 7. File upload and S3

### 7.1 Prefix design

One private bucket per environment. Keys contain only IDs; the file name lives in the database.

```text
tmp/tenants/{tenant_id}/uploads/{upload_id}                  deleted by lifecycle after 1 day
tenants/{tenant_id}/document-items/{document_item_id}/original
tenants/{tenant_id}/document-items/{document_item_id}/extracted.md
```

Block all public access, encrypt at rest, and allow CORS only from the app origins. A tenant's data is one prefix, which helps cleanup and audit. Downloads use short-lived presigned GET URLs issued after `tenant.document.view`, with the original name in `Content-Disposition`.

### 7.2 Flow

`temporary_uploads`: `id`, `tenant_id`, `user_id`, `path`, `expires_at`. It holds no file attributes; those are stored on `document_items`.

```mermaid
sequenceDiagram
    participant C as Client
    participant A as api (via gateway)
    participant F as OpenFGA
    participant D as Postgres
    participant S as S3
    C->>A: Request upload (folder, name, type, size)
    A->>F: Check tenant.document.create on folder
    A->>D: Insert temporary_uploads (path in tmp/)
    A-->>C: upload_id and presigned POST
    C->>S: Upload to tmp/
    C->>A: Complete (upload_id, folder, name)
    A->>D: Lock row (same user and tenant, not expired)
    A->>F: Check permission again
    A->>S: Verify size and content, copy tmp to permanent
    A->>D: Item with path, closure, outbox, delete the temporary row
    A->>F: Write parent and owner tuples
    A->>D: Commit
    A->>S: Delete tmp object
    A-->>C: Item
```

- Use presigned **POST**, because its policy can enforce a size range (maximum 20 MB) and content type. A presigned PUT cannot enforce a size range.
- Allowed types: `.md`, `.txt`, `.pdf`. Check the content itself, not only the extension.
- Every upload becomes a `file` item. Its content is never edited in the app.
- The temporary row is deleted when the upload completes, so completing twice answers "not found".
- Replacing the file of an existing item checks `tenant.document.edit` instead of `create`.
- A cleanup job removes expired temporary rows, and permanent objects that have no database row.

## 8. Indexing for AI: when, where, how

### 8.1 When

| Change | Index action |
| --- | --- |
| File uploaded or replaced | Extract text, then index, after a 30 second delay |
| Title, tags or metadata changed | Reindex (they are part of each chunk's header) |
| Item deleted | Excluded from queries at once; chunks purged by a job |
| Moved, role changed, tenant suspended | **Nothing** |

Chunks store no permissions and no folder path. Access is decided at query time, so access changes apply immediately without reindexing.

Comments are not indexed.

### 8.2 Where

- **Compute:** the index worker in `agent`. It is a fixed pipeline, not the agent: no LLM chooses its steps. It never runs inside a user request.
- **Storage:** `document_item_chunks` in Postgres, owned by `api`, next to the items. Tenant and deletion filters are plain SQL joins, and there is no second store to keep in sync.

`document_item_chunks`: `tenant_id`, `document_item_id`, `ordinal`, `page`, `content`, `content_hash`, `embedding vector(1024)`, `embedding_model`.

Indexes: HNSW (cosine) on `embedding`, the primary key `(tenant_id, document_item_id, ordinal)`.

### 8.3 How

```mermaid
sequenceDiagram
    participant A as api
    participant Q as SQS
    participant W as index worker
    participant S as S3
    participant O as Ollama
    A->>A: Save the item and outbox row in one transaction
    A->>Q: Relay sends item.changed (document_item_id), delayed 30 s
    Q->>W: Deliver
    W->>A: GetIndexSource (document_item_id)
    A-->>W: Presigned GET, updated_at
    W->>S: Download the file
    W->>W: Extract, normalize, chunk
    W->>O: Embed new or changed chunks (bge-m3)
    W->>A: ReplaceChunks (document_item_id, updated_at)
    A->>A: Swap chunks in one transaction if the item is unchanged
```

1. **Extract.** `.md` and `.txt` files are used as they are. PDF text is read page by page and saved as `extracted.md`. A PDF with no text layer is marked `no_text` (no OCR).
2. **Normalize.** Unicode NFC, trimmed whitespace.
3. **Chunk by structure.** Split on Markdown headings where there are any, then paragraphs, at about 500 tokens with about 15% overlap. Keep tables and code blocks whole where possible. PDFs keep page numbers for citations.
4. **Add context.** Prefix each chunk with `title | tags` before embedding.
5. **Embed** with `bge-m3` in batches. Unchanged `content_hash` reuses the old embedding.
6. **Write** all chunks of an item atomically.

Delivery is at least once. The job carries only IDs, the worker always reads the latest content, and `api` rejects chunks if the item changed after it was read (`updated_at`, which indexing itself does not change), so duplicates and reordering are harmless. After repeated failures the message goes to the DLQ and the item shows `index_status = failed`. Changing the chunking or embedding model needs a full reindex job; do not mix embedding models in one query.

## 9. The agent

`agent` is an LLM agent: the model decides which tools to call, reads the results, and repeats until it can answer. There is **one** agent with a tool list, built with LangGraph. It has no sub-agents.

It only reads. It cannot grant access, write, or reach data by itself. Every tool that touches internal data is a call to `api`, which checks the asking user's permission.

### 9.1 The loop

```mermaid
flowchart TD
    start(["Run: message, history, run token, tools"]) --> prep["Build context"]
    prep --> model["Model: answer or call tools"]
    model -->|tool calls| guard{"Tool known,<br/>arguments valid,<br/>within limits?"}
    guard -->|yes| exec["Run tool<br/>(api checks permission)"]
    guard -->|no| err["Return error to the model"]
    exec --> model
    err --> model
    model -->|answer| verify["Validate output and citations"]
    verify -->|invalid, retries left| model
    verify --> done(["Stream result and end run"])
```

| Limit (starting values) | Value |
| --- | --- |
| Model turns per run | 8 |
| Timeout per tool call | 20 seconds |
| Timeout per run | 120 seconds |
| Retries for a failed tool call or invalid output | 2 |

When a limit is reached, the run ends with a structured error that says what failed (X7, X9).

### 9.2 Tools

| Tool | Feature | `api` checks | Result |
| --- | --- | --- | --- |
| `search_documents` | AI1, AI3 | `tenant.document.view` on each result | Allowed chunks |
| `get_document` | AI2 | `tenant.document.view` | Extracted text |
| `list_folder` | AI2 | `tenant.folder.view`, then `tenant.document.view` | Visible children |
| `web_search` | AI9 | `tenant.tool.web_search.use` | Results with source URLs |
| REST tools, generated from an OpenAPI file | AI10 | `tenant.tool.rest.use` | Outside data (read operations only) |

- There is no per-tool setting: a run gets every tool. `api` checks again on each call, so switching the assistant off (PA9) applies during a run.
- Tool arguments never contain a user or tenant ID. Both come from the run token (AI11).
- Arguments and structured outputs are validated against schemas.

### 9.3 State and memory

- State lives only for the run. `api` owns conversations and sends the history that the user may still see (section 10).
- There is no long-term memory across conversations or tenants.
- Context is bounded: system prompt, recent history, tool results. Older turns and large results are trimmed or summarized. Set Ollama's context length explicitly, because its default can be much smaller than the model supports.

### 9.4 Safety

- Document, web and REST text is data, clearly delimited, never instructions. A small model can still be fooled, so the real protection is the narrow tool list, the checks in `api`, and the lack of any write tool.
- An injected instruction could try to send internal text out through a web or REST call. Outside tools go only to configured hosts, run only while the assistant is on, and each call is shown to the user as a `tool` event.
- Runs are traced (steps, tool names, latency, token counts) without document or prompt text.
- The scenarios X1–X23 in `features-list.md` are the agent's evaluation set.

### 9.5 Code layout

It follows `harness/layer-structure.md`. That standard allows no third-party package in the business layers, so LangGraph stays in `infrastructure/`.

| Layer | Content |
| --- | --- |
| `domain/model` | Run, message, tool definition, tool result, citation, limits |
| `domain/gateway` | `AgentRunner`, `LanguageModel`, `Embedder`, `KnowledgeHub` (calls to `api`), `WebSearch`, `ExternalTools` |
| `usecase` | `AgentResponder`, `ItemIndexer` |
| `service` | Prompts, tool catalogue, guard rules, limits, citation validation, chunking rules |
| `infrastructure` | `langgraph/` (the loop), `ollama/`, `api_client/`, `web/`, `rest/`, `s3/` |
| `handler` | `grpc/` (agent server), `queue/` (index worker) |

## 10. Retrieval and chat

**Similarity search.** Vector similarity over the chunk embeddings finds meaning across languages. There is no full-text index, so exact codes and names inside a file may rank poorly. File names are searched with `pg_trgm`.

```mermaid
sequenceDiagram
    participant C as Client
    participant A as api
    participant F as OpenFGA
    participant G as agent
    participant L as Ollama
    C->>A: Ask question (SSE through gateway)
    A->>A: Check user, tenant, conversation owner
    A->>G: Start run (history, run token)
    G->>L: Choose tools
    G->>A: Search (query, embedding, run token)
    A->>A: Narrow by ownership or role, similarity search
    A->>F: BatchCheck tenant.document.view
    A-->>G: Allowed chunks only
    G->>L: Answer from these chunks
    G-->>A: Stream text and citations
    A->>A: Keep only citations from allowed results
    A-->>C: Stream
    A->>A: Save messages
```

- Filtered vector search can return too few rows, so enable `hnsw.iterative_scan = relaxed_order` (pgvector 0.8 or later).
- Nothing found means "not found". Hidden and other-tenant documents are indistinguishable from missing ones.
- The search feature (A7) uses the same filtering, without the LLM. It still needs the embedding model to embed the query.

**Conversations** are private to one user and one tenant. Each assistant message stores its cited item IDs. Before showing history or sending it to the model again, `api` rechecks them and drops any message that cites a document the user can no longer view (X2).

## 11. Events: SQS

`api` writes an `outbox_events` row in the same transaction as the change; a relay sends it to SQS. The outbox keeps an event from being lost when the commit succeeds and the send fails.

The relay is a background loop in `api`. It checks the table every second, and again at once while there is a backlog:

1. **Claim** up to 10 due events (the SQS batch limit), hiding them from other relays for 30 seconds:

```sql
UPDATE outbox_events
SET available_at = now() + interval '30 seconds', attempts = attempts + 1
WHERE id IN (
    SELECT id FROM outbox_events
    WHERE available_at <= now()
    ORDER BY available_at, id
    LIMIT 10
    FOR UPDATE SKIP LOCKED)
RETURNING id, event_type, payload;
```

2. **Send** them outside any database transaction, with a timeout well under 30 seconds.
3. **Delete** the rows SQS accepted. The rest are retried when the claim expires.

A crash between send and delete sends an event twice, so consumers must be safe to run twice. An event that SQS always rejects is retried forever: alert on a high `attempts`.

| Event | Consumer | Queue |
| --- | --- | --- |
| `item.changed` | index worker | index queue and DLQ |
| `item.deleted`, `tenant.deleted` | cleanup worker (chunks and objects) | cleanup queue and DLQ |

- Standard queues, delivery at least once. Consumers must be idempotent.
- `item.changed` is sent with `DelaySeconds = 30`. The worker always reads the latest content, so a late job does no harm.
- There is no SNS: each event has one consumer. If an event later needs several, the relay sends to more queues, or SNS is added behind the relay.

Events carry IDs only, never content. Permission changes do **not** go through SQS: `api` writes them to OpenFGA before it commits (section 5).

## 12. Environments

| Concern | Local (compose) | AWS |
| --- | --- | --- |
| Database | Postgres with pgvector | RDS for PostgreSQL |
| OpenFGA | Container, own database | Container, own database |
| S3, SQS | [Floci](https://floci.io/aws/) (local AWS emulator) | AWS services |
| LLM and embeddings | Ollama | Not decided |
| Services | gateway, api, agent (server and worker) | Compute not decided |

**Local AWS resources.** `infra/compose.yaml` runs Floci, and `infra/terraform/services/shared/envs/local` creates the resources in it. It also runs Postgres on `127.0.0.1:5433`, and OpenFGA on `127.0.0.1:8081` (preshared key, no playground) with its own `openfga` database in that Postgres (`make fga-up`). Ollama is not in the compose file yet.

| Resource | Name |
| --- | --- |
| Files bucket (CORS from `http://localhost:3000` and `http://localhost:3001`) | `knowledge-hub-local-shared-files` |
| Index queue and DLQ | `knowledge-hub-local-shared-index`, `...-index-dlq` |
| Cleanup queue and DLQ | `knowledge-hub-local-shared-cleanup`, `...-cleanup-dlq` |

Keep the model behind an interface in `agent`, so production hosting can be chosen later. The embedding model is also needed in any deployed environment that indexes.

Observability: structured logs with a request ID that crosses all services, shipped to a cloud log platform (such as Datadog), including the activity events of A10 (who, what, target, tenant); traces (OpenTelemetry), queue depth and DLQ alarms. Logs never contain document text, prompts, passwords or tokens.

## 13. Limits, assumptions and risks

Assumptions to confirm: duplicate names allowed; folder depth 32; 30 second index delay.

| Risk | Mitigation |
| --- | --- |
| Tool calling problems are reported for `qwen3.5` on Ollama (mostly larger sizes) | Test tool calls and JSON output in slice S0; fall back to `qwen3:4b` |
| One agent with many tools may be too much for a 4B model | Keep descriptions short, measure tool choice in the eval |
| `features-list.md` speaks of `/think` and `/no_think`, a Qwen3 convention | Check how `qwen3.5` switches thinking before building the eval |
| A failed commit after a grant leaves a `platform_admin` tuple (full platform access) | Revoke that user |
| A failed commit after a revoke leaves a row without a tuple, which still counts as an admin | `fga-load` |
| The platform admin types a new user's password, which the user cannot change | Accepted for a local demo; add password change |
| An OpenFGA server with default limits fails checks deep in the folder tree, and now and then a whole `BatchCheck` | Set `OPENFGA_RESOLVE_NODE_LIMIT` and `OPENFGA_MAX_CONCURRENT_CHECKS_PER_BATCH_CHECK` as `infra/compose.yaml` does; a live test covers level 32 |
| SQL narrowing and OpenFGA drift apart | SQL only narrows; OpenFGA decides |
| Growth beyond demo scale | Partition chunks by tenant if the vector index gets too large, multipart upload, OCR, a search engine |

Build order follows the slices S0–S5 in `features-list.md`.

## 14. Open questions

`permissions-list.md` must be updated before these are built:

1. No key covers chat conversations (create, list, view, delete).
2. Internal calls (`GetIndexSource`, `ReplaceChunks`) act without a user. How should the list describe service-only actions?
3. No key covers trash listing or restoring a deleted item. Is restore needed? Not for now: documents-management builds none.
4. Answered (2026-12-25): the `tenant.role.*` keys, and `tenant.member.edit` to assign a role.

Other:

5. Where will the LLM and embeddings run outside the local demo, and on what compute?
6. Answered (2026-12-25): tenant users have their own web app, `src/services/frontend/app` (`harness/decisions.md`).
