# Task T1: Layer standard and API contracts

Feature: platform-admin | Plan row: T1 (step T1.1) | Deployable: none (proto, docs, tooling) | Endpoint: contracts of 21 routes, not served yet | Est: 10 h
Status: merged (PR #12, 2026-12-14), project check passes on `main`; review: authz Accept, task review Revise on the rollback wording in round 2, fixed before the merge
Parent docs read: requirements AC2, AC10, AC17; system-design "Admin and tenant separation", "API contract", "Removing GreetingService", "Docs to update"; db-design n/a (no data access); plan T1

## 1. Task
Write the admin layer rule and the whole sign-in and admin proto contract, so that later tasks build against one reviewed shape. Record the baseline, and bring the approved specs and permission-list changes to `main`.

Done when: the project check passes (lint, breaking, `--check`, the new contract test), `baseline.md` is recorded, and no service behaves differently.

## 2. Business logic
No runtime logic. No handler is written or registered, so every new route stays `404` at the gateway and every new RPC is unknown to `api` (`UNIMPLEMENTED`).

- S1: record `specs/platform-admin/baseline.md` before any change: project check result, test list, `curl -i` of `/v1/greeting` and `/healthz` against the unchanged services.
- S2: `layer-structure.md`: the `admin/` subfolder rule with its import rule (`api` and the edge proxy), and `openfga/` beside `migrations/`. One matching question in `layer-checklist.md`.
- S3: `decisions.md`: admin separation, `fga-load`, token in `sessionStorage`, in-memory sign-in limit; the package-directory entry rewritten for `proto/core/v1` and `proto/admin/v1` (departs from `proto-conventions.md` rules 1 and 2). Same wording in `buf.yaml`, `CLAUDE.md`, `service-contracts.md`.
- S4: `proto/core/v1/auth.proto`: `AuthService.SignIn`. `core.proto` is not touched.
- S5: `proto/admin/v1/{tenant,user,membership,platform_admin}.proto`: the four services (shapes below).
- S6: `generate-proto.sh`, `.agents/generated-paths`, `proto/python/pyproject.toml` cover `admin`; regenerate. Fix in the same lines: the script today adds `__init__.py` to every folder under `proto/python`, `.venv` included; limit it to `core/` and `admin/`.
- S7: `service-contracts.md`: services, routes, error model, caller identity, deadlines, JSON naming, rollout order (provider first).

```mermaid
flowchart LR
  P[proto/core/v1 + proto/admin/v1] -->|generate-proto.sh| G[proto/go, proto/python]
  G -.->|T3 onward| S[api, gateway]
```

### Contract shapes (what to approve)

| Service (package) | RPC | Route | Request fields | Response | Key |
| --- | --- | --- | --- | --- | --- |
| `AuthService` (`vuhn.demo.api.v1`) | SignIn | `POST /v1/auth/login` | `username`, `password` | `access_token`, `expires_in` (int32 seconds) | public |
| `TenantService` (`vuhn.demo.api.admin.v1`) | CreateTenant | `POST /v1/platform/tenants` | `name`, `admin_user_id` | `tenant` | `platform.tenant.create` |
| | ListTenants | `GET /v1/platform/tenants` | `status?`, `page_size`, `page_token` | `tenants[]`, `next_page_token` | `platform.tenant.list` |
| | GetTenant | `GET /v1/platform/tenants/{tenant_id}` | | `tenant`, `assistant_enabled` | `platform.tenant.view` |
| | ListTenantMembers | `GET .../{tenant_id}/members` | `page_size`, `page_token` | `members[]`, `next_page_token` | `platform.tenant.view` |
| | RenameTenant | `PATCH .../{tenant_id}` | `name` | `tenant` | `platform.tenant.edit` |
| | SuspendTenant | `POST .../{tenant_id}:suspend` | | `tenant` | `platform.tenant.suspend` |
| | ReactivateTenant | `POST .../{tenant_id}:reactivate` | | `tenant` | `platform.tenant.reactivate` |
| | DeleteTenant | `POST .../{tenant_id}:delete` | `confirm_name` | empty | `platform.tenant.delete` |
| | SetTenantAssistant | `PUT .../{tenant_id}/assistant` | `enabled` | `tenant` | `platform.tenant.assistant.edit` |
| `MembershipService` | AddMember | `POST .../{tenant_id}/members` | `user_id`, `role` | `member` | `platform.membership.create` |
| | ChangeMemberRole | `PATCH .../members/{user_id}` | `role` | `member` | `platform.membership.edit` |
| | RemoveMember | `DELETE .../members/{user_id}` | | empty | `platform.membership.delete` |
| `UserService` | CreateUser | `POST /v1/platform/users` | `username`, `display_name`, `password` | `user` | `platform.user.create` |
| | ListUsers | `GET /v1/platform/users` | `query`, `optional platform_admin`, `page_size`, `page_token` | `users[]`, `next_page_token` | `platform.user.list` |
| | GetUser | `GET /v1/platform/users/{user_id}` | | `user`, `memberships[]` | `platform.user.view` |
| | EditUser | `PATCH /v1/platform/users/{user_id}` | `display_name` | `user` | `platform.user.edit` |
| | DeactivateUser | `POST .../{user_id}:deactivate` | | `user` | `platform.user.deactivate` |
| | ReactivateUser | `POST .../{user_id}:reactivate` | | `user` | `platform.user.reactivate` |
| `PlatformAdminService` | GrantPlatformAdmin | `PUT /v1/platform/admins/{user_id}` | | `user` | `platform.admin.grant` |
| | RevokePlatformAdmin | `DELETE /v1/platform/admins/{user_id}` | | `user` | `platform.admin.revoke` |

- `Tenant`: `id`, `name`, `status`, `tenant_admin_count`, `member_count`, `created_at`.
- `Member`: `user_id`, `username`, `display_name`, `user_status`, `role`.
- `User`: `id`, `username`, `display_name`, `status`, `platform_admin`, `created_at`. `UserMembership`: `tenant_id`, `tenant_name`, `tenant_status`, `role`.
- Each RPC has its own `<Rpc>Request` / `<Rpc>Response`. `POST`, `PATCH` and `PUT` with fields take `body: "*"`; `created_at` is `google.protobuf.Timestamp`.
- Limits, written as field comments and enforced by later handlers: tenant and display name 1-200; username 3-64; initial password 12-128; sign-in username 1-64 and password 1-128; `query` at most 200; ids are UUIDs; `page_size` 0 means 50, above 100 is `400`.

Choices the design leaves open (approving the contract approves them):
1. `status`, `role`, `tenant_status`, `user_status` are **strings** with the design's values (`active`, `suspended`, `deactivated`, `tenant_admin`, `member`, `custom`), not proto enums, so JSON carries exactly those words.
2. `assistant_enabled` and `memberships` sit on `GetTenantResponse` and `GetUserResponse`, not inside `Tenant` and `User`, so no other response carries a misleading `false` or empty list.
3. Every RPC that returns `Tenant` fills both counts, and every one that returns `User` fills `platform_admin` (binds T6, T7, T9).
4. REST JSON uses the proto field names (`access_token`, as the design writes it). The gateway today would send `accessToken`; T3.3 gets one line in `plan.md` to set it. No gateway code here.

### TLA+ model
`n/a: schemas and documents only; no state, ordering or concurrency.`

## 3. Access
`none: no entry point or data access is served by this task.` The schemas declare the keys (table above) as comments, which `check-permissions.sh` scans; each task that serves an RPC gets its own access rows and denied tests.

| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `docs/permissions-list.md` (already edited and approved 2026-12-14, brought to `main`) | adds `platform.tenant.assistant.edit` (`platform`) | `platform_admin` | none yet (T6) | none yet (T6) |
| same file | public sign-in entry; `fga-setup` / `fga-load` as operator commands | as written there | none yet (T3, T2) | none yet |

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `GET /v1/greeting`, `SayHello` | gateway, `api` | none | same answer | existing e2e tests; `curl` against `baseline.md` |
| `GET /healthz` | gateway | none | `200` | same |
| New routes and RPCs | none yet | schemas and stubs only | not served | contract test; existing tests |
| `proto/go`, `proto/python` | `api`, `gateway` import `proto/go` | new files; `core.v1` gains `auth` | existing stubs unchanged | `--check`, `buf breaking`, build |
| Generator | developers | covers `admin`; no longer writes into `.venv` | `core` output identical | `--check` |

## 5. Risk
- Merge safety: additive (schemas, stubs, docs, one test); rollback: revert, and in the same PR list the five new proto files and `google/protobuf/timestamp.proto` (first imported by them) under `breaking.ignore` in `buf.yaml`, or `buf breaking` fails on their deletion (corrected after review).
- Compatibility: `buf breaking` guards the existing contract. The new shapes are unreleased until first served, but `FILE` rules apply to them as soon as they are on `main`, so a later change of shape is breaking.
- Authorization / data / concurrency: none at runtime.
- Out of scope: any server or gateway code (T3 on), OpenFGA (T2), removing `core.proto` (T4.8).

## 6. Tests
- Unit: none (no logic).
- Contract test `src/services/go/api/cmd/api/contract_test.go`, over the compiled descriptors: exactly the routes, methods and packages of the table (AC17); no response message, at any depth, has a field whose name contains `password` or `hash` (AC10), proven to catch a planted violation.
- E2E through the real entry point: `api` and `gateway` started before and after; `curl` of `/v1/greeting` and `/healthz` identical.
- Python: import each new stub module once.
- Commands: `scripts/check.sh`, `scripts/generate-proto.sh`.

## Questions answered (only what the parent docs did not)
The four choices in section 2.

Asked after the authorization review (user, 2026-12-14): "last `tenant_admin`" and "last platform admin" count active users only, so a deactivated one can be removed, demoted or revoked. `permissions-list.md` now says so, and two outdated sentences in it were fixed (public sign-in among the entry points without a key; `403` for a failed platform check).

## Blockers / Next step
None. Baseline run on 2026-12-14: the check passes with a temporary npm cache (`npm_config_cache`); with the default one, `npm ci` fails with `EACCES` in `~/.npm/_cacache` (a problem on this machine, not in the repo).
