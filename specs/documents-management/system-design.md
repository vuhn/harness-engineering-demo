# System design: documents-management

Input: `requirements.md` (approved 2026-12-25). `docs/ARCHITECTURE.md` sections 5 to 7 already describe the target for folders, files and upload; this design builds it and states where it differs.

## Components changed
| Component | Change | Why |
| --- | --- | --- |
| `proto/core/v1` | create `tenant.proto`, `member.proto`, `role.proto`, `folder.proto`, `document.proto`, `upload.proto`, `comment.proto` (package `vuhn.demo.api.v1`); regenerate the stubs | The tenant contract; one service per file. Additive only |
| `api` `openfga/model.fga` | create types `role`, `folder`, `document`; extend `tenant` | Below |
| `api` `domain`, `usecase`, `service` | create the tenant, member, role, folder, document, upload, tag and comment operations, outside `admin/` | Business layers |
| `api` `usecase/helper`, `service/helper` | create the tenant authorizer (below); move the role-change tuples and the last-admin rule here from `service/admin/member.go` | Shared by PA6 and tenant role changes; tenant code may not import `admin/` |
| `api` `service/admin` (add, change, remove member) | update: also end the access of a custom role | AC 26 |
| `api` `service/access_loader.go` | update: also load folder, document and role-holder tuples | AC 29 |
| `api` `internal/apperror`, `domain/model/activity.go` | the new error codes and the new activity actions | |
| `api` `infrastructure/openfga` | update: batch check, a contextual tuple, a role as subject, reading role access levels | |
| `api` `infrastructure/postgres` | create the item, tag, comment, upload and role repositories | |
| `api` `infrastructure/s3` | create: presign, read, copy | First S3 use |
| `api` `handler/grpc` | create one handler and mapper per service | |
| `api` `cmd/api`, `cmd/fga-setup`, `Makefile` | wiring; S3 settings in `.env.local`; target `demo-load` | |
| `api` `cmd/demo-load` | create: operator command for the demo files and the access levels of the demo roles | AC 29; neither can come from the SQL seeds |
| `gateway` | register the new services in `handler/http/router.go` | |
| `src/services/frontend/app` | create the tenant web app on port 3001 | AC 28 |
| `scripts/check.sh` | also check the new app | |
| infra | `cors_allowed_origins` of the local env also gets `http://localhost:3001` | The browser uploads straight to S3 |
| third party (Go) | AWS SDK for Go v2 (S3) | Only in `infrastructure/s3` and `cmd/` |
| database | none: the tables and the indexes for these queries exist | Confirmed by the user, 2026-12-25; the DB design stage is skipped |
| admin app | none | |

## Sequence diagrams

### Any request inside a tenant (example: rename a document)

```mermaid
sequenceDiagram
    autonumber
    participant App as tenant app
    participant GW as gateway
    participant API as api
    participant DB as Postgres
    participant FGA as OpenFGA
    App->>GW: PATCH /v1/tenants/{t}/documents/{d} (Bearer token)
    GW->>API: RenameDocument
    API->>API: verify token
    API->>DB: caller's status
    Note over API,App: bad token or deactivated user: 401
    API->>DB: tenant status, live document d in tenant t
    Note over API,App: tenant not active, or no such document in t: 404
    API->>FGA: Check(tenant.document.edit, document:d)
    alt not allowed
        API->>FGA: Check(tenant.document.view, document:d)
        API-->>App: may view: 403, else 404
    else OpenFGA error or timeout
        API-->>App: 503
    else allowed
        API->>DB: update, only while the document is live (else 404)
        API->>API: log activity event
        API-->>App: 200 document
    end
```

### Create, move, and change of a role: writes to two stores

```mermaid
sequenceDiagram
    autonumber
    participant App as tenant app
    participant API as api (via gateway)
    participant DB as Postgres
    participant FGA as OpenFGA
    App->>API: request
    API->>FGA: authorize as above (a move also checks the destination)
    API->>DB: begin, lock access (shared) and the tenant row
    opt change of a role or of a member's role
        API->>FGA: check the caller's key again (else 403 or 404, as in the first check)
    end
    API->>DB: read again what the change depends on, then change rows
    Note over API,App: a broken rule (cycle, depth, own role...): roll back, nothing changes
    API->>FGA: one Write
    alt Write fails or times out
        API->>DB: rollback
        API-->>App: 503
    else
        API->>DB: commit
        Note over API,App: commit fails: 503, and the tuples stay
        API->>API: log activity event
        API-->>App: 200
    end
```

### Upload

```mermaid
sequenceDiagram
    autonumber
    participant App as tenant app
    participant API as api (via gateway)
    participant FGA as OpenFGA
    participant DB as Postgres
    participant S3
    App->>API: RequestUpload (folder, name, size)
    API->>FGA: Check(tenant.document.create, folder)
    API->>DB: insert temporary_uploads (expires in 15 minutes)
    API-->>App: upload_id, presigned POST
    App->>S3: POST the file to tmp/ (S3 enforces key, type and size)
    App->>API: CompleteUpload (upload_id, folder, name)
    API->>DB: unexpired upload of this user and tenant, else 404
    API->>FGA: Check(tenant.document.create, folder) again
    API->>S3: read the object: size, content, ETag
    Note over API,App: no object, or a refused file: 400. S3 down or slow: 503. No document either way
    API->>S3: copy to the permanent key, only if the ETag is unchanged
    API->>DB: begin, lock, folder still live, delete the upload row
    Note over API,App: row already gone (completed twice): 404
    API->>DB: insert item (index_status pending) and its path rows
    API->>FGA: Write (tenant, parent, owner)
    API->>DB: commit
    API->>API: log activity event
    API->>S3: delete the tmp object (best effort)
    API-->>App: 200 document
```

### Open or download
`api` checks `tenant.document.view`, then returns a presigned GET that lives 5 minutes. The browser reads the file from S3 directly.

## Data flow

```mermaid
flowchart LR
    app["tenant app"] -->|"REST"| api["api (via gateway)"]
    app -->|"presigned POST"| tmp[("S3 tmp/")]
    tmp -->|"checked, then copied by api"| files[("S3 tenants/")]
    files -->|"presigned GET"| app
    api -->|"items, paths, tags, comments, roles"| pg[("Postgres")]
    api -->|"tenant, parent, owner, role tuples"| fga[("OpenFGA")]
    pg -->|"fga-load (operator)"| fga
    demo["demo-load (operator)"] -->|"demo files"| files
    demo -->|"demo role levels"| fga
```

## Authorization

### Changes to `docs/permissions-list.md`
Applied in the first build PR, before the code, together with `model.fga`: a test compares the two, so a list changed alone fails the project check.

| Change | Text |
| --- | --- |
| New keys on `tenant`, for `tenant_admin` (A2) | `tenant.role.create`, `tenant.role.list`, `tenant.role.view`, `tenant.role.edit`; `tenant.role.delete` (not while a member holds the role) |
| `tenant.member.edit` | adds: not on the caller's own membership; sets `tenant_admin`, `member` or a custom role of the tenant |
| New section "Own tenants" | Any active signed-in user may list the active tenants they are a member of. No key covers it; it returns nothing else. |
| Lists inside a tenant | Listing top-level folders, searching documents and suggesting tags need `tenant.profile.view` on the tenant, and the `view` key of each item returned. |
| Role view and role edit | The keys that say "role view" or "role edit" in the folder and document tables, checked on that folder or document |
| Second check | `tenant.member.edit` and `tenant.role.*` changes check their key again when they take effect |
| `tenant.document.comment.delete` | the comment's author, only while they may view the document's comments |
| Operator commands | adds `demo-load`, which holds the OpenFGA key and S3 credentials |

### Model

```text
type role
  relations
    define assignee: [user]
type tenant                                   # added to what exists
    define active_member: member and active
    define content_editor: [role#assignee]
    define content_viewer: [role#assignee] or content_editor
    define role_view: content_viewer and active_member
    define role_edit: content_editor and active_member
    define tenant.role.create: tenant_admin and active      # and list, view, edit, delete
type folder
    define tenant: [tenant]
    define parent: [folder]
    define owner: [user] or owner from parent
    define member_owner: owner and active_member from tenant
    define tenant.folder.create: member_owner               # move, tenant.document.create alike
    define tenant.folder.view: member_owner or role_view from tenant
    define tenant.folder.edit: member_owner or role_edit from tenant      # delete alike
type document
    define tenant, parent, owner, member_owner              # as folder
    define comment_author: [user]                           # never stored
    define tenant.document.view: member_owner or role_view from tenant    # comment.view, comment.create alike
    define tenant.document.edit: member_owner or role_edit from tenant    # delete alike
    define tenant.document.move: member_owner
    define tenant.document.comment.delete: member_owner or (comment_author and tenant.document.comment.view)
```

- Tried on 2026-12-25 against OpenFGA v1.23.1 with 31 nested folders: owner, role view, role edit, plain member, `tenant_admin`, a role holder who is no longer a member, and a comment author all got the expected answer.
- A role's access level is one tuple: `role:<id>#assignee` is `content_viewer` or `content_editor` of its tenant. It is stored nowhere else.
- `comment_author` is sent with the check as a contextual tuple when the caller wrote the comment, so OpenFGA still makes the whole decision.
- `tenant_admin` appears in no folder or document rule (AC 4).

### The tenant authorizer
A second method set beside today's `Authorizer`, because a tenant request must answer "not found" (AC 3) and read the tenant's status (`ARCHITECTURE.md` section 4). In order: token, user status, tenant status, the key, and, when it is refused, the matching `view` key to choose between `403` and `404`.

- **A key checked on a folder or document:** the live item is looked up before the key, by tenant, ID and kind. A document's ID on a folder route and the hidden root's ID are therefore `404`. A comment is looked up within its document, after the document's own check; the author must be known for `comment.delete`, so there a caller who may not view the comments gets `404` whether or not the comment exists.
- **A key checked on the tenant** (`tenant.role.*`, `tenant.member.*`, `tenant.profile.view`): the key comes first, and the role or member is looked up only after it passes. A plain member gets `403` for a real and an unknown role alike. The `view` key here is `tenant.profile.view`.
- Looking the item up by tenant and ID first makes an ID from another tenant the same as an unknown one, even for a caller who may see it there.
- It returns the caller and the item, so an operation gets neither without the check. A list or search calls it on the tenant or folder, then batch checks the results.
- Listing one's own tenants uses a separate method that checks only the token and the user's status. Only that operation may call it.

### Ownership never changes
Only the owner creates inside a folder, and only the owner moves an item, into a folder they own. So everything in a top-level folder has one owner, its creator. This has two uses:
- **Lists and search** narrow in SQL to `created_by = caller`, or to the whole tenant when the caller's custom role has an access level (read from OpenFGA). A custom role without a level narrows to the caller's own items. OpenFGA then decides on each candidate: `BatchCheck`, 50 per call, with `HIGHER_CONSISTENCY`; an error on one item fails the whole request with `503`.
- **Paging:** a page is filled by reading on, and its token holds the last item shown, never a hidden one. After narrowing, a refused candidate appears only when the two stores disagree or access changes meanwhile. After 500 candidates without filling the page the request stops with `503`, so that nobody scans a whole tenant.
- **A move** cannot change who has access.

### Writes across Postgres and OpenFGA
As `ARCHITECTURE.md` section 5, through the existing `AccessWriteGuard`. Tree changes (create, move, delete, complete an upload) take the existing tenant row lock, not a new advisory lock.

**Levels.** The hidden root is level 0, a top-level folder level 1, and documents count. Nothing may be below level 32, which is also the limit in `document_item_paths`; so a folder at level 32 stays empty. Create, upload and move all check it under the lock (a move by the deepest item it carries) and answer `tree_too_deep`. `RequestUpload` checks it too, before any file is sent.

**Changes of one item in Postgres only** (rename, tags, metadata, comments) take no tenant lock. Each locks the live item's row first and answers `404` if it was deleted meanwhile, so two changes of the same document take turns. New tag names are inserted in sorted order, so two documents given the same new tags cannot deadlock.

| Action | Tuples | If the commit fails after the `Write` |
| --- | --- | --- |
| create folder, complete upload | `tenant`, `parent` (not at the top level), `owner` | tuples of an item that does not exist; unused |
| move | new `parent`, minus the old one | same owner on both sides, so no change of access; repeat the move |
| delete folder or document | none: the authorizer refuses a deleted item before OpenFGA is asked | nothing |
| create role | its level | a level of a role that does not exist; unused |
| edit role | the wanted level, minus the other | the new level is in force although the answer was `503`; repeat |
| delete role | minus both levels | the role exists without access; repeat |
| change a member's role (tenant or PA6) | the wanted tuple and, for a custom role, its `assignee`; minus the other built-in tuple and `assignee` on every other role of the tenant | may be **extra access**; repeat, or set the old role again |
| add or remove a member (PA6) | as today, minus `assignee` on every role of the tenant | as today |

Removing `assignee` from every role of the tenant also repairs what an earlier failure left. To keep it in one `Write` (100 tuples), a tenant has at most **50 custom roles**, checked under the tenant lock. The user approved this rule on 2026-12-25.

`fga-load` also adds the tuples of live folders and documents and the `assignee` of custom members. It cannot add a role's level: a role without one shows as "not set" and grants nothing until a tenant admin edits it. Creating a role needs a level; editing one without naming a level is refused (`400`), so a level is never cleared by accident.

### Files
- S3 keys and flow are as `ARCHITECTURE.md` section 7. The presigned POST fixes the key, the content type and 1 byte to 20 MB.
- `api` checks everything again on completion and trusts nothing the browser says. The type comes from the extension; a PDF must start with `%PDF-`, and Markdown and text must be valid UTF-8 without NUL bytes. The file is streamed, not held in memory.
- The copy requires the ETag that was checked, so a file replaced meanwhile is not accepted.
- Each completion uses a new item ID, so two at once cannot overwrite each other. The loser leaves a file no row points to, like a deleted document's.
- Both text types are served as `text/plain; charset=utf-8`, so an uploaded file never runs as a page.
- Asking for an upload first deletes the caller's own expired upload rows.
- Presigned URLs are never logged.
- All S3 work of one completion has 3 seconds; past that, or when S3 fails, the answer is `503` and nothing is stored.
- A completion that times out at the gateway (`504`) may still succeed, because the last step is not cancelled with the request. The app then completes the same upload again. `200` means it is stored now. `404` means the upload is no longer open (completed earlier, expired, or the folder is gone): the app reloads the folder and asks the user to check it, without claiming success, because names are not unique.

### Configuration
`api` also needs `FILES_BUCKET`, `AWS_REGION` and credentials, and refuses to start without the first two; `AWS_ENDPOINT_URL` points it to the local emulator. `make fga-setup` writes the local values to `.env.local`, so it must be run again after this change, which the new model needs anyway.

`demo-load` writes a generated file for each seeded document and the levels of the two demo roles (Auditor: view, Reviewer: edit). The files have the size and type the seeds state. It takes the `access` lock and sets one level per role, removing the other. It refuses an S3 or OpenFGA address that is not on this machine.

## API contract

All under `/v1/tenants`, JSON, Bearer token. `{t}` is `tenant_id`. Lists take `page_size` (default 50, at most 100) and `page_token`. Each request with `{t}` first needs an active tenant.

| Route | RPC | Permission key |
| --- | --- | --- |
| `GET /v1/tenants` | `TenantService.ListMyTenants` | rule "Own tenants" |
| `GET /{t}/members` | `MemberService.ListMembers` | `tenant.member.list`; role names also need `tenant.role.list` |
| `PATCH /{t}/members/{user_id}` `{role, role_id}` | `ChangeMemberRole` (unknown `role_id`: `404`) | `tenant.member.edit` |
| `POST /{t}/roles` `{name, description, access}` | `RoleService.CreateRole` | `tenant.role.create` |
| `GET /{t}/roles` | `ListRoles` | `tenant.role.list` |
| `GET /{t}/roles/{role_id}` | `GetRole` | `tenant.role.view` |
| `PATCH /{t}/roles/{role_id}` `{name, description, access}` | `EditRole` | `tenant.role.edit` |
| `DELETE /{t}/roles/{role_id}` | `DeleteRole` | `tenant.role.delete` |
| `GET /{t}/folders` | `FolderService.ListTopFolders` | `tenant.profile.view`, then `tenant.folder.view` on each |
| `POST /{t}/folders` `{name, parent_folder_id}` | `CreateFolder` | `tenant.folder.create` on the parent, or on the tenant without one |
| `GET /{t}/folders/{folder_id}` | `GetFolder` | `tenant.folder.view` |
| `GET /{t}/folders/{folder_id}/children` | `ListFolderChildren` | `tenant.folder.view`, then the `view` key of each child |
| `PATCH /{t}/folders/{folder_id}` `{name}` | `RenameFolder` | `tenant.folder.edit` |
| `POST /{t}/folders/{folder_id}:move` `{destination_folder_id}` | `MoveFolder` | `tenant.folder.move`, and `tenant.folder.create` on the destination (the tenant when empty) |
| `DELETE /{t}/folders/{folder_id}` | `DeleteFolder` | `tenant.folder.delete` |
| `POST /{t}/uploads` `{folder_id, name, size_bytes}` | `UploadService.RequestUpload` | `tenant.document.create` on the folder |
| `POST /{t}/uploads/{upload_id}:complete` `{folder_id, name}` | `CompleteUpload` | `tenant.document.create` on the folder |
| `GET /{t}/documents?query=&tag=` | `DocumentService.SearchDocuments` | `tenant.profile.view`, then `tenant.document.view` on each |
| `GET /{t}/documents/{document_id}` | `GetDocument` | `tenant.document.view` |
| `GET /{t}/documents/{document_id}/link?disposition=` (`inline`, `attachment`) | `GetDocumentLink` | `tenant.document.view` |
| `PATCH /{t}/documents/{document_id}` `{name}` | `RenameDocument` | `tenant.document.edit` |
| `POST /{t}/documents/{document_id}:move` `{destination_folder_id}` | `MoveDocument` | `tenant.document.move`, and `tenant.document.create` on the destination |
| `DELETE /{t}/documents/{document_id}` | `DeleteDocument` | `tenant.document.delete` |
| `PUT /{t}/documents/{document_id}/tags` `{names}` | `SetDocumentTags` | `tenant.document.edit` |
| `PUT /{t}/documents/{document_id}/metadata` `{entries}` | `SetDocumentMetadata` (key up to 64 characters, value up to 500) | `tenant.document.edit` |
| `GET /{t}/tags?prefix=` | `SuggestTags` (at most 20) | `tenant.profile.view`, then `tenant.document.view` on a document with the tag |
| `GET /{t}/documents/{document_id}/comments` | `CommentService.ListComments` | `tenant.document.comment.view` |
| `POST /{t}/documents/{document_id}/comments` `{body}` | `AddComment` | `tenant.document.comment.create` |
| `DELETE /{t}/documents/{document_id}/comments/{comment_id}` | `DeleteComment` | `tenant.document.comment.delete` |

### Responses

| Shape | Fields |
| --- | --- |
| `MyTenant` | `id`, `name`, `role` |
| `TenantMember` | `user_id`, `username`, `display_name`, `role`, `role_id` and `role_name` (only for a caller who may list roles) |
| `TenantRole` | `id`, `name`, `description`, `access` (`view`, `edit`, or unspecified when not set), `created_at` |
| `Item` (in lists) | `id`, `kind` (`folder`, `document`), `name`, `content_type`, `size_bytes`, `updated_at` |
| `Folder` | `id`, `name`, `owner`, `created_at`, `updated_at`, `ancestors[]` (`id`, `name`), `allowed_actions[]` |
| `Document` | as `Folder`, plus `content_type`, `size_bytes`, `tags[]`, `metadata`, `index_status` |
| `Comment` | `id`, `author`, `body`, `created_at`, `can_delete` |
| `RequestUpload` | `upload_id`, `url`, `fields` (form fields to send), `expires_at` |
| `GetDocumentLink` | `url`, `expires_at` |

`owner` and `author` are `user_id` and `display_name`. `ancestors` holds only folders the caller may view. `allowed_actions` lets the app hide buttons; it is not a check. A list of rows does not carry it: the app asks for the item when its menu opens.

### Errors
Existing statuses and codes apply. New codes:

| Code | Status | HTTP | When |
| --- | --- | --- | --- |
| `file_rejected` | `INVALID_ARGUMENT` | 400 | Missing, empty, too large, or not an allowed type |
| `invalid_move` | `FAILED_PRECONDITION` | 400 | Into itself or its own subtree |
| `tree_too_deep` | `FAILED_PRECONDITION` | 400 | A new, uploaded or moved item would be below level 32 |
| `own_role` | `ABORTED` | 409 | A tenant admin changes their own role |
| `role_in_use` | `ABORTED` | 409 | A member still holds the role |
| `too_many_roles` | `ABORTED` | 409 | More than 50 custom roles |

## The tenant web app
React, Vite, Ant Design and the same rules as the admin app (`src/services/frontend/admin/ARCHITECTURE.md`): it decides no access, calls only the gateway through the Vite proxy, keeps the token in `sessionStorage`, and a `401` returns to sign-in. The one other address it calls is S3, with presigned URLs.

Pages: sign-in; tenant choice; folder browser with upload; document (details, tags, metadata, comments); search; members; roles (for tenant admins). The active tenant is part of the page address, so two tabs can show two tenants.

It shares no code with the admin app. The sign-in page and API client are repeated.

## Docs to update in the same change
- `docs/permissions-list.md` (above), first; also its opening status, "not listed yet" under Roles, and the second-check rule. The same "not listed yet" in `docs/harness/decisions.md`.
- `docs/ARCHITECTURE.md`: status paragraph; section 2 (the new app); 5 (model with roles, "not found" order); 5 also: narrowing by `created_by` or role level, without the closure table; 6.1 (tenant row lock instead of an advisory lock, what a level is); 7 (ETag copy, no cleanup job yet, no outbox yet); 12 (CORS origins, `demo-load`); 14 (questions 4 and 6 answered; 3 stays: no restore).
- `docs/service-contracts.md`: services, routes, codes. `docs/features-list.md`: A2 limit of 50 roles, A7 file-name search first.
- `ARCHITECTURE.md` of `api` and `gateway`; a new one for the app. `docs/api/db-schema.md`: "Nothing logs in yet" is out of date.
- `CLAUDE.md`: the new app, commands, commit scope `app`. `docs/harness/decisions.md`: a second web app, 50 roles, no tuples removed on delete.

## Risks and alternatives rejected
| Risk | Handling |
| --- | --- |
| The local emulator checks neither presigned signatures nor upload expiry (tried 2026-12-25 with Floci 2.6.0; size, type, key and ETag rules do work) | `api` checks size, content and expiry itself. The emulator listens on `127.0.0.1` only. Signatures can be proven only on real S3 |
| Completing an upload reads and copies up to 20 MB inside the gateway's 5 second deadline | Expected to be fine locally; measured in the build. The app completes again after a timeout (above) |
| While OpenFGA is down, a hidden item answers `503` and an unknown one `404` | Accepted: IDs are random UUIDs, so they cannot be guessed |
| A tree at the full depth is slow or refused by OpenFGA | Level 32 was tried by hand with single checks; the build adds a live test with `BatchCheck` too. T2 found both faults and set two server options (`tasks/T2-contract.md` "Changed during implementation") |
| Search by fewer than 3 characters, and tag prefixes, get little help from the indexes | Accepted at this scale; both stay inside one tenant |
| Tag names are shared in a tenant, so typing a hidden document's tag can return its spelling | Accepted by the user, 2026-12-25: it shows a word, never a document |
| The tenant lock makes tree changes in one tenant take turns, also during the OpenFGA call | Accepted at this scale; S3 work is outside the lock |
| A role's level is lost with the OpenFGA store | Accepted earlier (`decisions.md`); shown as "not set" |

Rejected:
- **Dropping the `parent` tuple**, since ownership never changes: simpler, but the project demonstrates inherited ownership.
- **Storing the access level in `tenant_roles` too:** the user decided against copies of permission data.
- **Checking the comment's author in Go:** part of the decision would leave OpenFGA.
- **Uploading through the gateway:** it would carry 20 MB bodies past its 1 MiB limit.
- **Sharing code between the two web apps:** a shared package for a few small files is not worth it yet.
