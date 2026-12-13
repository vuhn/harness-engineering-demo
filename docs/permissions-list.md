# Knowledge Hub — Permissions List

This is the permission source: what actions exist and who may do them. Features are in `features-list.md`. Change this file first when permissions change. Nothing here is implemented yet.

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
| `member` | `tenant`, `team` | Belongs to the tenant or team |
| `owner` | `folder`, `document` | Has every `editor` permission, and controls access |
| `editor` | `folder`, `document` | Has every `viewer` permission, and changes content |
| `viewer` | `folder`, `document` | Reads and comments. A guest is a `viewer` from another tenant. |
| `blocked` | `document` | Overrides every other role on that document |

`owner`, `editor` and `viewer` on a folder also apply to everything inside it.

## Rules for every check

- A check fails closed: an error or an unknown case is denied.
- A deactivated user is denied everything.
- In a suspended or deleted tenant, every `tenant.*` permission is denied. `platform.*` permissions still work.
- A blocked user is denied every permission on that document.
- With external sharing off, every guest permission is denied.
- If the caller may not view an object, the answer is "not found". If they may view it but not do the action, the answer is `403`.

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
| `platform.user.deactivate` | `platform` | `platform_admin`; not on the last platform admin | PA5 |
| `platform.user.reactivate` | `platform` | `platform_admin` | PA5 |
| `platform.membership.create` | `platform` | `platform_admin` | PA6 |
| `platform.membership.edit` | `platform` | `platform_admin`; not to demote the last `tenant_admin` | PA6 |
| `platform.membership.delete` | `platform` | `platform_admin`; not on the last `tenant_admin` | PA6 |
| `platform.admin.grant` | `platform` | `platform_admin` | PA7 |
| `platform.admin.revoke` | `platform` | `platform_admin`; not on the last platform admin | PA7 |
| `platform.log.view` | `platform` | `platform_admin` | PA8 |

## Tenant permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.profile.view` | `tenant` | `member` | A1 |
| `tenant.member.list` | `tenant` | `member` | A1 |
| `tenant.member.invite` | `tenant` | `tenant_admin` | A1, P1 |
| `tenant.member.edit` | `tenant` | `tenant_admin`; not to demote the last `tenant_admin` | P1 |
| `tenant.member.remove` | `tenant` | `tenant_admin`; not on the last `tenant_admin` | P1, P8 |
| `tenant.policy.view` | `tenant` | `tenant_admin` | P7, AI12 |
| `tenant.policy.external_sharing.edit` | `tenant` | `tenant_admin` | P7 |
| `tenant.policy.tool.edit` | `tenant` | `tenant_admin` | AI12 |
| `tenant.log.view` | `tenant` | `tenant_admin` | A10 |
| `tenant.team.create` | `tenant` | `tenant_admin` | A2 |
| `tenant.team.list` | `tenant` | `member` | A2 |
| `tenant.team.view` | `team` | `member` of the tenant | A2 |
| `tenant.team.edit` | `team` | `tenant_admin` | A2 |
| `tenant.team.delete` | `team` | `tenant_admin` | A2 |
| `tenant.team.member.add` | `team` | `tenant_admin` | A2, P5 |
| `tenant.team.member.remove` | `team` | `tenant_admin` | A2, P8 |

## Folder permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.folder.create` | `team` (top-level folder) | `tenant_admin` | A3 |
| `tenant.folder.create` | `folder` (subfolder) | `editor` | A3 |
| `tenant.folder.view` | `folder` | `viewer` | A3 |
| `tenant.folder.edit` | `folder` | `editor` | A3 |
| `tenant.folder.move` | `folder` | `owner`, plus `tenant.folder.create` on the destination | A3, P4 |
| `tenant.folder.delete` | `folder` | `owner` | A3 |
| `tenant.folder.share` | `folder` | `owner` | P5, P6 |
| `tenant.folder.view_access` | `folder` | `owner` | P12 |
| `tenant.folder.access_request.approve` | `folder` | `owner` | P11 |

## Document permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.document.create` | `folder` | `editor` | A4, A8, AI8 |
| `tenant.document.view` | `document` | `viewer` | A4, P10, AI1–AI3 |
| `tenant.document.edit` | `document` | `editor` | A4, A6, AI4, AI5 |
| `tenant.document.move` | `document` | `owner`, plus `tenant.document.create` on the destination | P4 |
| `tenant.document.delete` | `document` | `owner` | A4 |
| `tenant.document.version.view` | `document` | `viewer` | A5 |
| `tenant.document.version.restore` | `document` | `editor` | A5 |
| `tenant.document.comment.view` | `document` | `viewer` | A9 |
| `tenant.document.comment.create` | `document` | `viewer` | A9 |
| `tenant.document.comment.delete` | `document` | `owner`, or the comment's author | A9 |
| `tenant.document.share` | `document` | `owner` | P5, P6 |
| `tenant.document.block` | `document` | `owner` | P9 |
| `tenant.document.view_access` | `document` | `owner` | P12, AI6 |
| `tenant.document.access_request.approve` | `document` | `owner` | P11 |

Sharing and unsharing use the same `share` key; blocking and unblocking use `block`. The person who creates a folder or document becomes its `owner`, except for a top-level folder: the `tenant_admin` names the owner, and gets no role on it unless they name themselves.

## Request and tool permissions

| Permission key | Checked on | Allowed | Feature |
| --- | --- | --- | --- |
| `tenant.access_request.create` | `tenant` | `member`. The answer never reveals whether the target exists. | P11, AI7 |
| `tenant.tool.web_search.use` | `tenant` | `member`, when the tenant policy allows it | AI9, AI12 |
| `tenant.tool.mcp.use` | `tenant` | `member`, when the tenant policy allows it | AI8, AI12 |
| `tenant.tool.rest.use` | `tenant` | `member`, when the tenant policy allows it | AI10, AI12 |

## The assistant

The assistant has no permissions of its own. It acts as the person asking, inside one tenant (AI11), and passes the same checks. Search, lists, counts, summaries and citations include only objects that pass `tenant.document.view`. A write also needs the user's confirmation.
