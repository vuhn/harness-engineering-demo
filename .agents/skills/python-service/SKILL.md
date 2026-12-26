---
name: python-service
description: Implement or change Python backend code following the repo's layered architecture. Use for any task touching a Python service, its tests, or its API.
---

# Implement Python service changes

Source of truth: `docs/harness/layer-structure.md` (the common layer structure), the service's `ARCHITECTURE.md` or README and the project's `CLAUDE.md`. Read them when unsure; this skill is the working checklist.

## Adding an operation: the usual steps
Read `docs/harness/layer-structure.md` first. Skip a step that does not apply. For a case these steps do not cover, decide with "When the steps don't fit" in that doc and write the decision in the task contract.
1. Spec first: update the API contract and the docs the change touches, including who may call it. For a shared schema (protobuf and the like) change the schema first, then run the project's generate command; import the generated code from the shared place and never copy it into the service (layer-structure.md rule 11).
2. `domain/model` types and errors; a `domain/gateway` Protocol if there is new outside access.
3. `usecase/`: the operation as a Protocol, with its input and output types (layer-structure.md "Operation signatures").
4. `service/`: implement the use case: authorize -> orchestrate through gateways; input shape is validated in the handler (layer-structure.md rule 5), only rules that need stored data are checked here. Dependencies come in through the constructor.
5. `infrastructure/<technology>/`: implement the gateway.
6. `handler/`: decode, convert through `mapper/`, validate the input with the injected validator, call ONE use case, encode, map errors; register the endpoint.
7. Composition root: wire it. Nothing else builds the graph.
8. Tests: service tests with fakes (no real outside calls), handler tests, mapper tests. Bug fixes: failing test first.

## Python layout
- `domain/model/`: one file per business concept; dataclasses and enums with fields and no methods, standard library only. A token, an exception, a factory or a callback type is not a model. Every dataclass in `domain/` lives here. Domain errors in `domain/errors.py`.
- `domain/gateway/<collaborator>_gateway.py`: exactly one Protocol, named for what the domain asks of the collaborator, with business-named methods (not RPC names). A progress sink is a plain callback, not a gateway. `__init__.py` only re-exports.
- `usecase/<operation>.py`: one Protocol named after the operation, verb methods, signatures only. `service/<operation>.py`: its implementation `<Operation>Service`; same file name in both folders. Shared rules: Protocol in `usecase/helper/`, implementation in `service/helper/`.
- `service/prompts/`: prompts and other business text as pure functions (inputs in, text out). `infrastructure/<technology>/` only adapts the technology, including model-specific tuning; its own wire shapes are `infrastructure/entity/<technology>_<shape>.py`, not dicts in the adapter. No loose modules in `infrastructure/`.
- `handler/<transport>/`: one `<domain>_handler.py` per domain (thin methods: decode, call ONE use case, encode through `mapper/`), plus delivery plumbing in `helper/<kind>_helper.py`. Business rules (scores, defaults, summaries) are computed in services, never here.
- `mapper/`: one `<model>_mapper.py` per domain model, converting both ways. No generated message module (`*_pb2` and the like) is imported outside `mapper/`.
- The package root holds only the composition root and the entry point. Nothing imports the composition root; a handler declares its own use-case bundle and the composition root builds it.
- A helper that one service uses is a private method of its class (`_movable`), not a module function. One that several services use is in a module of its own that holds no service, never in the module of one operation (layer-structure.md rule 15).
- No catch-all modules (`utils`, `helpers`, `results`, a growing `__init__`).

## Rules that bite
- Generated code is never edited by hand and never copied into the service; change the schema and generate again.
- Authorize before any work, and fail closed.
- Permission keys come from the permission source named in `CLAUDE.md` (`docs/permissions-list.md`): declare each once as a full-literal constant in `domain/model/`, check the permission and never a role, and test one allowed and one denied caller per key and condition. An unlisted action: stop and ask; the list changes first.
- No ambient or hidden global state (no `ContextVar`); dependencies are explicit arguments: the request context first, a progress callback when needed.
- Inner layers (`domain`, `usecase`, `service`) import no SDK or framework.

## Done means
The project's check command passes (tests and lint at least). Review your diff against `docs/harness/layer-structure.md`. Docs aligned with the code. For a change to authorization (see `docs/harness/review-rules.md`), run `authz-reviewer`.
