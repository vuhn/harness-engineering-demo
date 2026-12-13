# Task <ID>: <title>

Feature: <feature, or none> | Plan row: <ID, or slug> | Deployable: <name> | Endpoint: <route/RPC/page/job> | Est: <h>
Status: draft / approved / implemented / reviewed
Parent docs read (independent task: the source): requirements <ok>, system-design <section>, db-design <section or n/a>, plan <row>

## 1. Task
What changes and why (2-4 sentences). Definition of done (checkable).

## 2. Business logic
New code: the whole flow, step by step. Changed code: before -> after, plus what must stay identical.

Step IDs are append-only: never renumber; a removed step is marked `retired`.

- S1: <validate input -> 400>
- S2: <authorize -> 404 / 403>
- S3: <read / call / write>
- S4: <errors and their statuses>

```mermaid
flowchart TD
  A[Request] --> B{Validate}
  B -- invalid --> E400[400]
  B -- ok --> C{Allowed}
  C -- no --> E403[404 / 403]
  C -- yes --> D[...]
```

### TLA+ model
`n/a: <reason>` for a plain read or CRUD slice. Otherwise `<ID>.tla` + `<ID>.cfg` next to this file; model-checked: yes / no (<why>).
Variables -> repo: <var = table / record / cache>

Each action is one atomic unit in the code. Code that reads then writes with no lock or transaction is two actions.

Naive model first: <invariant broken + short trace>. The control that removes it: <unique index / lock / version check / idempotency key, and where>.

```tla
---- MODULE T0 ----
\* abstract actions from the steps above, incl. failure and concurrent actions
====
```

Atomicity map:
| Action | Code unit that makes it atomic (statement / transaction / external call / not atomic) | Step |
| --- | --- | --- |
| | | |

Guard map:
| Action | Guard and where it lives |
| --- | --- |
| | |

Invariant map (a race invariant needs a concurrency test against the real store):
| Invariant | Test (name) |
| --- | --- |
| | |

## 3. Access
One row per entry point or data access this task adds or changes. Never leave it empty: write `none: <reason>` if the task has none. `public` needs a reason and the user's approval.

| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| | | | | |

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| | | | | |

## 5. Risk
- Merge safety: <dark / additive / flag off>; rollback: <how>
- Authorization / data / concurrency / old-and-new build compatibility:
- Out of scope:

## 6. Tests
- Unit:
- Integration:
- E2E through the real entry point:
- Commands: <project check>, <others>

## Questions answered (only what the parent docs did not)

## Blockers / Next step
<fill in when work stops before the task is finished, or when review findings stay open>
