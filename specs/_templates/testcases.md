# Test cases: <feature>

What to test and what must happen. No results here: each run writes `test-runs/<yyyy-mm-dd>-<n>.md`. A case ID is never reused or renumbered; a dropped case stays, marked `Status: retired (<why>)`.

## Environment
- Start: <exact commands, from a clean checkout>
- URLs: <web app, API>
- Accounts: <role -> username, and where the password comes from; never write a real secret here>
- Reset: <command that restores the starting data; say if it destroys local data>

## Coverage
Every acceptance criterion has at least one case; every permission has an allow and a deny case.

| Acceptance criteria | Cases |
| --- | --- |
| AC1 | TC-001, TC-002 |

## Cases
Priority: `P0` must pass to release (sign-in, permissions, data loss), `P1` main behaviour, `P2` edges and wording.
Level: `web` (browser), `api` (HTTP or gRPC call), `manual` (a person only; say why).
Automated: the test that already proves it (`path:TestName`), else `no`.

### TC-001: <actor> <action> <outcome>
- Priority: P0 | Level: web | Type: allow / deny / edge | Traces: AC1 | Automated: no | Status: active
- Preconditions: <state and data that must exist; each case sets up its own and depends on no other case>

| # | Step | Expected result |
| --- | --- | --- |
| 1 | <one action, with the exact input> | <what can be seen: text, status code, row in a list> |

- Cleanup: <what to undo, or "none">
