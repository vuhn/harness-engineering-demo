# Service contracts

Rules around the shared protobuf contracts in `proto/` (see `docs/harness/proto-conventions.md`). The `.proto` files are the only source for message shapes; this file does not repeat them.

## Services and call map

| Service | Proto file | Package | Port | Called by |
| --- | --- | --- | --- | --- |
| api (Go, `src/services/go/api`) | `proto/core/v1/core.proto` (`GreetingService`), `proto/core/v1/auth.proto` (`AuthService`) | `vuhn.demo.api.v1` | 50051 on 127.0.0.1 (`API_ADDR`) | `gateway` |
| api (platform admin) | `proto/admin/v1/*.proto` (`TenantService`, `UserService`, `MembershipService`, `PlatformAdminService`) | `vuhn.demo.api.admin.v1` | same server | `gateway` |
| gateway (Go, `src/services/go/gateway`) | none; serves the REST routes annotated in the protos | | HTTP 8080 on 127.0.0.1 (`GATEWAY_ADDR`); calls `API_TARGET` | clients |

`GreetingService` and `AuthService` are served. The admin services are contracts: nothing registers them yet, so `api` answers `UNIMPLEMENTED` and the gateway `404`.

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
| `INVALID_ARGUMENT` | 400 | The input is invalid (for example a name over 100 characters, or a `page_size` above 100). |
| `FAILED_PRECONDITION` | 400 | A referenced user is deactivated. |
| `UNAUTHENTICATED` | 401 | No valid token, or a bad sign-in. |
| `PERMISSION_DENIED` | 403 | The actor is not allowed. The message never says why. |
| `NOT_FOUND` | 404 | Unknown tenant, user or membership, or a deleted tenant. |
| `ALREADY_EXISTS` | 409 | Username taken, or already a member. |
| `ABORTED` | 409 | The change would leave no `tenant_admin` or no platform admin; the message names the rule. |
| `RESOURCE_EXHAUSTED` | 429 | Too many sign-in attempts. |
| `INTERNAL` | 500 | Anything else. The message is generic; the server does not log the cause yet. |
| `UNAVAILABLE` | 503 | A dependency (Postgres, OpenFGA) is unavailable. |

## REST

Routes are `google.api.http` annotations in the protos (googleapis pinned in `proto/buf.lock`), served by the gateway.

| Route | RPC |
| --- | --- |
| `GET /v1/greeting?name=` | `GreetingService.SayHello` |
| `POST /v1/auth/login` | `AuthService.SignIn` |
| `/v1/platform/...` | the admin services (not served yet); each route is annotated in `proto/admin/v1` |

Success is `200`, also for a creation. REST JSON uses the proto field names (`access_token`, `tenant_id`). A request body over 1 MiB is refused with `413` before `api` is called; reading a request is bounded to 10 seconds.

The gateway maps a gRPC status to HTTP with `grpc-gateway`'s defaults (the HTTP column of the error model, and 504 for a deadline) and replaces the message of every 5xx with the HTTP status text. `GET /healthz` is the gateway's own liveness and does not call `api`.

## Deadlines, size, health, metadata

- Client deadline for every unary call: 5 seconds.
- Maximum message size: the gRPC default (4 MiB).
- Every server exposes `grpc.health.v1.Health`.
- The gateway forwards only `Authorization`, plus the `x-forwarded-host` and `x-forwarded-for` that `grpc-gateway` adds; client `Grpc-Metadata-*` headers are dropped. `api` reads only the last entry of `x-forwarded-for`, the address the gateway saw, to count failed sign-ins (the connection's address when that entry is missing or not an IP address). No gRPC response header or trailer of `api` reaches the HTTP client.
- The gateway's deadline for a call is 5 seconds.
- The caller identity is the token of `AuthService.SignIn`, sent as `Authorization: Bearer <token>`. Every RPC of the admin services needs it and checks the permission key named in its comment; no RPC verifies it yet.
- `SayHello` still uses a fixed mock actor; its allow-list gives no real protection.

## Rollout order

Provider first: `api` serves an RPC before the gateway routes to it, and the gateway before the web app calls it.

## Invariants

None yet (no invariant script).
