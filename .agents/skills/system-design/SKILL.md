---
name: system-design
description: Stage 2 of the feature SDLC. Produce specs/<feature>/system-design.md with the components to change and Mermaid sequence and data-flow diagrams. Use after requirements are approved.
---

# System design

Input: approved `requirements.md`. Output: `specs/<feature>/system-design.md` from `specs/_templates/system-design.md`.

1. Read `ARCHITECTURE.md`, each affected service's `ARCHITECTURE.md`, and the relevant `docs/*`. Name every component to create, update or delete: service layers, frontend, permission model, infra, third parties.
2. Sequence diagram: communication between services and infrastructure (client -> API handler -> service -> database / third party), including the authorization check, streaming, and the failure paths that change behavior. Do NOT explain detailed logic inside a service.
3. Data-flow diagram where data moves or transforms across stores.
4. Authorization: new or changed actions and who may do them, changes to the permission model, which project rules are touched; for writes across several stores, state the order and how a failure is undone.
5. API contract: routes, bodies and statuses, following the project's API conventions.
6. List the docs that must change in the same PR set (spec first).
7. Skip the diagram only when the feature adds no interaction (state why in the status table).
8. Run `system-design-reviewer`, then gate: user approves.
