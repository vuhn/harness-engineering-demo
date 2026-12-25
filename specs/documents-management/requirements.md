# Requirements: documents-management

## Problem
Tenant users cannot use Knowledge Hub. The tables for folders, documents, tags, comments and custom roles exist, but no API reads them, OpenFGA has no folder or document type, `api` cannot reach S3, and the only web app is for platform admins.

## Outcome
A tenant user signs in to a new web app, picks a tenant, and manages folders and documents in it. They see only what they own or what their custom role allows. A tenant admin defines custom roles and gives them to members.

## Scope
- In:
  - Tenant choice: list the caller's own active tenants and switch between them.
  - A3 folders: create, list contents, view, rename, move, soft delete.
  - A4 and A8 documents: upload (`.md`, `.txt`, `.pdf`, up to 20 MB), view, download, rename, move, soft delete.
  - A6 tags and metadata of documents. A9 comments on documents.
  - A7, file-name search only.
  - A2 custom roles: create, list, view, edit, delete. From A1 only the member list and changing a member's role.
  - A10: a structured log event for every change above.
  - `api` RPCs, `gateway` REST routes under `/v1/tenants/{tenant_id}/...`, a new React app for tenant users, and the local infrastructure they need.
- Out (CLAUDE.md lists no non-goals yet):
  - The AI system: chat, search by meaning, text extraction, indexing, outbox events and the SQS relay.
  - Inviting and removing members by a tenant admin (stays with the platform admin, PA6).
  - Sharing, trash and restore, replacing a document's file, version history, editing content in the app.
  - Purging the stored files of deleted documents, and a background cleanup job.
  - Cloud (AWS) deployment.

## Acceptance criteria
Each is verifiable (a test, a permission outcome, a manual step).

Tenants and access
1. Any active signed-in user can list the active tenants they are a member of, and no others. Suspended and deleted tenants are not listed.
2. Every other operation checks its key from `docs/permissions-list.md` in OpenFGA. An OpenFGA error or timeout denies the request.
3. An item or tenant the caller may not view, one in another tenant and one that does not exist get the same "not found" answer (X13, X18, X19). If the caller may view the item but not do the action, the answer is `403` and nothing changes.
4. A tenant admin and a platform admin get no access to folders or documents from those roles (X18, X19).
5. After a member is removed, a role is changed, a user is deactivated or a tenant is suspended, the next request is denied accordingly (P8). A download link already issued works until it expires, at most 5 minutes.

Folders (A3)
6. Any member can create a top-level folder and becomes its owner. Only the owner of a folder can create inside it.
7. Listing a folder, or the top level, shows folders first, then documents, by name, in pages. It has only items the caller may view and never says that others were hidden (P10).
8. The owner, or a holder of role edit, can rename a folder. Names have 1 to 255 characters; duplicates are allowed.
9. Only the owner can move a folder, to the top level or into a folder they own. A move into itself or its own subtree, or one that makes the tree deeper than 32 levels, is rejected with a clear error, also when two moves run at once.
10. The owner, or a holder of role edit, can delete a folder. Everything inside is deleted with it and is "not found" on the next request. The app asks for confirmation. It cannot be restored.

Documents (A4, A8)
11. The owner of a folder can upload a document into it. A document is always inside a folder, never at the top level.
12. A file that is empty, larger than 20 MB, or whose content is not Markdown, plain text or PDF is rejected with a clear error, and no document is created. The content is checked, not only the extension.
13. An upload that is not completed creates no document. Completing it needs the same user, an unexpired upload and the permission at that moment; completing it twice creates one document.
14. A completed upload has `index_status = pending`, so that the later AI feature can find it. Nothing is sent to a queue.
15. Whoever may view a document sees its name, type, size, owner, dates, tags, metadata and location, can open it in a browser tab, and can download it under its current name.
16. The owner, or a holder of role edit, can rename and delete a document. Only the owner can move it, into a folder they own.

Tags, metadata and comments (A6, A9)
17. The owner, or a holder of role edit, can set a document's tags (up to 20, each 1 to 64 characters, unique ignoring case) and metadata (up to 20 text pairs).
18. Tag suggestions come only from documents the caller may view.
19. Whoever may view a document can read its comments, oldest first in pages, and add one (1 to 10,000 characters). The document's owner or the comment's author can delete it, if they may still view the document. Comments cannot be edited.

Search (A7)
20. A member can search documents in the active tenant by part of the file name, ignoring case, and narrow the result by tag. Results are paged, contain only documents the caller may view, and give no count of hidden ones.

Custom roles (A2)
21. Only a tenant admin can create, list, view, edit and delete custom roles. A role has a name (unique in the tenant ignoring case), a description, and one access level: view or edit of every folder and document in the tenant. Edit includes view. A tenant has at most 50 custom roles (added at design approval, 2026-12-25).
22. A role grants exactly the "role view" and "role edit" entries of `docs/permissions-list.md`. Its holder is still a member: they can create and own top-level folders. It never lets them create inside, or move, what they do not own.
23. Changing a role's access level applies to its holders on the next request. Deleting a role that a member still holds is rejected with a clear error.
24. Any member can list the members of their tenant. The name of a member's custom role is shown only to a caller who may list roles.
25. A tenant admin can change another member's role to `tenant_admin`, `member` or a custom role of that tenant. Changing their own role, or demoting the last active `tenant_admin`, is rejected with a clear error, also when two requests run at once.
26. When a platform admin changes the role of, or removes, a member with a custom role (PA6), the access from that role ends on the next request.

Records and app
27. Every successful change writes a structured log event (actor, action, target, tenant) without file names, content, comment text or tokens.
28. In the new web app a tenant user can do each action above. A `401` returns to the sign-in page. The platform admin app still works as before.
29. The demo data works end to end: seeded folders, documents and custom roles are reachable by the right users, and seeded documents can be downloaded.

## Impact on the current system
- Authorization. `docs/permissions-list.md` changes first, when this file is approved:
  - New keys `tenant.role.create`, `.list`, `.view`, `.edit`, `.delete`, checked on `tenant`, for `tenant_admin`.
  - A rule without a key: any active signed-in user may list the active tenants they belong to.
  - `tenant.member.edit`: also not on the caller's own membership; may set a custom role.
  - Changes to roles and member roles check their key again at the moment they take effect, like `platform.admin.*`.
  - The keys that role view and role edit grant are those already marked in the folder and document tables.
  - File-name search and tag suggestions use `tenant.document.view` on each result.
- OpenFGA model: new `folder`, `document` and `role` types. `fga-load` must also add their tuples for existing rows. A role's access level is stored only in OpenFGA (`docs/harness/decisions.md`), so the database cannot rebuild it.
- Existing code: the authorizer answers only `403` today and needs the "not found" rule. PA6 must remove the custom role's access.
- Existing data: no rows need to change. Seeded files have no stored object behind them yet.
- Existing clients: additive only; no existing route or RPC changes.
- Infra: `api` gets access to the local S3 bucket. The bucket allows browser uploads only from `http://localhost:3000`, so the new app's origin must be added.

## Decisions taken with PO / biz
| Question | Answer | Who, date |
| --- | --- | --- |
| How is the work split? | One PR per whole feature (skeleton, folders, documents, infra...), not per endpoint | user, in the ask |
| Which extras beside folders, documents and upload? | Tags and metadata, comments, file-name search, custom roles | user, 2026-12-25 |
| Which web app? | A new one for tenant users, apart from the admin app | user, 2026-12-25 |
| Who may list their own tenants? | Any active signed-in user, only their own active tenants | user, 2026-12-25 |
| What is prepared for the AI? | Only `index_status = pending` | user, 2026-12-25 |
| Who manages custom roles? | `tenant_admin` only, with new `tenant.role.*` keys | user, 2026-12-25 |
| How is a custom role given? | Member list and role change only; no invite or remove | user, 2026-12-25 |
| Can a tenant admin change their own role? | No, another tenant admin must | user, 2026-12-25 |
| How many custom roles may a tenant have? | At most 50 | user, 2026-12-25, at design approval |
| May typing a tag show the spelling already used on a hidden document? | Yes, accepted | user, 2026-12-25, at design approval |

Defaults chosen by the agent, confirmed at approval:
- No trash or restore, and no replacing of a document's file.
- Tags and metadata are for documents only, not folders.
- Search can be narrowed by tag (AC 20); without that, tags would only be labels.
- A role still held by a member cannot be deleted.
- The new app is in `src/services/frontend/app` and runs on `http://localhost:3001`.

Known gaps, accepted unless you say otherwise:
- Two people can still work together: a tenant admin can give a second account a role that reads every document. It is logged, not prevented.
- When an owner leaves the tenant, only holders of a custom role can still reach their content, and nobody can move it or add to its folders.
- Files of deleted documents stay in S3.

## Open questions
None.
