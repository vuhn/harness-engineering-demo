# Task T4: Feature: tenant list

Feature: platform-admin | Plan row: T4 (steps T4.1-T4.8) | Deployables: api, gateway, admin, proto | Endpoint: `TenantService.ListTenants`, `GetTenant`; `/v1/platform/...`; tenant list page; removal of `SayHello` | Est: 27 h
Status: reviewed (task and authz review Accept in round 2, 2026-12-14); the browser check is left to the user. Approved (user, 2026-12-14) with the greeting removal (after the sign-in checks) and a local commit per step
Parent docs read: requirements AC1-AC4, AC6, AC9, AC16, AC17; system-design "Home page", "Admin and tenant separation", "Authorization", "API contract", "Removing GreetingService"; db-design Q2-Q5; plan T4, "DB design coverage", "Test plan"

## 1. Task
A platform admin sees the tenants, with their status and counts, in the web app. This brings the one authorizer (token, user status, OpenFGA) and the admin layers that later tasks reuse, and removes the demo greeting endpoint.

Done when:
- On the web: `admin` sees the three seed tenants; `alice` sees "not allowed".
- The project check and `make live-test` pass.
- `GET /v1/greeting` is `404`; `SayHello` and `core.proto` are gone.

Baseline (2026-12-14, `main` at `b526ed7`): `scripts/check.sh` passed.

One commit per plan step, each passing the project check. `GetTenant` is served and tested but has no page yet (the detail page is T6.6). AC6 "view with members" is T8.

## 2. Business logic

### Authorizer (T4.1)
`Authorize(ctx, token, permission, object) -> caller ID`, in `usecase/helper`, implemented in `service/helper`.
- S1: verify the token: HS256 only, issuer `knowledge-hub-api`, expiry required, a subject. A missing or refused token: `401`, and nothing else is read.
- S2: read the caller's status by ID (Q2). No user or deactivated: `401`. Database failure: `503`.
- S3: OpenFGA `Check(user:<id>, <permission>, <object>)` on the pinned model, `HIGHER_CONSISTENCY`, 2 s timeout, no cache. Not allowed: `403`. Error or timeout: `503`.
- S4: otherwise return the caller ID. Any path that does not reach S4 is a denial.

### RPCs (T4.3, T4.4)
- S5: the handler reads the bearer token from the `authorization` metadata (scheme `Bearer`, any case; anything else is no token) into the usecase input, then validates the input: `status` empty, `active` or `suspended`; `page_size` 0-100; `tenant_id` a UUID. A failure is `400`, also without a token (AC2 as amended).
- S6: `ListTenants` authorizes `platform.tenant.list` on `platform:main`, before reading the page token or any tenant.
- S7: page size 0 means 50. A malformed page token is `400`.
- S8: read page size + 1 tenants that are not deleted, after the cursor, ordered by `(lower(name), id)`, filtered by status when given (Q3).
- S9: read the member and `tenant_admin` counts of the page's tenants in one query (Q4). No tenant: no query. A tenant with no members counts 0.
- S10: answer the page and, when there was one more row, a token for the next one.
- S11: `GetTenant` authorizes `platform.tenant.view` on `platform:main`, before looking up the tenant.
- S12: read the tenant; unknown or deleted: `404`. Read its counts (Q4) and assistant switch (Q5; no row means off).
- S13: a store failure in S8, S9 or S12 is `503`.

```mermaid
flowchart TD
  A[ListTenants / GetTenant] --> V{input valid}
  V -- no --> E400[400]
  V -- yes --> T{token verifies}
  T -- no --> E401[401]
  T -- yes --> U{user exists and active}
  U -- store down --> E503[503]
  U -- no --> E401
  U -- yes --> C{OpenFGA allows}
  C -- error or timeout --> E503
  C -- no --> E403[403]
  C -- yes --> R[read tenants, counts, switch]
  R -- unknown or deleted id --> E404[404]
  R -- ok --> OK[200]
```

### Start-up (T4.3)
- S14: `api` also needs `FGA_API_URL`, `FGA_API_TOKEN`, `FGA_STORE_ID` and `FGA_MODEL_ID`, and exits naming a missing one. It does not connect at start. `make run` also starts OpenFGA.

### Gateway (T4.2, T4.6)
- S15: the four admin services are registered by `handler/http/admin`; `cmd/gateway` passes that registration into the router, which does not import it. `Authorization` reaches `api`; `401`, `403`, `404`, `409` and `429` pass through; a 5xx stays generic. An RPC that is not built answers `501`.
- S16: `GET /v1/greeting` is no longer registered (`404`). The check that a form POST does not reach a `GET` route moves to an admin route.

### Demo removal (T4.7, T4.8)
- S17: `api` drops `SayHello`: the greeting layers, `infrastructure/mock`, the allow-list authorizer and the mock actor. Health stays. A `SayHello` call answers `UNIMPLEMENTED`.
- S18: delete `core.proto` and its Go and Python stubs, regenerate, add `breaking.ignore: [core/v1/core.proto]` to `buf.yaml` with the reason, record it in `decisions.md`.

### Web app (T4.5)
- S19: a tenants page (`/tenants`, menu item enabled): name, status, tenant admins, members; status filter; next and previous page. Loading, empty, `403` ("You are not allowed to see tenants.") and other errors each show their own state.
- S20: the home page lists the first 50 tenants from the API, with the same states, and links to `/tenants`. `sample.ts`, the totals line and the sample-data notice are removed.
- Unchanged: sign-in, sign-out, a `401` returning to sign-in.

### TLA+ model
`n/a:` a read-only feature. No write, no state transition, no cache or retry. The one rule about order (deny before reading the target) is S6 and S11, asserted by gomock tests in which a denied case has no repository expectation.

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `TenantService.ListTenants`, `GET /v1/platform/tenants` | `platform.tenant.list` (`platform:main`) | `platform_admin` | S1-S3, S6 | no token, bad token, deactivated: 401; `alice`, `bob`: 403; OpenFGA down: 503; no tenant read in any of them |
| `TenantService.GetTenant`, `GET /v1/platform/tenants/{tenant_id}` | `platform.tenant.view` (`platform:main`) | `platform_admin` | S1-S3, S11 | the same; a real and a made-up ID give `alice` the same 403 |
| Caller's status read (Q2) | none: inside the authorizer | the authorizer | S2 | only the verified token's subject is read |
| Other RPCs of the admin services | none yet: not built, no code and no data | nobody can do anything | S15 | gateway `501`; `api` `UNIMPLEMENTED` |
| `/tenants`, home page | none: navigation only; data comes from `ListTenants` | any signed-in user sees the page | S19, S20 | `403` shows "not allowed", no rows |
| Health, `/healthz`, sign-in | unchanged | as today | - | existing tests |

`SayHello` and its exception leave `permissions-list.md` (approved with the plan).

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `ListTenants`, `GetTenant` | `tenants`, `tenant_memberships`, `tenant_features` (read), `users` (status) | new | proto unchanged | `cmd/api` calls, live tests with seeds |
| `api` start-up, `make run` | `cmd/api`, `CLAUDE.md` | needs OpenFGA settings | `API_ADDR`, database, secret | config test |
| `AuthService.SignIn` | gateway, web app | none (same user repository, one method added) | answers and limits | existing tests |
| `/v1/platform/...` | gateway | new | marshaler, body limit, timeout, header rules | gateway e2e |
| `GET /v1/greeting`, `SayHello`, `core.proto` | gateway, `api`, proto | **removed (breaking)** | health, sign-in | `404`, `UNIMPLEMENTED`, `buf breaking` |
| Home page, tenant page, menu | admin app | real data | sign-in, sign-out, other menu items disabled | Vitest, browser |
| `usecase/helper.Authorizer` | `GreeterService` | new signature; the old one is renamed until T4.7 deletes it | - | project check per commit |
| Docs | `permissions-list.md`, `service-contracts.md`, `ARCHITECTURE.md` (system and three services), `decisions.md`, `CLAUDE.md`, `gateway` curl example | describe what exists | - | review |

## 5. Risk
- Merge safety (plan): `api` now needs OpenFGA (`make fga-setup`, `fga-load`, `run`); `SayHello` is removed. Its only clients are the gateway and tests here. Rollback: revert the PR; no migration.
- Authorization: the first real permission checks. Everything later reuses this authorizer, so a gap here is a gap everywhere.
- A token stays usable until it expires (1 hour) unless the user is deactivated or loses the role.
- The list reads are not one transaction: a change between them can show counts from a moment later than the row. Accepted.
- A rename between two pages can move a tenant across the cursor (seen twice or not at all). Accepted.
- Old and new builds: an old web app or gateway still works for sign-in; it has no admin routes to lose.
- Out of scope: members (T8), any tenant change (T6, T7), a tenant detail page (T6), users (T5).

## 6. Tests
- Unit: authorizer (each outcome, order, algorithm other than HS256, expired, no subject, wrong issuer); token verifier; OpenFGA check adapter (request shape, consistency, error); page token (round trip, malformed, NUL, bad ID); list and view services (gomock: denial reads nothing, paging, counts, deleted); mappers, each function; bearer token helper; config; `architecture_test.go` in `api` and `gateway` with a planted violation of the admin rule.
- `cmd/api`: a call to each RPC behind real handlers and services, with test doubles for the stores.
- Integration (`make live-test`): Q2-Q5 against the seeds with paging and filter; the check adapter against a real store (`admin` allowed, `alice` denied); `cmd/api` end to end: sign in, list as `admin`, `403` as `alice`, `503` with OpenFGA unreachable.
- Gateway e2e: one route per admin service; `401`, `403`, `409` mapping; `Authorization` forwarded; form POST refused; greeting `404`.
- Web (Vitest): tenants page (rows, filter, paging, empty, `403`, error), home page, `App.test.tsx`.
- E2E through the real entry point: `make fga-setup fga-load run`, gateway, `npm run dev`; `curl` as `admin` and `alice`, then the browser check.
- Commands: `scripts/check.sh`, `make -C src/services/go/api live-test`.

## Questions answered (only what the parent docs did not)
Defaults chosen here, to confirm at approval:
- The page token is opaque base64 of the last tenant's name and ID, decoded in `service/helper` (the format is the service's own), not in the handler. SQL compares `lower($1)`, so Postgres does the case folding on both sides.
- The authorizer's OpenFGA timeout is 2 s.
- The home page shows the first 50 tenants only.
- `make run` depends on `fga-up`.

## Changed during implementation
- S5 also refuses a `page_token` over 2048 characters with `400`; a token `api` makes stays under it.
- The sentence "Nothing here is implemented yet" in `permissions-list.md` now says what code implements (authz review; no key or rule changed).

## Blockers / Next step
No blockers. Left: the browser check (`admin` sees three tenants, `alice` sees "not allowed"), then push and open the PR. Open nit from the review: the tenants page loses keyboard focus after "Next page". Added after the reviews (tests, not re-reviewed): health still serves, the loading spinner, the "first 50" link; a loading text that never rendered was removed from `TenantList.tsx`.
