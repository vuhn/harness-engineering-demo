# Task T9: platform admins and user status

Feature: platform-admin | Plan row: T9 (T9.1-T9.7) | Deployables: api, admin, docs | Endpoint: `GrantPlatformAdmin`, `RevokePlatformAdmin`, `DeactivateUser`, `ReactivateUser`; user page, platform admins page | Est: 23 h (plan)
Status: approved (user, 2026-12-16), with a commit per step, then push and a PR when the reviews accept. Implemented and reviewed. Changes made after review round 1 approved (user, 2026-12-17): S12, S9 (reactivate takes the lock), the matching lock table of `db-design.md` and note in `system-design.md`, and one new rule in `permissions-list.md`
Parent docs read: requirements AC2-AC4, AC11, AC14-AC16; system-design "Authorization", "Writes across Postgres and OpenFGA", "Rules that need stored data", "API contract"; db-design Q12, Q15, locks; plan T9; T6-T8 contract (ID spelling)

## 1. Task
A platform admin grants and revokes `platform_admin` and deactivates and reactivates users, on the web. It is the last task of the feature, so it also brings the system documents up to date.

Done when:
- On the web: grant and revoke the role, deactivate a signed-in user (their next request is `401`), reactivate them, be refused revoking or deactivating the last active admin.
- `scripts/check.sh`, `make -C src/services/go/api live-test` and `integration-test` pass.

Baseline (2026-12-16, tree of `85e1aa5`): `scripts/check.sh` passed. `live-test` not run yet.

## 2. Business logic

### Common to the four RPCs
- S1: the handler reads the bearer token and validates `user_id` as a UUID (`400`, also without a token). The mapper lower-cases it, so that a tuple always names the row's object.
- S2: authorize the permission on `platform:main` before any other read (`401`, `403`, `503`).
- S3: a store or OpenFGA failure is `503`. An unknown user is `404`, nothing written.
- S4: record one activity event after a successful commit only, also for a repeat that succeeds.

All four run in the existing `AccessWriteGuard`, with the shared `access` lock, then the `platform_admins` advisory lock. The user is read, and the response built, inside that transaction.

- S12 (added after review round 1): once it holds the lock, each operation checks the caller again (`Authorizer.Confirm`: still active, still holds the key; `401`, `403`, `503`) before it reads the target. The user is read through the transaction, so queued requests take no second connection. Without this, a request that passed S2 before the caller was revoked or deactivated could grant or reactivate them again.

### Operations
- S5 `GrantPlatformAdmin`: a deactivated user is `400` `user_deactivated`. Insert the `platform_admins` row `ON CONFLICT DO NOTHING`. Write the `platform_admin` tuple, also when the row was there. Answer the user with `platform_admin: true`.
- S6 `RevokePlatformAdmin`: apply S8. Delete the row. Delete the tuple, also when there was no row (repairs a failed commit), and answer `200` with `platform_admin: false`.
- S7 `DeactivateUser`: apply S8. Set `status = 'deactivated'`, `updated_at`. **No tuple and no `platform_admins` row changes.** A repeat succeeds. A tenant's last `tenant_admin` may be deactivated.
- S8 last-admin rule: refuse when the target is an **active** platform admin and no other active platform admin exists (Q12). `409`, gRPC `ABORTED`, code `last_platform_admin`, nothing written. Oneself included; a deactivated admin can always be revoked, and deactivated again.
- S9 `ReactivateUser`: `UPDATE users SET status = 'active', updated_at = now() ... RETURNING` in the transaction (changed after review round 1: it was lock-free, on the pool, so that S12 could not apply). No tuple. A repeat succeeds. A platform admin who was not revoked is an admin again.

Already built and unchanged: the authorizer refuses a deactivated user with `401` on the next request, and sign-in answers them like a wrong password (AC11).

### Web app
- S10 (T9.5): the user page gets "Deactivate user" (asks first) or "Reactivate user". The status shown follows the answer. A refusal (`409`) is shown and the user stays active. Deactivating oneself makes the next request `401`, which returns to sign-in.
- S11 (T9.6): a "Platform admins" page at `/admins`, and its menu entry enabled. It lists `ListUsers?platform_admin=true`, paged, with each status. Grant: pick a user by search (deactivated ones disabled). Revoke: asks first; the last-admin message is shown and the row stays. After a change the list is loaded again; after revoking oneself that load is `403` and the page shows "not allowed".

```mermaid
flowchart TD
  A[grant / revoke / deactivate / reactivate] --> V{input valid} -- no --> E400[400]
  V -- yes --> Z{Authorize} -- no --> E4[401 / 403 / 503]
  Z -- yes --> L[begin, lock access, lock platform_admins]
  L --> R2{caller still allowed} -- no --> E4
  R2 -- yes --> U{user exists} -- no --> E404[404]
  U -- yes --> C{rule holds} -- no --> R[rollback: 400 / 409]
  C -- yes --> S[save row or status] --> W{OpenFGA Write, grant and revoke only}
  W -- fails --> R503[rollback: 503]
  W -- ok or none --> K{commit}
  K -- fails --> D503[503, a sent tuple stays]
  K -- ok --> LOG[activity event] --> OK[200]
```

### TLA+ model
`T9.tla` + `T9.cfg`; model-checked: yes (TLC 2.19, 2026-12-17, in an `eclipse-temurin:21-jre` container; 12226 distinct states, no violation).
Variables -> repo: `row` = `platform_admins`, `status` = `users.status`, `tuple` = the OpenFGA `platform_admin` tuple, `lock` = the `platform_admins` advisory lock, `drift` = a commit that failed after a `Write`, `stale` = a change made by a caller who was no longer an active admin. Two admins and one other user; five concurrent requests, each with a caller (revoke, deactivate, grant, revoke, and a reactivate of oneself).

Naive models:
- `Locked = FALSE`, `KeepsAdmin` broken: "revoke u1" and "deactivate u2" both pass the last-admin check before either commits.
- `Locked = FALSE`, `Agree` broken: grant and revoke of one user interleave `Write` and commit.
- `Recheck = FALSE`, `NoStaleActor` broken: a request authorized before the caller lost the right takes effect afterwards. The first version of the model had no caller and could not show this; review round 1 did.

Controls: `pg_advisory_xact_lock(platform_admins)` held to commit, and S12 under it.

Atomicity map:
| Action | Code unit | Step |
| --- | --- | --- |
| Authorize | read and `Check` outside the transaction (stale by the time of the lock) | S2 |
| Lock | `pg_advisory_xact_lock` in the transaction | S5-S9 |
| Check | reads and `Check` under the lock (not atomic without it) | S12, S5, S8 |
| Write | one OpenFGA `Write` call (1 tuple) | S5, S6 |
| WriteFail | rollback | S3 |
| Commit / CommitFail | `tx.Commit` | S5-S9 |

Guard map:
| Action | Guard and where it lives |
| --- | --- |
| Authorize | caller active and allowed: `Authorizer.Authorize` |
| Lock | lock free: Postgres, `Locks.PlatformAdmins` |
| Check (all four) | S12: `Authorizer.Confirm` |
| Check (revoke, deactivate) | S8: `if` in the service over a count read in the transaction |
| Check (grant) | S5: `if` on the status read in the transaction |
| Write | the operation returned no error: `AccessWriteGuard` |

Invariant map:
| Invariant | Test (name) |
| --- | --- |
| `KeepsAdmin` | `TestIntegrationLastPlatformAdminConcurrent` (two revokes, two deactivations, revoke with deactivation, queued on the lock: the second gets `403` or `401`, because its caller was the first one's target). `409` under concurrency: `TestIntegrationLastPlatformAdminSelfConcurrent` (each of two admins removes themselves) |
| `NoStaleActor` | `TestIntegrationLostRightWhileWaiting` (revoked then grants themselves; deactivated then reactivates themselves), `TestPermissionAuthorizerConfirm` |
| `Agree` | `TestIntegrationGrantRevokeConcurrent`, `TestIntegrationPlatformAdminWriteFailureRollsBack` (refused `Write`: row unchanged, `503`), `TestAccessWriteGuard` (failed commit) |

## 3. Access
All checked on `platform:main`, held by `platform_admin`. Denied-case test for each row: no token `401`; `alice` and `bob` `403` with a real and a made-up ID, nothing changed; check down `503`.

| Entry point | Permission key | Extra conditions | Step |
| --- | --- | --- | --- |
| `GrantPlatformAdmin` | `platform.admin.grant` | active user only | S5 |
| `RevokePlatformAdmin` | `platform.admin.revoke` | not on the last active platform admin | S6, S8 |
| `DeactivateUser` | `platform.user.deactivate` | not on the last active platform admin | S7, S8 |
| `ReactivateUser` | `platform.user.reactivate` | - | S9 |
| Platform admins page, user page actions | none: navigation only | `api` decides | S10, S11 |

All four keys are listed and in `openfga/model.fga`. No model, role or key change. `permissions-list.md` changes its "code implements" sentence and, after review round 1, gains the rule that a change of who may act checks its key again when it takes effect.

## 4. Impact
| Endpoint / page | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| Four admin RPCs | `platform_admins`, `users` | new; `501` before | proto, gateway code | `cmd/api`, live tests, other users' rows and tuples untouched |
| Every RPC (the authorizer), sign-in | `users.status` | can now become `deactivated` through the API | their code | live test: a live token is `401` after deactivation and works again after reactivation |
| `UnitOfWork`, `Repositories`, `UserRepository` | `fga-load`, authorizer | new platform admin store and `SetUserStatus` | load behavior, locks | existing tests |
| Membership RPCs (last `tenant_admin`) | counts active users | a user can now be deactivated | the rule | existing T8 tests |
| `apperror` | error interceptor | adds `last_platform_admin` (`409`) | other codes | unit tests |
| `cmd/api` `TestUnbuiltAdminRPCs` | - | removed: nothing is unbuilt | - | replaced by the RPC tests |
| Admin app: menu, `App.tsx`, user page, `listUsers`, `UserPicker` | - | one route, one menu entry, two actions, a filter parameter | users list, tenant pages | Vitest |
| Docs (T9.7) | `permissions-list.md`, `service-contracts.md`, `docs/ARCHITECTURE.md` (status, 4, 5, 12, 13), three service `ARCHITECTURE.md`, `CLAUDE.md` intro, `plan.md`, `README.md` | describe what exists | - | review |

No migration, no proto change, no gateway code change.

## 5. Risk
- Merge safety: additive. Rollback: revert the PR; rows and tuples made meanwhile stay valid. A user deactivated meanwhile stays deactivated, with no API to undo it.
- **A failed commit after a grant** leaves a `platform_admin` tuple: full platform access. Repair: revoke that user (design, accepted). They are not listed on the platform admins page, which reads rows: call `DELETE /v1/platform/admins/{id}`, or grant and then revoke on the web.
- **A failed commit after a revoke** leaves a row without a tuple. It still counts for S8, so a later revoke of the other admin can leave nobody with access. Repair: `make fga-load` (design, accepted).
- Only these four operations check the caller again (S12). An admin revoked or deactivated while another of their requests is running (a tenant or membership change, creating a user) still finishes that one request; none of those can give them the role back.
- The OpenFGA check of S12 runs while the lock is held (2 s at most).
- Grant and revoke change who holds full platform access, so both reviewers run.
- Out of scope: password reset, any role other than `platform_admin`, tenant-side routes.

## 6. Tests
- Unit: each service (gomock: refusal reads and writes nothing, not found, deactivated, last admin, tuple change, store failures, activity only on success), handler and input rules, mappers (lower-cased IDs).
- `cmd/api`: each RPC behind the real handlers, services and authorizer with mocked stores.
- Integration (`make integration-test`): each RPC against Postgres and OpenFGA with the permission check before and after, upper-case IDs, a deactivated admin does not count, the concurrency and failure tests above, `403` as `alice` and `bob`.
- Web (Vitest): user page actions and confirmation, platform admins page (list, grant, revoke, errors), menu.
- E2E: `make fga-setup fga-load run`, gateway, `npm run dev`; `curl` of the whole flow as `admin` and `alice`, then the browser check.

## Questions answered (only what the parent docs did not)
Defaults, to confirm at approval:
- Revoking an unknown user is `404` (the answer has to carry a user).
- Grant and revoke are on the platform admins page only, not on the user page.
- Oneself may be revoked or deactivated when another active admin exists; the confirmation says nothing extra.

## Blockers / Next step
`task-reviewer` and `authz-reviewer` accepted in round 2 (round 1: Block on missing tests, Revise on the stale caller). The user approved the post-review changes. Done and merged with PR #26. The browser check of the new screens is not recorded.
