# Protobuf contracts

How a project defines and generates the gRPC contracts its services share. Read it with the `proto-contract` skill. It applies only when two or more services talk through a shared schema; OpenAPI and event schemas follow the same ideas (one source, generated code, compatibility checked by a tool). The layout below is the one proven in a real multi-service repo; names such as `<org>` and `<product>` are yours.

## Layout

```text
proto/
  buf.yaml                                    one buf module rooted here; excludes the generated folders
  buf.gen.yaml                                generator plugins and output folders
  <org>/<product>/<service>/v1/<service>.proto    one package per owning service
  <org>/<product>/common/v1/common.proto          vocabulary shared by several services (no service logic)
  go/        python/                          generated stubs, committed (see Generation)
```

1. **Directory = package.** The file path under `proto/` is the package path: `proto/<org>/<product>/orders/v1/orders.proto` declares `package <org>.<product>.orders.v1;`. Lint rule `PACKAGE_DIRECTORY_MATCH` (in buf's `STANDARD` set) enforces it. Do not use `proto/<service>/` with `package <service>.v1`: the package is a global namespace, so a second project or a vendored schema with the same service name would collide, and the generated import paths would not say whose it is.
2. **One package per owning service, plus `common`.** The service that implements an API owns its folder. `common` holds vocabulary several services use (error detail, shared value types); services import `common`, never the reverse, and never each other's internals.
3. **Version folder `v1`.** Every package ends in a version. A breaking change is a new `v2` package beside `v1`, never an edit of `v1` (see Compatibility).
4. **Files are `lower_snake_case.proto`**, one service per file, its messages next to it. Split a file only when it passes a few hundred lines, by domain.
5. **`go_package` points at the shared generated module** with a short alias (`<service>v1`). Other languages derive their path from the package.

## Naming and style (buf `STANDARD`)

- Service `<Name>Service`; RPC `VerbNoun` in PascalCase; messages `PascalCase`; fields `lower_snake_case`.
- Request and response are `<Rpc>Request` and `<Rpc>Response`, one pair per RPC. Sharing a message between RPCs (a stream event, a common result) is allowed only as a deliberate exception.
- Enums are `UPPER_SNAKE` prefixed with the enum name, and value `0` is `<ENUM>_UNSPECIFIED`.
- Every service, RPC and message has a comment that says what it does and what the caller must supply. Put units, limits and ownership in the field comment (`// at most 4000 characters`).
- Every `except` in `buf.yaml` has a one-line reason beside it. A rule turned off without a reason is a review finding.
- Do not carry a business concept in a name just because the first caller needs it. The contract names the capability, not the caller.

## Compatibility

- **A released version only grows.** Add fields, messages, RPCs and enum values. Never renumber, retype, rename or reuse a field number or enum number; to remove one, `reserved` its number and name.
- **`buf breaking` runs with the `FILE` rule set against the base branch** in the project check. It may be skipped only while the base branch has no `proto/` yet, and the check prints that it skipped.
- **A breaking change is a new `v2` package.** Serve both during the move, then delete `v1` when the last caller has moved, like expand and contract in `db-design`. A new version is a design decision, not a build detail: stop and ask (the `build-task` scope guard).
- **Rollout order for a compatible change.** An added field or RPC: deploy the provider first, then the callers that use it. A removed field: stop every caller using it, release, then reserve it. State the order in the task contract.
- Callers ignore unknown fields and treat the `0` enum value as "unknown". Providers never rely on a caller sending a new field.

## What goes in the contract document

The `.proto` files are the only source of truth for shapes. A document (name it in `CLAUDE.md`, for example `docs/service-contracts.md`) holds the rules around them, in the same change as the schema:

- the services, their packages, ports and who calls whom (and what must never be called);
- the error model: which status codes mean what, the error detail type, how a stream reports an error before and after its first message;
- deadlines per call, the maximum message size, the health service every server exposes, and the metadata keys that cross (request id and nothing else, unless stated);
- project invariants the schema must keep (for example "no identity words in names"). Check an invariant with a small script over the compiled descriptors (`buf build --as-file-descriptor-set`), and test the script against a planted violation so a broken check cannot pass silently.

## Generation

- **One script, one command** (`<generate command>` in `CLAUDE.md`) with two modes: write the stubs, and `--check`, which generates into a temp folder, diffs against the committed stubs and fails on drift.
- **Pinned generators.** The script checks the plugin versions first and fails with the install command. Language tools (for example Python's `grpcio-tools`) are pinned by a lockfile. Run plugins locally; sending the schema to a hosted generator is a decision for the project to make, not a default.
- **One shared output per language, mirroring the package paths.** For Go, one module under the generated folder (`proto/go`, imported as `<module>/proto/go/<org>/<product>/<service>/v1`). For Python, one package (`proto/python`, imported as `from <org>.<product>.<service>.v1 import <service>_pb2`). A service depends on it by path (Go: `go.work` and `replace`; Python: a path dependency). No service generates, copies or vendors stubs; its imports are the same as every other service's.
- **Committed.** In a single repo, commit the stubs: builds need no toolchain, and `--check` proves they are fresh. List the generated folders in `.agents/generated-paths` so a hook blocks hand edits. If you generate in CI and do not commit, remove them from that file and make CI run the same script.
- **Generated message types are wire shapes.** Rule 5 of `layer-structure.md`: they are imported only in `mapper/`.

## The contract check

Part of the project check, in this order, each failing the build:

1. `buf lint` (`STANDARD`, with the written exceptions).
2. `buf breaking` against the base branch (`FILE`).
3. The invariant script, plus its planted-violation test.
4. The generator in `--check` mode.

## One repo or a schema repo

Keep the schema in the repo while every caller and provider is in it: one change updates the schema, the stubs and both sides, and the project check proves they agree. Move it to its own repo (with its own copy of this document, the `proto-contract` skill, the contract check and its CI) only when callers live in other repos or teams. Then versions are published (tags or a registry), callers pin them, and `buf breaking` runs against the last published tag. Until then a second harness would only add a second set of hooks, reviewers and release steps for one set of files.
