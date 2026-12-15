# Task T5: Feature: users

Feature: platform-admin | Plan row: T5 (steps T5.1-T5.6) | Deployables: api, admin | Endpoint: `UserService.ListUsers`, `GetUser`, `CreateUser`, `EditUser`; users page, user page | Est: 24 h
Status: done, marked by the user (2026-12-15); PR #20, not merged yet, and the browser check is not recorded. Approved (user, 2026-12-15) with a local commit per step; task review Accept in round 2, authz review Accept in round 1
Parent docs read: requirements AC1, AC3, AC4, AC8, AC10, AC14 (the list filter), AC15, AC16, AC17; system-design "Admin and tenant separation", "Authorization", "Login and tokens", "API contract"; db-design Q7-Q10, Q15; plan T5, "DB design coverage", "Test plan"

## 1. Task
A platform admin lists, searches, creates, views and renames users on the web. Users are needed before tenants and memberships can be managed (T6, T8).

Done when:
- On the web: `admin` creates a user, searches for them, renames them, then that user signs in. `alice` sees "not allowed" on the users page.
- The project check and `make live-test` pass.

Baseline (2026-12-15, `main` at `6b5f23d`): `scripts/check.sh` passed.

One commit per plan step (T5.1-T5.6), each passing the project check.

## 2. Business logic

Every RPC: the handler reads the bearer token and validates the input (`400`, also without a token), then the service calls `Authorizer` on `platform:main` before any other gateway call (`401`, `403`, `503` as built in T4). A store failure after that is `503`.

### List and search (T5.1)
- S1: validate: `query` at most 200 characters, no NUL; `page_size` 0-100; `page_token` at most 2048 characters. `platform_admin` is true, false or unset.
- S2: authorize `platform.user.list`.
- S3: page size 0 means 50; a malformed page token is `400`.
- S4: read page size + 1 users ordered by `lower(username)`, after the cursor. With `query`: `username` or `display_name` contains it ignoring case, with `%`, `_` and `\` literal (Q8, run as an unnamed statement). With `platform_admin`: only admins (driven from `platform_admins`) or only the others (Q9). Deactivated users are listed.
- S5: answer the page, each user with `platform_admin`, and the next token when there was one more row. No password or hash is selected.

### View (T5.2)
- S6: validate `user_id` is a UUID. Authorize `platform.user.view`, then look the user up; unknown is `404`.
- S7: read the memberships joined with their tenants, without deleted tenants, ordered by tenant name then ID (Q10). Suspended tenants are included with that status; role `custom` is returned as it is.

### Create (T5.3)
- S8: validate `username` 3-64 characters, `display_name` 1-200, `password` 12-128, none with a NUL. Authorize `platform.user.create`. Then hash the password with argon2id, with the parameters sign-in reads. Nothing is hashed for a refused caller.
- S9: make a UUIDv7 and insert with one statement, `ON CONFLICT ((lower(username))) DO NOTHING`. No row inserted: `409` `already_exists`, "username is already taken".
- S10: a store failure is `503`. If the row was written and the answer lost, a retry gets `409` and the list shows the user.
- S11: record the activity event, answer the user (`active`, not a platform admin).

The username is stored as typed; case is kept and ignored for uniqueness and sign-in.

### Edit (T5.4)
- S12: validate `user_id` UUID and `display_name` 1-200 without NUL. Authorize `platform.user.edit`.
- S13: update `display_name` and `updated_at` in one statement. No row: `404`. Username, status, password and role are never written. A deactivated user can be renamed.
- S14: record the activity event, answer the user.

### Activity events (AC15, first used here)
- S15: a `gateway.ActivityRecorder`, implemented in `infrastructure/slog`, logs one `activity` record after a successful change: `actor_id`, `action` (`user.create`, `user.edit`), `target_id`, `request_id`; `tenant_id` only for tenant actions. No username, display name, password or token. A refused or failed request records none.

### Web app (T5.5, T5.6)
- S16: `/users` (menu item enabled): username, display name, status, a platform admin mark; a search box; next and previous page. A new search starts at page 1. Loading, empty ("No users."), `403` ("You are not allowed to see users.") and error states, like the tenant list.
- S17: "New user" (shown only once the list loaded) opens a form with username, display name, password and the length limits, counted in characters. An API refusal (taken username included) shows its message and keeps what was typed. Success opens the new user's page.
- S18: `/users/:userId`: the user's fields, their tenants with status and role, and a form to change the display name. `404`, and the `400` of an address that is not an ID, show "User not found."; `403` shows "not allowed".
- Unchanged: sign-in, sign-out, the tenant pages; a `401` returns to sign-in.

```mermaid
flowchart TD
  A[User RPC] --> V{input valid}
  V -- no --> E400[400]
  V -- yes --> Z{Authorize}
  Z -- no token / refused / store down --> E4[401 / 403 / 503]
  Z -- allowed --> OP{operation}
  OP -- list --> L[read page] --> OK[200]
  OP -- view, edit --> F{user exists} -- no --> E404[404]
  F -- yes --> OK
  OP -- create --> H[hash password] --> I{insert, unique username}
  I -- taken --> E409[409]
  I -- inserted --> LOG[activity event] --> OK
```

### TLA+ model
`n/a:` dropped at the user's decision (2026-12-15). The one race is two `CreateUser` requests for the same username ignoring case. It is settled by one SQL statement under the existing unique index `users_username_key` (migration `00002`), so there are no multi-step or cross-store states to model. A model would only assume that statement is atomic; the concurrent test against real Postgres proves it. Listing, viewing and renaming have no ordering or state (a rename is one statement, last write wins).

The risk without S9: looking the name up and then inserting lets both requests pass the lookup. The index still keeps one row, but the loser would get a database error (`503`) instead of `409`.

| Rule under concurrency | Test (name) |
| --- | --- |
| one user per username ignoring case; one caller is created, every other gets `409`, never `503` | `TestIntegrationCreateUserConcurrent` (real Postgres, concurrent callers, names differing in case) |

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step | Denied-case test |
| --- | --- | --- | --- | --- |
| `UserService.ListUsers`, `GET /v1/platform/users` | `platform.user.list` (`platform:main`) | `platform_admin` | S2 | no token 401; `alice`, `bob` 403; check down 503; no user read |
| `UserService.GetUser`, `GET /v1/platform/users/{user_id}` | `platform.user.view` (`platform:main`) | `platform_admin` | S6 | the same; a real and a made-up ID give the same 403 |
| `UserService.CreateUser`, `POST /v1/platform/users` | `platform.user.create` (`platform:main`) | `platform_admin` | S8 | the same; nothing hashed or written |
| `UserService.EditUser`, `PATCH /v1/platform/users/{user_id}` | `platform.user.edit` (`platform:main`) | `platform_admin` | S12 | the same; nothing written; real and made-up ID alike |
| `UserService.DeactivateUser`, `ReactivateUser` | none yet: not built (T9) | nobody | - | `UNIMPLEMENTED` |
| `/users`, `/users/:userId` | none: navigation only | any signed-in user sees the page | S16-S18 | `403` shows "not allowed", no data, no "New user" |

Reading a user's memberships across tenants (Q10) is a platform operation behind `platform.user.view`. No key, role or condition changes; `permissions-list.md` only gets its "code implements" sentence updated.

## 4. Impact
| Endpoint / RPC / page | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| Four `UserService` RPCs | `users` (read, insert, update), `platform_admins`, `tenant_memberships`, `tenants` (read) | new; `501` before | proto, gateway code | `cmd/api` calls, live tests |
| `gateway.UserRepository`, `model.User` | sign-in, authorizer | methods and fields added | `FindUser`, `FindUserByID` queries | existing tests |
| `infrastructure/argon2` | `AuthService.SignIn` | also hashes; hashing takes one of the same 4 slots, waiting for it | sign-in verification and its `429` | existing tests, new hash tests |
| `apperror` | error interceptor | adds `already_exists` (`409`) | other codes | unit test |
| `cmd/api` `TestUnbuiltAdminRPCs` | - | uses RPCs still unbuilt | - | test |
| Menu, `App.tsx` | admin app | Users enabled, two routes | tenants, home | Vitest |
| Docs | `permissions-list.md`, `service-contracts.md`, `api` and `admin` `ARCHITECTURE.md`, `docs/ARCHITECTURE.md` status, `CLAUDE.md` intro, `go.mod` (`google/uuid` direct) | describe what exists | - | review |

No gateway change: T4 registered the routes.

## 5. Risk
- Merge safety: additive. Rollback: revert; no migration. Users created meanwhile stay and can sign in.
- Authorization: `CreateUser` makes accounts that can sign in; it is behind `platform.user.create`. The new user has no membership and no platform role.
- The admin knows every initial password (accepted in the requirements; local demo only).
- Memory: hashing and verifying share 4 slots of 64 MiB. A sign-in flood can delay a create until the 5 s deadline (`503`), never fail it with `429`.
- A failed or lost insert records no activity event, though the row may exist (S10).
- A user created between two pages can appear or be skipped. Accepted.
- Old web app or gateway with the new `api`: nothing they call changes.
- Out of scope: deactivate and reactivate (T9), grant and revoke (T9), password change or reset, username change, a platform admin filter on the web (T9 uses it), memberships changes (T8).

## 6. Tests
- Unit: each service (gomock: denial reads, hashes and writes nothing; paging; `404`; `409`; store failures; activity recorded only on success, never with a password); handler and input rules (limits at both edges, NUL, bad UUID); each mapper function; argon2 hash (verifies, unique salt, waits for a slot, context ends); search escaping; activity recorder (fields, no secrets).
- `cmd/api`: each RPC behind the real handlers, services and authorizer with mocked stores; the password is in no log record.
- Integration (`make live-test`): every list filter combination with paging, literal `%` and `_`; view with memberships, deleted tenant left out; concurrent create; rename; end to end as `admin` (create, search, view, rename, sign in as them) and `403` as `alice` and `bob`.
- Web (Vitest): users page (rows, search, paging, empty, `403`, error), create form (success, taken username keeps the form, limits), user page (fields, memberships, rename, `404`, `403`).
- E2E through the real entry point: `make fga-setup fga-load run`, gateway, `npm run dev`; `curl` as `admin` and `alice`, then the browser check.
- Commands: `scripts/check.sh`, `make -C src/services/go/api live-test`.

## Questions answered (only what the parent docs did not)
Defaults chosen here, to confirm at approval:
- Hashing shares the sign-in's 4 argon2 slots and waits for one, instead of answering `429`.
- The API does not trim or restrict the characters of a username beyond the 3-64 length.
- Creating a user is a dialog on the users page; success opens the new user's page.
- A retry after a lost answer gets `409`; there is no idempotency key.

## Blockers / Next step
Implemented. E2E on 2026-12-15 with `curl` through `api` and the gateway: create, `409` in another case, search, rename, view, the new user signs in, `403` as `alice`, `401` without a token, no secret in the log. The browser check is not recorded. authz review: Accept (round 1). Task review: round 1 Block (missing tests, "New user" shown while loading), fixed, round 2 Accept. Added at review: S18 also shows "User not found." for a `400`. Optional nit left: the membership order test does not prove the order ignores case.
