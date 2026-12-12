# CLAUDE.md

<One paragraph: what this project is, its main parts (folder and technology), and the most important fact about how they work together.>

> This file is a template. Replace every `<...>` when you adopt the harness.

## Source of truth

- Architecture overview: `ARCHITECTURE.md` (system; read first) and each service's `ARCHITECTURE.md`.
- Reference docs: `docs/<...>` (API, database schema, permissions, testing, operations).
- Layer structure: `docs/harness/layer-structure.md` is the common source code structure of every backend service. Change the standard first.
- Feature specs: `specs/<feature>/` (see `specs/README.md`).
- Work status: each feature's `specs/<feature>/README.md` (status, blockers, next step). Project memory: `docs/harness/` (`decisions.md`, `lessons.md`, `quality.md`).
- Keep code and docs aligned in the same change. If behavior changes, update the spec first.

## Commands

```bash
<setup command>        # set up a fresh clone
<project check>        # one command: lint, tests, build, .agents/scripts/check-migrations.sh
<live tests>           # tests against a running system (say if they reset data)
<run command>          # start the system locally
<generate command>     # generate code from the shared schemas (protobuf, OpenAPI); delete this line if there are none
```

## Architecture rules

- Follow `docs/harness/layer-structure.md`; reviewers walk `docs/harness/layer-checklist.md`.
- Shared schemas: `<schema folder, e.g. proto/>`, laid out per `docs/harness/proto-conventions.md`; contract rules in `<contract document, e.g. docs/service-contracts.md>`. Generated code: `<generated folders, e.g. proto/go and proto/python>`, shared by all services and never copied into one. List the generated folders in `.agents/generated-paths` so `hook-generated.sh` blocks hand edits.
- <project rules that are not in that file>

## Authorization rules (do not break)

- Permission source: `<path to the permission docs (a table of actions and who may do them) or the permission model file, for example an FGA model>`. Reviewers check code against it; update it first when permissions change.
- Every action is allowed only after a permission check; checks fail closed.
- <project invariants>

## Conventions

- <versions, API style, naming, UI kit>
- Non-goals (do not build these): <list>

## AI-native SDLC (features, not small fixes)

`/feature <name>` is heavy and started only by the user. It runs requirements -> system design -> DB design -> plan -> build -> test -> release docs. Each stage writes an artifact in `specs/<feature>/` from `specs/_templates/`, and a person approves it before the next stage. Reviewer agents check the work (`docs/harness/review-rules.md`). How to use it: `docs/harness/using-the-harness.md`. Full map: `docs/harness/sdlc.md`.

## Session protocol

- Clock-in: pull the latest base branch, check the branch and `git status`, read the README of the feature you continue (or its task contract), run the project check.
- Before the first edit in a service, load its skill (`go-api`, `python-service`, `db-design`, `proto-contract`).
- One task at a time. It is done only when the project check passes (and live tests for authorization changes).
- Reviews: a task with a contract gets `task-reviewer`; a change to authorization also gets `authz-reviewer` (see `docs/harness/review-rules.md`).
- Clock-out: walk `docs/harness/clean-state-checklist.md`.

## Git rules (`.agents/hooks/hook-git-guard.sh` enforces these)

- Commit and push only when asked. Commits are authored by the user only: no Co-Authored-By or agent attribution lines.
- Never commit or push to `main` or `master`. Work on a branch and open a PR.
- Temp branches (`wt-*`, `worktree-agent-*`, `working-tree-*`) are local only: push work as `git push origin HEAD:<task-branch>`.
- Run commit and push as separate commands.
