# Task api-skeleton: Go gRPC service skeleton `api`

Feature: none (independent; no parent specs) | Plan row: api-skeleton | Deployable: api (Go) | Endpoint: gRPC `GreetingService.SayHello` | Est: 3h
Status: implemented (approved by the user)
Parent docs read: none (prompt); `docs/harness/layer-structure.md`, `layer-checklist.md`, `proto-conventions.md`, skills `go-api`, `proto-contract`

## 1. Task
Create the first Go service `api` in `src/services/go/api` with every layer of `layer-structure.md`, running on mock data. One RPC, `SayHello`, returns the message `hello`. It includes the shared proto contract (`proto/`), its committed Go stubs and the generate script, because a gRPC handler cannot exist without them. Fills the `CLAUDE.md` placeholders this needs (commands, schema folder, generated folders).

Done when: the project check passes (`buf lint`, `buf breaking` skipped with a note because the base has no `proto/`, generate `--check`, `go vet`, `go test`, layer-import test), the server starts and the e2e test through a real gRPC client returns `hello`, and the layer-import test proves no business-layer rule breaks.

Decisions taken by the user: proto file is `proto/core/v1/core.proto`, package `vuhn.demo.api.v1`. Assumptions made by me (change on request): service `GreetingService`, RPC `SayHello`, domain `greeting`.

**Deviation from `proto-conventions.md` rule 1 (directory = package).** `proto/core/v1` does not match `vuhn.demo.api.v1`, so `buf lint` fails `PACKAGE_DIRECTORY_MATCH`. Handled by one `except` in `buf.yaml` with a written reason, plus an entry in `docs/harness/decisions.md`. The convention doc warns that short directory names can collide; accepted by the user.

## 2. Business logic
- S1: decode `SayHelloRequest{name}` (mapper -> `input.SayHello{Actor, Name}`).
- S2 (moved to the handler, see changes): the handler calls the injected `Validator` (`h.validator.Validate(ctx, in)`, go-playground tags on `input.SayHello`): `name` at most 100 characters, else `InvalidArgument`, and the usecase is not called. Empty name is allowed (greets the world). Then the handler calls ONE usecase `Greeter.SayHello`.
- S3: service (first step) authorizes through `helper.Authorizer` (fail closed): error or deny -> `PermissionDenied`.
- S4: service reads the greeting template through gateway `GreetingProvider.Greeting(ctx)` (mock adapter returns `hello`), builds the text, returns `output.SayHello{Message}`.
- S5: mapper encodes `SayHelloResponse{message}`; error mapper turns domain errors into gRPC codes (`ErrInvalidInput` -> InvalidArgument, `ErrForbidden` -> PermissionDenied, other -> Internal).

```mermaid
flowchart TD
  A[gRPC SayHello] --> B[handler/grpc: mapper to input]
  B --> C[usecase.Greeter]
  C --> D{S2 valid}
  D -- no --> E1[InvalidArgument]
  D -- yes --> F{S3 Authorizer}
  F -- deny --> E2[PermissionDenied]
  F -- allow --> G[gateway GreetingProvider]
  G --> H[infrastructure/mock]
  H --> I[output Message hello]
  I --> J[mapper to response]
```

### TLA+ model
n/a: a stateless read, no concurrency or ordering.

## 3. Access
| Entry point / data access | Who may do it | Step that checks it | Denied-case test |
| --- | --- | --- | --- |
| `GreetingService.SayHello` | Any actor the `Authorizer` allows. Skeleton wiring uses a mock authorizer that allows the mock actor `mock-user` and denies everything else. No real permission model exists yet; real rules come with the first real feature. The actor arrives as an input field, set by the handler from a fixed mock value (no real authentication in the skeleton). | S3 | `service/greeter_test.go`: denying authorizer -> `ErrForbidden`, gateway not called; authorizer error -> deny (fail closed); `handler/grpc` test: denied -> `PermissionDenied` |

Note for approval: the RPC is not public; the allow-all is limited to the mock actor and is replaced when a permission source exists. Say so if you want `public` instead.

## 4. Impact
| Endpoint / RPC | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `GreetingService.SayHello` (new) | no callers | new | nothing else exists | e2e: start server, call with a gRPC client test -> `hello` |
| `proto/` (new), `proto/go` (generated) | none | new | none | `generate --check` passes |
| `CLAUDE.md`, `.agents/generated-paths`, `docs/harness/decisions.md` | harness | fill placeholders for the new service | other rules unchanged | diff |

## 5. Risk
- Merge safety: additive, new folders only, nothing deployed or called; rollback: revert the PR.
- Authorization: mock authorizer only (see section 3). Data: none (mock). Concurrency: none. Compatibility: `v1` is new.
- Rollout order: provider first; no callers.
- Out of scope: real database or gateways, real authentication, Dockerfile, CI, config files, health service beyond the standard `grpc.health.v1`, a second domain, the Python side.

### Layout (`src/services/go/api`, module `github.com/vuhn/harness-engineering-demo/api`)
```text
domain/model/greeting.go            Greeting{Text}; errors.go: ErrInvalidInput, ErrForbidden
domain/gateway/greeting_provider.go GreetingProvider.Greeting(ctx) (model.Greeting, error)
usecase/greeter.go                  Greeter.SayHello(ctx, input.SayHello) (output.SayHello, error)
usecase/input/greeting.go           SayHello{Actor, Name}
usecase/output/greeting.go          SayHello{Message string}
usecase/helper/authorizer.go        Authorizer.Authorize(ctx, actor string, action string) error
service/greeter.go                  GreeterService (S2-S4)
service/helper/authorizer.go        MockAuthorizer-free rule implementation: allows listed actors
infrastructure/mock/greeting_provider.go   mock data "hello"
handler/grpc/greeting_handler.go    one method, one usecase call
handler/grpc/mapper/greeting_mapper.go     request->input, output->response (only place importing stubs)
handler/grpc/helper/error_helper.go        error -> status
cmd/api/main.go + wire.go           composition root, the only place naming concrete types
ARCHITECTURE.md                     layers and files of this service
layer_test.go                       import rules test (rule 1, 5, 11)
```
Authorizer: interface in `usecase/helper`, rule implementation `AllowListAuthorizer` in `service/helper` (allowed actors passed by the composition root, which is where `mock-user` is configured).

Proto/tooling: `proto/buf.yaml`, `proto/buf.gen.yaml`, `proto/core/v1/core.proto`, `proto/go/` (own `go.mod`, stubs committed), `go.work` joining `proto/go` and `src/services/go/api`, `scripts/generate-proto.sh` with `--check`, `.agents/generated-paths` lists `proto/go/`, `docs/service-contracts.md` (call map, error model, 5s deadline, health service, `x-request-id` metadata).

## 6. Tests
- Unit: service (valid, too-long name, deny, authorizer error, provider error), authorizer helper, mapper both directions, error helper mapping.
- Integration: none (no real technology); infrastructure mock has a trivial test.
- E2E through the real entry point: in-process gRPC server on a free port, real client, `SayHello` -> `hello`; denied actor -> `PermissionDenied`; long name -> `InvalidArgument`.
- Layer test: parse imports; fail if `domain`/`usecase`/`service` import anything outside the standard library or each other, or if a stub import appears outside `mapper/` and the composition root.
- Commands: `scripts/generate-proto.sh --check`, `buf lint`, `go vet ./...`, `go test ./...` in the api module, single project check script `scripts/check.sh` (recorded in `CLAUDE.md`).

## Changes during implementation (shown to the user)
- Stubs are imported by `handler/grpc` (method signatures need the generated types; conversion stays in `mapper/`) and `cmd/api`, not only `mapper/` and the composition root. The layer test enforces this.
- S4 builds `hello` for an empty name and `hello, <name>` otherwise.
- No `grpcurl`/reflection: verified by the e2e test with a real client. `x-request-id` metadata and an invariant script are not implemented (docs say so).
- Composition root config has `actor` (caller identity) and `allowedActors` (allow list), so the denied case is testable end to end.
- Added `scripts/check.sh` as the project check; `buf breaking` is skipped with a printed note because `main` has no `proto/`.

- Follow-up (user request): Python stubs added. `proto/python/pyproject.toml` + `uv.lock` pin `grpcio-tools==1.76.0`; `scripts/generate-proto.sh` writes `proto/python/core` and `--check` covers both languages; `proto/python/core/` is in `.agents/generated-paths`. Python import root is `core.v1` (follows the directory, see `docs/service-contracts.md`). No Python service consumes it yet. Needs `uv` in the project check.

- Follow-up (user request): input validation moved from the service to the handler. Standard changed first: `layer-structure.md` (layers table, rules 5 and 12, where-things-go), `layer-checklist.md` (items 5, 13), skills `go-api` and `python-service`. Code: `handler/grpc/helper/validator_helper.go` (`Validator` interface, `StructValidator`), built in `cmd/api/wire.go` and injected into `GreetingHandler`; the service no longer validates. Tests: `validator_helper_test.go`, handler test that an invalid input never reaches the usecase, e2e too-long name still `InvalidArgument`; the service no longer tests length. Order for an unauthorized caller with an invalid name: `InvalidArgument` (validation runs before authorization).
- Follow-up (user request): Go unit tests use gomock (`go.uber.org/mock`). `src/services/go/api/Makefile` (`make mock`, `make mock-check`, `mockgen` pinned as a `tool` in `go.mod`) generates mocks into a `mocks/` folder beside each interface (`usecase/mocks`, `usecase/helper/mocks`, `domain/gateway/mocks`, `handler/grpc/helper/mocks`); `*_mock.go` is in `.agents/generated-paths`; `scripts/check.sh` runs `make mock-check`. Because those folders are inside business layers, `layer-structure.md` rule 13 exempts `mocks/` from rules 1 and 8 and `architecture_test.go` skips them. Service and handler tests use the mocks; hand-written fakes are gone. (An earlier version used a `scripts/generate-mock.sh` and a central `mock/` package; replaced at the user's request.)
- Follow-up (user request): Go module path changed to `github.com/vuhn/harness-engineering-demo/api` (see `decisions.md`); imports, mocks (regenerated) and the layer test updated.

## Questions answered
- Proto scope: include in this task (user). Package directory: `proto/core/v1/core.proto`, package `vuhn.demo.api.v1` (user). Access: mock authorizer (my default, the user did not answer).

## Blockers / Next step
Waiting for approval of this contract. After approval: create branch `feat/api-skeleton`, implement, run `task-reviewer` and `authz-reviewer` (touches an authorization entry point).
