# Lessons

Newest first. One entry per incident or repeated agent mistake: symptom, cause, prevention (rule, check, or test added).

- 2026-12-26: `folder_mover.go` and `item_pager.go` kept steps of one service as package functions, and two shared functions of `service/admin` were in the file of one operation (PR #31). A reader could not tell who owns or uses them. Cause: no rule said where a helper goes, and both reviews passed it. Prevention: `layer-structure.md` rule 15, `layer-checklist.md` item 17, the `go-api` and `python-service` skills, and `TestServiceHelpersAreInTheirPlace` in the `api` architecture test.
- 2026-12-12: the greeter unit test used a table with a per-case `callsProvider` flag, then `if tc.authErr == nil`, then a `DoAndReturn` that registered the next expectation, to decide whether the gateway is expected. Cause: one shared table forced conditional expectations that restate the rule and grow with every extra call. Prevention: `go-api` skill "Unit tests": a map of cases where each case has its own `setup func(m xMocks)` with explicit expectations and the loop is straight-line, plus a break-the-code check; the greeter and handler tests are rewritten that way.
- <date>: <symptom>. Cause: <cause>. Prevention: <rule, check, or test added>.
