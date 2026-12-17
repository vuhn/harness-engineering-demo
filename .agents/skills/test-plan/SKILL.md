---
name: test-plan
description: Stage 6 of the feature SDLC. Write the test cases of a feature (specs/<feature>/testcases.md) from its acceptance criteria, then run them end to end and record the evidence. Use after tasks are built, before release, or when asked for test cases.
---

# Test

Two jobs: **write** the cases, then **run** them. When asked only for test cases, stop after "Write".

## Write `testcases.md`
1. Read `requirements.md` (acceptance criteria), the "Test plan" of `plan.md`, and `docs/permissions-list.md`. Take expected results from these, never from what the code does now. Where they do not say, ask the user.
2. Write `specs/<feature>/testcases.md` from `specs/_templates/testcases.md`. Without a feature folder, ask where it goes.
3. Cover each criterion with the main path, the deny cases (every role that must not, and no or bad token), bad and boundary input, and the states that change the answer (suspended, deleted, deactivated, repeated, concurrent) where they apply.
4. One behaviour per case. Steps say what a user does and sees, not selectors or internals.
5. Find what existing tests already prove and name them in `Automated`; do not drive by hand what a test covers, run the test.
6. Gate: the user approves the cases before they are run.

## Run
1. Start the stack as "Environment" says. Ask first if a reset or a live test destroys local data.
2. Prefer a fresh subagent that did not build the feature: give it `testcases.md`, not the diff. It reads the code only to explain a failure.
3. Run automated cases with their tests. Run `api` cases with real calls. Run `web` cases in a real browser (the browser tool available in the session, or `playwright-cli`), following the steps as a user: read the page, act, check each expected result, save a screenshot.
4. Record in `specs/<feature>/test-runs/<yyyy-mm-dd>-<n>.md` from `specs/_templates/test-run.md`. No evidence, no `pass`. Never put tokens or passwords in evidence.
5. Do not change a case, an expected result or product code to make a run pass. A wrong case is reported to the user, who decides.
6. Failures become failing automated tests first, then fixes; then rerun the failed cases and all P0 cases.
7. A P0 `web` case that must keep passing is worth a scripted browser test. Propose it; adding a test framework is the user's call.
8. Gate: the user confirms the `manual` cases and the run; set Test status in the feature README.
