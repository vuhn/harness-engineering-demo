#!/usr/bin/env bash
# PreToolUse hook (Claude Code Bash / Antigravity run_command). Enforces the git rules of CLAUDE.md:
#  1. no commit or push on main/master; 2. temp branches (wt-*, worktree-agent-*, working-tree-*) are never pushed;
#  3. commits carry the user as the only author: no Co-Authored-By / agent attribution lines,
#     no author override, and no attribution in PR text (gh pr, or the GitHub MCP tools);
#  4. a message given with -m follows Conventional Commits, and its scope, if any, is a service name or terraform.
set -u
guard="$(cd "$(dirname "$0")" && pwd)/git-guard.py" # resolved before any cd
input=$(cat)
mode=$(printf '%s' "$input" | python3 -c 'import sys,json;d=json.load(sys.stdin);print("agy" if ("toolCall" in d or "hookEventName" in d) else "claude")' 2>/dev/null)
[ -z "$mode" ] && mode="claude"
if [ "$mode" = "agy" ]; then
  cd "$(dirname "$0")/../.." # Antigravity runs hooks from .agents/; Claude keeps the session cwd (worktrees)
  cmd=$(printf '%s' "$input" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("toolCall",{}).get("args",{}).get("CommandLine",""))' 2>/dev/null)
else
  cmd=$(printf '%s' "$input" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("tool_input",{}).get("command",""))' 2>/dev/null)
fi
allow() {
  [ "$mode" = "agy" ] && printf '{"decision":"ask"}\n'
  exit 0
}
block() {
  msg="Blocked: $1 (CLAUDE.md, Git rules)"
  if [ "$mode" = "agy" ]; then
    python3 -c 'import json,sys;print(json.dumps({"decision":"deny","reason":sys.argv[1]}))' "$msg"
    exit 0
  fi
  echo "$msg" >&2
  exit 2
}
# GitHub MCP tools: judge only the message fields, never file contents.
texts=$(printf '%s' "$input" | python3 -c 'import sys,json
d=json.load(sys.stdin)
if d.get("tool_name","").startswith("mcp__"):
    for k in ("title","body","message","commit_title","commit_message"): print(d.get("tool_input",{}).get(k) or "")' 2>/dev/null)
if [ -n "$texts" ]; then
  reason=$(python3 "$guard" --text "$texts" 2>&1) || block "$reason"
  allow
fi
case "$cmd" in *git*|*gh*) ;; *) allow;; esac
reason=$(python3 "$guard" "$cmd" 2>&1) || block "$reason"
allow
