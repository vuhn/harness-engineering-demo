# Plan: platform-admin

Base branch: `main`. No task needs an integration branch. Every task keeps it green and running when merged.

Status: approved 2026-12-14. Inputs (all approved 2026-12-14): `requirements.md`, `system-design.md`, `db-design.md`.

## Strategy

### One task is one feature (exception to the planning rules)
**For this feature only** (the user's choice, 2026-12-14; `docs/harness/decisions.md`): a task is one PR that delivers a whole feature through `api`, `gateway` and the web app, so it can be checked on the web. This replaces "one task = one deployable x one endpoint" of `plan-tasks` and `build-task`, and their limits on ticket size and review time. `build-task` must not split or refuse a task for spanning deployables.

What stays, to keep a large PR reviewable:
- One commit per step (`T4.1`, `T4.2`, ...), each passing the project check, in the order written.
- Every step carries its own automated test: an `api` RPC has a call in `cmd/api` and a live test in `tests/integration`, a gateway step a gateway e2e, a web step a Vitest. The web check of the task is on top of these, not instead.
- One contract per task, approved before code, with an access row for every RPC.
- **T6, T7 and T8 are one PR with one contract** (the user's choice, 2026-12-16, to release sooner; `tasks/T6-T8-contract.md`). The commits per step stay.
- `task-reviewer` on every task, and `authz-reviewer` on every task that changes authorization (all of them: T1 changes `permissions-list.md`).
- Each service's skill is loaded before editing it.

### Delivery
- **Additive.** Contracts first (T1). An RPC not built yet answers `UNIMPLEMENTED` (`501` at the gateway).
- **No feature flags.** An admin RPC is live when it merges, behind the authorizer. Sign-in is the one public route, and T3 ships its rate limit with it.
- **Disruptive changes:** from T3 `api` needs a database and a token secret, and the web app needs sign-in and a running stack; from T4 `api` also needs OpenFGA. `make run`, `CLAUDE.md` and the service documents change in those PRs.
- **Removing the demo endpoint** is in T4: gateway, then `api`, then the contract. Gate: sign-in works on the web and the user says go. The temporary breaking-check ignore is dropped in T7, once T4 is on `main`.
- **Rollback:** revert the PR. A revert removes the whole feature. For T2 run `make migrate-down` first: after the revert goose no longer has `00009`.
- **Baseline** before any behavior change: T1 records it.
- **Tests:** the project check runs without Docker, so `cmd/api` tests use test doubles behind the real handlers and services. `make live-test` (from T2) runs them against real Postgres and OpenFGA. A task that changes authorization is not done until both pass, and its web check is done by hand.

## Endpoint inventory
| Deployable | Endpoint / RPC / page / job | New or changed | Task |
| --- | --- | --- | --- |
| api | CLI `fga-setup`, `fga-load` | new | T2 |
| api | `AuthService.SignIn` | new | T3 |
| api | `TenantService` List, Get | new | T4 |
| api | `TenantService` Create, Rename, SetAssistant | new | T6 |
| api | `TenantService` Suspend, Reactivate, Delete | new | T7 |
| api | `TenantService.ListTenantMembers`; `MembershipService` Add, ChangeRole, Remove | new | T8 |
| api | `UserService` List, Get, Create, Edit | new | T5 |
| api | `UserService` Deactivate, Reactivate; `PlatformAdminService` Grant, Revoke | new | T9 |
| api | `GreetingService.SayHello` | removed | T4 |
| gateway | `POST /v1/auth/login` | new | T3 |
| gateway | `/v1/platform/...` (all admin routes, registered once) | new | T4 |
| gateway | `GET /v1/greeting` | removed | T4 |
| admin | sign-in; home and tenant list; users; tenant create and detail; tenant status; members; platform admins and user status | new or changed | T3-T9 |

## Infrastructure / third-party changes
Only the local environment exists; cloud deployment is out of scope.

| Item | Environment | create / update / delete | Notes (safe default so early merge is harmless) | Task |
| --- | --- | --- | --- | --- |
| OpenFGA service, database, store and model | local | create | unused by the server until T4 | T2 |
| Tuples from seed data | local | create | `make fga-load` | T2 |
| `DATABASE_URL`, OpenFGA settings, token secret | local | create | written by `fga-setup` to a git-ignored file | T2 |
| Migration `00009` | local | create | indexes only | T2 |

## Tasks
Status: `todo`, `in progress`, `built`, `done`.

Labels: `infra` is the local environment only (containers, configuration); `proto` is the shared contracts with their generated stubs and tooling; `docs` is standards and documents.

| ID | Status | Deployables | Feature | Description | Est (h) | Depends on | Merge safety (state of base after merge) | E2E check | Rollback |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | done | proto, docs | Layer standard and API contracts | The layer rule and the whole sign-in and admin contract, reviewed at once. | 10 | - | docs, schemas and tooling only | project check; `baseline.md` recorded | revert, with a temporary `breaking.ignore` for the new proto files and `google/protobuf/timestamp.proto` |
| T2 | done | infra, api | Foundation: OpenFGA, database, access data | An operator can set up OpenFGA and load the access data; `api` can reach Postgres and OpenFGA. | 16 | T1 | new commands and indexes; the running server is unchanged | `make seed fga-setup fga-load`, then `make live-test` | `make migrate-down`, then revert |
| T3 | done | api, gateway, admin | Feature: sign-in | A user signs in and out on the web. | 20 | T1, T2 | `api` now needs a database and a secret (`make run`); the web app needs sign-in and a running stack | on the web: sign in as `admin`, try a wrong password, repeat until limited, sign out | revert |
| T4 | done | api, gateway, admin, proto | Feature: tenant list | A platform admin sees the tenants on the web; the demo endpoint is gone. | 27 | T1, T2, T3 | `api` now needs OpenFGA too; `SayHello` is removed | on the web: `admin` sees three tenants; `alice` sees "not allowed" | revert |
| T5 | done | api, admin | Feature: users | A platform admin lists, searches, creates, views and edits users on the web. | 24 | T1, T2, T3, T4 | additive | on the web: create a user, search for them, rename them, then sign in as them | revert |
| T6 | in progress | api, admin | Feature: create and manage a tenant | A platform admin creates and renames a tenant and switches its assistant on the web. | 23 | T2, T4, T5 | additive | on the web: create a tenant with a first admin, rename it, switch the assistant | revert |
| T7 | in progress | api, admin, proto | Feature: suspend and delete a tenant | A platform admin suspends, reactivates and deletes a tenant on the web. | 13.5 | T4, T6 | additive; the temporary breaking-check ignore is dropped | on the web: suspend, reactivate, then delete a tenant by typing its name | revert |
| T8 | in progress | api, admin | Feature: tenant members | A platform admin adds, changes and removes tenant members on the web. | 25 | T4, T6 | additive | on the web: add a member, change the role, remove them; try to remove the last tenant admin | revert |
| T9 | todo | api, admin, docs | Feature: platform admins and user status | A platform admin grants and revokes the role and deactivates and reactivates users on the web. | 23 | T5, T6, T7, T8 | additive | on the web: grant and revoke the role, deactivate a signed-in user, try to revoke the last admin | revert |

Total estimate: 181.5 h. Critical path: T1 -> T2 -> T3 -> T4 -> T5 -> T6 -> T8 -> T9 (168 h). T7 and T8 can run in parallel.

## Task descriptions

"Standard authorization conventions" means: the RPC checks its key from `permissions-list.md` before looking up the target; `401`, `403` and `503` as in the authorizer step (T4.1).

### T1: Layer standard and API contracts
**Summary:** The layer rule and the whole sign-in and admin contract, reviewed at once.

**Context:** Everything later builds on these.

**Check:** project check; `baseline.md` recorded.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T1.1 **Layer standard and API contracts** (proto, docs, layer standard and admin, sign-in contracts, 10 h): Write the admin layer rule, record the baseline, and add the sign-in and admin proto contracts.
- `layer-structure.md` allows `admin/` subfolders with the import rule, and `openfga/` beside `migrations/`; `decisions.md` records the admin separation, `fga-load`, the token in `sessionStorage` and the in-memory sign-in limit.
- The PR brings the approved `permissions-list.md` changes and `specs/platform-admin/` to `main`; `baseline.md` holds the check result, the test list and a `curl` of `/v1/greeting` and `/healthz`.
- `AuthService.SignIn` in `proto/core/v1`: `POST /v1/auth/login` takes a username and password and returns a token and its lifetime.
- `proto/admin/v1` holds `TenantService`, `UserService`, `MembershipService` and `PlatformAdminService` with every route and shape of design "API contract" (AC17).
- No response has a password or hash field (AC10); a request role is `tenant_admin` or `member`, and responses can also say `custom`.
- `generate-proto.sh`, `.agents/generated-paths` and `proto/python/pyproject.toml` cover `admin`; stubs are regenerated; `buf lint`, `buf breaking` and `--check` pass.
- The package-directory exception comment in `buf.yaml`, `decisions.md`, `CLAUDE.md` and `service-contracts.md` name both proto folders.

**Out of scope:** Any server or gateway code (T3 on) and OpenFGA (T2).

### T2: Foundation: OpenFGA, database, access data
**Summary:** An operator can set up OpenFGA and load the access data; `api` can reach Postgres and OpenFGA.

**Context:** Everything `api` needs before its first real request.

**Check:** `make seed fga-setup fga-load`, then `make live-test`.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T2.1 **OpenFGA in the local environment** (infra, local OpenFGA, 3 h): Run OpenFGA beside Postgres in `infra/compose.yaml`.
- Its own `openfga` database in the existing Postgres, created and migrated by one-shot steps, also on an existing volume.
- Published on `127.0.0.1:8081` only, preshared key required, playground off, image version pinned.
- Tuples survive a restart.
- A new root target `make fga-up` starts Postgres, runs the two one-shot steps and starts OpenFGA; `make up` and `db-up` are unchanged.

T2.2 **Permission model and `fga-setup`** (api, CLI `fga-setup`, 4 h): An operator can create the OpenFGA store and write the permission model.
- The model holds `platform` and `tenant` types with every listed key of those types (design "Model"); `check-permissions.sh` passes.
- Live tests: a suspended tenant denies every `tenant.*` key, and the tool keys are denied while the assistant is off (AC7, AC9).
- `make fga-setup` runs `fga-up` first, creates the store if absent and writes the git-ignored env file of design "Configuration"; running it twice is safe.
- A new `make live-test` target runs the live tests.

T2.3 **Indexes for the admin lists** (api, migration `00009`, 2 h): Add the two indexes of the DB design in one migration.
- `00009_platform_admin_indexes.sql` as in `db-design.md` section 9; the migration lint passes.
- Integration index tests cover the tenant list, tenant members and user search with their real `ORDER BY` and keyset; the search case loads enough users and uses a rare term.
- `db-schema.md` lists the indexes.
- The service document says how to recover a failed index build (`db-design.md` section 9).

T2.4 **Postgres adapter and unit of work** (api, Postgres adapter, 4 h): `api` can run a transaction with the named locks.
- The unit of work passes repositories as an argument and takes locks in the order of `db-design.md` section 6.
- A live test shows two writers of one tenant serialize, and the exclusive `access` lock waits for shared holders.
- The server starts as before without a database.

T2.5 **`fga-load`** (api, CLI `fga-load`, 3 h): An operator can load the access data of the database into OpenFGA.
- Adds the `platform` and `tenant` tuples Postgres implies, in batches; reads nothing from OpenFGA and deletes nothing.
- Deleted and suspended tenants get no `active` tuple; `custom` members get `member`.
- Holds the exclusive `access` lock while it works; a second run succeeds and changes nothing.
- The permission list no longer says the OpenFGA commands are not built.

**Out of scope:** Any RPC or web page. Removing stray access tuples.

### T3: Feature: sign-in
**Summary:** A user signs in and out on the web.

**Context:** The first thing that can be clicked. It ships with its rate limit, because it is the one public route.

**Check:** on the web: sign in as `admin`, try a wrong password, repeat until limited, sign out.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T3.1 **Sign-in** (api, `AuthService.SignIn`, 6 h): A user gets a one-hour token for a right username and password.
- An active user with the right password gets a token; unknown user, wrong password and deactivated user get the same `401` (AC1).
- An unknown user costs a password verification too.
- `api` refuses to start without `DATABASE_URL` or a token secret of at least 32 bytes.
- A new `make run` loads the env file that `fga-setup` writes and starts `api`.

T3.2 **Sign-in limits** (api, `AuthService.SignIn` limits, 3 h): Repeated sign-in failures are refused.
- 5 failures in 15 minutes per lower-case username and client address answer `429`; at most 10,000 keys are held (AC1).
- At most 4 passwords are verified at once; more get `429`.

T3.3 **Expose sign-in** (gateway, `POST /v1/auth/login`, 3 h): The gateway serves sign-in.
- `POST /v1/auth/login` reaches `api`; `401` and `429` pass through (AC1).
- A body over 1 MiB is refused.
- REST JSON uses the proto field names (`access_token`, not `accessToken`); added at the T1 contract approval.
- "Not built yet" leaves the sign-in entry of `permissions-list.md`.

T3.4 **Web app API client** (admin, API client and Vite proxy, 3 h): The web app can call the gateway.
- Vite proxies `/v1` to `127.0.0.1:8080`.
- The client sends the token and turns errors into messages.

T3.5 **Sign-in page** (admin, sign-in page, 5 h): A platform admin signs in and out in the web app.
- The token is kept in `sessionStorage`; signing out drops it.
- A `401` returns to sign-in; `429` shows a message (AC16).

**Out of scope:** Admin routes (T4), a server-side logout, CORS, TLS, a rate limit shared between instances.

### T4: Feature: tenant list
**Summary:** A platform admin sees the tenants on the web; the demo endpoint is gone.

**Context:** First admin feature; it brings the authorizer and the admin layers that later tasks reuse.

**Check:** on the web: `admin` sees three tenants; `alice` sees "not allowed".

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T4.1 **The shared authorizer and the admin layers** (api, authorizer, 6 h): One authorizer identifies the caller and checks a permission.
- No, bad or expired token, or a missing or deactivated user: `401`. Check false: `403`. OpenFGA or database failure: `503` (AC2, AC4).
- A token signed with another algorithm is refused.
- `architecture_test.go` enforces the admin import rule, with a planted violation (AC17).

T4.2 **Register the admin routes** (gateway, `/v1/platform/...`, 4 h): The gateway serves the admin routes.
- The four admin services are registered from `handler/http/admin/`, wired by `cmd/gateway`; the router does not import it (AC17).
- The gateway's architecture test enforces that.
- `Authorization` reaches `api`; 5xx messages stay generic.
- A gateway e2e calls one route per admin service and checks the `401`, `403` and `409` mapping.

T4.3 **List tenants** (api, `ListTenants`, 5 h): A platform admin lists tenants with their counts.
- Paged (50 default, 100 at most), ordered by name, without deleted tenants, optionally by status (AC6).
- Each tenant carries its admin and member counts, read in one query for the page.
- Standard authorization conventions apply (AC3, AC4).

T4.4 **View a tenant** (api, `GetTenant`, 3 h): A platform admin views one tenant and its assistant switch.
- Returns the tenant with `assistant_enabled`; no switch row means off (AC6, AC9).
- A deleted or unknown tenant is `404`.
- Standard authorization conventions apply (AC3, AC4).

T4.5 **Tenant list and home** (admin, tenant list page, 5 h): A platform admin sees tenants with their counts, on the tenant and home pages.
- Paged list with status filter; a signed-in non-admin sees "not allowed".
- The home page shows tenants from the API; `sample.ts` and the user and admin totals are removed (design "Home page"). `App.test.tsx` follows.

T4.6 **Stop serving the greeting** (gateway, `GET /v1/greeting`, 1 h): The gateway no longer serves `GET /v1/greeting`.
- Gate: sign-in works through gateway and `api` (`make live-test` and a `curl`), and you say go.
- `GET /v1/greeting` is `404`; its tests and docs rows are removed.
- The check that refuses a form POST to a `GET` route moves to an admin route.

T4.7 **Remove `SayHello` from `api`** (api, `GreetingService.SayHello`, 2 h): The demo RPC, mock data and allow-list are gone.
- The greeting domain and `infrastructure/mock` are deleted; health stays.
- The `SayHello` exception leaves `permissions-list.md`.
- A `cmd/api` call to `SayHello` answers `UNIMPLEMENTED`.

T4.8 **Delete the greeting contract** (proto, delete `core.proto`, 1 h): `core.proto` and its stubs are gone.
- The file and its Go and Python stubs are deleted and regenerated.
- `breaking.ignore` lists `core/v1/core.proto` with the reason, recorded in `decisions.md`.

**Out of scope:** Members (T8), any tenant change (T6, T7).

### T5: Feature: users
**Summary:** A platform admin lists, searches, creates, views and edits users on the web.

**Context:** Users are needed to create tenants and add members.

**Check:** on the web: create a user, search for them, rename them, then sign in as them.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T5.1 **List and search users** (api, `ListUsers`, 6 h): A platform admin lists, searches and filters users.
- Paged by username; `query` matches part of the username or display name, with `%` and `_` taken literally (AC10).
- `platform_admin=true` or `false` filters, alone or with `query`; the true filter is the platform admin list (AC14).
- No password or hash in the answer.
- The search runs as an unnamed statement (`db-design.md` Q8).
- Standard authorization conventions apply (AC3, AC4).

T5.2 **View a user** (api, `GetUser`, 3 h): A platform admin views a user with their memberships.
- Returns the admin flag and each membership with tenant name, status and role; deleted tenants are left out (AC10, AC8).
- Unknown user: `404`.
- Standard authorization conventions apply (AC3, AC4).

T5.3 **Create a user** (api, `CreateUser`, 4 h): A platform admin creates a user with an initial password.
- Username 3-64 characters and unique ignoring case (`409`); display name 1-200; password 12-128 (AC10).
- Stored with argon2id; the password appears in no log or answer.
- An activity event is logged (AC15).
- Standard authorization conventions apply (AC3, AC4).

T5.4 **Edit a user** (api, `EditUser`, 2 h): A platform admin changes a user's display name.
- Only the display name changes, 1-200 characters (AC10).
- Unknown user: `404`. An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T5.5 **User list and search** (admin, user list page, 4 h): A platform admin lists and searches users.
- Paged list with search by username or display name (AC10).
- A signed-in non-admin sees "not allowed"; an empty result says so (AC3, AC16).

T5.6 **Create, view, edit a user** (admin, create and edit user, 5 h): A platform admin creates, views and edits users.
- The view shows tenants and roles; the form enforces the length limits (AC10, AC16).
- A taken username shows the API message and keeps the form (AC10, AC16).

**Out of scope:** Deactivation (T9), password change and reset, username changes.

### T6: Feature: create and manage a tenant
**Summary:** A platform admin creates and renames a tenant and switches its assistant on the web.

**Context:** First writes to OpenFGA, through the shared write helper.

**Check:** on the web: create a tenant with a first admin, rename it, switch the assistant.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T6.1 **Write helper for Postgres and OpenFGA** (api, access write helper, 4 h): A change and its tuples are saved together, or neither when OpenFGA fails.
- Order: locks, save, one `Write` with a short timeout, commit (design "Writes across Postgres and OpenFGA").
- A failed or timed-out `Write` rolls back and answers `503`; repeating a write succeeds.

T6.2 **Create a tenant** (api, `CreateTenant`, 5 h): A platform admin creates a tenant with its first `tenant_admin`.
- Name 1-200 and an existing active user; unknown user `404`, deactivated `400` (AC5).
- Tenant, hidden root with its closure row, membership, `tenant_admin` and `active` tuples: all or nothing.
- The assistant starts off (AC9). An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T6.3 **Rename a tenant** (api, `RenameTenant`, 2 h): A platform admin renames a tenant.
- Name 1-200; names may repeat (AC6).
- Deleted or unknown tenant: `404`.
- An activity event is logged (AC15).
- Standard authorization conventions apply (AC3, AC4).

T6.4 **Switch the AI assistant** (api, `SetTenantAssistant`, 3 h): A platform admin switches the assistant for a tenant.
- Stores the switch with who and when, and writes or removes `assistant_on`; the next check follows it (AC9).
- Repeating succeeds and sends the tuples again. Deleted tenant: `404`. An activity event is logged.
- Other tenants' switches are untouched; a test proves it.
- Standard authorization conventions apply (AC3, AC4).

T6.5 **Create a tenant** (admin, create tenant flow, 4 h): A platform admin creates a tenant and picks its first admin.
- The admin is picked by searching users; deactivated results are disabled using the returned status (AC5).
- A refused create shows the API message and keeps the form; success opens the list (AC16).

T6.6 **Tenant detail** (admin, tenant detail page, 5 h): A platform admin views and renames a tenant and switches its assistant.
- Shows status, member counts and the switch (AC6, AC9).
- Rename and switch work and show the API message when refused; a deleted or unknown tenant shows "not found" (AC16).

**Out of scope:** Creating the first admin's account in the same step, tenant status (T7), members (T8), any AI feature.

### T7: Feature: suspend and delete a tenant
**Summary:** A platform admin suspends, reactivates and deletes a tenant on the web.

**Context:** Builds on the write helper of T6.

**Check:** on the web: suspend, reactivate, then delete a tenant by typing its name.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T7.1 **Suspend a tenant** (api, `SuspendTenant`, 3 h): A platform admin suspends a tenant.
- Status `suspended` and the `active` tuple removed: every `tenant.*` check is denied; platform actions still work (AC7).
- Suspending again succeeds and sends the tuple delete again. An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T7.2 **Reactivate a tenant** (api, `ReactivateTenant`, 2 h): A platform admin reactivates a suspended tenant.
- Status `active`, the tuple restored, all data as before (AC7).
- Repeating succeeds. Deleted tenant: `404`. An activity event is logged (AC15).
- Standard authorization conventions apply (AC3, AC4).

T7.3 **Delete a tenant** (api, `DeleteTenant`, 4 h): A platform admin soft-deletes a tenant.
- `confirm_name` must equal the name exactly, else `400` (AC8).
- Status `deleted`, `active` tuple removed: not listed, `404` to platform actions, every `tenant.*` check denied; no row removed.
- An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T7.4 **Suspend, reactivate, delete** (admin, tenant status actions, 4 h): A platform admin suspends, reactivates or deletes a tenant.
- Each destructive action asks for confirmation; delete needs the typed name (AC8, AC16).
- The status shown follows each action, and a deleted tenant leaves the list (AC7, AC8).

T7.5 **Drop the temporary ignore** (proto, `buf.yaml`, 0.5 h): The breaking check covers everything again.
- The `breaking.ignore` entry is removed and `buf breaking` passes.
- Its note in `decisions.md` says the exception is closed.

**Out of scope:** Restoring or purging a deleted tenant; tenant-side routes, which do not exist yet.

### T8: Feature: tenant members
**Summary:** A platform admin adds, changes and removes tenant members on the web.

**Context:** Uses the user search of T5 and the write helper of T6.

**Check:** on the web: add a member, change the role, remove them; try to remove the last tenant admin.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T8.1 **List a tenant's members** (api, `ListTenantMembers`, 3 h): A platform admin lists the members of a tenant.
- Paged, ordered by username, with each member's role (`custom` included) and user status (AC6).
- A deleted or unknown tenant is `404`.
- Members of another tenant never appear; a test proves it.
- Standard authorization conventions apply (AC3, AC4).

T8.2 **Add a member** (api, `AddMember`, 4 h): A platform admin adds an existing user to a tenant.
- Active user as `tenant_admin` or `member`; `custom` is `400`, deactivated user `400`, unknown user or tenant `404` (AC12).
- An existing member is `409` and nothing is written.
- Effective on the next check. An activity event is logged.
- Another tenant's memberships and tuples are untouched; a test proves it.
- Standard authorization conventions apply (AC3, AC4).

T8.3 **Change a member's role** (api, `ChangeMemberRole`, 5 h): A platform admin changes a member between `tenant_admin` and `member`.
- Also from `custom`; the custom role reference is cleared and exactly the wanted tuple remains (AC12).
- Demoting the last active `tenant_admin` is `409` with a clear message, also under two concurrent requests (AC13).
- Not a member: `404`. An activity event is logged.
- The user's role in another tenant is untouched; a test proves it.
- Standard authorization conventions apply (AC3, AC4).

T8.4 **Remove a member** (api, `RemoveMember`, 4 h): A platform admin removes a user from a tenant.
- Membership and both tuples removed; denied on the next check (AC12).
- Removing the last active `tenant_admin` is `409`, also concurrently with a demotion (AC13).
- No membership: the tuple deletes are still sent, then `404`. An activity event is logged.
- The user's other memberships are untouched; a test proves it.
- Standard authorization conventions apply (AC3, AC4).

T8.5 **List and add members** (admin, member list and add, 5 h): A platform admin sees a tenant's members and adds one.
- Paged list with each role, `custom` included (AC6).
- A user is picked by search and added as `tenant_admin` or `member`; "already a member" is shown (AC12, AC16).

T8.6 **Change a role** (admin, change a member's role, 2 h): A platform admin changes a member's role.
- Only `tenant_admin` and `member` can be chosen (AC12).
- The last-admin error is shown and the old role stays (AC13).

T8.7 **Remove a member** (admin, remove a member, 2 h): A platform admin removes a member.
- Removal asks for confirmation (AC16).
- The last-admin error is shown and the member stays (AC13).

**Out of scope:** Custom roles; deleting a user.

### T9: Feature: platform admins and user status
**Summary:** A platform admin grants and revokes the role and deactivates and reactivates users on the web.

**Context:** The last feature; it closes the documents.

**Check:** on the web: grant and revoke the role, deactivate a signed-in user, try to revoke the last admin.

**Requirements & Acceptance Criteria** (one commit per step, in this order):

T9.1 **Grant platform admin** (api, `GrantPlatformAdmin`, 3 h): A platform admin makes an active user a platform admin.
- Row and `platform_admin` tuple written; repeating succeeds (AC14).
- Unknown user `404`, deactivated `400`. An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T9.2 **Revoke platform admin** (api, `RevokePlatformAdmin`, 5 h): A platform admin revokes the role.
- Denied on the next request; a user who is not an admin still gets the tuple delete and `200` (AC14).
- Revoking the last active admin, oneself included, is `409`, also under two concurrent requests.
- An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T9.3 **Deactivate a user** (api, `DeactivateUser`, 4 h): A platform admin deactivates a user.
- The user's next request and sign-in are `401` everywhere; no tuple changes (AC11).
- The last active platform admin cannot be deactivated, also concurrently with a revoke (AC14).
- A tenant's last `tenant_admin` can be deactivated. Repeating succeeds. An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T9.4 **Reactivate a user** (api, `ReactivateUser`, 2 h): A platform admin reactivates a user.
- Sign-in and earlier memberships work again (AC11).
- Repeating succeeds. Unknown user: `404`. An activity event is logged.
- Standard authorization conventions apply (AC3, AC4).

T9.5 **Deactivate, reactivate** (admin, user status actions, 3 h): A platform admin deactivates or reactivates a user.
- Deactivation asks for confirmation; the status shown follows each action (AC11, AC16).
- The last-admin error is shown and the user stays active (AC14).

T9.6 **Platform admins** (admin, platform admins page, 4 h): A platform admin grants and revokes the role.
- Lists admins and grants to a searched user; deactivated results are disabled using the returned status (AC14).
- Revoking asks for confirmation; the last-admin error is shown (AC14, AC16).

T9.7 **Reconcile the docs** (docs, feature docs, 2 h): The system documents describe what was built.
- `ARCHITECTURE.md` status line and sections 4, 5, 12, 13; the three service documents; `CLAUDE.md` intro.
- `permissions-list.md` no longer says nothing is implemented.

**Out of scope:** Password reset; any role other than `platform_admin`.

## DB design coverage
No table or column changes. One environment (local): apply with `make migrate-up`, verify with `make migrate-status` and `make db-test`, roll back with `make migrate-down`. No restore point is needed for index-only changes on demo data.

| db-design item | Task | Proof |
| --- | --- | --- |
| `tenants_name_idx`, `users_search_trgm_idx` (`00009`) | T2 | index tests for the tenant list, tenant members (Q6) and user search, with the real queries |
| Down migration, migration lint | T2 | `migrate-down` and `up`; `check-migrations.sh` |
| Old build on the new schema | T2 | indexes change no result |
| Failed `CONCURRENTLY` build | T2 | recovery steps in the service document: drop what exists, run `up` again, never `down` |
| Lock order and advisory keys | T2, T6 | live concurrency tests |
| Queries Q1, Q2 | T3, T4 | live tests |
| Queries Q3, Q4, Q5 | T4 | live tests with paging |
| Queries Q7-Q10, unnamed statement for Q8 | T5, T9 | live test of each filter combination |
| Query Q6 | T8 | live test with paging |
| Last-`tenant_admin` rule (Q11) | T8 | concurrent live tests |
| Last-platform-admin rule, active only (Q12) | T9 | concurrent live test; a deactivated admin does not count |
| Query Q13 (`fga-load` reads) | T2 | live test with more than one batch |
| Writes Q14, Q15: input limits, soft delete, hidden root, assistant upsert | T5-T9 | live tests per RPC |
| Data separation by `tenant_id` | T6, T8 | tests that a second tenant's rows are untouched |
| Checklist: nothing breaks, no N+1, lists bounded | T2, T4, T5 | lint; one query per page for counts |
| `db-schema.md`; seeds unchanged | T2 | review; `make seed fga-load` |
| `force-allow-breaking` | none | - |

## Merge sequence walk
| After | State of `main` |
| --- | --- |
| T1 | New schemas and stubs; services behave as before. |
| T2 | OpenFGA, two operator commands and two indexes exist; the server is unchanged. |
| T3 | Sign-in works on the web. `SayHello` still works. |
| T4 | The web shows real tenants; unbuilt admin routes answer `501`; the demo endpoint is gone. |
| T5 | Users can be managed, except their status. |
| T6 | Tenants can be created, renamed and switched. |
| T7 | Tenants can be suspended and deleted; the breaking check is whole again. |
| T8 | Memberships can be managed. |
| T9 | All of PA1-PA7 and PA9. |

## Release order
Local only. After pulling T3 or later:

```bash
make up fga-up                                  # repo root
make -C src/services/go/api migrate-up seed fga-setup fga-load
make -C src/services/go/api run
(cd src/services/go/gateway && go run ./cmd/gateway)
(cd src/services/frontend/admin && npm run dev)
```

After a change to the model, run `make fga-setup` again.

## Test plan
| Step (exact actions) | Actor | Acceptance criteria | Expected result | Gates which task | Real result |
| --- | --- | --- | --- | --- | --- |
| Sign in with right, wrong, unknown, deactivated; repeat failures | anyone | AC1 | token; same `401`; `429` | T3 | |
| Call with no, expired, and deactivated user's token | anyone | AC2 | `401` (`400` if also malformed) | T4 | |
| Every admin route as `alice` (tenant admin) and `bob` (member), with real and made-up ids | tenant user | AC3 | `403`, nothing changes (X20) | T4-T9 | |
| Stop OpenFGA, call an admin route | `admin` | AC4 | `503`, nothing changes | T4, T6 | |
| Create a tenant; force an OpenFGA failure | `admin` | AC5 | all or nothing | T6 | |
| List, view, rename, list members | `admin` | AC6 | as written | T4, T6, T8 | |
| Suspend, check tenant keys, reactivate | `admin` | AC7 | denied, then allowed | T7 | |
| Delete with a wrong then right name | `admin` | AC8 | `400`, then gone | T7 | |
| New tenant's tool keys; switch on and off | `admin` | AC9 | denied, allowed, denied | T2, T6 | |
| Create, search, view, edit users | `admin` | AC10 | no hash anywhere | T5 | |
| Deactivate a user with a live token, reactivate | `admin` | AC11 | next request `401` (X22) | T9 | |
| Add, change, remove members, including a custom one | `admin` | AC12 | next check follows | T8 | |
| Remove and demote the last tenant admin, twice at once | `admin` | AC13 | `409` (X23) | T8 | |
| Revoke and deactivate the last admin, twice at once | `admin` | AC14 | `409`, one admin remains | T9 | |
| Read the logs after each change | `admin` | AC15 | actor, action, target, tenant; no secrets | T5-T9 | |
| Every action in the web app | `admin` | AC16 | works, confirms destructive ones | T3-T9 | |
| Import an `admin` package from shared code | developer | AC17 | architecture test fails | T4 | |

## Risks
- **Large PRs** (13.5 to 27 h each, up to three services): review is harder and a missed check is easier to hide. Mitigation: a commit per step, both reviewers, an access row per RPC.
- **All or nothing:** one problem holds up a whole feature.
- **Late web feedback:** nothing to click until T3.
- **Extra access after a failed commit** (design table): a leftover `platform_admin` tuple is full platform access until someone revokes it; no command finds it.
- **The admin knows every initial password** and users cannot change it (accepted for a local demo).
- **No CI:** `make live-test` is run by hand, so a skipped run goes unnoticed. Each task contract lists its result.
