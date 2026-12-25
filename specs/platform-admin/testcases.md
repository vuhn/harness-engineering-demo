# Test cases: platform-admin

What to test and what must happen. No results here: each run writes `test-runs/<yyyy-mm-dd>-<n>.md`. A case ID is never reused or renumbered; a dropped case stays, marked `Status: retired (<why>)`.

Expected results come from `requirements.md`, `plan.md`, `system-design.md` (API contract, limits), `db-design.md` (search, order) and `docs/permissions-list.md`. Button and field names in the steps are the ones on screen; where the documents give no exact message, a case asks for its meaning, not its wording.

## Environment
- Start, from a clean checkout, at the repo root (needs Docker, Go, Node >= 22.22):

  ```bash
  make fga-up
  make -C src/services/go/api migrate-up seed fga-setup fga-load
  make -C src/services/go/api run 2>&1 | tee api.log             # terminal 1; api on 127.0.0.1:50051
  (cd src/services/go/gateway && go run ./cmd/gateway)           # terminal 2; REST on 127.0.0.1:8080
  (cd src/services/frontend/admin && npm ci && npm run dev)      # terminal 3
  ```
- `api.log` is not git-ignored: delete it after the run.
- URLs: web app `http://localhost:3000`, API `http://127.0.0.1:8080`, OpenFGA `http://127.0.0.1:8081`.
- Accounts (seed): `admin` platform admin; `alice` tenant admin of Acme (and member of Globex); `bob` member of Acme. The demo password is in the header of `src/services/go/api/seeds/00001_identity.sql`.
- Seed tenants: Acme (`00000002-0000-4000-8000-000000000001`), Globex (`...02`), Initech (`...03`), all active with the assistant on. User IDs are `00000001-0000-4000-8000-0000000000NN` (admin `01`, alice `02`, bob `03`, carol `04`, david `05`).
- Reset: `docker compose -f infra/compose.yaml down -v`, then Start again. **Destroys all local Postgres and OpenFGA data.**

### Shorthand for `api` cases
- `A`, `AL`, `B`: a fresh token of `admin`, `alice`, `bob` from `POST /v1/auth/login {"username","password"}`, sent as `Authorization: Bearer <token>`. Tokens last 1 hour.
- "New user `u`": as `admin`, `POST /v1/platform/users` with a username unique to the case (`tcNNN_u`), display name `TC NNN U` and a 12+ character password made for the run.
- "New tenant `T` with admin `u`": `POST /v1/platform/tenants {"name":"TC NNN","admin_user_id":<u>}`.
- "Check `key` for `u` in `T`": `POST :8081/stores/<FGA_STORE_ID>/check` with `user:<u>`, relation `key`, object `tenant:<T>`, using the key and IDs of the git-ignored `src/services/go/api/.env.local`. No tenant route exists yet, so this is the only way to see a `tenant.*` decision.
- "Nothing changed": the same `GET` as `admin` before and after returns the same body.

### Automated tests
Run with `make -C src/services/go/api live-test`, `make -C src/services/go/api integration-test` and `scripts/check.sh`. Paths below are short for: `it/` = `src/services/go/api/tests/integration/`, `api/` = `src/services/go/api/`, `gw/` = `src/services/go/gateway/cmd/gateway/`, `web/` = `src/services/frontend/admin/src/`. "Partial" means the test proves the rule below the level of the case; the rest is still driven by hand.

## Coverage

| Acceptance criteria | Cases |
| --- | --- |
| AC1 sign-in, limit | TC-001 to TC-008 |
| AC2 token | TC-009 to TC-012 |
| AC3 non-admin refused | TC-013 to TC-016 |
| AC4 key checked, fail closed | TC-017, TC-018 |
| AC5 create tenant | TC-019 to TC-022 |
| AC6 list, view, rename, members | TC-023 to TC-027 |
| AC7 suspend, reactivate | TC-028, TC-029 |
| AC8 delete | TC-030 to TC-032 |
| AC9 assistant switch | TC-033, TC-034 |
| AC10 users | TC-035 to TC-041 |
| AC11 deactivate, reactivate | TC-042, TC-043 |
| AC12 memberships | TC-044 to TC-049 |
| AC13 last tenant admin | TC-050, TC-051 |
| AC14 platform admins | TC-052 to TC-057 |
| AC15 activity log | TC-058 |
| AC16 web app | TC-006, TC-011, TC-016, TC-059 to TC-064 |
| AC17 code structure | TC-065 |

| Permission key | Allow | Deny |
| --- | --- | --- |
| `platform.tenant.create` | TC-019 | TC-013, TC-014 |
| `platform.tenant.list` | TC-023 | TC-013, TC-014 |
| `platform.tenant.view` | TC-025, TC-027 | TC-013, TC-014 |
| `platform.tenant.edit` | TC-026 | TC-013, TC-014 |
| `platform.tenant.suspend` | TC-028 | TC-013, TC-014 |
| `platform.tenant.reactivate` | TC-029 | TC-013, TC-014 |
| `platform.tenant.delete` | TC-030 | TC-013, TC-014 |
| `platform.tenant.assistant.edit` | TC-033 | TC-013, TC-014 |
| `platform.user.create` | TC-035 | TC-013, TC-014 |
| `platform.user.list` | TC-038 | TC-013, TC-014 |
| `platform.user.view` | TC-040 | TC-013, TC-014 |
| `platform.user.edit` | TC-041 | TC-013, TC-014 |
| `platform.user.deactivate` | TC-042 | TC-013, TC-014, TC-054 |
| `platform.user.reactivate` | TC-043 | TC-013, TC-014 |
| `platform.membership.create` | TC-044 | TC-013, TC-014, TC-046 |
| `platform.membership.edit` | TC-047 | TC-013, TC-014, TC-050 |
| `platform.membership.delete` | TC-049 | TC-013, TC-014, TC-050 |
| `platform.admin.grant` | TC-052 | TC-013, TC-014 |
| `platform.admin.revoke` | TC-053 | TC-013, TC-014, TC-054 |

## Cases
Priority: `P0` must pass to release (sign-in, permissions, data loss), `P1` main behaviour, `P2` edges and wording.
Level: `web` (browser), `api` (HTTP or gRPC call), `manual` (a person only; say why).

### Sign-in and tokens

### TC-001: An active user signs in and gets a one-hour token
- Priority: P0 | Level: api | Type: allow | Traces: AC1 | Automated: `it/sign_in_test.go:TestIntegrationSignIn` | Status: active
- Preconditions: seed data.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /v1/auth/login` as `admin` with the demo password | `200`, `access_token`, `expires_in` 3600; no password or hash field |
| 2 | The same with username `ADMIN` | `200` |

- Cleanup: none

### TC-002: A wrong password, an unknown user and a deactivated user get the same refusal
- Priority: P0 | Level: api | Type: deny | Traces: AC1 | Automated: `it/sign_in_test.go:TestIntegrationSignIn` | Status: active
- Preconditions: new user `u`, then deactivated.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Sign in as `alice` with a wrong password | `401` |
| 2 | Sign in as `tc002_nobody` | `401`, body identical to step 1 |
| 3 | Sign in as `u` with its right password | `401`, body identical to step 1 |

- Cleanup: none

### TC-003: A sixth attempt after five failures is rate limited, even with the right password
- Priority: P0 | Level: api | Type: deny | Traces: AC1 | Automated: `it/sign_in_test.go:TestIntegrationSignIn` | Status: active
- Preconditions: new user `u`, with no earlier failures.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Sign in as `u` with a wrong password 5 times | each `401` |
| 2 | Sign in as `u` with the right password | `429`, no token |
| 3 | The same with the username in upper case | `429` |
| 4 | Sign in as `admin` with the demo password | `200`: the limit is per username |

- Cleanup: restart `api` to clear the limit

### TC-004: A client cannot escape the limit by sending its own forwarding header
- Priority: P0 | Level: api | Type: edge | Traces: AC1 | Automated: partial, `gw/sign_in_test.go:TestSignInReachesAPIWithTheClientAddress` | Status: active
- Preconditions: new user `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Fail 5 times as `u`, each with a different `X-Forwarded-For` header | each `401` |
| 2 | Try once more with yet another `X-Forwarded-For` | `429` |

- Cleanup: restart `api`

### TC-005: The sign-in limit lifts after 15 minutes
- Priority: P2 | Level: api | Type: edge | Traces: AC1 | Automated: `api/internal/infrastructure/memory/sign_in_limiter_test.go:TestSignInLimiter` | Status: active
- Preconditions: none; the automated test controls the clock.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run the automated test | a key closed by 5 failures stays closed until they leave the 15-minute window, then opens |

- Cleanup: none

### TC-006: A platform admin signs in and out on the web
- Priority: P0 | Level: web | Type: allow | Traces: AC1, AC16 | Automated: partial, `web/pages/SignInPage.test.tsx` | Status: active
- Preconditions: signed out.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Open `http://localhost:3000/users` | the sign-in page |
| 2 | Enter `admin` and a wrong password, press "Sign in" | stays on sign-in; says the username or password is wrong |
| 3 | Enter the demo password, press "Sign in" | signed in; the menu shows Home, Tenants, Users, Platform admins |
| 4 | Press "Sign out" | the sign-in page |
| 5 | Press the browser's Back button | still the sign-in page; no data shown |

- Cleanup: restart `api`

### TC-007: The web app tells a user who is limited to wait
- Priority: P1 | Level: web | Type: deny | Traces: AC1, AC16 | Automated: no | Status: active
- Preconditions: new user `u`; signed out.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Submit `u` with a wrong password 6 times | five times "wrong username or password", then a message about too many attempts |

- Cleanup: restart `api`

### TC-008: Sign-in refuses bad and oversized input
- Priority: P2 | Level: api | Type: edge | Traces: AC1 | Automated: no | Status: active
- Preconditions: none.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /v1/auth/login` with `{}` | `400`, no token |
| 2 | A body that is not JSON | `400` |
| 3 | A body over 1 MiB | refused (a `4xx`), no token; the gateway keeps serving |

- Cleanup: none

### TC-009: A request without a valid token is refused
- Priority: P0 | Level: api | Type: deny | Traces: AC2 | Automated: partial, `api/cmd/api/write_test.go:TestCreateTenantEndToEnd` | Status: active
- Preconditions: seed data.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /v1/platform/tenants` with no `Authorization` | `401`, no tenant data |
| 2 | With `Bearer abc` | `401` |
| 3 | With `A` and the last character of its signature changed | `401` |

- Cleanup: none

### TC-010: An expired token or one signed another way is refused
- Priority: P0 | Level: api | Type: deny | Traces: AC2 | Automated: `api/internal/infrastructure/jwt/token_verifier_test.go:TestVerifyToken` | Status: active
- Preconditions: none; the test makes expired, never-expiring, `HS512`, unsigned, other-secret and other-issuer tokens.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run the automated test | every one of those tokens is refused |

- Cleanup: none

### TC-011: The web app returns to sign-in when the token stops being accepted
- Priority: P1 | Level: web | Type: deny | Traces: AC2, AC16 | Automated: partial, `web/pages/TenantsPage.test.tsx` | Status: active
- Preconditions: new user `u` made a platform admin and signed in on the web.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | As `admin` (by API) deactivate `u` | `200` |
| 2 | In `u`'s browser, open "Tenants" | the sign-in page; no tenant rows |

- Cleanup: none

### TC-012: A request that is both malformed and unauthenticated gets 400 and reveals nothing
- Priority: P2 | Level: api | Type: edge | Traces: AC2 | Automated: no | Status: active
- Preconditions: none.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /v1/platform/tenants/not-an-id` with no token | `400`, no stored data in the body |

- Cleanup: none

### Who may act

### TC-013: A tenant admin is refused on every platform action
- Priority: P0 | Level: api | Type: deny | Traces: AC3 | Automated: partial, `it/*_test.go` ("a tenant admin is denied") | Status: active
- Preconditions: new user `u`; new tenant `T` with admin `u`. All bodies are valid, or input validation answers `400` first.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | As `AL`: `POST /tenants`, `GET /tenants`, `GET /tenants/{T}`, `GET /tenants/{T}/members` | each `403`, no data |
| 2 | As `AL`: `PATCH /tenants/{T}`, `POST /tenants/{T}:suspend`, `:reactivate`, `:delete`, `PUT /tenants/{T}/assistant` | each `403` |
| 3 | As `AL`: `POST /tenants/{T}/members`, `PATCH` and `DELETE /tenants/{T}/members/{u}` | each `403` |
| 4 | As `AL`: `POST /users`, `GET /users`, `GET /users/{u}`, `PATCH /users/{u}`, `POST /users/{u}:deactivate`, `:reactivate` | each `403`, no data |
| 5 | As `AL`: `PUT /admins/{alice}`, `DELETE /admins/{admin}` | each `403` |
| 6 | As `admin`, read `T`, its members, `u` and the platform admins; count tenants and users | nothing changed |

All paths are under `/v1/platform`. Acme is not used: being its admin must give nothing on the platform.
- Cleanup: none

### TC-014: A plain member is refused on every platform action
- Priority: P0 | Level: api | Type: deny | Traces: AC3 | Automated: partial, `it/*_test.go` ("a member is denied") | Status: active
- Preconditions: as TC-013, own `u` and `T`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Repeat steps 1-6 of TC-013 with `B` | the same results |

- Cleanup: none

### TC-015: A refused caller gets the same answer whether or not the target exists
- Priority: P0 | Level: api | Type: deny | Traces: AC3 | Automated: `it/tenant_test.go:TestIntegrationGetTenant`, `it/platform_admin_test.go:TestIntegrationRevokePlatformAdmin` | Status: active
- Preconditions: seed data.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | As `B`: `GET /v1/platform/tenants/{Acme}`, then the same with a well-formed ID that no tenant has | both `403`, identical bodies |
| 2 | The same pair for `GET /v1/platform/users/{id}` | both `403`, identical bodies |

- Cleanup: none

### TC-016: A tenant admin who signs in to the web app sees "not allowed" and no data
- Priority: P0 | Level: web | Type: deny | Traces: AC3, AC16 | Automated: partial, `web/pages/TenantsPage.test.tsx`, `UsersPage.test.tsx` | Status: active
- Preconditions: signed out; seed data.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Sign in as `alice` | signed in; the home page says they may not see tenants |
| 2 | Open "Tenants" | "not allowed"; no rows, no "New tenant" |
| 3 | Open "Users" | "not allowed"; no rows, no "New user" |
| 4 | Open "Platform admins" | "not allowed"; no rows, no "Make platform admin" |
| 5 | Open `/tenants/<Acme id>` and `/users/<bob id>` | "not allowed"; no names, members or actions |

- Cleanup: sign out

### TC-017: Every platform action is denied when OpenFGA is down
- Priority: P0 | Level: api | Type: deny | Traces: AC4 | Automated: partial, `it/tenant_test.go:TestIntegrationListTenantsFailures` | Status: active
- Preconditions: new tenant `T`; token `A` taken while the stack is up.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `docker compose -f infra/compose.yaml stop openfga` | stopped |
| 2 | As `A`: list tenants, rename `T`, create a user, suspend `T` | each `503` with a generic message (no address or stack) |
| 3 | `make fga-up`, then read `T` and search the username of step 2 | `T` unchanged and active; no such user |

- Cleanup: OpenFGA running again

### TC-018: A failed OpenFGA write saves nothing
- Priority: P0 | Level: api | Type: edge | Traces: AC4, AC5 | Automated: `it/tenant_write_test.go:TestIntegrationWriteFailureRollsBack`, `it/platform_admin_test.go:TestIntegrationPlatformAdminWriteFailureRollsBack` | Status: active
- Preconditions: the test starts an `api` whose OpenFGA answers checks and refuses writes. Not reproducible by hand.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run both automated tests | `503`; no tenant, root item, membership or admin row is left |

- Cleanup: none

### Tenants

### TC-019: A platform admin creates a tenant with its first admin
- Priority: P0 | Level: api | Type: allow | Traces: AC5, AC9 | Automated: `it/tenant_write_test.go:TestIntegrationCreateTenant` | Status: active
- Preconditions: new user `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /v1/platform/tenants` `{"name":"TC 019","admin_user_id":<u>}` as `A` | `200`; status `active`, 1 tenant admin, 1 member |
| 2 | `GET` the tenant | `assistant_enabled` false |
| 3 | `GET` its members | `u`, role `tenant_admin` |
| 4 | Check `tenant.member.invite` for `u` in it | allowed |

- Cleanup: none

### TC-020: A tenant is not created for an unknown or deactivated first admin
- Priority: P1 | Level: api | Type: deny | Traces: AC5 | Automated: `it/tenant_write_test.go:TestIntegrationCreateTenant` | Status: active
- Preconditions: new user `u`, deactivated.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Create `TC 020` with an admin ID no user has | `404` |
| 2 | Create `TC 020` with `u` | `400` |
| 3 | List all tenants | no `TC 020` |

- Cleanup: none

### TC-021: Tenant name limits are enforced on create and rename
- Priority: P2 | Level: api | Type: edge | Traces: AC5, AC6 | Automated: `api/internal/handler/grpc/admin/input_rules_test.go:TestInputRules` | Status: active
- Preconditions: new user `u`; new tenant `T`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Create with name `""`, then 201 characters | each `400` |
| 2 | Create with 200 characters of `é` | `200` |
| 3 | Rename `T` to `""`, then 201 characters | each `400`; name unchanged |

- Cleanup: delete the tenant of step 2

### TC-022: A platform admin creates a tenant on the web
- Priority: P1 | Level: web | Type: allow | Traces: AC5, AC16 | Automated: partial, `web/pages/TenantsPage.test.tsx` | Status: active
- Preconditions: new users `u` (active) and `d` (deactivated); signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Tenants" > "New tenant"; press "Create tenant" with nothing filled | both fields report what is missing; dialog stays |
| 2 | Name `TC 022`; in "First admin" search `d`'s username | `d` is shown as deactivated and cannot be picked |
| 3 | Search `u`, pick it, press "Create tenant" | dialog closes; `TC 022` is listed: Active, 1 tenant admin, 1 member |

- Cleanup: none

### TC-023: A platform admin lists tenants with status and counts
- Priority: P1 | Level: api | Type: allow | Traces: AC6 | Automated: `it/tenant_test.go:TestIntegrationListTenants` | Status: active
- Preconditions: one new tenant kept active, one suspended, one deleted.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /v1/platform/tenants?page_size=100` as `A`, following `next_page_token` | ordered by name ignoring case; the deleted one is absent; counts match each tenant's members |
| 2 | `?status=suspended` | only suspended tenants, the new one among them |
| 3 | `?page_size=2`, walk all pages | each tenant exactly once; last token empty |
| 4 | `?page_size=101`, `?status=deleted`, `?page_token=abc` | each `400` |

- Cleanup: none

### TC-024: The tenant list filters and pages on the web
- Priority: P1 | Level: web | Type: allow | Traces: AC6, AC16 | Automated: partial, `web/pages/TenantsPage.test.tsx` | Status: active
- Preconditions: more than 50 live tenants, at least one of them suspended (create by API); signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Open "Tenants" | 50 rows; "Previous page" disabled |
| 2 | "Next page", then "Previous page" | the rest, then the same first 50 |
| 3 | "Next page", then pick "Suspended" | page one of suspended tenants only |
| 4 | Open "Home" | at most the first 50 tenants, with a way to the full list |

- Cleanup: none

### TC-025: A platform admin views a tenant and its members
- Priority: P1 | Level: api | Type: allow | Traces: AC6 | Automated: `it/tenant_test.go:TestIntegrationGetTenant`, `it/member_test.go:TestIntegrationMembers` | Status: active
- Preconditions: seed data.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET` Acme as `A` | name, status, counts, `created_at`, `assistant_enabled` |
| 2 | `GET` Acme members with `page_size=2`, walk all pages | ordered by username; `david` has role `custom`; nobody who is only in another tenant; no password or hash |
| 3 | `GET` a tenant ID that does not exist, and its members | both `404` |

- Cleanup: none

### TC-026: A platform admin renames a tenant
- Priority: P1 | Level: api | Type: allow | Traces: AC6 | Automated: `it/tenant_write_test.go:TestIntegrationRenameTenant` | Status: active
- Preconditions: new tenant `T`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `PATCH` `T` `{"name":"Acme"}` as `A` | `200`; `T` is named `Acme`; names may repeat |
| 2 | `GET` the seed Acme | unchanged |
| 3 | `PATCH` an unknown tenant ID | `404` |

- Cleanup: rename `T` back to `TC 026`

### TC-027: A platform admin views and renames a tenant on the web
- Priority: P1 | Level: web | Type: allow | Traces: AC6, AC16 | Automated: partial, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `T`; signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Tenants" > click `T` | status, tenant admins, members, created date, AI assistant off |
| 2 | Under "Edit" set the name to `TC 027 renamed`, "Save name" | success message; heading shows the new name |
| 3 | Reload | the new name stays |
| 4 | Open `/tenants/nope` and `/tenants/<unused id>` | "Tenant not found" |

- Cleanup: none

### TC-028: Suspending a tenant denies its tenant permissions and keeps platform actions
- Priority: P0 | Level: api | Type: deny | Traces: AC7 | Automated: `it/tenant_write_test.go:TestIntegrationSuspendReactivateDeleteTenant` | Status: active
- Preconditions: new tenants `T` and `T2`, both with admin `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Check `tenant.profile.view` and `tenant.member.invite` for `u` in `T` | both allowed |
| 2 | `POST` `T:suspend` as `A` | `200`, status `suspended` |
| 3 | Check the same keys in `T`, then in `T2` | denied in `T`; allowed in `T2` |
| 4 | Suspend `T` again | `200`, unchanged |
| 5 | View, rename and list members of `T` as `A` | all `200` |

- Cleanup: none

### TC-029: Reactivating a tenant restores access with no data lost
- Priority: P0 | Level: api | Type: allow | Traces: AC7 | Automated: `it/tenant_write_test.go:TestIntegrationSuspendReactivateDeleteTenant`, `it/tenant_write_test.go:TestIntegrationSuspendReactivateConcurrent` | Status: active
- Preconditions: new tenant `T` with admin `u` and a second member, assistant on, then suspended.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST` `T:reactivate` as `A` | `200`, status `active` |
| 2 | Read `T` and its members | same name, members, roles and switch as before suspension |
| 3 | Check `tenant.profile.view` for `u` | allowed |
| 4 | Reactivate again | `200` |

- Cleanup: none

### TC-030: Deleting a tenant with its exact name removes it from every action
- Priority: P0 | Level: api | Type: allow | Traces: AC8 | Automated: `it/tenant_write_test.go:TestIntegrationSuspendReactivateDeleteTenant` | Status: active
- Preconditions: new tenant `TC 030` with admin `u`; another new tenant `T2` with admin `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST :delete` `{"confirm_name":"TC 030"}` as `A` | `200` |
| 2 | List tenants; view it; list its members; rename, suspend, reactivate, delete again, switch the assistant, add a member | not listed; every call `404` |
| 3 | Check `tenant.profile.view` for `u` there, then in `T2` | denied; allowed |
| 4 | `GET` user `u` | the deleted tenant is not among the memberships; `T2` is |
| 5 | Query Postgres for the tenant and membership rows | rows kept, status `deleted` |

- Cleanup: none

### TC-031: A delete without the exact name changes nothing
- Priority: P0 | Level: api | Type: deny | Traces: AC8 | Automated: partial, `it/tenant_write_test.go:TestIntegrationSuspendReactivateDeleteTenant` | Status: active
- Preconditions: new tenant `TC 031`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `:delete` with `confirm_name` `tc 031`, then `TC 031 ` (trailing space), then `""`, then no body | each `400` |
| 2 | View the tenant | still listed and active |

- Cleanup: none

### TC-032: Suspend, reactivate and delete on the web
- Priority: P0 | Level: web | Type: allow | Traces: AC7, AC8, AC16 | Automated: partial, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `TC 032`; signed in as `admin`, on its page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Suspend tenant", then cancel | asked to confirm; status stays Active |
| 2 | "Suspend tenant", confirm "Suspend" | status Suspended |
| 3 | "Reactivate tenant" | status Active |
| 4 | "Delete tenant"; type `tc 032` | "Delete" stays disabled |
| 5 | Type `TC 032`, press "Delete" | back on the tenant list; `TC 032` is gone |

- Cleanup: none

### TC-033: The assistant switch controls the tool permissions of one tenant only
- Priority: P0 | Level: api | Type: allow | Traces: AC9 | Automated: `it/tenant_write_test.go:TestIntegrationSetTenantAssistant`, `api/openfga/model_integration_test.go:TestIntegrationModelChecks` | Status: active
- Preconditions: new tenants `T` and `T2`, both with admin `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Check `tenant.tool.web_search.use` and `tenant.tool.rest.use` for `u` in `T` | both denied |
| 2 | `PUT T/assistant {"enabled":true}` as `A`; check again | both allowed in `T`; still denied in `T2` |
| 3 | The same `PUT` again | `200` |
| 4 | `{"enabled":false}`; check | both denied; `tenant.profile.view` still allowed |

- Cleanup: none

### TC-034: A platform admin switches the assistant on the web
- Priority: P1 | Level: web | Type: allow | Traces: AC9, AC16 | Automated: partial, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `T`; signed in as `admin`, on its page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Turn "AI assistant" on; reload | stays on |
| 2 | Turn it off; reload | stays off |

- Cleanup: none

### Users

### TC-035: A platform admin creates a user who can sign in, and no answer holds a secret
- Priority: P0 | Level: api | Type: allow | Traces: AC10 | Automated: partial, `it/user_test.go:TestIntegrationCreateUser`, `api/cmd/api/contract_test.go:TestContractResponsesHaveNoSecrets` | Status: active
- Preconditions: none.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /v1/platform/users` `{tc035_u, "TC 035", <password>}` as `A` | `200`; status `active`, `platform_admin` false; no password or hash field |
| 2 | Sign in as `tc035_u` | `200` |
| 3 | `GET` the user, list users, edit its display name | no password or hash in any body |
| 4 | Query `password_hash` of `tc035_u` | starts `$argon2id$`; the password is not stored |
| 5 | Search `api.log` for the password | no hit |

- Cleanup: none

### TC-036: A username already taken in another case is refused, also at once
- Priority: P1 | Level: api | Type: edge | Traces: AC10 | Automated: `it/user_test.go:TestIntegrationCreateUserConcurrent` | Status: active
- Preconditions: new user `tc036_u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Create `TC036_U` | `409`, no user data |
| 2 | Create `tc036_v` twice at the same moment | one `200`, one `409` |

- Cleanup: none

### TC-037: User field limits are enforced
- Priority: P1 | Level: api | Type: edge | Traces: AC10 | Automated: `api/internal/handler/grpc/admin/input_rules_test.go:TestInputRules` | Status: active
- Preconditions: none.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Create with a username of 2, then 65 characters | each `400` |
| 2 | Create with an empty, then a 201-character display name | each `400` |
| 3 | Create with a password of 11, then 129 characters | each `400`; the answer does not echo the password |
| 4 | Create with a username of 3 and a password of 12, then another with a password of 128 | each `200` |

- Cleanup: none

### TC-038: A platform admin lists and searches users
- Priority: P1 | Level: api | Type: allow | Traces: AC10 | Automated: `it/user_test.go:TestIntegrationListUsers` | Status: active
- Preconditions: new users `tc038_a` (display name `Zebra 100%`) and `tc038_b` (display name `Zebra 1000`).

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /users?query=TC038` as `A` | both, ordered by username |
| 2 | `?query=zebra` | both (display name, ignoring case) |
| 3 | `?query=100%25` | `tc038_a` only: `%` is literal |
| 4 | `?query=tc038%5Fa` and `?query=tc0__` | first finds `tc038_a`; second finds none: `_` is literal |
| 5 | `?query=tc038&page_size=1`, walk pages | each once; last token empty |
| 6 | `?platform_admin=true`, then `false&query=tc038` | admins only, `admin` among them; then both new users |

- Cleanup: none

### TC-039: The user list searches, and the create form reports refusals
- Priority: P1 | Level: web | Type: edge | Traces: AC10, AC16 | Automated: partial, `web/pages/UsersPage.test.tsx` | Status: active
- Preconditions: signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Users"; search `tc039_none` | says there are no users |
| 2 | "New user": username `ab`, password of 11 characters | each field states its limit |
| 3 | Username `Alice`, display name `TC 039`, a 12-character password, "Create user" | says the username is taken; dialog keeps what was typed |
| 4 | Change the username to `tc039_u`, "Create user" | the new user's page opens |
| 5 | "All users"; search `TC 039` | `tc039_u` listed |

- Cleanup: none

### TC-040: A user's page shows their tenants, roles and admin flag
- Priority: P1 | Level: web | Type: allow | Traces: AC10, AC8, AC16 | Automated: partial, `it/user_test.go:TestIntegrationGetUser`, `web/pages/UserPage.test.tsx` | Status: active
- Preconditions: new user `u` who is admin of an active tenant, a member of a suspended one and a member of a deleted one; signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Users" > search `u` > click it | username, status Active, created date, no platform admin mark |
| 2 | Read "Tenants" | the active and suspended tenants with their status and `u`'s role; not the deleted one |
| 3 | Open `/users/nope` | "User not found" |

- Cleanup: none

### TC-041: A platform admin changes only a user's display name
- Priority: P1 | Level: api | Type: allow | Traces: AC10 | Automated: `it/user_test.go:TestIntegrationEditUser` | Status: active
- Preconditions: new user `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `PATCH /users/{u}` `{"display_name":"TC 041 renamed"}` as `A` | `200`; new display name |
| 2 | `PATCH` with `display_name` plus `username` and `password` fields | username and password unchanged (`400` is also acceptable); old password still signs in |
| 3 | `PATCH` an unused user ID | `404` |

- Cleanup: none

### TC-042: Deactivating a user denies them on the next request, everywhere
- Priority: P0 | Level: api | Type: deny | Traces: AC11 | Automated: `it/platform_admin_test.go:TestIntegrationDeactivateUser` | Status: active
- Preconditions: new user `u`, a platform admin and the only admin of a new tenant `T`; token `U` of `u`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /v1/platform/tenants` as `U` | `200` |
| 2 | As `A`: `POST /users/{u}:deactivate` | `200`, status `deactivated` (allowed although `u` is `T`'s only admin) |
| 3 | Repeat step 1 with the same `U` | `401` |
| 4 | Sign in as `u` | `401` |
| 5 | Deactivate again | `200` |

- Cleanup: revoke `u`'s platform admin role

### TC-043: Reactivating a user restores sign-in, memberships and role
- Priority: P0 | Level: api | Type: allow | Traces: AC11 | Automated: `it/platform_admin_test.go:TestIntegrationDeactivateUser` | Status: active
- Preconditions: as TC-042 up to step 2, own `u` and `T`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /users/{u}:reactivate` as `A` | `200`, status `active` |
| 2 | Sign in as `u`; list tenants | `200`, `200` |
| 3 | `GET /users/{u}` | still admin of `T` |
| 4 | Reactivate again; reactivate an unused ID | `200`; `404` |

- Cleanup: revoke `u`'s platform admin role

### Memberships

### TC-044: A platform admin adds a member, effective at once and in that tenant only
- Priority: P0 | Level: api | Type: allow | Traces: AC12 | Automated: `it/member_test.go:TestIntegrationMembers` | Status: active
- Preconditions: new users `a` and `u`; new tenants `T` and `T2` with admin `a`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `POST /tenants/{T}/members` `{u,"member"}` as `A` | `200`, role `member` |
| 2 | Check `tenant.profile.view` and `tenant.member.invite` for `u` in `T` | allowed; denied |
| 3 | Check `tenant.profile.view` for `u` in `T2` | denied |

- Cleanup: none

### TC-045: Adding an existing member is refused and never changes their role
- Priority: P0 | Level: api | Type: edge | Traces: AC12 | Automated: `it/member_test.go:TestIntegrationMembers`, `it/member_test.go:TestIntegrationAddMemberConcurrent` | Status: active
- Preconditions: new tenant `T` with `u` as `member`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Add `u` as `tenant_admin` | `409` |
| 2 | Check `tenant.member.invite` for `u`; list members | denied; `u` still `member` |

- Cleanup: none

### TC-046: A custom role, an inactive user and unknown targets are refused
- Priority: P0 | Level: api | Type: deny | Traces: AC12 | Automated: `it/member_test.go:TestIntegrationMembers`, `api/internal/handler/grpc/admin/input_rules_test.go:TestInputRules` | Status: active
- Preconditions: new tenant `T`; new user `d`, deactivated.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Add a user with role `custom`; change `T`'s admin to `custom` | each `400` |
| 2 | Add `d` | `400` |
| 3 | Add an unused user ID; add to an unused tenant ID | each `404` |
| 4 | List members of `T` | unchanged |

- Cleanup: none

### TC-047: Changing a role applies to the next request, also from a custom role
- Priority: P0 | Level: api | Type: allow | Traces: AC12 | Automated: `it/member_test.go:TestIntegrationMembers` | Status: active
- Preconditions: new tenant `T` with `u` as `member`; seed `david` is `custom` in Acme.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `PATCH` `u` to `tenant_admin`; check `tenant.member.invite` | `200`; allowed |
| 2 | `PATCH` `u` to `member`; check `invite` and `profile.view` | `200`; denied; allowed |
| 3 | `PATCH` a user who is not in `T` | `404` |
| 4 | `PATCH` `david` in Acme to `member` | `200`, role `member` |

- Cleanup: Reset, if Acme's seed roles are needed again

### TC-048: A platform admin adds a member and changes their role on the web
- Priority: P1 | Level: web | Type: allow | Traces: AC12, AC16 | Automated: partial, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `T`; new user `u`; signed in as `admin`, on `T`'s page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Under "Add a member" search `u`, keep role member, "Add member" | `u` listed as member; "Members" count is 2 |
| 2 | Add `u` again | says they are already a member |
| 3 | Open the role choice of `u` | only tenant admin and member |
| 4 | Choose tenant admin; reload | tenant admin stays; "Tenant admins" count is 2 |

- Cleanup: none

### TC-049: Removing a member asks first and denies them in that tenant only
- Priority: P0 | Level: web | Type: allow | Traces: AC12, AC16 | Automated: partial, `it/member_test.go:TestIntegrationMembers`, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new user `u`, a member of new tenants `T` and `T2`; signed in as `admin`, on `T`'s page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Remove" on `u`, then cancel | `u` still listed |
| 2 | "Remove" on `u`, confirm | `u` gone; count drops by one |
| 3 | Check `tenant.profile.view` for `u` in `T` and `T2` | denied; allowed |
| 4 | `DELETE` the same membership by API | `404` |

- Cleanup: none

### TC-050: The last tenant admin cannot be removed or demoted
- Priority: P0 | Level: web | Type: deny | Traces: AC13 | Automated: partial, `it/member_test.go:TestIntegrationMembers`, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `T` with one admin `u`; signed in as `admin`, on `T`'s page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Change `u`'s role to member | refused with a message naming the last-admin rule; role stays tenant admin |
| 2 | "Remove" on `u`, confirm | refused with that rule; `u` stays |
| 3 | Add a second admin `v`, deactivate `v`, then demote `u` | refused: a deactivated admin does not count |
| 4 | Demote the deactivated `v` | succeeds |

- Cleanup: none

### TC-051: Two changes at once cannot leave a tenant without an admin
- Priority: P0 | Level: api | Type: edge | Traces: AC13 | Automated: `it/member_test.go:TestIntegrationLastTenantAdminConcurrent` | Status: active
- Preconditions: new tenant with two admins (the test makes its own).

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run the test: two demotions, two removals, a demotion with a removal | each pair: one succeeds, one `409`; one admin remains |

- Cleanup: none

### Platform admins

### TC-052: Granting the role takes effect on the next request
- Priority: P0 | Level: api | Type: allow | Traces: AC14 | Automated: `it/platform_admin_test.go:TestIntegrationGrantPlatformAdmin` | Status: active
- Preconditions: new user `u` with token `U`; new user `d`, deactivated.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `GET /v1/platform/tenants` as `U` | `403` |
| 2 | `PUT /v1/platform/admins/{u}` as `A`; repeat step 1 | `200`, `platform_admin` true; then `200` |
| 3 | `PUT` again | `200` |
| 4 | Grant `d`; grant an unused ID | `400`; `404` |

- Cleanup: revoke `u`

### TC-053: Revoking the role takes effect on the next request
- Priority: P0 | Level: api | Type: allow | Traces: AC14 | Automated: `it/platform_admin_test.go:TestIntegrationRevokePlatformAdmin` | Status: active
- Preconditions: new user `u`, a platform admin, with token `U`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | `DELETE /v1/platform/admins/{u}` as `A` | `200`, `platform_admin` false |
| 2 | `GET /v1/platform/tenants` as `U` | `403` |
| 3 | `DELETE` again; `DELETE` an unused ID | `200`; `404` |

- Cleanup: none

### TC-054: The last active platform admin cannot be revoked or deactivated
- Priority: P0 | Level: api | Type: deny | Traces: AC14 | Automated: `it/platform_admin_test.go:TestIntegrationRevokePlatformAdmin`, `TestIntegrationDeactivateUser` | Status: active
- Preconditions: `admin` is the only active platform admin (check with `GET /users?platform_admin=true`).

| # | Step | Expected result |
| --- | --- | --- |
| 1 | As `A`: `DELETE /admins/{admin}` | `409` with a message naming the rule |
| 2 | As `A`: `POST /users/{admin}:deactivate` | `409` |
| 3 | Grant new user `u`, deactivate `u`, repeat steps 1 and 2 | still `409`: a deactivated admin does not count |
| 4 | List tenants as `A` | `200` |

- Cleanup: revoke `u`

### TC-055: Two changes at once cannot leave the platform without an admin
- Priority: P0 | Level: api | Type: edge | Traces: AC14 | Automated: `it/platform_admin_test.go:TestIntegrationLastPlatformAdminConcurrent`, `TestIntegrationLastPlatformAdminSelfConcurrent` | Status: active
- Preconditions: two platform admins (the test makes its own).

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run both tests: revokes and deactivations of each other, and of oneself, at once | one succeeds, the other is refused; one active admin remains, in Postgres and OpenFGA |

- Cleanup: none

### TC-056: An admin who just lost the right cannot take it back with a request already in flight
- Priority: P0 | Level: api | Type: edge | Traces: AC14, AC11 | Automated: `it/platform_admin_test.go:TestIntegrationLostRightWhileWaiting` | Status: active
- Preconditions: made by the test; needs a held database lock.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run the test | the queued grant or reactivation is refused; nothing changes |

- Cleanup: none

### TC-057: A platform admin grants and revokes on the web, including their own role
- Priority: P0 | Level: web | Type: allow | Traces: AC14, AC16 | Automated: partial, `web/pages/PlatformAdminsPage.test.tsx` | Status: active
- Preconditions: `admin` is the only platform admin; new user `u`; signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Platform admins"; "Revoke" on `admin`, confirm | refused with the last-admin rule; `admin` stays |
| 2 | Under "Add a platform admin" search `u`, "Make platform admin" | `u` listed |
| 3 | "Revoke" on `u`, then cancel; then "Revoke" and confirm | stays; then gone |
| 4 | Grant `u` again; "Revoke" on `admin`, confirm | the page says "not allowed" and offers no change |
| 5 | Sign in as `u`, grant `admin`, revoke `u` | `admin` is the only platform admin again |

- Cleanup: none; if step 5 failed, grant `admin` again as `u`

### Records, web app and code

### TC-058: Each successful change is logged with actor, action, target and tenant, and no secret
- Priority: P1 | Level: manual (a person or agent reads `api.log`) | Type: allow | Traces: AC15 | Automated: partial, `api/internal/infrastructure/slog/activity_recorder_test.go:TestRecord` | Status: active
- Preconditions: a freshly started `api` writing to `api.log`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | By API: create a user, edit it, create a tenant, rename it, switch the assistant, suspend, reactivate, add a member, change the role, remove them, delete the tenant, grant, revoke, deactivate, reactivate | each `200` |
| 2 | Read `api.log` | one activity record per call, with `admin`'s ID as actor, the action, the target ID, and the tenant ID for tenant and membership actions |
| 3 | Make a refused change (`403`, then a `409`) | no activity record for it |
| 4 | Search `api.log` for the passwords used, `$argon2id` and `eyJ` | no hit |

- Cleanup: delete `api.log`

### TC-059: Deactivating and reactivating a user on the web
- Priority: P0 | Level: web | Type: allow | Traces: AC11, AC16 | Automated: partial, `web/pages/UserPage.test.tsx` | Status: active
- Preconditions: new user `u`; `u` signed in in a second browser session; `admin` on `u`'s page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | "Deactivate user", then cancel | status stays Active |
| 2 | "Deactivate user", confirm | status Deactivated; "Reactivate user" offered |
| 3 | In `u`'s session, click any menu item | the sign-in page |
| 4 | "Reactivate user"; sign in as `u` | status Active; sign-in works |

- Cleanup: none

### TC-060: The web app refuses to deactivate the last platform admin
- Priority: P1 | Level: web | Type: deny | Traces: AC14, AC16 | Automated: partial, `web/pages/UserPage.test.tsx` | Status: active
- Preconditions: `admin` is the only active platform admin; signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Open `admin`'s user page, "Deactivate user", confirm | refused with the last-admin rule; still Active and signed in |

- Cleanup: none

### TC-061: The home page shows real tenants and no sample totals
- Priority: P2 | Level: web | Type: edge | Traces: AC6, AC16 | Automated: partial, `web/App.test.tsx` | Status: active
- Preconditions: new tenant `TC 061`; signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Open "Home" | tenants from the API; no user or admin totals |
| 2 | Follow the link to the tenant list | the tenant list opens |

- Cleanup: none

### TC-062: A failed load says so and can be retried
- Priority: P2 | Level: web | Type: edge | Traces: AC16 | Automated: partial, `web/pages/TenantsPage.test.tsx`, `UsersPage.test.tsx` | Status: active
- Preconditions: signed in as `admin`.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Stop the `api` process you started; open "Users" | an error message and "Try again"; not an empty list; still signed in |
| 2 | Start `api`; press "Try again" | the users load |

- Cleanup: `api` running

### TC-063: A change refused by the server leaves the screen as it was
- Priority: P1 | Level: web | Type: edge | Traces: AC16 | Automated: partial, `web/pages/TenantPage.test.tsx` | Status: active
- Preconditions: new tenant `T`; signed in as `admin`, on `T`'s page.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Delete `T` by API as `A` | `200` |
| 2 | Turn "AI assistant" on in the open page | an error is shown; the switch stays off |
| 3 | "Save name" with a new name | an error is shown; the heading keeps the old name |

- Cleanup: none

### TC-064: The web app is usable on a narrow screen and by keyboard
- Priority: P2 | Level: web | Type: edge | Traces: AC16 | Automated: partial, `web/layout/AdminLayout.test.tsx` | Status: active
- Preconditions: signed in as `admin`; window 400 px wide.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Open the "Menu" button by keyboard, go to "Users" | the page opens and the menu closes |
| 2 | Open a user, then a destructive action, press Escape | the confirmation closes with nothing changed |

- Cleanup: none

### TC-065: The architecture test refuses an import of `admin` from outside
- Priority: P2 | Level: api | Type: edge | Traces: AC17 | Automated: `api/architecture_test.go:TestAdminRule`, `src/services/go/gateway/architecture_test.go:TestViolationRejects` | Status: active
- Preconditions: none.

| # | Step | Expected result |
| --- | --- | --- |
| 1 | Run both tests | pass, including their planted violations |
| 2 | Look for `proto/admin/v1` and the `admin/` folders of handler, usecase and service | present |

- Cleanup: none
