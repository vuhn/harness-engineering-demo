---
name: clarify-requirements
description: Stage 1 of the feature SDLC. Turn a basic requirement into clear, agreed requirements by asking targeted questions; writes specs/<feature>/requirements.md. Use at the start of a feature or when a requirement is ambiguous.
---

# Clarify requirements

Goal: no misunderstanding, and a balance between the business ask and the current system so effort stays small.

1. Read the raw ask (prompt, `prds/*`), `ARCHITECTURE.md`, and the docs that the feature touches. Explore the code before asking anything the code answers.
2. Find gaps: actors and roles, authorization (new action? who may do it?), data (existing rows, migration), edge cases and failure behavior, UI vs API only, scale, third parties and infra, conflicts with the rules and non-goals in CLAUDE.md.
3. Ask the user in one batch (AskUserQuestion, 1-4 questions, recommended option first). Where a PO/biz answer is needed, list those separately as "to confirm with PO" and propose a default that minimizes effort against the current system (e.g. reuse an existing role or concept instead of adding a new one).
4. Write `specs/<feature>/requirements.md` from `specs/_templates/requirements.md`: problem, outcome, scope/out, verifiable acceptance criteria, impact on current system, decisions, open questions. Open questions must be empty or explicitly assigned before approval.
5. Gate: user approves. Later changes to requirements after planning started are rework; note them in the file.
