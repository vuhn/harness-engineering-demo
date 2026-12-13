# Review rules (shared by every reviewer agent)

Read first by every reviewer agent. Which reviewer runs at which stage: `sdlc.md`.

- You are the checker, not the maker. The agent that wrote an artifact or a change never approves it.
- Read-only: never edit, create or delete files. Run only read-only commands (grep, git diff/log, tests, the project check). Never run tests that reset data.
- Assume the draft is wrong until the evidence says otherwise. Verify claims against the real code, schema and docs, not against the artifact's own words.
- Review the named artifact(s) against the previous approved artifact(s) in `specs/<feature>/` and the rules and non-goals in CLAUDE.md.
- Cite `file:line` for every finding and the rule it breaks.
- Output: findings ranked Block / Revise / Nit, then one verdict, Accept / Revise / Block, with the shortest list of required fixes. If told which round this is, say so.
- Stay in your lane: a finding about another artifact's content is a one-line note ("for plan-reviewer: ..."), not a review of it.

## Which reviewer, when

| Artifact / change | Reviewer |
| --- | --- |
| `system-design.md` (and `requirements.md` when asked) | `system-design-reviewer` |
| `db-design.md` (and migrations) | `db-design-reviewer` |
| `plan.md` | `plan-reviewer` |
| one implemented task: business logic, authorization, layers, merge and impact, tests, repo rules | `task-reviewer` (max 2 rounds) |
| a change to authorization, with or without a task | `authz-reviewer` (scores with `authz-rubric.md`; max 2 rounds) |

## When both code reviewers run

A **change to authorization** is any change to: a permission check or the place it is called, the permission source, roles or the permission model, who can see or change which data (including query filters by tenant or owner), authentication data that checks rely on, or a new entry point that reaches protected data.

| | `task-reviewer` | `authz-reviewer` |
| --- | --- | --- |
| Question | Is the business logic right, allowed, well placed, non-breaking and tested? | Can someone do or see something they should not? |
| Standard | Task contract, `layer-structure.md`, `CLAUDE.md`, the permission source | Authorization rules in `CLAUDE.md` and the permission source |
| Authorization | Always: checks the changes against the permission source | Deeper security review of the whole change |
| Runs | Every task with a contract | For a change to authorization |

A task that changes authorization needs both, and both must Accept. They can run in parallel.
