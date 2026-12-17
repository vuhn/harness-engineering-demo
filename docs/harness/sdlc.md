# AI-native SDLC

How a non-trivial feature moves through this repo. Based on Claude's AI-native SDLC playbook, mapped onto our own stages. Small simple tasks skip it (use CLAUDE.md and the matching skill directly).

Principle: the agent drafts and checks; a person approves at each gate. Skills guide, hooks and scripts guarantee, and a separate reviewer checks the maker. The agent may act up to the release gate, never through it.

| # | Stage | Skill | Artifact (`specs/<feature>/`) | Checker | Human gate |
| --- | --- | --- | --- | --- | --- |
| 1 | Clarify requirements | `clarify-requirements` | `requirements.md` | - | Requester / PO approves |
| 2 | System design | `system-design` | `system-design.md` (sequence + data flow) | `system-design-reviewer` | Approve design |
| 3 | DB design | `db-design` | `db-design.md` (DDL, ER diagram, indexes, access paths) + migration | `db-design-reviewer`, `check-migrations.sh`, hook | Approve schema |
| 4 | Plan | `plan-tasks` | `plan.md` (endpoint-sliced, merge-safe tasks, hours, deps, rollout) | `plan-reviewer` | Approve plan |
| 5 | Build | `build-task` (planned or independent task) + the service's skill (`go-api`, `python-service`) | PR per task, tests | project check, `task-reviewer`, `authz-reviewer` (authorization changes) | Task contract check, code review (15-30 min) |
| 6 | Test | `test-plan` | `testcases.md`, `test-runs/` | live tests, a fresh agent for end-to-end runs | Approve cases, confirm results |
| 7 | Release | `release-docs` | `release.md` | - | A person releases from the doc |
| 8 | Monitor | `monitor-triage` | new `requirements.md`, `lessons.md` | - | Owner triages |

Entry point: `/feature <name or prds/file.md> [--until <stage>]`; the run stops after `plan` by default, and `--until` stops it earlier or takes it further (see `using-the-harness.md`). Stages that do not apply are `skipped: <reason>` in the feature README.

## Skill per service

Before editing code in a service, load that service's skill (the Skill tool, or `/<name>`). All of them apply the common structure in [layer-structure.md](layer-structure.md). Each skill holds the "usual steps" checklist for a new operation, the rules that bite and what "done" means. A skill does not replace CLAUDE.md; it points at it.

| You edit | Load | Deterministic check |
| --- | --- | --- |
| A Go service | `go-api` | `go vet`, `go test` |
| A Python service | `python-service` | tests and lint |
| Database migrations (`migrations/`) | `db-design` | `.agents/scripts/check-migrations.sh` |
| Shared schemas (`proto/`, the stubs, buf config) | `proto-contract` | the contract check (`docs/harness/proto-conventions.md`) |
| Terraform (`infra/terraform/`) | `terraform` | `terraform fmt -check`, `validate` |
| The admin web app (`src/services/frontend/`) | `frontend-design` for visual design; its `ARCHITECTURE.md` | `npm run check` |
| Anything else (tooling) | no skill yet; CLAUDE.md | the project check |

A change that spans two services loads both skills. When you notice a service has a repeated mistake or a new rule, add it to that service's skill (see Maintenance). Add a row here for each new part of the repo.

## Enforcement layers
- Skills (advisory): `.agents/skills/*`; one per service type (see "Skill per service") plus one per SDLC stage.
- Deterministic: the **project check** (one command that runs lint, tests and `.agents/scripts/check-migrations.sh` and `check-permissions.sh`; define it in CLAUDE.md, for example `make check`) and **live tests** (tests against a running system). Hooks in `.claude/settings.json` block edits to committed migrations, lint after migration edits, and guard git commands. After changing a hook or the migration check, run `.agents/scripts/test-git-guard.sh` and `.agents/scripts/test-check-migrations.sh`; after changing the permission check, `.agents/scripts/test-check-permissions.sh`.
- Review ([review-rules.md](review-rules.md) is the shared contract): `system-design-reviewer`, `db-design-reviewer`, `plan-reviewer` (one per artifact), `task-reviewer` (business logic against the contract, authorization, layer structure, non-breaking merge and impact, test quality, repo rules; max 2 rounds), `authz-reviewer` (changes to authorization, with or without a task). The agent that wrote something does not approve it.

## Metrics to watch (by hand from git history for now)
Time from first requirement to approved design; requirements/design edits after planning started (rework); share of tasks passing the project check on the first pass; PR size and review time; rollbacks; repeat incidents of one class (each gets a lesson and a check).

## Maintenance
`CLAUDE.md`, skills, hooks, and agents are code: change them in reviewed PRs. When the agent repeats a mistake, add the correction to the relevant skill or CLAUDE.md, or better a check to the project check; log it in `lessons.md`.
