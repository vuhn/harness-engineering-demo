# Plan: documents-management

Base branch: `main`. No task needs an integration branch. Every task keeps it green and running when merged.

Inputs (approved 2026-12-25): `requirements.md`, `system-design.md`. DB design is skipped: no schema change.

## Strategy

### One task is one feature (exception to the planning rules)
**For this feature only** (the user's ask in `prds/documents-management-requirement.md`): a task is one PR that delivers a whole feature through `api`, `gateway` and the web app. This replaces "one task = one deployable x one endpoint" of `plan-tasks` and `build-task`, and their limits on ticket size and review time. `build-task` must not split or refuse a task for spanning deployables.

What stays, to keep a large PR reviewable, as in `platform-admin`:
- One commit per step (`T3.1`, `T3.2`, ...), each passing the project check, in the order written.
- Every step carries its own automated test: an `api` RPC has a call in `cmd/api` and an integration test in `tests/integration`, a gateway step a gateway e2e, a web step a Vitest.
- One contract per task, approved before code, with an access row for every RPC.
- `task-reviewer` on every task; `authz-reviewer` on T2 to T7, which all change who can see or do what.

### Delivery
- **Additive.** The whole contract comes first (T2). An RPC not built yet answers `UNIMPLEMENTED` (`501` at the gateway), and the app shows no page for it.
- **No feature flags.** An RPC is live when it merges, behind the tenant authorizer.
- **Custom roles grant nothing until T7.** Until then a holder has the access of a member, as today. T7 ends the access of a role on a platform admin's change in the same PR that lets a role grant anything.
- **Setup, in order from empty:** `make tf-apply`; then in `src/services/go/api` `make migrate-up`, `seed`, `fga-setup`, `fga-load`, `demo-load` (from T4), `run`. After pulling a task, repeat only: `tf-apply` for T1; `fga-setup` for T2 (new model) and T4 (S3 settings); `fga-load` for T3 and T7; `demo-load` for T4 and T7.
- **Rollback:** revert the PR. T1 also needs `make tf-apply`, and T2 `make fga-setup`, which writes the older model.
- **Rollback of T7 needs more**, because the model that lets roles grant access comes with T2 and the role tuples stay in OpenFGA. Stop `api`, delete the local OpenFGA store (its API, `DELETE /stores/{FGA_STORE_ID}`), revert, then run `make fga-setup` and `make fga-load`. Postgres implies every tuple except the role levels, which must go. Then check that `david` gets `404` on an Acme document of another member.
- **Baseline:** T2 records the project check, `make integration-test` and the test list in `baseline.md` before any change.
- **Done** means the project check, `make integration-test` and `make live-test` pass, and the web check of the task is done by hand.

## Endpoint inventory
Everything is new unless marked.

| Deployable | Endpoint / RPC / page / job | Task |
| --- | --- | --- |
| api | `TenantService.ListMyTenants` | T2 |
| api | `FolderService` ListTopFolders, CreateFolder, GetFolder, ListFolderChildren, RenameFolder, MoveFolder, DeleteFolder | T3 |
| api | CLI `fga-load` (changed) | T3, T7 |
| api | `UploadService` RequestUpload, CompleteUpload | T4 |
| api | `DocumentService` GetDocument, GetDocumentLink, RenameDocument, MoveDocument, DeleteDocument | T4 |
| api | CLI `demo-load` | T4 (files), T7 (role levels) |
| api | CLI `fga-setup` (changed: S3 settings) | T4 |
| api | `DocumentService` SetDocumentTags, SetDocumentMetadata, SuggestTags, SearchDocuments | T5 |
| api | `CommentService` ListComments, AddComment, DeleteComment | T6 |
| api | `RoleService` CreateRole, ListRoles, GetRole, EditRole, DeleteRole | T7 |
| api | `MemberService` ListMembers, ChangeMemberRole | T7 |
| api | `MembershipService` AddMember, ChangeMemberRole, RemoveMember (changed) | T7 |
| gateway | every `/v1/tenants...` route, registered once | T2 |
| app | sign-in, tenant choice | T2 |
| app | folder browser; upload and document page; tags, metadata and search; comments; members and roles | T3; T4; T5; T6; T7 |

## Infrastructure / third-party changes
Only the local environment exists; cloud deployment is out of scope.

| Item | Environment | create / update / delete | Notes (safe default so early merge is harmless) | Task |
| --- | --- | --- | --- | --- |
| CORS origins of the files bucket | local | update | adds an origin; the existing one stays | T1 |
| OpenFGA model | local | update | adds types and relations; a running `api` keeps the model it is pinned to | T2 |
| S3 settings of `api` | local | create | written by `fga-setup`; from T4 `api` does not start without them | T4 |

## Tasks
Status: `todo`, `in progress`, `built`, `done`.

Estimates are the working time of the coding agent, its tests and reviewer agents included. They leave out the time you take to approve contracts, review PRs and do web checks. They are rough: no task of this size has been timed here.

| ID | Status | Deployables | Feature | Description | Est (h) | Depends on | Merge safety (state of base after merge) | E2E check | Rollback |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | done | infra | Infrastructure | The local files bucket accepts uploads from the new web app. | 0.2 | - | one more allowed origin; nothing uses it yet | a preflight request from each origin is allowed | revert, `make tf-apply` |
| T2 | done | proto, api, gateway, app, docs | Skeleton | A tenant user signs in to the new web app and picks a tenant; the whole contract and access model are in place. | 1.5 | - | additive; other new routes answer `501` | on the web: `alice` sees her two tenants and opens one | revert, `make fga-setup` |
| T3 | in progress | api, app | Feature: folders | A tenant user creates, browses, renames, moves and deletes folders on the web. | 1.5 | T2 | additive | on the web: create a nested folder, rename, move and delete it; another member does not see it | revert |
| T4 | todo | api, app | Feature: documents | A tenant user uploads, opens, downloads, renames, moves and deletes documents on the web. | 1.8 | T1, T3 | additive; `api` now needs the S3 settings | on the web: upload each type, open and download it, try a refused file, move and delete one | revert |
| T5 | todo | api, app | Feature: tags, metadata and search | A tenant user tags documents, sets their metadata and finds them by name or tag on the web. | 1.0 | T4 | additive | on the web: tag a document, find it by part of its name and by tag; another member finds nothing | revert |
| T6 | todo | api, app | Feature: comments | A tenant user reads, adds and deletes comments on a document on the web. | 0.7 | T4 | additive | on the web: add a comment and delete it | revert |
| T7 | todo | api, app | Feature: custom roles and members | A tenant admin defines custom roles and gives them to members on the web. | 1.7 | T5, T6 | additive for tenants; a platform admin's member change also ends a custom role's access | on the web: create a role, give it to a member, who then sees every document; take it away | revert and rebuild the OpenFGA store ("Rollback of T7") |

Total estimate: 8.4 h of agent time. Critical path: T2 -> T3 -> T4 -> T5 -> T7 (7.5 h). T1 can run beside T2 or T3, and T6 beside T5.

## Task descriptions

"Standard tenant authorization" means design "The tenant authorizer": `401`, `404`, `403` and `503` as written there, and the key of each RPC in design "API contract".

### T1: Infrastructure
**Summary:** The local files bucket accepts uploads from the new web app.

**Context:** The browser uploads straight to S3, and the bucket allows only the admin app's address. T4 needs this.

**Requirements & Acceptance Criteria:**
- The bucket allows `http://localhost:3000` and `http://localhost:3001`, and no wildcard.
- `terraform plan` shows a change of the CORS rule only; after `make tf-apply` the state backup is committed.
- `docs/ARCHITECTURE.md` section 12 names both origins.

**Out of scope:** The S3 settings of `api` (T4); any cloud environment.

### T2: Skeleton
**Summary:** A tenant user signs in to the new web app and picks a tenant; the whole contract and access model are in place.

**Context:** Every later task fills in one part of this. The contract and permissions are reviewed at once.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T2.1 **Permissions and access model** (docs, api)
- `baseline.md` is recorded first.
- `docs/permissions-list.md` changes as in design "Changes to `docs/permissions-list.md`", then the model as in design "Model", with a test that the two agree for `tenant`, `folder` and `document`.
- Live tests cover each kind of caller of design "Model", the comment author included, and the greatest folder depth with single and batch checks (AC 4, AC 22).
- `docs/harness/decisions.md` records the second web app, one PR per feature, the 50-role limit, and that deleting an item removes no tuples.
- `docs/features-list.md` names the 50-role limit (A2) and that file-name search comes first (A7).

T2.2 **Contracts** (proto, docs)
- Every service, route, shape and error code of design "API contract" is in `proto/core/v1` and `docs/service-contracts.md`; `buf breaking` passes without an exception.

T2.3 **Tenant authorizer and own tenants** (api)
- The authorizer follows design "The tenant authorizer" for keys checked on the tenant; T3 adds folders and documents.
- `GET /v1/tenants` returns the caller's active tenants with their role, paged; not suspended, deleted or other tenants (AC 1).
- No RPC uses the keyed check until T3, so unit tests and live tests against OpenFGA prove it here.
- An architecture test or equivalent shows that only this operation uses the check without a key.

T2.4 **Gateway routes** (gateway)
- All tenant services are registered; one not built yet answers `501`. The gateway's `ARCHITECTURE.md` lists them.

T2.5 **The tenant web app** (app, tooling)
- `src/services/frontend/app` runs on `http://localhost:3001` with sign-in, sign-out, tenant choice and a tenant switch; the tenant is part of the address; `401` returns to sign-in (AC 28).
- A user with no tenant sees a clear message.
- `scripts/check.sh`, `CLAUDE.md` (commands, commit scope `app`) and the app's `ARCHITECTURE.md` cover it.
- `docs/ARCHITECTURE.md` is updated: status paragraph, sections 2, 5 (model, order of checks) and 14; the `ARCHITECTURE.md` of `api` describes the tenant authorizer; `docs/api/db-schema.md` no longer says that nothing logs in.

**Out of scope:** Any folder, document, role or member operation (T3 to T7).

### T3: Feature: folders
**Summary:** A tenant user creates, browses, renames, moves and deletes folders on the web.

**Context:** Builds the item lookup, tree changes and filtered lists that documents reuse.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T3.1 **Item authorization and existing data** (api)
- The authorizer covers folders and documents: an unknown, deleted, hidden or other tenant's ID, and an ID of the wrong kind, all get the same `404` (AC 3).
- `make fga-load` also adds the tuples of live folders and documents; running it twice is safe (AC 29).

T3.2 **Browse** (api)
- The top level and a folder's children are listed as in AC 7, with the paging and scan limit of design "Ownership never changes"; a page token never names a hidden item.
- A custom role still narrows to the caller's own items (T7 changes that).
- `GetFolder` returns the ancestors the caller may view and the actions they may do.

T3.3 **Create and rename** (api)
- Any member creates a top-level folder; only the owner creates inside one (AC 6). Names follow AC 8.
- Below level 32 the answer is `tree_too_deep`, not a server error.

T3.4 **Move and delete** (api)
- Moves follow AC 9, also when two run at once (live test with two moves that would form a cycle together).
- Deleting a folder makes everything inside `404` on the next request (AC 10); a create that races with it leaves nothing live under the deleted folder.
- Every change of T3.3 and T3.4 writes an activity event without names (AC 27).
- `docs/ARCHITECTURE.md` sections 5 (narrowing) and 6.1 (levels, lock) and the `ARCHITECTURE.md` of `api` match what is built.

T3.5 **Folder browser** (app)
- A user browses with a path of parent folders, and creates, renames, moves (with a folder picker) and deletes; deleting asks for confirmation (AC 10, AC 28).
- Documents are shown in the list, without a page of their own yet.

**Out of scope:** Uploading and opening documents (T4); access from custom roles (T7).

### T4: Feature: documents
**Summary:** A tenant user uploads, opens, downloads, renames, moves and deletes documents on the web.

**Context:** The first use of S3 by `api`. Needs the bucket change of T1.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T4.1 **File storage** (api)
- `api` can sign uploads and downloads, read and copy files, with the limits of design "Files"; S3 down or slow is `503`.
- Settings as in design "Configuration"; `make fga-setup` writes them; no presigned URL is logged.
- `make run` and `make demo-load` also start the local S3 emulator; a missing bucket gives an error that names `make tf-apply`.
- Integration tests use an S3 emulator in a container of their own.

T4.2 **Upload** (api)
- Requesting and completing follow AC 11 to AC 14 and design "Files": empty, too large, wrong content, expired, another user's, replaced after the check, and completed twice are each tested.
- Losing the permission, or the folder being deleted, between the two calls creates no document.
- Completing a 20 MB upload is measured through the gateway and recorded in the task contract; it must stay under the 5 second deadline.

T4.3 **View, open, download** (api)
- `GetDocument` returns the details of AC 15 (tags and metadata are empty until T5).
- A link lives 5 minutes (AC 5), carries the current name, also with non-ASCII letters, and serves text as plain text.

T4.4 **Rename, move, delete** (api)
- As AC 16; a move to the top level is refused; a deleted document is `404` on the next request, also for a rename that races with it.
- Every change of T4.2 and T4.4 writes an activity event without names (AC 27).

T4.5 **Demo files** (api)
- `make demo-load` stores a file for every seeded document, so that each can be downloaded; it refuses an address that is not on this machine (AC 29).
- `CLAUDE.md` lists `demo-load` and the setup order; `docs/ARCHITECTURE.md` sections 7 and 12 and the `ARCHITECTURE.md` of `api` describe files and `demo-load`.

T4.6 **Upload and document page** (app)
- A user uploads with progress, sees why a file is refused, opens, downloads, renames, moves and deletes (AC 28).
- After a timeout the app follows design "Files" and never claims a success it cannot confirm.

**Out of scope:** Setting tags and metadata, search (T5); comments (T6); replacing a file, trash.

### T5: Feature: tags, metadata and search
**Summary:** A tenant user tags documents, sets their metadata and finds them by name or tag on the web.

**Context:** Builds on the document page of T4 and the filtered lists of T3.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T5.1 **Tags and metadata** (api)
- Limits as in AC 17 and the API contract; two changes of one document's tags at once leave one of the two sets, never a mix.
- Suggestions come only from documents the caller may view (AC 18), at most 20.
- Every change writes an activity event without tag or metadata text (AC 27).

T5.2 **Search** (api)
- By part of the name, ignoring case, by tag, or both; paged; only visible documents and no count of others (AC 20).
- `%` and `_` in the query are ordinary characters.

T5.3 **Web** (app)
- The document page edits tags, with suggestions, and metadata; a search page lists results with paging and a tag filter (AC 28).

**Out of scope:** Search by content or meaning; tags on folders.

### T6: Feature: comments
**Summary:** A tenant user reads, adds and deletes comments on a document on the web.

**Context:** Builds on the document page of T4. Until T7 only a document's owner can view it, so the case of another author is tested with access data written by the test.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T6.1 **Comments** (api)
- Listing, adding and deleting follow AC 19.
- The author can delete only while they may view the comments; a comment of another document is `404`.
- Adding and deleting write an activity event without the text (AC 27).

T6.2 **Web** (app)
- The document page shows comments with paging, a form, and delete where `can_delete` says so (AC 28).

**Out of scope:** Editing comments; giving access through roles (T7).

### T7: Feature: custom roles and members
**Summary:** A tenant admin defines custom roles and gives them to members on the web.

**Context:** The only task that widens access to other people's documents, so it comes last, when every feature it opens is built.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T7.1 **Ending a role's access** (api)
- When a platform admin adds, changes or removes a member, every custom role of the tenant is taken from that user (AC 26); the existing platform admin tests still pass.

T7.2 **Roles** (api)
- Create, list, view, edit and delete follow AC 21 and AC 23, with at most 50 per tenant; a role held by a member cannot be deleted.
- A role whose level is missing shows as not set and grants nothing.

T7.3 **Members** (api)
- The member list hides role names from callers who may not list roles (AC 24).
- Changing a role follows AC 25, also when two tenant admins demote each other at once: one of them stays.

T7.4 **Access through roles** (api)
- A holder sees and edits exactly what AC 22 says, in folders, documents, search, tag suggestions and comments; they cannot create inside or move what they do not own.
- `make fga-load` adds who holds which role; `make demo-load` sets the demo roles' levels (AC 29).
- Taking the role away denies the next request (AC 5).
- Every change of T7.2 and T7.3 writes an activity event without names (AC 27).
- `docs/ARCHITECTURE.md` section 5, the status line of `docs/permissions-list.md` and the `ARCHITECTURE.md` of `api` describe custom roles as built.

T7.5 **Web** (app)
- Members and roles pages; a tenant admin cannot change their own role there; deleting a role asks for confirmation (AC 28).

**Out of scope:** Inviting and removing members by a tenant admin; roles that grant management permissions.

## Merge sequence walk
- **T1:** one more allowed origin. Nothing else changes.
- **T2:** the new app lets a user sign in and pick a tenant, and shows an empty tenant page. Other tenant routes answer `501`. The admin app is unchanged.
- **T3:** folders work; documents appear in lists only.
- **T4:** documents work. A developer must run `make fga-setup` before `api` starts again.
- **T5, T6** (either order): each adds to the document page.
- **T7:** custom roles start to grant access. Until `make fga-load` and `make demo-load` run, the demo roles still grant nothing.

## Release order
Local only, in merge order: provider before consumer inside each PR (contract, `api`, `gateway`, app). After pulling a task, repeat the setup named under "Delivery", then do its web check.

## Test plan
Besides the automated tests of every step. `alice`, `bob`, `carol` and `david` are seed users of Acme: `alice` is its `tenant_admin`, `bob` and `carol` are members, `david` holds the role Auditor (view).

| Step (exact actions) | Actor | AC | Expected result | Gates | Real result |
| --- | --- | --- | --- | --- | --- |
| Sign in on port 3001, list tenants, switch between them | `alice` | 1, 28 | Acme and Globex only | T2 | |
| Call `GET /v1/tenants` without a token, as a deactivated user, as a user with no tenant, and with OpenFGA stopped | - | 1, 2 | `401`, `401`, an empty list, the normal list | T2 | |
| Call each new RPC without a token, as an outsider and with OpenFGA stopped | - | 2, 3 | `401`, `404`, `503` | T3-T7 | |
| Open `bob`'s folder and document by ID | `alice`, `admin` | 3, 4 | the same `404` as for an unknown ID | T3, T4 | |
| Open an Acme item through Globex's address | `alice` | 3 | `404` | T3 | |
| Remove a member, deactivate a user, suspend the tenant, each followed by a request, then restored | `admin`, `bob` | 5 | denied on the next request | T3 | |
| Get a download link, remove the member, open the link; open it again after 5 minutes; then restore | `admin`, `bob` | 5 | works at first, then refused | T4 | |
| Create, nest, rename, move and delete folders | `bob` | 6-10 | works; `carol` never sees them | T3 | |
| Move a folder into its own subfolder; build a tree past level 32 | `bob` | 9 | clear errors, nothing changes | T3 | |
| Upload `.md`, `.txt`, `.pdf`; then an empty file, one over 20 MB, and an image renamed to `.pdf` | `bob` | 11, 12, 14 | three documents marked pending; three clear refusals | T4 | |
| Abandon an upload; complete one twice | `bob` | 13 | no document; exactly one document | T4 | |
| Open, download, rename, move, delete a document | `bob` | 15, 16 | works; the download has the new name | T4 | |
| Set tags and metadata; look at suggestions as another member | `bob`, `carol` | 17, 18 | saved; `carol` sees no tag that is only on `bob`'s documents | T5 | |
| Search by part of a name and by tag | `bob`, `carol` | 20 | each finds only their own | T5 | |
| Comment on a document and delete the comment | `bob` | 19 | works | T6 | |
| Create an edit role and give it to `carol`; she renames, comments on and deletes documents of `bob`, then tries to move one | `alice`, `carol` | 10, 16, 19, 21, 22, 25 | all work except the move, which is `403` | T7 | |
| Call the role RPCs as a member, with a real and an unknown role ID | `bob` | 3, 21 | the same `403` | T7 | |
| Change the role to view; delete it while held | `alice`, `carol` | 23 | `carol` can no longer rename; the delete is refused | T7 | |
| Change your own role; list members as a member | `alice`, `bob` | 24, 25 | refused; no role names shown | T7 | |
| Change `david` to `member` in the admin app | `admin`, `david` | 26 | he sees only his own items on the next request | T7 | |
| Read the activity log after the steps above | - | 27 | one event per change, no names or text | T3-T7 | |
| Set up from an empty database with the documented commands; browse and download as `david` | `david` | 29 | every Acme folder and document opens | T7 | |
| Repeat the admin app's main flows | `admin` | 28 | as before | T2, T4, T7 | |

## Risks
- **Large PRs** are harder to review and revert. Kept in check by a commit per step, a contract per task and both reviewers.
- **T4 is the largest task** and the first to use S3. If its contract shows it is too big, uploading can become its own PR; that needs your word.
- **The local emulator does not check presigned signatures** (system design, "Risks"): this stays unproven until a real S3 is used.
- **T7 widens access.** It is last, and `authz-reviewer` must accept it.
