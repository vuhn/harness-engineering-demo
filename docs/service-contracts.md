# Service contracts

Rules around the shared protobuf contracts in `proto/` (see `docs/harness/proto-conventions.md`). The `.proto` files are the only source for message shapes; this file does not repeat them.

## Services and call map

| Service | Proto file | Package | Port | Called by |
| --- | --- | --- | --- | --- |
| api (Go, `src/services/go/api`) | `proto/core/v1/core.proto` | `vuhn.demo.api.v1` | 50051 on 127.0.0.1 (`API_ADDR`) | `gateway` |
| gateway (Go, `src/services/go/gateway`) | none; serves the REST routes annotated in the protos | | HTTP 8080 on 127.0.0.1 (`GATEWAY_ADDR`); calls `API_TARGET` | clients |

The proto directory (`core`) does not match the package (`vuhn.demo.api.v1`); `PACKAGE_DIRECTORY_MATCH` is excepted in `proto/buf.yaml` (see `docs/harness/decisions.md`).

## Generated stubs

| Language | Folder | Import | Generator |
| --- | --- | --- | --- |
| Go | `proto/go` | `github.com/vuhn/harness-engineering-demo/proto/go/core/v1` | buf with `protoc-gen-go`, `protoc-gen-go-grpc` and `protoc-gen-grpc-gateway` (pinned in `scripts/generate-proto.sh`) |
| Python | `proto/python/core` | `from core.v1 import core_pb2, core_pb2_grpc` | `grpcio-tools`, pinned in `proto/python/pyproject.toml` and `uv.lock` |

Python imports follow the proto directory (`core.v1`), not the package (`vuhn.demo.api.v1`), because the two differ (see above). Another schema under `proto/core/` would share the top-level Python package `core`.

## Error model

| Status | Meaning |
| --- | --- |
| `INVALID_ARGUMENT` | The input breaks a business rule (for example a name over 100 characters). |
| `PERMISSION_DENIED` | The actor is not allowed. The message never says why. |
| `INTERNAL` | Anything else. The message is generic; the server does not log the cause yet. |

## REST

Routes are `google.api.http` annotations in the protos (googleapis pinned in `proto/buf.lock`), served by the gateway.

| Route | RPC |
| --- | --- |
| `GET /v1/greeting?name=` | `GreetingService.SayHello` |

The gateway maps a gRPC status to HTTP with `grpc-gateway`'s defaults (400, 403, 404, 409, 500, 503, 504) and replaces the message of every 5xx with the HTTP status text. `GET /healthz` is the gateway's own liveness and does not call `api`.

## Deadlines, size, health, metadata

- Client deadline for `SayHello`: 5 seconds.
- Maximum message size: the gRPC default (4 MiB).
- Every server exposes `grpc.health.v1.Health`.
- The gateway forwards only `Authorization`, plus the `x-forwarded-host` and `x-forwarded-for` that `grpc-gateway` adds; client `Grpc-Metadata-*` headers are dropped. `api` reads none of them yet. No gRPC response header or trailer of `api` reaches the HTTP client.
- The gateway's deadline for a call is 5 seconds.
- No caller identity crosses yet. The caller identity is a fixed mock actor until authentication exists; the allow-list gives no real protection before then.

## Invariants

None yet (no invariant script).
