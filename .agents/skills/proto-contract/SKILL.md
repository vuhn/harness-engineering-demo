---
name: proto-contract
description: Define or change a shared protobuf (gRPC) contract and regenerate its stubs. Use for any task touching `.proto` files, buf config, the generate script, or the generated stubs.
---

# Change a shared proto contract

Source of truth: `docs/harness/proto-conventions.md` (layout, naming, compatibility, generation), the project's contract document named in `CLAUDE.md`, and the existing `.proto` files of the package. Read them first; this skill is the working checklist.

## Usual steps
1. **Find the owner and the version.** The package belongs to the service that implements it. A compatible change stays in `v1`. A breaking change is a new `v2` package: stop and ask the user (it is a design decision), and do not edit `v1` in place.
2. **Contract first.** Edit the `.proto`: names and comments per the conventions, new fields get new numbers, removed ones are `reserved`. One pair `<Rpc>Request` and `<Rpc>Response` per RPC.
3. **Update the contract document in the same change:** the call map, the error model for the new RPC, its deadline, and any invariant it touches.
4. **Generate.** Run the project's generate command. Never edit the output by hand; if the output is wrong, fix the schema or the generator and run it again.
5. **Run the contract check** (lint, breaking against the base branch, invariants, `--check`). Report its result in the contract or PR; a skipped `buf breaking` is said out loud.
6. **Order the rollout.** Write the deploy order (provider first for an addition; callers stop first for a removal) in the task contract.
7. **Callers come after.** A contract change is its own task, merged before the tasks that call it (`plan-tasks`). Do not change a caller in the same task unless the plan says so. Callers import the stubs only through `mapper/`.

## Rules that bite
- Never reuse, renumber or retype a field or enum number in a released version.
- Stubs are shared and committed; never generate or copy them into a service, and never edit them by hand (`.agents/generated-paths` blocks it).
- A turned-off lint rule needs a written reason in `buf.yaml`.
- The contract names the capability, not the first caller. No project invariant (for example identity words in names) may be broken; the invariant script says so.
- The `.proto` is the only source for shapes. The contract document explains the rules around it and never repeats field lists.

## Done means
The contract check passes. The stubs are regenerated and in the same change as the schema. The contract document is aligned. A change to who may call an RPC also runs `authz-reviewer`.
