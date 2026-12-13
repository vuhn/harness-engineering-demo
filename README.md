# harness-engineering-demo

A common harness for building software with coding agents: skills, reviewer agents, hooks, checks, process documents and spec templates.

## What is inside

| Path | Content |
| --- | --- |
| `CLAUDE.md` | Project rules for the agent (a template) |
| `.agents/skills/` | One skill per SDLC stage, plus `go-api`, `python-service`, `db-design`, `proto-contract`, `terraform` |
| `.agents/agents/` | Read-only reviewer agents |
| `.agents/hooks/` | Git guard and migration guard |
| `.agents/scripts/` | Migration check and the tests of the hooks |
| `.claude/` | Claude Code settings and symlinks to `.agents/` |
| `docs/harness/` | Process, layer structure, review rules, decisions and lessons |
| `specs/` | One folder per feature; templates in `specs/_templates/` |

## Use it in a project

1. Copy `.agents/`, `.claude/`, `docs/harness/`, `specs/`, `CLAUDE.md` and `.gitignore`. Keep the symlinks in `.claude/` (for example `cp -R`). If the project already has some of these files, merge them.
2. Replace every `<...>` in `CLAUDE.md`. Define the **project check** (lint, tests, migration check) and the **live tests**.
3. Fill in the "Skill per service" table in `docs/harness/sdlc.md`. Remove the skills you do not need, or add one for another language.
4. Existing project with migrations: set `BASELINE` in `.agents/scripts/check-migrations.py` to the highest migration number you already have. The check reads `migrations/`, or the folder in `MIGRATIONS_DIR`.
5. Start with `docs/harness/using-the-harness.md`.

## Assumptions

- Database changes use Postgres and [goose](https://github.com/pressly/goose) migrations.
- Backend code follows `docs/harness/layer-structure.md`.
- The setup is made for Claude Code. Other agents may read `.agents/skills/`, but their agent and hook settings are not set up yet.

## Test the harness

```bash
bash .agents/scripts/test-git-guard.sh
bash .agents/scripts/test-check-migrations.sh
```
