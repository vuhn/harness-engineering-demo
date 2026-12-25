# documents-management status

Stop after: plan

Source ask: `prds/documents-management-requirement.md` (A2, A3, A4, A6, A8, A9 and the file-name part of A7 in `docs/features-list.md`, with P2, P3, P8 and P10 for this content).

| Stage | Artifact | Status |
| --- | --- | --- |
| Requirements | requirements.md | approved (2026-12-25) |
| System design | system-design.md | approved (2026-12-25) |
| DB design | db-design.md | skipped: the tables and indexes exist, no schema change (confirmed by the user, 2026-12-25) |
| Plan | plan.md | approved (2026-12-25), review findings applied after approval; one PR per whole feature, as the ask requires |
| Build | PRs per plan.md | in progress: T1 done (merged, PR #29); T2 built, approved by the user (2026-12-25), PR open; T3 to T7 todo |
| Test | testcases.md, test-runs/ | not started (stopped) |
| Release | release.md | not started (stopped) |

## Blockers / Next step
- Blockers: none
- Next step: merge the PR of T2 (`tasks/T2-contract.md`), set T2 to `done`, then T3. After pulling T2, run `make -C src/services/go/api fga-setup fga-load`
- Added after requirements approval (user, 2026-12-25): at most 50 custom roles per tenant (requirements.md, AC 21)
