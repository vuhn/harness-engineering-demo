#!/usr/bin/env bash
# PreToolUse hook (Claude Code Edit|Write / Antigravity edit_file|write_file).
# Block hand edits to generated code listed in .agents/generated-paths. Reads the tool call JSON on stdin.
set -u
root="$(cd "$(dirname "$0")/../.." && pwd)"
input=$(cat)
python3 - "$root" "$input" <<'PY'
import fnmatch, json, os, sys

root, raw = sys.argv[1], sys.argv[2]
try:
    d = json.loads(raw)
except Exception:
    d = {}
agy = "toolCall" in d or "hookEventName" in d
file = (d.get("toolCall", {}).get("args", {}).get("Path", "") if agy
        else d.get("tool_input", {}).get("file_path", ""))
event = d.get("hookEventName", "") if agy else d.get("hook_event_name", "")

def allow():
    if agy:
        print('{"decision":"allow"}' if event == "PreToolUse" else "{}")
    sys.exit(0)

if not file or event != "PreToolUse":
    allow()
cfg = os.path.join(root, ".agents", "generated-paths")
try:
    lines = [l.strip() for l in open(cfg) if l.strip() and not l.lstrip().startswith("#")]
except OSError:
    allow()
rel = os.path.relpath(os.path.realpath(file), os.path.realpath(root)) if os.path.isabs(file) else os.path.normpath(file)
if rel.startswith(".."):
    allow()
for pat in lines:
    hit = rel.startswith(pat) if pat.endswith("/") else (fnmatch.fnmatch(rel, pat) or fnmatch.fnmatch(os.path.basename(rel), pat))
    if hit:
        msg = (f"Blocked: {rel} is generated code (listed in .agents/generated-paths). "
               "Change the schema and run the project's generate command instead.")
        if agy:
            print(json.dumps({"decision": "deny", "reason": msg}))
            sys.exit(0)
        print(msg, file=sys.stderr)
        sys.exit(2)
allow()
PY
