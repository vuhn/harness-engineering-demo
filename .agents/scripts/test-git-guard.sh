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
run pass  'git commit -m "feat(api): add tenants"'
run pass  'git commit -am "fix!: drop old field"'
run pass  'git commit -m "feat(terraform): add queue"'
run pass  'git commit --message="docs: update list" -m "any body"'
run pass  'git commit --amend --no-edit'
run pass  $'git commit -m "$(cat <<\'EOF\'\nfeat(api): add tenants\n\nbody\nEOF\n)"'
run block 'git commit -m "add tenants"'
run block 'git commit -am "feat(web): add page"'
run block 'git commit --message="feature: add tenants"'
run block $'git commit -m "$(cat <<\'EOF\'\nadd tenants\nEOF\n)"'

run block 'git commit --author="Bot <b@c.d>" -m "chore: x"'
run block 'git -c user.name=Bot commit -m "chore: x"'
run block 'GIT_AUTHOR_NAME=Bot git commit -m "chore: x"'
run block 'gh pr create --title "feat(api): x" --body "Generated with [Claude Code](https://claude.com)"'
run block $'gh pr edit 1 --body "$(cat <<\'EOF\'\nCo-Authored-By: a <a@b.c>\nEOF\n)"'
run pass  'gh pr create --title "feat(api): x" --body "adds x"'
run pass  'grep -rn "Co-Authored-By" docs'

mcp() { # want, tool, input json
  n=$((n+1))
  printf '{"tool_name":"mcp__github__%s","tool_input":%s}' "$2" "$3" | bash "$hook" >/dev/null 2>&1 && got=pass || got=block
  [ "$got" = "$1" ] || { printf 'FAIL want %s got %s on %s: %s\n' "$1" "$got" "$2" "$3"; fail=1; }
}
mcp pass  create_pull_request '{"title":"feat(api): x","body":"adds x"}'
mcp block create_pull_request '{"title":"x","body":"Generated with [Claude Code](u)"}'
mcp block merge_pull_request '{"commit_message":"Co-Authored-By: a <a@b.c>"}'
mcp pass  push_files '{"message":"docs: rule","files":[{"content":"no Co-Authored-By lines"}]}'

on main
run block 'git commit -m x'
run block 'git push'
run pass  'git status'
run pass  'echo "git commit"'

on wt-1
run block 'git push origin'
run pass  'git push origin HEAD:feat/x'
run pass  'git commit -m "chore: x"'

[ $fail = 0 ] && echo "git-guard: $n cases ok"
exit $fail
