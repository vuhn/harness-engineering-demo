# Knowledge Hub — Permissions List

This is the permission source: what actions exist and who may do them. Features are in `features-list.md`. Change this file first when permissions change. So far code implements public sign-in, "Own tenants" and every `platform.*` key, with their rules, and inside a tenant browsing, creating and renaming folders (`tenant.profile.view`, `tenant.folder.view`, `tenant.folder.create`, `tenant.folder.edit`, and `tenant.document.view` in a list). No entry point checks another `tenant.*` key yet.

## Key format

`<scope>.<resource>[.<sub>].<action>`

- Scope is `platform` or `tenant`.
- Lowercase, singular names, with `_` inside a segment. At most 50 characters (the OpenFGA limit for a relation name).
- The key is the OpenFGA relation name, on the object type in the "Checked on" column: `Check(user:anne, tenant.document.edit, document:123)`.
- Verbs: `create`, `view`, `list`, `edit`, `delete`, plus domain verbs. A `create` is checked on the parent object.

## Roles

Roles are relations. Permissions are computed from them, and code checks only permissions.

| Role | Held on | Meaning |
| --- | --- | --- |
| `platform_admin` | `platform` | Manages tenants, users and memberships. No access to tenant content. |
| `tenant_admin` | `tenant` | Manages people and settings. Has every `member` permission. No implicit access to documents. |
| `member` | `tenant` | Belongs to the tenant |
| `owner` | `folder`, `document` | The creator. Views and changes it. Owning a folder covers everything inside it. |

There is no sharing. Tenants also define custom roles (A2). A custom role grants only access to content: view or edit of every folder and document in the tenant ("role view" and "role edit" below), and role edit includes role view. It grants no management permission, and no role can create inside, or move, what its holder does not own. The keys it grants are those that say "role view" or "role edit" in the folder and document tables, checked on that folder or document. Its holder is still a `member`.

## Rules for every check

- A check fails closed: an error or an unknown case is denied.
- A deactivated user is denied everything.
- A change of who may act (`platform.admin.*`, `platform.user.deactivate`, `platform.user.reactivate`) checks its key again at the moment it takes effect, so a caller who lost the right meanwhile is refused. So does a change of a role or of a member's role (`tenant.role.create`, `tenant.role.edit`, `tenant.role.delete`, `tenant.member.edit`).
- "Last active" counts active users only: a deactivated `tenant_admin` or platform admin can still be removed, demoted or revoked.
- In a suspended or deleted tenant, every `tenant.*` permission is denied. `platform.*` permissions still work.
- With the AI assistant switched off for a tenant (PA9), every AI action is denied there. Switching it needs `platform.tenant.assistant.edit`.
- If the caller may not view an object, the answer is "not found". If they may view it but not do the action, the answer is `403`. A `platform.*` check is on `platform` and runs before the target is looked up, so a caller who fails it gets `403` whether or not the target exists.
- Listing top-level folders, searching documents and suggesting tags need `tenant.profile.view` on the tenant, and the `view` key of each item returned (for a tag, of a document that has it).

Operator commands (database migrations, seed data, `fga-setup` / `fga-load`, which set up OpenFGA and add the `platform`, `tenant`, `folder` and `document` tuples the database implies, and `demo-load`, not built yet, which adds the demo files and the access levels of the demo roles) are outside this permission model: whoever holds the database password, for the OpenFGA commands its API key, and for `demo-load` also the S3 credentials, may run them.

## Skeleton exceptions

Besides public sign-in and "Own tenants" (below), the only entry points not covered by the keys below. Do not add to this list; a real feature gets a permission key.

- `GET /healthz` on the gateway is public. It reports that the gateway is running, returns no data and calls no service.
- The standard gRPC health service (`grpc.health.v1.Health`) of `api` is public. It reports serving status and returns no data.

## Public sign-in

`POST /v1/auth/login` (the sign-in RPC of `api`) is public: it runs before the caller is known, so no key can cover it. It answers only with a token, gives the same answer for an unknown user, a wrong password and a deactivated user, and is rate limited.

## Own tenants

`GET /v1/tenants` (`ListMyTenants` of `api`): any active signed-in user may list the active tenants they are a member of, with their role in each. No key covers it, because no tenant is chosen yet. It returns nothing else, and no other operation may skip the key.

## Platform permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `platform.tenant.create` | `platform` | `platform_admin` | PA1 |
| `platform.tenant.list` | `platform` | `platform_admin` | PA1 |
| `platform.tenant.view` | `platform` | `platform_admin` | PA1 |
| `platform.tenant.edit` | `platform` | `platform_admin` | PA1 |
| `platform.tenant.suspend` | `platform` | `platform_admin` | PA2 |
| `platform.tenant.reactivate` | `platform` | `platform_admin` | PA2 |
| `platform.tenant.delete` | `platform` | `platform_admin` | PA3 |
| `platform.user.create` | `platform` | `platform_admin` | PA4 |
| `platform.user.list` | `platform` | `platform_admin` | PA4 |
| `platform.user.view` | `platform` | `platform_admin` | PA4 |
| `platform.user.edit` | `platform` | `platform_admin` | PA4 |
| `platform.user.deactivate` | `platform` | `platform_admin`; not on the last active platform admin | PA5 |
| `platform.user.reactivate` | `platform` | `platform_admin` | PA5 |
| `platform.membership.create` | `platform` | `platform_admin`; sets `tenant_admin` or `member` only, never a custom role | PA6 |
| `platform.membership.edit` | `platform` | `platform_admin`; sets `tenant_admin` or `member` only, never a custom role; not to demote the last active `tenant_admin` | PA6 |
| `platform.membership.delete` | `platform` | `platform_admin`; not on the last active `tenant_admin` | PA6 |
| `platform.admin.grant` | `platform` | `platform_admin` | PA7 |
| `platform.admin.revoke` | `platform` | `platform_admin`; not on the last active platform admin | PA7 |
| `platform.tenant.assistant.edit` | `platform` | `platform_admin` | PA9 |

## Tenant permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.profile.view` | `tenant` | `member` | A1 |
| `tenant.member.list` | `tenant` | `member` | A1 |
| `tenant.member.invite` | `tenant` | `tenant_admin` | A1, P1 |
| `tenant.member.edit` | `tenant` | `tenant_admin`; sets `tenant_admin`, `member` or a custom role of the tenant; not on the caller's own membership; not to demote the last active `tenant_admin` | P1, A2 |
| `tenant.member.remove` | `tenant` | `tenant_admin`; not on the last active `tenant_admin` | P1, P8 |
| `tenant.role.create` | `tenant` | `tenant_admin` | A2 |
| `tenant.role.list` | `tenant` | `tenant_admin` | A2 |
| `tenant.role.view` | `tenant` | `tenant_admin` | A2 |
| `tenant.role.edit` | `tenant` | `tenant_admin` | A2 |
| `tenant.role.delete` | `tenant` | `tenant_admin`; not while a member holds the role | A2 |

## Folder permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.folder.create` | `tenant` (top-level folder) | `member` | A3 |
| `tenant.folder.create` | `folder` (subfolder) | `owner` | A3 |
| `tenant.folder.view` | `folder` | `owner`, or role view | A3 |
| `tenant.folder.edit` | `folder` | `owner`, or role edit | A3 |
| `tenant.folder.move` | `folder` | `owner`, plus `tenant.folder.create` on the destination | A3 |
| `tenant.folder.delete` | `folder` | `owner`, or role edit | A3 |

## Document permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.document.create` | `folder` | `owner` | A4, A8 |
| `tenant.document.view` | `document` | `owner`, or role view | A4, P10, AI1–AI3 |
| `tenant.document.edit` | `document` | `owner`, or role edit | A4, A6 |
| `tenant.document.move` | `document` | `owner`, plus `tenant.document.create` on the destination | A4 |
| `tenant.document.delete` | `document` | `owner`, or role edit | A4 |
| `tenant.document.comment.view` | `document` | `owner`, or role view | A9 |
| `tenant.document.comment.create` | `document` | `owner`, or role view | A9 |
| `tenant.document.comment.delete` | `document` | `owner`, or the comment's author while they may view the document's comments | A9 |

The person who creates a folder or document becomes its `owner`.

## Tool permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.tool.web_search.use` | `tenant` | `member` | AI9 |
| `tenant.tool.rest.use` | `tenant` | `member` | AI10 |

## The assistant

The assistant has no permissions of its own. It acts as the person asking, inside one tenant (AI11), and passes the same checks. Search, lists, counts, summaries and citations include only objects that pass `tenant.document.view`. It only reads.
