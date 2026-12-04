---
name: python-service
description: Implement or change Python backend code following the repo's layered architecture. Use for any task touching a Python service, its tests, or its API.
---

# Implement Python service changes

Source of truth: `docs/harness/layer-structure.md` (the common layer structure), the service's `ARCHITECTURE.md` or README and the project's `CLAUDE.md`. Read them when unsure; this skill is the working checklist.

## Adding an operation: the usual steps
Read `docs/harness/layer-structure.md` first. Skip a step that does not apply. For a case these steps do not cover, decide with "When the steps don't fit" in that doc and write the decision in the task contract.
1. Spec first: update the API contract and the docs the change touches, including who may call it.
2. `domain/model` types and errors; a `domain/gateway` Protocol if there is new outside access.
3. `usecase/`: the operation as a Protocol, with its input and output types (layer-structure.md "Operation signatures").
4. `service/`: implement the use case; dependencies come in through the constructor.
5. `infrastructure/<technology>/`: implement the gateway.
6. `handler/`: decode, convert through `mapper/`, call ONE use case, encode, map errors; register the endpoint.
7. Composition root: wire it. Nothing else builds the graph.
8. Tests: service tests with fakes (no real outside calls), handler tests, mapper tests. Bug fixes: failing test first.

## Rules that bite
- Generated code is never edited by hand; change the source and generate again.
- No ambient or hidden global state; dependencies are explicit arguments.
- Inner layers (`domain`, `usecase`, `service`) import no SDK or framework.

## Done means
The project's check command passes (tests and lint at least). Review your diff against `docs/harness/layer-structure.md`. Docs aligned with the code. For a change to authorization (see `docs/harness/review-rules.md`), run `authz-reviewer`.
