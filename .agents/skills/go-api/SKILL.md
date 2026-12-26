---
name: go-api
description: Implement or change Go backend code following the repo's layered architecture. Use for any task touching a Go service, its commands, or an API route.
---

# Implement Go service changes

Source of truth: `docs/harness/layer-structure.md` (the common layer structure), the service's `ARCHITECTURE.md` and the project's `CLAUDE.md`. Read them when unsure; this skill is the working checklist.

## Adding an operation: the usual steps
Layer folders are under the service's `internal/` (`internal/domain/model`, ...); `cmd/`, `migrations/`, `seeds/` and `openfga/` are at the service root. Paths below leave `internal/` out, except where written.

Read `docs/harness/layer-structure.md` first. Skip a step that does not apply. For a case these steps do not cover, decide with "When the steps don't fit" in that doc and write the decision in the task contract.
1. Spec first: update the API contract and the docs the change touches, including who may call it. For a shared schema (protobuf and the like) change the schema first, then run the project's generate command; import the generated code from the shared place and never copy it into the service (layer-structure.md rule 11).
2. `domain/model` types; a new error in `internal/apperror` with its code in `docs/service-contracts.md`; a `domain/gateway` interface method if there is new outside access.
3. `usecase/`: the operation interface and its input and output types (layer-structure.md "Operation signatures"; `ctx context.Context` first).
4. `service/`: authorize -> orchestrate through gateways. Input shape is already validated by the handler; only rules that need stored data are checked here.
5. `infrastructure/<technology>/`: implement the gateway; add a migration via `db-design` if the schema changes.
6. `handler/`: decode, convert through `mapper/`, validate the input with `h.validator.Validate(ctx, in)`, call ONE usecase, encode, return the error as it is; register the route. Put the `validate:"..."` tags on the `usecase/input` type.
7. Composition root: wire it; constructors take interfaces.
8. Tests: service unit tests and handler tests use gomock mocks (see "Unit tests"), integration tests for infrastructure code. A test that runs a command against real dependencies goes in the service's `tests/integration/`, not in `cmd/` (layer-structure.md "Integration tests"; run `make integration-test`). Bug fixes: failing test first.

## Go conventions
- One usecase interface per operation, named for the business (`OrderCreator`), one method: `Method(ctx context.Context, in input.X) (*output.X, error)`, or only `error`; `X` is the interface name. `ctx` is the only parameter outside `input.X`.
- A function that returns a struct with an error returns a pointer, and `nil` with the error, never an empty struct.
- Inputs live in `usecase/input/<domain>.go`, outputs in `usecase/output/<domain>.go`. An output has its own copied fields and never a `domain/model` type.
- A gateway method with more than 3 parameters after `ctx` takes one `model.<Action><Model>Params`.
- A helper that one service uses is a private method of its struct (`func (s *FolderMoverService) movable(...)`), not a package function. One that several services use is in a file of its own that holds no service (`folder.go`), never in the file of one operation (layer-structure.md rule 15). Before you finish, check who calls each helper you added or moved; `architecture_test.go` fails on a misplaced one in `service/`.
- Only the composition root (`wire.go` or the project's equivalent) builds the graph, including the validator it injects into every handler (`handler/<transport>/helper.Validator` interface, implemented with `go-playground/validator`). Validator errors become `apperror.ErrInvalidInput`.
- Errors are `apperror.AppError` (layer-structure.md "Application errors"). A dependency's error becomes one in `service/`, on the line that gets it: `return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find user: %w", err))`. One that is already an `AppError` is returned as it is (`return nil, err`). Never return a bare `fmt.Errorf` or `errors.New` from `service/` or `handler/`. Never build a gRPC status in a handler. Add the cause with `WithCause`, and put only text that is safe to show in `WithMessage`.

## Production practices
Examples and details: [references/best-practices.md](references/best-practices.md). Read it when a task touches any of these.
- `main` calls `run() error` and nothing more; diagnostics (pprof) are off unless an environment variable turns them on.
- The server and its tests share one wiring path.
- A long-running process shuts down on `SIGINT`/`SIGTERM`: drain calls, then close dependencies, under a timeout.
- Every goroutine has an owner that knows how it ends and waits for it. A publisher never blocks on a slow subscriber, and its drop policy is written down.
- Test concurrency with `testing/synctest` and `goleak`, not `time.Sleep`; run `go test -race` on changed packages (the project check does not).
- `loadConfig` is the only reader of the environment and fails at startup, naming the setting.
- Never log a password, token, key or `authorization` header.

## Unit tests (gomock)
- Use `go.uber.org/mock` (gomock). Mocks of the service's interfaces (gateways, usecases, `usecase/helper`, the handler `Validator`) are generated by `make mock` (service folder Makefile) into a `mocks/` folder beside each interface (`usecase/mocks`, `domain/gateway/mocks`, ...), package `mocks`; `mockgen` is pinned by the `tool` line in the service's `go.mod`. Never hand-write a fake of those interfaces and never edit `*_mock.go` (`.agents/generated-paths` blocks it).
- A new interface a test must replace: add its source file to `MOCK_SOURCES` in the service's `Makefile`, run `make mock`, commit the output. The project check runs `make mock-check` and fails on drift.
- In a test: `ctrl := gomock.NewController(t)`, `<name>mocks.NewMockX(ctrl)` (import alias per folder, e.g. `usecasemocks`), `EXPECT()` each call with its arguments and `Return`. A call with no expectation fails the test, which is how "denied callers never reach the gateway" is asserted; use `gomock.InOrder` when the order is the rule. Match real argument values, not `gomock.Any()`, except for `ctx`.
- Table tests are a `map[string]xCase` of cases. Declare the case, and the mocks struct, as named types at the top of the test function that uses them (`type sayHelloCase struct {...}` inside `func TestSayHello`), never an inline `map[string]struct{...}`; move a type to package level only when a second test uses it. Every case carries its own mock setup as a field, `setup func(m xMocks)`, whose body is that case's explicit `EXPECT()` calls in the order of the real flow (`gomock.InOrder` when order is the rule). The loop is straight-line: create the controller and mocks, `tc.setup(m)`, call the code, assert. The loop body has no `if`/`else` or `switch` that adds, skips or shapes expectations, and no per-case flags (`callsGateway: true`); with ten sequential calls such branching is unreadable. Repeating expectations across cases is fine; clear beats DRY. A call with no expectation fails the test, so "the gateway is not called after a denial" is shown by leaving that mock without an expectation (name the case for it). Group the mocks in a small struct (`sayHelloMocks`) so `setup` takes one argument.
- This applies to every unit test, with or without mocks: a test with nothing to mock has no `setup`, only the named case type and the map (inputs and wanted values). Assert the same fields in every case (`wantErr`, `wantCode`, the exact `wantMsg`); a value that only some cases check is still a field (empty when unused), never an `if` in the loop. A behavior that needs a different assertion (for example "the error does not echo the input") is its own test, not a branch. Table tests are for scenarios of one behavior; keep one-case tests as a one-case map for consistency.
- Check a rule test by temporarily breaking the code both ways (call the gateway before authorizing; never call it after a pass) and seeing it fail.
- Mocks never replace the thing under test, a mapper or other pure code, or the real store in an integration or race test; the e2e test uses the real composition root (over mocks in `cmd/`, or as the built command in `tests/integration/`).

## Rules that bite
- Every mapper function has its own unit test in the `mapper/` folder, checking every field (include an empty or nil input). A handler test does not replace it.
- Generated code is never edited by hand and never copied into the service; change the schema and generate again.
- Authorize before any work, and fail closed.
- Permission keys come from the permission source named in `CLAUDE.md` (`docs/permissions-list.md`): declare each once as a full-literal constant in `domain/model`, check the permission and never a role, and test one allowed and one denied caller per key and condition. An unlisted action: stop and ask; the list changes first.
- Writes that must succeed together are one transaction; for writes across two systems, state the order and how a failure is undone.

## Done means
The project's check command passes (`go vet`, `go test` at least). Review your diff against `docs/harness/layer-structure.md`. Docs aligned with the code. For a change to authorization (see `docs/harness/review-rules.md`), run `authz-reviewer`.
