# System design: <feature>

## Components changed
| Component | Change (create / update / delete) | Why |
| --- | --- | --- |
| <service> | | |
| <frontend> | | |
| permission model | | |
| infra / third party | | |

## Sequence diagram
Communication between services and infrastructure only, not business logic. Include the authorization check and the failure paths that change behavior.

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Client
    participant API
    participant DB as Database
    User->>Client: action
    Client->>API: request
    API->>API: authorize
    API->>DB: write
    API-->>Client: 201
```

## Data flow
```mermaid
flowchart LR
    A[source] --> B[transform] --> C[store]
```

## Authorization
Permission keys used (from `docs/permissions-list.md`), new or changed actions, who may do them, permission model changes, project rules touched.

## API contract
Routes, request and response, status codes.

## Docs to update in the same change
-

## Risks and alternatives rejected
-
