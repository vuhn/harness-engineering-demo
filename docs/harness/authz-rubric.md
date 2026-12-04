# Authorization rubric

Used only by the `authz-reviewer` agent. Score each row 0-2, or `n/a` with a reason. Cite `file:line` for every score below 2.

| Dimension | 0 | 1 | 2 |
| --- | --- | --- | --- |
| Coverage | An action or data path has no permission check | Checked, but not at every entry point | Every action and entry point is checked before any work |
| Fail closed | An error, a missing value or an unknown case allows access | Denies, but by chance | Denies on every error and unknown case |
| Data separation | A caller can see or change another tenant's or owner's data | Separated, but only by filtering after loading | Lists and reads return only what the caller may see |
| Grant and revoke | A failure can leave access that should not exist | Safe order, failure handling incomplete | Safe order, every failure undone |
| Tests | No test of a denied case | Some denied cases | Every new rule has allow and deny tests |
| Rules and docs | Breaks a project rule | Docs of the permission rules are stale | Project rules hold and docs match |

**Result:** any 0 is a Block finding, any 1 is a Revise finding. All rows 2 or `n/a` means Accept.

Tune against human judgment: when the reviewer and a person disagree, tighten the wording here and note the change below.

## Tuning log

- (none yet)
