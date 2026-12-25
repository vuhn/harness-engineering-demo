# Task T3: Feature: folders

Feature: documents-management | Plan row: T3 (steps T3.1-T3.5) | Deployables: api, app, docs | Endpoint: the seven `FolderService` RPCs under `/v1/tenants/{tenant_id}/folders`; CLI `fga-load`; folder browser page | Est: 1.5 h
Status: approved in advance by the user (2026-12-25), with one local commit per step, the push of the task branch and the PR
Parent docs read: requirements AC 2-10, 25-29; system-design "The tenant authorizer", "Ownership never changes", "Writes across Postgres and OpenFGA", "API contract"; db-design n/a (skipped, no schema change); plan T3, "Test plan"

## 1. Task
A tenant user creates, browses, renames, moves and deletes folders on the web. The task also builds what documents reuse: the item lookup inside the authorizer, the tree changes and the filtered lists.

Done when:
- on the web, `bob` creates a nested folder, renames, moves and deletes it, and `carol` never sees it;
- the T3 rows of the plan's test plan hold;
- the project check, `make integration-test` and `make live-test` pass.

Baseline (2026-12-25, `main` at `3447152`): project check and `make integration-test` passed.

## 2. Business logic

### Item authorization (T3.1)
`TenantAuthorizer` gets a second method. `AuthorizeTenant` keeps its behavior.

`AuthorizeItem(ctx, token, item key (tenant, ID, kind), permission) -> caller ID and item`:
- S1: token, user status, tenant status, as `AuthorizeTenant`: `401`, `404`, `503`.
- S2: read the live item by tenant, ID **and** kind. Unknown, deleted, of another tenant, of another kind, or the hidden root: `404`, and OpenFGA is not asked. Store failure: `503`.
- S3: check the key on the item, with the stored ID. Allowed is the only way that succeeds. Error: `503`.
- S4: refused: check the item's `view` key. Holds it: `403`. Does not: `404`. Error: `503`. When the refused key was the `view` key itself: `404` without a second check.

### `fga-load` (T3.1)
- S5: after the memberships, read every live folder and document with its parent, in pages by `(tenant_id, id)`, and add their tuples: `tenant`, `parent` (not at the top level) and `owner`. It only adds, still holds the access lock alone, and prints the number of items too.

### Browse (T3.2)
- S6: `ListTopFolders`: `AuthorizeTenant` with `tenant.profile.view`. `ListFolderChildren`: `AuthorizeItem` with `tenant.folder.view`. `GetFolder`: the same.
- S7: both lists read candidates 50 at a time, directly inside the folder (or the hidden root), live, and with `created_by = caller`; folders first, then documents, by name, then ID.
- S8: `BatchCheck` of the `view` key of each candidate, by its kind, with `HIGHER_CONSISTENCY`. An error on any item, or a missing answer, fails the whole request: `503`.
- S9: read on until one item more than the page is found, or nothing is left. The page token names the last item **shown**. After 500 candidates: a full page is returned with its token; a page that is not full is `503`.
- S10: `GetFolder` answers the owner's ID and name, the ancestors the caller may view (top first, never the root) and the allowed actions (`create`, `edit`, `move`, `delete`), all from one `BatchCheck`. Error: `503`.

### Create and rename (T3.3)
- S11: create without a parent: `AuthorizeTenant` with `tenant.folder.create`. With one: `AuthorizeItem` with `tenant.folder.create` on the parent.
- S12: under the shared access lock and the tenant row lock: read the parent again (gone: `404`); its level + 1 above 32: `tree_too_deep`; insert the item and its paths; one OpenFGA Write of its tuples (failure: roll back, `503`); commit.
- S13: rename: `AuthorizeItem` with `tenant.folder.edit`, then one `UPDATE` of the live row (gone meanwhile: `404`). No tenant lock, no tuple.

### Move and delete (T3.4)
- S14: move: `AuthorizeItem` with `tenant.folder.move` on the folder, then `tenant.folder.create` on the destination (`AuthorizeItem`), or on the tenant when it is empty (`AuthorizeTenant`).
- S15: under the locks of S12, in this order: the folder is live, the destination is live (`404`); the destination is the folder or inside it: `invalid_move`; the destination's level + 1 + the height of the folder above 32: `tree_too_deep`. Already there: success, nothing written and no event. Otherwise change the paths, one Write (the new `parent` minus the old one), commit.
- S16: delete: `AuthorizeItem` with `tenant.folder.delete`; under the same locks set `deleted_at` on every live item of the subtree (folder gone: `404`). No tuple is removed: a deleted item is refused by S2.
- S17: after the commit, one activity event: `folder.create`, `folder.edit`, `folder.move` or `folder.delete`, with the caller, folder and tenant IDs only.
- S18: create, rename and move answer the folder as `GetFolder` does (S10). When OpenFGA fails exactly there, the answer is `503` although the change is kept, as after an unknown commit; the app reads the list again.

### Input
- S19: the handler checks before anything else: IDs are UUIDs (lower-cased for OpenFGA), the name has 1 to 255 characters without NUL, `page_size` is 0 to 100, `page_token` has at most 4096 characters (a name of 255 characters escaped in JSON is longer than the usual 2048).

### Web app (T3.5)
- S20: `/tenants/:tenantId` shows the top-level folders, `/tenants/:tenantId/folders/:folderId` one folder: a path of its ancestors, then its content, folders first. "Show more" reads the next page.
- S21: "New folder" on both (inside a folder only with the `create` action). Each folder has a menu: Rename, Move, Delete, offered by `allowed_actions`, which is asked for when the menu opens.
- S22: move uses a folder picker that starts at the top level and never offers the folder itself. Delete asks for confirmation and names the folder.
- S23: a document is a row without a link. A folder that answers `404` shows "Folder not found" with a link to the top level.

```mermaid
flowchart TD
  R[Request] --> V{input valid}
  V -- no --> E400[400]
  V -- yes --> I{token, active user}
  I -- no --> E401[401]
  I -- yes --> T{active tenant, live item of that kind}
  T -- no --> E404[404]
  T -- yes --> K{key allowed}
  K -- no --> P{view key allowed}
  P -- yes --> E403[403]
  P -- no --> E404
  K -- error --> E503[503]
  K -- yes, read --> L[narrow in SQL, BatchCheck, fill the page] --> OK[200]
  K -- yes, tree change --> W[lock tenant, read again]
  W -- gone --> E404
  W -- cycle or too deep --> E400
  W -- ok --> S[change rows] --> F{OpenFGA Write}
  F -- fails --> RB[roll back] --> E503
  F -- ok --> C[commit, event] --> OK
```

### TLA+ model
`T3.tla` + `T3.cfg`; model-checked: yes (TLC on Java 25, 2026-12-25; 507 distinct states, no violation).
Variables -> repo: `parent` = the depth 1 rows of `document_item_paths`; `live` = `document_items` with `deleted_at IS NULL`; `tuples` = the item's tuples in OpenFGA; `lock` = the row lock on `tenants`.

Naive model (`Locked = FALSE`) breaks two invariants:
- `NoCycle`: move A into B reads, move B into A reads, both commit: A is in B and B in A, and neither hangs from the root.
- `NothingLiveInsideDeleted`: delete A reads its subtree, move B into A reads and commits, delete commits: B is live inside a deleted folder. A create does the same.

The control: the tenant row lock (`FOR NO KEY UPDATE` in `UnitOfWork.Do`) before the read the change depends on.

| Action | Code unit that makes it atomic | Step |
| --- | --- | --- |
| `Read` | the lock, then the reads and row changes of one transaction | S12, S15, S16 |
| `Write` / `WriteFails` | one OpenFGA Write call | S12, S15 |
| `Commit` / `CommitFails` | the commit of that transaction | S12, S15, S16 |

| Action | Guard and where it lives |
| --- | --- |
| `Read` | lock: `UnitOfWork.Do`. Live, not inside, not too deep: the `if`s of the service's change function, on rows read after the lock |
| `Write` | the change function returned no error: `UnitAccessWriteGuard` |
| `Commit` | the Write succeeded: `UnitAccessWriteGuard` |

| Invariant | Test (name) |
| --- | --- |
| `NoCycle` | `TestIntegrationMovesThatFormACycle` (concurrent, real stores) |
| `NothingLiveInsideDeleted` | `TestIntegrationCreateRacesWithDelete` (concurrent, real stores) |
| `LiveHasTuples` | `TestIntegrationFolderWriteFailureRollsBack` (Write refused); unit tests of the write order |

Rename is left out of the model: one conditional `UPDATE`.

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `ListTopFolders` | `tenant.profile.view` (`tenant`), then `tenant.folder.view` on each | members; each item its owner, or role view | S6, S8 | outsider `404`; another member's folders are not listed |
| `GetFolder` | `tenant.folder.view` (`folder`) | owner, or role view | S6 | member, tenant admin, platform admin: the `404` of an unknown ID |
| ancestors, allowed actions | `tenant.folder.view` on each; `create`, `edit`, `move`, `delete` on the folder | as listed | S10 | a refused ancestor or action is left out |
| `ListFolderChildren` | `tenant.folder.view` (`folder`), then `tenant.folder.view` or `tenant.document.view` on each | owner, or role view | S6, S8 | as `GetFolder`; a refused item is left out |
| `CreateFolder` | `tenant.folder.create` on the `tenant`, or on the parent `folder` | members; owner of the parent | S11 | in another member's folder `404`; with role view only `403` |
| `RenameFolder` | `tenant.folder.edit` (`folder`) | owner, or role edit | S13 | `404`; role view `403` |
| `MoveFolder` | `tenant.folder.move` (`folder`) and `tenant.folder.create` on the destination | owner of both; members for the top level | S14 | not owned folder or destination `404`; role edit `403` |
| `DeleteFolder` | `tenant.folder.delete` (`folder`) | owner, or role edit | S16 | `404`; role view `403` |
| `fga-load` | none: operator command (`docs/permissions-list.md`) | operator | - | - |
| Web pages | none: navigation only | - | S20-S23 | `404` shows "not found" |

Everyone, everywhere: no token `401`; deactivated `401`; removed member, suspended or deleted tenant `404`; OpenFGA down `503`.

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| Seven folder routes | `document_items`, `document_item_paths`, `users`, `tenants` | `501` becomes the real answer | the contract (`proto/` is not touched) | integration tests, gateway e2e |
| `fga-load` | operator | item tuples, one more number in its text | the other tuples; it removes nothing | existing tests, counts updated |
| `AccessTuple` | access writer, admin services | a subject may be an object | tuples of users | existing tests |
| `/v1/platform/...`, sign-in, `ListMyTenants` | admin app, app | none | everything | existing tests |
| `TenantPage` | app | the folder browser replaces the empty body | sign-in, tenant choice and switch | existing tests |

## 5. Risk
- Merge safety: additive. The routes answered `501` before. Rollback: revert; folders made meanwhile stay as rows that nothing shows.
- After pulling: `make -C src/services/go/api fga-load`. Without it the folders that exist answer `404` (closed, not open).
- Authorization: the lists are the first filtered ones, and SQL only narrows. Both reviewers run.
- Concurrency: tree changes of one tenant wait for each other, up to the 3 s of the Write.
- A move counts deleted items inside the folder for the depth limit, because it moves their paths too. Only a tree near level 32 could notice.
- A tuple can stay behind after a failed commit. The design accepts it: an item that does not exist, or a parent with the same owner.
- Old and new builds: no schema or contract change.
- Out of scope: uploading or opening documents (T4), access from custom roles (T7: until then every list narrows to the caller's own items).

## 6. Tests
- Unit: `AuthorizeItem` (every outcome and what is no longer read); the pager (hidden items, page edge, 500 limit, one failed check); the describer; each service (order, refusal, `invalid_move`, both sides of level 32, no event on failure); each mapper function; handlers; input rules; page token; tuples; loader; batch check over HTTP.
- Integration, `make integration-test`: the built `api` and `fga-load`: the seven RPCs, who sees what, deep trees, both races, a refused Write, OpenFGA down, access ended and restored.
- Live, `make live-test`: `ItemRepository` SQL and the index each list uses; `BatchCheck`. `AuthorizeItem` over real stores is in the integration tests.
- Web (Vitest): browse, path, show more, create, rename, move, delete with confirmation, hidden actions, not found, failures.
- E2E through the real entry point: gateway with `curl` for the plan's T3 rows, then the browser as `bob` and `carol`.
- Commands: `scripts/check.sh`, `make -C src/services/go/api integration-test`, `make -C src/services/go/api live-test`.

## Questions answered (only what the parent docs did not)
Defaults chosen here:
- Moving a folder to where it already is succeeds without a write or an event.
- A folder at level 32 can be created and stays empty.
- Names are kept as sent; the app trims them.

## Blockers / Next step
None.
