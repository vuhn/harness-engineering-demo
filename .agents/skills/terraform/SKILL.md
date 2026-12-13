---
name: terraform
description: Write or change infrastructure as code with Terraform following the repo's layout (modules and services/<name>/envs/<env>), with local state backed up per user. Use for any task touching `.tf` or `.tfvars` files, Terraform modules or state, or that adds a cloud resource (S3, SQS, IAM, RDS...).
---

# Terraform

Read first: `docs/ARCHITECTURE.md` (which services use which resources; S3 prefixes, queues, DLQs) and the existing code under `infra/terraform/`. Do not create a resource the design does not call for.

## Layout

```text
infra/terraform/
  .gitignore                  copied from this skill's templates/gitignore
  ../compose.yaml             the local emulator, copied from templates/compose.yaml
  modules/<name>/             reusable: s3, sqs, iam, ...
  services/shared/envs/<env>/       resources several services use
  services/<service>/envs/<env>/    one service: api, gateway, agent, ...
```

- `<env>` is `local`, `dev`, `prod`. `<service>` is the service's folder name under `src/services/<language>/`.
- Each `envs/<env>` folder is one **root module** with its own state. Terraform runs only there. No CLI workspaces.
- A resource has one owner. Used by one service: that service. Used by several (network, shared bucket, database): `shared`. Apply `shared` first.
- A service reads a `shared` resource with a data source by its name, not `terraform_remote_state`.
- Envs of a service differ by values, not by code. When they start to copy blocks, move the blocks into a module.
- Create only what the task needs: no empty folders, envs or modules for later.

## Files

Root module:

| File | Holds |
| --- | --- |
| `terraform.tf` | `required_version`, `required_providers` |
| `backend.tf` | the `backend` block |
| `providers.tf` | `provider` blocks |
| `main.tf` | module calls, resources, data sources (split by topic, e.g. `queues.tf`, when long) |
| `variables.tf`, `outputs.tf`, `locals.tf` | as named; skip a file that would be empty |
| `terraform.tfvars` | non-secret values, committed |
| `.terraform.lock.hcl` | written by `init`, committed, never edited |

Module: `main.tf`, `variables.tf`, `outputs.tf`, `versions.tf`, `README.md` (purpose, one example call).

## Modules

- A module exists when it is used twice or it enforces a standard (an encrypted private bucket, a queue with its DLQ). Do not wrap a single resource and pass every argument through.
- No `provider` or `backend` block in a module. `versions.tf` sets a lower bound only (`>= 6.0`); roots set the upper bound (`~> 6.0`).
- Secure settings are fixed inside the module, not optional variables.
- Local source paths (`../../../../modules/sqs`). A registry module needs an exact `version` and the user's approval.
- One level of nesting: modules do not build large trees of other modules.

## Style

- `snake_case` names; do not repeat the type (`aws_sqs_queue.index`, not `index_queue`). The only one of its kind is `this`.
- Every variable and output has a `description`; every variable has a `type`. Add `validation` where a wrong value would apply cleanly.
- `for_each` over maps or sets; `count` only to switch one resource on or off.
- Cloud names are `<project>-<env>-<service>-<purpose>` from `locals`. Project here: `knowledge-hub`.
- Tags through the provider's `default_tags`: `Project`, `Env`, `Service`, `ManagedBy = "terraform"`.
- A refactor uses `moved` blocks, taking over a resource uses `import` blocks, dropping one without deleting it uses `removed` blocks. Do not use `terraform state mv` or `rm` for this.
- Stateful resources (buckets with data, databases) set `lifecycle { prevent_destroy = true }` outside `local`.

## Security

- No credentials or secrets in `.tf`, `.tfvars` or defaults. `sensitive = true` hides output only: the value is still plain text in state.
- IAM: least privilege, built with `aws_iam_policy_document`, no `*` action or resource without a written reason. Prefer roles; no access keys.
- S3: block public access, encryption at rest. SQS: encryption, a DLQ with a redrive policy.

## Local env

It targets [Floci](https://floci.io/aws/), a local AWS emulator, never a real account.

```bash
docker compose -f infra/compose.yaml up -d    # http://localhost:4566
```

- `terraform.tfvars`: `region = "us-east-1"`, `aws_endpoint_url = "http://localhost:4566"`. Any credentials work; the account ID is `000000000000`.
- Keep `FLOCI_STORAGE_MODE: persistent` and its volume. The default (`memory`) drops every resource on restart while the state still lists them. `docker compose down -v` deletes the data too, and that of every other service in the file (this repo: Postgres on 5433).
- Keep the image version pinned; upgrade it on purpose.
- S3, SQS, SNS, IAM and STS run inside Floci. RDS, Lambda and other engine-backed services need the Docker socket mounted, which gives the container control of the host: ask the user first.
- It is an emulator: a successful apply does not prove IAM permissions or cloud behavior (S3 auth enforcement is off by default).

```hcl
# terraform.tf
terraform {
  required_version = ">= 1.14"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

# backend.tf
terraform {
  backend "local" {
    path = "terraform.tfstate"
  }
}

# providers.tf
provider "aws" {
  region                      = var.region
  access_key                  = "test" # fake: the emulator accepts anything
  secret_key                  = "test"
  s3_use_path_style           = true
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  # list every service the root uses
  endpoints {
    s3  = var.aws_endpoint_url
    sqs = var.aws_endpoint_url
    iam = var.aws_endpoint_url
    sts = var.aws_endpoint_url
  }

  default_tags {
    tags = local.tags
  }
}
```

## State

- State lives in the env folder and is ignored by git. Never edit it by hand.
- **Local only:** a per-user copy is committed, so a deleted state can be recovered: `envs/local/state-backup/<git-user>.local-state.tfstate`. It must not be named `.tf`, which Terraform would parse as code.
- After every `apply` or `destroy` in `envs/local`:

  ```bash
  .agents/skills/terraform/scripts/backup-state.sh backup infra/terraform/services/<service>/envs/local
  ```

  Commit the copy only when the user asks to commit. Touch only your own user's file.
- Recover: the same script with `restore`, then `terraform plan`. The state matches only the resources on the machine that wrote it; if Floci's volume was deleted, `plan` shows them as to be created.
- The script refuses to overwrite a backup with an older or unrelated state, and to save state that holds secrets. Do not pass `--force` or `--allow-secrets` without the user's approval.
- **Cloud envs** (`dev`, `prod`): the backend will be S3, and state is never committed. This is not designed yet: stop and ask before creating one.

## Commands

```bash
terraform fmt -recursive infra/terraform
cd infra/terraform/services/<service>/envs/<env>
terraform init
terraform validate
terraform plan -out=tfplan   # read it: every destroy or replace must be intended
terraform apply tfplan
```

`apply` and `destroy` in `local` are fine when the task needs them. Anywhere else, never run them: a person does. Never use `-auto-approve` or `-target` outside `local`.

## Done means

- `terraform fmt -check -recursive infra/terraform` passes, and `init -backend=false` plus `validate` pass in every root that uses what changed (`tflint` too if installed).
- The `plan` was read and summarized to the user, or said to be not run and why.
- `.terraform.lock.hcl` is included; docs that name the resources are aligned.
- The project check passes. The first task that adds `infra/terraform/` also adds the `fmt`, `init -backend=false` and `validate` steps to `scripts/check.sh`.
