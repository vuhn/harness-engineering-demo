# gateway service architecture

REST (JSON) edge in front of `api`. It is an edge proxy (`docs/harness/layer-structure.md` "Edge proxy services"): no business rules, no data, no access decisions. Routes and error statuses: `docs/service-contracts.md`.

A request runs `handler/http -> generated grpc-gateway handler (proto/go) -> api over gRPC`.

`handler/` is under `internal/`; `cmd/` is at the service root (`layer-structure.md` "Go services").

| Layer | Folder | Files |
| --- | --- | --- |
| handler | `handler/http` | `router.go` (sign-in, the `/v1/tenants...` routes, `/healthz`), `admin/register.go` (the `/v1/platform/...` routes, passed into the router by `cmd/gateway`; the router does not import it), `helper/error_helper.go` (generic 5xx; links `errdetails` so the error code of `api` can be written as JSON), `helper/header_helper.go` (drops headers both ways), `helper/timeout_helper.go` (call deadline), `helper/body_helper.go` (1 MiB body limit) |
| composition root | `cmd/gateway` | `wire.go` (the connection to `api`, the server), `main.go` (listener, signals), `serve.go` (serving and shutdown); `wire.go` also reads the environment |

`architecture_test.go` fails on any other layer folder, an import of another service, or an import across the `admin/` separation.

The router registers every service of `proto/core/v1`: `AuthService`, `TenantService`, `MemberService`, `RoleService`, `FolderService`, `UploadService`, `DocumentService` and `CommentService`. A route whose RPC `api` does not serve yet answers `501`; today that is every one inside a tenant except those of `FolderService`.

## Shutdown

`cmd/gateway` stops on `SIGINT` or `SIGTERM`: it takes no new request, gives those in flight 10 seconds, closes the rest, then closes the connection to `api`. A second signal ends the process at once.

## Adding a route

Annotate the RPC in `proto/` (spec first), run `scripts/generate-proto.sh`, register the service in `router.go` (an admin service in `admin/register.go`) if it is new, add the e2e case and the row in `docs/service-contracts.md`.

## Authorization

The gateway checks nothing; `api` does: it takes the caller from the `Authorization` header, which the gateway forwards. It binds to `127.0.0.1` by default; set `GATEWAY_ADDR` deliberately to expose it. The connection to `api` is plaintext.

## Run

```bash
make -C src/services/go/api run                         # 127.0.0.1:50051
cd src/services/go/gateway && go run ./cmd/gateway      # 127.0.0.1:8080; GATEWAY_ADDR, API_TARGET
curl -d '{"username":"admin","password":"demo-password"}' http://127.0.0.1:8080/v1/auth/login
curl -H 'Authorization: Bearer <access_token>' http://127.0.0.1:8080/v1/platform/tenants
curl -H 'Authorization: Bearer <access_token>' http://127.0.0.1:8080/v1/tenants          # the caller's own
```

Request bodies are limited to 1 MiB and reading a request to 10 seconds; REST JSON uses the proto field names. Sign-in is rate limited by `api`. Not built yet: SSE, CORS, TLS.
