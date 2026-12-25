# Task T2: Skeleton

Feature: documents-management | Plan row: T2 (steps T2.1-T2.5) | Deployables: proto, api, gateway, app, docs | Endpoint: `TenantService.ListMyTenants`, `GET /v1/tenants`; all tenant routes registered; sign-in and tenant choice pages | Est: 1.5 h
Status: approved (user, 2026-12-25), with a local commit per step once both reviews accept
Parent docs read: requirements AC 1-5, 21-25, 28; system-design "Authorization", "API contract", "The tenant web app", "Docs to update"; db-design n/a (skipped); plan T2, "Strategy", "Test plan"

## 1. Task
A tenant user signs in to a new web app and picks one of their tenants. The same PR puts in place what T3 to T7 fill in: the listed permissions, the access model, the whole REST and gRPC contract, and the authorizer for requests inside a tenant.

Done when:
- on the web (`http://localhost:3001`), `alice` sees Acme and Globex only, opens one and switches to the other;
- every other new route answers `501`, and the admin app is unchanged;
- the project check, `make integration-test` and `make live-test` pass.

Baseline (2026-12-25, `main` at `c07c65f`): project check and `make integration-test` passed. `baseline.md` records them with the test list, as the first change.

One commit per plan step, each passing the project check. Spanning several deployables is the plan's approved exception.

## 2. Business logic

### Permissions and access model (T2.1)
- S1: `docs/permissions-list.md` changes first, exactly as system-design "Changes to `docs/permissions-list.md`": five `tenant.role.*` keys for `tenant_admin`; the additions to `tenant.member.edit` and `tenant.document.comment.delete`; the sections "Own tenants" and lists inside a tenant; the second-check rule; `demo-load` (marked as not built until T4); "not listed yet" goes away.
- S2: `openfga/model.fga` gets `role`, `folder`, `document` and the `tenant` additions of design "Model". Existing relations and `platform` keep their definitions. The model test compares list and model for `platform` (19 keys), `tenant` (13), `folder` (6) and `document` (7).

### Contract (T2.2)
- S3: new files in `proto/core/v1`: `tenant`, `member`, `role`, `folder`, `document`, `upload`, `comment`, one service each, with the routes, shapes and keys of design "API contract". Only additions, so `buf breaking` passes. Shapes the design leaves open:
  - `kind`, `access`, `role` and `disposition` are strings, as in the admin contract. `access` is `""` when not set.
  - `size_bytes` is `int32`: the limit is 20 MB, and an `int64` would reach the browser as a JSON string.
  - `metadata` and the upload's form `fields` are string maps.
  - `Item`, `ItemAncestor` and `UserRef` are in `folder.proto`, imported by `document` and `comment`.
  - `EditRole` replaces all three fields; `access` is required.
  - Limits nobody had set: a role description has at most 500 characters, a search `query` 255.
- S4: `docs/service-contracts.md` gets the services, routes and the six new error codes, marked with the task that first returns them. The Go errors are added by those tasks.

### Tenant authorizer (T2.3)
A new `usecase/helper` interface beside `Authorizer`, implemented in `service/helper`. `Authorizer` and every admin operation stay as they are.

`AuthorizeTenant(ctx, token, tenantID, permission) -> caller ID`, for a key checked on the tenant:
- S5: verify the token. Missing or refused: `401`, nothing else is read.
- S6: read the caller's status. Unknown or deactivated: `401`. Store failure: `503`.
- S7: read the tenant from Postgres. Unknown, deleted or suspended: `404`, and OpenFGA is not asked. Store failure: `503`.
- S8: `Check(user, permission, tenant:<id>)`. Error or timeout: `503`. Allowed: return the caller ID; this is the only path that allows.
- S9: refused: `Check(user, tenant.profile.view, tenant:<id>)`. Allowed: `403`. Refused: `404`. Error: `503`. When the refused key was `tenant.profile.view` itself: `404` without a second check.

`Identify(ctx, token) -> caller ID` is S5 and S6 only. It is a separate interface, so an operation that gets the authorizer cannot call it. An architecture test, with a planted violation, fails when anything but the own-tenants operation uses it.

Not here: folder and document keys (T3), and the second check at the moment a role change takes effect (T7).

### `ListMyTenants` (T2.3)
- S10: the handler reads the bearer token and validates `page_size` (0 to 100) and `page_token` (at most 2048 characters): `400`, also without a token, as in the admin lists.
- S11: `Identify` (S5, S6). OpenFGA is not used.
- S12: page size 0 means 50. A malformed page token: `400`.
- S13: one query reads page size + 1 rows of the **caller's** memberships whose tenant is `active`, after the cursor, ordered by `(lower(name), id)`. The user ID comes from the token only; the request has no user field. Store failure: `503`.
- S14: answer `id`, `name`, `role` (`tenant_admin`, `member` or `custom`) and a token when there is a next page. No tenant: an empty list.

```mermaid
flowchart TD
  L[ListMyTenants] --> V{input valid}
  V -- no --> E400[400]
  V -- yes --> I{token and active user}
  I -- no --> E401[401]
  I -- store down --> E503[503]
  I -- yes --> Q[own active tenants] --> OK[200]

  A[AuthorizeTenant, used from T3] --> I2{token and active user}
  I2 -- no --> E401
  I2 -- yes --> T{tenant active}
  T -- no --> E404[404]
  T -- yes --> K{key allowed}
  K -- yes --> C[caller ID]
  K -- no --> P{may view the tenant}
  P -- yes --> E403[403]
  P -- no --> E404
  K -- error --> E503
  P -- error --> E503
```

### Gateway (T2.4)
- S15: the seven services are registered in `handler/http/router.go`. `api` serves only `TenantService`, so the others answer `501`. Headers, limits and error mapping are unchanged.

### Web app (T2.5)
- S16: `src/services/frontend/app`, same stack and rules as the admin app, port 3001, `/v1` proxied to the gateway. No code is shared with the admin app.
- S17: `/login`: sign-in as in the admin app. Signing out, or a `401` on a request that carried the token, drops the token and shows sign-in.
- S18: `/`: the caller's tenants with their role, each a link. No tenant: a message that says to ask an administrator. A failure shows a message and "Try again".
- S19: `/tenants/:tenantId`: the tenant's name, a switch to the other tenants (it changes the address) and an empty page body. An address that is not in the caller's list shows "not found" with a link to `/`.
- S20: the app reads every page of the list (100 per call), so the switch is complete.
- S21: `scripts/check.sh` checks the new app too. Docs as listed in the plan, T2.1 and T2.5.

### TLA+ model
`n/a:` nothing here writes, changes state, caches or retries. The order that matters (deny before reading more) is asserted by gomock tests in which a denied case has no further call.

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `ListMyTenants`, `GET /v1/tenants` | none: rule "Own tenants" (added by S1, approved with the design) | any active signed-in user; only their own memberships in active tenants | S11, S13 | no token, bad token, deactivated: `401`; another user's, a suspended and a deleted tenant are not listed |
| `AuthorizeTenant` (no RPC uses it yet) | the key passed in (`tenant`), then `tenant.profile.view` | as the list says, in an active tenant | S5-S9 | unit: each refusal; live: outsider and platform admin `404`, member without the key `403`, suspended `404`, OpenFGA down `503` |
| Tenant status read (S7) | none: inside the authorizer | the authorizer | S7 | only the status is used; the answer is the same `404` |
| Other new RPCs | none yet: no code and no data | nobody can do anything | S15 | gateway `501`, `api` `UNIMPLEMENTED` |
| New model relations | the listed folder, document and role keys | owner, role view, role edit, comment author | S2 | live model test, below |
| Web pages | none: navigation only | - | S17-S19 | `401` returns to sign-in; unknown tenant shows "not found" |

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `GET /v1/tenants` | `users`, `tenant_memberships`, `tenants` (read) | new | - | integration test, gateway e2e, web check |
| Other `/v1/tenants/...` routes | gateway | new, `501` | - | gateway e2e: one route per service |
| `/v1/platform/...`, sign-in, `/healthz` | gateway, admin app | none | everything | existing tests; admin app's main flows by hand |
| `openfga/model.fga` | `fga-setup`, `api` | new types and relations | what every existing key allows | existing model cases unchanged; `make fga-setup` needed after pulling |
| `fga-load`, `Authorizer` | operator, admin services | none | behavior | existing tests |
| `gateway.TenantRepository` | admin services | one method added | existing methods | mocks regenerated, project check |
| `scripts/check.sh` | every developer | also installs and checks the new app | existing steps | run |

## 5. Risk
- Merge safety: additive. A running `api` keeps the model it is pinned to; no data changes and no migration. Rollback: revert, `make fga-setup`.
- Authorization: T3 to T7 all rely on S5 to S9 and on the model, so a gap here spreads. Both reviewers run.
- The model lets a custom role grant access, but nothing writes role levels or folder tuples until T3, T4 and T7. A stray tuple in a developer's store would have no effect: no RPC reads content.
- While OpenFGA is down a hidden tenant answers `503` and an unknown one `404` (accepted in the design).
- A tenant suspended or renamed between two pages can be missed or repeated. Accepted, as in the admin lists.
- Old and new builds: only new routes. An old `api` answers `501` for `GET /v1/tenants`.
- Out of scope: any folder, document, role or member operation; a tenant admin's rights in the app; returning to the asked address after sign-in.

## 6. Tests
- Unit: tenant authorizer (every outcome and its order; no call after a refusal); own-tenants service (paging, bad token, store failure, denial reads nothing); each mapper function; handler; list against model; contract routes in `cmd/api/contract_test.go`; the `Identify` rule with a planted violation.
- Integration, `make integration-test`: `ListMyTenants` through the built `api`: a member of two tenants, two pages, no membership, suspended and deleted tenants left out, no token, deactivated, OpenFGA unreachable (still answers).
- Live, `make live-test`:
  - the query (order, cursor, only active, only the caller's) and its use of `tenant_memberships_user_idx`;
  - the tenant authorizer against a real OpenFGA and Postgres;
  - the model: owner, inherited owner, role view, role edit, plain member, `tenant_admin`, platform admin, former member who still holds a role, suspended tenant, comment author with and without view, item of another tenant;
  - level 32 with `Check` and `BatchCheck`.
- Gateway e2e: one route per new service, `501`, `401` passed through, `Authorization` forwarded.
- Web (Vitest): sign-in and refusal, `401` returns to sign-in, tenant list, several pages, none, failure and retry, switch changes the address, unknown tenant.
- E2E through the real entry point: `make fga-setup fga-load run`, gateway, `npm run dev`; `curl` for the plan's `GET /v1/tenants` row, then the browser check as `alice`.
- Commands: `scripts/check.sh`, `make -C src/services/go/api integration-test`, `make -C src/services/go/api live-test`.

## Questions answered (only what the parent docs did not)
Defaults chosen here, to confirm at approval:
- The shapes under S3.
- `Identify` is a separate interface, not a method of the tenant authorizer (design: "a separate method").
- A user with one tenant still sees the tenant choice.
- After sign-in the app always opens the tenant choice.

## Changed during implementation
- **OpenFGA server settings** (S2; `infra/compose.yaml` and the integration test container), found by the depth test. The design's trial with single checks did not show either fault:
  - `OPENFGA_RESOLVE_NODE_LIMIT=40`. With the default of 25, some checks below level 25 fail with "resolution depth exceeded", also for tuples written as in production.
  - `OPENFGA_MAX_CONCURRENT_CHECKS_PER_BATCH_CHECK=10`. With the default of 50, 9 of 720 batches of 50 ran into the server's 3 s deadline. With 10, none of 720 did, and the slowest took 0.56 s.
  - Any other OpenFGA server needs both. Without them checks fail closed (`503`); nobody gets extra access.
  - `make fga-up` (part of `fga-setup` and `run`) recreates the local container; its data is in Postgres.

## Blockers / Next step
Built and approved by the user (2026-12-25); the PR is open. `task-reviewer` and `authz-reviewer` accepted in round 2; round 1 found only missing tests. The rollback was not tried.

For T3: its handlers must check that `tenant_id` is a UUID (the tenant authorizer relies on it), and no test sees an operation that calls no authorizer at all, so the reviewer must.
