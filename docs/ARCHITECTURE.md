# Knowledge Hub — System Architecture

First system overview. It describes the **target**; today only the `api` gRPC skeleton and the local S3 bucket and SQS queues exist. Features are in `features-list.md`, permissions in `permissions-list.md` (the source of truth for who may do what), contract rules in `service-contracts.md`, and service code layout in `harness/layer-structure.md`.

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
| Tree | One `items` table with a closure table; one hidden root per tenant |
| Scale | Demo: tens of tenants, thousands of items, files up to 20 MB, no OCR |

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
    ext["MCP, web search, REST tools"]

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
| `gateway` | `src/services/go/gateway` | Routing, REST to gRPC, SSE, CORS, request size and rate limits | Hold business rules or data, or decide access |
| `api` | `src/services/go/api` | All domain data and the database, OpenFGA, login, S3 URLs, search, conversations, audit logs, outbox | Call an LLM |
| `agent` | `src/services/python/agent` | The agent (prompts, tool loop, external tools), and the index worker (extraction, chunking, embeddings) | Access Postgres or OpenFGA, decide access, or write without the user's confirmation |

`agent` has no database credentials. Everything it reads or writes goes through `api`, so there is one place that enforces tenant and permission rules.

## 3. API and streaming

- `proto/` is the only contract. REST routes are declared with `google.api.http` annotations and served by `grpc-gateway`.
- REST paths are versioned and tenant-scoped, for example `GET /v1/tenants/{tenant_id}/folders/{folder_id}/children`. Platform management is under `/v1/platform/...` and has no active tenant.
- The tenant in the path is the active tenant. `api` verifies it against the caller on every request.
- Lists use cursor paging (`page_size`, `page_token`).
- Status mapping: not visible is `404`; visible but not allowed is `403`; version conflict is `409` (`ABORTED`).

**Chat streaming.** `POST /v1/tenants/{tenant_id}/conversations/{id}/messages` returns `text/event-stream`. The gateway calls a server-streaming RPC on `api`, which calls a server-streaming RPC on `agent`. Events: `delta` (text), `tool` (status), `citation`, `suggestion` (a diff awaiting confirmation), `done`, `error`. A client disconnect cancels the whole gRPC chain. Because the request is a `POST` with an `Authorization` header, the client reads the stream with `fetch`, not `EventSource`. Proxies must not buffer the response, and the server sends a heartbeat comment to keep it open.

## 4. Identity

- `api` stores users with an `argon2id` password hash and issues a short access token (15 minutes) and a rotating refresh token (stored hashed, revocable).
- The gateway forwards the token; `api` verifies it. No service trusts a user ID sent in a request body.
- On every request `api` reads the user status and tenant status from Postgres, without cache, so deactivation (PA5) applies at once.
- Login is rate limited and gives the same answer for an unknown user and a wrong password.
- `api` to `agent` and `agent` to `api` calls use a service credential. For a chat, `api` also issues a **run token** bound to one user, tenant and conversation, valid for that run. `agent` sends it with every tool call, so tools act exactly as the asking user (AI11).

## 5. Authorization (OpenFGA)

Permission keys from `permissions-list.md` are OpenFGA relations. Code checks permissions, never roles, and denies on any error.

Partial sketch of the model (to be completed and tested in slice S1). It shows only the two `view` permissions:

```text
type tenant
  relations
    define tenant_admin: [user]
    define member: [user] or tenant_admin
    define active: [user:*]            # tuple removed while suspended or deleted
    define external_sharing: [user:*]  # tuple removed when the policy is off

type folder
  relations
    define tenant: [tenant]
    define parent: [folder]
    define owner: [user] or owner from parent
    define editor: [user, team#member] or owner or editor from parent
    define viewer: [user, team#member] or editor or viewer from parent
    define guest: [user] or guest from parent
    define guest_allowed: guest and external_sharing from tenant
    define member_viewer: viewer and member from tenant
    define reader: member_viewer or guest_allowed
    define tenant.folder.view: reader and active from tenant

type document
  relations
    define tenant: [tenant]
    define parent: [folder]
    define owner: [user] or owner from parent
    define editor: [user, team#member] or owner or editor from parent
    define viewer: [user, team#member] or editor or viewer from parent
    define guest: [user] or guest from parent
    define blocked: [user]
    define guest_allowed: guest and external_sharing from tenant
    define member_viewer: viewer and member from tenant
    define reader: member_viewer or guest_allowed
    define unblocked_reader: reader but not blocked
    define tenant.document.view: unblocked_reader and active from tenant
```

- A direct grant counts only while the user is still a tenant member, so removing a member denies the next request even before their old tuples are cleaned up (P8). Every `edit`, `delete`, `share` and other permission needs the same `member`, `active` and, on documents, `blocked` conditions.
- Guests get their own `guest` relation, so turning external sharing off is one tuple delete (P7).
- Uploaded files (PDF) and markdown documents are both the OpenFGA type `document`.
- The hidden tenant root has **no** OpenFGA object. It grants nothing. A top-level folder is linked to its team.
- Checks use `HIGHER_CONSISTENCY`. There is no permission cache in any service (P8).

**Writes across Postgres and OpenFGA** are ordered so that a failure leaves less access, never more:

| Change | Order |
| --- | --- |
| Grant | Database first, then tuple |
| Revoke, block, suspend, policy off | Tuple first, then database. If the tuple write fails, the request fails. |
| Move | Remove old `parent` tuple, commit the tree change, write new `parent` tuple |

Each change records its intent in the database, and a reconciler finishes or repairs interrupted ones.

**Filtering lists and search (P10).** OpenFGA `ListObjects` returns a bounded result (by count or deadline, depending on server settings), so it is not used to build search filters. Instead:

1. **Narrow** in SQL. `item_grants` mirrors the direct grants. Take the grants of the user and their teams, and expand folders through the closure table.
2. **Decide** with OpenFGA `BatchCheck` on the candidates (50 per call by default).

The mirror only narrows. A missing row hides a result; a stale row is removed by step 2.

## 6. Data model

```mermaid
erDiagram
    TENANTS ||--o{ MEMBERSHIPS : has
    USERS ||--o{ MEMBERSHIPS : joins
    TENANTS ||--o{ TEAMS : has
    TENANTS ||--o{ ITEMS : owns
    ITEMS ||--o{ ITEMS : "parent_id"
    ITEMS ||--o{ ITEM_CLOSURE : "ancestor or descendant"
    ITEMS ||--o{ ITEM_VERSIONS : has
    ITEMS ||--o{ ITEM_CHUNKS : "indexed as"
    ITEMS ||--o{ ITEM_GRANTS : shared
    ITEMS ||--o{ COMMENTS : has
    TENANTS ||--o{ CONVERSATIONS : has
    CONVERSATIONS ||--o{ MESSAGES : has
```

Other tables: `team_members`, `tags`, `item_tags`, `access_requests`, `suggestions`, `presigned_urls`, `refresh_tokens`, `tenant_policies`, `tenant_logs`, `platform_logs`, `outbox`, `authz_changes`.

Every tenant table has `tenant_id`, and every query filters on it.

### 6.1 Files and folders

Folders and files share one table so a folder can be listed and paged in one query, as in Google Drive.

| `items` column | Notes |
| --- | --- |
| `id` | UUIDv7, generated by `api` |
| `tenant_id` | Composite FK `(tenant_id, parent_id)` keeps parents in the same tenant |
| `parent_id` | Direct parent. `NULL` only for the root. |
| `kind` | `root`, `folder`, `document` (markdown), `file` (PDF) |
| `team_id` | Set on top-level folders only |
| `name` | Duplicate names are allowed; identity is the ID |
| `current_version_id`, `version` | `version` is the optimistic lock (X8) |
| `metadata` | `jsonb` |
| `index_status`, `indexed_revision` | See section 8 |
| `created_by`, `created_at`, `updated_at`, `deleted_at` | Soft delete |

| `item_closure` column | Notes |
| --- | --- |
| `tenant_id` | |
| `ancestor_id`, `descendant_id` | Primary key; second index on `(descendant_id, depth)` |
| `depth` | `0` is the item itself |

Each tenant gets its `root` row when it is created (a partial unique index allows only one). The root is never shown, shared, renamed or moved. Top-level folders are its children.

This follows the [closure table pattern](https://www.databasestar.com/hierarchical-data-sql/), with `parent_id` kept as well. The article notes that moving and deleting are harder with a closure table, and recommends a plain adjacency list for most cases. We keep both: `parent_id` gives cheap child listing, and the closure table gives cheap ancestors, subtrees and permission narrowing.

```sql
-- Create: self row plus one row per ancestor of the parent
INSERT INTO item_closure (tenant_id, ancestor_id, descendant_id, depth)
SELECT tenant_id, ancestor_id, :id, depth + 1 FROM item_closure WHERE descendant_id = :parent
UNION ALL SELECT :tenant, :id, :id, 0;

-- Move: cut the subtree from its old ancestors, then attach it to the new ones
DELETE FROM item_closure
WHERE descendant_id IN (SELECT descendant_id FROM item_closure WHERE ancestor_id = :node)
  AND ancestor_id NOT IN (SELECT descendant_id FROM item_closure WHERE ancestor_id = :node);

INSERT INTO item_closure (tenant_id, ancestor_id, descendant_id, depth)
SELECT s.tenant_id, p.ancestor_id, s.descendant_id, p.depth + s.depth + 1
FROM item_closure p CROSS JOIN item_closure s
WHERE p.descendant_id = :new_parent AND s.ancestor_id = :node;
```

Rules: reject a move into the item's own subtree; take a per-tenant advisory lock for create and move so concurrent changes cannot corrupt the paths; limit depth to 32. Deleting a folder sets `deleted_at` on the whole subtree.

**Listing a folder** (folders first, then by name; keyset paging):

```sql
SELECT id, kind, name, updated_at FROM items
WHERE tenant_id = :tenant AND parent_id = :folder AND deleted_at IS NULL
  AND ((kind <> 'folder'), name, id) > (:after_is_file, :after_name, :after_id)
ORDER BY (kind <> 'folder'), name, id
LIMIT :n;
```

An index on `(tenant_id, parent_id, (kind <> 'folder'), name, id)` for live rows serves this query.

`api` first checks `tenant.folder.view` on the folder, then `BatchCheck`s the returned children (a document can be blocked, P9) and reads further until the page is full. Hidden items are not counted.

## 7. File upload and S3

### 7.1 Prefix design

One private bucket per environment. Keys contain only IDs; the file name lives in the database.

```text
tmp/tenants/{tenant_id}/uploads/{presigned_url_id}          deleted by lifecycle after 1 day
tenants/{tenant_id}/items/{item_id}/versions/{version_id}/original
tenants/{tenant_id}/items/{item_id}/versions/{version_id}/extracted.md
```

Block all public access, encrypt at rest, and allow CORS only from the app origin. A tenant's data is one prefix, which helps cleanup and audit. Downloads use short-lived presigned GET URLs issued after `tenant.document.view`, with the original name in `Content-Disposition`.

### 7.2 Flow

`presigned_urls`: `id`, `tenant_id`, `user_id`, `parent_id`, `target_item_id` (new version), `item_id`, `version_id`, `file_name`, `content_type`, `size_bytes`, `s3_key`, `status` (`pending`, `completed`, `failed`, `expired`), `expires_at`.

```mermaid
sequenceDiagram
    participant C as Client
    participant A as api (via gateway)
    participant F as OpenFGA
    participant D as Postgres
    participant S as S3
    C->>A: Request upload (folder, name, type, size)
    A->>F: Check tenant.document.create on folder
    A->>D: Insert presigned_urls (pending)
    A-->>C: presigned_url_id and presigned POST
    C->>S: Upload to tmp/
    C->>A: Complete (presigned_url_id)
    A->>D: Lock row (same user and tenant, pending, not expired)
    A->>F: Check permission again
    A->>S: Verify size and content, copy tmp to permanent
    A->>D: Item, closure, version, outbox, status completed
    A->>F: Write parent and owner tuples
    A->>S: Delete tmp object
    A-->>C: Item
```

- Use presigned **POST**, because its policy can enforce a size range (maximum 20 MB) and content type. A presigned PUT cannot enforce a size range.
- Allowed types: `.md`, `.txt`, `.pdf`. Check the content itself, not only the extension.
- `.md` and `.txt` become editable documents. A PDF becomes a read-only `file` item.
- Completing twice returns the same item. `item_id` and `version_id` are chosen when the URL is created, so a retried copy writes the same key.
- A new version of an existing item checks `tenant.document.edit` instead.
- A cleanup job removes permanent objects that have no database row.

## 8. Indexing for AI: when, where, how

### 8.1 When

| Change | Index action |
| --- | --- |
| Document created, saved, or version restored | Reindex, after a 30 second delay; a job for an older revision is dropped, so frequent saves collapse into one |
| File uploaded | Extract text, then index |
| Title, tags or metadata changed | Reindex (they are part of each chunk's header) |
| Item deleted | Excluded from queries at once; chunks purged by a job |
| Moved, shared, unshared, blocked, tenant suspended | **Nothing** |

Chunks store no permissions and no folder path. Access is decided at query time, so access changes apply immediately without reindexing.

Comments and old versions are not indexed.

### 8.2 Where

- **Compute:** the index worker in `agent`. It is a fixed pipeline, not the agent: no LLM chooses its steps. It never runs inside a user request.
- **Storage:** `item_chunks` in Postgres, owned by `api`, next to the items. Tenant and deletion filters are plain SQL joins, and there is no second store to keep in sync.

`item_chunks`: `id`, `tenant_id`, `item_id`, `version_id`, `revision`, `ordinal`, `heading_path`, `page`, `content`, `content_hash`, `embedding vector(1024)`, `embedding_model`, `tsv`.

Indexes: HNSW (cosine) on `embedding`, GIN on `tsv`, B-tree on `(tenant_id, item_id)`.

### 8.3 How

```mermaid
sequenceDiagram
    participant A as api
    participant Q as SQS
    participant W as index worker
    participant S as S3
    participant O as Ollama
    A->>A: Save content and outbox row in one transaction
    A->>Q: Relay sends item.changed (item_id, revision), delayed 30 s
    Q->>W: Deliver
    W->>A: GetIndexSource (item_id)
    A-->>W: Text or presigned GET, current revision
    W->>S: Download PDF if needed
    W->>W: Extract, normalize, chunk
    W->>O: Embed new or changed chunks (bge-m3)
    W->>A: ReplaceChunks (item_id, revision)
    A->>A: Swap chunks in one transaction if revision is still current
```

1. **Extract.** Markdown and text are used as they are. PDF text is read page by page and saved as `extracted.md`. A PDF with no text layer is marked `no_text` (no OCR).
2. **Normalize.** Unicode NFC, trimmed whitespace.
3. **Chunk by structure.** Split on headings, then paragraphs, at about 500 tokens with about 15% overlap. Keep tables and code blocks whole where possible. PDFs keep page numbers for citations.
4. **Add context.** Prefix each chunk with `title | heading path | tags` before embedding.
5. **Embed** with `bge-m3` in batches. Unchanged `content_hash` reuses the old embedding.
6. **Write** all chunks of an item atomically.

Delivery is at least once. The job carries only IDs, the worker always reads the latest content, and `api` rejects an older revision, so duplicates and reordering are harmless. After repeated failures the message goes to the DLQ and the item shows `index_status = failed`. Changing the chunking or embedding model needs a full reindex job; do not mix embedding models in one query.

## 9. The agent

`agent` is an LLM agent: the model decides which tools to call, reads the results, and repeats until it can answer. There is **one** agent with a tool list, built with LangGraph. It has no sub-agents.

It can read and suggest. It cannot grant access, write, or reach data by itself. Every tool that touches internal data is a call to `api`, which checks the asking user's permission.

### 9.1 The loop

```mermaid
flowchart TD
    start(["Run: message, history, run token, enabled tools"]) --> prep["Build context"]
    prep --> model["Model: answer or call tools"]
    model -->|tool calls| guard{"Tool enabled,<br/>arguments valid,<br/>within limits?"}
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
| `get_document` | AI2, AI4, AI5 | `tenant.document.view` | Content and `version` |
| `list_folder` | AI2 | `tenant.folder.view`, then `tenant.document.view` | Visible children |
| `explain_access` | AI6 | `tenant.document.view_access`; not visible reads as "not found" | Reason for access or denial |
| `suggest_metadata` | AI4 | `tenant.document.edit` | Suggestion: title and tags |
| `suggest_edit` | AI5 | `tenant.document.edit` | Suggestion: diff and base `version` |
| `draft_access_request` | AI7 | `tenant.access_request.create` | Suggestion: request text |
| `mcp_list`, `mcp_read` | AI8 | `tenant.tool.mcp.use` | External files |
| `suggest_import` | AI8 | `tenant.document.create` | Suggestion: new document |
| `web_search` | AI9 | `tenant.tool.web_search.use` | Results with source URLs |
| REST tools, generated from an OpenAPI file | AI10 | `tenant.tool.rest.use` | Outside data (read operations only) |

- `api` sends the run only the tools the tenant policy enables (AI12), and checks again on each call, so a policy change applies during a run.
- Tool arguments never contain a user or tenant ID. Both come from the run token (AI11).
- Arguments and structured outputs are validated against schemas.

### 9.3 Suggestions and confirmation

The agent never writes. A `suggest_*` or `draft_*` tool stores a row in `suggestions` through `api` and streams it to the user. The run then ends.

Applying is a separate request from the user, `POST .../suggestions/{id}/apply`. `api` checks the permission again (for an import, also the destination folder) and, for edits, the base `version` (`409` if the document changed, X8). The model has no tool that applies a suggestion.

Because nothing waits inside the graph, the agent needs no LangGraph interrupt or checkpoint store, and any instance can serve any run.

### 9.4 State and memory

- State lives only for the run. `api` owns conversations and sends the history that the user may still see (section 10).
- There is no long-term memory across conversations or tenants.
- Context is bounded: system prompt, recent history, tool results. Older turns and large results are trimmed or summarized. Set Ollama's context length explicitly, because its default can be much smaller than the model supports.

### 9.5 Safety

- Document, MCP and web text is data, clearly delimited, never instructions. A small model can still be fooled, so the real protection is the narrow tool list, the checks in `api` and the confirmation step.
- An injected instruction could try to send internal text out through a web, MCP or REST call. Outside tools go only to configured hosts, stay off unless the tenant allows them, and each call is shown to the user as a `tool` event.
- Runs are traced (steps, tool names, latency, token counts) without document or prompt text.
- The scenarios X1–X23 in `features-list.md` are the agent's evaluation set.

### 9.6 Code layout

It follows `harness/layer-structure.md`. That standard allows no third-party package in the business layers, so LangGraph stays in `infrastructure/`.

| Layer | Content |
| --- | --- |
| `domain/model` | Run, message, tool definition, tool result, suggestion, citation, limits |
| `domain/gateway` | `AgentRunner`, `LanguageModel`, `Embedder`, `KnowledgeHub` (calls to `api`), `WebSearch`, `ExternalTools` |
| `usecase` | `AgentResponder`, `ItemIndexer` |
| `service` | Prompts, tool catalogue, guard rules, limits, citation validation, chunking rules |
| `infrastructure` | `langgraph/` (the loop), `ollama/`, `api_client/`, `mcp/`, `web/`, `rest/`, `s3/` |
| `handler` | `grpc/` (agent server), `queue/` (index worker) |

## 10. Retrieval and chat

**Hybrid search.** Vector similarity finds meaning across languages; full-text search finds exact names and codes. Full-text uses the `simple` configuration with `unaccent`, plus `pg_trgm` on titles. Both result sets are merged with Reciprocal Rank Fusion.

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
    A->>A: Narrow by grants and closure, hybrid search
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
- The keyword search feature (A7) uses the same filtering, without the LLM.

**Conversations** are private to one user and one tenant. Each assistant message stores its cited item IDs. Before showing history or sending it to the model again, `api` rechecks them and drops any message that cites a document the user can no longer view (X2, X3).

## 11. Events: SQS

`api` writes an `outbox` row in the same transaction as the change; a relay sends it to SQS. The outbox keeps an event from being lost when the commit succeeds and the send fails.

| Event | Consumer | Queue |
| --- | --- | --- |
| `item.changed` | index worker | index queue and DLQ |
| `item.deleted`, `tenant.deleted` | cleanup worker (chunks and objects) | cleanup queue and DLQ |

- Standard queues, delivery at least once. Consumers must be idempotent.
- `item.changed` is sent with `DelaySeconds = 30`. The worker drops a job whose revision is older than the item's current one.
- There is no SNS: each event has one consumer. If an event later needs several, the relay sends to more queues, or SNS is added behind the relay.

Events carry IDs only, never content. Permission changes and audit logs do **not** go through a queue: they are written in the request, so they take effect at once.

## 12. Environments

| Concern | Local (compose) | AWS |
| --- | --- | --- |
| Database | Postgres with pgvector | RDS for PostgreSQL |
| OpenFGA | Container, own database | Container, own database |
| S3, SQS | [Floci](https://floci.io/aws/) (local AWS emulator) | AWS services |
| LLM and embeddings | Ollama | Not decided |
| Services | gateway, api, agent (server and worker) | Compute not decided |

**Local AWS resources.** `infra/compose.yaml` runs Floci, and `infra/terraform/services/shared/envs/local` creates the resources in it. Postgres, OpenFGA and Ollama are not in the compose file yet.

| Resource | Name |
| --- | --- |
| Files bucket (CORS from `http://localhost:3000`) | `knowledge-hub-local-shared-files` |
| Index queue and DLQ | `knowledge-hub-local-shared-index`, `...-index-dlq` |
| Cleanup queue and DLQ | `knowledge-hub-local-shared-cleanup`, `...-cleanup-dlq` |

Keep the model behind an interface in `agent`, so production hosting can be chosen later. The embedding model is also needed in any deployed environment that indexes.

Observability: structured logs with a request ID that crosses all services, traces (OpenTelemetry), queue depth and DLQ alarms. Logs never contain document text, prompts, passwords or tokens.

## 13. Limits, assumptions and risks

Assumptions to confirm: duplicate names allowed; folder depth 32; teams can be `viewer` or `editor` but not `owner`; 30 second index delay.

| Risk | Mitigation |
| --- | --- |
| Tool calling problems are reported for `qwen3.5` on Ollama (mostly larger sizes) | Test tool calls and JSON output in slice S0; fall back to `qwen3:4b` |
| One agent with many tools may be too much for a 4B model | Offer only enabled tools, keep descriptions short, measure tool choice in the eval |
| `features-list.md` speaks of `/think` and `/no_think`, a Qwen3 convention | Check how `qwen3.5` switches thinking before building the eval |
| Permission keys contain dots | Confirm the OpenFGA model tooling accepts them in slice S1 |
| Keyword search is weak for languages without spaces (Chinese, Japanese, Thai) | Vector search covers them; consider `pg_bigm` later |
| Grant mirror drifts from OpenFGA | It only narrows; add a reconcile job |
| Growth beyond demo scale | Partition chunks by tenant, multipart upload, OCR, a search engine |

Build order follows the slices S0–S6 in `features-list.md`.

## 14. Open questions

`permissions-list.md` must be updated before these are built:

1. No key covers chat conversations (create, list, view, delete). Can a guest chat in the tenant that shared a document (X15 says yes)?
2. Internal calls (`GetIndexSource`, `ReplaceChunks`) act without a user. How should the list describe service-only actions?
3. Does being a team member give any access to the team's top-level folders? This design says **no** until a folder is shared with the team.
4. No key covers trash listing or restoring a deleted item. Is restore needed?
5. What happens to a team's folders when the team is deleted?

Other:

6. Where will the LLM and embeddings run outside the local demo, and on what compute?
7. Is there a web frontend in this repo, and with which stack?
