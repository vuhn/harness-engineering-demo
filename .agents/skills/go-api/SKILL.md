---
name: go-api
description: Implement or change Go backend code following the repo's layered architecture. Use for any task touching a Go service, its commands, or an API route.
---

# Implement Go service changes

Source of truth: `docs/harness/layer-structure.md` (the common layer structure), the service's `ARCHITECTURE.md` and the project's `CLAUDE.md`. Read them when unsure; this skill is the working checklist.

## Adding an operation: the usual steps
Read `docs/harness/layer-structure.md` first. Skip a step that does not apply. For a case these steps do not cover, decide with "When the steps don't fit" in that doc and write the decision in the task contract.
1. Spec first: update the API contract and the docs the change touches, including who may call it. For a shared schema (protobuf and the like) change the schema first, then run the project's generate command; import the generated code from the shared place and never copy it into the service (layer-structure.md rule 11).
2. `domain/model` types and errors; a `domain/gateway` interface method if there is new outside access.
3. `usecase/`: the operation interface and its input and output types (layer-structure.md "Operation signatures"; `ctx context.Context` first).
4. `service/`: validate -> authorize -> orchestrate through gateways.
5. `infrastructure/<technology>/`: implement the gateway; add a migration via `db-design` if the schema changes.
6. `handler/`: decode, convert through `mapper/`, call ONE usecase, encode, map errors; register the route.
7. Composition root: wire it; constructors take interfaces.
8. Tests: service unit tests with fakes, handler tests, integration tests for infrastructure code. Bug fixes: failing test first.

## Go conventions
- One usecase interface per operation, named for the business (`OrderCreator`), one method: `Method(ctx context.Context, in input.X) (output.X, error)`, or only `error`; `X` is the interface name. `ctx` is the only parameter outside `input.X`.
- Inputs live in `usecase/input/<domain>.go`, outputs in `usecase/output/<domain>.go`. An output has its own copied fields and never a `domain/model` type.
- A gateway method with more than 3 parameters after `ctx` takes one `model.<Action><Model>Params`.
- Only the composition root (`wire.go` or the project's equivalent) builds the graph.

## Rules that bite
- Generated code is never edited by hand and never copied into the service; change the schema and generate again.
- Authorize before any work, and fail closed.
- Writes that must succeed together are one transaction; for writes across two systems, state the order and how a failure is undone.

## Done means
The project's check command passes (`go vet`, `go test` at least). Review your diff against `docs/harness/layer-structure.md`. Docs aligned with the code. For a change to authorization (see `docs/harness/review-rules.md`), run `authz-reviewer`.
