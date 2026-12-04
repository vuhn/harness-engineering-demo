---
name: test-plan
description: Stage 6 of the feature SDLC. Produce and run the manual or end-to-end test checklist for a feature from its acceptance criteria. Use after tasks are built, before release.
---

# Test

1. From `requirements.md` acceptance criteria and `plan.md` test plan, write the checklist into the "Test plan" section of `plan.md`: one row per criterion with exact steps, the actor (a test account), and the expected result (status code, permission outcome, UI state). Include deny cases, not only allow.
2. Automated first: run the project check and live tests as relevant (ask first if live tests reset data); add missing tests rather than manual steps where cheap.
3. Run what can be run (calls against a running service; the UI in a running app) and record real results, not expectations. Anything not run is marked "not run".
4. Failures become failing tests first, then fixes. Gate: user confirms the manual parts; set Test status in the feature README.
