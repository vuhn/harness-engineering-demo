#!/usr/bin/env bash
# Keep a committed, per-user copy of the state of a local env root.
#   backup-state.sh backup  <env root> [--force] [--allow-secrets]
#   backup-state.sh restore <env root> [--force]
# The user is the git user.name (override: TF_STATE_USER).
set -euo pipefail

die() { echo "backup-state: $*" >&2; exit 1; }

usage="usage: backup-state.sh backup|restore <env root> [--force] [--allow-secrets]"
[ $# -ge 2 ] || die "$usage"
mode=$1
[ -d "$2" ] || die "no such folder: $2"
root=$(cd "$2" && pwd)
shift 2
force=0
allow_secrets=0
for arg in "$@"; do
  case $arg in
    --force) force=1 ;;
    --allow-secrets) allow_secrets=1 ;;
    *) die "$usage" ;;
  esac
done

case $root in
  */envs/local) ;;
  *) die "only envs/local state is kept in git, got $root" ;;
esac

user=${TF_STATE_USER:-$(git -C "$root" config user.name || true)}
user=$(printf '%s' "$user" | LC_ALL=C tr '[:upper:]' '[:lower:]' | LC_ALL=C tr -cs 'a-z0-9' '-' | sed 's/^-//; s/-$//')
[ -n "$user" ] || die "no git user.name; set TF_STATE_USER"

state=$root/terraform.tfstate
copy=$root/state-backup/$user.local-state.tfstate

# Terraform writes one top-level key per line.
field() { sed -n "s/^  \"$2\": \"\{0,1\}\([^\",]*\)\"\{0,1\},\{0,1\}\$/\1/p" "$1"; }

check_state() {
  [ -s "$1" ] || die "missing or empty: $1"
  [ -n "$(field "$1" lineage)" ] && [ -n "$(field "$1" serial)" ] || die "not a Terraform state file: $1"
}

case $mode in
  backup)
    check_state "$state"
    if [ "$allow_secrets" -eq 0 ] &&
      grep -qE '"type": "(aws_iam_access_key|aws_secretsmanager_secret_version|aws_ssm_parameter|aws_db_instance|random_password|tls_private_key)"' "$state"; then
      die "the state holds resources that store secrets in plain text; if they are all fake local values, pass --allow-secrets"
    fi
    if [ -f "$copy" ] && [ "$force" -eq 0 ]; then
      check_state "$copy"
      [ "$(field "$state" lineage)" = "$(field "$copy" lineage)" ] ||
        die "the state has another lineage than the backup (was the local state lost and recreated?); restore, or pass --force"
      [ "$(field "$state" serial)" -ge "$(field "$copy" serial)" ] ||
        die "the state is older than the backup; restore, or pass --force"
    fi
    mkdir -p "$root/state-backup"
    cp "$state" "$copy"
    echo "saved $copy"
    ;;
  restore)
    check_state "$copy"
    [ ! -e "$state" ] || [ "$force" -eq 1 ] || die "$state exists; pass --force to replace it"
    cp "$copy" "$state"
    echo "restored $state from $copy; run terraform plan before any apply"
    ;;
  *) die "$usage" ;;
esac
