# Requirements: platform-admin

## Problem
Knowledge Hub cannot be administered. Nobody can create a tenant, a user or a membership except with seed data, and `api` has no real caller identity: it stamps a fixed mock actor on every request.

## Outcome
A platform admin signs in to the admin web app and runs the whole system (PA1-PA7, PA9 in `docs/features-list.md`). `api` identifies the caller and checks a listed permission on every action.

## Scope
- In:
  - Login: username and password, a 1-hour JWT, no refresh token (`docs/ARCHITECTURE.md` section 4). Login is rate limited.
  - OpenFGA in the local environment, with the platform and tenant-level part of the model, and tuples for the seed data.
  - PA1 tenants: create, list, view, rename. PA2 suspend and reactivate. PA3 soft delete.
  - PA4 users: create, list, search, view, edit. PA5 deactivate and reactivate.
  - PA6 memberships: add an existing user, change role, remove. PA7 grant and revoke `platform_admin`.
  - PA9: store the assistant switch per tenant and deny AI tool permissions while it is off.
  - `api` RPCs, `gateway` REST routes under `/v1/platform/...` and login, admin web app screens.
  - Admin endpoints kept apart from tenant endpoints: their own proto schemas in `proto/admin/v1`, and their handlers and services in `admin/` subfolders. Infrastructure, helpers and common code are shared.
  - Removing the demo `SayHello` endpoint and its mock allow-list, as `docs/permissions-list.md` requires once login exists.
- Out (and CLAUDE.md non-goals checked; CLAUDE.md lists none yet):
  - Tenant-side features (A1-A10, P10, AI1-AI11), custom roles, folders and documents.
  - Password change or reset, refresh tokens, logout on the server, email, invitations.
  - Restore of a deleted tenant, purge of its content, `tenant.deleted` events.
  - A log platform, an activity viewer, cloud (AWS) deployment.

## Acceptance criteria
Each is verifiable (a test, a permission outcome, a manual step).

Sign-in and authorization
1. An active user with the right password gets a token. A wrong password, an unknown user and a deactivated user get the same `401`. Repeated failures are rate limited.
2. A request without a valid, unexpired token gets `401` (`400` if it is also malformed, because input is validated first; amended at design approval, 2026-12-14). A deactivated user's token gets `401` on the next request.
3. A signed-in user who is not a platform admin (tenant admin or member) gets `403` on every platform action and nothing changes (X20). The answer is the same whether or not the target exists.
4. Every platform action checks its key from `docs/permissions-list.md` in OpenFGA. An OpenFGA error or timeout denies the request.

Tenants (PA1-PA3, PA9)
5. Creating a tenant takes a name and an existing active user, who becomes its first `tenant_admin`. It also creates the tenant's hidden root item. All of it happens or none of it.
6. A platform admin can list (paged, without deleted tenants), view (with members) and rename tenants.
7. After suspend, every `tenant.*` check in that tenant is denied; platform actions on it still work. After reactivate, access is back and no data is lost.
8. Delete needs the exact tenant name as confirmation. A deleted tenant is not listed, answers "not found" to platform actions, and every `tenant.*` check in it is denied. It cannot be restored.
9. A new tenant has the assistant off. While off, `tenant.tool.web_search.use` and `tenant.tool.rest.use` are denied in that tenant; switching it takes effect on the next check.

Users and memberships (PA4-PA7)
10. A platform admin can create a user (unique username ignoring case, display name, initial password of 12-128 characters, stored with argon2id), list and search users by username or display name (paged), edit the display name, and view a user with their tenants, roles and platform admin flag. No answer contains a password or hash.
11. Deactivating a user denies them everything on the next request, in every tenant and on the platform (X22). Reactivating restores it.
12. A platform admin can add an existing active user to a tenant as `tenant_admin` or `member`, change the role between those two, and remove them. A custom role cannot be assigned. Adding an existing member is a `409`. Changes apply to the next request.
13. Removing or demoting the last `tenant_admin` is rejected with a clear error (X23), also when two requests run at once.
14. A platform admin can grant and revoke `platform_admin`. Revoking or deactivating the last platform admin is rejected with a clear error, also when two requests run at once.

Records and app
15. Every successful change writes a structured log event (actor, action, target, tenant) without passwords or tokens.
16. In the web app a platform admin can sign in and do each action above; destructive actions (suspend, delete, deactivate, remove, revoke) ask for confirmation; a `401` returns to the login page.

Code structure
17. Admin schemas are in `proto/admin/v1`; admin handlers, usecases and services are in `admin/` subfolders; infrastructure, domain and helpers are shared. The architecture test fails when shared or tenant code imports an `admin` folder.

## Impact on the current system
- Authorization: uses the `platform.*` keys for PA1-PA7 and the new `platform.tenant.assistant.edit` (PA9, added to the list 2026-12-14). Login has no caller yet, so it cannot have a key: **`docs/permissions-list.md` needs a new entry "`POST /v1/auth/login` is public"**, to be added when this file is approved. The three skeleton exceptions shrink to the two health checks when `SayHello` is removed.
- Existing data: the schema already has `users`, `platform_admins`, `tenants`, `tenant_memberships` and `tenant_features`. Changes are expected to be small (indexes for listing and search). Seed data must also reach OpenFGA.
- Existing clients: `GET /v1/greeting` and `GreetingService` are removed, which is a breaking contract change. Its only users are the gateway and tests in this repo.
- Infra / third party: OpenFGA (new container, local), a token signing secret for `api`. `api` starts using Postgres.

## Decisions taken with PO / biz
| Question | Answer | Who, date |
| --- | --- | --- |
| Is login part of this feature? | Yes, username and password with a JWT | user, 2026-12-14 |
| Backend only, or the web app too? | Both | user, 2026-12-14 |
| Which key switches the assistant (PA9)? | New key `platform.tenant.assistant.edit` | user, 2026-12-14 |
| Where does a new tenant's first `tenant_admin` come from? | An existing user | user, 2026-12-14 |
| Are admin endpoints kept apart from tenant endpoints? (added after approval) | Yes: proto in `proto/admin/v1`, handlers and services in `admin/`; infrastructure, helpers and common libraries shared | user, 2026-12-14 |

Defaults chosen by the agent, to confirm at approval:
- The username cannot be changed; "edit user" changes the display name only, and never the password.
- "Last `tenant_admin`" and "last platform admin" count active users only. Deactivating a tenant's last `tenant_admin` is allowed, because the permission list puts no condition on it.
- Repeating a state change (suspend a suspended tenant, grant an existing admin) succeeds and changes nothing.
- Tenant names need not be unique, as the schema has it.

Known gap, accepted unless you say otherwise: the platform admin types a new user's password and the user cannot change it, so the admin could sign in as that user and read tenant content. That weakens "a platform admin cannot read documents". Acceptable for a local demo only; closing it means adding "change my password" (and a rule for it in the permission list).

## Open questions
None.
