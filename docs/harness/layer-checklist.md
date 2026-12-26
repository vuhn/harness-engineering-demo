# Layer checklist

Used by `task-reviewer` (item 3) for the rules of `layer-structure.md` that a script cannot judge. Rules a script can check (imports, folder layout, signature shape) are checked by the project check once it exists; do not spend review time on them, run the check. Cite `file:line` and the rule number for each finding.

## Every service

| # | Question | Rule |
| --- | --- | --- |
| 1 | Does any `domain`, `usecase` or `service` file import an SDK, framework, driver, generated message type or third-party package (`service` may import the application error package)? Does an inner layer import an outer one? | 1 |
| 2 | Is a concrete type built anywhere except the composition root? Does a service hold a concrete type? | 2 |
| 3 | Is each new operation a usecase interface, a service file of the same name and wiring? Is it named for the business, not the mechanism? | 3 |
| 4 | Was a domain merged behind a shared abstraction, or a generic service or handler added? | 4 |
| 5 | Is each handler method thin: decode, validate through the injected validator, ONE usecase call, encode, return the error as it is for the interceptor to map? Any business rule, loop over data or second usecase call in it? Is input validation done in the handler and not repeated in the service? | 5 |
| 6 | Are DTOs and generated messages converted only in `mapper/`, both directions? Does every mapper function have its own unit test, checking every field? A handler test does not replace it. | 5 |
| 7 | Is a technology's row or wire shape typed inside `infrastructure/` (`entity`), not a loose dict and not in `domain/model`? | 6 |
| 8 | Do rules, defaults, scoring, templates and prompts live in `service/`, with `infrastructure/` only adapting the technology? | 7 |
| 9 | Is the name the domain's own word? Any `utils`, `common`, `helpers`, `Kind`-style or growing catch-all module? | 8 |
| 10 | Is shared code in the layer that uses it (handler `helper/`, `usecase/helper` plus `service/helper`, inside `infrastructure/`, never `domain/`)? | 9 |
| 11 | Any ambient state (context variable, singleton, mutable global)? Context first, progress callback explicit? | 10 |
| 12 | Is generated code edited by hand, copied into the service, or generated into the service tree? Was the schema changed first? | 11 |
| 13 | Does the service authorize first (input already validated by the handler), then use gateways? Any permission tuple, query text or payload formatting in it? | 12 |
| 14 | Does a usecase method take `ctx` plus one input only, and return an output with its own fields (no model type)? Is a gateway method with more than 3 parameters grouped? | Operation signatures |
| 16 | Does `infrastructure/` wrap, classify or log a dependency's error, or turn a missing record into an error? Does the service turn the failure into an application error, where it gets it, that keeps the cause and names the step, without logging it? Read every `return ... err` that follows a gateway call: a dependency's error returned as it is, or wrapped only in `fmt.Errorf`, is a finding even when a guard or interceptor would convert it later. An application error is returned as it is, not wrapped again. | 14 |
| 17 | Is a function used by one service a private method of it, and one used by several in a file that holds no service? Go checks unexported functions in `service/` by script; look at the rest, and at whether the shared file is named for what it holds. | 15 |
| 15 | Is an admin operation in the `admin/` folders, and nothing shared placed there? Does an admin operation still call the authorizer? | Separating an audience |

## Proto contract (when the diff touches `.proto` files)

| # | Question |
| --- | --- |
| C1 | Is the file under the directory that matches its package, in a `v<N>` package? Is a breaking change a new version and not an edit of the old one? |
| C2 | Any field or enum number reused, renumbered or retyped? Is a removed one `reserved`? |
| C3 | Does the contract check output show lint, breaking and drift passing, with any skipped step named? Does each lint exception have a written reason? |
| C4 | Is the contract document updated (call map, errors, deadline), and the rollout order written in the task contract? |
| C5 | Is the contract change its own task, merged before the callers? |

## Python extras

| # | Question |
| --- | --- |
| P1 | Is the usecase Protocol named after its file, and the service `<Operation>Service` in a file of the same name? |
| P2 | Is every dataclass in `domain/model/`, data only (no methods)? Is a gateway file exactly one Protocol? |
| P3 | Are prompts pure functions in `service/prompts/`? |
| P4 | Is a `*_pb2` (or other generated message) module imported outside `mapper/`? |
| P5 | Does anything import the composition root? Does the package root hold anything besides the composition root and the entry point? |

## Go extras

| # | Question |
| --- | --- |
| G0 | Is a test that needs a real dependency and goes through a command in `tests/integration/`, running the built command in throwaway databases and stores, and not in `cmd/`? | Integration tests |
| G1 | Are inputs in `usecase/input/<domain>` and outputs in `usecase/output/<domain>`, with outputs not holding `domain/model` types? |
| G2 | Is the operation method `Method(ctx, in input.X) (*output.X, error)` with `X` the interface name? Does a function that returns a struct with an error return a pointer, `nil` on error? |
| G3 | Do unit tests use gomock mocks from the `mocks/` folder beside each interface (no hand-written fake of a gateway, usecase, helper interface or validator), with the argument values asserted and no `*_mock.go` edited by hand? Is the case a named struct type declared at the top of the test function (not an inline `map[string]struct{...}`), and at package level only when shared? Does each test case carry its own explicit `setup` of `EXPECT()` calls, with a straight-line loop (no per-case flags, no `if`/`switch` in the loop that adds or skips expectations)? Is a newly mocked interface listed in the service `Makefile`? Is a `mocks/` folder imported by non-test code? |
