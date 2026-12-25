# Plan: <feature>

Base branch: <main (default) | integration branch: why a breaking change cannot be made safe, scope, exit, how it stays fresh>. Every task keeps it green and running when merged (see `.agents/skills/plan-tasks`).

## Strategy
- Delivery pattern: <additive / dark launch / strangler / expand-backfill-contract>, and how new code stays unreachable until complete.
- Cutover: <how and per flow and environment each switch is flipped>; rollback: <unset X / flip flag / revert>.
- Soak gate before contract tasks: <measurable conditions and the owner>.
- Baselines recorded before the first behavior-touching task: <smoke tests, test inventory>.

## Endpoint inventory
| Deployable | Endpoint / RPC / page / job | New or changed | Slice task |
| --- | --- | --- | --- |

## Infrastructure / third-party changes
One row per resource per environment; production last, behind a gate.
| Item | Environment | create / update / delete | Notes (safe default so early merge is harmless) | Task |
| --- | --- | --- | --- | --- |

## Tasks
Types: S skeleton, E endpoint slice, M migration, I infra (one environment), F switch, C contract/cleanup, D docs. One task = one PR = one deployable x one endpoint; 15-30 min review. Slice by endpoint, not by layer.

Status: `todo`, `in progress`, `built` (code finished and reviewed, not merged or not fully verified), `done` (merged and verified). `build-task` updates it.

The Description column is the ticket's one-line Summary. The full ticket is under "Task descriptions". See "Writing the Description" in `.agents/skills/plan-tasks`.

| ID | Status | Type | Deployable | Endpoint / slice | Description | Est (h) | Depends on | Merge safety (state of base after merge) | E2E test | Rollback |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | todo | E | <service> | <route> | <one-line summary> | <h> | - | <state> | <test> | <rollback> |

Total estimate: <h>. Critical path: <T1 -> T3>. Parallel: <tasks>.

## Task descriptions

### T1: <title>
**Summary:** <what the caller or user gets; name the route, RPC, page or job>

**Context:** <why this task exists, what it builds on, who uses it next>

**Requirements & Acceptance Criteria:**
- <a checkable outcome, with its limits and errors (AC<n>)>
- <who may use it; standard authorization conventions apply>
- <an edge case or failure the task must handle>

**Out of scope:** <what belongs to another task (T<n>)>

## DB design coverage
One row per item of `db-design.md` (skip only when DB design is skipped).
| db-design item | Task | Proof (test / lint / dry run / query) | Rollout per environment (backup, apply, verify, rollback) |
| --- | --- | --- | --- |

## Merge sequence walk
After T1: <state>. After T2: <state>.

## Release order
<when each switch and each environment's infra goes live, and the verification after each>

## Test plan
Coverage only; the detailed cases are in `testcases.md` and results in `test-runs/`.

| Step (exact actions) | Actor | Acceptance criteria | Expected result | Gates which task |
| --- | --- | --- | --- | --- |

## Risks
-
