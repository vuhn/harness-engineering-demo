# Decisions

Why the repo is shaped this way. One entry per decision; add new ones at the top.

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

## Proto file `proto/core/v1/core.proto` declares package `vuhn.demo.api.v1`
- **Reason:** the user chose a short directory name (`core`) and a package named after the owning service (`api`).
- **Rejected:** `proto/vuhn/demo/api/v1/`, the layout `proto-conventions.md` rule 1 prescribes. It would keep buf's `PACKAGE_DIRECTORY_MATCH` and make the import path say whose schema it is. Accepted risk: a second schema also under `proto/core/v1` would collide, and the path does not show the package owner.
- **Where:** `proto/buf.yaml` (the one lint exception, with its reason), `docs/service-contracts.md`.

## <Decision title>
- **Reason:** why this was chosen.
- **Rejected:** the alternatives and why they lost.
- **Where:** the files, scripts or docs that carry the decision.
