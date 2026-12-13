#!/usr/bin/env bash
# Tests check-permissions.sh against a throwaway repo.
set -euo pipefail
check="$(cd "$(dirname "$0")" && pwd)/check-permissions.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/docs" "$tmp/src" "$tmp/model"
failed=0

expect() { # name, wanted exit: 0 or 1
  local got=0
  bash "$check" "$tmp" >/dev/null 2>&1 || got=1
  if [ "$got" = "$2" ]; then echo "ok   $1"; else echo "FAIL $1"; failed=1; fi
}

echo '| `tenant.document.view` | `document` |' > "$tmp/docs/permissions-list.md"
echo 'const p = "tenant.document.view"' > "$tmp/src/a.go"
echo '    define tenant.document.view: viewer' > "$tmp/model/a.fga"
expect "listed keys pass" 0

echo 'const q = "tenant.document.purge"' > "$tmp/src/b.go"
expect "unlisted key in code fails" 1
rm "$tmp/src/b.go"

echo '    define platform.tenant.purge: admin' > "$tmp/model/b.fga"
expect "unlisted key in model fails" 1
rm "$tmp/model/b.fga"

echo 'no table' > "$tmp/docs/permissions-list.md"
expect "empty source fails" 1
exit "$failed"
