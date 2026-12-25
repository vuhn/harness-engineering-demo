# Decisions

Why the repo is shaped this way. One entry per decision; add new ones at the top.

## Tenant users get their own web app
- **Reason:** the user chose it. Tenant users and platform admins do different work, and the admin app stays small.
- **Rejected:** tenant pages in the admin app; a shared package for the few files both repeat (sign-in, API client).
- **Accepted cost:** those files exist twice.
- **Where:** `src/services/frontend/app`, `specs/documents-management/system-design.md`.

## documents-management is planned as one PR per feature
- **Reason:** the user asked for it, as for platform-admin: each PR can be checked on the web.
- **Rejected:** one task per deployable and endpoint, which stays the default for other features.
- **Accepted cost:** large PRs. Kept: a commit per step, one approved contract per task, both reviewers.
- **Where:** `specs/documents-management/plan.md`.

## A tenant has at most 50 custom roles
- **Reason:** changing a member's role removes them from every custom role of the tenant in one OpenFGA `Write`, which holds 100 tuples. That also repairs what an earlier failure left.
- **Rejected:** removing only the role Postgres names; several `Write` calls.
- **Where:** `docs/features-list.md` A2, `specs/documents-management/system-design.md` "Writes across Postgres and OpenFGA".

## Deleting a folder or document removes no tuples
- **Reason:** `api` looks the live item up in Postgres before it asks OpenFGA, so a deleted one is "not found" whatever the tuples say. A folder can hold more items than one `Write` can carry.
- **Rejected:** deleting the tuples of the whole subtree.
- **Accepted cost:** unused tuples stay in OpenFGA. A check that skips the lookup would be wrong.
- **Where:** `specs/documents-management/system-design.md` "Writes across Postgres and OpenFGA".

## The demo greeting contract is deleted in `v1`
- **Reason:** `proto/core/v1/core.proto` held only the demo `SayHello`. Its only clients were the gateway and tests of this repo.
- **Rejected:** a `v2` package, which `proto-conventions.md` asks of a breaking change and which would exist only to delete a demo.
- **Accepted cost:** `buf breaking` ignored `core/v1/core.proto` until the removal was on `main`. Closed: platform-admin T7 dropped the entry (2026-12-16).
- **Where:** `proto/buf.yaml`, `specs/platform-admin/system-design.md` "Removing `GreetingService`".

## Admin endpoints are kept apart from tenant endpoints
- **Reason:** the user asked for it. Platform admin schemas, handlers, usecases and services are in their own folders, so tenant code cannot reach them by accident.
- **Rejected:** a separate admin deployable; separating only the proto files.
- **Accepted cost:** two proto folders for `api` and one more import rule. The separation grants nothing: every operation still calls the authorizer.
- **Where:** `proto/admin/v1`, `docs/harness/layer-structure.md` "Separating an audience", `specs/platform-admin/system-design.md`.

## Access tuples are loaded by an operator command that only adds
- **Reason:** the seed data, and an emptied OpenFGA store, need the tuples Postgres implies.
- **Rejected:** also removing extra tuples (the user's choice: enough for a local demo).
- **Accepted cost:** a stray tuple left by a failed commit stays until someone repeats or reverses the action.
- **Where:** `cmd/fga-load` of `api`, `docs/permissions-list.md`.

## The web app keeps the login token in `sessionStorage`
- **Reason:** it survives a reload, and the token lasts at most 1 hour.
- **Rejected:** memory only (lost on reload); a cookie (needs CSRF protection and differs from `docs/ARCHITECTURE.md` section 4).
- **Accepted cost:** an injected script could read it.
- **Where:** `src/services/frontend/admin/src/api/session.ts`.

## The sign-in rate limit is held in memory
- **Reason:** the simplest limit that needs no new store.
- **Rejected:** a limit shared between instances.
- **Also decided:** a success clears a key's failures. A full table (10,000 keys) evicts the key with the fewest failures, the oldest of those; refusing new keys instead would let one client block everyone's sign-in.
- **Accepted cost:** it resets on restart and assumes one `api` instance; an attacker on the same address can still slow one account.
- **Where:** `infrastructure/memory` of `api`.

## platform-admin is planned as one PR per feature
- **Reason:** the user chose it. At this early stage, one task per service and endpoint meant 50 PRs; one PR per feature, through `api`, `gateway` and the web app, can be checked on the web.
- **Rejected:** the default "one task = one deployable x one endpoint" of the `plan-tasks` and `build-task` skills, which stays for other features.
- **Accepted cost:** large PRs that are harder to review and revert. Kept: a commit per endpoint, one approved contract per task, both reviewers.
- **Where:** `specs/platform-admin/plan.md`.

## The platform admin web app uses React, Vite and Ant Design
- **Reason:** the user asked for React with a common, easy to use UI framework; Ant Design ships the tables, forms and layout that admin screens need.
- **Rejected:** MUI and Mantine, which are also sound but were judged to need more assembly for data-heavy screens; `services/fe/admin`, the folder in the earlier scratch ask.
- **Accepted cost:** a large JavaScript bundle (about 290 kB gzipped) until routes are split.
- **Where:** `src/services/frontend/admin/`, `scripts/check.sh`.

## The gateway is an edge proxy without business layers
- **Reason:** it holds no business rules and decides no access, and `grpc-gateway` generates the decode, call and encode code.
- **Rejected:** hand-written handlers through `usecase`, `service`, `domain/gateway` and `infrastructure`, which would only pass calls through.
- **Accepted cost:** REST shapes follow the proto messages; the stubs module, and so `api`, depends on `grpc-gateway`.
- **Where:** `docs/harness/layer-structure.md` "Edge proxy services", `src/services/go/gateway/`.

## Knowledge Hub has no teams; tenants define custom roles
- **Reason:** the user chose it. Each member holds one role, `tenant_admin`, `member` or a custom one. A custom role grants only tenant-wide view or edit of content, never a management permission.
- **Rejected:** teams; built-in roles only.
- **Where:** `specs/provision-db-schema/db-design.md`, `docs/permissions-list.md`, `docs/features-list.md`.

## Search is by similarity only
- **Reason:** the user chose the simpler design: embeddings for content, `pg_trgm` for file names.
- **Rejected:** hybrid search with a `tsvector` column.
- **Accepted cost:** exact codes inside a file may rank poorly, and content search needs the embedding model.
- **Where:** `specs/provision-db-schema/db-design.md`, `docs/ARCHITECTURE.md` section 10.

## Migrations are run by the goose tool, with no program of our own
- **Reason:** the user chose the usual way of using goose.
- **Rejected:** a `cmd/db` command wrapping the goose library.
- **Accepted cost:** nothing stops the tool from pointing at a remote database.
- **Where:** `src/services/go/api/Makefile`.

## Migrations and seed data sit outside the application layers
- **Reason:** the user chose it: they are not application code. It follows `fga-demo` (`api/migrations`).
- **Rejected:** `infrastructure/postgres/migration/` and `seed/`; SQL in `migrations/` with its runner left in `infrastructure/postgres/`.
- **Where:** `src/services/go/api/migrations/`, `seeds/`; `docs/harness/layer-structure.md`.

## OpenFGA is written inside the database transaction
- **Reason:** the user chose the simplest handling: no table, no background job.
- **Rejected:** a `fga_tuple_changes` queue applied after the commit.
- **Accepted cost:** a commit that fails, or a call that times out, after OpenFGA applied the write leaves tuples Postgres does not record, which can mean extra access; the transaction stays open during the call.
- **Where:** `docs/ARCHITECTURE.md` section 5, `specs/provision-db-schema/db-design.md`.

## Only the owner moves a folder or document
- **Reason:** the user chose it. A role with edit could otherwise move others' content into its own folder, become its owner and keep access after losing the role.
- **Also decided:** role edit includes view; custom roles grant no management permission; any `member` may create a top-level folder; role edit may delete others' content; operator commands are outside the permission model.
- **Where:** `docs/permissions-list.md`, `docs/features-list.md` P3.

## Only the owner creates inside a folder, and platform admins assign no custom role
- **Reason:** the user chose it. A role holder could plant a folder in another's folder and keep access after losing the role; a platform admin could join a tenant with a custom role and read everything.
- **Also decided:** the login token expires after 1 hour.
- **Where:** `docs/permissions-list.md`, `docs/features-list.md` P3 and PA6, `docs/ARCHITECTURE.md` section 4.

## Events are published through an outbox
- **Reason:** the user chose it, after trying direct publishing. An event is saved in the same transaction as the change, so it cannot be lost.
- **Rejected:** sending to SQS from code after the commit.
- **Where:** `docs/ARCHITECTURE.md` section 11, `specs/provision-db-schema/db-design.md`.

## Role permissions live only in OpenFGA
- **Reason:** the user chose not to copy relationship data into Postgres.
- **Rejected:** a `tenant_role_permissions` table as a copy for the role screen.
- **Accepted cost:** the role screen depends on OpenFGA, and its store needs its own backup.
- **Where:** `specs/provision-db-schema/db-design.md`.

## The tree is stored only in the closure table
- **Reason:** the user chose one source of truth. The parent of an item is its `depth = 1` row.
- **Rejected:** a `parent_id` column beside the closure table; a move could leave the two disagreeing.
- **Accepted cost:** listing a folder sorts all its children for each page.
- **Where:** `specs/provision-db-schema/db-design.md`, `docs/ARCHITECTURE.md` section 6.1.

## The assistant only reads
- **Reason:** the user chose a simpler demo.
- **Rejected:** AI-suggested title and tags (AI4), import through MCP (AI8), and the `assistant_suggestions` table behind the confirm step.
- **Where:** `docs/features-list.md`, `docs/permissions-list.md`, `docs/ARCHITECTURE.md` section 9, `specs/provision-db-schema/db-design.md`.

## Documents are files only
- **Reason:** the user chose it. A document is an uploaded file (`.md`, `.txt`, `.pdf`).
- **Rejected:** creating and editing markdown in the app, and AI-suggested edits.
- **Where:** `docs/features-list.md`, `docs/ARCHITECTURE.md`, `specs/provision-db-schema/db-design.md`.

## Documents have no version history
- **Reason:** the user chose it. A document is one `document_items` row; an upload goes to `temporary_uploads` (path only) and is then copied.
- **Rejected:** a versions table and revision counters.
- **Accepted cost:** an overwritten file cannot be restored; stale index jobs are detected with `updated_at`.
- **Where:** `specs/provision-db-schema/db-design.md`, `docs/ARCHITECTURE.md` sections 7 and 8.

## Logs go to a cloud log platform, not the database
- **Reason:** the user chose it. `api` writes structured log events, shipped to a platform such as Datadog.
- **Rejected:** activity log and history tables (time-partitioned, archived to S3).
- **Accepted cost:** no in-app activity viewer, and a log event is not written in the same transaction as its change, so one can be lost.
- **Where:** `docs/features-list.md` A10 (platform activity logging, PA8, was later dropped), `docs/ARCHITECTURE.md`.

## The schema is designed for production volume
- **Reason:** the user requires it.
- **Choice:** the outbox deletes rows once sent; indexes that each serve a listed query or constraint. No partitioned table: no query needs one.
- **Accepted cost:** not load tested.
- **Where:** `specs/provision-db-schema/db-design.md` "Volume and growth".

## Knowledge Hub has no sharing yet
- **Reason:** the user chose a simple demo first. The creator of a folder or document owns it; a custom role adds tenant-wide view or edit.
- **Rejected:** shares with users or roles, guests, blocks, access requests, "who has access".
- **Accepted cost:** OpenFGA shows less: no inheritance of granted access, no guest access.
- **Where:** `docs/features-list.md`, `docs/permissions-list.md`, `docs/ARCHITECTURE.md` section 5.

## Login is a stateless JWT, without refresh tokens
- **Reason:** the user chose the simplest login for a demo. `api` still reads user and tenant status on every request.
- **Accepted cost:** a token cannot be revoked before it expires.
- **Where:** `docs/ARCHITECTURE.md` section 4.

## Terraform resources used by several services live in `services/shared`
- **Reason:** the user chose it. The name says why a resource is there, and matches how `proto/` is described ("shared, never copied").
- **Rejected:** `common`, which reads as a catch-all.
- **Where:** `infra/terraform/services/shared/`, the `terraform` skill "Layout".

## The local AWS emulator is Floci
- **Reason:** the user chose it. MIT, no account or token, LocalStack-compatible on port 4566; S3, SQS and IAM applied with the AWS provider 6.x and survived a container recreate (tested with `floci/floci:2.6.0`, `FLOCI_STORAGE_MODE=persistent`).
- **Rejected:** LocalStack.
- **Accepted cost:** a young emulator that can differ from AWS; the image is pinned and upgraded on purpose.
- **Where:** the `terraform` skill (`SKILL.md`, `templates/compose.yaml`), `docs/ARCHITECTURE.md` "Environments".

## Local Terraform state is backed up per user as `.tfstate`, under `infra/terraform/`
- **Reason:** a committed copy per user lets them recover a deleted local state. The requested name `<git-user>.local-state.tf` cannot work: Terraform reads `.tf` as code, so it breaks `validate` beside the code and `fmt -recursive` in a subfolder (tested with 1.14.3).
- **Rejected:** `.tf.backup`; keeping `.tf` outside the Terraform tree (editors and linters still parse it). Roots `terraform/` and `src/terraform/`.
- **Accepted cost:** state in git holds values in plain text and grows history, so it is for the fake local env only; the script refuses other envs and known secret resource types. Cloud state (S3) is not designed yet.
- **Where:** the `terraform` skill (`SKILL.md`, `scripts/backup-state.sh`, `templates/gitignore`).

## Go module path of the api service is `github.com/vuhn/harness-engineering-demo/api`
- **Reason:** shorter imports; the service is a binary that nothing else imports, and `go.work` plus a `replace` resolve it by folder, not by module path.
- **Rejected:** `.../src/services/go/api` (matches the folder, so `go get` and `go install` from outside work, but every import is long); moving the service to `services/go/api`.
- **Accepted cost:** the path does not match the folder (`src/services/go/api`), so `go install` of `cmd/api` by module path from outside the workspace does not work, and `proto/go` is the only module whose path matches its folder. Revert if the module is ever published or installed that way.
- **Where:** `src/services/go/api/go.mod`, the `modulePath` constant in `architecture_test.go`, `ARCHITECTURE.md`.

## Go unit tests use gomock mocks, generated into a `mocks/` folder beside each interface
- **Reason:** one mocking style across services; call expectations make "denied callers never reach the gateway" and argument checks explicit; generated mocks cannot drift from the interfaces because the check regenerates them.
- **Rejected:** hand-written fakes (drift, each test file redefines them); `mockery` (not pinned by the repo); one central `mock/` package and a generate script (the user chose a Makefile in the service and mocks beside their interfaces). Cost accepted: `mocks/` folders sit inside the business layers, so `layer-structure.md` rules 1 and 8 get an explicit exception (rule 13) and the layer test skips them.
- **Where:** `src/services/go/api/Makefile` (`mock`, `mock-check`), `mockgen` as a `tool` in `go.mod`, `*_mock.go` in `.agents/generated-paths`, `go-api` skill "Unit tests", `layer-checklist.md` G3, `layer-structure.md` rule 13.

## Proto directories `proto/core/v1` and `proto/admin/v1` do not match their packages
- **Reason:** the user chose short directory names: `core` (package `vuhn.demo.api.v1`) and `admin` (package `vuhn.demo.api.admin.v1`), both owned by `api`.
- **Rejected:** `proto/vuhn/demo/api/...`, the layout `proto-conventions.md` rule 1 prescribes. It would keep buf's `PACKAGE_DIRECTORY_MATCH` and make the import path say whose schema it is.
- **Accepted cost:** this departs from rule 1 and, with two folders for one service, from rule 2. Another schema under either folder would collide, and the path does not show the owner.
- **Where:** `proto/buf.yaml` (the one lint exception, with its reason), `docs/service-contracts.md`.

## `api` errors are `AppError`, in `internal/apperror`, and carry their own gRPC status
- **Reason:** the user wants one error type with a business code for the frontend, the cause for logs and no conversion in handlers. The type implements `GRPCStatus()`; an interceptor answers with it, because grpc-go replaces the message of a wrapped status error with the whole error text.
- **Rejected:** `domain/model` (would import gRPC into the domain); a pure type with all the mapping in the interceptor (the user wants the method on the type); `GRPCStatus()` without an interceptor (one `fmt.Errorf` would leak the cause).
- **Accepted cost:** `service` depends on gRPC through this package; the layer test sees only direct imports.
- **Where:** `src/services/go/api/internal/apperror`, `internal/handler/interceptor/error_interceptor.go`, `layer-structure.md` "Application errors", `service-contracts.md` "Error codes".

## gRPC interceptors live in `handler/interceptor`, not in `helper`
- **Reason:** the user's call: an interceptor is middleware around every call, not a helper a handler uses.
- **Rejected:** `handler/<transport>/helper/<kind>_helper`, the earlier place.
- **Where:** `src/services/go/api/internal/handler/interceptor`, `layer-structure.md` rule 9, "Application errors" and "Where things go".

## Failures are logged once, by the error interceptor, with a stack
- **Reason:** the user wants no log calls in services and to find where an error came from. `AppError.WithCause` records the stack; the service puts the step into the cause.
- **Rejected:** services logging (the earlier rule 14: repeated code, and a second record once the interceptor logs); adapters wrapping errors with a stack (would name the exact adapter line, but breaks rule 14 and every adapter has to do it).
- **Accepted cost:** the stack starts at the service line, not inside the adapter. A failure that a service returns unwrapped is logged without a stack.
- **Where:** `src/services/go/api/internal/apperror/stack.go`, `internal/handler/interceptor/error_interceptor.go`, `layer-structure.md` rule 14 and "Application errors".

## Go services keep their layers under `internal/`
- **Reason:** the user's call: all of a service's application code belongs in `internal/`, not only `apperror/`. The Go compiler then refuses an import of it from another module.
- **Rejected:** layer folders at the service root (the earlier layout); `cmd/`, `migrations/`, `seeds/` and `openfga/` under `internal/` too (entry points and data, not layers).
- **Where:** `layer-structure.md` "Go services", `src/services/go/{api,gateway}/internal/` and their `architecture_test.go`, which refuses a package outside `internal/` and `cmd/`.

## Integration tests of commands are in `tests/integration/`
- **Reason:** the user's call: they should not sit in `cmd/`. A test outside `package main` cannot call its functions, so these tests build the commands and run them as processes, which also covers environment reading and startup.
- **Rejected:** moving the composition roots out of `cmd/` into an importable package (changes the layer structure only for the tests); moving the composition-root tests over mocks, and the adapter and SQL tests, as well (they are not integration tests of a command).
- **Accepted cost:** `go test -race` and coverage do not reach into the built commands.
- **Where:** `layer-structure.md` "Integration tests", `src/services/go/api/tests/integration/`, `make integration-test`.

## Integration tests run on Testcontainers with YAML fixtures
- **Reason:** the user's call (`prds/integration-test.md`): the tests must not depend on the seeds (made for manual testing) or on the developer's Postgres. Testcontainers (`testcontainers-go`) is the common standard; one container per run holds a migrated template database, and each test clones it (fast). Rows come from `testdata/fixtures/<dataset>/<table>.yaml` (`base`, plus a dataset that replaces a table's file for a scenario). Reads compare the response with the YAML in `testdata/cases/` using `go-cmp` and `protocmp`; writes send the YAML request and compare the response, without querying the database back.
- **Rejected:** a shared database with the seeds (seed edits break tests); a hand-written Docker call (no standard); comparing against database queries.
- **Speed and cleanup:** the data directory is a tmpfs (RAM) with `fsync` off, and the container is removed with its volumes at the end of the run, so no database or volume stays on disk. Measured: 8.9-10.6 s before, 8.4-10.0 s after, so RAM is no real gain here (the time is the command build, argon2 sign-ins and OpenFGA); it stays for the cleanup guarantee. Template cloning is what keeps one migration per run.
- **Accepted cost:** Docker must run. OpenFGA also runs in a container of its own (`openfga/openfga:v1.23.1`, in-memory datastore, its own key), so the developer's OpenFGA and its database are never touched. A few tests still change rows with SQL as a setup step (a deactivated admin, the `fga-load` states).
- **Where:** `src/services/go/api/tests/integration/` (`testdata_test.go`, `testdata/`), `tests/integration/postgres_container_test.go` (the container lives with the tests, outside the application layers), `make integration-test`.

## T6, T7 and T8 of platform-admin ship as one PR (2026-12-16)
- **Reason:** the user's choice, to release sooner. One contract (`specs/platform-admin/tasks/T6-T8-contract.md`), one commit per plan step, both reviewers.
- **Rejected:** one PR and one contract per task, as `plan.md` had it. Cost accepted: a larger review, and one problem holds back three features.
- **Where:** `specs/platform-admin/plan.md`, "One task is one feature".

## A service returns application errors only, and does not wrap one again
- **Reason:** services returned `fmt.Errorf` around store errors and around application errors. The write guard turned the first into the right status, so behavior hid it, the log pointed at the guard instead of the failing call, and two review rounds passed it.
- **Rejected:** relying on the guard or interceptor to convert; an operation name wrapped around every application error (the log already has the method, origin and stack).
- **Accepted cost:** the check sees only `fmt.Errorf` and `errors.New`; a dependency's error returned as it is is left to review.
- **Where:** `layer-structure.md` rule 14, `layer-checklist.md` item 16, the `go-api` skill, `src/services/go/api/architecture_test.go`.

## <Decision title>
- **Reason:** why this was chosen.
- **Rejected:** the alternatives and why they lost.
- **Where:** the files, scripts or docs that carry the decision.
