# Tasks T6, T7, T8: create and manage, suspend and delete, members

Feature: platform-admin | Plan rows: T6 (T6.1-T6.6), T7 (T7.1-T7.5), T8 (T8.1-T8.7) | Deployables: api, admin, proto (`buf.yaml` only) | Endpoint: seven tenant RPCs, three membership RPCs; tenants and tenant pages | Est: 61.5 h (plan)
Status: approved (user, 2026-12-16), with a commit per step, then push and a PR when the reviews accept
Parent docs read: requirements AC3-AC9, AC12, AC13, AC15, AC16; system-design "Admin and tenant separation", "Authorization", "Writes across Postgres and OpenFGA", "Rules that need stored data", "API contract"; db-design Q4-Q6, Q11, Q14, Q15, locks; plan T6-T8

**Plan change (user, 2026-12-16):** T6, T7 and T8 ship in one PR, to release sooner. It replaces "one task = one PR" and "one contract per task" for these three; recorded in `plan.md` and `docs/harness/decisions.md`. One commit per plan step stays, each passing the project check. T9 is unchanged.

## 1. Task
A platform admin creates, renames, suspends, reactivates and deletes tenants, switches their assistant, and manages their members, on the web. These are the first API writes to OpenFGA.

Done when:
- On the web: create a tenant with a first admin, rename it, switch the assistant, add a member, change the role, remove them, be refused removing the last tenant admin, suspend, reactivate, delete by typing its name. `alice` sees "not allowed".
- `scripts/check.sh` and `make -C src/services/go/api live-test` pass.

Baseline (2026-12-16, `main` at `02a2015`): `scripts/check.sh` passed. `live-test` not run yet.

## 2. Business logic

### Common to every RPC
- S1: the handler reads the bearer token and validates the input (`400`, also without a token). IDs are UUIDs; `name` and `confirm_name` are 1-200 characters without NUL; `role` is `tenant_admin` or `member` (`custom` is `400`).
- S2: authorize the permission on `platform:main` before any other read (`401`, `403`, `503`).
- S3: a store or OpenFGA failure is `503`. An unknown or deleted tenant is `404`.
- S4: record one activity event after a successful commit only, also for a repeat that succeeds.

### The write helper (T6.1)
- S5: `usecase/helper.AccessWriteGuard` runs one unit of work: take the locks, run the operation on the transaction's repositories (never the pool), send its tuple change in one `Write` (3 s timeout, already built), commit.
- S6: an error from the operation writes nothing to either store. A failed `Write` rolls back (`503`). A failed commit is `503` and the tuples stay.
- S7: after a successful `Write`, commit ignores the request's cancellation (bounded by its own timeout), so a client that gives up cannot leave the two stores apart. This narrows the design's window; it adds no new order.

Locks: every operation below except rename takes the shared `access` lock, then the tenant row `FOR NO KEY UPDATE` (create inserts the row instead). The response is read inside the transaction, before the `Write`.

### Tenants
- S8 `CreateTenant`: the admin user must exist (`404`) and be active (`400`). Insert the tenant, its hidden root and depth-0 closure row, and the `tenant_admin` membership (UUIDv7). Write `tenant_admin` and `active`. Assistant off. Answer the tenant with counts 1/1.
- S9 `RenameTenant`: one `UPDATE ... WHERE id = $1 AND deleted_at IS NULL`, setting `updated_at`. No row: `404`. No lock, no tuple.
- S10 `SetTenantAssistant`: upsert `tenant_features` (`assistant`, `enabled`, `updated_by` = caller). Write or delete `assistant_on`, also when nothing changed. Allowed on a suspended tenant.
- S11 `SuspendTenant`: status `suspended`; delete `active`. Repeats succeed and send the delete again.
- S12 `ReactivateTenant`: status `active`; write `active`. Repeats likewise.
- S13 `DeleteTenant`: `confirm_name` must equal the locked row's name byte for byte (`400`, nothing changes). Status `deleted` and `deleted_at`; delete `active`. No row is removed. A second delete is `404`.

### Members
- S14 `ListTenantMembers`: the tenant must exist (`404`). Page by `lower(username)` (50 default, 100 at most, Q6), each with role (`custom` included) and user status. A malformed page token is `400`.
- S15 `AddMember`: user exists (`404`) and is active (`400`). Insert `ON CONFLICT DO NOTHING`; no row inserted: `409` `already_exists`, nothing written. Write the wanted tuple, delete the other.
- S16 `ChangeMemberRole`: no membership: `404`, nothing written. Apply the last-admin rule (S18). Set the role, clear `tenant_role_id`. Write the wanted tuple, delete the other, also when the role is unchanged.
- S17 `RemoveMember`: apply S18, delete the row, delete both tuples. No membership: still delete both tuples, commit, then `404` with no activity event.
- S18 last-admin rule: refuse when the target is an **active** `tenant_admin`, would stop being one, and no other active `tenant_admin` is in the tenant (Q11). `409`, gRPC `ABORTED`, code `last_tenant_admin`, nothing written. A deactivated admin can always be demoted or removed.

### Web app
- S19 (T6.5): "New tenant" on the tenants page: name, and a first admin picked by user search; deactivated results are disabled. A refusal shows the API message and keeps the form; success closes it and reloads the list.
- S20 (T6.6, T7.4): `/tenants/:tenantId`, linked from the list: name, status, counts, rename, assistant switch, suspend or reactivate, delete. Suspend and delete ask for confirmation; delete needs the typed name. `404` or a bad ID shows "Tenant not found."; `403` shows "not allowed". Success of delete returns to the list.
- S21 (T8.5-T8.7): the members on that page: paged, with role and user status; add by user search; change role (only `tenant_admin`, `member`); remove with confirmation. "Already a member" and last-admin messages are shown and nothing on screen changes. Counts reload after a member change.

```mermaid
flowchart TD
  A[RPC] --> V{input valid} -- no --> E400[400]
  V -- yes --> Z{Authorize} -- no --> E4[401 / 403 / 503]
  Z -- yes --> L[begin, lock access, lock tenant]
  L --> C{target ok and rule holds}
  C -- no --> R[rollback: 400 / 404 / 409]
  C -- yes --> S[save rows] --> W{OpenFGA Write}
  W -- fails --> R503[rollback: 503]
  W -- ok --> K{commit}
  K -- fails --> D503[503, tuples stay]
  K -- ok --> LOG[activity event] --> OK[200]
```

### TLA+ model
`T6_T8.tla` + `T6_T8.cfg`; model-checked: yes (TLC 2.19, 2026-12-16; 994 states, no violation).
Variables -> repo: `role` = `tenant_memberships.role`, `status` = `tenants.status`, `tuple` / `active` = OpenFGA tuples, `lock` = tenant row lock, `drift` = a commit that failed after the `Write`. One tenant, two admins, four concurrent requests (demote, remove, suspend, reactivate).

Naive model (`Locked = FALSE`):
- `KeepsAdmin` broken: r1 and r2 both pass the last-admin check before either commits (demote u1, remove u2); the tenant ends with no admin.
- `Agree` broken: suspend and reactivate interleave `Write` and commit, so OpenFGA lacks `active` while Postgres says `active`.

Control: the tenant row lock taken before the check and held to commit (`postgres/unit_of_work.go`, already built). With it, all three invariants hold.

Atomicity map:
| Action | Code unit | Step |
| --- | --- | --- |
| Lock | `SELECT ... FOR NO KEY UPDATE` in the transaction | S5 |
| Check | reads in that transaction (not atomic without the lock) | S18 |
| Write | one OpenFGA `Write` call (at most 4 tuples) | S5 |
| WriteFail | rollback | S6 |
| Commit / CommitFail | `tx.Commit` | S6, S7 |

Guard map:
| Action | Guard and where it lives |
| --- | --- |
| Lock | lock free: Postgres row lock, `Locks.TenantID` |
| Check (member ops) | S18: `if` in the service over a count read in the transaction |
| Write | the operation returned no error: `AccessWriteGuard` |

Invariant map:
| Invariant | Test (name) |
| --- | --- |
| `KeepsAdmin` | `TestIntegrationLastTenantAdminConcurrent` (real Postgres and OpenFGA: two demotions, two removals, demotion with removal; one `200`, one `409`) |
| `Agree` | `TestIntegrationSuspendReactivateConcurrent` (stores agree after concurrent callers) |
| `NoExtraRole` | `TestAccessWriteGuard` (failed `Write` commits nothing; failed commit is `503`), `TestIntegrationWriteFailureRollsBack` (OpenFGA unreachable: rows unchanged) |

Not modelled: two `AddMember` calls for one user. The primary key settles it in one statement (`TestIntegrationAddMemberConcurrent`: one `200`, the rest `409`).

## 3. Access
All checked on `platform:main`, held by `platform_admin`. Every row's denied-case test: no token `401`; `alice` and `bob` `403` with a real and a made-up ID, nothing changed; check down `503`.

| Entry point | Permission key | Extra conditions | Step |
| --- | --- | --- | --- |
| `CreateTenant` | `platform.tenant.create` | - | S8 |
| `ListTenantMembers` | `platform.tenant.view` | - | S14 |
| `RenameTenant` | `platform.tenant.edit` | - | S9 |
| `SetTenantAssistant` | `platform.tenant.assistant.edit` | - | S10 |
| `SuspendTenant` | `platform.tenant.suspend` | - | S11 |
| `ReactivateTenant` | `platform.tenant.reactivate` | - | S12 |
| `DeleteTenant` | `platform.tenant.delete` | - | S13 |
| `AddMember` | `platform.membership.create` | never `custom` | S15 |
| `ChangeMemberRole` | `platform.membership.edit` | never `custom`; not to demote the last active `tenant_admin` | S16, S18 |
| `RemoveMember` | `platform.membership.delete` | not on the last active `tenant_admin` | S17, S18 |
| Tenant pages and dialogs | none: navigation only | `api` decides | S19-S21 |

All keys are listed and already in `openfga/model.fga`. No model, role or condition change; only the "code implements" sentence of `permissions-list.md`.

## 4. Impact
| Endpoint / page | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| Seven `TenantService` RPCs | `tenants`, `tenant_features`, `tenant_memberships`, `document_items`, `document_item_paths`, `users` (read) | new; `501` before | proto, gateway code, list and view | `cmd/api`, live tests, another tenant's rows and tuples untouched |
| Three `MembershipService` RPCs | `tenant_memberships`, `users` (read) | new; `501` before | the user's other memberships | same |
| `UnitOfWork`, `Repositories` | `fga-load` | new repositories | load behavior and its locks | existing tests |
| `apperror` | error interceptor | adds `last_tenant_admin` (`409`), `user_deactivated` (`400`) | other codes | unit tests |
| `GetUser`, user page | memberships | now change through the API | response shape | existing tests |
| `cmd/api` `TestUnbuiltAdminRPCs` | - | only T9 RPCs left | - | test |
| `proto/buf.yaml` (T7.5) | breaking check | drops the temporary ignore | schemas | `buf breaking` |
| Tenants page, `App.tsx` | admin app | button, links, one route | list, filter, paging, home | Vitest |
| Docs | `permissions-list.md`, `service-contracts.md`, `api` and `admin` `ARCHITECTURE.md`, `docs/ARCHITECTURE.md` status, `CLAUDE.md` intro, `decisions.md`, `plan.md`, `README.md` | describe what exists | - | review |

No migration and no gateway change.

## 5. Risk
- Merge safety: additive. Rollback: revert the PR; rows and tuples made meanwhile stay valid and `fga-load` agrees with them.
- **One large PR** (about 60 h of planned work, ten write RPCs): a missed check is easier to hide, and one problem holds back all three features. Mitigation: a commit per step, both reviewers, an access row and tests per RPC.
- Extra access stays possible when a commit fails, or when a `Write` times out after OpenFGA applied it, for add, promote, reactivate and assistant on (design, "Writes across Postgres and OpenFGA"). Repair: the reverse action.
- A transaction holds a database connection while OpenFGA answers (3 s at most).
- A retried `CreateTenant` after a lost answer makes a second tenant: names may repeat and there is no idempotency key.
- Delete cannot be undone through the product.
- Out of scope: restore or purge, custom roles, platform admins and user status (T9), tenant-side routes, any AI feature.

## 6. Tests
- Unit: each service (gomock: refusal reads and writes nothing, not found, rule, tuple change, store failures, activity only on success), the write helper (order, failures, cancel after `Write`), handler and input rules, each mapper function.
- `cmd/api`: each RPC behind the real handlers, services and authorizer with mocked stores.
- Integration (`make live-test`): each RPC against Postgres and OpenFGA with the tenant check before and after (suspend, delete, assistant, membership), member paging, a second tenant untouched, the concurrency tests above, `403` as `alice` and `bob`.
- Web (Vitest): create dialog, tenant page actions and confirmations, members table and actions, error states.
- E2E: `make fga-setup fga-load run`, gateway, `npm run dev`; `curl` of the whole flow as `admin` and `alice`, then the browser check.

## Questions answered (only what the parent docs did not)
Defaults, to confirm at approval:
- S7: commit after a successful `Write` is not cancelled with the request.
- Delete compares the name exactly, with no trimming.
- `SetTenantAssistant`, rename and member changes are allowed on a suspended tenant.
- The members list is a section of the tenant page, not its own route.

## Changes during implementation
- Commits are not one per step everywhere: T6.3 with T6.4, T7.1-T7.3, T8.1-T8.4 and T8.5-T8.7 share a commit, and T6.6 shares one with T7.4.
- `GetTenant`'s response is unchanged; after a member change the page reads the tenant again for its counts.
- Review round 1 (added to S1): every ID in a tenant or membership request is lower-cased in the handler mappers (not in the user mappers, which feed no tuple). Postgres reads an ID in any case, but OpenFGA compares its text, so an upper-case ID removed or demoted the row and left the tuple. Tests: `TestIntegrationUpperCaseIDs`, `TestMappersLowerCaseIDs`. T9's grant and revoke must do the same.
- Review round 1 (added to S7): the OpenFGA write, like the commit, is not cancelled with the request; it keeps its own time limit. Test: `TestAccessWriteGuardWritesWhenTheCallerGoesAway`.
- `TestIntegrationWriteFailureRollsBack` now lets the permission check pass and refuses the `Write` itself.

## Blockers / Next step
Implemented. `task-reviewer` and `authz-reviewer` blocked in round 1 and accepted in round 2; `scripts/check.sh`, `live-test`, `integration-test` and a curl run through the gateway passed. Left: the browser check of the new screens, and merging the PR.
