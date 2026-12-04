# Clean-state checklist

Run before ending a session. A session is not done until every box holds.

- [ ] The project check passes (lint, tests, build).
- [ ] New code follows [layer-structure.md](layer-structure.md).
- [ ] If the change touched authorization: live tests pass.
- [ ] The reviews required by [review-rules.md](review-rules.md) say Accept, or what is open is written in the feature README or the task contract.
- [ ] Code, `ARCHITECTURE.md` files, `docs/`, and `README.md` agree (spec first, then code).
- [ ] Unfinished work has its blockers and next step in the feature README or the task contract.
- [ ] No stray debug output, commented-out code, TODOs, or temp files.
- [ ] A fresh session can set up and run the project without manual fixes.
- [ ] For a feature: each `specs/<feature>/` artifact is approved or `skipped: <reason>` and its README status table is current.
- [ ] New migrations pass `.agents/scripts/check-migrations.sh` (part of the project check) and are justified in `db-design.md`.
