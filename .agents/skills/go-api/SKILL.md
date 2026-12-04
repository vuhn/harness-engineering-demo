---
name: go-api
description: Implement or change Go backend code following the repo's layered architecture. Use for any task touching a Go service, its commands, or an API route.
---

# Implement Go service changes

Source of truth: `docs/harness/layer-structure.md` (the common layer structure), the service's `ARCHITECTURE.md` and the project's `CLAUDE.md`. Read them when unsure; this skill is the working checklist.

## Adding an operation: the usual steps
Read `docs/harness/layer-structure.md` first. Skip a step that does not apply. For a case these steps do not cover, decide with "When the steps don't fit" in that doc and write the decision in the task contract.
1. Spec first: update the API contract and the docs the change touches, including who may call it.
2. `domain/model` types and errors; a `domain/gateway` interface method if there is new outside access.
3. `usecase/`: the operation interface and its input and output types (layer-structure.md "Operation signatures"; `ctx context.Context` first).
4. `service/`: validate -> authorize -> orchestrate through gateways.
5. `infrastructure/<technology>/`: implement the gateway; add a migration via `db-design` if the schema changes.
6. `handler/`: decode, convert through `mapper/`, call ONE usecase, encode, map errors; register the route.
7. Composition root: wire it; constructors take interfaces.
8. Tests: service unit tests with fakes, handler tests, integration tests for infrastructure code. Bug fixes: failing test first.

## Rules that bite
- Generated code is never edited by hand; change the source and generate again.
- Authorize before any work, and fail closed.
- Writes that must succeed together are one transaction; for writes across two systems, state the order and how a failure is undone.

## Done means
The project's check command passes (`go vet`, `go test` at least). Review your diff against `docs/harness/layer-structure.md`. Docs aligned with the code. For a change to authorization (see `docs/harness/review-rules.md`), run `authz-reviewer`.
