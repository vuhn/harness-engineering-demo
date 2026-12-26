# Source code layer structure

The common target structure of every backend service, in any language. Each service's `ARCHITECTURE.md` shows its own layers and file names and links here; its skill, if it has one, is the "usual steps" checklist for it. Frontend apps are not covered. A service that only proxies another is the one exception, see "Edge proxy services". When this file and a service document disagree, fix the service document or change this standard first (spec first).

## Dependency direction

Dependencies point inward. Outer layers know inner ones, never the reverse.

```text
handler        ->  usecase (interfaces)  ->  domain/model
service        ->  usecase, usecase/helper, domain/gateway, domain/model
infrastructure ->  domain/gateway, domain/model
service, handler, infrastructure -> internal/apperror (see "Application errors")
composition root builds infrastructure, services and handlers and injects them
```

A request runs `handler -> usecase (interface) -> service -> gateway (interface) -> infrastructure -> dependency` (database, queue, third-party API, another service). The handler never sees a service or an adapter; it sees only the usecase interface that the composition root injected.

## Layers

Folder names below are relative to the service's source root. File names and casing follow the language's own style.

**Go services:** the source root is `internal/`, so every layer is under it (`internal/domain/model`, `internal/handler/grpc`), as is `internal/apperror/`. The composition root is `cmd/`, beside `internal/` at the service root, and so are `migrations/`, `seeds/` and `openfga/`. No Go package other than `cmd/` is outside `internal/`; the service's architecture test checks it. `tests/` holds only `_test.go` files, so it is no package the rule covers. An import path written in this file, such as `domain/model`, means `internal/domain/model` in Go.

| Layer | Responsibility | Typical content |
| --- | --- | --- |
| `domain/model` | Business data: entities and value types. Data only, standard library only. Domain errors too, in a service without an application error package. | One file per concept |
| `domain/gateway` | What the business asks of the outside, as interfaces named for the collaborator, with business-named methods (not RPC or SQL names). | One interface per collaborator |
| `usecase` | The operations the service offers, as interfaces with signatures only. Shared rule interfaces (not operations) live in `usecase/helper`. | Operation interfaces, their input and output types, `helper/` |
| `service` | Implements the usecases; all business logic (authorize, orchestrate, order writes, rules that need stored data). It receives input the handler already validated. | One file per operation, `helper/` |
| `infrastructure` | Adapts one technology and implements gateways. The only place an SDK, a driver or a wire format appears. | One folder per technology |
| `handler` | Delivery: decode the request, validate its shape, call ONE usecase, encode the response. Errors are mapped to the transport in one place for all handlers. No business rules. | One folder per transport (HTTP, RPC, queue, CLI), `mapper/`; `interceptor/` for middleware |
| composition root | The only code that names concrete types and builds the graph. No layer imports it. | The wiring and entry point |

Fixtures and tooling that are not a layer (seed data, scripts, command entry points) are not imported by the business layer.

A service that uses an authorization model keeps it in `openfga/`, at the service root beside `migrations/`. No layer imports it.

Integration tests that run a service's commands against their real dependencies (database, authorization store) are in `tests/integration/`, beside the layers (Go: `src/services/go/<name>/tests/integration/`). See "Integration tests".

A service with a database keeps its schema in `migrations/` and its demo data in `seeds/`, at the service root: SQL files (and the tests of them), run by the migration tool from the service's build file. No layer imports them.

## Rules (every service)

1. **Business layer independence.** `domain`, `usecase` and `service` import only the standard library and each other; the one exception is that `service` imports the application error package. No transport or storage SDK, no web framework, no third-party package, and never `infrastructure/`, `handler/` or the composition root. Needing one means a gateway interface in `domain/gateway` implemented in `infrastructure/`.
2. **Dependency injection.** Constructors take interfaces. Services hold no concrete types. Only the composition root builds the graph.
3. **One operation, one usecase, one service file.** A new operation is a usecase interface, a service file with the same name, and wiring. Operations are named for the business (`OrderCreator`, `ReportBuilder`), not the mechanism.
4. **Each domain is separate in every layer** (its own models, gateways, repositories, usecases, services, handlers and routes). Do not merge domains behind a shared `Kind`-style abstraction or a generic service or handler; shared code is only cross-domain rules in `service/helper` and plumbing inside `infrastructure/`.
5. **Handlers are thin.** Decode, validate the input, call one usecase method, encode, and return the error as it is: the error interceptor maps it. Validation is the check of the input's shape (required, length, range, format) and is done in the handler, through a validator that the composition root builds and injects as an interface (rule 2); the handler calls it before the usecase and a failure is an invalid-input application error. The rules are declared on the usecase input type, and the validator is never reached from `domain`, `usecase` or `service` code. DTOs (request and response shapes, protocol messages) are converted only in `mapper/`, one mapper per domain, both directions.
6. **Wire shapes stay out of the business layer.** A technology's own row or wire shape is an `entity` inside `infrastructure/`; `model` is the business data (the word `entity` is reserved for the technology's shape).
7. **Business content is business behavior.** Rules, defaults, scoring, templates and prompts live in `service/`; `infrastructure/` only adapts the technology and its tuning.
8. **Folder names are singular** (`model`, `entity`, `mapper`, `gateway`, `helper`). No catch-all modules (`utils`, `common`, a growing index file). Exceptions: `mocks/`, the generated test doubles of the interfaces beside it (rule 13), and `migrations/` and `seeds/`, which are data outside the layers, and `tests/`, named as Go and most tools expect.
9. **Common code stays in the layer that uses it:** handler helpers under `handler/<transport>/helper/<kind>_helper` (one file per kind, for example streaming), shared business rules as an interface in `usecase/helper` implemented in `service/helper`, infrastructure helpers inside `infrastructure/`, none in `domain/`. Middleware is not a helper: server interceptors live in `handler/interceptor/`, one file per kind.
10. **Explicit dependencies.** Everything an operation needs arrives as a constructor argument or a call argument: the request context (cancellation, request id) first, a progress callback when the run reports progress. No ambient or global state (context variables, singletons, package-level mutable values). Only the composition root reads configuration and environment.
11. **Generated code and shared schemas.** A schema that several services share (protobuf, OpenAPI, event schemas) is the contract, so it is changed first (spec first) and the code is generated from it. Generated code lives in one shared place that the project names in `CLAUDE.md`, never per service. Services import it and never generate it into their own tree or copy it. Nobody edits generated code by hand: change the schema and generate again. Generated message types are wire shapes, so rule 5 applies: they are converted only in `mapper/`. Layout, naming, compatibility and generation of protobuf contracts: `proto-conventions.md` and the `proto-contract` skill.
12. **A service reads as business logic**, in this order: authorize through the shared authorizer helper (fail closed), read and write through gateways, order writes that must succeed together through a shared write helper. Technology formatting (query text, permission tuples, wire payloads) stays in `infrastructure/`, behind the gateway.
13. **Test doubles are generated and sit beside their interface.** A mock of an interface lives in a `mocks/` folder next to it (`usecase/mocks`, `domain/gateway/mocks`), generated by the service's build tool (Go: gomock, `make mock`), never edited by hand and never imported by non-test code. Rule 1 does not apply to `mocks/` folders: they are test tooling and may import the mocking library. The layer test skips them.

14. **Errors are passed up by `infrastructure/` and handled in `service/`.** An adapter returns a dependency's error as it is: it does not wrap, classify or log it. A read of one record that finds none returns `nil, nil` (a list returns an empty list), and the service decides what that means, such as not found. The service turns a failure into an application error where it gets it, with a cause that names the step (`apperror.ErrUnavailable.WithCause(fmt.Errorf("find user: %w", err))`); an error that is already an application error (from the authorizer, the write guard or another function of the service) is returned as it is. `service/` and `handler/` never return a bare `fmt.Errorf` or `errors.New`, nor a dependency's error as it is. The service does not log it: the error interceptor logs it once, with where it was added (see "Application errors"). A delivery without the interceptor, such as an operator command, prints the error it gets. An adapter still returns one for its own refusal (a limit reached, a locked record that is missing), because no dependency error stands behind it.

15. **A helper has one clear owner.** A function that only one service uses is a private method of that service, also when it does not need the receiver. A function that several services of a package use is in a file of its own that holds no service, named for what it holds (`folder.go`), never in the file of one of them. When a second service starts to use a private method, move it out; when only one is left, move it back. A rule that needs its own dependencies, or that several packages share, is a helper interface (rule 9). In Go a check enforces this for unexported functions in `service/` (`architecture_test.go`).

## Integration tests

A test that needs a real dependency and goes through a command (`cmd/`) lives in `tests/integration/`, never in the command's folder.

- It builds the command and runs it as a process, configured by environment and flags only, and checks what a caller sees: the RPC answers, the output, the exit status, the stored data. It does not call the command's functions.
- It may import the service's `internal/` packages to prepare and read data, and to reach a case the command cannot (a small page size, a failing gateway from `mocks/`).
- It works in throwaway databases and stores, never the developer's own, and skips itself when they are not configured, so the project check needs no Docker.
- The service's build file has a target that runs it (Go: `make integration-test`).

Other tests stay beside their code: unit tests, tests of the composition root over mocks (in `cmd/`), and tests of one adapter or of the SQL against the real dependency (in `infrastructure/<technology>/`, `migrations/`, `openfga/`).

## Application errors

A service with a gRPC transport keeps its errors in `internal/apperror/`, outside the layers. An `AppError` holds a kind (which decides the status), a business error code for the client, an optional message that is safe to show, and the cause, which is only logged, with the stack of where it was added. It implements `error` and `GRPCStatus()`.

- `service`, `handler`, `infrastructure` and the composition root import it. `domain` and `usecase` do not.
- It imports no layer. It is the one package the business layer uses that imports a transport library: the error carries its own status, so no handler converts errors. The layer test checks only direct imports, so this is the allowed indirect one; nothing else may be added to the package.
- One server interceptor, in `handler/interceptor/`, answers with the status of the `AppError` inside the error, so wrapping one never adds text to the answer. It is where failures are logged: an `AppError` with a cause with its origin and stack, and any other error, a gRPC status of a dependency included, which it also answers as internal; only the health service keeps its own statuses, and an unimplemented method stays unimplemented. A failure is logged at the level of its status, and one caused by the caller canceling the call is answered as canceled and not logged as an error.
- A server must register that interceptor, and a test of the composition root checks it through a real client. A streaming RPC needs a stream interceptor, added with the first one.

## Separating an audience (`admin/`)

A service may keep the operations of one audience (the platform admin) apart from the rest, in `admin/` subfolders of `handler/<transport>`, `usecase` and `service`, with their own `mapper/`, `input/`, `output/` and `mocks/`. `domain/` and `infrastructure/` stay shared and have no `admin/` folder.

Import rule, checked by the service's architecture test with a planted violation:
- Inside an `admin/` folder, the only imports from `handler/`, `usecase/` and `service/` are `admin/` and `helper/` packages.
- Outside `admin/` folders and the composition root, nothing imports an `admin/` folder.

An edge proxy follows the same rule: its composition root passes the `admin/` registration into the router, which does not import it.

The separation is structural and grants nothing: every admin operation still calls the authorizer.

## Operation signatures

- A usecase method takes the request context first (cancellation, request id), then one input value that carries everything the caller supplies (actor, tenant, ids, body fields). The context is the only parameter outside the input. A streaming or progress callback is the one allowed trailing parameter.
- It returns an output value, an error, or both, as the language does it. Where the language has pointers (Go), every function that returns a struct together with an error returns a pointer, and `nil` with the error, never an empty struct. The output has its own fields, copied from the model, and is not a `domain/model` type, so a handler never sees a model through a usecase.
- Input and output types are grouped per domain (one file or package section per domain), named after the operation. Operations of one domain may share a field set (a "detail" type); each operation's output embeds it.
- Mapping direction: the service maps model to output, and the handler's mapper maps output to the response view and the request body to input.
- Shared rule interfaces in `usecase/helper` (authorizer, write guard, share policy) are rules, not operations, and are exempt from this shape.
- A long run reports progress through a callback that is passed explicitly (rule 10).
- A gateway method has a business name. When it needs more than three parameters besides the context, group them into one type named `<Action><Model>Params`.

## Where things go

| Need | Put it in |
| --- | --- |
| A new outside dependency (a database, a third-party API, another service) | An interface in `domain/gateway`, named for what the domain asks of it; the adapter in `infrastructure/<technology>/` |
| A concept the services pass around | `domain/model` |
| A new error a caller has to tell apart | `internal/apperror`, and its code in the service contract |
| A business operation | A usecase interface, a service file of the same name, wiring in the composition root |
| A rule shared by several operations | An interface in `usecase/helper` implemented in `service/helper`; a small function that only the services of one package share: a file of its own in that package (rule 15) |
| A step of one service | A private method of that service, in its file (rule 15) |
| Input validation (required, length, range, format) | Rules on the usecase input type; checked in the handler by the injected validator (`handler/<transport>/helper/validator_helper`). A rule that needs stored data (uniqueness, a state) is a service rule. |
| A new endpoint, RPC or consumer | A method of the domain's handler (decode, one usecase, encode through `mapper/`), plus its registration |
| Converting a DTO | `mapper/` in the handler, or in the infrastructure client for a response it reads |
| A technology's wire shape | `entity` inside that technology's folder in `infrastructure/` |
| A shared schema (protobuf, OpenAPI, events) | The schema folder named in `CLAUDE.md`; generated code goes to the shared generated folder, never into a service (rule 11) |
| A helper shared by the handlers of one transport (streaming) | `handler/<transport>/helper/<kind>_helper` |
| Middleware around every call (error mapping, request logging): a server interceptor | `handler/interceptor/<kind>_interceptor` |

## Edge proxy services

A service that only translates a protocol and forwards to another service (the REST `gateway`) holds no business rules or data and decides no access. It has two layers:

| Layer | Holds |
| --- | --- |
| `handler/<transport>` | Routing to the generated proxy handlers, `helper/` (error mapping, header and deadline handling) |
| composition root | Configuration, the client connections, the server |

It has no `domain`, `usecase`, `service`, `infrastructure` or data folders, and imports no other service's code, only the shared generated stubs. The generated handlers replace rule 5's decode, usecase call and `mapper/`; rules 2, 9, 10 and 11 apply. Behavior that needs a business layer or a store (for example a shared rate limit) adds that layer under the normal rules, or belongs in the service behind the proxy.

## When the steps don't fit (edge cases)

A service's "usual steps" cover the common new operation. For anything else (changing existing code, streaming, a helper shared by operations, a gateway that spans domains, a cross-service change) decide in this order, and write the decision in the task contract:

1. Name the business concept first. Which `domain/model` type or `domain/gateway` owns it? If none does, that is the first thing to add.
2. Pick the layer by responsibility (the "Layers" table), not by the nearest similar file.
3. Check the dependency direction (rule 1). If the code needs an SDK or another layer's concrete type, add a gateway or helper interface instead.
4. Keep domains separate (rule 4). Shared logic goes only in `service/helper` or `usecase/helper`, never in a generic service or a shared abstraction.
5. Still unsure: choose the smaller change, say what you assumed, and ask at the contract gate.

Touching existing code: change only what the task needs; do not move or rename files outside the task's scope.
