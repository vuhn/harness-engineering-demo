#!/usr/bin/env bash
# Tests for the git guard hook. Each case is a shell command; want = pass | block.
# Runs in a temporary repository, so nothing is committed or pushed.
cd "$(dirname "$0")/../.." || exit 1
hook="$PWD/.agents/hooks/hook-git-guard.sh"
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
git init -q "$t" && cd "$t" || exit 1
fail=0; n=0
on() { git symbolic-ref HEAD "refs/heads/$1"; }
run() { # want, command
  n=$((n+1))
  printf '%s' "$2" | python3 -c 'import json,sys;print(json.dumps({"tool_input":{"command":sys.stdin.read()}}))' \
    | bash "$hook" >/dev/null 2>&1 && got=pass || got=block
  [ "$got" = "$1" ] || { printf 'FAIL want %s got %s on %s: %s\n' "$1" "$got" "$(git symbolic-ref --short HEAD)" "$2"; fail=1; }
}

on feat/x
run pass  'git status'
run pass  'git push origin feat/x'
run pass  'git push -u origin HEAD'
run pass  'git commit -m "docs: never push to main"'
run pass  'echo "git push origin main"'
run pass  'grep -rn "git commit" docs'
run pass  $'cat > notes.md <<\'EOF\'\ngit push origin main\nCo-Authored-By: x\nEOF'
run pass  'ls # git push origin main'
run pass  'git log main'
run pass  'git push origin feat/maintenance'
run block 'git push origin main'
run block 'git push origin HEAD:master'
run block 'git push origin +HEAD:refs/heads/main'
run block 'git -C . push origin main'
run block 'ls && git push origin main'
run block $'ls\ngit push origin main'
run block 'bash -c "git push origin main"'
run block $'bash <<EOF\ngit push origin main\nEOF'
run block 'X=1 /usr/bin/git push origin main'
run block 'git push origin wt-abc'
run block 'git commit -m "x" -m "Co-Authored-By: a <a@b.c>"'
run block $'git commit -m "$(cat <<\'EOF\'\nfix\n\nCo-Authored-By: a <a@b.c>\nEOF\n)"'

on main
run block 'git commit -m x'
run block 'git push'
run pass  'git status'
run pass  'echo "git commit"'

on wt-1
run block 'git push origin'
run pass  'git push origin HEAD:feat/x'
run pass  'git commit -m x'

[ $fail = 0 ] && echo "git-guard: $n cases ok"
exit $fail
