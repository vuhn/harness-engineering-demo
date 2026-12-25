# Task T1: Infrastructure

Feature: documents-management | Plan row: T1 | Deployable: infra (`shared`, env `local`) | Endpoint: CORS rule of the files bucket | Est: 0.2 h
Status: reviewed (approved by the user 2026-12-25; task-reviewer: Accept, round 1)
Parent docs read: requirements (AC 28, "Infra"), system-design (components, `infra` row), db-design n/a, plan T1

## 1. Task
The browser uploads straight to S3, and the files bucket allows only the admin app's origin. This adds the origin of the new web app, `http://localhost:3001`, which T4 needs.

One thing the plan did not know: `terraform.tfvars`, which holds the origins, is **not in git**. The user's global gitignore ignores that file name, so it exists on one machine only. The `terraform` skill says it is committed. Without a fix, this task's change would not be in its PR, and a fresh clone has no values to apply.

Done when:
- the bucket allows exactly `http://localhost:3000` and `http://localhost:3001`;
- `terraform.tfvars` is tracked, and a second plan shows no changes;
- the state backup and the docs match, and the project check passes.

## 2. Business logic
Before -> after:

- S1: `terraform.tfvars`: `cors_allowed_origins` goes from `["http://localhost:3000"]` to `["http://localhost:3000", "http://localhost:3001"]`.
- S2: `infra/terraform/.gitignore` and the template it is copied from (`.agents/skills/terraform/templates/gitignore`) get `!terraform.tfvars`. A repo rule wins over a global one, so the file is tracked on every machine. `*.secret.tfvars` stays ignored. The file holds a region, a localhost URL and the origins, no secret.
- S3: plan to a file and read it. Anything other than one in-place update of `module.files.aws_s3_bucket_cors_configuration.this`: stop, do not apply.
- S4: apply that plan file, then run `backup-state.sh backup`, the same steps as `make tf-apply` without its prompt.
- S5: `docs/ARCHITECTURE.md`: section 12 names both origins; section 7 says "the app origins" instead of "the app origin".

Must stay identical: methods (`GET`, `POST`), headers, max age, the S3 module and its no-wildcard validation, every other bucket setting, the queues.

```mermaid
flowchart TD
  B[Browser preflight to the files bucket] --> O{Origin allowed?}
  O -- "localhost:3000 or localhost:3001" --> OK[200, Access-Control-Allow-Origin = that origin]
  O -- any other --> E403[403, no CORS headers]
```

### TLA+ model
`n/a: one declarative setting, no state or ordering`

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| none: CORS decides which web pages may call the bucket from a browser, not who may read or write a file. No permission, role or data access changes; the bucket stays private | - | - | - | preflight from `http://localhost:3002` is refused |

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| Files bucket preflight | browser on port 3001 (from T4) | `403` -> `200` | port 3000 allowed, others `403` | preflight from 3000, 3001 and 3002 |
| Local Terraform root | every developer | `terraform.tfvars` comes with the clone | variables, resources | `git ls-files`; second plan is empty |
| `api`, `gateway`, admin app | - | none: nothing uses the bucket yet | everything | project check |

## 5. Risk
- Merge safety: additive, nothing uses the new origin yet. Rollback: revert, then `make tf-apply`. The revert also removes `terraform.tfvars` from git and disk, so restore it with port 3000 only before applying.
- A developer who already has an untracked `terraform.tfvars` must move it away before pulling: git refuses to overwrite it.
- Authorization / data / concurrency / old-and-new builds: none. The update is in place; no object is touched.
- Out of scope: the S3 settings of `api` (T4), CORS of the gateway, any cloud environment.

## 6. Tests
- Unit, integration: none, no code changes. The project check validates the Terraform.
- E2E through the real entry point: `OPTIONS` with `Access-Control-Request-Method: POST` against the bucket on the local emulator. Before the change (run 2026-12-25): 3000 `200`, 3001 `403`, 3002 `403`. Expected after: 3000 `200`, 3001 `200`, 3002 `403`.
- Commands: `terraform plan` before and after, `scripts/check.sh` (baseline passed 2026-12-25).

## Acceptance criteria of the ticket
| Criterion | Covered by |
| --- | --- |
| Both origins allowed, no wildcard | S1, module validation, E2E |
| Plan changes the CORS rule only; state backup committed | S3, S4; the commit needs the user's yes |
| `docs/ARCHITECTURE.md` section 12 names both origins | S5 |

## Blockers / Next step
Blockers: none. Next step: push and open the PR when the user asks.
