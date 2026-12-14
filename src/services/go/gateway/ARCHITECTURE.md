# gateway service architecture

REST (JSON) edge in front of `api`. It is an edge proxy (`docs/harness/layer-structure.md` "Edge proxy services"): no business rules, no data, no access decisions. Routes and error statuses: `docs/service-contracts.md`.

A request runs `handler/http -> generated grpc-gateway handler (proto/go) -> api over gRPC`.

| Layer | Folder | Files |
| --- | --- | --- |
| handler | `handler/http` | `router.go` (routes, `/healthz`), `helper/error_helper.go` (generic 5xx), `helper/header_helper.go` (drops headers both ways), `helper/timeout_helper.go` (call deadline) |
| composition root | `cmd/gateway` | `wire.go` (the connection to `api`, the server), `main.go` (listener); `wire.go` also reads the environment |

`architecture_test.go` fails on any other layer folder or an import of another service.

## Adding a route

Annotate the RPC in `proto/` (spec first), run `scripts/generate-proto.sh`, register the service in `router.go` if it is new, add the e2e case and the row in `docs/service-contracts.md`.

## Authorization

The gateway checks nothing; `api` does. **Not real protection yet:** `api` stamps a fixed mock actor on every call, so anyone who can reach the gateway is allowed. It binds to `127.0.0.1` by default; set `GATEWAY_ADDR` deliberately to expose it. The connection to `api` is plaintext.

## Run

```bash
cd src/services/go/api && go run ./cmd/api              # 127.0.0.1:50051
cd src/services/go/gateway && go run ./cmd/gateway      # 127.0.0.1:8080; GATEWAY_ADDR, API_TARGET
curl 'http://127.0.0.1:8080/v1/greeting?name=Bo'        # {"message":"hello, Bo"}
```

Not built yet: SSE, CORS, rate and body size limits, TLS.
