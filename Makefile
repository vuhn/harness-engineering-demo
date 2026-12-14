# Local infrastructure and Terraform. Run `make` to list the targets.
# Pick another root with SERVICE= and ENV=, for example: make tf-plan SERVICE=api

SERVICE := shared
ENV := local

TF_DIR := infra/terraform/services/$(SERVICE)/envs/$(ENV)
TF := terraform -chdir=$(TF_DIR)
COMPOSE := docker compose -f infra/compose.yaml
BACKUP := .agents/skills/terraform/scripts/backup-state.sh

.DEFAULT_GOAL := help
.PHONY: help up down db-up fga-up tf-fmt tf-check tf-init tf-plan tf-apply tf-destroy tf-output tf-restore tf-root tf-local

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

up: ## Start the local AWS emulator (Floci)
	$(COMPOSE) up -d --wait floci

down: ## Stop the emulator, Postgres and OpenFGA; their data is kept
	$(COMPOSE) down

db-up: ## Start the local Postgres on 127.0.0.1:5433 (migrations: src/services/go/api)
	$(COMPOSE) up -d --wait postgres

fga-up: ## Start OpenFGA on 127.0.0.1:8081, with its database in the local Postgres
	$(COMPOSE) up -d --wait openfga

tf-fmt: ## Format all Terraform files
	terraform fmt -recursive infra/terraform

tf-check: ## Check format and validate every root (no emulator needed)
	terraform fmt -check -recursive infra/terraform
	@set -e; for dir in infra/terraform/services/*/envs/*/; do \
		echo "validate $$dir"; \
		terraform -chdir="$$dir" init -backend=false -input=false -lockfile=readonly >/dev/null; \
		terraform -chdir="$$dir" validate; \
	done

tf-init: tf-root ## Initialize the root
	$(TF) init -input=false

tf-plan: tf-root up tf-init ## Show what apply would change
	$(TF) plan

tf-apply: tf-local tf-root up tf-init ## Apply (asks first), then back up the state
	$(TF) apply
	bash $(BACKUP) backup $(TF_DIR)

tf-destroy: tf-local tf-root up tf-init ## Destroy the resources (asks first), then back up the state
	$(TF) destroy
	bash $(BACKUP) backup $(TF_DIR)

tf-output: tf-root ## Print the outputs (bucket name, queue URLs)
	$(TF) output

tf-restore: tf-local tf-root ## Restore a lost state from your backup
	bash $(BACKUP) restore $(TF_DIR)

tf-root:
	@test -d $(TF_DIR) || { echo "no Terraform root: $(TF_DIR)"; exit 1; }

# apply and destroy outside local are run by a person, by hand
tf-local:
	@test "$(ENV)" = local || { echo "this target is for ENV=local only"; exit 1; }
