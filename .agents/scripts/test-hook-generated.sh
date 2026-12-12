#!/usr/bin/env bash
# Tests for .agents/hooks/hook-generated.sh. Runs in a temp copy; never touches the real generated-paths.
set -u
here="$(cd "$(dirname "$0")/.." && pwd)"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/.agents/hooks"
cp "$here/hooks/hook-generated.sh" "$tmp/.agents/hooks/"
fail=0
run() { # name expected_exit path event
  local out code
  out=$(printf '{"hook_event_name":"%s","tool_input":{"file_path":"%s"}}' "$4" "$3" | bash "$tmp/.agents/hooks/hook-generated.sh" 2>&1); code=$?
  if [ "$code" = "$2" ]; then echo "ok   $1"; else echo "FAIL $1 (exit $code, want $2): $out"; fail=1; fi
}
run "no config allows" 0 "$tmp/proto/go/a.go" PreToolUse
printf '# c\nproto/go/\nproto/python/\n**/*.pb.go\n' > "$tmp/.agents/generated-paths"
run "folder blocked" 2 "$tmp/proto/go/fga/a.go" PreToolUse
run "second folder blocked" 2 "$tmp/proto/python/x_pb2.py" PreToolUse
run "glob blocked" 2 "$tmp/svc/a.pb.go" PreToolUse
run "normal file allowed" 0 "$tmp/svc/api/main.go" PreToolUse
run "similar prefix allowed" 0 "$tmp/proto/gone/a.go" PreToolUse
run "post event ignored" 0 "$tmp/proto/go/a.go" PostToolUse
run "outside repo allowed" 0 "/etc/hosts" PreToolUse
out=$(printf 'not json' | bash "$tmp/.agents/hooks/hook-generated.sh" 2>&1); [ $? = 0 ] && echo "ok   bad json allowed" || { echo "FAIL bad json"; fail=1; }
exit $fail
