# Specs

One folder per feature: `specs/<feature>/`. Each stage writes one artifact from `_templates/`, and a person approves it before the next stage starts.

| Order | Stage | Artifact | Skill |
| --- | --- | --- | --- |
| 1 | Requirements | `requirements.md` | `clarify-requirements` |
| 2 | System design | `system-design.md` | `system-design` |
| 3 | DB design | `db-design.md` | `db-design` |
| 4 | Plan | `plan.md` | `plan-tasks` |
| 5 | Build | `tasks/<ID>-contract.md` and one PR per task | `build-task` |
| 6 | Test | `testcases.md`, `test-runs/` | `test-plan` |
| 7 | Release | `release.md` | `release-docs` |

- `specs/<feature>/README.md` holds the status table, blockers and next step (start from `_templates/README.md`). It is the only place for "where are we" on a feature.
- A stage that does not apply is `skipped: <reason>`.
- A task with no feature writes its contract in `specs/_adhoc/<yyyymmdd>/`.
- Full map, checkers and gates: [../docs/harness/sdlc.md](../docs/harness/sdlc.md).
