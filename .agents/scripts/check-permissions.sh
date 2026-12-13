#!/usr/bin/env bash
# Every permission key used in code or an FGA model must be listed in the permission source.
# Usage: check-permissions.sh [repo root]. It cannot tell that a check is missing or wrong: reviewers do that.
set -euo pipefail
root="${1:-$(cd "$(dirname "$0")/../.." && pwd)}"
python3 -I - "$root" <<'PY'
import os, re, sys

root = sys.argv[1]
source = "docs/permissions-list.md"
key = r"(?:platform|tenant)(?:\.[a-z_]+){2,}"
with open(os.path.join(root, source)) as f:
    listed = set(re.findall(r"^\| `(%s)` \|" % key, f.read(), re.M))
if not listed:
    sys.exit(f"{source}: no permission keys found")
errors = [f"{source}: {k} is longer than 50 characters" for k in sorted(listed) if len(k) > 50]

literal = re.compile(r"""["'`](%s)["'`]""" % key)
relation = re.compile(r"\bdefine\s+((?:platform|tenant)\.[^\s:]+)\s*:")
skip = {".git", "node_modules", ".venv", "__pycache__", "mocks"}
for folder, dirs, files in os.walk(root):
    dirs[:] = [d for d in dirs if d not in skip]
    top = os.path.relpath(folder, root).split(os.sep)[0]
    for name in files:
        if name.endswith(".fga"):
            pattern = relation
        elif top in ("src", "proto") and name.endswith((".go", ".py", ".ts", ".tsx", ".proto", ".yaml", ".yml", ".json")):
            pattern = literal
        else:
            continue
        path = os.path.join(folder, name)
        with open(path, errors="replace") as f:
            for number, line in enumerate(f, 1):
                errors += [f"{os.path.relpath(path, root)}:{number}: {k} is not in {source}"
                           for k in pattern.findall(line) if k not in listed]
if errors:
    sys.exit("\n".join(errors))
print(f"permissions ok ({len(listed)} keys listed)")
PY
