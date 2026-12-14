# Task gateway-skeleton: Go REST gateway skeleton

Feature: none (independent; no parent specs) | Plan row: gateway-skeleton | Deployable: gateway (Go) | Endpoint: HTTP `GET /v1/greeting` | Est: 3h
Status: implemented, reviewed
Parent docs read: none (prompt); `docs/ARCHITECTURE.md` sections 2-4, `layer-structure.md`, `proto-conventions.md`, `service-contracts.md`, `specs/_adhoc/20261212/api-skeleton-contract.md`

## 1. Task
Create `src/services/go/gateway`, the REST edge in front of `api`, with one route that proves the path end to end: `GET /v1/greeting?name=Bo` -> gRPC `GreetingService.SayHello` -> `{"message":"hello, Bo"}`. As `docs/ARCHITECTURE.md` section 3 says, the route is declared with `google.api.http` in the proto and served by `grpc-gateway`.

Done when: the project check passes (now including the gateway), and an e2e test sends a real HTTP request through the gateway composition root to a gRPC server.

**Decision to approve: the gateway has no business layers.** `layer-structure.md` calls its layers common to every backend service, but the gateway holds no business rules and decides no access, and `grpc-gateway` generates the decode/call/encode code. `domain`, `usecase` and `service` would be empty pass-throughs. So the standard changes first: an "edge proxy service" section allowing only `handler/http` and `cmd/`, with no `domain`, `usecase`, `service`, `infrastructure` or data. The first gateway behavior that needs a layer (for example a rate limit store) adds it under the normal rules. Recorded in `docs/harness/decisions.md`.

## 2. Business logic
- S1: the gateway accepts HTTP on `127.0.0.1:8080` (`GATEWAY_ADDR`) and dials `api` at `127.0.0.1:50051` (`API_TARGET`), plaintext.
- S2: `GET /healthz` answers 200 without calling `api` (liveness only).
- S3: `GET /v1/greeting` is mapped by the generated handler to `SayHelloRequest{name}`, with a 5 s deadline (`service-contracts.md`).
- S4: only `Authorization` is forwarded to `api` as metadata. Client `Grpc-Metadata-*` headers are dropped (grpc-gateway forwards them by default).
- S5: gRPC status maps to HTTP by grpc-gateway's defaults (400, 403, 404, 409, 500, 503, 504). For every 5xx the body message is generic, so dial errors and internal addresses never reach the client.
- S6: the server sets a read header timeout.

```mermaid
flowchart LR
  C[client] -->|GET /v1/greeting| H[gateway handler/http]
  H --> G[generated grpc-gateway mux]
  G -->|gRPC SayHello| A[api: validate, authorize, greet]
  A --> G
  G -->|JSON or mapped error| C
```

TLA+: n/a, a stateless proxy read with no concurrency or ordering.

## 3. Access
| Entry point | Who may do it | Step that checks it | Denied-case test |
| --- | --- | --- | --- |
| `GET /v1/greeting` | Whoever `api` allows. The gateway decides nothing. | `api` authorizer (unchanged) | gateway test: upstream `PermissionDenied` -> 403 |
| `GET /healthz` | public, returns no data | none | n/a |

`api` still stamps the mock actor on every call, so anyone who can reach the gateway is allowed. This is why the gateway binds to `127.0.0.1` by default. No new permission key.

## 4. Impact
| What | Change | Must stay the same | Proof |
| --- | --- | --- | --- |
| `GET /v1/greeting`, `GET /healthz` (new) | new | nothing | e2e test |
| `proto/core/v1/core.proto` | adds the HTTP annotation to `SayHello` | messages, RPC names, gRPC behavior | `buf breaking`, existing api tests |
| `proto/buf.yaml` + new `buf.lock`, `buf.gen.yaml` | googleapis dependency (pinned), gateway plugin | lint rules | check |
| `proto/go` | new generated `core.pb.gw.go`; the module (and so `api`) gains a `grpc-gateway` dependency | existing stubs compile | `generate --check`, api tests |
| `proto/python` | stubs import `google.api`: add `googleapis-common-protos`; script resolves the annotation protos | stub import path | `generate --check`, import smoke test |
| `scripts/generate-proto.sh`, `check.sh`, `go.work` | pin `protoc-gen-grpc-gateway`; check the gateway module | other steps | check |
| `CLAUDE.md`, `service-contracts.md`, `ARCHITECTURE.md` (system and new gateway one), `layer-structure.md`, `decisions.md` | describe the gateway and the edge exception | other rules | diff |

## 5. Risk
- Merge safety: additive; nothing is deployed. Rollback: revert the PR.
- Setup: each developer installs one more pinned plugin; the first `buf` run downloads googleapis from buf.build.
- Compatibility: provider (`api`) needs no change to serve the gateway.
- Out of scope: SSE, CORS, rate and body size limits (no route has a body yet), token checks, TLS, OpenAPI output, Dockerfile, CI, any other route.

## 6. Tests
- Unit (`handler/http`): health; error handler (4xx message kept, 5xx generic); header matcher.
- E2E: the gateway composition root against an in-process stub `GreetingService` (the gateway may not import `api`): 200 with name, request fields and `Authorization` received upstream, `Grpc-Metadata-*` not received, 403, 400, upstream down -> 503 with a generic message.
- Manual: run both services and `curl`.
- Layer test: the gateway imports no `api` code and has no business layer folders.
- Commands: `scripts/generate-proto.sh --check`, `scripts/check.sh`.

## Review
`task-reviewer`, and `authz-reviewer` because this is a new entry point to an authorized RPC.

## Changes during implementation (shown to the user)
- S4: `grpc-gateway` also adds `x-forwarded-host` and `x-forwarded-for` metadata, taking a client's `X-Forwarded-*` values into them. `api` reads neither.
- Added `WithDisablePathLengthFallback`, so a form POST cannot reach the GET route (it answers 501).
- `helper/timeout_helper.go` holds the S3 deadline.

- Review round 1: no gRPC response header or trailer reaches the client (S5); tests added for the defaults, the timeouts and "health does not call api".

- Review round 1 (user's decision): `docs/permissions-list.md` now has "Skeleton exceptions": `GET /healthz` is public; `SayHello` and its mock key `greeting.say_hello` are a temporary exception. This replaces "No new permission key" in section 3 only in that the existing key is now recorded.

## Blockers / Next step
None. `task-reviewer`: Accept (round 2). `authz-reviewer`: its one round 2 finding (the health service was missing from "Skeleton exceptions") is fixed as the user chose; the e2e test data race noted by `task-reviewer` is fixed. Neither last fix was re-reviewed. Open for later: check `Host`/`Origin` before a route returns real data or changes state; bound the request body before a route takes one.
