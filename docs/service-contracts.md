# Service contracts

Rules around the shared protobuf contracts in `proto/` (see `docs/harness/proto-conventions.md`). The `.proto` files are the only source for message shapes; this file does not repeat them.

## Services and call map

| Service | Proto file | Package | Port | Called by |
| --- | --- | --- | --- | --- |
| api (Go, `src/services/go/api`) | `proto/core/v1/auth.proto` (`AuthService`) | `vuhn.demo.api.v1` | 50051 on 127.0.0.1 (`API_ADDR`) | `gateway` |
| api (inside a tenant) | `proto/core/v1/{tenant,member,role,folder,document,upload,comment}.proto` (`TenantService`, `MemberService`, `RoleService`, `FolderService`, `DocumentService`, `UploadService`, `CommentService`) | `vuhn.demo.api.v1` | same server | `gateway` |
| api (platform admin) | `proto/admin/v1/*.proto` (`TenantService`, `UserService`, `MembershipService`, `PlatformAdminService`) | `vuhn.demo.api.admin.v1` | same server | `gateway` |
| gateway (Go, `src/services/go/gateway`) | none; serves the REST routes annotated in the protos | | HTTP 8080 on 127.0.0.1 (`GATEWAY_ADDR`); calls `API_TARGET` | clients |

`api` serves `AuthService`, the four admin services and `TenantService` of `vuhn.demo.api.v1`. The gateway routes to every service in the table; a call to one `api` does not serve yet is `UNIMPLEMENTED` (`501`). `specs/documents-management/plan.md` says which task builds each.

The proto directories (`core`, `admin`) do not match their packages (`vuhn.demo.api.v1`, `vuhn.demo.api.admin.v1`); `PACKAGE_DIRECTORY_MATCH` is excepted in `proto/buf.yaml` (see `docs/harness/decisions.md`).

## Generated stubs

| Language | Folder | Import | Generator |
| --- | --- | --- | --- |
| Go | `proto/go` | `github.com/vuhn/harness-engineering-demo/proto/go/core/v1`, `.../proto/go/admin/v1` | buf with `protoc-gen-go`, `protoc-gen-go-grpc` and `protoc-gen-grpc-gateway` (pinned in `scripts/generate-proto.sh`) |
| Python | `proto/python/core`, `proto/python/admin` | `from core.v1 import auth_pb2`, `from admin.v1 import tenant_pb2` | `grpcio-tools`, pinned in `proto/python/pyproject.toml` and `uv.lock` |

Python imports follow the proto directory (`core.v1`, `admin.v1`), not the package, because the two differ (see above). Another schema under `proto/core/` or `proto/admin/` would share that top-level Python package.

## Error model

| Status | HTTP | Meaning |
| --- | --- | --- |
| `INVALID_ARGUMENT` | 400 | The input is invalid (for example a name over 200 characters, a `page_size` above 100 or an unknown page token). |
| `FAILED_PRECONDITION` | 400 | A referenced user is deactivated, or the folder tree does not allow the change. |
| `UNAUTHENTICATED` | 401 | No valid token, or a bad sign-in. |
| `PERMISSION_DENIED` | 403 | The actor is not allowed. The message never says why. |
| `NOT_FOUND` | 404 | Unknown tenant, user or membership, or a deleted tenant. Inside a tenant also anything the caller may not view, and a suspended tenant. |
| `ALREADY_EXISTS` | 409 | Username taken, or already a member. |
| `ABORTED` | 409 | A rule about the current state refuses the change, such as the last `tenant_admin`; the message names the rule. |
| `RESOURCE_EXHAUSTED` | 429 | Too many sign-in attempts. |
| `CANCELLED` | 499 | The caller canceled the call before it ended. It carries no error code. |
| `INTERNAL` | 500 | Anything else. The message is generic; `api` logs the cause. |
| `UNAVAILABLE` | 503 | A dependency (Postgres, OpenFGA) is unavailable. |

### Error codes

An error of `api` carries one `google.rpc.ErrorInfo` detail: `reason` is the error code (lower snake case) and `domain` is `api`. A client decides by the code, never by the message. A code does not change or get reused once a client reads it.

```json
{"code": 16, "message": "invalid username or password",
 "details": [{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "invalid_credentials", "domain": "api"}]}
```

| Code | Status | Meaning |
| --- | --- | --- |
| `invalid_input` | `INVALID_ARGUMENT` | The input is invalid; the message names the field and the rule. |
| `unauthenticated` | `UNAUTHENTICATED` | No valid token, or the user is deactivated. |
| `invalid_credentials` | `UNAUTHENTICATED` | A refused sign-in. It never says why. |
| `permission_denied` | `PERMISSION_DENIED` | The actor is not allowed. |
| `not_found` | `NOT_FOUND` | No such record. |
| `already_exists` | `ALREADY_EXISTS` | The name is taken or the user is already a member; the message says which. |
| `user_deactivated` | `FAILED_PRECONDITION` | The user named is deactivated and may not be given access. |
| `last_tenant_admin` | `ABORTED` | The change would leave the tenant without an active `tenant_admin`. |
| `last_platform_admin` | `ABORTED` | The change would leave no active platform admin. |
| `too_many_attempts` | `RESOURCE_EXHAUSTED` | Too many sign-in attempts. |
| `unavailable` | `UNAVAILABLE` | A dependency is unavailable. |
| `internal_error` | `INTERNAL` | Anything else. |

Agreed, but not returned until the documents-management task named builds them:

| Code | Status | Meaning | Task |
| --- | --- | --- | --- |
| `invalid_move` | `FAILED_PRECONDITION` | A folder cannot move into itself or its own subtree. | T3 |
| `tree_too_deep` | `FAILED_PRECONDITION` | A new, uploaded or moved item would be below level 32. | T3 |
| `file_rejected` | `INVALID_ARGUMENT` | The file is missing, empty, too large or not an allowed type. | T4 |
| `own_role` | `ABORTED` | A tenant admin may not change their own role. | T7 |
| `role_in_use` | `ABORTED` | A member still holds the role. | T7 |
| `too_many_roles` | `ABORTED` | A tenant has at most 50 custom roles. | T7 |

An answer that `api` did not make (`UNIMPLEMENTED`, a deadline, a gateway error) has no code, and the gateway drops the detail of every 5xx.

## REST

Routes are `google.api.http` annotations in the protos (googleapis pinned in `proto/buf.lock`), served by the gateway.

| Route | RPC |
| --- | --- |
| `POST /v1/auth/login` | `AuthService.SignIn` |
| `GET /v1/tenants` | `TenantService.ListMyTenants` |
| `/v1/tenants/{tenant_id}/...` | the services inside a tenant; each route is annotated in `proto/core/v1` |
| `/v1/platform/...` | the admin services; each route is annotated in `proto/admin/v1` |

Success is `200`, also for a creation. REST JSON uses the proto field names (`access_token`, `tenant_id`). A request body over 1 MiB is refused with `413` before `api` is called; reading a request is bounded to 10 seconds.

The gateway maps a gRPC status to HTTP with `grpc-gateway`'s defaults (the HTTP column of the error model, and 504 for a deadline) and replaces the message of every 5xx with the HTTP status text. `GET /healthz` is the gateway's own liveness and does not call `api`.

## Deadlines, size, health, metadata

- Client deadline for every unary call: 5 seconds.
- Maximum message size: the gRPC default (4 MiB).
- Every server exposes `grpc.health.v1.Health`.
- The gateway forwards only `Authorization`, plus the `x-forwarded-host` and `x-forwarded-for` that `grpc-gateway` adds; client `Grpc-Metadata-*` headers are dropped. `api` reads only the last entry of `x-forwarded-for`, the address the gateway saw, to count failed sign-ins (the connection's address when that entry is missing or not an IP address). No gRPC response header or trailer of `api` reaches the HTTP client.
- `api` reads the optional metadata `x-request-id`, `x-tenant-id`, `x-user-id` and `x-item-id` for its logs only (`src/services/go/api/ARCHITECTURE.md` "Request logging") and answers `x-request-id` in a header. The gateway forwards none of them, so a REST call gets a new request id and no claimed ids.
- The gateway's deadline for a call is 5 seconds.
- The caller identity is the token of `AuthService.SignIn`, sent as `Authorization: Bearer <token>`. Every RPC but `SignIn` needs it and checks the permission key named in its comment; only `ListMyTenants` has none (`docs/permissions-list.md` "Own tenants"). `api` verifies it and reads the user's status, and inside a tenant the tenant's, on each call, then asks OpenFGA (2 s deadline, fail closed).

## Rollout order

Provider first: `api` serves an RPC before the gateway routes to it, and the gateway before the web app calls it.

## Invariants

None yet (no invariant script).
