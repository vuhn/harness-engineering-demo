#!/usr/bin/env bash
# Generate the shared stubs into proto/go (Go) and proto/python/{core,admin} (Python). Never edit them by hand.
#   scripts/generate-proto.sh           write the stubs
#   scripts/generate-proto.sh --check   generate into a temp folder and fail on drift
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$PATH:$(go env GOPATH)/bin"

PROTOC_GEN_GO_VERSION="1.36.12"
PROTOC_GEN_GO_GRPC_VERSION="1.5.1"
PROTOC_GEN_GRPC_GATEWAY_VERSION="2.34.0"

need() { # tool, version, install command
  local got
  got="$("$1" --version 2>/dev/null | awk '{print $NF}' | sed 's/^v//')" || got=""
  if [ "$got" != "$2" ]; then
    echo "$1 version $2 required (found: ${got:-none}). Install: $3" >&2
    exit 1
  fi
}
command -v buf >/dev/null || { echo "buf is required: https://buf.build/docs/installation" >&2; exit 1; }
need protoc-gen-go "$PROTOC_GEN_GO_VERSION" "go install google.golang.org/protobuf/cmd/protoc-gen-go@v$PROTOC_GEN_GO_VERSION"
need protoc-gen-go-grpc "$PROTOC_GEN_GO_GRPC_VERSION" "go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v$PROTOC_GEN_GO_GRPC_VERSION"

# Its --version prints "Version v<x>, commit ...", so it is checked from the build info.
gateway="$(command -v protoc-gen-grpc-gateway)" || gateway=""
if [ -z "$gateway" ] || ! go version -m "$gateway" | grep -q "[[:space:]]mod[[:space:]].*grpc-gateway/v2[[:space:]]*v$PROTOC_GEN_GRPC_GATEWAY_VERSION[[:space:]]"; then
  echo "protoc-gen-grpc-gateway version $PROTOC_GEN_GRPC_GATEWAY_VERSION required. Install: go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v$PROTOC_GEN_GRPC_GATEWAY_VERSION" >&2
  exit 1
fi

command -v uv >/dev/null || { echo "uv is required for the Python stubs: https://docs.astral.sh/uv/" >&2; exit 1; }

# Top-level Python packages of the stubs, one per folder of proto/.
python_packages="core admin"

# Python: grpcio-tools is pinned in proto/python/pyproject.toml and uv.lock (--frozen).
gen_python() { # output folder
  local include package
  for package in $python_packages; do mkdir -p "$1/$package/v1"; done
  include="$(mktemp -d)"
  # The schemas plus their pinned dependencies (google/api), only to resolve imports:
  # stubs are generated for our own files.
  (cd "$root/proto" && buf export . --output "$include")
  (cd "$root/proto" && uv run --project python --frozen --only-group generate \
    python -m grpc_tools.protoc -I "$include" \
    --python_out="$1" --pyi_out="$1" --grpc_python_out="$1" $(find . -name '*.proto' -not -path './go/*' -not -path './python/*' | sed 's|^\./||' | sort))
  rm -rf "$include"
  # Package markers so the stubs import as a regular package.
  # Only in the generated packages: "$1" also holds the uv virtualenv.
  for package in $python_packages; do
    find "$1/$package" -type d -not -name __pycache__ -exec touch {}/__init__.py \;
    find "$1/$package" -name __pycache__ -prune -exec rm -rf {} +
  done
}

if [ "${1:-}" = "--check" ]; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  (cd "$root/proto" && buf generate --output "$tmp/buf")
  gen_python "$tmp/python"
  ok=1
  diff -r "$tmp/buf/go" "$root/proto/go" -x go.mod -x go.sum >&2 || ok=0
  for package in $python_packages; do
    diff -r "$tmp/python/$package" "$root/proto/python/$package" -x __pycache__ >&2 || ok=0
  done
  if [ "$ok" = 0 ]; then echo "stubs are out of date: run scripts/generate-proto.sh" >&2; exit 1; fi
  echo "proto stubs are up to date"
else
  (cd "$root/proto" && buf generate)
  for package in $python_packages; do rm -rf "$root/proto/python/$package"; done
  gen_python "$root/proto/python"
  echo "generated proto/go and proto/python/{core,admin}"
fi
