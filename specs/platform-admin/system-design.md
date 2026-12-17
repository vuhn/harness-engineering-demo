# System design: platform-admin

Input: `requirements.md` (approved 2026-12-14). `docs/ARCHITECTURE.md` already describes the target (sections 3-5); this design builds the platform part of it and states where it adds to it.

## Components changed
| Component | Change | Why |
| --- | --- | --- |
| `proto/go`, `proto/python`, `scripts/generate-proto.sh`, `.agents/generated-paths` | regenerate; the script and `.agents/generated-paths` learn the `admin` folder (`proto/python/admin`), and `proto/python/pyproject.toml` gains `admin*` beside `core*`. The script does not remove stale `proto/go` files, so the task deletes the `core.*` stubs and regenerates | `--check` fails on leftovers |
| `proto/admin/v1` | create `tenant.proto`, `user.proto`, `membership.proto`, `platform_admin.proto` | The admin contract; one service per file |
| `proto/core/v1` | create `auth.proto`; delete `core.proto` | Sign-in serves every user, so it is not admin; `SayHello` goes |
| `api` `usecase/admin`, `service/admin` | create the tenant, user, membership and platform admin operations (with their `input/`, `output/`, `mocks/`) | Admin business layers |
| `api` `domain`, `usecase`, `service` (shared) | create the models and gateways, sign-in, the authorizer, the write helper, the access load; delete the greeting domain | Used by admin now and tenant endpoints later |
| `api` `infrastructure` | create `postgres/` (first database adapter), `openfga/`, `argon2/`, `jwt/`, `memory/` (login limiter), `slog/` (activity events); delete `mock/` | One folder per technology |
| `api` `handler/grpc/admin` | one handler per admin service, with `admin/mapper/` | Admin delivery |
| `api` `handler/grpc` (shared) | sign-in handler and mapper; `helper/` maps the new error statuses and reads the token | |
| `api` data and tools | create `openfga/model.fga` (beside `migrations/`), `cmd/fga-setup`, `cmd/fga-load`; new `Makefile` targets (`fga-setup`, `fga-load`, `run`, `live-test`) | Model and tuples are set up by an operator command |
| `api` `migrations/` | indexes for listing and search, if the DB design finds them needed | |
| permission model | create types `user`, `platform`, `tenant` | Below |
| `gateway` | admin services registered in `handler/http/admin/`; sign-in in `handler/http`; request body limit of 1 MiB; no business layers | Login is public and takes a body |
| `admin` | login page; tenants, users and platform admins pages; API client; Vite proxy `/v1` to `127.0.0.1:8080` (so no CORS) | AC 16 |
| infra | `infra/compose.yaml`: `openfga` with its own `openfga` database in the existing Postgres, plus one-shot steps that create the database and run `openfga migrate`. No Terraform change. | |
| third party (Go) | `pgx` (present), OpenFGA Go SDK and DSL transformer, `golang-jwt/jwt`, `golang.org/x/crypto/argon2`, a UUIDv7 generator | Only in `infrastructure/` and `cmd/` |

## Home page
The skeleton's sample data goes. The home page lists tenants from `ListTenants`; its user and platform admin totals are removed, because no route returns a total (added while planning; approved with the plan, 2026-12-14).

## Admin and tenant separation

Admin endpoints (the platform admin's, PA1-PA7 and PA9) are kept apart from tenant endpoints in the contract and in the two outer business layers. Everything below them is shared.

| Kind | Admin | Shared by admin and tenant |
| --- | --- | --- |
| proto | `proto/admin/v1`, package `vuhn.demo.api.admin.v1`, Go `proto/go/admin/v1` (`adminv1`) | `proto/core/v1` (`vuhn.demo.api.v1`): sign-in now, tenant schemas later |
| `api` handler | `handler/grpc/admin/`, `handler/grpc/admin/mapper/` | `handler/grpc/` (sign-in), `handler/grpc/helper/` |
| `api` usecase and service | `usecase/admin/`, `service/admin/` | `usecase/`, `usecase/helper/`, `service/`, `service/helper/` |
| `api` below them | none | `domain/model`, `domain/gateway`, `infrastructure/` |
| `gateway` | `handler/http/admin/` | `handler/http/`, `handler/http/helper/` |

- The user asked for handlers and services in `admin/`. `usecase/admin/` follows, because the usecases are the services' interfaces.
- Import rule, checked by `api` `architecture_test.go` with a planted violation: inside an `admin/` folder, the only imports from `handler/`, `usecase/` and `service/` are `admin/` and `helper/` packages; outside `admin/` and `cmd/`, nothing imports an `admin/` folder.
- The gateway follows the same rule: `cmd/gateway` passes the admin registration from `handler/http/admin/` into the router, which does not import it. Its `architecture_test.go` checks this too.
- The separation is structural. It grants nothing: every admin operation still calls the authorizer.
- It is one `api` service on one port; admin is not a separate deployable.
- REST paths already separate them: admin is `/v1/platform/...`.

## Sequence diagrams

### Sign-in

```mermaid
sequenceDiagram
    autonumber
    participant App as admin app
    participant GW as gateway
    participant API as api
    participant DB as Postgres
    App->>GW: POST /v1/auth/login
    GW->>API: AuthService.SignIn
    API->>API: rate limit (in memory)
    alt too many attempts
        API-->>App: 429
    else
        API->>DB: user by lower(username)
        API->>API: verify argon2id (a dummy hash if there is no user)
        alt unknown user, wrong password or deactivated
            API-->>App: 401, one message for all three
        else
            API-->>App: 200 access_token (1 hour)
        end
    end
```

### Any platform action (example: create a tenant)

```mermaid
sequenceDiagram
    autonumber
    participant App as admin app
    participant GW as gateway
    participant API as api
    participant DB as Postgres
    participant FGA as OpenFGA
    App->>GW: POST /v1/platform/tenants (Bearer token)
    GW->>API: CreateTenant (authorization metadata)
    API->>API: verify token signature and expiry
    API->>DB: caller's status
    Note over API,App: bad or expired token, missing or deactivated user: 401
    API->>FGA: Check(user, platform.tenant.create, platform:main)
    Note over API,App: not allowed: 403. OpenFGA error or timeout: 503
    API->>DB: begin, lock, check the admin user
    API->>DB: insert tenant, root item, membership
    API->>FGA: Write (tenant_admin, active), ignore duplicates
    alt Write fails or times out
        API->>DB: rollback
        API-->>App: 503
    else
        API->>DB: commit
        alt commit fails
            API-->>App: 503 (the tuples stay, see below)
        else
            API->>API: log activity event
            API-->>App: 200 tenant
        end
    end
```

The permission is checked before the target is looked up, so a caller who is not allowed gets the same `403` whether or not the target exists.

## Data flow

Where access data lives, and who writes it:

```mermaid
flowchart LR
    admin["platform admin"] -->|platform actions| api
    api -->|"rows: the record"| pg[("Postgres")]
    api -->|"tuples, inside the transaction"| fga[("OpenFGA")]
    seed["make seed"] --> pg
    pg -->|"make fga-setup / fga-load (operator)"| fga
    pg -->|"user status, each request"| authz["authorizer"]
    fga -->|"Check"| authz
```

## Authorization

### Keys
`platform.*` as listed in `docs/permissions-list.md`, one per RPC (table under "API contract"), all checked on the single object `platform:main`. No new key beyond `platform.tenant.assistant.edit`, already added.

- Listing platform admins (PA7 screen) is `ListUsers` filtered to admins, under `platform.user.list`.
- Listing a tenant's members is under `platform.tenant.view`.

### The one authorizer
Every operation behind an RPC except sign-in calls `Authorize(ctx, token, permission, object)` first. It verifies the token, reads the user's status and runs the OpenFGA check, and returns the caller's ID. The other exception is `AccessLoader` (below), an operator command that no handler or RPC exposes. An operation therefore cannot learn who is calling without also being checked. The token travels as an ordinary field of the usecase input (the handler reads it from gRPC metadata), so nothing is kept in context values (`layer-structure.md` rule 10). The check uses `HIGHER_CONSISTENCY` and a short timeout; there is no cache.

A change of who may act (grant, revoke, deactivate, reactivate) checks the caller a second time once it holds the `platform_admins` lock (`Confirm`, added in T9), so that a caller who lost the right while waiting changes nothing.

**Differs from AC 2:** a handler validates input before calling its usecase (rule 5), so a request that is both malformed and unauthenticated gets `400`, not `401`. It reveals nothing about stored data. Approving this design amends AC 2 to say so.

### Model

```text
model
  schema 1.1
type user
type platform
  relations
    define platform_admin: [user]
    define platform.tenant.create: platform_admin      # and so on for every platform.* key
type tenant
  relations
    define tenant_admin: [user]
    define member: [user] or tenant_admin
    define active: [user:*]          # removed while suspended or deleted
    define assistant_on: [user:*]    # present while the assistant is on (PA9)
    define tenant.profile.view: member and active      # member.list, folder.create alike
    define tenant.member.invite: tenant_admin and active   # member.edit, member.remove alike
    define tenant.tool.web_search.use: member and active and assistant_on   # rest.use alike
```

- Folder and document types come with their features. So do custom roles: a `custom` member gets only a `member` tuple here, and A2 must add the role's assignee tuple and make PA6 remove it.
- Postgres holds `tenant_admin`, `member` or `custom`. In OpenFGA `tenant_admin` is a `tenant_admin` tuple, and both `member` and `custom` are a `member` tuple. Adding a member or setting a role always writes the wanted tuple and deletes the other of the two (never the same tuple twice in one `Write`), and clears `tenant_role_id`. This covers `custom` to `member` and a change to the role already held. Removing a member deletes both.
- Deactivation changes no tuple: the authorizer refuses the user before OpenFGA is asked. Any future path that checks OpenFGA without the authorizer (the assistant's run token) must read the user status too.
- Dotted relation names, the DSL transform of them, and `on_duplicate` / `on_missing` were tried on 2026-12-14 against OpenFGA v1.23.1.

### Writes across Postgres and OpenFGA
As `ARCHITECTURE.md` section 5: lock, save, one `Write`, commit. One shared write helper (`layer-structure.md` rule 12) does this for every operation:

- `domain/gateway.UnitOfWork` runs a function inside a transaction, takes the named locks first, and passes the transaction's repositories to it as an argument (not through the context).
- `domain/gateway.AccessWriter` applies a set of tuple writes and deletes, ignoring duplicates and missing tuples. It splits large sets into batches within OpenFGA's per-`Write` limit.
- `usecase/helper.AccessWriteGuard`, implemented in `service/helper`, runs the unit of work, sends the tuples returned by the operation, then commits. The mapping from records to tuples lives in `service/helper`, used by the operations and by the load.

**Locks:** every operation that writes tuples first takes a shared advisory lock `access` (the load takes it exclusively), then the lock of its scope: the tenant row, or the advisory lock `platform_admins`.

**Repeats still write.** An operation that finds its target state already in place sends its tuples all the same, so repeating an action repairs what a failed commit left. `RemoveMember` of a user with no membership row deletes both tuples and then answers `404`; `RevokePlatformAdmin` of a user who is not an admin deletes the tuple and answers `200`; the helper therefore commits and can still return `404`. This applies to removals and state switches only: `AddMember` of an existing member answers `409` and writes nothing, so it can never change a role. A request rejected by a rule (such as the last admin) writes nothing.

What a failed commit after a successful `Write` leaves behind:

| Failed action | OpenFGA then holds | Effect, and how to repair |
| --- | --- | --- |
| suspend, delete, assistant off, remove, demote, revoke | less than Postgres | less access; repeat the action |
| reactivate | `active` | future tenant requests still read the tenant status (section 4); suspend again |
| add member, promote | a tenant tuple Postgres does not show | **extra access**; remove or demote |
| grant admin | a `platform_admin` tuple | **full platform access**; revoke that user |
| assistant on | `assistant_on` | **extra access**; switch it off |
| create tenant | tuples of a tenant that does not exist | nothing to reach; they stay, unused |

`cmd/fga-load` adds to OpenFGA the `platform` and `tenant` tuples that Postgres implies. It only adds: it reads nothing from OpenFGA and deletes nothing. It loads the seed data, refills an emptied store, and recovers a failed revoke that left OpenFGA with no platform admin while Postgres shows one. It holds the exclusive `access` lock while it reads and writes, so it cannot put back a tuple that a running `api` is removing. It calls a usecase (`AccessLoader`); `cmd/` only wires it.

A stray tuple (the **extra access** rows above) is removed only by the repair in that table, so someone has to notice the failed request. A command that also removes extra tuples was left out (the user's choice, 2026-12-14: enough for a local demo).

`fga-setup` (create the store, write the model) and `fga-load` are operator commands, outside the permission model. `docs/permissions-list.md` names only migrations and seed data today, so **approving this design adds these two to its operator commands** before any code.

### Rules that need stored data
- Last `tenant_admin`: inside the transaction, lock the tenant row, then count active users holding `tenant_admin`.
- Last platform admin: take one advisory transaction lock shared by revoke and deactivate, then count active admins.

### Login and tokens
HS256 JWT with `sub`, `iat`, `exp` (1 hour) and `iss`; the algorithm is pinned on verify. Rate limit: 5 failures in 15 minutes per `lower(username)` and client address (the last `x-forwarded-for` entry, added by the gateway), then `429`. It is held in memory, bounded to 10,000 keys, which assumes one `api` instance. At most 4 passwords are verified at once (each uses 64 MiB); more get `429`.

### Configuration and OpenFGA access
`api` needs all of `DATABASE_URL`, `AUTH_TOKEN_SECRET` (at least 32 bytes), `FGA_API_URL`, `FGA_API_TOKEN`, `FGA_STORE_ID` and `FGA_MODEL_ID`, and refuses to start if one is missing. The model ID is pinned, so a new model takes effect only when configured. `make fga-setup` creates the store if absent, writes the model, and writes a git-ignored env file that `make run` loads: `DATABASE_URL`, `FGA_API_URL`, `FGA_API_TOKEN`, the two IDs and a random token secret.

OpenFGA is published on `127.0.0.1:8081` only (the gateway has 8080), requires a preshared key, and has its playground off. The key is a local development value set in `infra/compose.yaml`, like the Postgres password there, because OpenFGA needs it at start. Whoever can write to it can make themselves platform admin.

## API contract

All under the gateway; JSON. `AuthService` is in package `vuhn.demo.api.v1`; every other service below is in `vuhn.demo.api.admin.v1` (`TenantService`, `UserService`, `MembershipService`, `PlatformAdminService`). Lists take `page_size` (default 50, at most 100) and `page_token`.

| Route | RPC | Permission key |
| --- | --- | --- |
| `POST /v1/auth/login` `{username, password}` -> `{access_token, expires_in}` | `AuthService.SignIn` | public |
| `POST /v1/platform/tenants` `{name, admin_user_id}` | `CreateTenant` | `platform.tenant.create` |
| `GET /v1/platform/tenants?status=` | `ListTenants` (with member counts) | `platform.tenant.list` |
| `GET /v1/platform/tenants/{tenant_id}` | `GetTenant` (with assistant switch) | `platform.tenant.view` |
| `GET /v1/platform/tenants/{tenant_id}/members` | `ListTenantMembers` | `platform.tenant.view` |
| `PATCH /v1/platform/tenants/{tenant_id}` `{name}` | `RenameTenant` | `platform.tenant.edit` |
| `POST /v1/platform/tenants/{tenant_id}:suspend` | `SuspendTenant` | `platform.tenant.suspend` |
| `POST /v1/platform/tenants/{tenant_id}:reactivate` | `ReactivateTenant` | `platform.tenant.reactivate` |
| `POST /v1/platform/tenants/{tenant_id}:delete` `{confirm_name}` | `DeleteTenant` | `platform.tenant.delete` |
| `PUT /v1/platform/tenants/{tenant_id}/assistant` `{enabled}` | `SetTenantAssistant` | `platform.tenant.assistant.edit` |
| `POST /v1/platform/tenants/{tenant_id}/members` `{user_id, role}` | `AddMember` | `platform.membership.create` |
| `PATCH /v1/platform/tenants/{tenant_id}/members/{user_id}` `{role}` | `ChangeMemberRole` | `platform.membership.edit` |
| `DELETE /v1/platform/tenants/{tenant_id}/members/{user_id}` | `RemoveMember` | `platform.membership.delete` |
| `POST /v1/platform/users` `{username, display_name, password}` | `CreateUser` | `platform.user.create` |
| `GET /v1/platform/users?query=&platform_admin=` | `ListUsers` | `platform.user.list` |
| `GET /v1/platform/users/{user_id}` | `GetUser` (memberships, admin flag) | `platform.user.view` |
| `PATCH /v1/platform/users/{user_id}` `{display_name}` | `EditUser` | `platform.user.edit` |
| `POST /v1/platform/users/{user_id}:deactivate` | `DeactivateUser` | `platform.user.deactivate` |
| `POST /v1/platform/users/{user_id}:reactivate` | `ReactivateUser` | `platform.user.reactivate` |
| `PUT /v1/platform/admins/{user_id}` | `GrantPlatformAdmin` | `platform.admin.grant` |
| `DELETE /v1/platform/admins/{user_id}` | `RevokePlatformAdmin` | `platform.admin.revoke` |

`role` in a request is `tenant_admin` or `member`; `custom` is refused (`400`). Responses can also say `custom`.

### Response bodies

| Shape | Fields |
| --- | --- |
| `Tenant` | `id`, `name`, `status` (`active`, `suspended`), `tenant_admin_count`, `member_count`, `created_at`; `GetTenant` adds `assistant_enabled` |
| `Member` | `user_id`, `username`, `display_name`, `user_status`, `role` |
| `User` | `id`, `username`, `display_name`, `status` (`active`, `deactivated`), `platform_admin`, `created_at`; `GetUser` adds `memberships[]` of `tenant_id`, `tenant_name`, `tenant_status`, `role` |

No shape has a password or hash field. `memberships` leaves out deleted tenants (AC 8).

| RPC | Response |
| --- | --- |
| `CreateTenant`, `GetTenant`, `RenameTenant`, `SuspendTenant`, `ReactivateTenant`, `SetTenantAssistant` | `tenant` |
| `DeleteTenant`, `RemoveMember` | empty |
| `ListTenants`, `ListUsers`, `ListTenantMembers` | `tenants[]`, `users[]` or `members[]`, and `next_page_token` |
| `AddMember`, `ChangeMemberRole` | `member` |
| `CreateUser`, `GetUser`, `EditUser`, `DeactivateUser`, `ReactivateUser` | `user` |
| `GrantPlatformAdmin`, `RevokePlatformAdmin` | `user` |

`member_count` includes `tenant_admin`s and custom members.

| Case | gRPC | HTTP |
| --- | --- | --- |
| Invalid input; referenced user is deactivated | `INVALID_ARGUMENT`, `FAILED_PRECONDITION` | 400 |
| No valid token; bad sign-in | `UNAUTHENTICATED` | 401 |
| Not allowed | `PERMISSION_DENIED` | 403 |
| Tenant, user or membership not found; deleted tenant | `NOT_FOUND` | 404 |
| Username taken; already a member | `ALREADY_EXISTS` | 409 |
| Last `tenant_admin` or last platform admin | `ABORTED`, with a message naming the rule | 409 |
| Sign-in rate limit | `RESOURCE_EXHAUSTED` | 429 |
| Postgres or OpenFGA unavailable | `UNAVAILABLE` | 503 |

Success is `200` (`grpc-gateway` default), also for creation.

### Removing `GreetingService`
`buf breaking` (`FILE`) fails on a deleted file, and `proto-conventions.md` says a breaking change is a new `v2` package. A `v2` here would exist only to delete a demo. Proposed exception: the task that removes it adds `breaking.ignore: [core/v1/core.proto]` to `proto/buf.yaml` with the reason, records it in `decisions.md`, and a later task drops the line. The only clients are the gateway and the tests in this repo. **This needs your explicit approval.**

## Docs to update in the same change
- `docs/harness/layer-structure.md` first: the `admin/` subfolder rule, beside the `openfga/` folder.
- `CLAUDE.md` (architecture rules; generated folders gain `proto/python/admin`).
- The package-directory exception: its comment in `proto/buf.yaml` and its entry in `decisions.md` name only `core.proto`, which goes. Rewrite both for `proto/core/v1` and `proto/admin/v1`, and record that `api` now owns two proto folders, which departs from `proto-conventions.md` rule 2 as well as rule 1.
- `specs/platform-admin/requirements.md`: AC 2 (the `400` case above).
- `docs/ARCHITECTURE.md`: status line; section 4 (rate limit, token); section 5 (model, `fga-load`, write options now tried); section 12 (OpenFGA in compose); section 13 (dotted names accepted).
- `docs/permissions-list.md`: drop the `SayHello` exception; remove "Not built yet" from sign-in; "Nothing here is implemented yet"; add `fga-setup` and `fga-load` to the operator commands (first).
- `docs/service-contracts.md`: services, routes, error model, caller identity, deadlines.
- `docs/harness/decisions.md`: the admin and tenant separation, the breaking exception, `fga-load`, token in `sessionStorage`, in-memory rate limit.
- `api`, `gateway` and `admin` `ARCHITECTURE.md`; `CLAUDE.md` commands (live tests).
- `docs/api/db-schema.md` if a migration is added.

## Risks and alternatives rejected
- **Extra access after a failed commit** (table above): a leftover `platform_admin` tuple is full platform access. Rejected: also reading `platform_admins` in the authorizer, which would make code check a role; a tuple queue (already rejected in `decisions.md`).
- **Token in `sessionStorage`**: readable by injected script; it lasts at most 1 hour and the app loads no third-party script. Rejected: memory only (lost on reload); a cookie (needs CSRF protection and differs from section 4).
- **In-memory rate limit**: resets on restart and is per instance. An attacker on the same address can still slow one account.
- **No TLS** between app, gateway and `api`: passwords cross in clear text. Local only, as today.
- Rejected: authentication in a gRPC interceptor that puts the caller in the context (rule 10); calling OpenFGA after the commit (section 5).
