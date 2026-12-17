---
name: release-docs
description: Stage 7 of the feature SDLC. Write the release note, release checklist and release guideline for a manual release; writes specs/<feature>/release.md. Use when a feature's tasks are merged and tested.
---

# Release docs

A person releases by following these docs, so they must be exact and ordered.

1. Input: `plan.md` (release order, infra changes, migrations), `db-design.md`, the latest run in `test-runs/`, the operations docs if any. Without a feature plan, use the merged changes the user names. Output: `specs/<feature>/release.md` from the template.
2. Release note: user-facing summary, who is affected, behavior changes.
3. Checklist: merged tasks, project check and live test results, migration review and backup/restore point, env/config/infra changes applied, feature flags.
4. Guideline, numbered in release order: how migrations apply, restart or deploy order of the services (provider before consumer), config changes, commands that must never run in production, verification commands after each step.
5. Rollback: exact steps per component; state what is irreversible (data migrations, contract steps).
6. What to watch: error logs/endpoints, expected rates, duration, who is on call.
7. Gate: user approves; the person releasing ticks the checklist. Do not run release steps yourself.
