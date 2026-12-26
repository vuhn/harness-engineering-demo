# Developer tasks of the api service. Run from this folder.
# mockgen is pinned by the `tool` line in go.mod.

# Interfaces to mock. Each gets <its folder>/mocks/<file>_mock.go (package mocks), beside the interface.
# Add the interface's source file here when a unit test needs to replace it.
MOCK_SOURCES := \
	internal/domain/gateway/unit_of_work.go \
	internal/domain/gateway/access_writer.go \
	internal/domain/gateway/user_repository.go \
	internal/domain/gateway/password_verifier.go \
	internal/domain/gateway/sign_in_limiter.go \
	internal/domain/gateway/token_issuer.go \
	internal/usecase/sign_in.go \
	internal/usecase/helper/authorizer.go \
	internal/usecase/helper/caller_identifier.go \
	internal/usecase/helper/tenant_authorizer.go \
	internal/usecase/helper/item_pager.go \
	internal/usecase/helper/folder_describer.go \
	internal/usecase/my_tenant_lister.go \
	internal/usecase/top_folder_lister.go \
	internal/usecase/folder_children_lister.go \
	internal/usecase/folder_viewer.go \
	internal/usecase/folder_creator.go \
	internal/usecase/folder_renamer.go \
	internal/usecase/folder_mover.go \
	internal/usecase/folder_deleter.go \
	internal/usecase/helper/access_write_guard.go \
	internal/domain/gateway/token_verifier.go \
	internal/domain/gateway/access_checker.go \
	internal/domain/gateway/tenant_repository.go \
	internal/domain/gateway/item_repository.go \
	internal/domain/gateway/membership_repository.go \
	internal/domain/gateway/platform_admin_repository.go \
	internal/usecase/admin/user_deactivator.go \
	internal/usecase/admin/user_reactivator.go \
	internal/usecase/admin/platform_admin_granter.go \
	internal/usecase/admin/platform_admin_revoker.go \
	internal/usecase/admin/tenant_lister.go \
	internal/usecase/admin/tenant_viewer.go \
	internal/usecase/admin/member_remover.go \
	internal/usecase/admin/member_role_changer.go \
	internal/usecase/admin/member_adder.go \
	internal/usecase/admin/member_lister.go \
	internal/usecase/admin/tenant_deleter.go \
	internal/usecase/admin/tenant_reactivator.go \
	internal/usecase/admin/tenant_suspender.go \
	internal/usecase/admin/tenant_assistant_setter.go \
	internal/usecase/admin/tenant_renamer.go \
	internal/usecase/admin/tenant_creator.go \
	internal/usecase/admin/user_lister.go \
	internal/usecase/admin/user_viewer.go \
	internal/usecase/admin/user_creator.go \
	internal/usecase/admin/user_editor.go \
	internal/domain/gateway/password_hasher.go \
	internal/domain/gateway/activity_recorder.go \
	internal/handler/grpc/helper/validator_helper.go

MOCK_DIRS := $(sort $(foreach f,$(MOCK_SOURCES),$(dir $(f))mocks))

# goose runs from its own module at a pinned version, so its drivers stay out of go.mod.
GOOSE := go run -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.30.2
# := so that a DATABASE_URL in your shell is never picked up; override with `make migrate-up DB_URL=...`
DB_URL := postgres://postgres:postgres@127.0.0.1:5433/knowledge_hub?sslmode=disable
MIGRATE := $(GOOSE) -dir migrations postgres '$(DB_URL)'
# the local OpenFGA of infra/compose.yaml and its local development key
FGA_URL := http://127.0.0.1:8081
FGA_KEY := local-fga-key
# what the live tests need; without it they are skipped
LIVE_ENV := TEST_DATABASE_URL='$(DB_URL)' TEST_FGA_API_URL='$(FGA_URL)' TEST_FGA_API_TOKEN='$(FGA_KEY)'

.PHONY: mock mock-check test db-up migrate-up migrate-down migrate-status migrate-create seed db-test fga-up fga-setup fga-load run integration-test live-test

## mock: regenerate every gomock mock (never edit them by hand)
mock:
	@rm -rf $(MOCK_DIRS)
	@for src in $(MOCK_SOURCES); do \
		dir=$$(dirname $$src)/mocks; \
		go tool mockgen -typed -write_command_comment=false -source=$$src \
			-destination=$$dir/$$(basename $$src .go)_mock.go -package=mocks || exit 1; \
	done
	@echo "generated mocks in $(MOCK_DIRS)"

## mock-check: fail when the committed mocks differ from what `make mock` generates
mock-check:
	@before=$$(find $(MOCK_DIRS) -name '*_mock.go' 2>/dev/null | sort | xargs shasum 2>/dev/null | shasum); \
	$(MAKE) --no-print-directory mock >/dev/null; \
	after=$$(find $(MOCK_DIRS) -name '*_mock.go' | sort | xargs shasum | shasum); \
	if [ "$$before" != "$$after" ]; then echo "mocks were out of date and are regenerated: review and commit them" >&2; exit 1; fi; \
	echo "mocks are up to date"

## test: unit tests
test:
	go vet ./... && go test -v -count=1 ./...

## db-up: start the local Postgres on 127.0.0.1:5433
db-up:
	@$(MAKE) --no-print-directory -C ../../../.. db-up

## migrate-up: apply pending migrations
migrate-up: db-up
	@$(MIGRATE) up

## migrate-down: revert the last migration (drops its data)
migrate-down: db-up
	@$(MIGRATE) down

## migrate-status: list migrations as applied or pending
migrate-status: db-up
	@$(MIGRATE) status

## migrate-create: new empty migration, make migrate-create name=add_x
migrate-create:
	@test -n "$(name)" || { echo "usage: make migrate-create name=<name>"; exit 1; }
	@$(GOOSE) -s -dir migrations create $(name) sql

## seed: load the demo data (safe to repeat)
seed: db-up
	@$(GOOSE) -dir seeds -no-versioning postgres '$(DB_URL)' up

## db-test: integration tests of the SQL, each in a throwaway database
db-test: db-up
	@TEST_DATABASE_URL='$(DB_URL)' go test -count=1 -v ./migrations/

## fga-up: start the local OpenFGA on 127.0.0.1:8081
fga-up:
	@$(MAKE) --no-print-directory -C ../../../.. fga-up

## fga-setup: create the OpenFGA store, write the model and write .env.local (safe to repeat)
fga-setup: fga-up
	@DATABASE_URL='$(DB_URL)' FGA_API_URL='$(FGA_URL)' FGA_API_TOKEN='$(FGA_KEY)' go run ./cmd/fga-setup

## fga-load: add to OpenFGA the tuples the database implies (safe to repeat; after fga-setup)
fga-load: db-up fga-up
	@test -f .env.local || { echo "no .env.local: run make fga-setup first"; exit 1; }
	@set -a; . ./.env.local; set +a; go run ./cmd/fga-load

## run: start the api service with the settings fga-setup wrote
run: db-up fga-up
	@test -f .env.local || { echo "no .env.local: run make fga-setup first"; exit 1; }
	@set -a; . ./.env.local; set +a; go run ./cmd/api

## integration-test: the built commands (tests/integration) in Testcontainers containers of their own: Postgres and OpenFGA (Docker only)
integration-test:
	@TEST_INTEGRATION=1 go test -v -count=1 ./tests/integration/

## live-test: every test, against the local Postgres and OpenFGA, in throwaway databases and stores
live-test: db-up fga-up
	@$(LIVE_ENV) go test -v -count=1 -p 1 ./...
