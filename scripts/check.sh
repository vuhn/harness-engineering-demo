#!/usr/bin/env bash
# The project check: contract check, lint, tests, frontend, Terraform, migrations check.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export PATH="$PATH:$(go env GOPATH)/bin"
base="${BASE_BRANCH:-main}"

echo "== proto contract"
(cd proto && buf lint)
if git cat-file -e "$base:proto/buf.yaml" 2>/dev/null; then
  (cd proto && buf breaking --against "../.git#branch=$base,subdir=proto")
else
  echo "buf breaking SKIPPED: $base has no proto/ yet"
fi
scripts/generate-proto.sh --check
make -C src/services/go/api mock-check

echo "== go"
for m in proto/go src/services/go/api src/services/go/gateway; do
  (cd "$m" && test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...)
done

echo "== frontend"
for app in admin app; do
  (cd "src/services/frontend/$app" && npm ci --no-audit --no-fund && npm run check)
done

echo "== terraform"
make tf-check

echo "== permissions"
bash .agents/scripts/check-permissions.sh

echo "== migrations"
MIGRATIONS_DIR=src/services/go/api/migrations bash .agents/scripts/check-migrations.sh
echo "check passed"
